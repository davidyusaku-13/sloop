package config

import (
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
	if cam.Name != "phone" || cam.Record.SegmentSeconds != 60 || cam.Live.FPS != 5 || cam.Live.Width != 640 {
		t.Errorf("camera defaults not applied: %+v", cam)
	}
	if !cam.Record.IsEnabled() {
		t.Error("recording should be enabled by default")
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

func TestParseRequiresCameras(t *testing.T) {
	if _, err := Parse([]byte("server: {listen: ':5080'}")); err == nil {
		t.Fatal("expected an error for a config without cameras")
	}
}
