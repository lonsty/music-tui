// Package store manages the persistent SQLite database for music-tui.
//
// The database is stored in the XDG data directory:
//
//	~/.local/share/music-tui/music-tui.db
//
// Tables:
//   - settings        — key/value application configuration
//   - tracks          — scanned music library
//   - playlists       — named, ordered track collections
//   - playlist_tracks — many-to-many join table for playlists
package store

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3" // SQLite driver

	"github.com/lonsty/music-tui/internal/library"
)

// Store wraps a SQLite connection and provides typed access to the database.
type Store struct {
	db   *sql.DB
	path string
}

// Open opens (or creates) the SQLite database at dbPath.
// It creates all required tables and indexes if they do not already exist,
// and enables WAL mode for better concurrent read performance.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single connection to avoid locking issues.
	db.SetMaxOpenConns(1)

	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return &Store{db: db, path: dbPath}, nil
}

// Path returns the filesystem path of the database file.
func (s *Store) Path() string { return s.path }

// VacuumInto writes a consistent snapshot of the database to dst, which must
// not already exist. Missing parent directories are created.
func (s *Store) VacuumInto(dst string) error {
	if strings.TrimSpace(dst) == "" {
		return fmt.Errorf("vacuum into: empty destination")
	}
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("vacuum into: %s already exists", dst)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("vacuum into: %w", err)
	}
	if _, err := s.db.Exec(`VACUUM INTO ?`, dst); err != nil {
		return fmt.Errorf("vacuum into: %w", err)
	}
	return nil
}

// requiredBackupTables are the tables a backup file must contain to be
// accepted as a music-tui database.
var requiredBackupTables = []string{"tracks", "playlists", "settings"}

