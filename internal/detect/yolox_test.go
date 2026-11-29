package detect

import (
	"image/jpeg"
	"os"
	"testing"

	"github.com/davidyusaku-13/sloop/internal/onnx"
)

// TestDetectsRealObjects needs ONNX Runtime and the model (see the onnx
// package's test) and a JPEG in SLOOP_TEST_IMAGE. It logs what it finds.
func TestDetectsRealObjects(t *testing.T) {
	lib, model, img := os.Getenv("SLOOP_ONNXRUNTIME"), os.Getenv("SLOOP_TEST_MODEL"), os.Getenv("SLOOP_TEST_IMAGE")
	if lib == "" || model == "" || img == "" {
		t.Skip("set SLOOP_ONNXRUNTIME, SLOOP_TEST_MODEL and SLOOP_TEST_IMAGE to run")
	}
	rt, err := onnx.Load(lib)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(model)
	s, err := rt.NewSession(data, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	f, _ := os.Open(img)
	defer f.Close()
	frame, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel(s, 416)
	objs, err := m.Detect(frame, 0.4)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range objs {
		t.Logf("%-12s %.2f  x %.2f y %.2f w %.2f h %.2f", o.Label, o.Score, o.X, o.Y, o.W, o.H)
	}
	if len(objs) == 0 {
		t.Error("nothing found")
	}
}
