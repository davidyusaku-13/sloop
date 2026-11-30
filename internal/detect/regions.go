package detect

import (
	"math"
	"slices"
	"sort"
)

// Regions: instead of shrinking the whole frame into the model's input,
// detection runs on square crops around where things are: the tracked
// objects, and motion that isn't near one. A person far away fills more of
// a crop than of the whole frame, so the model finds them more easily. This
// is a port of Frigate's region code (get_cluster_candidates,
// get_cluster_region and calculate_region in frigate/util/object.py and
// frigate/util/image.py, and reduce_detections). Frigate also learns the
// usual object size per part of the frame (its region grid) and scans the
// busiest regions at startup; Sloop doesn't yet.

// rect is a box in frame pixels, inclusive, like Frigate's.
type rect struct{ x0, y0, x1, y1 int }

func (r rect) w() int { return r.x1 - r.x0 }
func (r rect) h() int { return r.y1 - r.y0 }

// area counts pixels, inclusive, as Frigate's area does.
func (r rect) area() int { return (r.x1 - r.x0 + 1) * (r.y1 - r.y0 + 1) }

// inside reports whether b is inside r.
func (r rect) inside(b rect) bool {
	return b.x0 >= r.x0 && b.y0 >= r.y0 && b.x1 <= r.x1 && b.y1 <= r.y1
}

func (r rect) intersection(b rect) (rect, bool) {
	if r.x1 < b.x0 || r.x0 > b.x1 || r.y0 > b.y1 || r.y1 < b.y0 {
		return rect{}, false
	}
	return rect{max(r.x0, b.x0), max(r.y0, b.y0), min(r.x1, b.x1), min(r.y1, b.y1)}, true
}

func (r rect) iou(b rect) float64 {
	in, ok := r.intersection(b)
	if !ok {
		return 0
	}
	inter := float64(in.area())
	return inter / (float64(r.area()) + float64(b.area()) - inter)
}

// minRegionSize is the smallest region: Frigate's get_min_region_size, which
// is 320 for models of 320 pixels or more, so a larger model can upscale a
// small region.
func minRegionSize(modelSize int) int {
	if modelSize >= 320 {
		return 320
	}
	return (modelSize + 3) / 4 * 4
}

// calculateRegion is a square around the box, multiplier times its longest
// side (at least modelSize), moved to stay inside the frame where it fits.
func calculateRegion(fw, fh int, xmin, ymin, xmax, ymax float64, modelSize int, multiplier float64) rect {
	size := int(math.Max(xmax-xmin, ymax-ymin)*multiplier) / 4 * 4
	size = max(size, modelSize)
	x := int((xmax-xmin)/2 + xmin - float64(size)/2)
	if x < 0 {
		x = 0
	} else if x > fw-size {
		x = max(0, fw-size)
	}
	y := int((ymax-ymin)/2 + ymin - float64(size)/2)
	if y < 0 {
		y = 0
	} else if y > fh-size {
		y = max(0, fh-size)
	}
	return rect{x, y, x + size, y + size}
}

// clusterBoundary is how far other boxes may be from b and still share its
// region: the region where b would be 10% of the area.
func clusterBoundary(b rect, minRegion int) rect {
	bw, bh := float64(b.w()), float64(b.h())
	maxSize := max(minRegion, int(math.Sqrt(math.Abs(bw*bh)/0.1)))
	cx, cy := bw/2+float64(b.x0), bh/2+float64(b.y0)
	dx := int(float64(maxSize) - bw/2*1.1)
	dy := int(float64(maxSize) - bh/2*1.1)
	return rect{int(cx - float64(dx)), int(cy - float64(dy)), int(cx + float64(dx)), int(cy + float64(dy))}
}

// clusterRegion is the region around the boxes of a cluster.
func clusterRegion(fw, fh, minRegion int, cluster []int, boxes []rect, multiplier float64) rect {
	minX, minY, maxX, maxY := fw, fh, 0, 0
	for _, i := range cluster {
		b := boxes[i]
		minX, minY = min(minX, b.x0), min(minY, b.y0)
		maxX, maxY = max(maxX, b.x1), max(maxY, b.y1)
	}
	return calculateRegion(fw, fh, float64(minX), float64(minY), float64(maxX), float64(maxY), minRegion, multiplier)
}

// clusterCandidates groups boxes that can share one region without any of
// them becoming too small in it (under 5% of its area).
func clusterCandidates(fw, fh, minRegion int, boxes []rect) [][]int {
	used := make([]bool, len(boxes))
	var clusters [][]int
	for i, b := range boxes {
		if used[i] {
			continue
		}
		cluster := []int{i}
		used[i] = true
		bound := clusterBoundary(b, minRegion)
		for j, c := range boxes {
			if used[j] || !bound.inside(c) {
				continue
			}
			candidate := append(slices.Clone(cluster), j)
			region := clusterRegion(fw, fh, minRegion, candidate, boxes, 1.35)
			ok := true
			if region.w() > minRegion {
				for _, k := range candidate {
					if float64(boxes[k].area())/float64(region.area()) < 0.05 {
						ok = false
						break
					}
				}
			}
			if ok {
				cluster = append(cluster, j)
				used[j] = true
			}
		}
		clusters = append(clusters, cluster)
	}
	return clusters
}

