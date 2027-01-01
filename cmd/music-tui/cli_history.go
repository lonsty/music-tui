package main

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
	"github.com/lonsty/music-tui/internal/tui"
)

// runRecordPlays records one play for each library track matching paths or
// queries (deduped, order preserved) at the given Unix-seconds timestamp (0 =
// now).  Unknown paths fail the whole command without writing.  With dryRun
// the counts are printed without writing.
func runRecordPlays(st *store.Store, paths, queries []string, playedAt int64, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: record play: %v\n", err)
		return 1
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	seen := make(map[string]bool)
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]
		if !ok {
			_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", p)
			return 1
		}
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		for i := range matched {
			id := matched[i].ID
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	at := time.Now()
	if playedAt > 0 {
		at = time.Unix(playedAt, 0)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would record %d plays for %d tracks\n", len(ids), len(ids))
		return 0
	}
	for _, id := range ids {
		if err := st.RecordPlayAt(id, at); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: record play: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Recorded %d plays for %d tracks\n", len(ids), len(ids))
	return 0
}

// runClearHistory removes every play-history row and prints how many entries
// were removed.  Cumulative play statistics are untouched.
func runClearHistory(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	n, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear history: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d history entries\n", n)
		return 0
	}
	if err := st.ClearHistory(); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear history: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d history entries\n", n)
	return 0
}

// runClearPlayLog empties the append-only play log used by listening
// statistics; play history and cumulative statistics are left untouched.
func runClearPlayLog(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	n, err := st.PlayLogCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear play log: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d play-log entries\n", n)
		return 0
	}
	cleared, err := st.ClearPlayLog()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear play log: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d play-log entries\n", cleared)
	return 0
}

// trackIDsForPaths maps cleaned library paths to track IDs; unknown paths are
// ignored.
func trackIDsForPaths(tracks []library.Track, paths []string) map[string]struct{} {
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	out := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		if id, ok := idByPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			out[id] = struct{}{}
		}
	}
	return out
}

// trackIDsForQueries unions the library track IDs matching each shared-syntax
// query.
func trackIDsForQueries(st *store.Store, queries []string) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(queries))
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			return nil, err
		}
		for i := range matched {
			out[matched[i].ID] = struct{}{}
		}
	}
	return out, nil
}

// trackIDsForPlaylists resolves each named playlist (Favorites accepted
// case-insensitively) to the IDs of its library tracks, reporting the first
// unknown playlist through stderr.  The returned set is empty when names is
// empty.
func trackIDsForPlaylists(st *store.Store, names []string, stderr io.Writer) (map[string]struct{}, bool) {
	out := make(map[string]struct{})
	for _, name := range names {
		pl, ok := lookupPlaylistForCLI(st, name, stderr)
		if !ok {
			return nil, false
		}
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
			return nil, false
		}
		for i := range tracks {
			out[tracks[i].ID] = struct{}{}
		}
	}
	return out, true
}

