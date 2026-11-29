package main

import (
	"net"
	"slices"
	"strings"
	"testing"
)

func TestOpenURLs(t *testing.T) {
	addr := &net.TCPAddr{IP: net.IPv4zero, Port: 5080}

	if got := openURLs("https", "192.168.1.5:5080", addr); !slices.Equal(got, []string{"https://192.168.1.5:5080"}) {
		t.Errorf("specific host: %v", got)
	}
	for _, listen := range []string{"0.0.0.0:5080", ":5080"} {
		got := openURLs("https", listen, addr)
		if len(got) == 0 || got[0] != "https://localhost:5080" {
			t.Errorf("%s: want localhost first, got %v", listen, got)
		}
		for _, u := range got[1:] {
			if !strings.HasPrefix(u, "https://") || strings.Contains(u, "[") {
				t.Errorf("%s: expected IPv4 URLs only, got %s", listen, u)
			}
		}
	}
}