// regionsFor returns the regions to run detection on for a frame of fw×fh
// pixels: one around each cluster of object boxes, and one around each
// cluster of the motion boxes that aren't inside those. Like Frigate,
// object regions are 1.35 times their boxes and motion regions twice.
func regionsFor(fw, fh, minRegion int, objects, motion []rect) []rect {
	var out []rect
	for _, c := range clusterCandidates(fw, fh, minRegion, objects) {
		out = append(out, clusterRegion(fw, fh, minRegion, c, objects, 1.35))
	}
	var loose []rect
	for _, m := range motion {
		inside := false
		for _, r := range out {
			if r.inside(m) {
				inside = true
				break
			}
		}
		if !inside {
			loose = append(loose, m)
		}
	}
	for _, c := range clusterCandidates(fw, fh, minRegion, loose) {
		out = append(out, clusterRegion(fw, fh, minRegion, c, loose, 2))
	}
	return out
}

// coversFrame reports whether a region is as tall or as wide as the frame.
// Then the whole frame is checked once instead: such a region covers most
// of it anyway, and on Sloop's preview, not much larger than the model's
// input, zooming in on a large object made the model miss it. (Frigate
// detects on larger frames, where this rarely comes up.)
func coversFrame(regions []rect, fw, fh int) bool {
	for _, r := range regions {
		if r.h() >= fh || r.w() >= fw {
			return true
		}
	}
	return false
}

// regionDetection is a detection in frame pixels, with the region it was
// found in.
type regionDetection struct {
	label  string
	score  float64
	box    rect
	region rect
}

// clipped reports whether the detection touches its region's edge (within 5
// pixels) where the region isn't at the frame's edge: the object probably
// goes on past the crop.
func (d regionDetection) clipped(fw, fh int) bool {
	b, r := d.box, d.region
	return (r.x0 > 5 && b.x0-r.x0 <= 5) || (r.y0 > 5 && b.y0-r.y0 <= 5) ||
		(fw-r.x1 > 5 && r.x1-b.x1 <= 5) || (fh-r.y1 > 5 && r.y1-b.y1 <= 5)
}

// Frigate's per-label overlap limits: LABEL_NMS_MAP and
// LABEL_CONSOLIDATION_MAP in frigate/const.py.
var (
	nmsByLabel           = map[string]float64{"car": 0.6}
	consolidationByLabel = map[string]float64{"car": 0.8}
)

const (
	nmsDefault           = 0.4
	consolidationDefault = 0.9
)

// reduceDetections merges what overlapping regions found, ported from
// Frigate's reduce_detections. Per label, non-maximum suppression keeps the
// best of boxes that overlap; a box clipped at its region's edge ranks as if
// it scored 0.6, so a whole view of the object from another region wins.
// Then a box mostly inside a larger one of the same label is dropped.
func reduceDetections(fw, fh int, dets []regionDetection) []regionDetection {
	var labels []string
	groups := map[string][]regionDetection{}
	for _, d := range dets {
		if _, ok := groups[d.label]; !ok {
			labels = append(labels, d.label)
		}
		groups[d.label] = append(groups[d.label], d)
	}
	var out []regionDetection
	for _, label := range labels {
		group := groups[label]
		rank := func(d regionDetection) float64 {
			if d.clipped(fw, fh) {
				return 0.6
			}
			return d.score
		}
		sort.SliceStable(group, func(a, b int) bool { return rank(group[a]) > rank(group[b]) })
		limit := nmsDefault
		if v, ok := nmsByLabel[label]; ok {
			limit = v
		}
		var kept []regionDetection
		for _, d := range group {
			overlaps := false
			for _, k := range kept {
				if d.box.iou(k.box) > limit {
					overlaps = true
					break
				}
			}
			if !overlaps {
				kept = append(kept, d)
			}
		}
		out = append(out, consolidate(label, kept)...)
	}
	return out
}

// consolidate drops a box of the group that is mostly inside a larger one,
// unless it's under 5% of the larger one's area: a car in the street behind a
// parked car still counts.
func consolidate(label string, group []regionDetection) []regionDetection {
	if len(group) < 2 {
		return group
	}
	limit := consolidationDefault
	if v, ok := consolidationByLabel[label]; ok {
		limit = v
	}
	sorted := slices.Clone(group)
	sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].box.area() < sorted[b].box.area() })
	var out []regionDetection
	for i, d := range sorted {
		a := float64(d.box.area())
		inside := false
		for _, bigger := range sorted[i+1:] {
			if a/float64(bigger.box.area()) < 0.05 {
				continue
			}
			if in, ok := d.box.intersection(bigger.box); ok && float64(in.area())/a > limit {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, d)
		}
	}
	return out
}
