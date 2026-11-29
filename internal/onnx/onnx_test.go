package onnx

import (
	"os"
	"runtime"
	"testing"
)

// TestRunsAModel needs the ONNX Runtime library and a model, which aren't
// in the repository: set SLOOP_ONNXRUNTIME to the library's path and
// SLOOP_TEST_MODEL to yolox_nano.onnx.
func TestRunsAModel(t *testing.T) {
	lib, model := os.Getenv("SLOOP_ONNXRUNTIME"), os.Getenv("SLOOP_TEST_MODEL")
	if lib == "" || model == "" {
		t.Skip("set SLOOP_ONNXRUNTIME and SLOOP_TEST_MODEL to run")
	}
	rt, err := Load(lib)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ONNX Runtime %s", rt.Version)
	data, err := os.ReadFile(model)
	if err != nil {
		t.Fatal(err)
	}
	s, err := rt.NewSession(data, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	t.Logf("inputs %v, outputs %v", s.Inputs(), s.Outputs())

	in := Tensor{Shape: []int64{1, 3, 416, 416}, Data: make([]float32, 3*416*416)}
	for i := range in.Data {
		in.Data[i] = 114
	}
	for i := range 3 { // more than once, to catch state that breaks on reuse
		// Grow the stack and collect garbage between runs. C gets plain
		// addresses, so anything it writes to must not be on a stack that
		// moves; this caught out-parameters kept on the stack.
		growStack(200)
		runtime.GC()
		out, err := s.Run(in)
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if len(out.Shape) != 3 || out.Shape[1] != 3549 || out.Shape[2] != 85 {
			t.Fatalf("run %d: output shape %v, want [1 3549 85]", i, out.Shape)
		}
	}
}

// TestSessionNamesSurviveStackGrowth loads a session in a new goroutine,
// whose small stack grows while the names are read.
func TestSessionNamesSurviveStackGrowth(t *testing.T) {
	lib, model := os.Getenv("SLOOP_ONNXRUNTIME"), os.Getenv("SLOOP_TEST_MODEL")
	if lib == "" || model == "" {
		t.Skip("set SLOOP_ONNXRUNTIME and SLOOP_TEST_MODEL to run")
	}
	rt, err := Load(lib)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(model)
	for range 5 {
		done := make(chan []string)
		go func() {
			growStack(100)
			s, err := rt.NewSession(data, 1)
			if err != nil {
				t.Error(err)
				done <- nil
				return
			}
			defer s.Close()
			done <- s.Inputs()
		}()
		if in := <-done; len(in) != 1 || in[0] != "images" {
			t.Fatalf("inputs = %q, want [images]", in)
		}
	}
}

//go:noinline
func growStack(depth int) byte {
	var pad [1024]byte
	if depth == 0 {
		return pad[0]
	}
	return growStack(depth-1) + pad[depth%len(pad)]
}
