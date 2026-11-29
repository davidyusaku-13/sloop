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

// fakeRTSP answers one DESCRIBE per connection with the given status line.
func fakeRTSP(t *testing.T, status string) int {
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
				if strings.HasPrefix(line, "DESCRIBE rtsp://") && strings.Contains(line, StreamPath) {
					conn.Write([]byte(status + "\r\nCSeq: 1\r\n\r\n"))
				}
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestProbe(t *testing.T) {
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
		port := fakeRTSP(t, tc.status)
		cam, ok := probe(context.Background(), ip, port)
		if ok != tc.found || cam.NeedsLogin != tc.needLogin {
			t.Errorf("%s: found=%v login=%v, want %v %v", tc.status, ok, cam.NeedsLogin, tc.found, tc.needLogin)
		}
	}
}

func TestScanFindsCameraOnLoopbackSubnet(t *testing.T) {
	port := fakeRTSP(t, "RTSP/1.0 200 OK")
	// 127.0.0.0/24 stands in for a home network; only 127.0.0.1 listens.
	found := Scan(context.Background(), []netip.Prefix{netip.MustParsePrefix("127.0.0.0/24")}, port)
	if len(found) != 1 || found[0].IP != "127.0.0.1" {
		t.Fatalf("got %+v", found)
	}
	if want := "rtsp://127.0.0.1:" + strconv.Itoa(port) + StreamPath; found[0].URL("", "") != want {
		t.Errorf("URL = %s, want %s", found[0].URL("", ""), want)
	}
}

func TestURLWithLogin(t *testing.T) {
	c := Camera{IP: "192.168.1.7", Port: 8080}
	if got := c.URL("me", "pw"); got != "rtsp://me:pw@192.168.1.7:8080/h264_opus.sdp" {
		t.Errorf("got %s", got)
	}
}
