package detect

import (
	"testing"
	"time"
)

func TestCalculateRegion(t *testing.T) {
	for _, c := range []struct {
		name                   string
		xmin, ymin, xmax, ymax float64
		mult                   float64
		want                   rect
	}{
		{"small box gets the model size, centered", 300, 150, 340, 190, 2, rect{160, 10, 480, 330}},
		{"moved inside the frame at the left", 0, 100, 40, 140, 2, rect{0, 0, 320, 320}},
		{"moved inside the frame at the bottom right", 600, 320, 640, 360, 2, rect{320, 40, 640, 360}},
		{"large box: 1.35 times its longest side", 0, 20, 280, 340, 1.35, rect{0, 0, 432, 432}},
	} {
		if got := calculateRegion(640, 360, c.xmin, c.ymin, c.xmax, c.ymax, 320, c.mult); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if s := minRegionSize(416); s != 320 {
		t.Errorf("minRegionSize(416) = %d, want 320", s)
	}
	if s := minRegionSize(250); s != 252 {
		t.Errorf("minRegionSize(250) = %d, want 252", s)
	}
}

func TestRegionsFor(t *testing.T) {
	// Two people near each other share one region; one far away gets its own.
	objects := []rect{{100, 100, 140, 200}, {150, 110, 190, 210}, {1500, 600, 1540, 700}}
	got := regionsFor(1920, 1080, 320, objects, nil)
	if len(got) != 2 {
		t.Fatalf("regions = %v, want 2", got)
	}
	for _, o := range objects[:2] {
		if !got[0].inside(o) {
			t.Errorf("region %v doesn't hold %v", got[0], o)
		}
	}
	if !got[1].inside(objects[2]) {
		t.Errorf("region %v doesn't hold %v", got[1], objects[2])
	}

	// Motion inside an object's region adds nothing; motion elsewhere adds
	// a region of its own, twice its size.
	motion := []rect{{110, 120, 130, 150}, {900, 400, 1000, 500}}
	got = regionsFor(1920, 1080, 320, objects[:1], motion)
	if len(got) != 2 || !got[1].inside(motion[1]) || got[1].w() != 320 {
		t.Fatalf("regions = %v, want the object's and a 320 one around the far motion", got)
	}
	if regionsFor(640, 360, 320, nil, nil) != nil {
		t.Error("no objects and no motion should give no regions")
	}
}

// A tiny box far from a large one doesn't join its cluster: it would be
// under 5% of the region.
func TestClusterKeepsSmallBoxesApart(t *testing.T) {
	boxes := []rect{{0, 0, 600, 600}, {700, 700, 710, 710}}
	if c := clusterCandidates(1920, 1080, 320, boxes); len(c) != 2 {
		t.Errorf("clusters = %v, want each box on its own", c)
	}
}

func TestCoversFrame(t *testing.T) {
	if coversFrame([]rect{{0, 0, 320, 320}}, 640, 360) {
		t.Error("a 320 region doesn't cover a 640×360 frame")
	}
	if !coversFrame([]rect{{0, 0, 320, 320}, {0, 0, 432, 432}}, 640, 360) {
		t.Error("a region taller than the frame covers it")
	}
}

func TestReduceDetections(t *testing.T) {
	regionA, regionB := rect{0, 0, 320, 320}, rect{200, 0, 520, 320}
	dets := []regionDetection{
		// The same person seen from two overlapping regions: in A it's cut
		// at A's right edge, so B's whole view wins although A scored more.
		{label: "person", score: 0.9, box: rect{250, 50, 318, 250}, region: regionA},
		{label: "person", score: 0.8, box: rect{250, 50, 330, 250}, region: regionB},
		// A second person elsewhere stays.
		{label: "person", score: 0.7, box: rect{420, 60, 480, 240}, region: regionB},
		// A car nearly all inside a larger car box is dropped.
		{label: "car", score: 0.9, box: rect{10, 200, 200, 300}, region: regionA},
		{label: "car", score: 0.85, box: rect{20, 210, 150, 290}, region: regionA},
	}
	got := reduceDetections(640, 360, dets)
	var people, cars []regionDetection
	for _, d := range got {
		if d.label == "person" {
			people = append(people, d)
		} else {
			cars = append(cars, d)
		}
	}
	scores := map[float64]bool{}
	for _, p := range people {
		scores[p.score] = true
	}
	if len(people) != 2 || !scores[0.8] || !scores[0.7] {
		t.Errorf("people = %+v, want B's whole view and the second person", people)
	}
	if len(cars) != 1 || cars[0].box != (rect{10, 200, 200, 300}) {
		t.Errorf("cars = %+v, want only the larger box", cars)
	}
}

type fakeMotion struct {
	areas []Area
	at    time.Time
}

func (f *fakeMotion) Active() (bool, time.Time)  { return len(f.areas) > 0, f.at }
func (f *fakeMotion) Areas() ([]Area, time.Time) { return f.areas, f.at }

func TestWatcherRegions(t *testing.T) {
	at := time.Now()
	mo := &fakeMotion{areas: []Area{{X: 0.8, Y: 0.5, W: 0.05, H: 0.1}}, at: at}
	w := testWatcher(Settings{FPS: 5, Objects: []string{"person"}, MinScore: 0.6, OffDelay: 10 * time.Second}, nil)
	w.motion, w.model = mo, &Model{Size: 416}
	got := w.regions(1280, 720, at)
	if len(got) != 1 || !got[0].inside(rect{1024, 360, 1088, 432}) {
		t.Fatalf("regions = %v, want one around the motion", got)
	}
	// Motion from another moment isn't used.
	if got := w.regions(1280, 720, at.Add(3*time.Second)); len(got) != 0 {
		t.Errorf("stale motion: regions = %v, want none", got)
	}
	// A tracked object gets a region even without motion.
	w.observe(at, []byte("frame"), []Object{{Label: "person", Score: 0.9, X: 0.1, Y: 0.2, W: 0.05, H: 0.2}})
	if got := w.regions(1280, 720, at.Add(3*time.Second)); len(got) != 1 || !got[0].inside(rect{128, 144, 192, 288}) {
		t.Errorf("regions = %v, want one around the tracked object", got)
	}
}
