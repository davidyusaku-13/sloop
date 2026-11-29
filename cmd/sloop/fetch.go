package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/davidyusaku-13/sloop/internal/config"
	"github.com/davidyusaku-13/sloop/internal/detect"
	"github.com/davidyusaku-13/sloop/internal/onnx"
)

// The files object detection needs, pinned by checksum. ONNX Runtime comes
// from Microsoft's NuGet package, which holds the library for every
// platform; YOLOX-Nano (Apache-2.0) from Megvii's release.
const (
	ortVersion = "1.32.0"
	ortURL     = "https://api.nuget.org/v3-flatcontainer/microsoft.ml.onnxruntime/" + ortVersion +
		"/microsoft.ml.onnxruntime." + ortVersion + ".nupkg"
	ortSHA256 = "a9150bc2992cbbb6722070da9910e1ffa989a8bfc67bdd5bb8e745ca755641db"
	ortSizeMB = 184

	modelURL    = "https://github.com/Megvii-BaseDetection/YOLOX/releases/download/0.1.1rc0/yolox_nano.onnx"
	modelSHA256 = "c789161ed43c8269fcd4e67c67eeeb4e80c622da2eb296a20bc6007bd18a0b7d"
)

// libDir is where "sloop fetch" puts ONNX Runtime, relative to the working
// directory.
const libDir = "lib"

// ortPackagePath returns the library's path inside the NuGet package for
// this system, or "" when ONNX Runtime has no build for it.
func ortPackagePath() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "runtimes/win-x64/native/onnxruntime.dll"
	case "windows/arm64":
		return "runtimes/win-arm64/native/onnxruntime.dll"
	case "linux/amd64":
		return "runtimes/linux-x64/native/libonnxruntime.so"
	case "linux/arm64":
		return "runtimes/linux-arm64/native/libonnxruntime.so"
	case "darwin/arm64":
		return "runtimes/osx-arm64/native/libonnxruntime.dylib"
	}
	return ""
}

// runFetch implements "sloop fetch": it downloads ONNX Runtime and the
// default model, so object detection works.
func runFetch(args []string) int {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	fs.Parse(args)
	if p, ok := findRuntime(""); ok {
		fmt.Fprintf(os.Stderr, "ONNX Runtime is already at %s\n", p)
	} else if err := fetchRuntime(); err != nil {
		fmt.Fprintln(os.Stderr, "ONNX Runtime:", err)
		return 1
	}
	if err := ensureModel(config.DefaultModel); err != nil {
		fmt.Fprintln(os.Stderr, "model:", err)
		return 1
	}
	fmt.Fprintln(os.Stderr, "Object detection is ready.")
	return 0
}

func fetchRuntime() error {
	inPkg := ortPackagePath()
	if inPkg == "" {
		return fmt.Errorf("ONNX Runtime has no build for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	fmt.Fprintf(os.Stderr, "Downloading ONNX Runtime %s (%d MB, once)...\n", ortVersion, ortSizeMB)
	tmp, err := os.CreateTemp("", "onnxruntime-*.nupkg")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := download(ortURL, ortSHA256, tmp); err != nil {
		return err
	}
	info, err := tmp.Stat()
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(tmp, info.Size())
	if err != nil {
		return fmt.Errorf("read the package: %w", err)
	}
	if err := os.MkdirAll(libDir, 0o755); err != nil {
		return err
	}
	// The library, and Microsoft's license and notices, which its MIT
	// license asks to keep with it.
	files := map[string]string{
		inPkg:                   filepath.Join(libDir, onnx.LibraryName),
		"LICENSE":               filepath.Join(libDir, "onnxruntime-LICENSE.txt"),
		"ThirdPartyNotices.txt": filepath.Join(libDir, "onnxruntime-ThirdPartyNotices.txt"),
	}
	for _, f := range zr.File {
		dest, ok := files[f.Name]
		if !ok {
			continue
		}
		if err := extract(f, dest); err != nil {
			return err
		}
		delete(files, f.Name)
	}
	if _, missing := files[inPkg]; missing {
		return fmt.Errorf("%s isn't in the package", inPkg)
	}
	fmt.Fprintf(os.Stderr, "ONNX Runtime is at %s\n", filepath.Join(libDir, onnx.LibraryName))
	return nil
}

func extract(f *zip.File, dest string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	return writeAtomic(dest, r)
}

// ensureModel downloads the default model to path when it's missing. Other
// paths must already exist.
func ensureModel(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if path != config.DefaultModel {
		return fmt.Errorf("%s doesn't exist", path)
	}
	fmt.Fprintln(os.Stderr, "Downloading the YOLOX-Nano model (4 MB, once)...")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := download(modelURL, modelSHA256, tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// download writes url to w and checks it against sha256Hex.
func download(url, sha256Hex string, w io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "sloop/"+version)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, res.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(w, h), res.Body); err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sha256Hex {
		return fmt.Errorf("download %s: checksum %s doesn't match the expected %s", url, got, sha256Hex)
	}
	return nil
}

func writeAtomic(dest string, r io.Reader) error {
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".extract-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

// findRuntime looks for the ONNX Runtime library: at configured when set,
// otherwise next to the sloop executable (release packages), then in lib/.
func findRuntime(configured string) (string, bool) {
	if configured != "" {
		_, err := os.Stat(configured)
		return configured, err == nil
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), onnx.LibraryName))
	}
	candidates = append(candidates, filepath.Join(libDir, onnx.LibraryName))
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			abs, err := filepath.Abs(p)
			if err != nil {
				abs = p
			}
			return abs, true
		}
	}
	return "", false
}

// errNoDetection explains why object detection is off. The rest of Sloop
// runs without it.
var errNoDetection = errors.New("object detection is off")

// loadModel prepares object detection for cameras that want it, or returns
// an error that says what's missing.
func loadModel(cfg *config.Config, log *slog.Logger) (*detect.Model, error) {
	lib, ok := findRuntime(cfg.Detector.Runtime)
	if !ok {
		if cfg.Detector.Runtime != "" {
			return nil, fmt.Errorf("%w: detector.runtime %s doesn't exist", errNoDetection, cfg.Detector.Runtime)
		}
		return nil, fmt.Errorf("%w: ONNX Runtime isn't installed; run \"sloop fetch\" to download it (%d MB, once)", errNoDetection, ortSizeMB)
	}
	if err := ensureModel(cfg.Detector.Model); err != nil {
		return nil, fmt.Errorf("%w: %v", errNoDetection, err)
	}
	rt, err := onnx.Load(lib)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errNoDetection, err)
	}
	data, err := os.ReadFile(cfg.Detector.Model)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errNoDetection, err)
	}
	s, err := rt.NewSession(data, cfg.Detector.Threads)
	if err != nil {
		return nil, fmt.Errorf("%w: load %s: %v", errNoDetection, cfg.Detector.Model, err)
	}
	log.Info("object detection ready", "onnxruntime", rt.Version, "model", cfg.Detector.Model, "threads", cfg.Detector.Threads)
	return detect.NewModel(s, cfg.Detector.InputSize), nil
}
