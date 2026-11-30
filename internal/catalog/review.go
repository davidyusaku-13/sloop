package catalog

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/davidyusaku-13/sloop/internal/record"
	"github.com/davidyusaku-13/sloop/internal/review"
)

// ReviewItem is a saved review item, as listed for one user.
type ReviewItem struct {
	review.Item
	// Thumbnail is true when a thumbnail was saved.
	Thumbnail bool `json:"thumbnail"`
	// Reviewed is true when the user listing it marked it reviewed.
	Reviewed bool `json:"reviewed"`
	// Recording is the segment the item starts in, once it's indexed.
	Recording *RecordingAt `json:"recording"`
}

// ReviewRef names one review item.
type ReviewRef struct {
	Camera string `json:"camera"`
	ID     string `json:"id"`
}

// ReviewQuery picks review items. Zero fields don't filter.
type ReviewQuery struct {
	Cameras  []string
	Severity review.Severity
	// From and To pick items that overlap [From, To); an item in progress
	// overlaps everything after its start.
	From, To time.Time
	// User is whose reviewed marks to use. Reviewed, when set, keeps only
	// the items that user has (or hasn't) reviewed.
	User     string
	Reviewed *bool
	Limit    int
}

// SaveReview adds a review item or updates it, as it starts, changes and
// ends. thumb says whether its thumbnail is saved; once it is, it stays.
func (c *Catalog) SaveReview(ctx context.Context, it review.Item, thumb bool) error {
	var end sql.NullInt64
	if it.End != nil {
		end = sql.NullInt64{Int64: it.End.UnixMilli(), Valid: true}
	}
	_, err := c.db.ExecContext(ctx,
		`INSERT INTO reviews (camera, id, severity, start_ms, end_ms, objects, detections, zones, thumb)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (camera, id) DO UPDATE SET severity = excluded.severity, end_ms = excluded.end_ms,
		   objects = excluded.objects, detections = excluded.detections, zones = excluded.zones,
		   thumb = max(thumb, excluded.thumb)`,
		it.Camera, it.ID, string(it.Severity), it.Start.UnixMilli(), end,
		strings.Join(it.Objects, ","), strings.Join(it.Detections, ","), strings.Join(it.Zones, ","), thumb)
	return err
}

// reviewRecording is a SELECT column with the segment that holds an item's
// start, as "file|start_ms", or NULL.
const reviewRecording = `(SELECT s.file || '|' || s.start_ms FROM segments s WHERE s.camera = reviews.camera
	AND s.start_ms <= reviews.start_ms AND s.end_ms > reviews.start_ms ORDER BY s.start_ms DESC LIMIT 1)`

