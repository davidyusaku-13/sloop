// Package motion finds motion in a camera's frames. The detector is a port
// of Frigate's ImprovedMotionDetector (frigate/motion/improved_motion.py),
// in plain Go instead of OpenCV and NumPy.
package motion

import (
	"math"

	"github.com/davidyusaku-13/sloop/internal/config"
)

// Box is an area with motion, in pixels of the frame given to Detect.
type Box struct {
	X0, Y0, X1, Y1 int
}

// Settings are the detector's tuning values. See config.Motion.
type Settings struct {
	Threshold          int
	ContourArea        int
	FrameHeight        int
	FrameAlpha         float64
	LightningThreshold float64
	ImproveContrast    bool
	// Masks are polygons, in shares of the frame, where motion is ignored.
	Masks [][]config.Point
}

const (
	// calibrationAlpha is how fast the background follows the frame while
	// calibrating, as in Frigate.
	calibrationAlpha = 0.2
	// contrastHistory is how many frames the contrast stretch averages over.
	contrastHistory = 50
	// persistFrames is how many frames in a row with motion it takes before
	// the moving thing starts to blend into the background.
	persistFrames = 10
)

// Detector keeps a running average of the scene and reports what differs
// from it. It is not safe for concurrent use.
type Detector struct {
	s Settings

	srcW, srcH int // the frame size the boxes are in
	w, h       int // the scaled-down size motion is checked at
	factor     float64

	avg         []float32
	calibrating bool
	motionCount int

	contrast       [contrastHistory][2]uint8
	contrastIndex  int
	contrastSeeded bool

	// masked lists the pixels of the scaled-down frame that masks cover.
	masked []int

	// scratch buffers, reused between frames
	small, blurred, tmp, thresh, dilated []uint8
	labels                               []int32
}

// NewDetector returns a detector for frames of srcW by srcH pixels.
func NewDetector(s Settings, srcW, srcH int) *Detector {
	h := s.FrameHeight
	if h > srcH {
		h = srcH
	}
	w := h * srcW / srcH
	d := &Detector{s: s, srcW: srcW, srcH: srcH, w: w, h: h, factor: float64(srcH) / float64(h)}
	n := w * h
	d.avg = make([]float32, n)
	d.small = make([]uint8, n)
	d.blurred = make([]uint8, n)
	d.tmp = make([]uint8, n)
	d.thresh = make([]uint8, n)
	d.dilated = make([]uint8, n)
	d.labels = make([]int32, n)
	for i := range d.contrast {
		d.contrast[i] = [2]uint8{0, 255}
	}
	d.masked = maskedPixels(s.Masks, srcW, srcH, w, h)
	d.calibrating = true
	return d
}

// maskedPixels returns the indexes of the w by h pixels that masks cover
// entirely. Like Frigate, it fills the polygons at the source size and
// shrinks that with area averaging (cv2.INTER_AREA), so a pixel only
// partly covered stays in.
func maskedPixels(masks [][]config.Point, srcW, srcH, w, h int) []int {
	if len(masks) == 0 {
		return nil
	}
	full := make([]bool, srcW*srcH)
	for _, poly := range masks {
		fillPolygon(full, srcW, srcH, poly)
	}
	sx, sy := float64(srcW)/float64(w), float64(srcH)/float64(h)
	var out []int
	for y := range h {
		y0, y1 := int(float64(y)*sy), min(srcH, int(math.Ceil(float64(y+1)*sy)))
		for x := range w {
			x0, x1 := int(float64(x)*sx), min(srcW, int(math.Ceil(float64(x+1)*sx)))
			all := true
			for yy := y0; yy < y1 && all; yy++ {
				for xx := x0; xx < x1; xx++ {
					if !full[yy*srcW+xx] {
						all = false
						break
					}
				}
			}
			if all {
				out = append(out, y*w+x)
			}
		}
	}
	return out
}

// fillPolygon marks the pixels whose centres are inside poly, with the
// corners placed at int(share * size) as Frigate's add_mask does.
func fillPolygon(img []bool, w, h int, poly []config.Point) {
	xs := make([]float64, len(poly))
	ys := make([]float64, len(poly))
	for i, p := range poly {
		xs[i], ys[i] = float64(int(p.X*float64(w))), float64(int(p.Y*float64(h)))
	}
	for py := range h {
		cy := float64(py) + 0.5
		for px := range w {
			cx := float64(px) + 0.5
			in := false
			for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
				if (ys[i] > cy) != (ys[j] > cy) && cx < (xs[j]-xs[i])*(cy-ys[i])/(ys[j]-ys[i])+xs[i] {
					in = !in
				}
			}
			if in {
				img[py*w+px] = true
			}
		}
	}
}