// CheckBackupFile verifies that path is a readable SQLite database containing
// the core music-tui tables.  It opens the file read-only and returns the
// number of tracks stored in it.
func CheckBackupFile(path string) (int, error) {
	if strings.TrimSpace(path) == "" {
		return 0, fmt.Errorf("empty backup path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if info.IsDir() {
		return 0, fmt.Errorf("%s is a directory", path)
	}
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return 0, fmt.Errorf("open backup: %w", err)
	}
	defer func() { _ = db.Close() }()
	for _, table := range requiredBackupTables {
		var n int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&n); err != nil {
			return 0, fmt.Errorf("read backup: %w", err)
		}
		if n != 1 {
			return 0, fmt.Errorf("not a music-tui database: missing table %s", table)
		}
	}
	var tracks int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tracks`).Scan(&tracks); err != nil {
		return 0, fmt.Errorf("read backup tracks: %w", err)
	}
	return tracks, nil
}

// ReplaceDatabase atomically replaces the database file at dbPath with the
// contents of backupPath.  The backup is first normalised into a fresh
// snapshot beside dbPath, then renamed into place; stale WAL/SHM sidecar
// files of the old database are removed.  Existing data stays untouched when
// the backup cannot be read.
func ReplaceDatabase(dbPath, backupPath string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return fmt.Errorf("replace database: %w", err)
	}
	src, err := sql.Open("sqlite3", "file:"+backupPath+"?mode=ro")
	if err != nil {
		return fmt.Errorf("replace database: %w", err)
	}
	defer func() { _ = src.Close() }()
	tmp := dbPath + ".restore.tmp"
	_ = os.Remove(tmp)
	if _, err := src.Exec(`VACUUM INTO ?`, tmp); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace database: %w", err)
	}
	if err := os.Rename(tmp, dbPath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace database: %w", err)
	}
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
	return nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// migrate applies all pending schema changes in a single transaction.
//
// Migrations are append-only: published versions must never be edited, because
// existing databases have already applied them.  New columns, tables, or
// indexes are added as a new version with the matching ALTER/CREATE statement;
// a fresh install simply replays every version in order.
func migrate(db *sql.DB) error {
	// Bootstrap the migrations tracker table first (idempotent).
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	migrations := []struct {
		version int
		sql     string
	}{
		{1, `
			CREATE TABLE IF NOT EXISTS settings (
				key   TEXT PRIMARY KEY,
				value TEXT NOT NULL
			);

			CREATE TABLE IF NOT EXISTS tracks (
				id            TEXT    PRIMARY KEY,
				path          TEXT    NOT NULL UNIQUE,
				title         TEXT    NOT NULL DEFAULT '',
				artist        TEXT    NOT NULL DEFAULT '',
				album_artist  TEXT    NOT NULL DEFAULT '',
				album         TEXT    NOT NULL DEFAULT '',
				year          TEXT    NOT NULL DEFAULT '',
				track_number  TEXT    NOT NULL DEFAULT '',
				genre         TEXT    NOT NULL DEFAULT '',
				comment       TEXT    NOT NULL DEFAULT '',
				duration_ms   INTEGER NOT NULL DEFAULT 0,
				cover_path    TEXT    NOT NULL DEFAULT '',
				format        TEXT    NOT NULL DEFAULT '',
				provider_id   TEXT    NOT NULL DEFAULT 'local',
				mtime         INTEGER NOT NULL DEFAULT 0,
				added_at      INTEGER NOT NULL DEFAULT 0
			);

			CREATE INDEX IF NOT EXISTS idx_tracks_sort
				ON tracks(album_artist, year, album, track_number);

			CREATE TABLE IF NOT EXISTS playlists (
				id         TEXT    PRIMARY KEY,
				name       TEXT    NOT NULL,
				created_at INTEGER NOT NULL DEFAULT 0
			);

			CREATE TABLE IF NOT EXISTS playlist_tracks (
				playlist_id TEXT    NOT NULL,
				track_id    TEXT    NOT NULL,
				position    INTEGER NOT NULL DEFAULT 0,
				PRIMARY KEY (playlist_id, track_id)
			);
		`},
		{2, `
			-- Playlist tracks are always read in position order.
			CREATE INDEX IF NOT EXISTS idx_playlist_tracks_pos
				ON playlist_tracks(playlist_id, position);

			-- Expression index matching AllTracks' ORDER BY exactly, so the
			-- startup/reload query avoids a temporary B-tree sort.
			CREATE INDEX IF NOT EXISTS idx_tracks_order
				ON tracks(
					LOWER(COALESCE(NULLIF(album_artist,''), artist, '')),
					year,
					LOWER(album),
					CAST(SUBSTR(track_number, 1, INSTR(track_number||'/', '/')-1) AS INTEGER),
					LOWER(title)
				);
		`},
		{3, `
			-- Missing years and missing/invalid track numbers must sort after
			-- known values ('' / 0 would otherwise sort first). Rebuild the
			-- order index to match the updated AllTracks ORDER BY expression.
			DROP INDEX IF EXISTS idx_tracks_order;
			CREATE INDEX idx_tracks_order
				ON tracks(
					LOWER(COALESCE(NULLIF(album_artist,''), artist, '')),
					CASE WHEN year = '' THEN 1 ELSE 0 END,
					year,
					LOWER(album),
					CASE WHEN CAST(SUBSTR(track_number, 1, INSTR(track_number||'/', '/')-1) AS INTEGER) = 0 THEN 1 ELSE 0 END,
					CAST(SUBSTR(track_number, 1, INSTR(track_number||'/', '/')-1) AS INTEGER),
					LOWER(title)
				);
		`},
		{4, `
			-- Align the SQL sort with library.SortByArtistAlbum: leading 4-digit
			-- year integer (YYYY-MM-DD and unparseable values), trimmed track
			-- number integer; unparseable values sort last on both sides.
			DROP INDEX IF EXISTS idx_tracks_order;
			CREATE INDEX idx_tracks_order
				ON tracks(
					LOWER(COALESCE(NULLIF(album_artist,''), artist, '')),
					CASE WHEN CAST(SUBSTR(TRIM(year), 1, 4) AS INTEGER) = 0 THEN 1 ELSE 0 END,
					CAST(SUBSTR(TRIM(year), 1, 4) AS INTEGER),
					LOWER(album),
					CASE WHEN CAST(SUBSTR(TRIM(track_number), 1, INSTR(TRIM(track_number)||'/', '/')-1) AS INTEGER) = 0 THEN 1 ELSE 0 END,
					CAST(SUBSTR(TRIM(track_number), 1, INSTR(TRIM(track_number)||'/', '/')-1) AS INTEGER),
					LOWER(title)
				);
		`},
		{5, `
			-- Play history: one row per successful play.  RecentTracks
			-- deduplicates by track_id keeping the latest row per track.
			CREATE TABLE IF NOT EXISTS play_history (
				id        INTEGER PRIMARY KEY AUTOINCREMENT,
				track_id  TEXT    NOT NULL,
				played_at INTEGER NOT NULL DEFAULT 0
			);

			CREATE INDEX IF NOT EXISTS idx_play_history_order
				ON play_history(played_at DESC, id DESC);

			CREATE INDEX IF NOT EXISTS idx_play_history_track
				ON play_history(track_id);
		`},
		{6, `
			-- Cumulative play statistics per track: total successful plays
			-- and the time of the latest play.  Kept separate from
			-- play_history so clearing the recent list preserves totals.
			CREATE TABLE IF NOT EXISTS track_stats (
				track_id       TEXT    PRIMARY KEY,
				play_count     INTEGER NOT NULL DEFAULT 0,
				last_played_at INTEGER NOT NULL DEFAULT 0
			);

			CREATE INDEX IF NOT EXISTS idx_track_stats_last
				ON track_stats(last_played_at DESC);
		`},
		{7, `
			-- Manual playlist ordering: position is rewritten contiguously by
			-- MovePlaylist.  Existing rows default to 0 so the old
			-- created_at / rowid order is preserved until the user reorders.
			ALTER TABLE playlists ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
		`},
		{8, `
			-- Audio properties decoded during scanning.  Existing rows default
			-- to 0 (unknown) and are filled in when the file is re-parsed.
			ALTER TABLE tracks ADD COLUMN sample_rate INTEGER NOT NULL DEFAULT 0;
			ALTER TABLE tracks ADD COLUMN channels INTEGER NOT NULL DEFAULT 0;
			ALTER TABLE tracks ADD COLUMN bits_per_sample INTEGER NOT NULL DEFAULT 0;
		`},
		{9, `
			-- Audio file size in bytes, captured during scanning.
			ALTER TABLE tracks ADD COLUMN file_size INTEGER NOT NULL DEFAULT 0;
		`},
		{10, `
			-- Append-only log of every successful play, used for listening
			-- statistics.  play_history keeps only the newest row per track,
			-- so per-day aggregation needs the full log.
			CREATE TABLE IF NOT EXISTS play_log (
				id        INTEGER PRIMARY KEY AUTOINCREMENT,
				track_id  TEXT    NOT NULL,
				played_at INTEGER NOT NULL DEFAULT 0
			);
			CREATE INDEX IF NOT EXISTS idx_play_log_played_at ON play_log(played_at DESC);
		`},
		{11, `
			-- User-assigned star rating (0..5).  Kept on the tracks row and
			-- excluded from the upsert conflict update so rescanning tags
			-- never clears a rating.
			ALTER TABLE tracks ADD COLUMN rating INTEGER NOT NULL DEFAULT 0;
		`},
		{12, `
			-- ReplayGain track / album gains in dB, read from the file tags
			-- on every scan (0 when the file has no ReplayGain tags).
			ALTER TABLE tracks ADD COLUMN replay_gain REAL NOT NULL DEFAULT 0;
			ALTER TABLE tracks ADD COLUMN replay_album_gain REAL NOT NULL DEFAULT 0;
		`},
		{13, `
			-- Per-track resume positions (milliseconds).  Rows reference
			-- tracks by ID and are cleared when the track leaves the library.
			CREATE TABLE IF NOT EXISTS track_resume (
				track_id    TEXT    PRIMARY KEY,
				position_ms INTEGER NOT NULL DEFAULT 0,
				updated_at  INTEGER NOT NULL DEFAULT 0
			);
		`},
	}

	for _, m := range migrations {
		var applied int
		err := db.QueryRow(
			`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, m.version,
		).Scan(&applied)
		if err != nil {
			return fmt.Errorf("check migration %d: %w", m.version, err)
		}
		if applied > 0 {
			continue
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(m.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations(version) VALUES(?)`, m.version,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}
	return nil
}

// ── Settings ──────────────────────────────────────────────────────────────────

// GetSetting returns the value for key, or ("", nil) when the key is absent.
func (s *Store) GetSetting(key string) (string, error) {
	var value string
	err := s.db.QueryRow(
		`SELECT value FROM settings WHERE key = ?`, key,
	).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// GetSettings returns the values of all present keys in one query.  Missing
// keys are omitted from the result; an empty key list returns an empty map
// without touching the database.
func (s *Store) GetSettings(keys ...string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	seen := make(map[string]struct{}, len(keys))
	args := make([]any, 0, len(keys))
	for _, k := range keys {
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		args = append(args, k)
	}
	var q strings.Builder
	q.WriteString(`SELECT key, value FROM settings WHERE key IN (`)
	for i := range args {
		if i > 0 {
			q.WriteByte(',')
		}
		q.WriteByte('?')
	}
	q.WriteByte(')')
	rows, err := s.db.Query(q.String(), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SetSetting inserts or replaces a setting value.
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings(key, value) VALUES(?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		key, value,
	)
	return err
}

// AllSettings returns every key/value pair in the settings table.  The map is
// empty when no settings exist.
func (s *Store) AllSettings() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSettings deletes the given setting keys in one transaction and
// returns how many rows were removed.  Blank keys and duplicate keys are
// ignored; unknown keys do not count.
func (s *Store) DeleteSettings(keys ...string) (int, error) {
	seen := make(map[string]struct{}, len(keys))
	clean := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		clean = append(clean, k)
	}
	if len(clean) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`DELETE FROM settings WHERE key = ?`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stmt.Close() }()
	removed := 0
	for _, k := range clean {
		res, err := stmt.Exec(k)
		if err != nil {
			return 0, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		removed += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return removed, nil
}

// SettingsWithPrefix returns every setting whose key starts with prefix.  LIKE
// wildcards in prefix are escaped so characters such as "_" match literally.
// An empty prefix is rejected.
func (s *Store) SettingsWithPrefix(prefix string) (map[string]string, error) {
	if prefix == "" {
		return nil, fmt.Errorf("settings with prefix: empty prefix")
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(prefix)
	rows, err := s.db.Query(
		`SELECT key, value FROM settings WHERE key LIKE ? ESCAPE '\' ORDER BY key`,
		escaped+"%",
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ClearSettingsWithPrefix deletes every setting whose key starts with prefix
// and returns the number of deleted rows.  LIKE wildcards in prefix are
// escaped so characters such as "_" match literally.
func (s *Store) ClearSettingsWithPrefix(prefix string) (int, error) {
	if prefix == "" {
		return 0, fmt.Errorf("clear settings: empty prefix")
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(prefix)
	res, err := s.db.Exec(
		`DELETE FROM settings WHERE key LIKE ? ESCAPE '\'`,
		escaped+"%",
	)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

// SetSettings writes multiple key/value pairs in a single transaction.
func (s *Store) SetSettings(pairs map[string]string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(
		`INSERT INTO settings(key, value) VALUES(?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
	)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer func() { _ = stmt.Close() }()
	for k, v := range pairs {
		if _, err := stmt.Exec(k, v); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// ── Tracks ────────────────────────────────────────────────────────────────────

// allTracksQuery is shared by AllTracks and the query-plan test that verifies
// idx_tracks_order removes the temporary sort.
const allTracksQuery = `
		SELECT id, path, title, artist, album_artist, album,
		       year, track_number, genre, comment,
		       duration_ms, cover_path, format, added_at,
		       sample_rate, channels, bits_per_sample, file_size, rating,
		       replay_gain, replay_album_gain
		FROM tracks
		ORDER BY
			LOWER(COALESCE(NULLIF(album_artist,''), artist, '')),
			CASE WHEN CAST(SUBSTR(TRIM(year), 1, 4) AS INTEGER) = 0 THEN 1 ELSE 0 END,
			CAST(SUBSTR(TRIM(year), 1, 4) AS INTEGER),
			LOWER(album),
			CASE WHEN CAST(SUBSTR(TRIM(track_number), 1, INSTR(TRIM(track_number)||'/', '/')-1) AS INTEGER) = 0 THEN 1 ELSE 0 END,
			CAST(SUBSTR(TRIM(track_number), 1, INSTR(TRIM(track_number)||'/', '/')-1) AS INTEGER),
			LOWER(title)
	`

// AllTracks returns all tracks from the database in the standard sort order:
// album artist → year → album → track number → title.
func (s *Store) AllTracks() ([]library.Track, error) {
	rows, err := s.db.Query(allTracksQuery)
	if err != nil {
		return nil, err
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
			return nil, err
		}
		t.Duration = time.Duration(durationMs) * time.Millisecond
		if addedAt > 0 {
			t.AddedAt = time.Unix(addedAt, 0)
		}
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

// TrackMtime returns the stored mtime (unix seconds) for path, or 0 if absent.
func (s *Store) TrackMtime(path string) (int64, error) {
	var mtime int64
	err := s.db.QueryRow(
		`SELECT mtime FROM tracks WHERE path = ?`, path,
	).Scan(&mtime)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return mtime, err
}

// AllTrackMtimes returns a map of path → mtime for every track in the DB.
// Used by SyncDir to batch-fetch all mtimes in a single query instead of
// issuing one query per file.
func (s *Store) AllTrackMtimes() (map[string]int64, error) {
	rows, err := s.db.Query(`SELECT path, mtime FROM tracks`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	mtimes := make(map[string]int64)
	for rows.Next() {
		var path string
		var mtime int64
		if err := rows.Scan(&path, &mtime); err != nil {
			return nil, err
		}
		mtimes[path] = mtime
	}
	return mtimes, rows.Err()
}

// UpsertTrack inserts or replaces a track record.
// upsertTrackSQL is shared by the single-row API and the batched sync writer.
const upsertTrackSQL = `
		INSERT INTO tracks
			(id, path, title, artist, album_artist, album,
			 year, track_number, genre, comment,
			 duration_ms, cover_path, format, mtime, added_at,
			 sample_rate, channels, bits_per_sample, file_size,
			 replay_gain, replay_album_gain)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(path) DO UPDATE SET
			id             = excluded.id,
			title          = excluded.title,
			artist         = excluded.artist,
			album_artist   = excluded.album_artist,
			album          = excluded.album,
			year           = excluded.year,
			track_number   = excluded.track_number,
			genre          = excluded.genre,
			comment        = excluded.comment,
			duration_ms    = excluded.duration_ms,
			cover_path     = excluded.cover_path,
			format         = excluded.format,
			mtime          = excluded.mtime,
			sample_rate    = excluded.sample_rate,
			channels       = excluded.channels,
			bits_per_sample = excluded.bits_per_sample,
			file_size      = excluded.file_size,
			replay_gain    = excluded.replay_gain,
			replay_album_gain = excluded.replay_album_gain
	`

func upsertTrackArgs(t library.Track, mtime int64) []any {
	return []any{
		t.ID, t.Path, t.Title, t.Artist, t.AlbumArtist, t.Album,
		t.Year, t.TrackNumber, t.Genre, t.Comment,
		t.Duration.Milliseconds(), t.CoverPath,
		t.FileFormat, mtime, time.Now().Unix(),
		t.SampleRate, t.Channels, t.BitsPerSample, t.Size,
		t.ReplayGainDB, t.ReplayAlbumGainDB,
	}
}

func (s *Store) UpsertTrack(t library.Track, mtime int64) error {
	_, err := s.db.Exec(upsertTrackSQL, upsertTrackArgs(t, mtime)...)
	return err
}

// PruneMissing removes all tracks whose paths are NOT in existingPaths.
// Returns the number of rows deleted.
func (s *Store) PruneMissing(existingPaths map[string]struct{}) (int, error) {
	rows, err := s.db.Query(`SELECT path FROM tracks`)
	if err != nil {
		return 0, err
	}
	var toDelete []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if _, ok := existingPaths[p]; !ok {
			toDelete = append(toDelete, p)
		}
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	deleted := 0
	if len(toDelete) > 0 {
		// Batch DELETE in groups of batchSize to avoid hitting SQLite's
		// variable-binding limit (SQLITE_LIMIT_VARIABLE_NUMBER = 999 by default).
		const batchSize = 500
		args := make([]any, batchSize)
		for i := 0; i < len(toDelete); i += batchSize {
			end := i + batchSize
			if end > len(toDelete) {
				end = len(toDelete)
			}
			n := end - i
			for j := 0; j < n; j++ {
				args[j] = toDelete[i+j]
			}
			res, err := s.db.Exec(deleteTracksInSQL(n), args[:n]...)
			if err != nil {
				return deleted, err
			}
			affected, _ := res.RowsAffected()
			deleted += int(affected)
		}
	}

	// Drop references to tracks that no longer exist (playlist rows, history,
	// stats, play log and per-track settings such as lyrics offsets).
	for _, st := range orphanDeleteStatements() {
		if _, err := s.db.Exec(st.sql, st.args...); err != nil {
			return deleted, err
		}
	}
	return deleted, nil
}

// DeleteTracksByID removes the library rows for ids in one transaction and
// then deletes every orphan reference (playlist rows, history, stats, play
// log, resume positions and per-track lyrics offsets).  It returns the number
// of deleted track rows; an empty id list is a no-op.
func (s *Store) DeleteTracksByID(ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	seen := make(map[string]struct{}, len(ids))
	uniq := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("delete tracks begin: %w", err)
	}
	deleted := 0
	const batchSize = 500
	stmt := deleteTracksByIDSQL(batchSize)
	for i := 0; i < len(uniq); i += batchSize {
		end := i + batchSize
		if end > len(uniq) {
			end = len(uniq)
		}
		args := make([]any, end-i)
		for j := i; j < end; j++ {
			args[j-i] = uniq[j]
		}
		var res sql.Result
		if n := end - i; n == batchSize {
			res, err = tx.Exec(stmt, args...)
		} else {
			res, err = tx.Exec(deleteTracksByIDSQL(n), args...)
		}
		if err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("delete tracks: %w", err)
		}
		affected, _ := res.RowsAffected()
		deleted += int(affected)
	}
	for _, st := range orphanDeleteStatements() {
		if _, err := tx.Exec(st.sql, st.args...); err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("delete track references: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("delete tracks commit: %w", err)
	}
	return deleted, nil
}

// deleteTracksByIDSQL returns a DELETE statement for n track IDs built from a
// cached statement for the common batch size.
func deleteTracksByIDSQL(n int) string {
	if n == 500 {
		return deleteTracksByIDIn500
	}
	placeholders := strings.Repeat("?,", n)
	return "DELETE FROM tracks WHERE id IN (" + placeholders[:len(placeholders)-1] + ")"
}

var deleteTracksByIDIn500 = "DELETE FROM tracks WHERE id IN (" + strings.TrimSuffix(strings.Repeat("?,", 500), ",") + ")"

// OrphanReport counts rows in tables keyed by track ID that point at tracks
// no longer present in the library.
type OrphanReport struct {
	PlaylistTracks  int `json:"playlist_tracks"`
	PlayHistory     int `json:"play_history"`
	TrackStats      int `json:"track_stats"`
	PlayLog         int `json:"play_log"`
	LyricsOffsets   int `json:"lyrics_offsets"`
	ResumePositions int `json:"resume_positions"`
}

// Total returns the total number of orphan rows across all categories.
func (r OrphanReport) Total() int {
	return r.PlaylistTracks + r.PlayHistory + r.TrackStats + r.PlayLog + r.LyricsOffsets + r.ResumePositions
}

// OrphanCounts reports how many rows reference tracks that no longer exist
// in the library.  It is read-only.
func (s *Store) OrphanCounts() (OrphanReport, error) {
	var r OrphanReport
	tables := []struct {
		table string
		dst   *int
	}{
		{"playlist_tracks", &r.PlaylistTracks},
		{"play_history", &r.PlayHistory},
		{"track_stats", &r.TrackStats},
		{"play_log", &r.PlayLog},
		{"track_resume", &r.ResumePositions},
	}
	for _, t := range tables {
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM ` + t.table + ` WHERE track_id NOT IN (SELECT id FROM tracks)`,
		).Scan(t.dst); err != nil {
			return OrphanReport{}, fmt.Errorf("count orphan %s: %w", t.table, err)
		}
	}
	prefix := KeyLyricsOffsetPrefix
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM settings
		 WHERE key LIKE ? AND SUBSTR(key, ?) NOT IN (SELECT id FROM tracks)`,
		prefix+"%", len(prefix)+1,
	).Scan(&r.LyricsOffsets); err != nil {
		return OrphanReport{}, fmt.Errorf("count orphan lyrics offsets: %w", err)
	}
	return r, nil
}

// orphanDeleteStatements are the DELETE statements removing rows that
// reference tracks no longer in the library, in the same order as
// OrphanReport fields.  They are shared by PruneOrphans and PruneMissing.
func orphanDeleteStatements() []struct {
	sql  string
	args []any
} {
	prefix := KeyLyricsOffsetPrefix
	return []struct {
		sql  string
		args []any
	}{
		{`DELETE FROM playlist_tracks WHERE track_id NOT IN (SELECT id FROM tracks)`, nil},
		{`DELETE FROM play_history WHERE track_id NOT IN (SELECT id FROM tracks)`, nil},
		{`DELETE FROM track_stats WHERE track_id NOT IN (SELECT id FROM tracks)`, nil},
		{`DELETE FROM play_log WHERE track_id NOT IN (SELECT id FROM tracks)`, nil},
		{`DELETE FROM track_resume WHERE track_id NOT IN (SELECT id FROM tracks)`, nil},
		{`DELETE FROM settings
		  WHERE key LIKE ? AND SUBSTR(key, ?) NOT IN (SELECT id FROM tracks)`,
			[]any{prefix + "%", len(prefix) + 1}},
	}
}

// PruneOrphans deletes every row that references a track no longer in the
// library (playlist entries, history, stats, play log and per-track lyrics
// offsets) in one transaction.  It returns the number of deleted rows.
func (s *Store) PruneOrphans() (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("prune orphans begin: %w", err)
	}
	total := 0
	for _, st := range orphanDeleteStatements() {
		res, err := tx.Exec(st.sql, st.args...)
		if err != nil {
			_ = tx.Rollback()
			return 0, fmt.Errorf("prune orphans: %w", err)
		}
		n, _ := res.RowsAffected()
		total += int(n)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("prune orphans commit: %w", err)
	}
	return total, nil
}

// Vacuum rebuilds the database file, reclaiming free pages left by deleted
// rows.  It does not change any logical data.
func (s *Store) Vacuum() error {
	if _, err := s.db.Exec(`VACUUM`); err != nil {
		return fmt.Errorf("vacuum: %w", err)
	}
	return nil
}

// deleteTracksInSQL returns a DELETE statement with n bound path parameters,
// reusing precomputed placeholder strings for common batch sizes.
func deleteTracksInSQL(n int) string {
	if n <= 0 {
		return "DELETE FROM tracks WHERE 0"
	}
	if n == 500 {
		return deleteTracksIn500
	}
	placeholders := strings.Repeat("?,", n)
	return "DELETE FROM tracks WHERE path IN (" + placeholders[:len(placeholders)-1] + ")"
}

var deleteTracksIn500 = "DELETE FROM tracks WHERE path IN (" + strings.TrimSuffix(strings.Repeat("?,", 500), ",") + ")"

// TrackID derives a stable 16-hex-char ID from a file path.
func TrackID(path string) string {
	h := sha256.Sum256([]byte(path))
	return fmt.Sprintf("%x", h[:8])
}

// DataDir returns the XDG-compliant data directory for music-tui,
// creating it if necessary.
//
//	~/.local/share/music-tui/
func DataDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	dir := filepath.Join(base, "music-tui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// CoverCacheDir returns the directory used for cached cover-art files,
// creating it if necessary.
//
//	~/.cache/music-tui/covers/
func CoverCacheDir() (string, error) {
	base := os.Getenv("XDG_CACHE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".cache")
	}
	dir := filepath.Join(base, "music-tui", "covers")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// LyricsCacheDir returns the directory used for cached online lyrics,
// creating it if necessary.
//
//	~/.cache/music-tui/lyrics/
func LyricsCacheDir() (string, error) {
	base := os.Getenv("XDG_CACHE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".cache")
	}
	dir := filepath.Join(base, "music-tui", "lyrics")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// IntegrityCheck runs SQLite's PRAGMA integrity_check on the database.  It
// returns nil messages when the database is healthy ("ok"), or every problem
// row reported by SQLite otherwise.
func (s *Store) IntegrityCheck() ([]string, error) {
	rows, err := s.db.Query(`PRAGMA integrity_check`)
	if err != nil {
		return nil, fmt.Errorf("integrity check: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var msgs []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return nil, fmt.Errorf("integrity check: %w", err)
		}
		msgs = append(msgs, line)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("integrity check: %w", err)
	}
	if len(msgs) == 1 && msgs[0] == "ok" {
		return nil, nil
	}
	return msgs, nil
}
