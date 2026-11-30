// Package detect finds objects (people, cars, animals) in frames with a
// YOLOX model run by ONNX Runtime. Pre- and post-processing follow
// Frigate's YOLOX support (frigate/util/model.py, post_process_yolox).
package detect

import (
	"image"
	"image/color"
	"math"
	"sort"
	"sync"

	"github.com/davidyusaku-13/sloop/internal/onnx"
)

// Object is one detection. Box is in shares of the frame (0 to 1).
type Object struct {
	Label string  `json:"label"`
	Score float64 `json:"score"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

const (
	// padValue fills the letterbox around the scaled frame, as YOLOX's
	// preprocessing does.
	padValue = 114
	// Frigate's YOLOX thresholds: candidates below candidateScore are
	// dropped, and boxes overlapping more than nmsOverlap are merged.
	candidateScore = 0.4
	nmsOverlap     = 0.4
	maxObjects     = 20
)

var strides = []int{8, 16, 32}

// Model runs a YOLOX model with a square input of Size pixels.
type Model struct {
	mu      sync.Mutex // cameras share a model; its input buffer is reused
	session *onnx.Session
	Size    int
	input   []float32
	// grid holds, per output row, its cell's x, y and stride.
	grid [][3]float32
}

// NewModel wraps a loaded YOLOX session. size is the model's input size,
// 416 for YOLOX-Nano and -Tiny.
func NewModel(s *onnx.Session, size int) *Model {
	m := &Model{session: s, Size: size, input: make([]float32, 3*size*size)}
	for _, st := range strides {
		n := size / st
		for y := range n {
			for x := range n {
				m.grid = append(m.grid, [3]float32{float32(x), float32(y), float32(st)})
			}
		}
	}
	return m
}

// Detect returns the objects in img with a score of at least minScore,
// best first.
func (m *Model) Detect(img image.Image, minScore float64) ([]Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	scale := m.letterbox(img)
	out, err := m.session.Run(onnx.Tensor{Shape: []int64{1, 3, int64(m.Size), int64(m.Size)}, Data: m.input})
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	return m.decode(out, scale, float64(b.Dx()), float64(b.Dy()), max(minScore, candidateScore)), nil
}

// DetectRegions runs the model on each region of img, a crop of the frame
// in pixels, and merges what they find. Boxes are in shares of the frame.
func (m *Model) DetectRegions(img image.Image, regions []rect, minScore float64) ([]Object, error) {
	b := img.Bounds()
	sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return m.Detect(img, minScore)
	}
	fw, fh := b.Dx(), b.Dy()
	if coversFrame(regions, fw, fh) {
		return m.Detect(img, minScore)
	}
	var dets []regionDetection
	for _, r := range regions {
		// A region can be taller than the frame; the model sees the part
		// inside it, letterboxed.
		crop := rect{max(r.x0, 0), max(r.y0, 0), min(r.x1, fw), min(r.y1, fh)}
		if crop.w() < 1 || crop.h() < 1 {
			continue
		}
		objs, err := m.Detect(sub.SubImage(image.Rect(b.Min.X+crop.x0, b.Min.Y+crop.y0, b.Min.X+crop.x1, b.Min.Y+crop.y1)), minScore)
		if err != nil {
			return nil, err
		}
		cw, ch := float64(crop.w()), float64(crop.h())
		for _, o := range objs {
			dets = append(dets, regionDetection{label: o.Label, score: o.Score, region: crop, box: rect{
				x0: crop.x0 + int(o.X*cw), y0: crop.y0 + int(o.Y*ch),
				x1: crop.x0 + int((o.X+o.W)*cw), y1: crop.y0 + int((o.Y+o.H)*ch),
			}})
		}
	}
	var out []Object
	for _, d := range reduceDetections(fw, fh, dets) {
		out = append(out, Object{
			Label: d.label, Score: d.score,
			X: float64(d.box.x0) / float64(fw), Y: float64(d.box.y0) / float64(fh),
			W: float64(d.box.w()) / float64(fw), H: float64(d.box.h()) / float64(fh),
		})
	}
	return out, nil
}

// letterbox scales img to fit the model's square input, keeping its shape,
// at the top left on padValue gray, as planar BGR with values 0 to 255. It
// returns the scale used.
func (m *Model) letterbox(img image.Image) float64 {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	scale := math.Min(float64(m.Size)/float64(sw), float64(m.Size)/float64(sh))
	dw, dh := int(float64(sw)*scale), int(float64(sh)*scale)
	plane := m.Size * m.Size
	for i := range m.input {
		m.input[i] = padValue
	}
	ycc, isYCC := img.(*image.YCbCr)
	for y := range dh {
		sy := b.Min.Y + min(sh-1, int((float64(y)+0.5)/scale))
		for x := range dw {
			sx := b.Min.X + min(sw-1, int((float64(x)+0.5)/scale))
			var r, g, bl uint8
			if isYCC {
				yi, ci := ycc.YOffset(sx, sy), ycc.COffset(sx, sy)
				r, g, bl = color.YCbCrToRGB(ycc.Y[yi], ycc.Cb[ci], ycc.Cr[ci])
			} else {
				r16, g16, b16, _ := img.At(sx, sy).RGBA()
				r, g, bl = uint8(r16>>8), uint8(g16>>8), uint8(b16>>8)
			}
			i := y*m.Size + x
			m.input[i] = float32(bl)
			m.input[plane+i] = float32(g)
			m.input[2*plane+i] = float32(r)
		}
	}
	return scale
}

type candidate struct {
	x0, y0, x1, y1 float64
	score          float64
	class          int
}

func (m *Model) decode(out onnx.Tensor, scale, w, h, minScore float64) []Object {
	rows := int(out.Shape[1])
	cols := int(out.Shape[2])
	if rows != len(m.grid) || cols < 6 {
		return nil
	}
	var cands []candidate
	for r := range rows {
		p := out.Data[r*cols : (r+1)*cols]
		obj := float64(p[4])
		if obj < minScore {
			continue // score = obj * class, so it can't reach minScore
		}
		best, bestScore := 0, 0.0
		for c := 5; c < cols; c++ {
			if s := obj * float64(p[c]); s > bestScore {
				best, bestScore = c-5, s
			}
		}
		if bestScore < minScore {
			continue
		}
		g := m.grid[r]
		cx := (float64(p[0]) + float64(g[0])) * float64(g[2])
		cy := (float64(p[1]) + float64(g[1])) * float64(g[2])
		bw := math.Exp(float64(p[2])) * float64(g[2])
		bh := math.Exp(float64(p[3])) * float64(g[2])
		cands = append(cands, candidate{
			x0: (cx - bw/2) / scale, y0: (cy - bh/2) / scale,
			x1: (cx + bw/2) / scale, y1: (cy + bh/2) / scale,
			score: bestScore, class: best,
		})
	}
	sort.Slice(cands, func(a, b int) bool { return cands[a].score > cands[b].score })

	var out2 []Object
	var kept []candidate
	for _, c := range cands {
		if len(kept) == maxObjects {
			break
		}
		overlapping := false
		for _, k := range kept {
			if iou(c, k) > nmsOverlap {
				overlapping = true
				break
			}
		}
		if overlapping {
			continue
		}
		kept = append(kept, c)
		x0, y0 := math.Max(0, c.x0), math.Max(0, c.y0)
		x1, y1 := math.Min(w, c.x1), math.Min(h, c.y1)
		if x1 <= x0 || y1 <= y0 {
			continue
		}
		out2 = append(out2, Object{
			Label: Label(c.class), Score: c.score,
			X: x0 / w, Y: y0 / h, W: (x1 - x0) / w, H: (y1 - y0) / h,
		})
	}
	return out2
}

// iou is the overlap of two boxes: their intersection over their union.
// Like cv2.dnn.NMSBoxes, it ignores classes.
func iou(a, b candidate) float64 {
	ix := math.Min(a.x1, b.x1) - math.Max(a.x0, b.x0)
	iy := math.Min(a.y1, b.y1) - math.Max(a.y0, b.y0)
	if ix <= 0 || iy <= 0 {
		return 0
	}
	inter := ix * iy
	union := (a.x1-a.x0)*(a.y1-a.y0) + (b.x1-b.x0)*(b.y1-b.y0) - inter
	return inter / union
}

// Label returns the COCO class name for a YOLOX class index.
func Label(i int) string {
	if i < 0 || i >= len(cocoLabels) {
		return "unknown"
	}
	return cocoLabels[i]
}

// Labels lists every label the model knows.
func Labels() []string { return append([]string(nil), cocoLabels...) }

// cocoLabels are the 80 COCO classes in YOLOX's order, with Frigate's
// spelling (spaces become underscores).
var cocoLabels = []string{
	"person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat",
	"traffic_light", "fire_hydrant", "stop_sign", "parking_meter", "bench", "bird", "cat",
	"dog", "horse", "sheep", "cow", "elephant", "bear", "zebra", "giraffe", "backpack",
	"umbrella", "handbag", "tie", "suitcase", "frisbee", "skis", "snowboard", "sports_ball",
	"kite", "baseball_bat", "baseball_glove", "skateboard", "surfboard", "tennis_racket",
	"bottle", "wine_glass", "cup", "fork", "knife", "spoon", "bowl", "banana", "apple",
	"sandwich", "orange", "broccoli", "carrot", "hot_dog", "pizza", "donut", "cake", "chair",
	"couch", "potted_plant", "bed", "dining_table", "toilet", "tv", "laptop", "mouse",
	"remote", "keyboard", "cell_phone", "microwave", "oven", "toaster", "sink",
	"refrigerator", "book", "clock", "vase", "scissors", "teddy_bear", "hair_drier",
	"toothbrush",
}