// Reviews returns the review items q picks, newest first.
func (c *Catalog) Reviews(ctx context.Context, q ReviewQuery) ([]ReviewItem, error) {
	query := `SELECT camera, id, severity, start_ms, end_ms, objects, detections, zones, thumb,
		EXISTS (SELECT 1 FROM reviewed v WHERE v.user = ? AND v.camera = reviews.camera AND v.id = reviews.id), ` +
		reviewRecording + ` FROM reviews WHERE 1`
	args := []any{q.User}
	if len(q.Cameras) > 0 {
		query += " AND camera IN (?" + strings.Repeat(", ?", len(q.Cameras)-1) + ")"
		for _, cam := range q.Cameras {
			args = append(args, cam)
		}
	}
	if q.Severity != "" {
		query += " AND severity = ?"
		args = append(args, string(q.Severity))
	}
	if !q.From.IsZero() {
		query += " AND (end_ms IS NULL OR end_ms >= ?)"
		args = append(args, q.From.UnixMilli())
	}
	if !q.To.IsZero() {
		query += " AND start_ms < ?"
		args = append(args, q.To.UnixMilli())
	}
	if q.Reviewed != nil {
		query += " AND EXISTS (SELECT 1 FROM reviewed v WHERE v.user = ? AND v.camera = reviews.camera AND v.id = reviews.id) = ?"
		args = append(args, q.User, *q.Reviewed)
	}
	query += " ORDER BY start_ms DESC"
	if q.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, q.Limit)
	}
	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReviewItem{}
	for rows.Next() {
		var it ReviewItem
		var sev, objects, detections, zones string
		var startMs int64
		var endMs sql.NullInt64
		var rec sql.NullString
		if err := rows.Scan(&it.Camera, &it.ID, &sev, &startMs, &endMs, &objects, &detections, &zones,
			&it.Thumbnail, &it.Reviewed, &rec); err != nil {
			return nil, err
		}
		it.Severity = review.Severity(sev)
		it.Start = time.UnixMilli(startMs)
		if endMs.Valid {
			end := time.UnixMilli(endMs.Int64)
			it.End = &end
		}
		it.Objects, it.Detections, it.Zones = splitList(objects), splitList(detections), splitList(zones)
		if file, segStart, ok := strings.Cut(rec.String, "|"); rec.Valid && ok {
			if ms, err := strconv.ParseInt(segStart, 10, 64); err == nil {
				it.Recording = &RecordingAt{File: file, Offset: float64(startMs-ms) / 1000}
			}
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// splitList splits a comma-separated column, keeping the order.
func splitList(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Split(s, ",")
}

// SetReviewed marks items as reviewed by user, or not.
func (c *Catalog) SetReviewed(ctx context.Context, user string, refs []ReviewRef, reviewed bool) error {
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt := "DELETE FROM reviewed WHERE user = ? AND camera = ? AND id = ?"
	if reviewed {
		stmt = "INSERT OR IGNORE INTO reviewed (user, camera, id) VALUES (?, ?, ?)"
	}
	for _, r := range refs {
		if _, err := tx.ExecContext(ctx, stmt, user, r.Camera, r.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// closeOpenReviews ends the items a previous run left in progress, when it
// stopped without ending them: at the last end of their tracked objects, or
// at their start.
func (c *Catalog) closeOpenReviews() error {
	_, err := c.db.Exec(`UPDATE reviews SET end_ms = max(start_ms, COALESCE((SELECT MAX(o.end_ms) FROM objects o
		WHERE o.camera = reviews.camera AND instr(',' || reviews.detections || ',', ',' || o.id || ',') > 0), start_ms))
		WHERE end_ms IS NULL`)
	return err
}

// oldReviewThumbs lists the thumbnail files of the review items the WHERE
// clause where picks, under root.
func (c *Catalog) oldReviewThumbs(ctx context.Context, root, where string) ([]string, error) {
	rows, err := c.db.QueryContext(ctx, "SELECT camera, id FROM reviews"+where+" AND thumb")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var cam, id string
		if rows.Scan(&cam, &id) == nil && record.IsEventID(id) {
			out = append(out, record.ReviewThumbPath(filepath.Join(root, cam), id))
		}
	}
	return out, rows.Err()
}

// EventKeep is how long the recordings around one severity's review items
// are kept, like Frigate's record.alerts and record.detections.
type EventKeep struct {
	// PreCapture and PostCapture widen each item.
	PreCapture, PostCapture time.Duration
	// Days to keep items, and the recordings they keep, after they end.
	Days float64
	// Mode is which overlapping segments are kept: "all", "motion" (with
	// motion or objects) or "active_objects" (with objects).
	Mode string
}

// EventRetention is a camera's EventKeep for alerts and for detections.
type EventRetention struct{ Alerts, Detections EventKeep }

// SetEventRetention sets the cameras whose review items keep recordings and
// expire after their days. Cameras not in it keep neither.
func (c *Catalog) SetEventRetention(r map[string]EventRetention) {
	c.retentionMu.Lock()
	defer c.retentionMu.Unlock()
	c.retention = r
}

func (c *Catalog) eventRetention(camera string) (EventRetention, bool) {
	c.retentionMu.Lock()
	defer c.retentionMu.Unlock()
	r, ok := c.retention[camera]
	return r, ok
}

// segment activity, for EventKeep.Mode.
const (
	segHasMotion = `EXISTS (SELECT 1 FROM motion m WHERE m.camera = s.camera AND m.start_ms < s.end_ms AND m.end_ms >= s.start_ms)`
	segHasObject = `EXISTS (SELECT 1 FROM objects o WHERE o.camera = s.camera AND o.start_ms < s.end_ms AND o.end_ms >= s.start_ms)`
)

// keepsClause is the SQL condition for a review item r of severity sev
// keeping segment s, with its four numbers as arguments.
func keepsClause(sev review.Severity, k EventKeep, now time.Time) (string, []any) {
	mode := "1"
	switch k.Mode {
	case "motion":
		mode = "(" + segHasMotion + " OR " + segHasObject + ")"
	case "active_objects":
		mode = segHasObject
	}
	expires := now.Add(-time.Duration(k.Days * float64(24*time.Hour)))
	return `(r.severity = ? AND r.start_ms - ? <= s.end_ms
		AND (r.end_ms IS NULL OR (r.end_ms + ? >= s.start_ms AND r.end_ms >= ?)) AND ` + mode + `)`,
		[]any{string(sev), k.PreCapture.Milliseconds(), k.PostCapture.Milliseconds(), expires.UnixMilli()}
}

// EventSegments returns the files of a camera's segments that started
// before before and that its alerts and detections keep: segments that
// overlap an item, widened by its pre- and post-capture, that hasn't
// expired, and that its mode keeps. An item in progress keeps everything
// from its start. A camera without event retention gets nil.
func (c *Catalog) EventSegments(ctx context.Context, camera string, before time.Time) (map[string]bool, error) {
	ret, ok := c.eventRetention(camera)
	if !ok {
		return nil, nil
	}
	now := c.now()
	alerts, aArgs := keepsClause(review.Alert, ret.Alerts, now)
	detections, dArgs := keepsClause(review.Detection, ret.Detections, now)
	q := `SELECT s.file FROM segments s WHERE s.camera = ? AND s.start_ms < ? AND EXISTS (
		SELECT 1 FROM reviews r WHERE r.camera = s.camera AND (` + alerts + ` OR ` + detections + `))`
	args := append([]any{camera, before.UnixMilli()}, append(aArgs, dArgs...)...)
	rows, err := c.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var file string
		if err := rows.Scan(&file); err != nil {
			return nil, err
		}
		out[file] = true
	}
	return out, rows.Err()
}

// expiredReviews is the WHERE clause, with its arguments, for the review
// items past their retain days, on the cameras with event retention.
func (c *Catalog) expiredReviews() (string, []any) {
	c.retentionMu.Lock()
	defer c.retentionMu.Unlock()
	if len(c.retention) == 0 {
		return "", nil
	}
	now := c.now()
	days := func(k EventKeep) int64 { return now.Add(-time.Duration(k.Days * float64(24*time.Hour))).UnixMilli() }
	var parts []string
	var args []any
	for _, cam := range slices.Sorted(maps.Keys(c.retention)) {
		r := c.retention[cam]
		parts = append(parts, "(camera = ? AND ((severity = 'alert' AND end_ms < ?) OR (severity = 'detection' AND end_ms < ?)))")
		args = append(args, cam, days(r.Alerts), days(r.Detections))
	}
	return " WHERE end_ms IS NOT NULL AND (" + strings.Join(parts, " OR ") + ")", args
}

// expireReviews deletes the review items past their retain days, with
// their thumbnails under root and their reviewed marks.
func (c *Catalog) expireReviews(ctx context.Context, root string) error {
	where, args := c.expiredReviews()
	if where == "" {
		return nil
	}
	rows, err := c.db.QueryContext(ctx, "SELECT camera, id FROM reviews"+where+" AND thumb", args...)
	if err != nil {
		return err
	}
	var thumbs []string
	for rows.Next() {
		var cam, id string
		if rows.Scan(&cam, &id) == nil && record.IsEventID(id) {
			thumbs = append(thumbs, record.ReviewThumbPath(filepath.Join(root, cam), id))
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := c.db.ExecContext(ctx, "DELETE FROM reviews"+where, args...); err != nil {
		return err
	}
	for _, p := range thumbs {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			c.log.Warn("deleting an old review thumbnail failed", "file", p, "err", err)
		}
	}
	return nil
}
