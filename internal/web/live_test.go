package web

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/camera"
	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/events"
)

// A frame must be followed by its closing boundary straight away: browsers
// show a part only once that boundary arrives, so waiting for the next frame
// to bring it would delay the picture by a whole frame.
func TestLiveStreamClosesEachFrame(t *testing.T) {
	bus := events.NewBus()
	cam := camera.New(&config.Camera{Name: "phone", URL: "rtsp://x"}, t.TempDir(), quiet, bus)
	srv, _, _ := newTestServerWithCatalog(t, bus, cam, t.TempDir())

	frame := []byte("\xff\xd8not really a jpeg\xff\xd9")
	cam.Live.Publish(frame)

	res, err := http.Get(srv.URL + "/live/phone")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	want := "--sloopframe\r\nContent-Type: image/jpeg\r\nContent-Length: 21\r\n\r\n" + string(frame) + "\r\n--sloopframe\r\n"
	got := make([]byte, len(want))
	done := make(chan error, 1)
	go func() {
		_, err := io.ReadFull(bufio.NewReader(res.Body), got)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the frame's closing boundary didn't arrive without a next frame")
	}
	if !bytes.Equal(got, []byte(want)) {
		t.Fatalf("stream starts with\n%q\nwant\n%q", got, want)
	}
}
