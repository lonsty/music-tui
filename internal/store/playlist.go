package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// Playlist represents a named, ordered collection of tracks.
type Playlist struct {
	// ID is a stable, opaque identifier derived from the playlist name and
	// creation time.  It is stored in the playlists.id column.
	ID string
	// Name is the human-readable playlist name.
	Name string
	// CreatedAt is when the playlist was created.
	CreatedAt time.Time
	// TrackCount is the number of tracks currently in the playlist.  It is
	// loaded with the playlist list so render code never queries per row.
	TrackCount int
	// TotalDuration is the summed duration of the tracks still in the library
	// that belong to this playlist; loaded with the playlist list.
	TotalDuration time.Duration
	// MissingCount is the number of playlist_tracks rows whose track ID no
	// longer exists in the library; loaded with the playlist list.
	MissingCount int
}

// FavoritesPlaylistID is the fixed ID of the built-in "Favorites" playlist.
// It is never derived from user input, so it is a stable constant rather than
// a hash.  The corresponding row is inserted by EnsureFavorites on startup.
const FavoritesPlaylistID = "favorites"

// EnsureFavorites creates the built-in Favorites playlist if it does not
// already exist.  Safe to call on every startup (INSERT OR IGNORE).
func (s *Store) EnsureFavorites() error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO playlists(id, name, created_at) VALUES (?, ?, ?)`,
		FavoritesPlaylistID, "Favorites", 0,
	)
	if err != nil {
		return fmt.Errorf("ensure favorites: %w", err)
	}
	return nil
}

// IsTrackInPlaylist returns true when trackID is in playlistID.
func (s *Store) IsTrackInPlaylist(playlistID, trackID string) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
		playlistID, trackID,
	).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("is track in playlist: %w", err)
	}
	return n > 0, nil
}

// ── Playlist CRUD ──────────────────────────────────────────────────────────────

// CreatePlaylist creates a new playlist with the given name and returns it.
// The ID is derived from the name and creation timestamp so it is stable for
// a given (name, time) pair but does not require an external UUID library.
func (s *Store) CreatePlaylist(name string) (Playlist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, fmt.Errorf("create playlist: empty name")
	}
	now := time.Now()
	key := fmt.Sprintf("%s\x00%d", name, now.UnixNano())
	h := sha256.Sum256([]byte(key))
	id := fmt.Sprintf("%x", h[:8]) // 16-char hex

	// New playlists are appended after every existing playlist so a custom
	// order is never disturbed.
	var next int
	if err := s.db.QueryRow(
		`SELECT COALESCE(MAX(position)+1, 0) FROM playlists WHERE id != ?`,
		FavoritesPlaylistID,
	).Scan(&next); err != nil {
		return Playlist{}, fmt.Errorf("create playlist: next position: %w", err)
	}
	_, err := s.db.Exec(
		`INSERT INTO playlists(id, name, created_at, position) VALUES (?, ?, ?, ?)`,
		id, name, now.Unix(), next,
	)
	if err != nil {
		return Playlist{}, fmt.Errorf("create playlist: %w", err)
	}
	return Playlist{ID: id, Name: name, CreatedAt: now}, nil
}

// GetPlaylists returns all playlists in display order: the built-in Favorites
// playlist is always first, then playlists by their manual position
// (oldest-inserted first when positions tie, which is the case for databases
// created before migration 7), then creation time and insertion order so
// equal timestamps keep a stable order across loads.
// Track counts are included in the same query.
func (s *Store) GetPlaylists() ([]Playlist, error) {
	// COUNT(t.id) only counts tracks that still exist in the library, matching
	// GetPlaylistTracks (INNER JOIN tracks) so the displayed count never
	// includes orphaned playlist_tracks rows.
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.created_at, COUNT(t.id), COALESCE(SUM(t.duration_ms), 0),
			COALESCE(SUM(CASE WHEN pt.track_id IS NOT NULL AND t.id IS NULL THEN 1 ELSE 0 END), 0)
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		LEFT JOIN tracks t ON t.id = pt.track_id
		GROUP BY p.id, p.name, p.created_at, p.position
		ORDER BY CASE WHEN p.id = 'favorites' THEN 0 ELSE 1 END,
			p.position ASC, p.created_at ASC, p.rowid ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("get playlists: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var pls []Playlist
	for rows.Next() {
		var p Playlist
		var ts, durationMs int64
		if err := rows.Scan(&p.ID, &p.Name, &ts, &p.TrackCount, &durationMs, &p.MissingCount); err != nil {
			return nil, fmt.Errorf("scan playlist row: %w", err)
		}
		p.CreatedAt = time.Unix(ts, 0)
		if durationMs > 0 {
			p.TotalDuration = time.Duration(durationMs) * time.Millisecond
		}
		pls = append(pls, p)
	}
	return pls, rows.Err()
}

// PlaylistsForTrack returns the names of the playlists that contain trackID
// in playlist-list order (the built-in Favorites playlist first when it
// contains the track, then the remaining playlists by position).  Unknown
// tracks or tracks in no playlist return nil.
func (s *Store) PlaylistsForTrack(trackID string) ([]string, error) {
	if trackID == "" {
		return nil, nil
	}
	rows, err := s.db.Query(`
		SELECT p.name
		FROM playlists p
		INNER JOIN playlist_tracks pt ON pt.playlist_id = p.id
		WHERE pt.track_id = ?
		ORDER BY CASE WHEN p.id = 'favorites' THEN 0 ELSE 1 END,
			p.position ASC, p.created_at ASC, p.rowid ASC
	`, trackID)
	if err != nil {
		return nil, fmt.Errorf("playlists for track: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan playlist for track: %w", err)
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// DuplicatePlaylist creates a new playlist containing the same valid tracks
// as playlistID in the same order.  The new playlist is named "<name> (copy)",
// or "<name> (copy N)" when that name is already taken.  Only tracks that
// still exist in the library are copied (matching the displayed track count),
// and positions in the copy are contiguous 0..n-1.  Duplicating the built-in
// Favorites playlist yields an ordinary playlist.
func (s *Store) DuplicatePlaylist(playlistID string) (Playlist, error) {
	return s.DuplicatePlaylistNamed(playlistID, "")
}

// DuplicatePlaylistNamed is DuplicatePlaylist with an optional copy name.
// When copyName is empty the copy is named "<name> (copy)", then
// "(copy 2)", "(copy 3)"...; an explicit copyName is trimmed and gets a
// numeric suffix when already taken.
func (s *Store) DuplicatePlaylistNamed(playlistID, copyName string) (Playlist, error) {
	var name string
	err := s.db.QueryRow(`SELECT name FROM playlists WHERE id = ?`, playlistID).Scan(&name)
	if err == sql.ErrNoRows {
		return Playlist{}, fmt.Errorf("duplicate playlist: id %q not found", playlistID)
	}
	if err != nil {
		return Playlist{}, fmt.Errorf("duplicate playlist lookup: %w", err)
	}

	rows, err := s.db.Query(`
		SELECT pt.track_id FROM playlist_tracks pt
		INNER JOIN tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC, pt.rowid ASC
	`, playlistID)
	if err != nil {
		return Playlist{}, fmt.Errorf("duplicate playlist tracks: %w", err)
	}
	var trackIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return Playlist{}, fmt.Errorf("duplicate playlist scan: %w", err)
		}
		trackIDs = append(trackIDs, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return Playlist{}, fmt.Errorf("duplicate playlist rows: %w", err)
	}
	_ = rows.Close()

	// Pick a unique copy name: "<name> (copy)", then "(copy 2)", "(copy 3)"...
	// An explicit copyName is used as the base with a plain numeric suffix.
	newName, err := s.UniqueCopyName(playlistID, copyName)
	if err != nil {
		return Playlist{}, err
	}

	cp, err := s.CreatePlaylist(newName)
	if err != nil {
		return Playlist{}, err
	}
	if len(trackIDs) == 0 {
		return cp, nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, cp.ID)
		return Playlist{}, fmt.Errorf("duplicate playlist begin: %w", err)
	}
	stmt, err := tx.Prepare(
		`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
	)
	if err != nil {
		_ = tx.Rollback()
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, cp.ID)
		return Playlist{}, fmt.Errorf("duplicate playlist prepare: %w", err)
	}
	for i, id := range trackIDs {
		if _, err := stmt.Exec(cp.ID, id, i); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, cp.ID)
			return Playlist{}, fmt.Errorf("duplicate playlist insert: %w", err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, cp.ID)
		return Playlist{}, fmt.Errorf("duplicate playlist commit: %w", err)
	}
	cp.TrackCount = len(trackIDs)
	return cp, nil
}

