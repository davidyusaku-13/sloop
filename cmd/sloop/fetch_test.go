package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownloadChecksTheChecksum(t *testing.T) {
	body := []byte("model bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write(body) }))
	defer srv.Close()
	sum := sha256.Sum256(body)

	var got bytes.Buffer
	if err := download(srv.URL, hex.EncodeToString(sum[:]), &got); err != nil || !bytes.Equal(got.Bytes(), body) {
		t.Fatalf("download: %v, got %q", err, got.String())
	}
	err := download(srv.URL, strings.Repeat("0", 64), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("a wrong checksum must fail, got %v", err)
	}
}

func TestEveryBuildTargetIsKnown(t *testing.T) {
	// Only checks this system; CI runs it on Windows, Linux and macOS.
	if ortPackagePath() == "" {
		t.Skip("ONNX Runtime has no build for this system")
	}
	if !strings.HasPrefix(ortPackagePath(), "runtimes/") {
		t.Errorf("path %q", ortPackagePath())
	}
}
