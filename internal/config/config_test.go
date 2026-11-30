package config

import (
	"slices"
	"strings"
	"testing"
)

func TestParseAppliesDefaults(t *testing.T) {
	c, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://192.168.1.50:8080/h264_opus.sdp
`))
	if err != nil {
		t.Fatal(err)
	}
	cam := c.Cameras["phone"]
	if c.Server.Listen != "127.0.0.1:5080" || c.Storage.Path != "recordings" {
		t.Errorf("server/storage defaults not applied: %+v %+v", c.Server, c.Storage)
	}
	if cam.Name != "phone" || cam.Record.SegmentSeconds != 60 || cam.Live.FPS != 15 || cam.Live.Width != 640 {
		t.Errorf("camera defaults not applied: %+v", cam)
	}
	if !cam.Record.IsEnabled() {
		t.Error("recording should be enabled by default")
	}
	if !c.Auth.IsEnabled() || c.Auth.UsersFile != "sloop-users.json" {
		t.Errorf("auth defaults not applied: %+v", c.Auth)
	}
	if c.Storage.MinFreeBytes() != 5<<30 || c.Storage.MaxSizeBytes() != 0 {
		t.Errorf("storage limits = %d, %d; want 5 GiB and no cap", c.Storage.MinFreeBytes(), c.Storage.MaxSizeBytes())
	}
}

func TestParseStorageLimits(t *testing.T) {
	c, err := Parse([]byte(`
storage: {retain_days: 3, min_free_gb: 0, max_size_gb: 1.5}
cameras:
  phone: {url: rtsp://x, record: {retain_days: 7}}
  door: {url: rtsp://y}
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Storage.MinFreeBytes() != 0 {
		t.Error("min_free_gb: 0 should turn the free-space check off, not fall back to the default")
	}
	if c.Storage.MaxSizeBytes() != 3<<29 {
		t.Errorf("max size = %d, want 1.5 GiB", c.Storage.MaxSizeBytes())
	}
	if got := c.CameraRetainDays(); len(got) != 1 || got["phone"] != 7 {
		t.Errorf("camera retain days = %v, want only phone: 7", got)
	}
}

func TestTLSDefaultsFollowListenAddress(t *testing.T) {
	for listen, want := range map[string]bool{
		"127.0.0.1:5080": false,
		"localhost:5080": false,
		"[::1]:5080":     false,
		"0.0.0.0:5080":   true,
		":5080":          true,
		"192.168.1.5:80": true,
	} {
		if got := (Server{Listen: listen}).TLSEnabled(); got != want {
			t.Errorf("%s: TLSEnabled = %v, want %v", listen, got, want)
		}
	}
	off := false
	if (Server{Listen: "0.0.0.0:5080", TLS: TLS{Enabled: &off}}).TLSEnabled() {
		t.Error("tls.enabled: false should win over the default")
	}
}

func TestParseRejectsHalfTLSConfig(t *testing.T) {
	_, err := Parse([]byte(`
server: {tls: {cert_file: cert.pem}}
cameras: {phone: {url: rtsp://x}}
`))
	if err == nil || !strings.Contains(err.Error(), "cert_file and key_file") {
		t.Fatalf("got %v", err)
	}
}

func TestParseRejectsBadConfig(t *testing.T) {
	_, err := Parse([]byte(`
cameras:
  "Bad Name":
    url: ""
`))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"name must be", "url is required"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestStarterParses(t *testing.T) {
	c, err := Parse([]byte(Starter([]string{
		"rtsp://192.168.1.7:8080/h264_opus.sdp",
		`rtsp://me:p%40ss%22@192.168.1.8:8080/h264_opus.sdp`,
	})))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Cameras["phone-2"].URL; got != `rtsp://me:p%40ss%22@192.168.1.8:8080/h264_opus.sdp` {
		t.Errorf("phone-2 url = %s", got)
	}
	if c.Cameras["phone"] == nil {
		t.Error("first camera should be named phone")
	}
}

func TestParseRequiresCameras(t *testing.T) {
	if _, err := Parse([]byte("server: {listen: ':5080'}")); err == nil {
		t.Fatal("expected an error for a config without cameras")
	}
}

func TestExampleConfigLoads(t *testing.T) {
	cfg, err := Load("../../sloop.example.yml")
	if err != nil {
		t.Fatalf("sloop.example.yml: %v", err)
	}
	m := cfg.Cameras["phone"].Motion
	if !m.IsEnabled() || m.FPS != 5 || m.Threshold != 30 || m.OffDelay != 30 || m.FrameAlpha != 0.01 {
		t.Errorf("motion = %+v, want Frigate's defaults", m)
	}
}

func TestMotionFPSCannotExceedLiveFPS(t *testing.T) {
	_, err := Parse([]byte("cameras:\n  phone:\n    url: rtsp://x\n    live:\n      fps: 5\n    motion:\n      fps: 10\n"))
	if err == nil || !strings.Contains(err.Error(), "motion.fps") {
		t.Fatalf("got %v, want a motion.fps error", err)
	}
}

func TestMotionMasks(t *testing.T) {
	cfg, err := Parse([]byte(`cameras:
  phone:
    url: rtsp://x
    motion:
      mask:
        monitor:
          friendly_name: The monitor
          coordinates: 0.5,0.25,0.7,0.25,0.7,0.5,0.5,0.5
        corners:
          coordinates:
            - 0,0,0.1,0,0,0.1
            - 1,1,0.9,1,1,0.9
        off:
          enabled: false
          coordinates: 0,0,1,0,1,1
`))
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.Cameras["phone"].Motion
	if got := len(m.Mask["monitor"].Coordinates[0]); got != 4 {
		t.Errorf("monitor has %d points, want 4", got)
	}
	// corners has 2 polygons, monitor 1; off is disabled.
	if got := len(m.ActiveMasks()); got != 3 {
		t.Errorf("ActiveMasks() has %d polygons, want 3", got)
	}

	for _, bad := range []string{
		"0.5,0.5,0.6,0.6",     // two points
		"0.5,0.5,0.6,0.6,0.7", // odd count
		"0,0,1.5,0,1,1",       // over 1: pixels, not shares
		"0,0,a,0,1,1",         // not a number
	} {
		_, err := Parse([]byte("cameras:\n  phone:\n    url: rtsp://x\n    motion:\n      mask:\n        m:\n          coordinates: " + bad + "\n"))
		if err == nil {
			t.Errorf("coordinates %q: no error", bad)
		}
	}
	if _, err := Parse([]byte("cameras:\n  phone:\n    url: rtsp://x\n    motion:\n      mask:\n        m: {}\n")); err == nil || !strings.Contains(err.Error(), "needs coordinates") {
		t.Errorf("empty mask: got %v", err)
	}
}

func TestContinuousDays(t *testing.T) {
	cfg, err := Parse([]byte(`storage:
  retain_days: 7
  continuous_days: 1
cameras:
  phone:
    url: rtsp://x
  door:
    url: rtsp://y
    record:
      continuous_days: 0.5
  garage:
    url: rtsp://z
    record:
      continuous_days: 0
  shed:
    url: rtsp://w
    motion:
      enabled: false
`))
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.CameraContinuousDays()
	// garage turns it off; shed has no motion detection, so all its
	// recordings would look motionless and it must not be listed.
	if len(got) != 2 || got["phone"] != 1 || got["door"] != 0.5 {
		t.Errorf("CameraContinuousDays() = %v, want phone 1 and door 0.5", got)
	}

	for name, yml := range map[string]string{
		"longer than retain_days": "storage:\n  retain_days: 2\n  continuous_days: 3\ncameras:\n  phone:\n    url: rtsp://x\n",
		"motion off":              "cameras:\n  phone:\n    url: rtsp://x\n    record:\n      continuous_days: 1\n    motion:\n      enabled: false\n",
		"negative":                "storage:\n  continuous_days: -1\ncameras:\n  phone:\n    url: rtsp://x\n",
	} {
		if _, err := Parse([]byte(yml)); err == nil || !strings.Contains(err.Error(), "continuous_days") {
			t.Errorf("%s: got %v, want a continuous_days error", name, err)
		}
	}
}

func TestDetectFilters(t *testing.T) {
	cfg, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    detect:
      objects: [person, car]
      filters:
        person: {min_area: 0.01, max_area: 0.6}
        car: {min_score: 0.5}
`))
	if err != nil {
		t.Fatal(err)
	}
	f := cfg.Cameras["phone"].Detect.Filters
	if f["person"].MinArea != 0.01 || f["person"].MaxArea != 0.6 || f["car"].MinScore != 0.5 {
		t.Errorf("filters = %+v", f)
	}

	for yaml, want := range map[string]string{
		"dog: {min_area: 0.1}":                   "isn't in detect.objects",
		"person: {min_area: 5000}":               "shares of the frame",
		"person: {min_area: 0.5, max_area: 0.2}": "smaller than max_area",
		"person: {min_score: 1.5}":               "min_score must be between",
	} {
		_, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    detect:
      filters:
        ` + yaml + `
`))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want one mentioning %q", yaml, err, want)
		}
	}
}

