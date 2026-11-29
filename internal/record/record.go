// Package record lists recorded segments and deletes old ones.
package record

import (
	"context"
	"log/slog"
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
}

// IsSegmentName reports whether name is a valid segment file name. Use it to
// validate names from requests before touching the file system.
func IsSegmentName(name string) bool { return segmentName.MatchString(name) }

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
		segments = append(segments, Segment{File: e.Name(), Start: start, Size: info.Size()})
	}
	sort.Slice(segments, func(i, j int) bool { return segments[i].Start.After(segments[j].Start) })
	return segments, nil
}

// Prune deletes segments in each camera folder under root that were last
// written more than retain ago, and returns how many it deleted.
func Prune(root string, retain time.Duration, now time.Time) (int, error) {
	cutoff := now.Add(-retain)
	cams, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	deleted := 0
	for _, cam := range cams {
		if !cam.IsDir() {
			continue
		}
		dir := filepath.Join(root, cam.Name())
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || !IsSegmentName(f.Name()) {
				continue
			}
			info, err := f.Info()
			if err != nil || !info.ModTime().Before(cutoff) {
				continue
			}
			if os.Remove(filepath.Join(dir, f.Name())) == nil {
				deleted++
			}
		}
	}
	return deleted, nil
}

// RunRetention prunes old segments every interval until ctx is canceled.
func RunRetention(ctx context.Context, root string, retainDays int, interval time.Duration, log *slog.Logger) {
	if retainDays <= 0 {
		return
	}
	retain := time.Duration(retainDays) * 24 * time.Hour
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		n, err := Prune(root, retain, time.Now())
		if err != nil {
			log.Error("retention failed", "err", err)
		} else if n > 0 {
			log.Info("deleted old recordings", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
