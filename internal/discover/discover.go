// Package discover finds phone cameras on the local network.
//
// It currently looks for the Android IP Webcam app: it scans the /24 subnet of
// each local network adapter for an open port (8080 by default), then asks
// each open port for IP Webcam's RTSP stream.
package discover

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// StreamPath is the RTSP path IP Webcam serves (H.264 video, Opus audio).
const StreamPath = "/h264_opus.sdp"

const (
	dialTimeout = 400 * time.Millisecond
	rtspTimeout = 2 * time.Second
	workers     = 64
)

type Camera struct {
	IP string
	// NeedsLogin is true when the app has a username and password set.
	NeedsLogin bool
	Port       int
}

// URL returns the camera's RTSP URL, with credentials when given. Special
// characters in the credentials are escaped.
func (c Camera) URL(user, pass string) string {
	u := url.URL{Scheme: "rtsp", Host: net.JoinHostPort(c.IP, strconv.Itoa(c.Port)), Path: StreamPath}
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

// Scan probes every host in subnets on port and returns the IP Webcam
// cameras it finds, sorted by IP.
func Scan(ctx context.Context, subnets []netip.Prefix, port int) []Camera {
	hosts := make(chan netip.Addr)
	var (
		mu    sync.Mutex
		found []Camera
		wg    sync.WaitGroup
	)
	for range workers {
		wg.Go(func() {
			for ip := range hosts {
				if cam, ok := probe(ctx, ip, port); ok {
					mu.Lock()
					found = append(found, cam)
					mu.Unlock()
				}
			}
		})
	}
feed:
	for _, prefix := range subnets {
		for ip := prefix.Addr().Next(); prefix.Contains(ip); ip = ip.Next() {
			if isBroadcast(ip, prefix) {
				break
			}
			select {
			case hosts <- ip:
			case <-ctx.Done():
				break feed
			}
		}
	}
	close(hosts)
	wg.Wait()
	slices.SortFunc(found, func(a, b Camera) int {
		return netip.MustParseAddr(a.IP).Compare(netip.MustParseAddr(b.IP))
	})
	return found
}

func isBroadcast(ip netip.Addr, prefix netip.Prefix) bool {
	return !prefix.Contains(ip.Next())
}

func probe(ctx context.Context, ip netip.Addr, port int) (Camera, bool) {
	addr := netip.AddrPortFrom(ip, uint16(port)).String()
	d := net.Dialer{Timeout: dialTimeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Camera{}, false
	}
	defer conn.Close()

	status, err := rtspDescribe(conn, fmt.Sprintf("rtsp://%s%s", addr, StreamPath))
	if err != nil {
		return Camera{}, false
	}
	cam := Camera{IP: ip.String(), Port: port}
	switch status {
	case 200:
		return cam, true
	case 401:
		cam.NeedsLogin = true
		return cam, true
	}
	return Camera{}, false
}

// rtspDescribe sends an RTSP DESCRIBE request and returns the status code.
func rtspDescribe(conn net.Conn, url string) (int, error) {
	conn.SetDeadline(time.Now().Add(rtspTimeout))
	req := "DESCRIBE " + url + " RTSP/1.0\r\nCSeq: 1\r\nAccept: application/sdp\r\nUser-Agent: sloop\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		return 0, err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return 0, err
	}
	return parseStatus(line)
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