func TestZones(t *testing.T) {
	cfg, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    detect:
      objects: [person, car]
    zones:
      doorway:
        friendly_name: Front door
        coordinates: 0.1,0.5,0.4,0.5,0.4,1,0.1,1
        objects: person
      driveway:
        coordinates: ["0.5,0.5", "1,0.5", "1,1"]
        inertia: 5
        loitering_time: 10
`))
	if err != nil {
		t.Fatal(err)
	}
	z := cfg.Cameras["phone"].Zones
	if d := z["doorway"]; d.FriendlyName != "Front door" || len(d.Coordinates) != 4 || d.Inertia != 3 || len(d.Objects) != 1 || d.Objects[0] != "person" || !d.IsEnabled() {
		t.Errorf("doorway = %+v", d)
	}
	if d := z["driveway"]; len(d.Coordinates) != 3 || d.Coordinates[1] != (Point{1, 0.5}) || d.Inertia != 5 || d.LoiteringTime != 10 {
		t.Errorf("driveway = %+v", d)
	}

	for yaml, want := range map[string]string{
		"Front Door: {coordinates: '0,0,1,0,1,1'}":               "zone names must be",
		"door: {objects: person}":                                "needs coordinates",
		"door: {coordinates: '0,0,1,0,1,1', objects: [dog]}":     "isn't in detect.objects",
		"door: {coordinates: '0,0,1,0,1,1', inertia: -1}":        "inertia must be",
		"door: {coordinates: '0,0,2,0,1,1'}":                     "values must be from 0 to 1",
		"door: {coordinates: '0,0,1,0,1,1', loitering_time: -5}": "loitering_time must be",
	} {
		_, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    zones:
      ` + yaml + `
`))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want one mentioning %q", yaml, err, want)
		}
	}
	_, err = Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    detect: {enabled: false}
    zones:
      door: {coordinates: '0,0,1,0,1,1'}
