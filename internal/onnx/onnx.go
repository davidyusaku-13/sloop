// Package onnx runs ONNX models through Microsoft's ONNX Runtime, loaded
// at run time without cgo: the C API is a table of function pointers, which
// purego calls directly. Only what Sloop needs is bound: a session made from
// model bytes, and float32 tensors in and out.
package onnx

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// apiVersion is the ORT_API_VERSION of the headers the function indexes
// below were read from (ONNX Runtime 1.32). Newer libraries still serve it.
const apiVersion = 32

// Indexes into the OrtApi function table, from onnxruntime_c_api.h.
const (
	fnGetErrorMessage                = 2
	fnCreateEnv                      = 3
	fnDisableTelemetryEvents         = 6
	fnCreateSessionFromArray         = 8
	fnRun                            = 9
	fnCreateSessionOptions           = 10
	fnSetSessionGraphOptimizationLvl = 23
	fnSetIntraOpNumThreads           = 24
	fnSetInterOpNumThreads           = 25
	fnSessionGetInputCount           = 30
	fnSessionGetOutputCount          = 31
	fnSessionGetInputName            = 36
	fnSessionGetOutputName           = 37
	fnCreateTensorWithDataAsOrtValue = 49
	fnGetTensorMutableData           = 51
	fnGetDimensionsCount             = 61
	fnGetDimensions                  = 62
	fnGetTensorTypeAndShape          = 65
	fnCreateCpuMemoryInfo            = 69
	fnAllocatorFree                  = 76
	fnGetAllocatorWithDefaultOptions = 78
	fnReleaseEnv                     = 92
	fnReleaseStatus                  = 93
	fnReleaseMemoryInfo              = 94
	fnReleaseSession                 = 95
	fnReleaseValue                   = 96
	fnReleaseTensorTypeAndShapeInfo  = 99
	fnReleaseSessionOptions          = 100
)

const (
	loggingWarning      = 2  // ORT_LOGGING_LEVEL_WARNING
	graphOptimizeAll    = 99 // ORT_ENABLE_ALL
	deviceAllocator     = 0  // OrtDeviceAllocator
	memTypeDefault      = 0  // OrtMemTypeDefault
	tensorElementFloat  = 1  // ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT
	pointerSize         = unsafe.Sizeof(uintptr(0))
	maxDimensionsToRead = 8
)

// Runtime is a loaded ONNX Runtime library.
type Runtime struct {
	api     uintptr // const OrtApi*
	env     uintptr
	mem     uintptr // CPU memory info for input tensors
	alloc   uintptr // the default allocator, for names ONNX Runtime returns
	Version string
}

var (
	loadOnce sync.Once
	loaded   *Runtime
	loadErr  error
)

// Load opens the ONNX Runtime library at path. The library stays loaded
// for the life of the process, so later calls return the same Runtime.
func Load(path string) (*Runtime, error) {
	loadOnce.Do(func() { loaded, loadErr = load(path) })
	return loaded, loadErr
}

func load(path string) (*Runtime, error) {
	lib, err := openLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("load ONNX Runtime from %s: %w", path, err)
	}
	getBase, err := symbol(lib, "OrtGetApiBase")
	if err != nil {
		return nil, fmt.Errorf("%s isn't ONNX Runtime: %w", path, err)
	}
	base, _, _ := purego.SyscallN(getBase)
	if base == 0 {
		return nil, errors.New("OrtGetApiBase returned nothing")
	}
	// struct OrtApiBase { GetApi; GetVersionString; }
	getAPI := *(*uintptr)(cPtr(base))
	getVersion := *(*uintptr)(cPtr(base + pointerSize))
	r := &Runtime{}
	if v, _, _ := purego.SyscallN(getVersion); v != 0 {
		r.Version = goString(v)
	}
	r.api, _, _ = purego.SyscallN(getAPI, apiVersion)
	if r.api == 0 {
		return nil, fmt.Errorf("ONNX Runtime %s is older than 1.%d, which Sloop needs", r.Version, apiVersion)
	}

	logID := cString("sloop")
	if err := r.call(fnCreateEnv, loggingWarning, ptr(&logID[0]), ptr(&r.env)); err != nil {
		return nil, err
	}
	r.call(fnDisableTelemetryEvents, r.env) // best effort
	if err := r.call(fnCreateCpuMemoryInfo, deviceAllocator, memTypeDefault, ptr(&r.mem)); err != nil {
		return nil, err
	}
	if err := r.call(fnGetAllocatorWithDefaultOptions, ptr(&r.alloc)); err != nil {
		return nil, err
	}
	return r, nil
}

