// Package catalog keeps an index of recorded segments, and the motion
// periods found in them, in SQLite.
//
// The MP4 files on disk are the source of truth for segments; the catalog
// only remembers what is there, so listing and the timeline don't have to
// read every folder. Deleting the database file is safe: Sync rebuilds the
// segments from disk. Motion periods exist only here, so they're lost then.
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, so builds need no C compiler

	"github.com/davidyusaku-13/sloop/internal/events"
	"github.com/davidyusaku-13/sloop/internal/record"
)

// errNewerSchema means a newer Sloop made the database. It isn't damaged,
// so Open leaves it alone instead of replacing it.
var errNewerSchema = errors.New("made by a newer version of Sloop")

// schemaVersion is stored in SQLite's user_version. Bump it with a new entry
// in migrations when the schema changes.
const schemaVersion = 6

var migrations = []string{
	// 1: segments.
	`CREATE TABLE segments (
		camera   TEXT    NOT NULL,
		file     TEXT    NOT NULL,
		start_ms INTEGER NOT NULL,
		end_ms   INTEGER NOT NULL,
		bytes    INTEGER NOT NULL,
		PRIMARY KEY (camera, file)
	) WITHOUT ROWID;
	CREATE INDEX segments_camera_start ON segments (camera, start_ms);`,
	// 2: motion periods.
	`CREATE TABLE motion (
		camera   TEXT    NOT NULL,
		start_ms INTEGER NOT NULL,
		end_ms   INTEGER NOT NULL
	);
	CREATE INDEX motion_camera_start ON motion (camera, start_ms);`,
	// 3: object periods, one row per label seen.
	`CREATE TABLE objects (
		camera   TEXT    NOT NULL,
		label    TEXT    NOT NULL,
		start_ms INTEGER NOT NULL,
		end_ms   INTEGER NOT NULL,
		score    REAL    NOT NULL
	);
	CREATE INDEX objects_camera_start ON objects (camera, start_ms);`,
	// 4: object periods become tracked objects, with an ID, the best box and
	// a snapshot. Older periods get an ID from their start time and row.
	`ALTER TABLE objects ADD COLUMN id TEXT;
	ALTER TABLE objects ADD COLUMN box_x REAL;
	ALTER TABLE objects ADD COLUMN box_y REAL;
	ALTER TABLE objects ADD COLUMN box_w REAL;
	ALTER TABLE objects ADD COLUMN box_h REAL;
	ALTER TABLE objects ADD COLUMN snapshot INTEGER NOT NULL DEFAULT 0;
	UPDATE objects SET id = strftime('%Y%m%d-%H%M%S', start_ms / 1000, 'unixepoch', 'localtime') || '-' || printf('%06x', rowid);
	CREATE UNIQUE INDEX objects_camera_id ON objects (camera, id);`,
	// 5: the zones each tracked object entered, comma separated.
	`ALTER TABLE objects ADD COLUMN zones TEXT NOT NULL DEFAULT '';`,
	// 6: review items (alerts and detections), and who has reviewed them.
	// end_ms is NULL while an item is in progress. objects, detections and
	// zones are comma separated.
	`CREATE TABLE reviews (
		camera     TEXT    NOT NULL,
		id         TEXT    NOT NULL,
		severity   TEXT    NOT NULL,
		start_ms   INTEGER NOT NULL,
		end_ms     INTEGER,
		objects    TEXT    NOT NULL DEFAULT '',
		detections TEXT    NOT NULL DEFAULT '',
		zones      TEXT    NOT NULL DEFAULT '',
		thumb      INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (camera, id)
	) WITHOUT ROWID;
	CREATE INDEX reviews_start ON reviews (start_ms);
	CREATE TABLE reviewed (
		user   TEXT NOT NULL,
		camera TEXT NOT NULL,
		id     TEXT NOT NULL,
		PRIMARY KEY (user, camera, id)
	) WITHOUT ROWID;`,
}