// UniqueCopyName returns the name a copy of playlistID would receive without
// creating it: when copyName is empty "<name> (copy)", then "(copy 2)", ...;
// an explicit copyName is trimmed and gets a plain numeric suffix "(2)", ...
// when already taken.  Missing playlist IDs report an error.
func (s *Store) UniqueCopyName(playlistID, copyName string) (string, error) {
	var name string
	err := s.db.QueryRow(`SELECT name FROM playlists WHERE id = ?`, playlistID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("duplicate playlist: id %q not found", playlistID)
	}
	if err != nil {
		return "", fmt.Errorf("duplicate playlist lookup: %w", err)
	}
	return s.CopyNameFor(name, copyName)
}

// CopyNameFor returns the unique copy name for a playlist called name when
// the row may not exist yet: an explicit copyName is trimmed and gets a plain
// numeric suffix "(2)", "(3)"...; an empty copyName yields "<name> (copy)",
// then "(copy 2)", "(copy 3)"...  It lets previews of the built-in Favorites
// playlist resolve their copy name before EnsureFavorites runs.
func (s *Store) CopyNameFor(name, copyName string) (string, error) {
	if strings.TrimSpace(copyName) != "" {
		base := strings.TrimSpace(copyName)
		newName := base
		for n := 2; ; n++ {
			var count int
			if err := s.db.QueryRow(
				`SELECT COUNT(*) FROM playlists WHERE name = ?`, newName,
			).Scan(&count); err != nil {
				return "", fmt.Errorf("duplicate playlist name check: %w", err)
			}
			if count == 0 {
				return newName, nil
			}
			newName = fmt.Sprintf("%s (%d)", base, n)
		}
	}
	newName := name + " (copy)"
	for n := 2; ; n++ {
		var count int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM playlists WHERE name = ?`, newName,
		).Scan(&count); err != nil {
			return "", fmt.Errorf("duplicate playlist name check: %w", err)
		}
		if count == 0 {
			return newName, nil
		}
		newName = fmt.Sprintf("%s (copy %d)", name, n)
	}
}

// NewPlaylistNameAvoidingFavorites returns the unique name a new playlist
// created from track IDs or imported from M3U would receive: base when free
// and not the reserved Favorites name, otherwise the first free
// "base (2)", "base (3)"... so the built-in Favorites name stays exclusive.
func (s *Store) NewPlaylistNameAvoidingFavorites(base string) (string, error) {
	return s.uniquePlaylistNameAvoidingFavorites(base)
}

// UniquePlaylistName returns base unchanged when no playlist uses it, or the
// first free "<base> (<n>)" (n starting at 2) without creating anything.
func (s *Store) UniquePlaylistName(base string) (string, error) {
	return s.uniquePlaylistName(base)
}

// GetPlaylistByName returns the playlist whose stored name equals name
// exactly, or sql.ErrNoRows when none exists.
func (s *Store) GetPlaylistByName(name string) (Playlist, error) {
	var p Playlist
	var ts int64
	err := s.db.QueryRow(
		`SELECT id, name, created_at FROM playlists WHERE name = ? ORDER BY rowid ASC LIMIT 1`, name,
	).Scan(&p.ID, &p.Name, &ts)
	if err != nil {
		return Playlist{}, err
	}
	p.CreatedAt = time.Unix(ts, 0)
	return p, nil
}

// CreateUniquePlaylist creates an empty playlist named name, appending a
// numeric " (2)", " (3)"... suffix when the name is already taken.  The
// reserved favorites name (case-insensitive) and blank names are rejected.
func (s *Store) CreateUniquePlaylist(name string) (Playlist, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, fmt.Errorf("create playlist: empty name")
	}
	if strings.EqualFold(name, FavoritesPlaylistID) {
		return Playlist{}, fmt.Errorf("create playlist: reserved name %s", name)
	}
	unique, err := s.uniquePlaylistName(name)
	if err != nil {
		return Playlist{}, err
	}
	return s.CreatePlaylist(unique)
}

// uniquePlaylistNameAvoidingFavorites returns base when free and not the
// reserved Favorites name; otherwise it returns the first free
// "base (2)", "base (3)"... so the built-in Favorites playlist name stays
// exclusive.
func (s *Store) uniquePlaylistNameAvoidingFavorites(base string) (string, error) {
	start := 1
	if strings.EqualFold(base, FavoritesPlaylistID) {
		start = 2
	}
	for n := start; ; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s (%d)", base, n)
		}
		var count int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM playlists WHERE name = ?`, name,
		).Scan(&count); err != nil {
			return "", fmt.Errorf("playlist name check: %w", err)
		}
		if count == 0 {
			return name, nil
		}
	}
}

