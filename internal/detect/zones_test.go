package detect

import (
	"slices"
	"testing"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

func TestInPolygon(t *testing.T) {
	// A triangle and a concave L shape.
	tri := []Point{{0, 0}, {1, 0}, {0, 1}}
	ell := []Point{{0, 0}, {0.5, 0}, {0.5, 0.5}, {1, 0.5}, {1, 1}, {0, 1}}
	cases := []struct {
		p    Point
		poly []Point
		in   bool
	}{
		{Point{0.2, 0.2}, tri, true},
		{Point{0.6, 0.6}, tri, false},
		{Point{0.5, 0.5}, tri, true}, // on the edge counts, like OpenCV
		{Point{0, 0}, tri, true},     // a corner
		{Point{0.75, 0.25}, ell, false},
		{Point{0.75, 0.75}, ell, true},
		{Point{0.25, 0.25}, ell, true},
		{Point{0.5, 1}, ell, true}, // bottom edge, where a box clipped to the frame ends
	}
	for _, c := range cases {
		if got := inPolygon(c.p, c.poly); got != c.in {
			t.Errorf("inPolygon(%v) = %v, want %v", c.p, got, c.in)
		}
	}
}

// doorway is the bottom left quarter of the frame.
var doorway = Zone{Name: "doorway", Polygon: []Point{{0, 0.5}, {0.5, 0.5}, {0.5, 1}, {0, 1}}, Inertia: 3}

// standing returns a person whose feet are at x, y.
func standing(x, y float64) *tracked {
	return &tracked{label: "person", box: Object{Label: "person", X: x - 0.05, Y: y - 0.4, W: 0.1, H: 0.4}}
}

func TestZoneNeedsInertia(t *testing.T) {
	p := standing(0.25, 0.9) // feet in the doorway, head above it
	for i := 1; i <= 3; i++ {
		entered := updateZones(p, []Zone{doorway}, true)
		if entered != (i == 3) {
			t.Fatalf("frame %d: entered = %v", i, entered)
		}
	}
	if !slices.Equal(p.zones.current, []string{"doorway"}) {
		t.Fatalf("current = %v", p.zones.current)
	}
	// Leaving: out of the zone now, but it was entered.
	p.box.X = 0.7
	updateZones(p, []Zone{doorway}, true)
	if len(p.zones.current) != 0 || !slices.Equal(p.zones.entered, []string{"doorway"}) {
		t.Fatalf("after leaving: current %v, entered %v", p.zones.current, p.zones.entered)
	}
	// Coming back counts right away, without the inertia again.
	p.box.X = 0.2
	if updateZones(p, []Zone{doorway}, true); !slices.Equal(p.zones.current, []string{"doorway"}) {
		t.Fatalf("back in: current %v", p.zones.current)
	}
}

func TestZoneIgnoresBriefVisits(t *testing.T) {
	p := standing(0.25, 0.9)
	in, out := func() { p.box.X = 0.2 }, func() { p.box.X = 0.7 }
	// In, out, in, out: never 3 frames, so never entered.
	for _, step := range []func(){in, in, out, in, out, out, in} {
		step()
		if updateZones(p, []Zone{doorway}, true) {
			t.Fatal("entered on brief visits")
		}
	}
	// Only the head in the zone doesn't count either.
	head := standing(0.25, 0.45)
	for range 5 {
		updateZones(head, []Zone{doorway}, true)
	}
	if len(head.zones.entered) != 0 {
		t.Fatal("entered with the feet outside the zone")
	}
}

func TestZoneObjectsAndLoitering(t *testing.T) {
	cars := doorway
	cars.Name, cars.Objects = "cars_only", []string{"car"}
	slow := doorway
	slow.Name, slow.LoiterFrames = "slow", 10
	p := standing(0.25, 0.9)
	zones := []Zone{cars, slow}
	var at int
	for i := 1; i <= 12; i++ {
		if updateZones(p, zones, true) && at == 0 {
			at = i
		}
	}
	// Inertia 3, then 10 frames of loitering: frame 12.
	if at != 12 || !slices.Equal(p.zones.entered, []string{"slow"}) {
		t.Fatalf("entered %v at frame %d, want only slow at 12", p.zones.entered, at)
	}
}

func TestZoneNotEnteredWhileLost(t *testing.T) {
	p := standing(0.25, 0.9)
	updateZones(p, []Zone{doorway}, true)
	updateZones(p, []Zone{doorway}, true)
	// Not detected in this frame: its last box is in the zone, but a lost
	// object can't newly enter one.
	if updateZones(p, []Zone{doorway}, false) {
		t.Fatal("entered while not detected")
	}
	if !updateZones(p, []Zone{doorway}, true) {
		t.Fatal("not entered once detected again")
	}
}

func TestWatcherPublishesZoneChanges(t *testing.T) {
	bus := events.NewBus()
	sub := bus.Subscribe(32)
	defer sub.Close()
	w := testWatcher(Settings{FPS: 5, Objects: []string{"person"}, MinScore: 0.6, OffDelay: 10 * time.Second, Zones: []Zone{doorway}}, bus)
	var ended []EndData
	w.OnEnd = func(d EndData) { ended = append(ended, d) }
	t0 := time.Now()
	at := func(i int) time.Time { return t0.Add(time.Duration(i) * 200 * time.Millisecond) }
	person := func(x float64) Object { return box("person", 0.8, x-0.05, 0.5, 0.1, 0.4) } // feet at y 0.9

	// Walks from the right into the doorway, then out again.
	xs := []float64{0.7, 0.55, 0.4, 0.3, 0.3, 0.3, 0.45, 0.6, 0.75}
	for i, x := range xs {
		w.observe(at(i), nil, []Object{person(x)})
		if i == 4 {
			if s := w.Seen(); len(s) != 1 || !slices.Equal(s[0].Zones, []string{"doorway"}) {
				t.Fatalf("seen in the doorway = %+v", s)
			}
		}
	}
	w.endAll(at(len(xs)))
	var updates []UpdateData
	for len(sub.C()) > 0 {
		if e := <-sub.C(); e.Type == events.ObjectUpdate {
			updates = append(updates, e.Data.(UpdateData))
		}
	}
	if len(updates) != 2 || !slices.Equal(updates[0].CurrentZones, []string{"doorway"}) || len(updates[1].CurrentZones) != 0 ||
		!slices.Equal(updates[1].EnteredZones, []string{"doorway"}) {
		t.Fatalf("updates = %+v, want entering then leaving the doorway", updates)
	}
	if len(ended) != 1 || !slices.Equal(ended[0].Zones, []string{"doorway"}) {
		t.Fatalf("ended = %+v, want the doorway in its zones", ended)
	}
}