// Segment is one recorded file.
type Segment struct {
	Camera string    `json:"camera"`
	File   string    `json:"file"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
	Bytes  int64     `json:"size"`
	// Motion is true when a motion period overlaps the segment.
	Motion bool `json:"motion"`
	// Objects are the labels seen during the segment, sorted.
	Objects []string `json:"objects"`
}

// ObjectPeriod is one tracked object: the span of time it was in view, with
// its best detection.
type ObjectPeriod struct {
	ID    string    `json:"id"`
	Label string    `json:"label"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Score float64   `json:"score"`
	// Box is where the object was in the snapshot, in shares of the frame.
	// It's null for periods saved before Sloop tracked objects.
	Box *Box `json:"box"`
	// Snapshot is true when a snapshot of the object was saved.
	Snapshot bool `json:"snapshot"`
	// Zones are the zones the object entered, in order.
	Zones []string `json:"zones"`
	// Recording is the segment the object first appears in, once it's
	// indexed, and how many seconds into it. Only listing fills it in.
	Recording *RecordingAt `json:"recording"`
}

// Box is a rectangle in shares of the frame (0 to 1).
type Box struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// RecordingAt is a moment in a recorded segment.
type RecordingAt struct {
	File   string  `json:"file"`
	Offset float64 `json:"offset"` // seconds from the segment's start
}

// Period is a span of time with motion.
type Period struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Day summarizes one camera's recordings on one calendar day.
type Day struct {
	Date     string  `json:"date"` // YYYY-MM-DD, local time
	Segments int     `json:"segments"`
	Seconds  float64 `json:"seconds"`
	Bytes    int64   `json:"size"`
	// MotionSegments counts the day's segments with motion.
	MotionSegments int `json:"motion_segments"`
	// Objects counts, per label, the day's segments it was seen in.
	Objects map[string]int `json:"objects"`
}

type Catalog struct {
	db  *sql.DB
	log *slog.Logger
	bus *events.Bus
	now func() time.Time

	retentionMu sync.Mutex
	retention   map[string]EventRetention
}

// Open opens (or creates) the catalog database at path. If the file exists
// but can't be read, it is moved aside and a new one is started, since the
// catalog can always be rebuilt from the recordings.
func Open(path string, log *slog.Logger, bus *events.Bus) (*Catalog, error) {
	c, err := open(path, log, bus)
	if err == nil {
		return c, nil
	}
	if errors.Is(err, errNewerSchema) {
		return nil, fmt.Errorf("%w; update Sloop, or delete %s to rebuild it from the recordings", err, path)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		return nil, err
	}
	broken := path + ".broken-" + time.Now().Format("20060102-150405")
	log.Warn("recordings database is unreadable; starting a new one", "err", err, "moved_to", broken)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		os.Rename(path+suffix, broken+suffix)
	}
	return open(path, log, bus)
}

func open(path string, log *slog.Logger, bus *events.Bus) (*Catalog, error) {
	// WAL lets the web server read while the indexer writes; busy_timeout
	// waits briefly instead of failing when the database is locked.
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	c := &Catalog{db: db, log: log, bus: bus, now: time.Now}
	if err := c.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("recordings database %s: %w", path, err)
	}
	if err := c.closeOpenReviews(); err != nil {
		db.Close()
		return nil, fmt.Errorf("recordings database %s: %w", path, err)
	}
	return c, nil
}