// uniquePlaylistName returns base when no playlist uses that name, otherwise
// the first of "base (2)", "base (3)"... that is free.
func (s *Store) uniquePlaylistName(base string) (string, error) {
	name := base
	for n := 2; ; n++ {
		var count int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM playlists WHERE name = ?`, name,
		).Scan(&count); err != nil {
			return "", fmt.Errorf("playlist name check: %w", err)
		}
		if count == 0 {
			return name, nil
		}
		name = fmt.Sprintf("%s (%d)", base, n)
	}
}

// CreatePlaylistFromTrackIDs creates a new playlist from the given track IDs
// in order, skipping IDs that no longer exist in the library and duplicates.
// The playlist name gets a numeric suffix when already taken.  It returns
// the created playlist and the number of tracks added; an empty name errors.
func (s *Store) CreatePlaylistFromTrackIDs(name string, ids []string) (Playlist, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, 0, fmt.Errorf("create playlist from ids: empty name")
	}
	seen := make(map[string]bool)
	var valid []string
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		var one int
		err := s.db.QueryRow(`SELECT 1 FROM tracks WHERE id = ?`, id).Scan(&one)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return Playlist{}, 0, fmt.Errorf("create playlist from ids check: %w", err)
		}
		valid = append(valid, id)
	}
	// Never create a user playlist named like the built-in Favorites list:
	// start the "(2)", "(3)" suffix family so the reserved name stays unique.
	newName, err := s.uniquePlaylistNameAvoidingFavorites(name)
	if err != nil {
		return Playlist{}, 0, err
	}
	pl, err := s.CreatePlaylist(newName)
	if err != nil {
		return Playlist{}, 0, err
	}
	if len(valid) == 0 {
		return pl, 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("create playlist from ids begin: %w", err)
	}
	stmt, err := tx.Prepare(
		`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
	)
	if err != nil {
		_ = tx.Rollback()
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("create playlist from ids prepare: %w", err)
	}
	for i, id := range valid {
		if _, err := stmt.Exec(pl.ID, id, i); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
			return Playlist{}, 0, fmt.Errorf("create playlist from ids insert: %w", err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("create playlist from ids commit: %w", err)
	}
	pl.TrackCount = len(valid)
	return pl, len(valid), nil
}

// ImportPlaylist creates a new playlist named name containing the library
// tracks whose path appears in paths, in the order of first appearance.
// Unmatched paths are ignored.  When name is already taken a numeric suffix
// (" (2)", " (3)"...) is appended.  It returns the created playlist and the
// number of matched tracks; an empty name is an error.
func (s *Store) ImportPlaylist(name string, paths []string) (Playlist, int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Playlist{}, 0, fmt.Errorf("import playlist: empty name")
	}
	rows, err := s.db.Query(`SELECT id, path FROM tracks`)
	if err != nil {
		return Playlist{}, 0, fmt.Errorf("import playlist tracks: %w", err)
	}
	byPath := make(map[string]string)
	for rows.Next() {
		var id, p string
		if err := rows.Scan(&id, &p); err != nil {
			_ = rows.Close()
			return Playlist{}, 0, fmt.Errorf("import playlist scan: %w", err)
		}
		byPath[p] = id
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return Playlist{}, 0, fmt.Errorf("import playlist rows: %w", err)
	}
	_ = rows.Close()

	seen := make(map[string]bool)
	var ids []string
	for _, p := range paths {
		id, ok := byPath[p]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}

	// Keep the reserved Favorites name free: a playlist imported under that
	// name gets the "(2)", "(3)" suffix family instead.
	newName, err := s.uniquePlaylistNameAvoidingFavorites(name)
	if err != nil {
		return Playlist{}, 0, err
	}

	pl, err := s.CreatePlaylist(newName)
	if err != nil {
		return Playlist{}, 0, err
	}
	if len(ids) == 0 {
		return pl, 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("import playlist begin: %w", err)
	}
	stmt, err := tx.Prepare(
		`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
	)
	if err != nil {
		_ = tx.Rollback()
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("import playlist prepare: %w", err)
	}
	for i, id := range ids {
		if _, err := stmt.Exec(pl.ID, id, i); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
			return Playlist{}, 0, fmt.Errorf("import playlist insert: %w", err)
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		_, _ = s.db.Exec(`DELETE FROM playlists WHERE id = ?`, pl.ID)
		return Playlist{}, 0, fmt.Errorf("import playlist commit: %w", err)
	}
	pl.TrackCount = len(ids)
	return pl, len(ids), nil
}

// ErrPlaylistExists is returned by RestorePlaylist when the snapshot's ID is
// already present in the playlists table.
var ErrPlaylistExists = errors.New("playlist already exists")

// PlaylistSnapshot captures a deleted playlist so it can be restored within
// the undo window.  TrackIDs lists only tracks that still existed in the
// library at deletion time, in playlist order.
type PlaylistSnapshot struct {
	ID        string
	Name      string
	Position  int
	CreatedAt time.Time
	Favorites bool
	TrackIDs  []string
}

// DeletePlaylist removes a playlist and all of its track associations.
func (s *Store) DeletePlaylist(id string) error {
	_, err := s.DeletePlaylistSnapshot(id)
	return err
}

// DeletePlaylistSnapshot removes a playlist and returns the snapshot needed
// to restore it with RestorePlaylist.  Unknown IDs and the built-in Favorites
// playlist yield an empty snapshot and no error.
func (s *Store) DeletePlaylistSnapshot(id string) (PlaylistSnapshot, error) {
	var snap PlaylistSnapshot
	if id == "" || id == FavoritesPlaylistID {
		return snap, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return snap, fmt.Errorf("delete playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var created int64
	err = tx.QueryRow(
		`SELECT id, name, created_at, position FROM playlists WHERE id = ?`, id,
	).Scan(&snap.ID, &snap.Name, &created, &snap.Position)
	if err == sql.ErrNoRows {
		return PlaylistSnapshot{}, nil
	}
	if err != nil {
		return snap, fmt.Errorf("delete playlist snapshot: %w", err)
	}
	snap.CreatedAt = time.Unix(created, 0)

	rows, err := tx.Query(`
		SELECT pt.track_id FROM playlist_tracks pt
		INNER JOIN tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC, pt.rowid ASC
	`, id)
	if err != nil {
		return snap, fmt.Errorf("delete playlist snapshot tracks: %w", err)
	}
	for rows.Next() {
		var tid string
		if err := rows.Scan(&tid); err != nil {
			_ = rows.Close()
			return snap, fmt.Errorf("delete playlist snapshot scan: %w", err)
		}
		snap.TrackIDs = append(snap.TrackIDs, tid)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return snap, fmt.Errorf("delete playlist snapshot rows: %w", err)
	}
	_ = rows.Close()

	if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ?`, id); err != nil {
		return snap, fmt.Errorf("delete playlist tracks: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM playlists WHERE id = ?`, id); err != nil {
		return snap, fmt.Errorf("delete playlist: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return snap, err
	}
	return snap, nil
}

// RestorePlaylist recreates a playlist from a snapshot produced by
// DeletePlaylistSnapshot, preserving its ID, name, creation time, manual
// position (clamped to the current playlist count) and track order.  It fails
// when the ID already exists or the snapshot is empty or belongs to
// Favorites.
func (s *Store) RestorePlaylist(snap PlaylistSnapshot) (Playlist, error) {
	if snap.ID == "" || snap.Name == "" || snap.ID == FavoritesPlaylistID || snap.Favorites {
		return Playlist{}, fmt.Errorf("restore playlist: invalid snapshot")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Playlist{}, fmt.Errorf("restore playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var existing int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id = ?`, snap.ID).Scan(&existing); err != nil {
		return Playlist{}, fmt.Errorf("restore playlist check: %w", err)
	}
	if existing > 0 {
		return Playlist{}, fmt.Errorf("restore playlist: %w: %s", ErrPlaylistExists, snap.Name)
	}

	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM playlists WHERE id != ?`, FavoritesPlaylistID).Scan(&count); err != nil {
		return Playlist{}, fmt.Errorf("restore playlist count: %w", err)
	}
	pos := snap.Position
	if pos < 0 {
		pos = 0
	}
	if pos > count {
		pos = count
	}
	created := snap.CreatedAt.Unix()
	if snap.CreatedAt.IsZero() {
		created = time.Now().Unix()
	}
	if _, err := tx.Exec(
		`INSERT INTO playlists(id, name, created_at, position) VALUES (?, ?, ?, ?)`,
		snap.ID, snap.Name, created, pos,
	); err != nil {
		return Playlist{}, fmt.Errorf("restore playlist insert: %w", err)
	}
	restored := 0
	for _, tid := range snap.TrackIDs {
		res, err := tx.Exec(
			`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position)
			 SELECT ?, id, ? FROM tracks WHERE id = ?`,
			snap.ID, restored, tid,
		)
		if err != nil {
			return Playlist{}, fmt.Errorf("restore playlist track: %w", err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			restored++
		}
	}
	if err := tx.Commit(); err != nil {
		return Playlist{}, err
	}
	return Playlist{
		ID:         snap.ID,
		Name:       snap.Name,
		CreatedAt:  time.Unix(created, 0),
		TrackCount: restored,
	}, nil
}

// MovePlaylist moves playlistID one position down (delta > 0) or up
// (delta < 0) among the non-Favorites playlists and rewrites every
// non-Favorites position contiguously.  Moving the first playlist up, the
// last playlist down, the built-in Favorites playlist or an unknown ID is a
// no-op.
func (s *Store) MovePlaylist(playlistID string, delta int) error {
	if playlistID == "" || playlistID == FavoritesPlaylistID || delta == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("move playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.Query(`
		SELECT id FROM playlists
		WHERE id != ?
		ORDER BY position ASC, created_at ASC, rowid ASC
	`, FavoritesPlaylistID)
	if err != nil {
		return fmt.Errorf("move playlist query: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("move playlist scan: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("move playlist rows: %w", err)
	}
	_ = rows.Close()

	from := -1
	for i, id := range ids {
		if id == playlistID {
			from = i
			break
		}
	}
	if from < 0 {
		return nil
	}
	to := from + delta
	if to < 0 || to >= len(ids) {
		return nil
	}
	ids[from], ids[to] = ids[to], ids[from]

	stmt, err := tx.Prepare(`UPDATE playlists SET position = ? WHERE id = ?`)
	if err != nil {
		return fmt.Errorf("move playlist prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(i, id); err != nil {
			return fmt.Errorf("move playlist update: %w", err)
		}
	}
	return tx.Commit()
}

// MovePlaylistToPosition moves playlistID to the zero-based target position
// among the non-Favorites playlists (clamped to the valid range), rewriting
// every non-Favorites position contiguously in one transaction.  Moving the
// built-in Favorites playlist, an unknown ID or a playlist already at the
// target position is a no-op.
func (s *Store) MovePlaylistToPosition(playlistID string, to int) error {
	if playlistID == "" || playlistID == FavoritesPlaylistID {
		return nil
	}
	ids, err := s.PlaylistOrder()
	if err != nil {
		return err
	}
	from := -1
	for i, id := range ids {
		if id == playlistID {
			from = i
			break
		}
	}
	if from < 0 {
		return nil
	}
	if to < 0 {
		to = 0
	}
	if to >= len(ids) {
		to = len(ids) - 1
	}
	if to == from {
		return nil
	}
	moved := ids[from]
	rest := make([]string, 0, len(ids)-1)
	rest = append(rest, ids[:from]...)
	rest = append(rest, ids[from+1:]...)
	reordered := make([]string, 0, len(ids))
	reordered = append(reordered, rest[:to]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, rest[to:]...)
	return s.ReorderPlaylists(reordered)
}

// PlaylistOrder returns the IDs of all playlists except the built-in
// Favorites playlist in display order (manual position, then creation time
// and insertion order for ties).  It is the sequence ReorderPlaylists accepts.
func (s *Store) PlaylistOrder() ([]string, error) {
	rows, err := s.db.Query(`
		SELECT id FROM playlists
		WHERE id != ?
		ORDER BY position ASC, created_at ASC, rowid ASC
	`, FavoritesPlaylistID)
	if err != nil {
		return nil, fmt.Errorf("playlist order: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan playlist order: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ReorderPlaylists persists ids as the new order of all playlists except the
// built-in Favorites playlist.  ids must be exactly the current set of those
// playlists with no duplicates, unknown or missing IDs.  Positions are
// rewritten to 0..n-1 in one transaction; the Favorites playlist stays fixed
// first.  An empty playlist set is a no-op.
func (s *Store) ReorderPlaylists(ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("reorder playlists begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.Query(`
		SELECT id FROM playlists
		WHERE id != ?
		ORDER BY position ASC, created_at ASC, rowid ASC
	`, FavoritesPlaylistID)
	if err != nil {
		return fmt.Errorf("reorder playlists query: %w", err)
	}
	currentSet := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return fmt.Errorf("reorder playlists scan: %w", err)
		}
		currentSet[id] = true
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("reorder playlists rows: %w", err)
	}
	_ = rows.Close()

	if len(ids) != len(currentSet) {
		return fmt.Errorf("reorder playlists: got %d playlists, have %d", len(ids), len(currentSet))
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !currentSet[id] {
			return fmt.Errorf("reorder playlists: playlist %q not found", id)
		}
		if seen[id] {
			return fmt.Errorf("reorder playlists: duplicate playlist %q", id)
		}
		seen[id] = true
	}
	if len(ids) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(`UPDATE playlists SET position = ? WHERE id = ?`)
	if err != nil {
		return fmt.Errorf("reorder playlists prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(i, id); err != nil {
			return fmt.Errorf("reorder playlists update: %w", err)
		}
	}
	return tx.Commit()
}

// RenamePlaylist updates the name of an existing playlist.  The new name is
// trimmed; blank names, the reserved name "favorites" (case-insensitive), the
// built-in Favorites playlist and names already used by another playlist are
// rejected without changing any data.  Renaming a playlist to its current
// name succeeds as a no-op.
func (s *Store) RenamePlaylist(id, name string) error {
	name = strings.TrimSpace(name)
	if id == FavoritesPlaylistID {
		return fmt.Errorf("rename playlist: cannot rename the built-in favorites playlist")
	}
	if name == "" {
		return fmt.Errorf("rename playlist: empty name")
	}
	if strings.EqualFold(name, FavoritesPlaylistID) {
		return fmt.Errorf("rename playlist: reserved name %s", name)
	}
	var current string
	err := s.db.QueryRow(`SELECT name FROM playlists WHERE id = ?`, id).Scan(&current)
	if err == sql.ErrNoRows {
		return fmt.Errorf("rename playlist: id %q not found", id)
	}
	if err != nil {
		return fmt.Errorf("rename playlist: lookup: %w", err)
	}
	if current == name {
		return nil
	}
	var taken int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM playlists WHERE name = ? AND id != ?`, name, id,
	).Scan(&taken); err != nil {
		return fmt.Errorf("rename playlist: name check: %w", err)
	}
	if taken > 0 {
		return fmt.Errorf("rename playlist: name %q already exists", name)
	}
	if _, err := s.db.Exec(`UPDATE playlists SET name = ? WHERE id = ?`, name, id); err != nil {
		return fmt.Errorf("rename playlist: %w", err)
	}
	return nil
}

// ── Playlist track associations ────────────────────────────────────────────────

// AddTrackToPlaylist appends track trackID to the end of playlist playlistID.
// The position argument is retained for API compatibility but the stored
// position is always MAX(position)+1: removals leave gaps in the position
// sequence, so appending at the row count would collide with an existing row
// and make the playlist order depend on SQLite's tie-breaking.
// If the track is already in the playlist the call is a no-op (INSERT OR IGNORE).
// Use InsertTrackAt to insert at an explicit position.
func (s *Store) AddTrackToPlaylist(playlistID, trackID string, position int) error {
	var next int
	err := s.db.QueryRow(
		`SELECT COALESCE(MAX(position)+1, 0) FROM playlist_tracks WHERE playlist_id = ?`,
		playlistID,
	).Scan(&next)
	if err != nil {
		return fmt.Errorf("add track to playlist: next position: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position)
		 VALUES (?, ?, ?)`,
		playlistID, trackID, next,
	)
	if err != nil {
		return fmt.Errorf("add track to playlist: %w", err)
	}
	return nil
}

// InsertTrackAtPosition inserts trackID into playlistID at the zero-based
// position (clamped to [0, current track count]) and shifts the tracks at and
// after that position down by one.  When trackID is already in the playlist it
// is left in place and (false, nil) is returned.  It reports whether the
// track was inserted.
func (s *Store) InsertTrackAtPosition(playlistID, trackID string, position int) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, fmt.Errorf("insert track begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var exists int
	err = tx.QueryRow(
		`SELECT 1 FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
		playlistID, trackID,
	).Scan(&exists)
	if err == nil {
		return false, nil
	}
	if err != sql.ErrNoRows {
		return false, fmt.Errorf("insert track membership: %w", err)
	}
	var n int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM playlist_tracks WHERE playlist_id = ?`, playlistID).Scan(&n); err != nil {
		return false, fmt.Errorf("insert track count: %w", err)
	}
	pos := position
	if pos < 0 {
		pos = 0
	}
	if pos > n {
		pos = n
	}
	if _, err := tx.Exec(
		`UPDATE playlist_tracks SET position = position + 1
		 WHERE playlist_id = ? AND position >= ?`,
		playlistID, pos,
	); err != nil {
		return false, fmt.Errorf("insert track shift: %w", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
		playlistID, trackID, pos,
	); err != nil {
		return false, fmt.Errorf("insert track: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("insert track commit: %w", err)
	}
	return true, nil
}

// RemoveTrackFromPlaylist removes a single track from a playlist and closes
// the gap it leaves by shifting later positions down one, keeping the
// position sequence contiguous 0..n-1.
func (s *Store) RemoveTrackFromPlaylist(playlistID, trackID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("remove track from playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var removed int
	err = tx.QueryRow(
		`SELECT position FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
		playlistID, trackID,
	).Scan(&removed)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("remove track from playlist lookup: %w", err)
	}
	if _, err := tx.Exec(
		`DELETE FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
		playlistID, trackID,
	); err != nil {
		return fmt.Errorf("remove track from playlist: %w", err)
	}
	if _, err := tx.Exec(
		`UPDATE playlist_tracks SET position = position - 1
		 WHERE playlist_id = ? AND position > ?`,
		playlistID, removed,
	); err != nil {
		return fmt.Errorf("remove track close gap: %w", err)
	}
	return tx.Commit()
}

// GetPlaylistTracks returns all tracks in a playlist ordered by their position.
// Tracks that have been removed from the library (orphaned references) are
// silently skipped via the INNER JOIN.
func (s *Store) GetPlaylistTracks(playlistID string) ([]library.Track, error) {
	rows, err := s.db.Query(`
		SELECT t.id, t.path, t.title, t.artist, t.album_artist, t.album,
		       t.year, t.track_number, t.genre, t.comment,
		       t.duration_ms, t.cover_path, t.format, t.added_at,
		       t.sample_rate, t.channels, t.bits_per_sample, t.file_size, t.rating,
		       t.replay_gain, t.replay_album_gain
		FROM playlist_tracks pt
		INNER JOIN tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC
	`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("get playlist tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var tracks []library.Track
	for rows.Next() {
		var t library.Track
		var durationMs, addedAt int64
		if err := rows.Scan(
			&t.ID, &t.Path, &t.Title, &t.Artist, &t.AlbumArtist, &t.Album,
			&t.Year, &t.TrackNumber, &t.Genre, &t.Comment,
			&durationMs, &t.CoverPath, &t.FileFormat, &addedAt,
			&t.SampleRate, &t.Channels, &t.BitsPerSample, &t.Size, &t.Rating,
			&t.ReplayGainDB, &t.ReplayAlbumGainDB,
		); err != nil {
			return nil, fmt.Errorf("scan playlist track row: %w", err)
		}
		t.Duration = time.Duration(durationMs) * time.Millisecond
		if addedAt > 0 {
			t.AddedAt = time.Unix(addedAt, 0)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// MoveTrack moves trackID one position up (delta < 0) or down (delta > 0)
// inside the playlist and rewrites the positions of all affected rows in one
// transaction.  Moving the first track up or the last track down is a no-op.
func (s *Store) MoveTrack(playlistID, trackID string, delta int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("move track begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	n, contiguous, err := playlistPositionsContiguous(tx, playlistID)
	if err != nil {
		return err
	}
	if contiguous {
		var from int
		err := tx.QueryRow(
			`SELECT position FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
			playlistID, trackID,
		).Scan(&from)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return fmt.Errorf("move track lookup: %w", err)
		}
		to := from + delta
		if to < 0 || to >= n {
			return nil
		}
		var otherID string
		if err := tx.QueryRow(
			`SELECT track_id FROM playlist_tracks WHERE playlist_id = ? AND position = ?`,
			playlistID, to,
		).Scan(&otherID); err != nil {
			return fmt.Errorf("move track neighbour: %w", err)
		}
		if _, err := tx.Exec(
			`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
			to, playlistID, trackID,
		); err != nil {
			return fmt.Errorf("move track update: %w", err)
		}
		if _, err := tx.Exec(
			`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
			from, playlistID, otherID,
		); err != nil {
			return fmt.Errorf("move track update: %w", err)
		}
		return tx.Commit()
	}

	ids, err := orderedTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	from := -1
	for i, id := range ids {
		if id == trackID {
			from = i
			break
		}
	}
	to := from + delta
	if from < 0 || to < 0 || to >= len(ids) {
		return nil
	}
	ids[from], ids[to] = ids[to], ids[from]
	if err := rewritePositionsFrom(tx, playlistID, ids, 0); err != nil {
		return fmt.Errorf("move track update: %w", err)
	}
	return tx.Commit()
}

