package camera

import (
	"slices"
	"strings"
	"testing"

	"github.com/davidyusaku-13/sloop/internal/config"
)

func testCamera(url string, record bool) *config.Camera {
	return &config.Camera{
		Name:   "phone",
		URL:    url,
		Record: config.Record{Enabled: &record, SegmentSeconds: 60},
		Live:   config.Live{FPS: 5, Width: 640},
	}
}

func TestFFmpegArgsRTSPRecording(t *testing.T) {
	args := ffmpegArgs(testCamera("rtsp://10.0.0.2:8080/h264_opus.sdp", true), "rec/phone")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-rtsp_transport tcp",
		"-fflags +genpts+nobuffer -flags low_delay -i rtsp",
		"-i rtsp://10.0.0.2:8080/h264_opus.sdp",
		"-c copy -f segment -segment_time 60",
		"rec/phone/%Y%m%d-%H%M%S.mp4",
		"-vf fps=5,scale=640:-2",
		"-f mjpeg -flush_packets 1 pipe:1",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q:\n%s", want, joined)
		}
	}
	if slices.Contains(args, "0:a:0?") {
		t.Error("audio should be off unless record.audio is set")
	}
}

func TestFFmpegArgsHTTPWithoutRecording(t *testing.T) {
	args := ffmpegArgs(testCamera("http://10.0.0.2:8080/video", false), "rec/phone")
	if slices.Contains(args, "-rtsp_transport") || !slices.Contains(args, "-rw_timeout") {
		t.Errorf("http source should use -rw_timeout, not RTSP options: %v", args)
	}
	if slices.Contains(args, "segment") {
		t.Errorf("recording disabled but segment output present: %v", args)
	}
}