`))
	if err == nil || !strings.Contains(err.Error(), "zones need object detection") {
		t.Errorf("zones without detection: %v", err)
	}
}

func TestReview(t *testing.T) {
	cfg, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://10.0.0.2:8554/camera
    zones:
      door: {coordinates: '0,0,1,0,1,1'}
  yard:
    url: rtsp://10.0.0.3:8554/camera
    review:
      alerts:
        labels: person
        required_zones: door
        cutoff_time: 20
      detections:
        enabled: false
    zones:
      door: {coordinates: '0,0,1,0,1,1'}
`))
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Cameras["phone"].Review
	if !r.Alerts.IsEnabled() || !slices.Equal(r.Alerts.Labels, []string{"person", "car"}) || r.Alerts.CutoffTime != 40 ||
		!r.Detections.IsEnabled() || r.Detections.Labels != nil || r.Detections.CutoffTime != 30 {
		t.Errorf("defaults = %+v", r)
	}
	r = cfg.Cameras["yard"].Review
	if !slices.Equal(r.Alerts.Labels, []string{"person"}) || !slices.Equal(r.Alerts.RequiredZones, []string{"door"}) ||
		r.Alerts.CutoffTime != 20 || r.Detections.IsEnabled() {
		t.Errorf("yard = %+v", r)
	}

	for yaml, want := range map[string]string{
		"alerts: {required_zones: porch}": `no zone "porch"`,
		"detections: {labels: [unicorn]}": `unknown label "unicorn"`,
		"alerts: {cutoff_time: -1}":       "cutoff_time must be at least 1",
	} {
		_, err := Parse([]byte("cameras:\n  phone:\n    url: rtsp://x\n    review:\n      " + yaml + "\n"))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("review %s: err = %v, want %q", yaml, err, want)
		}
	}
}

func TestEventRecording(t *testing.T) {
	cfg, err := Parse([]byte(`
cameras:
  phone:
    url: rtsp://x
  yard:
    url: rtsp://y
    record:
      alerts:
        pre_capture: 0
        post_capture: 15
        retain: {days: 30, mode: all}
      detections:
        retain: {days: 0}
`))
	if err != nil {
		t.Fatal(err)
	}
	r := cfg.Cameras["phone"].Record
	for _, e := range []EventRecord{r.Alerts, r.Detections} {
		if *e.PreCapture != 5 || *e.PostCapture != 5 || *e.Retain.Days != 10 || e.Retain.Mode != "motion" {
			t.Errorf("defaults = %+v", e)
		}
	}
	r = cfg.Cameras["yard"].Record
	if a := r.Alerts; *a.PreCapture != 0 || *a.PostCapture != 15 || *a.Retain.Days != 30 || a.Retain.Mode != "all" {
		t.Errorf("yard alerts = %+v", a)
	}
	if d := r.Detections; *d.Retain.Days != 0 || d.Retain.Mode != "motion" {
		t.Errorf("yard detections = %+v", d)
	}
	for yaml, want := range map[string]string{
		"alerts: {pre_capture: 90}":          "pre_capture must be between 0 and 60",
		"detections: {post_capture: -1}":     "post_capture must be between 0 and 300",
		"alerts: {retain: {days: -2}}":       "retain.days must be 0 or more",
		"detections: {retain: {mode: some}}": `mode must be all, motion or active_objects, not "some"`,
	} {
		_, err := Parse([]byte("cameras:\n  phone:\n    url: rtsp://x\n    record:\n      " + yaml + "\n"))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("record %s: err = %v, want %q", yaml, err, want)
		}
	}
}
