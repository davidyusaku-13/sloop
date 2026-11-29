package config

import (
	"fmt"
	"strconv"
	"strings"
)

// Starter returns a commented config file with one camera per URL, named
// phone, phone-2, and so on. Its output passes Parse.
func Starter(urls []string) string {
	var b strings.Builder
	b.WriteString(`# Created by "sloop discover". Edit freely; rerun discovery with start.ps1 -Discover.

server:
  # 127.0.0.1 only accepts connections from this computer. Use 0.0.0.0:5080
  # to open Sloop to other devices on your network, such as your phone.
  listen: 127.0.0.1:5080
  tls:
    # HTTPS is on by default when Sloop is open to your network, and off on
    # 127.0.0.1. Without your own certificate, Sloop makes a self-signed one
    # in sloop-tls/, so browsers warn the first time you connect.
    # enabled: true
    # cert_file: my-cert.pem
    # key_file: my-key.pem

auth:
  # Require a login. On first start Sloop creates the user "admin" and prints
  # its password once. Manage users with: sloop.exe user add|passwd|remove|list
  enabled: true

storage:
  path: recordings
  # Delete recordings older than this many days. 0 keeps everything.
  # A camera can override it with record.retain_days.
  retain_days: 3
  # Keep at least this much space free on the disk. When free space drops
  # below it, Sloop deletes the oldest recordings first.
  min_free_gb: 5
  # Cap all recordings together. 0 means no cap.
  max_size_gb: 0

cameras:
`)
	for i, u := range urls {
		name := "phone"
		if i > 0 {
			name = fmt.Sprintf("phone-%d", i+1)
		}
		fmt.Fprintf(&b, `  %s:
    url: %s
    record:
      audio: false
    live:
      fps: 15
      width: 640
`, name, strconv.Quote(u))
	}
	return b.String()
}
