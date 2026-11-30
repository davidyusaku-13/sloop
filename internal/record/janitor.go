package record

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/davidyusaku-13/sloop/internal/events"
)

const day = 24 * time.Hour

// Policy decides which recordings the Janitor deletes.
type Policy struct {
	Root string
	// RetainDays applies to cameras without their own setting. 0 keeps everything.
	RetainDays int
	// CameraRetainDays holds per-camera overrides. 0 keeps everything.
	CameraRetainDays map[string]int
	// MinFree is the free space, in bytes, to keep on the recordings disk.
	MinFree uint64
	// MaxSize caps all recordings together, in bytes. 0 means no cap.
	MaxSize uint64
	// ContinuousDays holds, per camera, after how many days recordings
	// without motion are deleted. Cameras not listed keep them until
	// RetainDays.
	ContinuousDays map[string]float64
	// MotionPeriods returns a camera's motion periods that overlap
	// [from, to]. It's needed when ContinuousDays is set. When it fails,
	// nothing is deleted for lack of motion in that pass.
	MotionPeriods func(camera string, from, to time.Time) ([]Period, error)
	// EventSegments returns the names of a camera's segments, among those
	// that started before before, that its alerts and detections keep past
	// RetainDays and ContinuousDays. Nil, or a nil result, keeps none. When
	// it fails, nothing is deleted by age in that pass.
	EventSegments func(camera string, before time.Time) (map[string]bool, error)
}

// Period is a span of time with motion.
type Period struct{ Start, End time.Time }

// Usage is one camera's share of the recordings folder.
type Usage struct {
	Bytes    uint64     `json:"bytes"`
	Segments int        `json:"segments"`
	Oldest   *time.Time `json:"oldest,omitempty"`
}

// Status is the result of the latest Janitor pass.
type Status struct {
	CheckedAt time.Time        `json:"checked_at"`
	Free      uint64           `json:"free_bytes"`
	Total     uint64           `json:"total_bytes"`
	Used      uint64           `json:"used_bytes"`
	MinFree   uint64           `json:"min_free_bytes"`
	MaxSize   uint64           `json:"max_size_bytes"`
	Cameras   map[string]Usage `json:"cameras"`
	// LowSpace is true when free space stayed below MinFree after cleanup,
	// for example because other files fill the disk.
	LowSpace bool `json:"low_space"`
}

// Janitor deletes recordings by age, total size, and free disk space.
type Janitor struct {
	policy    Policy
	log       *slog.Logger
	bus       *events.Bus
	diskSpace func(string) (free, total uint64, err error)

	mu      sync.Mutex
	status  Status
	checked bool
}

// DeletedData is the Data of a storage.deleted event.
type DeletedData struct {
	Count     int          `json:"count"`
	FreeBytes uint64       `json:"free_bytes"`
	Files     []SegmentRef `json:"files"`
}

// NewJanitor creates a janitor. bus may be nil.
func NewJanitor(p Policy, log *slog.Logger, bus *events.Bus) *Janitor {
	return &Janitor{policy: p, log: log, bus: bus, diskSpace: DiskSpace}
}

// Status returns the result of the latest pass.
func (j *Janitor) Status() Status {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.status
}

// Run cleans up every interval until ctx is canceled. Call RunOnce first if
// you need a pass right away.
func (j *Janitor) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if err := j.RunOnce(time.Now()); err != nil {
			j.log.Error("storage cleanup failed", "err", err)
		}
	}
}

type segmentFile struct {
	camera string
	path   string
	start  time.Time
	mod    time.Time
	size   uint64
}

