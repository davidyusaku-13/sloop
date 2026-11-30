package detect

import "slices"

// Point is a position in shares of the frame (0 to 1).
type Point struct{ X, Y float64 }

// Zone is an area objects can enter. See config.Zone.
type Zone struct {
	Name    string
	Polygon []Point
	// Objects limits the zone to these labels; empty means all.
	Objects []string
	// Inertia is how many frames an object must be in the zone first.
	Inertia int
	// LoiterFrames is how many more frames it must stay before it counts.
	LoiterFrames int
}

// zoneState is one object's progress into the zones, as in Frigate's
// TrackedObject: zone_presence, zone_loitering, current_zones and
// entered_zones.
type zoneState struct {
	presence map[string]int  // frames in the zone, until reached
	reached  map[string]bool // presence got to the zone's inertia
	loiter   map[string]int
	current  []string // zones the object is in now
	entered  []string // zones it has been in, in order
}

// updateZones checks t's latest box against the zones, once per checked
// frame. detected says whether t was found in this frame; an object that
// wasn't keeps its zones but can't newly enter one. It reports whether t
// entered a zone it hadn't been in before.
func updateZones(t *tracked, zones []Zone, detected bool) (entered bool) {
	z := &t.zones
	if z.presence == nil {
		z.presence, z.reached, z.loiter = map[string]int{}, map[string]bool{}, map[string]int{}
	}
	// Frigate tests the bottom center of the box: a person's feet, a car's
	// wheels, which is where the object is on the ground.
	foot := Point{t.box.X + t.box.W/2, t.box.Y + t.box.H}
	var current []string
	for _, zone := range zones {
		if len(zone.Objects) > 0 && !slices.Contains(zone.Objects, t.label) {
			continue
		}
		name := zone.Name
		if !inPolygon(foot, zone.Polygon) {
			// Frigate writes back zone_score - 1 here, which leaves the count
			// as it was; its docs say frames in a row, so the count goes down.
			// Once reached, the inertia stays reached, as in Frigate.
			if !z.reached[name] && z.presence[name] > 0 {
				z.presence[name]--
			}
			continue
		}
		if !z.reached[name] {
			z.presence[name]++
			if z.presence[name] < zone.Inertia {
				continue
			}
			z.reached[name] = true
		}
		loiter := z.loiter[name] + 1
		if loiter >= zone.LoiterFrames && (detected || slices.Contains(z.current, name)) {
			current = append(current, name)
			if !slices.Contains(z.entered, name) {
				z.entered = append(z.entered, name)
				entered = true
			}
		} else {
			z.loiter[name] = loiter
		}
	}
	z.current = current
	return entered
}

// inPolygon reports whether p is inside poly or on its edge, like
// cv2.pointPolygonTest(...) >= 0.
func inPolygon(p Point, poly []Point) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if onSegment(p, a, b) {
			return true
		}
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
			in = !in
		}
	}
	return in
}

func onSegment(p, a, b Point) bool {
	const e = 1e-9
	cross := (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
	if cross > e || cross < -e {
		return false
	}
	return p.X >= min(a.X, b.X)-e && p.X <= max(a.X, b.X)+e && p.Y >= min(a.Y, b.Y)-e && p.Y <= max(a.Y, b.Y)+e
}
