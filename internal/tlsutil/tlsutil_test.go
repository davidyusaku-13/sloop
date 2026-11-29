package tlsutil

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSelfSignedReusesAndRenews(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tls")
	now := time.Now()
	hosts := []string{"localhost", "127.0.0.1", "192.168.1.10"}

	first, created, err := SelfSigned(dir, hosts, now)
	if err != nil || !created {
		t.Fatalf("first call: created=%v err=%v", created, err)
	}
	leaf, _ := x509.ParseCertificate(first.Certificate[0])
	if err := leaf.VerifyHostname("192.168.1.10"); err != nil {
		t.Errorf("certificate doesn't cover the LAN IP: %v", err)
	}

	if _, created, _ := SelfSigned(dir, hosts, now); created {
		t.Error("an existing, valid certificate should be reused")
	}
	if _, created, _ := SelfSigned(dir, append(hosts, "192.168.1.99"), now); !created {
		t.Error("a new IP address should produce a new certificate")
	}
	if _, created, _ := SelfSigned(dir, hosts, now.Add(certValidity-renewBefore/2)); !created {
		t.Error("a certificate close to expiring should be replaced")
	}
}

func TestLocalIPsAreIPv4(t *testing.T) {
	for _, ip := range LocalIPs() {
		if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
			t.Errorf("%s is not an IPv4 address", ip)
		}
	}
}

func TestFingerprintFormat(t *testing.T) {
	pair, _, err := SelfSigned(t.TempDir(), []string{"localhost"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(pair.Certificate[0])
	fp := Fingerprint(leaf)
	if len(fp) != 32*3-1 || strings.Count(fp, ":") != 31 {
		t.Errorf("fingerprint %q isn't 32 colon-separated bytes", fp)
	}
}

func TestListenerServesTLSAndRedirectsHTTP(t *testing.T) {
	pair, _, err := SelfSigned(t.TempDir(), []string{"127.0.0.1"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ln := NewListener(inner, &tls.Config{Certificates: []tls.Certificate{pair}})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "secure="+map[bool]string{true: "yes", false: "no"}[r.TLS != nil])
	})}
	go srv.Serve(ln)
	defer srv.Close()
	addr := inner.Addr().String()

	// HTTPS works. The test trusts the self-signed certificate explicitly.
	pool := x509.NewCertPool()
	leaf, _ := x509.ParseCertificate(pair.Certificate[0])
	pool.AddCert(leaf)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}
	resp, err := client.Get("https://" + addr + "/x")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "secure=yes" {
		t.Errorf("https body = %q", body)
	}

	// Plain HTTP on the same port gets a redirect to https.
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err = noRedirect.Get("http://" + addr + "/live/phone?x=1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusPermanentRedirect || resp.Header.Get("Location") != "https://"+addr+"/live/phone?x=1" {
		t.Errorf("http: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
}
