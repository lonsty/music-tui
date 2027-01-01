package store

import (
	"fmt"

	"github.com/lonsty/music-tui/internal/library"
)

// MaxTrackRating is the highest valid star rating.  Ratings are stored as
// integers in 0..MaxTrackRating; 0 means unrated.
const MaxTrackRating = library.MaxRating

// NormalizeRating clamps r into the valid 0..MaxTrackRating range.
func NormalizeRating(r int) int { return library.NormalizeRating(r) }

// SetTrackRating sets the star rating of track id (clamped to 0..5) and
// reports whether the stored value changed.  Unknown track IDs are a no-op
// returning changed=false and no error.
func (s *Store) SetTrackRating(id string, rating int) (bool, error) {
	changed, err := s.SetTrackRatings([]string{id}, rating)
	if err != nil {
		return false, err
	}
	return changed > 0, nil
}

// SetTrackRatings sets the star rating of every track in ids inside one
// transaction and returns the number of tracks whose rating actually changed.
// Empty IDs, duplicate IDs and IDs not present in the library are skipped.
func (s *Store) SetTrackRatings(ids []string, rating int) (int, error) {
	rating = NormalizeRating(rating)
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("set track ratings begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	seen := make(map[string]struct{}, len(ids))
	changed := 0
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		res, err := tx.Exec(`UPDATE tracks SET rating = ? WHERE id = ? AND rating <> ?`, rating, id, rating)
		if err != nil {
			return 0, fmt.Errorf("set track rating: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("set track rating: %w", err)
		}
		changed += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("set track ratings commit: %w", err)
	}
	return changed, nil
}

// ClearTrackRatings resets every non-zero track rating to 0 and returns the
// number of cleared tracks.
func (s *Store) ClearTrackRatings() (int, error) {
	res, err := s.db.Exec(`UPDATE tracks SET rating = 0 WHERE rating <> 0`)
	if err != nil {
		return 0, fmt.Errorf("clear track ratings: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("clear track ratings: %w", err)
	}
	return int(n), nil
}
