package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// PlayHistoryLimit is the maximum number of distinct tracks kept in the
// recently-played history.
const PlayHistoryLimit = 200

// RecordPlay records a successful play of trackID and trims the history to
// the most recent PlayHistoryLimit entries.  Repeated plays of the same track
// keep only the newest row, so the track moves to the front of the history.
func (s *Store) RecordPlay(trackID string) error {
	return s.RecordPlayAt(trackID, time.Now())
}

// RecordPlayAt is RecordPlay with an explicit timestamp (used by tests).
func (s *Store) RecordPlayAt(trackID string, at time.Time) error {
	if trackID == "" {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("record play begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM play_history WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("record play dedup: %w", err)
	}
	if _, err := tx.Exec(
		`INSERT INTO play_history(track_id, played_at) VALUES (?, ?)`,
		trackID, at.UnixNano(),
	); err != nil {
		return fmt.Errorf("record play insert: %w", err)
	}
	// Append-only play log for listening statistics (never trimmed).
	if _, err := tx.Exec(
		`INSERT INTO play_log(track_id, played_at) VALUES (?, ?)`,
		trackID, at.UnixNano(),
	); err != nil {
		return fmt.Errorf("record play log: %w", err)
	}
	if _, err := tx.Exec(
		`DELETE FROM play_history WHERE id NOT IN (
			SELECT id FROM play_history ORDER BY played_at DESC, id DESC LIMIT ?
		)`, PlayHistoryLimit,
	); err != nil {
		return fmt.Errorf("record play trim: %w", err)
	}
	// Cumulative statistics: bump the play count and record the latest play
	// time.  A non-positive timestamp keeps any previously stored time.
	if _, err := tx.Exec(
		`INSERT INTO track_stats(track_id, play_count, last_played_at)
		 VALUES (?, 1, ?)
		 ON CONFLICT(track_id) DO UPDATE SET
		     play_count = play_count + 1,
		     last_played_at = CASE WHEN excluded.last_played_at > 0 THEN excluded.last_played_at ELSE last_played_at END`,
		trackID, at.UnixNano(),
	); err != nil {
		return fmt.Errorf("record play stats: %w", err)
	}
	return tx.Commit()
}

// PlayStat holds the cumulative play statistics for one track.
type PlayStat struct {
	PlayCount    int
	LastPlayedAt time.Time
}

// TrackPlayStats returns the cumulative statistics for trackID.  Tracks with
// no recorded play return the zero PlayStat.
func (s *Store) TrackPlayStats(trackID string) (PlayStat, error) {
	var stat PlayStat
	if trackID == "" {
		return stat, nil
	}
	var count, lastNs int64
	err := s.db.QueryRow(
		`SELECT play_count, last_played_at FROM track_stats WHERE track_id = ?`, trackID,
	).Scan(&count, &lastNs)
	if err == sql.ErrNoRows {
		return stat, nil
	}
	if err != nil {
		return stat, fmt.Errorf("track play stats: %w", err)
	}
	stat.PlayCount = int(count)
	if lastNs > 0 {
		stat.LastPlayedAt = time.Unix(0, lastNs)
	}
	return stat, nil
}

// PlayHistorySummary holds the per-track play-log timestamps used by the
// track-info views: the earliest logged play and the most recent ones.
type PlayHistorySummary struct {
	First  time.Time
	Recent []time.Time
}

// DefaultPlayHistoryRecent is the number of most-recent plays returned when
// TrackPlaySummary is called with a non-positive limit.
const DefaultPlayHistoryRecent = 5

// Bounds for the persisted recent_plays_limit setting.
const (
	MinRecentPlaysLimit = 1
	MaxRecentPlaysLimit = 20
)

// RecentPlaysLimit returns how many recent plays the track-info views should
// load, read from the recent_plays_limit setting and clamped to
// [MinRecentPlaysLimit, MaxRecentPlaysLimit].  Missing, unparsable or
// out-of-range values fall back to DefaultPlayHistoryRecent when the parsed
// value is not positive, otherwise clamp to the bounds.
func (s *Store) RecentPlaysLimit() int {
	raw, err := s.GetSetting(KeyRecentPlaysLimit)
	if err != nil {
		return DefaultPlayHistoryRecent
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return DefaultPlayHistoryRecent
	}
	if n < MinRecentPlaysLimit {
		n = MinRecentPlaysLimit
	}
	if n > MaxRecentPlaysLimit {
		n = MaxRecentPlaysLimit
	}
	return n
}

// TrackPlayHistory returns up to limit most recent play-log timestamps for
// trackID, newest first.  Non-positive timestamps are ignored.  A non-positive
// limit uses DefaultPlayHistoryRecent.  Tracks without log rows return nil.
func (s *Store) TrackPlayHistory(trackID string, limit int) ([]time.Time, error) {
	if trackID == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = DefaultPlayHistoryRecent
	}
	rows, err := s.db.Query(
		`SELECT played_at FROM play_log WHERE track_id = ? AND played_at > 0 ORDER BY played_at DESC, id DESC LIMIT ?`,
		trackID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("track play history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []time.Time
	for rows.Next() {
		var ns int64
		if err := rows.Scan(&ns); err != nil {
			return nil, fmt.Errorf("scan track play history: %w", err)
		}
		if ns > 0 {
			out = append(out, time.Unix(0, ns))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("track play history rows: %w", err)
	}
	return out, nil
}

// TrackPlaySummary returns the first and most recent play-log timestamps for
// trackID.  Tracks without log rows return the zero summary.  A non-positive
// limit uses DefaultPlayHistoryRecent.
func (s *Store) TrackPlaySummary(trackID string, limit int) (PlayHistorySummary, error) {
	var sum PlayHistorySummary
	if trackID == "" {
		return sum, nil
	}
	var firstNs sql.NullInt64
	if err := s.db.QueryRow(
		`SELECT MIN(played_at) FROM play_log WHERE track_id = ? AND played_at > 0`, trackID,
	).Scan(&firstNs); err != nil {
		return sum, fmt.Errorf("track first played: %w", err)
	}
	if firstNs.Valid && firstNs.Int64 > 0 {
		sum.First = time.Unix(0, firstNs.Int64)
	}
	recent, err := s.TrackPlayHistory(trackID, limit)
	if err != nil {
		return sum, err
	}
	sum.Recent = recent
	return sum, nil
}

// RecentEntry pairs a recently played track with the time of its latest play.
type RecentEntry struct {
	Track    library.Track
	PlayedAt time.Time
}

// RecentTracks returns up to limit most recently played tracks, newest first.
// Tracks that no longer exist in the library are skipped via the JOIN.
// limit <= 0 returns up to PlayHistoryLimit tracks.
func (s *Store) RecentTracks(limit int) ([]library.Track, error) {
	entries, err := s.RecentTrackEntries(limit)
	if err != nil {
		return nil, err
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	return tracks, nil
}

// RecentTrackEntries is RecentTracks with each track's latest play time.
// Entries whose history row carries no timestamp (played_at <= 0) report a
// zero PlayedAt.
func (s *Store) RecentTrackEntries(limit int) ([]RecentEntry, error) {
	if limit <= 0 {
		limit = PlayHistoryLimit
	}
	rows, err := s.db.Query(`
		SELECT t.id, t.path, t.title, t.artist, t.album_artist, t.album,
		       t.year, t.track_number, t.genre, t.comment,
		       t.duration_ms, t.cover_path, t.format, t.added_at,
		       t.sample_rate, t.channels, t.bits_per_sample, t.file_size, t.rating,
		       t.replay_gain, t.replay_album_gain, MAX(ph.played_at)
		FROM play_history ph
		INNER JOIN tracks t ON t.id = ph.track_id
		GROUP BY ph.track_id
		ORDER BY MAX(ph.played_at) DESC, MAX(ph.id) DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("recent tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var entries []RecentEntry
	for rows.Next() {
		var t library.Track
		var durationMs, addedAt, playedNs int64
		if err := rows.Scan(
			&t.ID, &t.Path, &t.Title, &t.Artist, &t.AlbumArtist, &t.Album,
			&t.Year, &t.TrackNumber, &t.Genre, &t.Comment,
			&durationMs, &t.CoverPath, &t.FileFormat, &addedAt,
			&t.SampleRate, &t.Channels, &t.BitsPerSample, &t.Size, &t.Rating,
			&t.ReplayGainDB, &t.ReplayAlbumGainDB, &playedNs,
		); err != nil {
			return nil, fmt.Errorf("scan recent track: %w", err)
		}
		t.Duration = time.Duration(durationMs) * time.Millisecond
		if addedAt > 0 {
			t.AddedAt = time.Unix(addedAt, 0)
		}
		var playedAt time.Time
		if playedNs > 0 {
			playedAt = time.Unix(0, playedNs)
		}
		entries = append(entries, RecentEntry{Track: t, PlayedAt: playedAt})
	}
	return entries, rows.Err()
}

// RemovePlayHistory removes the play-history row for trackID.  Cumulative
// play statistics in track_stats are left untouched.  An empty trackID is a
// no-op.
func (s *Store) RemovePlayHistory(trackID string) error {
	if trackID == "" {
		return nil
	}
	if _, err := s.db.Exec(`DELETE FROM play_history WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("remove play history: %w", err)
	}
	return nil
}

// PlayLogCount returns the number of append-only play-log rows.
func (s *Store) PlayLogCount() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM play_log`).Scan(&n); err != nil {
		return 0, fmt.Errorf("play log count: %w", err)
	}
	return n, nil
}

// ClearPlayLog deletes every append-only play-log row and returns how many
// rows were removed.  Play history, cumulative statistics, tracks, playlists
// and settings are unaffected.
func (s *Store) ClearPlayLog() (int, error) {
	res, err := s.db.Exec(`DELETE FROM play_log`)
	if err != nil {
		return 0, fmt.Errorf("clear play log: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// RestorePlayLog reinserts play-log rows with their original timestamps in
// one transaction.  rows are expected newest first (the PlayLogRows order);
// they are inserted oldest first so tied timestamps keep their relative
// order under (played_at DESC, id DESC).  Zero timestamps stay zero.  Other
// tables are not modified.
func (s *Store) RestorePlayLog(rows []PlayHistoryEntry) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("restore play log begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for i := len(rows) - 1; i >= 0; i-- {
		e := rows[i]
		if e.TrackID == "" {
			continue
		}
		var ts int64
		if !e.PlayedAt.IsZero() {
			ts = e.PlayedAt.UnixNano()
		}
		if _, err := tx.Exec(
			`INSERT INTO play_log(track_id, played_at) VALUES (?, ?)`,
			e.TrackID, ts,
		); err != nil {
			return fmt.Errorf("restore play log insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// RemovePlayLogTrack deletes every append-only play-log row for trackID and
// returns how many rows were removed.  An empty trackID is a no-op.  Play
// history, cumulative statistics and every other table are untouched.
func (s *Store) RemovePlayLogTrack(trackID string) (int, error) {
	if trackID == "" {
		return 0, nil
	}
	res, err := s.db.Exec(`DELETE FROM play_log WHERE track_id = ?`, trackID)
	if err != nil {
		return 0, fmt.Errorf("remove play log track: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// ClearHistory removes every play-history row.  Tracks, playlists and
// settings are unaffected.
func (s *Store) ClearHistory() error {
	if _, err := s.db.Exec(`DELETE FROM play_history`); err != nil {
		return fmt.Errorf("clear history: %w", err)
	}
	return nil
}

// FilterRecentDays restricts recent-history entries to the last days UTC
// days: today counts as day 1, so days == 1 keeps only entries played on
// today's UTC date.  Entries with a zero timestamp are dropped when a window
// is active; days <= 0 returns entries unchanged.
func FilterRecentDays(entries []RecentEntry, now time.Time, days int) []RecentEntry {
	if days <= 0 {
		return entries
	}
	u := now.UTC()
	since := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	out := make([]RecentEntry, 0, len(entries))
	for _, e := range entries {
		if e.PlayedAt.IsZero() || e.PlayedAt.UTC().Before(since) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// FilterPlayStatDays restricts cumulative play-statistic entries to the
// last days UTC days by their last play time: today counts as day 1, so
// days == 1 keeps only entries last played on today's UTC date.  Entries
// without a last-played time are dropped when a window is active; days <= 0
// returns entries unchanged.
func FilterPlayStatDays(entries []PlayStatEntry, now time.Time, days int) []PlayStatEntry {
	if days <= 0 {
		return entries
	}
	u := now.UTC()
	since := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	out := make([]PlayStatEntry, 0, len(entries))
	for _, e := range entries {
		if e.LastPlayedAt.IsZero() || e.LastPlayedAt.UTC().Before(since) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// PlayHistoryEntry is one play-history row as restored by
// RestorePlayHistory: the track ID and its original play timestamp.
type PlayHistoryEntry struct {
	TrackID  string
	PlayedAt time.Time
}

// RestorePlayHistory reinserts history entries with their original
// timestamps in one transaction.  Existing rows for the same track IDs are
// replaced so restoring a removal or a clear never duplicates a track.
// entries are expected newest first; they are inserted oldest first so the
// auto-increment IDs keep ties in the same display order.  Cumulative
// track_stats are not modified.
func (s *Store) RestorePlayHistory(entries []PlayHistoryEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("restore history begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.TrackID == "" {
			continue
		}
		if _, err := tx.Exec(`DELETE FROM play_history WHERE track_id = ?`, e.TrackID); err != nil {
			return fmt.Errorf("restore history delete: %w", err)
		}
		var ts int64
		if !e.PlayedAt.IsZero() {
			ts = e.PlayedAt.UnixNano()
		}
		if _, err := tx.Exec(
			`INSERT INTO play_history(track_id, played_at) VALUES (?, ?)`,
			e.TrackID, ts,
		); err != nil {
			return fmt.Errorf("restore history insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// RemovePlayStats deletes the cumulative play-statistics row for trackID.
// Play history, tracks, playlists and settings are left untouched.  An empty
// trackID is a no-op.
func (s *Store) RemovePlayStats(trackID string) error {
	if trackID == "" {
		return nil
	}
	if _, err := s.db.Exec(`DELETE FROM track_stats WHERE track_id = ?`, trackID); err != nil {
		return fmt.Errorf("remove play stats: %w", err)
	}
	return nil
}

// HistoryCount returns the number of play-history rows (including rows that
// point at tracks no longer in the library).
func (s *Store) HistoryCount() (int, error) {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM play_history`).Scan(&n); err != nil {
		return 0, fmt.Errorf("history count: %w", err)
	}
	return n, nil
}

// PlayStatEntry pairs a track with its cumulative play statistics.
type PlayStatEntry struct {
	Track        library.Track
	PlayCount    int
	LastPlayedAt time.Time
}

// TrackPlayCounts returns the cumulative play count of every track with at
// least one recorded play, keyed by track ID.  Tracks never played are absent
// from the map.
func (s *Store) TrackPlayCounts() (map[string]int, error) {
	stats, err := s.TrackPlayStatsMap()
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(stats))
	for id, st := range stats {
		counts[id] = st.Plays
	}
	return counts, nil
}

// TrackPlayStatsMap returns the cumulative play count and last play time of
// every track with at least one recorded play, keyed by track ID.  Tracks
// never played are absent from the map.
func (s *Store) TrackPlayStatsMap() (map[string]library.PlaySortStats, error) {
	rows, err := s.db.Query(`SELECT track_id, play_count, last_played_at FROM track_stats WHERE play_count > 0`)
	if err != nil {
		return nil, fmt.Errorf("track play stats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	stats := make(map[string]library.PlaySortStats)
	for rows.Next() {
		var id string
		var n int
		var lastNs int64
		if err := rows.Scan(&id, &n, &lastNs); err != nil {
			return nil, fmt.Errorf("scan track play stats: %w", err)
		}
		if id != "" && n > 0 {
			stats[id] = library.PlaySortStats{Plays: n, LastPlayed: lastNs}
		}
	}
	return stats, rows.Err()
}

// TopPlayedTracks returns tracks with recorded play statistics ordered by
// play count (highest first), then by most recent play.  Tracks no longer in
// the library are skipped via the JOIN.  limit <= 0 defaults to 50.
func (s *Store) TopPlayedTracks(limit int) ([]PlayStatEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT t.id, t.path, t.title, t.artist, t.album_artist, t.album,
		       t.year, t.track_number, t.genre, t.comment,
		       t.duration_ms, t.cover_path, t.format, t.added_at,
		       t.sample_rate, t.channels, t.bits_per_sample, t.file_size, t.rating,
		       t.replay_gain, t.replay_album_gain,
		       ts.play_count, ts.last_played_at
		FROM track_stats ts
		INNER JOIN tracks t ON t.id = ts.track_id
		WHERE ts.play_count > 0
		ORDER BY ts.play_count DESC, ts.last_played_at DESC, t.id ASC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("top played tracks: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var entries []PlayStatEntry
	for rows.Next() {
		var e PlayStatEntry
		var durationMs, addedAt, count, lastNs int64
		if err := rows.Scan(
			&e.Track.ID, &e.Track.Path, &e.Track.Title, &e.Track.Artist,
			&e.Track.AlbumArtist, &e.Track.Album, &e.Track.Year,
			&e.Track.TrackNumber, &e.Track.Genre, &e.Track.Comment,
			&durationMs, &e.Track.CoverPath, &e.Track.FileFormat, &addedAt,
			&e.Track.SampleRate, &e.Track.Channels, &e.Track.BitsPerSample, &e.Track.Size, &e.Track.Rating,
			&e.Track.ReplayGainDB, &e.Track.ReplayAlbumGainDB,
			&count, &lastNs,
		); err != nil {
			return nil, fmt.Errorf("scan top played track: %w", err)
		}
		e.Track.Duration = time.Duration(durationMs) * time.Millisecond
		if addedAt > 0 {
			e.Track.AddedAt = time.Unix(addedAt, 0)
		}
		e.PlayCount = int(count)
		if lastNs > 0 {
			e.LastPlayedAt = time.Unix(0, lastNs)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// ClearPlayStats removes every cumulative play-statistics row.  Play history,
// tracks, playlists and settings are unaffected.
func (s *Store) ClearPlayStats() error {
	if _, err := s.db.Exec(`DELETE FROM track_stats`); err != nil {
		return fmt.Errorf("clear play stats: %w", err)
	}
	return nil
}

// RestorePlayStats reinserts cumulative play-statistics rows with their
// original counts and last-played timestamps in one transaction.  Existing
// rows for the same track IDs are replaced; play_history is untouched.
func (s *Store) RestorePlayStats(entries []PlayStatEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("restore stats begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, e := range entries {
		if e.Track.ID == "" || e.PlayCount <= 0 {
			continue
		}
		var lastNs int64
		if !e.LastPlayedAt.IsZero() {
			lastNs = e.LastPlayedAt.UnixNano()
		}
		if _, err := tx.Exec(
			`INSERT INTO track_stats(track_id, play_count, last_played_at) VALUES (?, ?, ?)
			 ON CONFLICT(track_id) DO UPDATE SET
			     play_count = excluded.play_count,
			     last_played_at = excluded.last_played_at`,
			e.Track.ID, e.PlayCount, lastNs,
		); err != nil {
			return fmt.Errorf("restore stats insert: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// PlayLogRows returns every append-only play-log row newest first.  Tables
// created before the play_log migration is applied simply report nil.
func (s *Store) PlayLogRows() ([]PlayHistoryEntry, error) {
	rows, err := s.db.Query(`SELECT track_id, played_at FROM play_log ORDER BY played_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("play log rows: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []PlayHistoryEntry
	for rows.Next() {
		var e PlayHistoryEntry
		var ns int64
		if err := rows.Scan(&e.TrackID, &ns); err != nil {
			return nil, fmt.Errorf("scan play log: %w", err)
		}
		if ns > 0 {
			e.PlayedAt = time.Unix(0, ns)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
