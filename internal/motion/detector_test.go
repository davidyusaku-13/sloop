package motion

import (
	"testing"

	"github.com/davidyusaku-13/sloop/internal/config"
)

const testW, testH = 640, 360

var testSettings = Settings{
	Threshold:          30,
	ContourArea:        10,
	FrameHeight:        100,
	FrameAlpha:         0.01,
	LightningThreshold: 0.8,
	ImproveContrast:    true,
}

// scene returns a textured gray frame, plus a bright square at (x, y) when
// size > 0, and brightness added to every pixel.
func scene(x, y, size, brightness int) []uint8 {
	f := make([]uint8, testW*testH)
	for py := range testH {
		for px := range testW {
			v := 60 + (px/40+py/40)%2*40 + brightness // a checkerboard
			if size > 0 && px >= x && px < x+size && py >= y && py < y+size {
				v = 250
			}
			f[py*testW+px] = uint8(min(max(v, 0), 255))
		}
	}
	return f
}

func calibrated(t *testing.T) *Detector { return calibratedWith(t, testSettings) }

func calibratedWith(t *testing.T, s Settings) *Detector {
	t.Helper()
	d := NewDetector(s, testW, testH)
	still := scene(0, 0, 0, 0)
	// The contrast stretch averages the last 50 frames and starts at 0-255,
	// so it settles over the first 50, recalibrating as it goes; Frigate's
	// does the same. 30 s at 5 fps is well past that.
	for range 150 {
		d.Detect(still, testW)
	}
	if d.Calibrating() {
		t.Fatal("still calibrating after 150 frames of a still scene")
	}
	return d
}

func TestStillSceneHasNoMotion(t *testing.T) {
	d := calibrated(t)
	for range 20 {
		if boxes := d.Detect(scene(0, 0, 0, 0), testW); len(boxes) != 0 {
			t.Fatalf("motion in a still scene: %v", boxes)
		}
	}
}

func TestMovingSquareIsFound(t *testing.T) {
	d := calibrated(t)
	for step := range 5 {
		x, y := 100+step*40, 150
		boxes := d.Detect(scene(x, y, 60, 0), testW)
		if d.Calibrating() {
			t.Fatalf("step %d: a small square shouldn't count as a light change", step)
		}
		found := false
		for _, b := range boxes {
			// The box must cover the square, give or take the scaling and
			// the blur and dilation around it.
			if b.X0 <= x+8 && b.X1 >= x+60-8 && b.Y0 <= y+8 && b.Y1 >= y+60-8 &&
				b.X1-b.X0 < 60+60 && b.Y1-b.Y0 < 60+30 {
				found = true
			}
		}
		if !found {
			t.Fatalf("step %d: no box around the square at (%d,%d): %v", step, x, y, boxes)
		}
	}
}

func TestLightChangeRecalibratesInsteadOfMotion(t *testing.T) {
	// Without the contrast stretch, brighter light changes every pixel. (With
	// it, the stretch clips the change back, and the detector treats the
	// half that still differs as motion for a moment, like Frigate.)
	s := testSettings
	s.ImproveContrast = false
	d := calibratedWith(t, s)
	d.Detect(scene(0, 0, 0, 90), testW) // the lights come on
	if !d.Calibrating() {
		t.Fatal("a change across the whole frame should recalibrate")
	}
	for range 60 {
		d.Detect(scene(0, 0, 0, 90), testW)
		if !d.Calibrating() {
			return
		}
	}
	t.Fatal("didn't settle on the brighter scene")
}

func TestSquareBlobAreaMatchesContourArea(t *testing.T) {
	// A 5x5 square of pixels: OpenCV's contour runs through the centres of
	// its edge pixels, a 4x4 polygon of area 16.
	d := NewDetector(testSettings, 10, 10)
	for y := 2; y < 7; y++ {
		for x := 2; x < 7; x++ {
			d.dilated[y*d.w+x] = 255
		}
	}
	bs := d.blobs()
	if len(bs) != 1 || bs[0].area != 16 || bs[0].x0 != 2 || bs[0].x1 != 6 {
		t.Fatalf("blobs = %+v, want one of area 16 from x 2 to 6", bs)
	}
}

func TestPercentileMatchesNumpy(t *testing.T) {
	// numpy.percentile(range(100), [4, 96]) == [3.96, 95.04]; as uint8, 3 and 95.
	var hist [256]int
	for v := range 100 {
		hist[v]++
	}
	if lo, hi := percentile(&hist, 100, 4), percentile(&hist, 100, 96); lo != 3 || hi != 95 {
		t.Fatalf("percentiles = %d, %d; want 3, 95", lo, hi)
	}
}

func BenchmarkDetect(b *testing.B) {
	d := NewDetector(testSettings, testW, testH)
	f := scene(100, 100, 60, 0)
	for b.Loop() {
		d.Detect(f, testW)
	}
}

func TestMaskHidesMotionInsideIt(t *testing.T) {
	// Mask the right half of the frame.
	s := testSettings
	s.Masks = [][]config.Point{{{X: 0.5, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0.5, Y: 1}}}
	d := calibratedWith(t, s)
	for step := range 4 {
		// A square moving on the right: masked.
		if boxes := d.Detect(scene(400+step*40, 150, 60, 0), testW); len(boxes) != 0 {
			t.Fatalf("step %d: motion inside the mask: %v", step, boxes)
		}
	}
	// The same square on the left is still found.
	found := false
	for step := range 3 {
		if len(d.Detect(scene(60+step*40, 150, 60, 0), testW)) > 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("no motion outside the mask")
	}
}

func TestMaskedPixelsNeedFullCover(t *testing.T) {
	// 640x360 scales to 177x100: a scaled pixel is about 3.6 source pixels
	// wide. A mask edge through the middle of one leaves it unmasked.
	whole := [][]config.Point{{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}}
	if got := len(maskedPixels(whole, 640, 360, 177, 100)); got != 177*100 {
		t.Errorf("a full-frame mask covers %d pixels, want all %d", got, 177*100)
	}
	left := [][]config.Point{{{X: 0, Y: 0}, {X: 0.5, Y: 0}, {X: 0.5, Y: 1}, {X: 0, Y: 1}}}
	got := maskedPixels(left, 640, 360, 177, 100)
	// 320 source columns are masked: scaled columns 0-87 lie fully inside
	// (88 * 640/177 = 318.2), and column 88 reaches 321.4, past the edge.
	if len(got) != 88*100 {
		t.Errorf("left half masks %d pixels, want %d", len(got), 88*100)
	}
	if maskedPixels(nil, 640, 360, 177, 100) != nil {
		t.Error("no masks should mask nothing")
	}
}
