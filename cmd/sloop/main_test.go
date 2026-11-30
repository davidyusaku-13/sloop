package main

import (
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
)

func TestOpenURLs(t *testing.T) {
	addr := &net.TCPAddr{IP: net.IPv4zero, Port: 5080}

	if got := openURLs("https", "192.168.1.5:5080", addr); !slices.Equal(got, []string{"https://192.168.1.5:5080"}) {
		t.Errorf("specific host: %v", got)
	}
	for _, listen := range []string{"0.0.0.0:5080", ":5080"} {
		got := openURLs("https", listen, addr)
		if len(got) == 0 || got[0] != "https://localhost:5080" {
			t.Errorf("%s: want localhost first, got %v", listen, got)
		}
		for _, u := range got[1:] {
			if !strings.HasPrefix(u, "https://") || strings.Contains(u, "[") {
				t.Errorf("%s: expected IPv4 URLs only, got %s", listen, u)
			}
		}
	}
}

func TestDetectZones(t *testing.T) {
	off := false
	cc := &config.Camera{Detect: config.Detect{FPS: 5}, Zones: map[string]*config.Zone{
		"path":    {Coordinates: config.ZonePolygon{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}}, Inertia: 3, LoiteringTime: 4, Objects: config.Labels{"person"}},
		"doorway": {Coordinates: config.ZonePolygon{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}, Inertia: 3},
		"garden":  {Coordinates: config.ZonePolygon{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}, Inertia: 3, Enabled: &off},
	}}
	zones := detectZones(cc)
	if len(zones) != 2 || zones[0].Name != "doorway" || zones[1].Name != "path" {
		t.Fatalf("zones = %+v, want doorway and path, without the disabled garden", zones)
	}
	if p := zones[1]; p.LoiterFrames != 20 || p.Inertia != 3 || len(p.Polygon) != 3 || p.Polygon[1].X != 1 || p.Objects[0] != "person" {
		t.Errorf("path = %+v, want 4 s of loitering as 20 frames at 5 fps", p)
	}
}

func TestReviewRules(t *testing.T) {
	cfg, err := config.Parse([]byte(`
cameras:
  phone:
    url: rtsp://x
    review:
      alerts: {required_zones: door, cutoff_time: 20}
      detections: {enabled: false}
    zones:
      door: {coordinates: '0,0,1,0,1,1'}
`))
	if err != nil {
		t.Fatal(err)
	}
	r := reviewRules(cfg.Cameras["phone"])
	if !r.Alerts.Enabled || len(r.Alerts.Labels) != 2 || r.Alerts.RequiredZones[0] != "door" || r.Alerts.Cutoff != 20*time.Second {
		t.Errorf("alerts = %+v", r.Alerts)
	}
	if r.Detections.Enabled || r.Detections.Labels != nil || r.Detections.Cutoff != 30*time.Second {
		t.Errorf("detections = %+v, want off, every label, 30 s", r.Detections)
	}
}

func TestEventRetention(t *testing.T) {
	cfg, err := config.Parse([]byte(`
cameras:
  phone:
    url: rtsp://x
    record:
      alerts: {post_capture: 20, retain: {days: 30, mode: all}}
  plain:
    url: rtsp://y
    detect: {enabled: false}
`))
	if err != nil {
		t.Fatal(err)
	}
	r := eventRetention(cfg)
	if _, ok := r["plain"]; ok || len(r) != 1 {
		t.Fatalf("retention = %+v, want only phone, which detects objects", r)
	}
	a, d := r["phone"].Alerts, r["phone"].Detections
	if a.PreCapture != 5*time.Second || a.PostCapture != 20*time.Second || a.Days != 30 || a.Mode != "all" {
		t.Errorf("alerts = %+v", a)
	}
	if d.PreCapture != 5*time.Second || d.Days != 10 || d.Mode != "motion" {
		t.Errorf("detections = %+v", d)
	}
}