func (c *Catalog) migrate() error {
	var version int
	if err := c.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > schemaVersion {
		return fmt.Errorf("%w (schema %d, this one knows %d)", errNewerSchema, version, schemaVersion)
	}
	for v := version; v < schemaVersion; v++ {
		tx, err := c.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[v]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrate to schema %d: %w", v+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) Close() error { return c.db.Close() }

// SegmentLength tells Sync how long each camera's segments are, so it can
// tell a finished segment from the one still being written.
type SegmentLength func(camera string) time.Duration

// Sync makes the catalog match the folders under root: it adds finished
// segments it doesn't know, updates ones whose size changed, and removes
// rows whose file is gone. It returns how many segments it added.
func (c *Catalog) Sync(ctx context.Context, root string, segLen SegmentLength) (int, error) {
	dirs, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	added := 0
	onDisk := map[string]bool{}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		onDisk[d.Name()] = true
		n, err := c.syncCamera(ctx, root, d.Name(), segLen(d.Name()))
		if err != nil {
			return added, fmt.Errorf("camera %s: %w", d.Name(), err)
		}
		added += n
	}
	// Folders removed entirely (by hand): drop their rows too.
	rows, err := c.db.QueryContext(ctx, "SELECT DISTINCT camera FROM segments")
	if err != nil {
		return added, err
	}
	var gone []string
	for rows.Next() {
		var cam string
		if rows.Scan(&cam) == nil && !onDisk[cam] {
			gone = append(gone, cam)
		}
	}
	rows.Close()
	for _, cam := range gone {
		if _, err := c.db.ExecContext(ctx, "DELETE FROM segments WHERE camera = ?", cam); err != nil {
			return added, err
		}
	}
	return added, c.pruneMotion(ctx, root)
}

type known struct {
	bytes int64
	endMs int64
}

func (c *Catalog) syncCamera(ctx context.Context, root, camera string, segLen time.Duration) (int, error) {
	disk, err := record.List(filepath.Join(root, camera))
	if err != nil {
		return 0, err
	}
	have := map[string]known{}
	rows, err := c.db.QueryContext(ctx, "SELECT file, bytes, end_ms FROM segments WHERE camera = ?", camera)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var f string
		var k known
		if err := rows.Scan(&f, &k.bytes, &k.endMs); err == nil {
			have[f] = k
		}
	}
	rows.Close()

	// A segment counts as finished once its file hasn't been written for a
	// whole segment length plus some slack. That rules out the file ffmpeg
	// is writing now, but still picks up the last file of a camera that
	// stopped recording.
	cutoff := c.now().Add(-(segLen + 30*time.Second))

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var added []Segment
	for _, s := range disk {
		k, ok := have[s.File]
		delete(have, s.File)
		if s.Modified.After(cutoff) {
			continue
		}
		seg := Segment{Camera: camera, File: s.File, Start: s.Start, End: s.Modified, Bytes: s.Size}
		if seg.End.Before(seg.Start) {
			seg.End = seg.Start
		}
		if ok && k.bytes == seg.Bytes && k.endMs == seg.End.UnixMilli() {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO segments (camera, file, start_ms, end_ms, bytes) VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT (camera, file) DO UPDATE SET end_ms = excluded.end_ms, bytes = excluded.bytes`,
			camera, seg.File, seg.Start.UnixMilli(), seg.End.UnixMilli(), seg.Bytes); err != nil {
			return 0, err
		}
		if !ok {
			added = append(added, seg)
		}
	}
	// What's left in have is no longer on disk.
	for f := range have {
		if _, err := tx.ExecContext(ctx, "DELETE FROM segments WHERE camera = ? AND file = ?", camera, f); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	for _, seg := range added {
		c.bus.Publish(events.Event{Type: events.RecordingAdded, Camera: camera, Data: seg})
	}
	return len(added), nil
}

// Remove drops segments right away, for example after the storage janitor
// deleted their files, instead of waiting for the next Sync.
func (c *Catalog) Remove(ctx context.Context, refs []record.SegmentRef) error {
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range refs {
		if _, err := tx.ExecContext(ctx, "DELETE FROM segments WHERE camera = ? AND file = ?", r.Camera, r.File); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// List returns a camera's segments that overlap [from, to), newest first.
// A zero from or to leaves that side open; limit <= 0 means no limit.
func (c *Catalog) List(ctx context.Context, camera string, from, to time.Time, limit int) ([]Segment, error) {
	q := "SELECT file, start_ms, end_ms, bytes, " + hasMotion + ", " + objectLabels + " FROM segments WHERE camera = ?"
	args := []any{camera}
	if !from.IsZero() {
		q += " AND end_ms > ?"
		args = append(args, from.UnixMilli())
	}
	if !to.IsZero() {
		q += " AND start_ms < ?"
		args = append(args, to.UnixMilli())
	}
	q += " ORDER BY start_ms DESC"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := c.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Segment{}
	for rows.Next() {
		var s Segment
		var startMs, endMs int64
		var labels sql.NullString
		if err := rows.Scan(&s.File, &startMs, &endMs, &s.Bytes, &s.Motion, &labels); err != nil {
			return nil, err
		}
		s.Objects = splitLabels(labels)
		s.Camera = camera
		s.Start, s.End = time.UnixMilli(startMs), time.UnixMilli(endMs)
		out = append(out, s)
	}
	return out, rows.Err()
}

// Days summarizes a camera's recordings per local calendar day, newest
// first. A segment counts toward the day it started on.
func (c *Catalog) Days(ctx context.Context, camera string) ([]Day, error) {
	rows, err := c.db.QueryContext(ctx,
		"SELECT start_ms, end_ms, bytes, "+hasMotion+", "+objectLabels+" FROM segments WHERE camera = ? ORDER BY start_ms DESC", camera)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// Grouping in Go instead of SQL keeps the day boundaries in the
	// computer's time zone, including daylight saving changes.
	out := []Day{}
	for rows.Next() {
		var startMs, endMs, bytes int64
		var motion bool
		var labels sql.NullString
		if err := rows.Scan(&startMs, &endMs, &bytes, &motion, &labels); err != nil {
			return nil, err
		}
		date := time.UnixMilli(startMs).Format("2006-01-02")
		if len(out) == 0 || out[len(out)-1].Date != date {
			out = append(out, Day{Date: date, Objects: map[string]int{}})
		}
		d := &out[len(out)-1]
		d.Segments++
		d.Seconds += float64(endMs-startMs) / 1000
		d.Bytes += bytes
		if motion {
			d.MotionSegments++
		}
		for _, l := range splitLabels(labels) {
			d.Objects[l]++
		}
	}
	return out, rows.Err()
}

// hasMotion is a SELECT column that is true when a motion period overlaps
// the segment row it's evaluated for.
const hasMotion = `EXISTS (SELECT 1 FROM motion m WHERE m.camera = segments.camera
	AND m.start_ms < segments.end_ms AND m.end_ms >= segments.start_ms)`

// objectLabels is a SELECT column with the labels, comma separated, of the
// object periods overlapping the segment row, or NULL.
const objectLabels = `(SELECT group_concat(DISTINCT o.label) FROM objects o WHERE o.camera = segments.camera
	AND o.start_ms < segments.end_ms AND o.end_ms >= segments.start_ms)`

func splitLabels(s sql.NullString) []string {
	if !s.Valid || s.String == "" {
		return []string{}
	}
	out := strings.Split(s.String, ",")
	sort.Strings(out)
	return out
}

// AddObject saves a tracked object. Its ID must be unique for the camera.
func (c *Catalog) AddObject(ctx context.Context, camera string, p ObjectPeriod) error {
	var x, y, w, h sql.NullFloat64
	if b := p.Box; b != nil {
		x, y, w, h = nullFloat(b.X), nullFloat(b.Y), nullFloat(b.W), nullFloat(b.H)
	}
	_, err := c.db.ExecContext(ctx,
		`INSERT INTO objects (camera, id, label, start_ms, end_ms, score, box_x, box_y, box_w, box_h, snapshot, zones)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		camera, p.ID, p.Label, p.Start.UnixMilli(), p.End.UnixMilli(), p.Score, x, y, w, h, p.Snapshot, strings.Join(p.Zones, ","))
	return err
}

func nullFloat(f float64) sql.NullFloat64 { return sql.NullFloat64{Float64: f, Valid: true} }

// objectRecording is a SELECT column with the segment that holds an
// object's start, as "file|start_ms", or NULL.
const objectRecording = `(SELECT s.file || '|' || s.start_ms FROM segments s WHERE s.camera = objects.camera
	AND s.start_ms <= objects.start_ms AND s.end_ms > objects.start_ms ORDER BY s.start_ms DESC LIMIT 1)`

// Objects returns a camera's tracked objects that overlap [from, to), newest
// first, with the same rules for from, to and limit as Motion.
func (c *Catalog) Objects(ctx context.Context, camera string, from, to time.Time, limit int) ([]ObjectPeriod, error) {
	q := "SELECT id, label, start_ms, end_ms, score, box_x, box_y, box_w, box_h, snapshot, zones, " + objectRecording + " FROM objects WHERE camera = ?"
	args := []any{camera}
	if !from.IsZero() {
		q += " AND end_ms >= ?"
		args = append(args, from.UnixMilli())
	}
	if !to.IsZero() {
		q += " AND start_ms < ?"
		args = append(args, to.UnixMilli())
	}
	q += " ORDER BY start_ms DESC"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := c.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ObjectPeriod{}
	for rows.Next() {
		var p ObjectPeriod
		var startMs, endMs int64
		var x, y, w, h sql.NullFloat64
		var rec sql.NullString
		var zones string
		if err := rows.Scan(&p.ID, &p.Label, &startMs, &endMs, &p.Score, &x, &y, &w, &h, &p.Snapshot, &zones, &rec); err != nil {
			return nil, err
		}
		p.Zones = []string{}
		if zones != "" {
			p.Zones = strings.Split(zones, ",")
		}
		p.Start, p.End = time.UnixMilli(startMs), time.UnixMilli(endMs)
		if x.Valid && y.Valid && w.Valid && h.Valid {
			p.Box = &Box{X: x.Float64, Y: y.Float64, W: w.Float64, H: h.Float64}
		}
		if file, segStart, ok := strings.Cut(rec.String, "|"); rec.Valid && ok {
			if ms, err := strconv.ParseInt(segStart, 10, 64); err == nil {
				p.Recording = &RecordingAt{File: file, Offset: float64(startMs-ms) / 1000}
			}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AddMotion saves a motion period.
func (c *Catalog) AddMotion(ctx context.Context, camera string, p Period) error {
	_, err := c.db.ExecContext(ctx, "INSERT INTO motion (camera, start_ms, end_ms) VALUES (?, ?, ?)",
		camera, p.Start.UnixMilli(), p.End.UnixMilli())
	return err
}

// Motion returns a camera's motion periods that overlap [from, to), newest
// first. A zero from or to leaves that side open; limit <= 0 means no limit.
func (c *Catalog) Motion(ctx context.Context, camera string, from, to time.Time, limit int) ([]Period, error) {
	q := "SELECT start_ms, end_ms FROM motion WHERE camera = ?"
	args := []any{camera}
	if !from.IsZero() {
		q += " AND end_ms >= ?"
		args = append(args, from.UnixMilli())
	}
	if !to.IsZero() {
		q += " AND start_ms < ?"
		args = append(args, to.UnixMilli())
	}
	q += " ORDER BY start_ms DESC"
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := c.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Period{}
	for rows.Next() {
		var startMs, endMs int64
		if err := rows.Scan(&startMs, &endMs); err != nil {
			return nil, err
		}
		out = append(out, Period{Start: time.UnixMilli(startMs), End: time.UnixMilli(endMs)})
	}
	return out, rows.Err()
}

// pruneMotion drops motion and object periods and review items that ended
// before a camera's oldest recording, since the video they point at is gone,
// and their snapshots and thumbnails under root. A camera with no recordings
// keeps them.
func (c *Catalog) pruneMotion(ctx context.Context, root string) error {
	const before = ` WHERE end_ms < COALESCE((SELECT MIN(start_ms) FROM segments s WHERE s.camera = %[1]s.camera), 0)`
	rows, err := c.db.QueryContext(ctx, "SELECT camera, id FROM objects"+fmt.Sprintf(before, "objects")+" AND snapshot")
	if err != nil {
		return err
	}
	var snapshots []string
	for rows.Next() {
		var cam, id string
		if rows.Scan(&cam, &id) == nil && record.IsEventID(id) {
			snapshots = append(snapshots, record.SnapshotPath(filepath.Join(root, cam), id))
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err // deleting the rows now would leave their snapshots behind
	}
	if err := c.expireReviews(ctx, root); err != nil {
		return err
	}
	thumbs, err := c.oldReviewThumbs(ctx, root, fmt.Sprintf(before, "reviews"))
	if err != nil {
		return err
	}
	snapshots = append(snapshots, thumbs...)
	for _, table := range []string{"motion", "objects", "reviews"} {
		if _, err := c.db.ExecContext(ctx, "DELETE FROM "+table+fmt.Sprintf(before, table)); err != nil {
			return err
		}
	}
	if _, err := c.db.ExecContext(ctx, `DELETE FROM reviewed WHERE NOT EXISTS
		(SELECT 1 FROM reviews r WHERE r.camera = reviewed.camera AND r.id = reviewed.id)`); err != nil {
		return err
	}
	for _, p := range snapshots {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			c.log.Warn("deleting an old snapshot failed", "file", p, "err", err)
		}
	}
	return nil
}

// Run syncs every interval and removes segments as soon as the storage
// janitor reports deleting them, until ctx is canceled. It needs the
// catalog to have a bus.
func (c *Catalog) Run(ctx context.Context, root string, segLen SegmentLength, interval time.Duration) {
	sub := c.bus.Subscribe(64)
	defer func() { sub.Close() }() // sub is replaced if it falls behind
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := c.Sync(ctx, root, segLen); err != nil && ctx.Err() == nil {
				c.log.Error("updating the recordings database failed", "err", err)
			}
		case e, ok := <-sub.C():
			if !ok {
				// Fell behind on events; the next Sync catches up.
				sub = c.bus.Subscribe(64)
				continue
			}
			if d, isDeleted := e.Data.(record.DeletedData); isDeleted && e.Type == events.StorageDeleted {
				if err := c.Remove(ctx, d.Files); err != nil && ctx.Err() == nil {
					c.log.Error("removing deleted recordings from the database failed", "err", err)
				}
			}
		}
	}
}