// runRemoveHistory drops every play-history entry whose track path matches
// one of paths (cleaned comparison against the library) or whose track
// matches one of queries.  Unknown paths and tracks not in the history are
// skipped silently; cumulative stats are kept.
func runRemoveHistory(st *store.Store, paths, queries, playlists []string, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove history: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	drop := trackIDsForPaths(tracks, paths)
	qIDs, err := trackIDsForQueries(st, queries)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	for id := range qIDs {
		drop[id] = struct{}{}
	}
	pIDs, ok := trackIDsForPlaylists(st, playlists, stderr)
	if !ok {
		return 1
	}
	for id := range pIDs {
		drop[id] = struct{}{}
	}
	matched := make([]string, 0, len(drop))
	for i := range entries {
		if _, ok := drop[entries[i].Track.ID]; ok {
			matched = append(matched, entries[i].Track.ID)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d history entries\n", len(matched))
		return 0
	}
	for _, id := range matched {
		if err := st.RemovePlayHistory(id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove history: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d history entries\n", len(matched))
	return 0
}

// runRemovePlayLog deletes every append-only play-log row of the library
// tracks whose paths are given (cleaned comparison, repeated paths counted
// once).  Unknown paths and tracks without log rows are skipped silently;
// play history and cumulative statistics are left untouched.
func runRemovePlayLog(st *store.Store, paths, queries, playlists []string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove play log: %v\n", err)
		return 1
	}
	seen := trackIDsForPaths(tracks, paths)
	qIDs, err := trackIDsForQueries(st, queries)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	for id := range qIDs {
		seen[id] = struct{}{}
	}
	pIDs, ok := trackIDsForPlaylists(st, playlists, stderr)
	if !ok {
		return 1
	}
	for id := range pIDs {
		seen[id] = struct{}{}
	}
	matched := make([]string, 0, len(seen))
	for i := range tracks {
		if _, ok := seen[tracks[i].ID]; ok {
			matched = append(matched, tracks[i].ID)
		}
	}
	rows, err := st.PlayLogRows()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove play log: %v\n", err)
		return 1
	}
	perTrack := make(map[string]int, len(rows))
	for i := range rows {
		perTrack[rows[i].TrackID]++
	}
	total := 0
	for _, id := range matched {
		total += perTrack[id]
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d play-log entries\n", total)
		return 0
	}
	removed := 0
	for _, id := range matched {
		if perTrack[id] == 0 {
			continue
		}
		n, err := st.RemovePlayLogTrack(id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove play log: %v\n", err)
			return 1
		}
		removed += n
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d play-log entries\n", removed)
	return 0
}

// runRemoveStats drops the cumulative play-statistics rows of every track
// path that matches a library track with recorded plays.  Unknown paths and
// tracks without statistics are skipped silently; play history is kept.
func runRemoveStats(st *store.Store, paths, queries, playlists []string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove stats: %v\n", err)
		return 1
	}
	seen := trackIDsForPaths(tracks, paths)
	qIDs, err := trackIDsForQueries(st, queries)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	for id := range qIDs {
		seen[id] = struct{}{}
	}
	pIDs, ok := trackIDsForPlaylists(st, playlists, stderr)
	if !ok {
		return 1
	}
	for id := range pIDs {
		seen[id] = struct{}{}
	}
	matched := make([]string, 0, len(seen))
	for i := range tracks {
		id := tracks[i].ID
		if _, ok := seen[id]; !ok {
			continue
		}
		stat, err := st.TrackPlayStats(id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove stats: %v\n", err)
			return 1
		}
		if stat.PlayCount > 0 {
			matched = append(matched, id)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d play stats\n", len(matched))
		return 0
	}
	for _, id := range matched {
		if err := st.RemovePlayStats(id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove stats: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d play stats\n", len(matched))
	return 0
}

// runClearStats removes cumulative play statistics and prints how many
// tracks had recorded plays.  Play history is untouched.
func runClearStats(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear stats: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d play stats\n", len(entries))
		return 0
	}
	if err := st.ClearPlayStats(); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear stats: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d play stats\n", len(entries))
	return 0
}

// runLyricsOffset sets (or overwrites) the saved lyrics offset for the track
// at path, clamped to ±30000 ms like the TUI's [ / ] keys.

// validHistorySortField reports whether f is a field --sort-by-field accepts.
func validHistorySortField(f string) bool {
	switch strings.TrimSpace(f) {
	case "title", "artist", "album", "format", "year", "duration", "genre", "rating", "added", "plays", "last_played":
		return true
	}
	return false
}

// compareHistoryTracks compares two tracks by the shared recent / top-played
// overlay sort field, matching the TUI comparators in internal/tui.
func compareHistoryTracks(field string, a, b library.Track) int {
	switch strings.TrimSpace(field) {
	case "title":
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.DisplayTitle())), strings.ToLower(library.SanitizeDisplayText(b.DisplayTitle())))
	case "artist":
		aa, ab := a.Artist, b.Artist
		if aa == "" {
			aa = a.AlbumArtist
		}
		if ab == "" {
			ab = b.AlbumArtist
		}
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(aa)), strings.ToLower(library.SanitizeDisplayText(ab)))
	case "album":
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.Album)), strings.ToLower(library.SanitizeDisplayText(b.Album)))
	case "format":
		return strings.Compare(a.Format(), b.Format())
	case "year":
		ya, yb := strings.TrimSpace(a.Year), strings.TrimSpace(b.Year)
		if ya == yb {
			return 0
		}
		if ya == "" {
			return 1
		}
		if yb == "" {
			return -1
		}
		return strings.Compare(ya, yb)
	case "duration":
		switch {
		case a.Duration < b.Duration:
			return -1
		case a.Duration > b.Duration:
			return 1
		}
	case "genre":
		ga := strings.ToLower(library.SanitizeDisplayText(a.Genre))
		gb := strings.ToLower(library.SanitizeDisplayText(b.Genre))
		switch {
		case ga == gb:
			return 0
		case ga == "":
			return 1
		case gb == "":
			return -1
		}
		return strings.Compare(ga, gb)
	case "rating":
		ra, rb := library.NormalizeRating(a.Rating), library.NormalizeRating(b.Rating)
		switch {
		case ra == rb:
			return 0
		case ra == 0:
			return 1
		case rb == 0:
			return -1
		case ra > rb:
			return -1
		}
		return 1
	case "added":
		ta, tb := a.AddedAt, b.AddedAt
		switch {
		case ta.Equal(tb):
			return 0
		case ta.IsZero():
			return 1
		case tb.IsZero():
			return -1
		case ta.After(tb):
			return -1
		}
		return 1
	case "plays", "last_played":
		pa, pb := cachedPlayCounts[a.ID], cachedPlayCounts[b.ID]
		if strings.TrimSpace(field) == "plays" {
			switch {
			case pa.Plays == pb.Plays:
				return 0
			case pa.Plays == 0:
				return 1
			case pb.Plays == 0:
				return -1
			case pa.Plays > pb.Plays:
				return -1
			}
			return 1
		}
		switch {
		case pa.LastPlayed == pb.LastPlayed:
			return 0
		case pa.LastPlayed == 0:
			return 1
		case pb.LastPlayed == 0:
			return -1
		case pa.LastPlayed > pb.LastPlayed:
			return -1
		}
		return 1
	}
	return 0
}

