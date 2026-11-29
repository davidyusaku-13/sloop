package discover

import (
	"bufio"
	"context"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"testing"
)

// fakeRTSP answers a DESCRIBE for path with status, and with a Server header
// when server isn't empty. It returns the port it listens on.
func fakeRTSP(t *testing.T, path, status, server string) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				line, _ := bufio.NewReader(conn).ReadString('\n')
				if !strings.HasPrefix(line, "DESCRIBE rtsp://") || !strings.Contains(line, path+" ") {
					conn.Write([]byte("RTSP/1.0 404 Not Found\r\nCSeq: 1\r\n\r\n"))
					return
				}
				resp := status + "\r\nCSeq: 1\r\n"
				if server != "" {
					resp += "Server: " + server + "\r\n"
				}
				conn.Write([]byte(resp + "\r\n"))
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestProbeIPWebcam(t *testing.T) {
	ip := netip.MustParseAddr("127.0.0.1")
	cases := []struct {
		status    string
		found     bool
		needLogin bool
	}{
		{"RTSP/1.0 200 OK", true, false},
		{"RTSP/1.0 401 Unauthorized", true, true},
		{"RTSP/1.0 404 Not Found", false, false},
		{"HTTP/1.1 200 OK", false, false},
	}
	for _, tc := range cases {
		app := IPWebcam(fakeRTSP(t, "/h264_opus.sdp", tc.status, ""))
		cam, ok := probe(context.Background(), ip, app)
		if ok != tc.found || cam.NeedsLogin != tc.needLogin {
			t.Errorf("%s: found=%v login=%v, want %v %v", tc.status, ok, cam.NeedsLogin, tc.found, tc.needLogin)
		}
	}
}

func TestProbeSloopCameraChecksServer(t *testing.T) {
	ip := netip.MustParseAddr("127.0.0.1")
	cases := []struct {
		server string
		found  bool
	}{
		{"Sloop Camera", true},
		{"", false},              // some other RTSP server on 8554
		{"MediaMTX v1.9", false}, // likewise
	}
	for _, tc := range cases {
		app := SloopCamera
		app.Port = fakeRTSP(t, "/camera", "RTSP/1.0 200 OK", tc.server)
		_, ok := probe(context.Background(), ip, app)
		if ok != tc.found {
			t.Errorf("Server %q: found=%v, want %v", tc.server, ok, tc.found)
		}
	}
}

func TestScanFindsBothApps(t *testing.T) {
	sloop := SloopCamera
	sloop.Port = fakeRTSP(t, "/camera", "RTSP/1.0 200 OK", "Sloop Camera")
	webcam := IPWebcam(fakeRTSP(t, "/h264_opus.sdp", "RTSP/1.0 200 OK", ""))
	subnet := []netip.Prefix{netip.MustParsePrefix("127.0.0.0/24")}

	// 127.0.0.0/24 stands in for a home network; only 127.0.0.1 listens.
	// It answers as both apps, so it's listed once, as the first app asked.
	found := Scan(context.Background(), subnet, []App{sloop, webcam})
	if len(found) != 1 || found[0].IP != "127.0.0.1" || found[0].App.Name != "Sloop Camera" {
		t.Fatalf("got %+v, want one Sloop Camera at 127.0.0.1", found)
	}
	if want := "rtsp://127.0.0.1:" + strconv.Itoa(sloop.Port) + "/camera"; found[0].URL("", "") != want {
		t.Errorf("URL = %s, want %s", found[0].URL("", ""), want)
	}

	found = Scan(context.Background(), subnet, []App{webcam})
	if len(found) != 1 || found[0].App.Name != "IP Webcam" {
		t.Fatalf("got %+v, want IP Webcam alone", found)
	}
}

func TestURLWithLogin(t *testing.T) {
	c := Camera{IP: "192.168.1.7", App: IPWebcam(8080)}
	if got := c.URL("me", "pw"); got != "rtsp://me:pw@192.168.1.7:8080/h264_opus.sdp" {
		t.Errorf("got %s", got)
	}
}