// RunOnce makes one cleanup pass: first by age, then by total size, then by
// free disk space. The newest segment of each camera is never deleted,
// because ffmpeg may still be writing it.
func (j *Janitor) RunOnce(now time.Time) error {
	byCamera, err := j.scan()
	if err != nil {
		return err
	}

	var removed []SegmentRef
	var deletable []segmentFile
	for camera, files := range byCamera {
		keep := files[len(files)-1:]
		older := files[:len(files)-1]
		events, ok := j.eventSegments(camera, older, now)
		if !ok {
			byCamera[camera] = files
			deletable = append(deletable, older...)
			continue
		}
		if days := j.retainDays(camera); days > 0 {
			cutoff := now.Add(-time.Duration(days) * day)
			var kept []segmentFile
			for _, f := range older {
				if f.mod.Before(cutoff) && !events[filepath.Base(f.path)] && j.remove(f) {
					removed = append(removed, f.ref())
					continue
				}
				kept = append(kept, f)
			}
			older = kept
		}
		older = j.dropMotionless(camera, older, now, events, &removed)
		byCamera[camera] = append(older, keep...)
		deletable = append(deletable, older...)
	}
	// Oldest first across all cameras.
	sort.Slice(deletable, func(a, b int) bool { return deletable[a].start.Before(deletable[b].start) })

	used := uint64(0)
	for _, files := range byCamera {
		for _, f := range files {
			used += f.size
		}
	}
	gone := map[string]bool{}
	next := 0
	deleteOldest := func() (uint64, bool) {
		for next < len(deletable) {
			f := deletable[next]
			next++
			if j.remove(f) {
				gone[f.path] = true
				removed = append(removed, f.ref())
				return f.size, true
			}
		}
		return 0, false
	}

	if j.policy.MaxSize > 0 {
		for used > j.policy.MaxSize {
			size, ok := deleteOldest()
			if !ok {
				break
			}
			used -= size
		}
	}

	free, total, err := j.diskSpace(j.policy.Root)
	if err != nil {
		return err
	}
	for free < j.policy.MinFree {
		freed := uint64(0)
		for free+freed < j.policy.MinFree {
			size, ok := deleteOldest()
			if !ok {
				break
			}
			used -= size
			freed += size
		}
		if freed == 0 {
			break
		}
		// Measure again instead of trusting file sizes: the disk may round
		// sizes up to its block size, or other programs may be writing.
		if free, total, err = j.diskSpace(j.policy.Root); err != nil {
			return err
		}
	}

	st := Status{
		CheckedAt: now,
		Free:      free,
		Total:     total,
		Used:      used,
		MinFree:   j.policy.MinFree,
		MaxSize:   j.policy.MaxSize,
		Cameras:   map[string]Usage{},
		LowSpace:  free < j.policy.MinFree,
	}
	for camera, files := range byCamera {
		var u Usage
		for _, f := range files {
			if gone[f.path] {
				continue
			}
			u.Bytes += f.size
			u.Segments++
			if u.Oldest == nil {
				start := f.start
				u.Oldest = &start
			}
		}
		st.Cameras[camera] = u
	}

	if len(removed) > 0 {
		j.log.Info("deleted old recordings", "count", len(removed), "free_gb", gb(free))
	}
	if st.LowSpace {
		j.log.Error("disk is still nearly full after deleting recordings",
			"free_gb", gb(free), "min_free_gb", gb(j.policy.MinFree))
	}

	j.mu.Lock()
	wasLow, first := j.status.LowSpace, !j.checked
	j.status, j.checked = st, true
	j.mu.Unlock()

	j.bus.Publish(events.Event{Type: events.StorageStatus, Time: now, Data: st})
	if len(removed) > 0 {
		j.bus.Publish(events.Event{Type: events.StorageDeleted, Time: now,
			Data: DeletedData{Count: len(removed), FreeBytes: free, Files: removed}})
	}
	switch {
	case st.LowSpace && (first || !wasLow):
		j.bus.Publish(events.Event{Type: events.StorageLow, Time: now, Data: st})
	case !st.LowSpace && wasLow:
		j.bus.Publish(events.Event{Type: events.StorageOK, Time: now, Data: st})
	}
	return nil
}