// Calibrating reports whether the detector is still learning the scene,
// at start or after a sudden change of light. Boxes found meanwhile don't
// mean motion.
func (d *Detector) Calibrating() bool { return d.calibrating }

// Size is the frame size the detector was made for.
func (d *Detector) Size() (w, h int) { return d.srcW, d.srcH }

// Detect returns the areas of gray (srcW by srcH bytes, row stride stride)
// that differ from the background.
func (d *Detector) Detect(gray []uint8, stride int) []Box {
	d.resize(gray, stride)
	if d.s.ImproveContrast {
		d.improveContrast()
	}
	// Masked pixels are set to 0, which is what the background starts as,
	// after the contrast stretch, as Frigate does.
	for _, i := range d.masked {
		d.small[i] = 0
	}
	gaussian3(d.small, d.blurred, d.tmp, d.w, d.h)
	frame := d.blurred

	// Compare with the background and keep what changed enough.
	thr := uint8(d.s.Threshold)
	for i, v := range frame {
		bg := d.avg[i]
		// convertScaleAbs: round and saturate to a byte.
		b := uint8(math.Min(255, math.Round(math.Abs(float64(bg)))))
		diff := v - b
		if b > v {
			diff = b - v
		}
		if diff > thr {
			d.thresh[i] = 255
		} else {
			d.thresh[i] = 0
		}
	}
	dilate3(d.thresh, d.dilated, d.w, d.h)

	var boxes []Box
	total := 0.0
	for _, b := range d.blobs() {
		total += b.area
		if b.area > float64(d.s.ContourArea) {
			boxes = append(boxes, Box{
				X0: int(float64(b.x0) * d.factor),
				Y0: int(float64(b.y0) * d.factor),
				X1: int(float64(b.x1+1) * d.factor),
				Y1: int(float64(b.y1+1) * d.factor),
			})
		}
	}
	pct := total / float64(d.w*d.h)

	// Calibrated once less than 5% of the frame differs in 4 areas or fewer.
	if pct < 0.05 && len(boxes) <= 4 {
		d.calibrating = false
	}
	// Most of the frame changing at once is light, not motion.
	if d.calibrating || pct > d.s.LightningThreshold {
		d.calibrating = true
	}

	alpha := d.s.FrameAlpha
	if d.calibrating {
		alpha = calibrationAlpha
	}
	if len(boxes) > 0 {
		// Only learn a change into the background once it has lasted.
		d.motionCount++
		if d.motionCount >= persistFrames {
			d.accumulate(frame, alpha)
		}
	} else {
		d.accumulate(frame, alpha)
		d.motionCount = 0
	}
	return boxes
}

func (d *Detector) accumulate(frame []uint8, alpha float64) {
	a := float32(alpha)
	for i, v := range frame {
		d.avg[i] = (1-a)*d.avg[i] + a*float32(v)
	}
}

// resize scales gray into d.small with nearest-neighbour sampling, like
// cv2.INTER_NEAREST.
func (d *Detector) resize(gray []uint8, stride int) {
	for y := 0; y < d.h; y++ {
		sy := y * d.srcH / d.h
		row := gray[sy*stride:]
		out := d.small[y*d.w : (y+1)*d.w]
		for x := range out {
			out[x] = row[x*d.srcW/d.w]
		}
	}
}

// improveContrast stretches the 4th to 96th percentile of brightness to the
// full range, averaged over recent frames so it doesn't jump.
func (d *Detector) improveContrast() {
	var hist [256]int
	for _, v := range d.small {
		hist[v]++
	}
	lo, hi := percentile(&hist, len(d.small), 4), percentile(&hist, len(d.small), 96)
	if lo >= hi {
		return // a single color; nothing to stretch
	}
	if !d.contrastSeeded {
		// Frigate starts the history at 0-255, so the stretch drifts for the
		// first 50 frames and that drift reads as motion once calibrated.
		// Starting from the first real values avoids the false start.
		for i := range d.contrast {
			d.contrast[i] = [2]uint8{lo, hi}
		}
		d.contrastSeeded = true
	}
	d.contrast[d.contrastIndex] = [2]uint8{lo, hi}
	d.contrastIndex = (d.contrastIndex + 1) % contrastHistory
	var sumLo, sumHi float64
	for _, c := range d.contrast {
		sumLo += float64(c[0])
		sumHi += float64(c[1])
	}
	minV, maxV := sumLo/contrastHistory, sumHi/contrastHistory
	if maxV <= minV {
		return
	}
	scale := 255 / (maxV - minV)
	for i, v := range d.small {
		f := math.Min(math.Max(float64(v), minV), maxV)
		d.small[i] = uint8((f - minV) * scale)
	}
}