// reverseRatedEntries reverses only the rated prefix of entries for
// --sort-by-field rating --sort-desc so unrated entries stay last.
func reverseRatedEntries[T any](entries []T, rating func(T) int) {
	end := len(entries)
	for end > 0 && library.NormalizeRating(rating(entries[end-1])) == 0 {
		end--
	}
	for i, j := 0, end-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
}

// sortHistoryEntries stably sorts entries by field in place; an empty field
// leaves the default order untouched.
func sortHistoryEntries(entries []store.RecentEntry, field string) {
	if strings.TrimSpace(field) == "" {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return compareHistoryTracks(field, entries[i].Track, entries[j].Track) < 0
	})
	if sortDesc {
		switch strings.TrimSpace(field) {
		case "rating":
			reverseRatedEntries(entries, func(e store.RecentEntry) int { return e.Track.Rating })
			return
		case "added":
			reversePresentPrefix(entries, func(e store.RecentEntry) bool { return !e.Track.AddedAt.IsZero() })
			return
		case "plays", "last_played":
			f := strings.TrimSpace(field)
			reversePresentPrefix(entries, func(e store.RecentEntry) bool {
				st := cachedPlayCounts[e.Track.ID]
				if f == "plays" {
					return st.Plays > 0
				}
				return st.LastPlayed > 0
			})
			return
		}
	}
	reverseIfSortDesc(entries)
}

// sortTopPlayedEntries stably sorts entries by field in place.
func sortTopPlayedEntries(entries []store.PlayStatEntry, field string) {
	if strings.TrimSpace(field) == "" {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return compareHistoryTracks(field, entries[i].Track, entries[j].Track) < 0
	})
	if sortDesc {
		switch strings.TrimSpace(field) {
		case "rating":
			reverseRatedEntries(entries, func(e store.PlayStatEntry) int { return e.Track.Rating })
			return
		case "added":
			reversePresentPrefix(entries, func(e store.PlayStatEntry) bool { return !e.Track.AddedAt.IsZero() })
			return
		case "plays", "last_played":
			f := strings.TrimSpace(field)
			reversePresentPrefix(entries, func(e store.PlayStatEntry) bool {
				st := cachedPlayCounts[e.Track.ID]
				if f == "plays" {
					return st.Plays > 0
				}
				return st.LastPlayed > 0
			})
			return
		}
	}
	reverseIfSortDesc(entries)
}