// dropMotionless deletes the segments of camera that are past its
// continuous_days and overlap no motion period, and returns the rest.
// eventSegments asks which of a camera's segments its alerts and detections
// keep, when any are old enough for retain_days or continuous_days. ok is
// false when that can't be read, and nothing should be deleted by age.
func (j *Janitor) eventSegments(camera string, files []segmentFile, now time.Time) (keep map[string]bool, ok bool) {
	if j.policy.EventSegments == nil || len(files) == 0 {
		return nil, true
	}
	// The latest cutoff that applies: continuous_days is the shorter one.
	var before time.Time
	if days := j.retainDays(camera); days > 0 {
		before = now.Add(-time.Duration(days) * day)
	}
	if days := j.policy.ContinuousDays[camera]; days > 0 && j.policy.MotionPeriods != nil {
		if c := now.Add(-time.Duration(days * float64(day))); c.After(before) {
			before = c
		}
	}
	if before.IsZero() || !files[0].mod.Before(before) {
		return nil, true // nothing old enough yet
	}
	keep, err := j.policy.EventSegments(camera, before)
	if err != nil {
		j.log.Error("can't read alerts and detections; keeping old recordings for now", "camera", camera, "err", err)
		return nil, false
	}
	return keep, true
}

func (j *Janitor) dropMotionless(camera string, files []segmentFile, now time.Time, events map[string]bool, removed *[]SegmentRef) []segmentFile {
	days := j.policy.ContinuousDays[camera]
	if days <= 0 || j.policy.MotionPeriods == nil || len(files) == 0 {
		return files
	}
	cutoff := now.Add(-time.Duration(days * float64(day)))
	if !files[0].mod.Before(cutoff) {
		return files // nothing old enough yet
	}
	periods, err := j.policy.MotionPeriods(camera, files[0].start, cutoff)
	if err != nil {
		j.log.Error("can't read motion periods; keeping recordings without motion for now", "camera", camera, "err", err)
		return files
	}
	var kept []segmentFile
	dropped := 0
	for _, f := range files {
		if f.mod.Before(cutoff) && !overlaps(periods, f.start, f.mod) && !events[filepath.Base(f.path)] && j.remove(f) {
			*removed = append(*removed, f.ref())
			dropped++
			continue
		}
		kept = append(kept, f)
	}
	if dropped > 0 {
		j.log.Info("deleted recordings without motion", "camera", camera, "count", dropped, "older_than_days", days)
	}
	return kept
}

// overlaps reports whether any period touches [start, end], the way the
// catalog marks a segment as having motion.
func overlaps(periods []Period, start, end time.Time) bool {
	for _, p := range periods {
		if p.Start.Before(end) && !p.End.Before(start) {
			return true
		}
	}
	return false
}

func (f segmentFile) ref() SegmentRef {
	return SegmentRef{Camera: f.camera, File: filepath.Base(f.path)}
}

func (j *Janitor) retainDays(camera string) int {
	if days, ok := j.policy.CameraRetainDays[camera]; ok {
		return days
	}
	return j.policy.RetainDays
}

// scan returns each camera folder's segments, oldest first. Folders of
// cameras no longer in the config are included, so they're cleaned up too.
func (j *Janitor) scan() (map[string][]segmentFile, error) {
	cams, err := os.ReadDir(j.policy.Root)
	if os.IsNotExist(err) {
		return map[string][]segmentFile{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string][]segmentFile{}
	for _, cam := range cams {
		if !cam.IsDir() {
			continue
		}
		dir := filepath.Join(j.policy.Root, cam.Name())
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var files []segmentFile
		for _, e := range entries {
			if e.IsDir() || !IsSegmentName(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			start, err := time.ParseInLocation(segmentLayout, e.Name()[:15], time.Local)
			if err != nil {
				continue
			}
			files = append(files, segmentFile{
				camera: cam.Name(),
				path:   filepath.Join(dir, e.Name()),
				start:  start,
				mod:    info.ModTime(),
				size:   uint64(info.Size()),
			})
		}
		if len(files) == 0 {
			continue
		}
		sort.Slice(files, func(a, b int) bool { return files[a].start.Before(files[b].start) })
		out[cam.Name()] = files
	}
	return out, nil
}

func (j *Janitor) remove(f segmentFile) bool {
	if err := os.Remove(f.path); err != nil {
		// Usually a file that another program (a video player) has open.
		j.log.Debug("cannot delete recording", "path", f.path, "err", err)
		return false
	}
	return true
}

func gb(bytes uint64) float64 {
	return float64(bytes*10/(1<<30)) / 10
}