// ShufflePlaylist shuffles the playlist's valid tracks into a random order and
// rewrites their positions contiguously.
func (s *Store) ShufflePlaylist(playlistID string) error {
	return s.ShufflePlaylistWithRand(playlistID, rand.Intn)
}

// ShufflePlaylistWithRand is ShufflePlaylist with an injectable random source
// intn(n) returning a value in [0, n).  A nil intn uses math/rand.Intn.
// Playlists with fewer than two valid tracks or unknown IDs are no-ops.
func (s *Store) ShufflePlaylistWithRand(playlistID string, intn func(int) int) error {
	if intn == nil {
		intn = rand.Intn
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("shuffle playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	ids, err := orderedValidTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	n := len(ids)
	if n < 2 {
		return nil
	}
	for i := n - 1; i > 0; i-- {
		j := intn(i + 1)
		if j < 0 || j > i {
			j = i
		}
		ids[i], ids[j] = ids[j], ids[i]
	}
	stmt, err := tx.Prepare(
		`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
	)
	if err != nil {
		return fmt.Errorf("shuffle playlist prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(i, playlistID, id); err != nil {
			return fmt.Errorf("shuffle playlist update: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("shuffle playlist commit: %w", err)
	}
	return nil
}

// ReversePlaylist reverses the order of the playlist's valid tracks (tracks
// still present in the library) and rewrites their positions contiguously.
// Playlists with fewer than two valid tracks or unknown IDs are no-ops.
func (s *Store) ReversePlaylist(playlistID string) error {
	if playlistID == "" {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("reverse playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := orderedValidTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	n := len(ids)
	if n < 2 {
		return nil
	}
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		ids[i], ids[j] = ids[j], ids[i]
	}
	stmt, err := tx.Prepare(
		`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
	)
	if err != nil {
		return fmt.Errorf("reverse playlist prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(i, playlistID, id); err != nil {
			return fmt.Errorf("reverse playlist update: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("reverse playlist commit: %w", err)
	}
	return nil
}

// MoveTrackToPosition moves trackID to the zero-based target position among
// playlistID's valid tracks (clamped to the valid range), rewriting positions
// contiguously.  Unknown playlists/tracks and tracks already at the target
// position are no-ops.
func (s *Store) MoveTrackToPosition(playlistID, trackID string, to int) error {
	if playlistID == "" || trackID == "" {
		return nil
	}
	ids, err := s.GetPlaylistTracks(playlistID)
	if err != nil {
		return err
	}
	order := make([]string, 0, len(ids))
	from := -1
	for i := range ids {
		order = append(order, ids[i].ID)
		if ids[i].ID == trackID {
			from = i
		}
	}
	if from < 0 {
		return nil
	}
	if to < 0 {
		to = 0
	}
	if to >= len(order) {
		to = len(order) - 1
	}
	if to == from {
		return nil
	}
	moved := order[from]
	rest := make([]string, 0, len(order)-1)
	rest = append(rest, order[:from]...)
	rest = append(rest, order[from+1:]...)
	reordered := make([]string, 0, len(order))
	reordered = append(reordered, rest[:to]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, rest[to:]...)
	return s.ReorderPlaylist(playlistID, reordered)
}

// ReorderPlaylist rewrites the positions of playlistID's valid tracks so they
// follow ids.  ids must be exactly the set of tracks in the playlist that
// still exist in the library, with no duplicates and no unknown IDs; anything
// else returns an error and leaves the playlist untouched.  Positions are
// written contiguously as 0..n-1 in one transaction.
func (s *Store) ReorderPlaylist(playlistID string, ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("reorder playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	valid, err := orderedValidTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	validSet := make(map[string]bool, len(valid))
	for _, id := range valid {
		validSet[id] = true
	}
	if len(ids) != len(validSet) {
		return fmt.Errorf("reorder playlist: got %d tracks, playlist has %d", len(ids), len(validSet))
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !validSet[id] {
			return fmt.Errorf("reorder playlist: track %q not in playlist", id)
		}
		if seen[id] {
			return fmt.Errorf("reorder playlist: duplicate track %q", id)
		}
		seen[id] = true
	}
	if len(ids) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(
		`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
	)
	if err != nil {
		return fmt.Errorf("reorder playlist prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(i, playlistID, id); err != nil {
			return fmt.Errorf("reorder playlist update: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("reorder playlist commit: %w", err)
	}
	return nil
}

// RewritePlaylistTracks replaces the playlist's track membership with ids in
// the given order (positions 0..len(ids)-1).  Every id must belong to the
// playlist's current valid tracks; duplicates in ids are rejected.  Used to
// remove duplicate entries or rebuild a subset; unlike ReorderPlaylist it does
// not require ids to cover every existing track.
func (s *Store) RewritePlaylistTracks(playlistID string, ids []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("rewrite playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	valid, err := orderedValidTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	validSet := make(map[string]bool, len(valid))
	for _, id := range valid {
		validSet[id] = true
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !validSet[id] {
			return fmt.Errorf("rewrite playlist: track %q not in playlist", id)
		}
		if seen[id] {
			return fmt.Errorf("rewrite playlist: duplicate track %q", id)
		}
		seen[id] = true
	}
	if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID); err != nil {
		return fmt.Errorf("rewrite playlist delete: %w", err)
	}
	if len(ids) == 0 {
		return tx.Commit()
	}
	stmt, err := tx.Prepare(
		`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("rewrite playlist prepare: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i, id := range ids {
		if _, err := stmt.Exec(playlistID, id, i); err != nil {
			return fmt.Errorf("rewrite playlist insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("rewrite playlist commit: %w", err)
	}
	return nil
}

// orderedValidTrackIDs returns the playlist's track IDs that still exist in
// the library in position order.
func orderedValidTrackIDs(tx *sql.Tx, playlistID string) ([]string, error) {
	rows, err := tx.Query(`
		SELECT pt.track_id FROM playlist_tracks pt
		INNER JOIN tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC, pt.rowid ASC
	`, playlistID)
	if err != nil {
		return nil, fmt.Errorf("ordered valid track ids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan ordered valid track id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// InsertTrackAt inserts trackID at display index position (0-based), shifting
// later tracks down.  Positions may contain gaps after removals, so the index
// is resolved against the current ordered track list; the sequence is
// normalised to 0..n afterwards, removing gaps.
// Inserting a track that is already in the playlist is a no-op.
func (s *Store) InsertTrackAt(playlistID, trackID string, position int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("insert track begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	err = tx.QueryRow(
		`SELECT 1 FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`,
		playlistID, trackID,
	).Scan(&exists)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("insert track membership: %w", err)
	}

	n, contiguous, err := playlistPositionsContiguous(tx, playlistID)
	if err != nil {
		return err
	}
	if position < 0 {
		position = 0
	}
	if position > n {
		position = n
	}
	if contiguous {
		if _, err := tx.Exec(
			`UPDATE playlist_tracks SET position = position + 1
			 WHERE playlist_id = ? AND position >= ?`,
			playlistID, position,
		); err != nil {
			return fmt.Errorf("insert track shift: %w", err)
		}
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position)
			 VALUES (?, ?, ?)`,
			playlistID, trackID, position,
		); err != nil {
			return fmt.Errorf("insert track: %w", err)
		}
		return tx.Commit()
	}

	ids, err := orderedTrackIDs(tx, playlistID)
	if err != nil {
		return err
	}
	if position > len(ids) {
		position = len(ids)
	}
	rewritten := make([]string, 0, len(ids)+1)
	rewritten = append(rewritten, ids[:position]...)
	rewritten = append(rewritten, trackID)
	rewritten = append(rewritten, ids[position:]...)
	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO playlist_tracks(playlist_id, track_id, position)
		 VALUES (?, ?, ?)`,
		playlistID, trackID, position,
	); err != nil {
		return fmt.Errorf("insert track: %w", err)
	}
	if err := rewritePositionsFrom(tx, playlistID, rewritten, 0); err != nil {
		return fmt.Errorf("insert track rewrite positions: %w", err)
	}
	return tx.Commit()
}

// playlistPositionsContiguous reports whether the playlist has n tracks whose
// stored positions are exactly 0..n-1.
func playlistPositionsContiguous(tx *sql.Tx, playlistID string) (n int, contiguous bool, err error) {
	var minPos, maxPos, distinct int
	err = tx.QueryRow(
		`SELECT COUNT(*), COALESCE(MIN(position), 0), COALESCE(MAX(position), -1), COUNT(DISTINCT position)
		 FROM playlist_tracks WHERE playlist_id = ?`,
		playlistID,
	).Scan(&n, &minPos, &maxPos, &distinct)
	if err != nil {
		return 0, false, fmt.Errorf("playlist positions: %w", err)
	}
	contiguous = n == 0 || (minPos == 0 && maxPos == n-1 && distinct == n)
	return n, contiguous, nil
}

// rewritePositionsFrom rewrites positions for ids[start:], preparing the
// update statement once for the whole transaction.
func rewritePositionsFrom(tx *sql.Tx, playlistID string, ids []string, start int) error {
	if start < 0 {
		start = 0
	}
	if start >= len(ids) {
		return nil
	}
	stmt, err := tx.Prepare(
		`UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`,
	)
	if err != nil {
		return fmt.Errorf("prepare position rewrite: %w", err)
	}
	defer func() { _ = stmt.Close() }()
	for i := start; i < len(ids); i++ {
		if _, err := stmt.Exec(i, playlistID, ids[i]); err != nil {
			return err
		}
	}
	return nil
}

// orderedTrackIDs returns the playlist's track IDs in position order.
func orderedTrackIDs(tx *sql.Tx, playlistID string) ([]string, error) {
	rows, err := tx.Query(
		`SELECT track_id FROM playlist_tracks WHERE playlist_id = ? ORDER BY position ASC`,
		playlistID,
	)
	if err != nil {
		return nil, fmt.Errorf("ordered track ids: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan ordered track id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ClearPlaylistTracks removes every track row from playlistID in one
// statement and returns how many rows were deleted.  The playlist itself is
// kept.
func (s *Store) ClearPlaylistTracks(playlistID string) (int, error) {
	res, err := s.db.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID)
	if err != nil {
		return 0, fmt.Errorf("clear playlist tracks: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// MissingTrackCount returns how many playlist_tracks rows of playlistID refer
// to track IDs no longer present in the tracks table.
func (s *Store) MissingTrackCount(playlistID string) (int, error) {
	var n int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM playlist_tracks pt
		LEFT JOIN tracks t ON t.id = pt.track_id
		WHERE pt.playlist_id = ? AND t.id IS NULL
	`, playlistID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("missing track count: %w", err)
	}
	return n, nil
}

// RemoveMissingTracksFromPlaylist deletes every playlist_tracks row of
// playlistID whose track ID no longer exists in the library and returns the
// number of rows removed.  Tracks still in the library keep their order.
func (s *Store) RemoveMissingTracksFromPlaylist(playlistID string) (int, error) {
	res, err := s.db.Exec(`
		DELETE FROM playlist_tracks
		WHERE playlist_id = ?
		  AND track_id NOT IN (SELECT id FROM tracks)
	`, playlistID)
	if err != nil {
		return 0, fmt.Errorf("remove missing playlist tracks: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// TrimPlaylistFrom removes the track at position and every track after it in
// playlistID, keeping the tracks before position in their order (position is
// the first removed index).  It returns
// the number of tracks removed; a position at or beyond the end removes
// nothing.
func (s *Store) TrimPlaylistFrom(playlistID string, position int) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("trim playlist begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	ids, err := orderedValidTrackIDs(tx, playlistID)
	if err != nil {
		return 0, err
	}
	if position < 0 {
		position = 0
	}
	if position >= len(ids) {
		return 0, nil
	}
	keep := ids[:position]
	removed := len(ids) - position
	if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID); err != nil {
		return 0, fmt.Errorf("trim playlist delete: %w", err)
	}
	for i, id := range keep {
		if _, err := tx.Exec(
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
			playlistID, id, i,
		); err != nil {
			return 0, fmt.Errorf("trim playlist insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("trim playlist commit: %w", err)
	}
	return removed, nil
}

// RestorePlaylistTracks replaces playlistID's tracks with ids in order,
// skipping IDs that are unknown to the library or repeated.  It is used to
// undo clearing a playlist and returns how many tracks were written.
func (s *Store) RestorePlaylistTracks(playlistID string, ids []string) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("restore playlist tracks begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID); err != nil {
		return 0, fmt.Errorf("restore playlist tracks delete: %w", err)
	}
	seen := make(map[string]bool, len(ids))
	written := 0
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		var exists int
		if err := tx.QueryRow(`SELECT 1 FROM tracks WHERE id = ?`, id).Scan(&exists); err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return 0, fmt.Errorf("restore playlist tracks lookup: %w", err)
		}
		if _, err := tx.Exec(
			`INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)`,
			playlistID, id, written,
		); err != nil {
			return 0, fmt.Errorf("restore playlist tracks insert: %w", err)
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("restore playlist tracks commit: %w", err)
	}
	return written, nil
}

// PlaylistTrackCount returns the number of tracks in a playlist.
// Returns 0 for an unknown playlist ID.
func (s *Store) PlaylistTrackCount(playlistID string) (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM playlist_tracks pt
		 INNER JOIN tracks t ON t.id = pt.track_id
		 WHERE pt.playlist_id = ?`, playlistID,
	).Scan(&n)
	if err != nil && err != sql.ErrNoRows {
		return 0, fmt.Errorf("playlist track count: %w", err)
	}
	return n, nil
}