// reversePresentPrefix reverses only the leading entries for which present
// reports true, keeping trailing missing/zero entries last (matching the
// library's field-aware descending sort).
func reversePresentPrefix[T any](entries []T, present func(T) bool) {
	end := len(entries)
	for end > 0 && !present(entries[end-1]) {
		end--
	}
	for i, j := 0, end-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
}

// filterRecentEntries keeps the history entries whose track matches query
// using the shared search semantics; a blank query keeps every entry.
func filterRecentEntries(entries []store.RecentEntry, query string) []store.RecentEntry {
	tokens := library.TokenizeSearch(query)
	if len(tokens) == 0 {
		return entries
	}
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	plays := cliSearchPlayCountsFromCache(query)
	out := make([]store.RecentEntry, 0, len(entries))
	for i := range entries {
		if plan.MatchPlays(entries[i].Track, plays[entries[i].Track.ID]) {
			out = append(out, entries[i])
		}
	}
	return out
}

// filterPlayStatEntries keeps the play-stat entries whose track matches query
// using the shared search semantics; a blank query keeps every entry.
func filterPlayStatEntries(entries []store.PlayStatEntry, query string) []store.PlayStatEntry {
	tokens := library.TokenizeSearch(query)
	if len(tokens) == 0 {
		return entries
	}
	plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
	plays := cliSearchPlayCountsFromCache(query)
	out := make([]store.PlayStatEntry, 0, len(entries))
	for i := range entries {
		if plan.MatchPlays(entries[i].Track, plays[entries[i].Track.ID]) {
			out = append(out, entries[i])
		}
	}
	return out
}

// runHistory prints the recently-played history newest first (or exports it
// as M3U with --export-out).  A non-empty query filters entries first and a
// non-empty sortField re-orders them by that shared field.
func runHistory(st *store.Store, outPath, query, sortField string, limit, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := loadHistoryEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	entries = filterRecentEntries(entries, query)
	sortHistoryEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	if outPath != "" {
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
			return 0
		}
		unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "history")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export history: %v\n", err)
			return 1
		}
		printExportResult(stdout, outPath, len(tracks), unchanged)
		return 0
	}
	for i := range entries {
		tr := &entries[i].Track
		played := "-"
		if !entries[i].PlayedAt.IsZero() {
			played = entries[i].PlayedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path, played)
	}
	_, _ = fmt.Fprintf(stdout, "%d history entries\n", len(entries))
	return 0
}

// runTopPlayed prints the most-played tracks ordered by play count (or
// exports them as M3U with --export-out).
func runTopPlayed(st *store.Store, outPath, query, sortField string, limit, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := loadTopPlayedEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	entries = filterPlayStatEntries(entries, query)
	sortTopPlayedEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	if outPath != "" {
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
			return 0
		}
		unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "top played")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export top played: %v\n", err)
			return 1
		}
		printExportResult(stdout, outPath, len(tracks), unchanged)
		return 0
	}
	for i := range entries {
		tr := &entries[i].Track
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%d\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path, entries[i].PlayCount)
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", len(entries))
	return 0
}

// historyJSONEntry is the per-track object printed by --history-json.
type historyJSONEntry struct {
	ID       string  `json:"id"`
	Artist   string  `json:"artist"`
	Title    string  `json:"title"`
	Path     string  `json:"path"`
	Duration int64   `json:"duration_ms"`
	Format   string  `json:"format"`
	Rating   int     `json:"rating"`
	PlayedAt *string `json:"played_at"`
}

// topPlayedJSONEntry is the per-track object printed by --top-played-json.
type topPlayedJSONEntry struct {
	ID           string  `json:"id"`
	Artist       string  `json:"artist"`
	Title        string  `json:"title"`
	Path         string  `json:"path"`
	Duration     int64   `json:"duration_ms"`
	Format       string  `json:"format"`
	Rating       int     `json:"rating"`
	PlayCount    int     `json:"play_count"`
	LastPlayedAt *string `json:"last_played_at"`
}

// jsonTrackFormat returns the track format for JSON output, using "Unknown"
// when the format cannot be determined.