// fn returns the function at index i of the OrtApi table.
func (r *Runtime) fn(i int) uintptr {
	return *(*uintptr)(cPtr(r.api + uintptr(i)*pointerSize))
}

// call runs an OrtApi function that returns an OrtStatus*, turning a
// non-null status into an error.
func (r *Runtime) call(i int, args ...uintptr) error {
	status, _, _ := purego.SyscallN(r.fn(i), args...)
	if status == 0 {
		return nil
	}
	msg, _, _ := purego.SyscallN(r.fn(fnGetErrorMessage), status)
	err := errors.New("onnxruntime: " + goString(msg))
	purego.SyscallN(r.fn(fnReleaseStatus), status)
	return err
}

func (r *Runtime) release(i int, p uintptr) {
	if p != 0 {
		purego.SyscallN(r.fn(i), p)
	}
}

// Session is a loaded model. Run is safe to call from one goroutine at a
// time; ONNX Runtime itself spreads the work over Threads.
type Session struct {
	rt      *Runtime
	session uintptr
	mu      sync.Mutex

	inputs, outputs   []string
	cInputs, cOutputs [][]byte  // NUL-terminated names, kept alive
	inPtrs, outPtrs   []uintptr // pointers to those names, for Run
	model             []byte    // ONNX Runtime may keep pointers into it
	pinner            runtime.Pinner
}

// NewSession loads a model. threads is how many CPU threads one inference
// may use; 0 lets ONNX Runtime decide (usually all cores).
func (r *Runtime) NewSession(model []byte, threads int) (*Session, error) {
	if len(model) == 0 {
		return nil, errors.New("empty model")
	}
	optsOut := newOut[uintptr]()
	if err := r.call(fnCreateSessionOptions, ptr(optsOut)); err != nil {
		return nil, err
	}
	opts := *optsOut
	defer r.release(fnReleaseSessionOptions, opts)
	if err := r.call(fnSetSessionGraphOptimizationLvl, opts, graphOptimizeAll); err != nil {
		return nil, err
	}
	if threads > 0 {
		if err := r.call(fnSetIntraOpNumThreads, opts, uintptr(threads)); err != nil {
			return nil, err
		}
		if err := r.call(fnSetInterOpNumThreads, opts, 1); err != nil {
			return nil, err
		}
	}

	s := &Session{rt: r, model: model}
	s.pinner.Pin(&s.model[0])
	if err := r.call(fnCreateSessionFromArray, r.env, ptr(&s.model[0]), uintptr(len(s.model)), opts, ptr(&s.session)); err != nil {
		s.pinner.Unpin()
		return nil, err
	}
	var err error
	if s.inputs, err = s.names(fnSessionGetInputCount, fnSessionGetInputName); err != nil {
		s.Close()
		return nil, err
	}
	if s.outputs, err = s.names(fnSessionGetOutputCount, fnSessionGetOutputName); err != nil {
		s.Close()
		return nil, err
	}
	s.cInputs, s.inPtrs = s.cNames(s.inputs)
	s.cOutputs, s.outPtrs = s.cNames(s.outputs)
	return s, nil
}

func (s *Session) names(countFn, nameFn int) ([]string, error) {
	n := newOut[uintptr]()
	if err := s.rt.call(countFn, s.session, ptr(n)); err != nil {
		return nil, err
	}
	out := make([]string, *n)
	for i := range out {
		p := newOut[uintptr]()
		if err := s.rt.call(nameFn, s.session, uintptr(i), s.rt.alloc, ptr(p)); err != nil {
			return nil, err
		}
		out[i] = goString(*p)
		s.rt.call(fnAllocatorFree, s.rt.alloc, *p)
	}
	return out, nil
}

func (s *Session) cNames(names []string) ([][]byte, []uintptr) {
	bufs := make([][]byte, len(names))
	ptrs := make([]uintptr, len(names))
	for i, n := range names {
		bufs[i] = cString(n)
		s.pinner.Pin(&bufs[i][0])
		ptrs[i] = ptr(&bufs[i][0])
	}
	if len(ptrs) > 0 {
		s.pinner.Pin(&ptrs[0])
	}
	return bufs, ptrs
}

