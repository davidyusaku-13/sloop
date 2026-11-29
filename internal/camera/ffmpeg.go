package camera

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/davidyusaku-13/sloop/internal/config"
)

// ioTimeout is how long ffmpeg waits on a silent connection before giving up,
// in microseconds. Phones on Wi-Fi drop often, so this is kept short.
const ioTimeout = "10000000"

// ffmpegArgs builds one ffmpeg command for a camera with up to two outputs:
// recording segments copied without re-encoding, and a small MJPEG preview
// written to stdout.
func ffmpegArgs(cam *config.Camera, recordDir string) []string {
	args := []string{"-hide_banner", "-loglevel", "warning"}

	if strings.HasPrefix(strings.ToLower(cam.URL), "rtsp") {
		args = append(args, "-rtsp_transport", "tcp", "-timeout", ioTimeout)
	} else {
		args = append(args, "-rw_timeout", ioTimeout)
	}
	// nobuffer skips buffering packets while probing the stream. low_delay
	// also stops the H.264 decoder from using frame threads, each of which
	// holds back a frame. Neither changes the recording, which is copied.
	args = append(args,
		"-fflags", "+genpts+nobuffer",
		"-flags", "low_delay",
		"-i", cam.URL,
	)

	if cam.Record.IsEnabled() {
		args = append(args, "-map", "0:v:0")
		if cam.Record.Audio {
			args = append(args, "-map", "0:a:0?")
		}
		pattern := filepath.ToSlash(filepath.Join(recordDir, "%Y%m%d-%H%M%S.mp4"))
		args = append(args,
			"-c", "copy",
			"-f", "segment",
			"-segment_time", strconv.Itoa(cam.Record.SegmentSeconds),
			"-segment_format", "mp4",
			"-reset_timestamps", "1",
			"-strftime", "1",
			pattern,
		)
	}

	args = append(args,
		"-map", "0:v:0",
		"-an",
		"-vf", fmt.Sprintf("fps=%d,scale=%d:-2", cam.Live.FPS, cam.Live.Width),
		"-c:v", "mjpeg",
		"-q:v", "7",
		"-f", "mjpeg",
		// Write each frame out whole instead of holding its tail until the
		// next one, 200 ms later at 5 fps.
		"-flush_packets", "1",
		"pipe:1",
	)
	return args
}