// percentile returns the p-th percentile of n values counted in hist, using
// linear interpolation between ranks like numpy.percentile.
func percentile(hist *[256]int, n int, p float64) uint8 {
	rank := p / 100 * float64(n-1)
	lower := int(rank)
	frac := rank - float64(lower)
	at := func(k int) int {
		seen := 0
		for v, c := range hist {
			seen += c
			if seen > k {
				return v
			}
		}
		return 255
	}
	a := at(lower)
	if frac == 0 || lower+1 >= n {
		return uint8(a)
	}
	b := at(lower + 1)
	return uint8(float64(a) + frac*float64(b-a))
}

// gaussian3 blurs src into dst with a 3x3 Gaussian (sigma 1, radius 1, as
// scipy's gaussian_filter with radius=1), mirroring at the edges.
func gaussian3(src, dst, tmp []uint8, w, h int) {
	const k0, k1 = 0.45186276, 0.27406862 // exp(-x²/2), normalized
	at := func(i, n int) int {
		if i < 0 {
			return 0
		}
		if i >= n {
			return n - 1
		}
		return i
	}
	for y := 0; y < h; y++ {
		row := src[y*w : (y+1)*w]
		for x := 0; x < w; x++ {
			v := k1*float64(row[at(x-1, w)]) + k0*float64(row[x]) + k1*float64(row[at(x+1, w)])
			tmp[y*w+x] = uint8(v + 0.5)
		}
	}
	for y := 0; y < h; y++ {
		up, down := tmp[at(y-1, h)*w:], tmp[at(y+1, h)*w:]
		mid := tmp[y*w:]
		for x := 0; x < w; x++ {
			v := k1*float64(up[x]) + k0*float64(mid[x]) + k1*float64(down[x])
			dst[y*w+x] = uint8(v + 0.5)
		}
	}
}

// dilate3 grows set pixels by one in every direction (a 3x3 square), like
// cv2.dilate with the default kernel.
func dilate3(src, dst []uint8, w, h int) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var v uint8
			for dy := -1; dy <= 1 && v == 0; dy++ {
				yy := y + dy
				if yy < 0 || yy >= h {
					continue
				}
				for dx := -1; dx <= 1; dx++ {
					xx := x + dx
					if xx >= 0 && xx < w && src[yy*w+xx] != 0 {
						v = 255
						break
					}
				}
			}
			dst[y*w+x] = v
		}
	}
}

type blob struct {
	x0, y0, x1, y1 int
	area           float64
}

// blobs finds the 8-connected areas of d.dilated. Each area is what
// cv2.findContours with RETR_EXTERNAL outlines: its area is the polygon
// through the centres of its edge pixels (Pick's theorem: count - edge/2 - 1),
// the same as cv2.contourArea gives for that outline.
func (d *Detector) blobs() []blob {
	w, h := d.w, d.h
	img := d.dilated
	for i := range d.labels {
		d.labels[i] = 0
	}
	var out []blob
	var stack []int
	next := int32(0)
	set := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h && img[y*w+x] != 0 }
	for start, v := range img {
		if v == 0 || d.labels[start] != 0 {
			continue
		}
		next++
		b := blob{x0: w, y0: h, x1: -1, y1: -1}
		count, edge := 0, 0
		stack = append(stack[:0], start)
		d.labels[start] = next
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			x, y := i%w, i/w
			count++
			b.x0, b.x1 = min(b.x0, x), max(b.x1, x)
			b.y0, b.y1 = min(b.y0, y), max(b.y1, y)
			if !set(x-1, y) || !set(x+1, y) || !set(x, y-1) || !set(x, y+1) {
				edge++
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					xx, yy := x+dx, y+dy
					if (dx != 0 || dy != 0) && set(xx, yy) && d.labels[yy*w+xx] == 0 {
						d.labels[yy*w+xx] = next
						stack = append(stack, yy*w+xx)
					}
				}
			}
		}
		b.area = math.Max(0, float64(count)-float64(edge)/2-1)
		out = append(out, b)
	}
	return out
}