// runHistoryJSON prints the recently played tracks as a JSON array in the
// same newest-first order as --history.  An empty history prints [].
func runHistoryJSON(st *store.Store, query, sortField string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := loadHistoryEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	entries = filterRecentEntries(entries, query)
	sortHistoryEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	out := make([]historyJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, historyJSONEntry{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
			Rating:   store.NormalizeRating(tr.Rating),
			PlayedAt: jsonTimePtr(entries[i].PlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runTopPlayedJSON prints the most-played tracks as a JSON array in the same
// play-count-descending order as --top-played.  No statistics prints [].
func runTopPlayedJSON(st *store.Store, query, sortField string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := loadTopPlayedEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	entries = filterPlayStatEntries(entries, query)
	sortTopPlayedEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	out := make([]topPlayedJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, topPlayedJSONEntry{
			ID:           tr.ID,
			Artist:       cliTrackArtist(tr),
			Title:        tr.DisplayTitle(),
			Path:         tr.Path,
			Duration:     tr.Duration.Milliseconds(),
			Format:       jsonTrackFormat(tr),
			Rating:       store.NormalizeRating(tr.Rating),
			PlayCount:    entries[i].PlayCount,
			LastPlayedAt: jsonTimePtr(entries[i].LastPlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// scrobbleEntries returns the play history ordered oldest-first.
// historyClock returns the current time for the history days window; tests
// override it.
var historyClock = time.Now

// loadHistoryEntries reads the recent-play history, restricted to the last
// days UTC days when days > 0.
func loadHistoryEntries(st *store.Store, days int) ([]store.RecentEntry, error) {
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		return nil, err
	}
	return store.FilterRecentDays(entries, historyClock(), days), nil
}

// loadTopPlayedEntries reads the cumulative play statistics, restricted to
// the last days UTC days by last play time when days > 0.
func loadTopPlayedEntries(st *store.Store, days int) ([]store.PlayStatEntry, error) {
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		return nil, err
	}
	return store.FilterPlayStatDays(entries, historyClock(), days), nil
}

func scrobbleEntries(st *store.Store, days int) ([]store.RecentEntry, error) {
	entries, err := loadHistoryEntries(st, days)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].PlayedAt.Before(entries[j].PlayedAt)
	})
	return entries, nil
}

// runScrobbleExport prints one "artist<TAB>title<TAB>album<TAB>played_at"
// line per history entry ordered oldest-first, followed by "<N> plays".
func runScrobbleExport(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := scrobbleEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	entries = filterRecentEntries(entries, query)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	for i := range entries {
		tr := &entries[i].Track
		played := "-"
		if !entries[i].PlayedAt.IsZero() {
			played = entries[i].PlayedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), library.SanitizeDisplayText(tr.Album), played)
	}
	_, _ = fmt.Fprintf(stdout, "%d plays\n", len(entries))
	return 0
}

// scrobbleJSONEntry is one history entry printed by --scrobble-export-json.
type scrobbleJSONEntry struct {
	Artist   string  `json:"artist"`
	Title    string  `json:"title"`
	Album    string  `json:"album"`
	PlayedAt *string `json:"played_at"`
}

// runScrobbleExportJSON prints the history entries as a JSON array ordered
// oldest-first; empty history prints [].
func runScrobbleExportJSON(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := scrobbleEntries(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	entries = filterRecentEntries(entries, query)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	out := make([]scrobbleJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, scrobbleJSONEntry{
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			PlayedAt: jsonTimePtr(entries[i].PlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// sessionJSONTrack is the resolved last-played track object in --session-json.
type sessionJSONTrack struct {
	ID     string `json:"id"`
	Artist string `json:"artist"`
	Title  string `json:"title"`
	Path   string `json:"path"`
	Rating int    `json:"rating"`
}

// sessionSummary is the resolved playback session printed by --session and
// --session-json.
type sessionSummary struct {
	State            *tui.SessionState
	Track            *library.Track
	WasPlaying       bool
	QueueCount       int
	QueueSkipped     int
	LocalView        string
	Theme            string
	IconSet          string
	Speed            float64
	SeekStep         time.Duration
	VolumeStep       float64
	RecentPlaysLimit int
	LyricsOffsetStep time.Duration
}

// resolveSession loads the saved session state and resolves the last track
// against the current library (nil when absent or removed).
func resolveSession(st *store.Store) (sessionSummary, error) {
	out := sessionSummary{State: loadSession(st)}
	out.QueueCount = len(out.State.QueueIDs)
	out.LocalView = out.State.LocalView
	if out.LocalView == "" {
		out.LocalView = store.ValLocalViewTracks
	}
	if out.State.LastTrackID != "" {
		tracks, err := st.AllTracks()
		if err != nil {
			return out, err
		}
		for i := range tracks {
			if tracks[i].ID == out.State.LastTrackID {
				tr := tracks[i]
				out.Track = &tr
				break
			}
		}
	}
	raw, _ := st.GetSetting(store.KeyWasPlaying)
	out.WasPlaying = raw == store.ValWasPlayingYes
	queued := make(map[string]bool, len(out.State.QueueIDs))
	for _, id := range out.State.QueueIDs {
		queued[id] = true
	}
	if rawSkipped, err := st.GetSetting(store.KeyQueueSkipped); err == nil {
		for _, id := range parseQueueIDs(rawSkipped) {
			if queued[id] {
				out.QueueSkipped++
			}
		}
	}
	out.Theme = store.ValThemeMocha
	if rawTheme, err := st.GetSetting(store.KeyTheme); err == nil && strings.TrimSpace(rawTheme) != "" {
		out.Theme = strings.TrimSpace(rawTheme)
	}
	out.IconSet = store.ValIconSetNerdFont
	if rawIcon, err := st.GetSetting(store.KeyIconSet); err == nil && strings.TrimSpace(rawIcon) != "" {
		out.IconSet = strings.TrimSpace(rawIcon)
	}
	rawSpeed, _ := st.GetSetting(store.KeyPlaybackSpeed)
	out.Speed = tui.EffectivePlaybackSpeed(rawSpeed)
	rawSeek, _ := st.GetSetting(store.KeySeekStep)
	out.SeekStep = tui.EffectiveSeekStep(rawSeek)
	rawVolumeStep, _ := st.GetSetting(store.KeyVolumeStep)
	out.VolumeStep = tui.EffectiveVolumeStep(rawVolumeStep)
	rawRecent, _ := st.GetSetting(store.KeyRecentPlaysLimit)
	out.RecentPlaysLimit = tui.EffectiveRecentPlaysLimit(rawRecent)
	rawOffsetStep, _ := st.GetSetting(store.KeyLyricsOffsetStep)
	out.LyricsOffsetStep = tui.EffectiveLyricsOffsetStep(rawOffsetStep)
	return out, nil
}

// runSessionInfo prints the saved playback session summary.
func runSessionInfo(st *store.Store, stdout, stderr io.Writer) int {
	sum, err := resolveSession(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	trackLine := "-"
	if sum.Track != nil {
		trackLine = fmt.Sprintf("%s - %s (%s)", cliTrackArtist(sum.Track), sum.Track.DisplayTitle(), sum.Track.Path)
	}
	wasPlaying := "no"
	if sum.WasPlaying {
		wasPlaying = "yes"
	}
	volume := "-"
	if sum.State.Volume >= 0 {
		volume = strconv.FormatFloat(sum.State.Volume, 'f', -1, 64)
	}
	chip := sum.State.Chip8Options
	if chip == "" {
		chip = "-"
	}
	_, _ = fmt.Fprintf(stdout, "Last track: %s\n", trackLine)
	_, _ = fmt.Fprintf(stdout, "Position: %s\n", formatTotalDuration(time.Duration(sum.State.LastPositionMs)*time.Millisecond))
	_, _ = fmt.Fprintf(stdout, "Was playing: %s\n", wasPlaying)
	_, _ = fmt.Fprintf(stdout, "Volume: %s\n", volume)
	_, _ = fmt.Fprintf(stdout, "Speed: %.2fx\n", sum.Speed)
	_, _ = fmt.Fprintf(stdout, "Seek step: %ds\n", int(sum.SeekStep/time.Second))
	_, _ = fmt.Fprintf(stdout, "Volume step: %.2f\n", sum.VolumeStep)
	_, _ = fmt.Fprintf(stdout, "Recent plays limit: %d\n", sum.RecentPlaysLimit)
	_, _ = fmt.Fprintf(stdout, "Lyrics offset step: %dms\n", sum.LyricsOffsetStep.Milliseconds())
	_, _ = fmt.Fprintf(stdout, "Play mode: %d\n", sum.State.PlayMode)
	_, _ = fmt.Fprintf(stdout, "Lo-fi: %d\n", sum.State.RetroIdx)
	_, _ = fmt.Fprintf(stdout, "Chip options: %s\n", chip)
	_, _ = fmt.Fprintf(stdout, "Queue: %d tracks\n", sum.QueueCount)
	_, _ = fmt.Fprintf(stdout, "Queue skipped: %d\n", sum.QueueSkipped)
	_, _ = fmt.Fprintf(stdout, "Local view: %s\n", sum.LocalView)
	_, _ = fmt.Fprintf(stdout, "Theme: %s\n", sum.Theme)
	_, _ = fmt.Fprintf(stdout, "Icon set: %s\n", sum.IconSet)
	resumeEntries, _ := st.ListResumePositions()
	_, _ = fmt.Fprintf(stdout, "Resume positions: %d\n", len(resumeEntries))
	return 0
}

// sessionJSON is the JSON shape printed by --session-json.
type sessionJSON struct {
	LastTrackID        string            `json:"last_track_id"`
	LastTrack          *sessionJSONTrack `json:"last_track"`
	PositionMs         int64             `json:"position_ms"`
	WasPlaying         bool              `json:"was_playing"`
	Volume             *float64          `json:"volume"`
	PlayMode           int               `json:"play_mode"`
	RetroIdx           int               `json:"retro_idx"`
	Chip8Options       string            `json:"chip8_options"`
	QueueCount         int               `json:"queue_count"`
	QueueSkipped       int               `json:"queue_skipped"`
	LocalView          string            `json:"local_view"`
	Theme              string            `json:"theme"`
	IconSet            string            `json:"icon_set"`
	ResumePositions    int               `json:"resume_positions"`
	Speed              float64           `json:"speed"`
	SeekStepMs         int64             `json:"seek_step_ms"`
	VolumeStep         float64           `json:"volume_step"`
	RecentPlaysLimit   int               `json:"recent_plays_limit"`
	LyricsOffsetStepMs int64             `json:"lyrics_offset_step_ms"`
}

// runSessionInfoJSON prints the saved playback session as one JSON object.
func runSessionInfoJSON(st *store.Store, stdout, stderr io.Writer) int {
	sum, err := resolveSession(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	res := sessionJSON{
		LastTrackID:        sum.State.LastTrackID,
		PositionMs:         sum.State.LastPositionMs,
		WasPlaying:         sum.WasPlaying,
		PlayMode:           sum.State.PlayMode,
		RetroIdx:           sum.State.RetroIdx,
		Chip8Options:       sum.State.Chip8Options,
		QueueCount:         sum.QueueCount,
		QueueSkipped:       sum.QueueSkipped,
		LocalView:          sum.LocalView,
		Theme:              sum.Theme,
		IconSet:            sum.IconSet,
		Speed:              sum.Speed,
		SeekStepMs:         sum.SeekStep.Milliseconds(),
		VolumeStep:         sum.VolumeStep,
		RecentPlaysLimit:   sum.RecentPlaysLimit,
		LyricsOffsetStepMs: sum.LyricsOffsetStep.Milliseconds(),
	}
	if resumeEntries, err := st.ListResumePositions(); err == nil {
		res.ResumePositions = len(resumeEntries)
	}
	if sum.State.Volume >= 0 {
		v := sum.State.Volume
		res.Volume = &v
	}
	if sum.Track != nil {
		res.LastTrack = &sessionJSONTrack{
			ID:     sum.Track.ID,
			Artist: cliTrackArtist(sum.Track),
			Title:  sum.Track.DisplayTitle(),
			Path:   sum.Track.Path,
			Rating: store.NormalizeRating(sum.Track.Rating),
		}
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// duplicateTrackGroup is one set of tracks sharing DuplicateIdentity, with
// the member tracks kept in library default order.
