// Package record lists recorded segments and deletes old ones.
package record

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// segmentName matches files written by ffmpeg's "%Y%m%d-%H%M%S.mp4" pattern.
var segmentName = regexp.MustCompile(`^\d{8}-\d{6}\.mp4$`)

const segmentLayout = "20060102-150405"

type Segment struct {
	File  string    `json:"file"`
	Start time.Time `json:"start"`
	Size  int64     `json:"size"`
	// Modified is when ffmpeg last wrote the file: the segment's end time
	// once it's finished.
	Modified time.Time `json:"modified"`
}

// SegmentRef names one segment of one camera.
type SegmentRef struct {
	Camera string `json:"camera"`
	File   string `json:"file"`
}

// IsSegmentName reports whether name is a valid segment file name. Use it to
// validate names from requests before touching the file system.
func IsSegmentName(name string) bool { return segmentName.MatchString(name) }

// eventID matches the IDs of tracked objects (detect.newEventID), and of
// object periods saved before they had IDs.
var eventID = regexp.MustCompile(`^\d{8}-\d{6}-[0-9a-f]{6}$`)

// IsEventID reports whether id is a valid tracked object ID, which makes it
// safe to use in a snapshot's file name.
func IsEventID(id string) bool { return eventID.MatchString(id) }

// SnapshotPath is where the snapshot of a tracked object is saved, in a
// snapshots folder inside the camera's recordings folder.
func SnapshotPath(cameraDir, id string) string {
	return filepath.Join(cameraDir, "snapshots", id+".jpg")
}

// SaveSnapshot writes a tracked object's snapshot, creating the folder.
func SaveSnapshot(cameraDir, id string, jpeg []byte) error {
	p := SnapshotPath(cameraDir, id)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, jpeg, 0o644)
}

// ReviewThumbPath is where a review item's thumbnail is saved, next to the
// snapshots.
func ReviewThumbPath(cameraDir, id string) string {
	return filepath.Join(cameraDir, "snapshots", "review-"+id+".jpg")
}

// SaveReviewThumb writes a review item's thumbnail. It changes while the
// item is in progress, so it's written to a temporary file first and moved
// into place: a browser never reads half of it.
func SaveReviewThumb(cameraDir, id string, jpeg []byte) error {
	p := ReviewThumbPath(cameraDir, id)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, jpeg, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		// On Windows this fails while a browser is reading the old one; the
		// next change writes it again.
		os.Remove(tmp)
		return err
	}
	return nil
}

// List returns the segments in dir, newest first.
func List(dir string) ([]Segment, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []Segment{}, nil
	}
	if err != nil {
		return nil, err
	}
	segments := []Segment{}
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
		segments = append(segments, Segment{File: e.Name(), Start: start, Size: info.Size(), Modified: info.ModTime()})
	}
	sort.Slice(segments, func(i, j int) bool { return segments[i].Start.After(segments[j].Start) })
	return segments, nil
}
