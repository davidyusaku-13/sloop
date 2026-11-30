package catalog

import (
	"context"
	"database/sql"
	"path/filepath"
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
