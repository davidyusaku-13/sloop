// Package discover finds phone cameras on the local network.
//
// It knows two Android apps: Sloop Camera (this repository's app, in
// android/) and IP Webcam. It scans the /24 subnet of each local network
// adapter for each app's port, then asks each open port for the app's RTSP
// stream.
package discover

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/textproto"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// App is a camera app that discovery knows how to recognize.
type App struct {
	Name string
	Port int
	Path string
	// Server, when set, must appear in the RTSP Server header. It tells the
	// app apart from any other RTSP server on the same port.
	Server string
}

// SloopCamera is the Android app in android/.
var SloopCamera = App{Name: "Sloop Camera", Port: 8554, Path: "/camera", Server: "Sloop Camera"}

// IPWebcam is the IP Webcam app (H.264 video, Opus audio) on port.
func IPWebcam(port int) App {
	return App{Name: "IP Webcam", Port: port, Path: "/h264_opus.sdp"}
}

const (
	dialTimeout = 400 * time.Millisecond
	rtspTimeout = 2 * time.Second
	workers     = 64
)

type Camera struct {
	IP  string
	App App
	// NeedsLogin is true when the app has a username and password set.
	NeedsLogin bool
}

// URL returns the camera's RTSP URL, with credentials when given. Special
// characters in the credentials are escaped.
func (c Camera) URL(user, pass string) string {
	u := url.URL{Scheme: "rtsp", Host: net.JoinHostPort(c.IP, strconv.Itoa(c.App.Port)), Path: c.App.Path}
	if user != "" {
		u.User = url.UserPassword(user, pass)
	}
	return u.String()
}

// Subnets returns the /24 networks of the machine's active private IPv4
// adapters. Larger networks are narrowed to the /24 containing this machine,
// so a scan stays at 254 addresses per adapter.
func Subnets() ([]netip.Prefix, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var out []netip.Prefix
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip, ok := netip.AddrFromSlice(ipnet.IP)
			if !ok {
				continue
			}
			ip = ip.Unmap()
			if !ip.Is4() || !ip.IsPrivate() {
				continue
			}
			ones, _ := ipnet.Mask.Size()
			prefix := netip.PrefixFrom(ip, max(ones, 24)).Masked()
			if !slices.Contains(out, prefix) {
				out = append(out, prefix)
			}
		}
	}
	return out, nil
}

// Scan probes every host in subnets for each of apps and returns the
// cameras it finds, sorted by IP. A phone that answers as more than one app
// is listed once, as the earliest of apps.
func Scan(ctx context.Context, subnets []netip.Prefix, apps []App) []Camera {
	type job struct {
		ip  netip.Addr
		app int
	}
	jobs := make(chan job)
	var (
		mu    sync.Mutex
		found = make(map[netip.Addr]Camera)
		which = make(map[netip.Addr]int) // index into apps
		wg    sync.WaitGroup
	)
	for range workers {
		wg.Go(func() {
			for j := range jobs {
				cam, ok := probe(ctx, j.ip, apps[j.app])
				if !ok {
					continue
				}
				mu.Lock()
				if prev, seen := which[j.ip]; !seen || j.app < prev {
					which[j.ip] = j.app
					found[j.ip] = cam
				}
				mu.Unlock()
			}
		})
	}
feed:
	for _, prefix := range subnets {
		for ip := prefix.Addr().Next(); prefix.Contains(ip); ip = ip.Next() {
			if isBroadcast(ip, prefix) {
				break
			}
			for i := range apps {
				select {
				case jobs <- job{ip, i}:
				case <-ctx.Done():
					break feed
				}
			}
		}
	}
	close(jobs)
	wg.Wait()
	out := make([]Camera, 0, len(found))
	for _, cam := range found {
		out = append(out, cam)
	}
	slices.SortFunc(out, func(a, b Camera) int {
		return netip.MustParseAddr(a.IP).Compare(netip.MustParseAddr(b.IP))
	})
	return out
}

func isBroadcast(ip netip.Addr, prefix netip.Prefix) bool {
	return !prefix.Contains(ip.Next())
}

func probe(ctx context.Context, ip netip.Addr, app App) (Camera, bool) {
	addr := netip.AddrPortFrom(ip, uint16(app.Port)).String()
	d := net.Dialer{Timeout: dialTimeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Camera{}, false
	}
	defer conn.Close()

	status, server, err := rtspDescribe(conn, fmt.Sprintf("rtsp://%s%s", addr, app.Path))
	if err != nil {
		return Camera{}, false
	}
	if app.Server != "" && !strings.Contains(server, app.Server) {
		return Camera{}, false
	}
	cam := Camera{IP: ip.String(), App: app}
	switch status {
	case 200:
		return cam, true
	case 401:
		cam.NeedsLogin = true
		return cam, true
	}
	return Camera{}, false
}

// rtspDescribe sends an RTSP DESCRIBE request and returns the status code
// and the Server header.
func rtspDescribe(conn net.Conn, url string) (int, string, error) {
	conn.SetDeadline(time.Now().Add(rtspTimeout))
	req := "DESCRIBE " + url + " RTSP/1.0\r\nCSeq: 1\r\nAccept: application/sdp\r\nUser-Agent: sloop\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		return 0, "", err
	}
	r := textproto.NewReader(bufio.NewReader(conn))
	line, err := r.ReadLine()
	if err != nil {
		return 0, "", err
	}
	code, err := parseStatus(line)
	if err != nil {
		return 0, "", err
	}
	// A broken header block only means there's no Server header to check.
	header, _ := r.ReadMIMEHeader()
	return code, header.Get("Server"), nil
}

func parseStatus(line string) (int, error) {
	var code int
	fields := strings.Fields(line)
	if len(fields) < 2 || !strings.HasPrefix(fields[0], "RTSP/") {
		return 0, fmt.Errorf("not an RTSP response: %q", strings.TrimSpace(line))
	}
	if _, err := fmt.Sscanf(fields[1], "%d", &code); err != nil {
		return 0, err
	}
	return code, nil
}