// Inputs and Outputs are the model's tensor names.
func (s *Session) Inputs() []string  { return s.inputs }
func (s *Session) Outputs() []string { return s.outputs }

// Tensor is a float32 tensor.
type Tensor struct {
	Shape []int64
	Data  []float32
}

// Run feeds one float32 input tensor to the model and returns its first
// output.
func (s *Session) Run(in Tensor) (Tensor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.inputs) != 1 || len(s.outputs) == 0 {
		return Tensor{}, fmt.Errorf("model has %d inputs and %d outputs; Sloop needs 1 input", len(s.inputs), len(s.outputs))
	}
	n := int64(1)
	for _, d := range in.Shape {
		n *= d
	}
	if n != int64(len(in.Data)) || n == 0 {
		return Tensor{}, fmt.Errorf("shape %v doesn't match %d values", in.Shape, len(in.Data))
	}

	var pin runtime.Pinner
	defer pin.Unpin()
	pin.Pin(&in.Data[0])
	pin.Pin(&in.Shape[0])

	r := s.rt
	input := newOut[uintptr]() // also the one-element array of inputs Run takes
	if err := r.call(fnCreateTensorWithDataAsOrtValue, r.mem, ptr(&in.Data[0]), uintptr(len(in.Data)*4),
		ptr(&in.Shape[0]), uintptr(len(in.Shape)), tensorElementFloat, ptr(input)); err != nil {
		return Tensor{}, err
	}
	defer r.release(fnReleaseValue, *input)

	// Only the first output is read, so only it is asked for.
	output := newOut[uintptr]()
	if err := r.call(fnRun, s.session, 0, ptr(&s.inPtrs[0]), ptr(input), 1,
		ptr(&s.outPtrs[0]), 1, ptr(output)); err != nil {
		return Tensor{}, err
	}
	defer r.release(fnReleaseValue, *output)
	return r.readFloats(*output)
}

func (r *Runtime) readFloats(value uintptr) (Tensor, error) {
	infoOut := newOut[uintptr]()
	if err := r.call(fnGetTensorTypeAndShape, value, ptr(infoOut)); err != nil {
		return Tensor{}, err
	}
	info := *infoOut
	defer r.release(fnReleaseTensorTypeAndShapeInfo, info)
	dimsOut := newOut[uintptr]()
	if err := r.call(fnGetDimensionsCount, info, ptr(dimsOut)); err != nil {
		return Tensor{}, err
	}
	dims := *dimsOut
	if dims == 0 || dims > maxDimensionsToRead {
		return Tensor{}, fmt.Errorf("output has %d dimensions", dims)
	}
	shape := make([]int64, dims)
	if err := r.call(fnGetDimensions, info, ptr(&shape[0]), dims); err != nil {
		return Tensor{}, err
	}
	n := int64(1)
	for _, d := range shape {
		n *= d
	}
	dataOut := newOut[uintptr]()
	if err := r.call(fnGetTensorMutableData, value, ptr(dataOut)); err != nil {
		return Tensor{}, err
	}
	data := *dataOut
	out := make([]float32, n)
	copy(out, unsafe.Slice((*float32)(cPtr(data)), n))
	return Tensor{Shape: shape, Data: out}, nil
}

// Close frees the session.
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rt.release(fnReleaseSession, s.session)
	s.session = 0
	s.pinner.Unpin()
}

// cString returns s with a NUL at the end, on the heap (see ptr).
//
//go:noinline
func cString(s string) []byte { return append([]byte(s), 0) }

// ptr passes the address of a Go value to C. The value must be on the heap
// (see newOut), never a local variable: a goroutine's stack moves when it
// grows, and C, holding a plain number, would write to the old place. The
// caller keeps the value alive, and pinned when C holds on to it, for as
// long as C uses it.
func ptr[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

// newOut allocates a value on the heap for C to write a result into. It
// isn't inlined so the compiler can't turn it back into a stack variable.
//
//go:noinline
func newOut[T any]() *T { return new(T) }

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	n := 0
	for *(*byte)(cPtr(p + uintptr(n))) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(cPtr(p)), n))
}

// cPtr turns an address ONNX Runtime returned into a pointer. The memory
// belongs to C, so Go's garbage collector never moves or frees it, which is
// the case go vet can't see when it warns about uintptr conversions.
func cPtr(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}
