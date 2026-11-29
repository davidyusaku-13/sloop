package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/discover"
)

// exitNeedsLogin tells start.ps1 to ask for the IP Webcam login and retry.
const exitNeedsLogin = 3

// runDiscover implements "sloop discover". Credentials come from the
// SLOOP_CAMERA_USER and SLOOP_CAMERA_PASS environment variables so they
// don't show up in the process list.
func runDiscover(args []string) int {
	fs := flag.NewFlagSet("discover", flag.ExitOnError)
	port := fs.Int("port", 8080, "port the IP Webcam app listens on (Sloop Camera always uses 8554)")
	write := fs.String("write", "", "write a config file with the cameras found")
	force := fs.Bool("force", false, "overwrite the -write file if it exists")
	fs.Parse(args)

	if *write != "" && !*force {
		if _, err := os.Stat(*write); err == nil {
			fmt.Fprintf(os.Stderr, "%s already exists; add -force to replace it\n", *write)
			return 1
		}
	}

	subnets, err := discover.Subnets()
	if err != nil || len(subnets) == 0 {
		fmt.Fprintln(os.Stderr, "no local network found; is Wi-Fi or Ethernet connected?")
		return 1
	}
	names := make([]string, len(subnets))
	for i, s := range subnets {
		names[i] = s.String()
	}
	apps := []discover.App{discover.SloopCamera, discover.IPWebcam(*port)}
	fmt.Fprintf(os.Stderr, "Looking for Sloop Camera (port %d) and IP Webcam (port %d) in %s...\n",
		apps[0].Port, apps[1].Port, strings.Join(names, ", "))

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	found := discover.Scan(ctx, subnets, apps)
	if len(found) == 0 {
		fmt.Fprintln(os.Stderr, "No cameras found. On the phone, open Sloop Camera and tap \"Start streaming\"")
		fmt.Fprintln(os.Stderr, "(or IP Webcam and \"Start server\"), and make sure the phone is on the same")
		fmt.Fprintln(os.Stderr, "Wi-Fi as this computer.")
		return 1
	}

	user, pass := os.Getenv("SLOOP_CAMERA_USER"), os.Getenv("SLOOP_CAMERA_PASS")
	urls := make([]string, 0, len(found))
	needLogin := false
	for _, cam := range found {
		note := ""
		if cam.NeedsLogin {
			note = " (login required)"
			needLogin = needLogin || user == ""
		}
		fmt.Fprintf(os.Stderr, "Found %s at %s%s\n", cam.App.Name, cam.IP, note)
		if cam.NeedsLogin {
			urls = append(urls, cam.URL(user, pass))
		} else {
			urls = append(urls, cam.URL("", ""))
		}
	}
	if needLogin {
		fmt.Fprintln(os.Stderr, "Set SLOOP_CAMERA_USER and SLOOP_CAMERA_PASS to the login set in the IP Webcam app.")
		return exitNeedsLogin
	}

	if *write == "" {
		for _, u := range urls {
			fmt.Println(u)
		}
		return 0
	}
	text := config.Starter(urls)
	if _, err := config.Parse([]byte(text)); err != nil {
		fmt.Fprintln(os.Stderr, errors.Join(errors.New("generated config is invalid"), err))
		return 1
	}
	if err := os.WriteFile(*write, []byte(text), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "Wrote %s with %d camera(s)\n", *write, len(urls))
	return 0
}
