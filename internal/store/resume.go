package store

import (
	"database/sql"
	"fmt"
	"time"
)

// ResumePositionEntry is one saved per-track resume position resolved against
// the current library.
type ResumePositionEntry struct {
	TrackID    string
	Path       string
	Title      string
	Artist     string
	PositionMs int64
	DurationMs int64
	UpdatedAt  time.Time
}

// SaveResumePosition stores (or replaces) the resume position of trackID in
// milliseconds.  A non-positive position clears the row instead.
func (s *Store) SaveResumePosition(trackID string, positionMs int64) error {
	if trackID == "" {
		return nil
	}
	if positionMs <= 0 {
		return s.ClearResumePosition(trackID)
	}
	_, err := s.db.Exec(
		`INSERT INTO track_resume(track_id, position_ms, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(track_id) DO UPDATE SET
		     position_ms = excluded.position_ms,
		     updated_at  = excluded.updated_at`,
		trackID, positionMs, time.Now().Unix(),
	)
	if err != nil {
		return fmt.Errorf("save resume position: %w", err)
	}
	return nil
}

// ResumePosition returns the saved position in milliseconds for trackID and
// whether a row exists.
func (s *Store) ResumePosition(trackID string) (int64, bool, error) {
	if trackID == "" {
		return 0, false, nil
	}
	var ms int64
	err := s.db.QueryRow(`SELECT position_ms FROM track_resume WHERE track_id = ?`, trackID).Scan(&ms)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("resume position: %w", err)
	}
	return ms, true, nil
}

// ClearResumePosition deletes the saved position of trackID.
func (s *Store) ClearResumePosition(trackID string) error {
	if trackID == "" {
		return nil
	}
	if _, err := s.db.Exec(`DELETE FROM track_resume WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("clear resume position: %w", err)
	}
	return nil
}

// ClearAllResumePositions deletes every saved resume position and returns the
// number of removed rows.
func (s *Store) ClearAllResumePositions() (int, error) {
	res, err := s.db.Exec(`DELETE FROM track_resume`)
	if err != nil {
		return 0, fmt.Errorf("clear resume positions: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// CountResumePositions returns the number of saved resume positions.
func (s *Store) CountResumePositions() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM track_resume`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count resume positions: %w", err)
	}
	return n, nil
}

// ListResumePositions returns every saved resume position whose track still
// exists in the library, ordered by path ascending (then track ID).
func (s *Store) ListResumePositions() ([]ResumePositionEntry, error) {
	rows, err := s.db.Query(
		`SELECT r.track_id, t.path, t.title, t.artist, r.position_ms, t.duration_ms, r.updated_at
		 FROM track_resume r
		 JOIN tracks t ON t.id = r.track_id
		 ORDER BY t.path ASC, r.track_id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list resume positions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ResumePositionEntry
	for rows.Next() {
		var e ResumePositionEntry
		var updated int64
		if err := rows.Scan(&e.TrackID, &e.Path, &e.Title, &e.Artist, &e.PositionMs, &e.DurationMs, &updated); err != nil {
			return nil, fmt.Errorf("scan resume position: %w", err)
		}
		if updated > 0 {
			e.UpdatedAt = time.Unix(updated, 0)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("resume position rows: %w", err)
	}
	return out, nil
}
