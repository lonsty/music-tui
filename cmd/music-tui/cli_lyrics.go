package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

// lyricsOffsetAdjustMode enables relative adjustment for the lyrics offset
// write modes: the target offset becomes the track's saved offset (0 when
// absent) plus lyricsOffsetAdjustDelta, clamped to ±30000 ms.
var (
	lyricsOffsetAdjustMode  bool
	lyricsOffsetAdjustDelta int64
)

// setLyricsOffsetAdjust configures the relative-adjust mode used by the
// lyrics offset write commands.
func setLyricsOffsetAdjust(enabled bool, deltaMs int64) {
	lyricsOffsetAdjustMode = enabled
	lyricsOffsetAdjustDelta = deltaMs
}

// clampLyricsOffset restricts ms to ±30000 ms.
func clampLyricsOffset(ms int64) int64 {
	if ms > 30000 {
		return 30000
	}
	if ms < -30000 {
		return -30000
	}
	return ms
}

// lyricsOffsetTarget resolves the offset to store for trackID: in adjust mode
// the saved offset plus the delta, otherwise offsetMs; both clamped.
func lyricsOffsetTarget(st *store.Store, trackID string, offsetMs int64) int64 {
	if !lyricsOffsetAdjustMode {
		return clampLyricsOffset(offsetMs)
	}
	cur := int64(0)
	if raw, err := st.GetSetting(store.KeyLyricsOffsetPrefix + trackID); err == nil {
		if v, perr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); perr == nil {
			cur = v
		}
	}
	return clampLyricsOffset(cur + lyricsOffsetAdjustDelta)
}

// runLyricsOffset sets (or overwrites) the saved lyrics offset for the track
// at path, clamped to ±30000 ms like the TUI's [ / ] keys.
func runLyricsOffset(st *store.Store, path string, offsetMs int64, dryRun bool, stdout, stderr io.Writer) int {
	if !lyricsOffsetAdjustMode {
		offsetMs = clampLyricsOffset(offsetMs)
	}
	clean := filepath.Clean(strings.TrimSpace(path))
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset: %v\n", err)
		return 1
	}
	for i := range tracks {
		if filepath.Clean(tracks[i].Path) != clean {
			continue
		}
		if lyricsOffsetAdjustMode {
			offsetMs = lyricsOffsetTarget(st, tracks[i].ID, 0)
		}
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would set lyrics offset for %s to %+.1fs\n", tracks[i].DisplayTitle(), float64(offsetMs)/1000)
			return 0
		}
		if err := st.SetSetting(store.KeyLyricsOffsetPrefix+tracks[i].ID, strconv.FormatInt(offsetMs, 10)); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Set lyrics offset for %s to %+.1fs\n", tracks[i].DisplayTitle(), float64(offsetMs)/1000)
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "music-tui: no track with path: %s\n", path)
	return 1
}

// applyLyricsOffset saves the clamped (±30000 ms) lyrics offset for every
// track in tracks and prints the one-line summary (or the dry-run preview).
// label is the operation name used in error messages.
func applyLyricsOffset(st *store.Store, tracks []library.Track, offsetMs int64, dryRun bool, label string, stdout, stderr io.Writer) int {
	if lyricsOffsetAdjustMode {
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would adjust lyrics offset for %d tracks by %+.1fs\n", len(tracks), float64(lyricsOffsetAdjustDelta)/1000)
			return 0
		}
		for i := range tracks {
			target := lyricsOffsetTarget(st, tracks[i].ID, 0)
			if err := st.SetSetting(store.KeyLyricsOffsetPrefix+tracks[i].ID, strconv.FormatInt(target, 10)); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: %s: %v\n", label, err)
				return 1
			}
		}
		_, _ = fmt.Fprintf(stdout, "Adjusted lyrics offset for %d tracks by %+.1fs\n", len(tracks), float64(lyricsOffsetAdjustDelta)/1000)
		return 0
	}
	offsetMs = clampLyricsOffset(offsetMs)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would set lyrics offset for %d tracks to %+.1fs\n", len(tracks), float64(offsetMs)/1000)
		return 0
	}
	value := strconv.FormatInt(offsetMs, 10)
	for i := range tracks {
		if err := st.SetSetting(store.KeyLyricsOffsetPrefix+tracks[i].ID, value); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: %s: %v\n", label, err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Set lyrics offset for %d tracks to %+.1fs\n", len(tracks), float64(offsetMs)/1000)
	return 0
}

// runLyricsOffsetSearch matches library tracks with query and saves the
// clamped lyrics offset (±30000 ms) for every match.  With dryRun it only
// prints the summary.
func runLyricsOffsetSearch(st *store.Store, query string, offsetMs int64, dryRun bool, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset search: %v\n", err)
		return 1
	}
	return applyLyricsOffset(st, matched, offsetMs, dryRun, "lyrics offset search", stdout, stderr)
}

// runLyricsOffsetPlaylist sets the clamped lyrics offset for every library
// track of the named playlist (Favorites accepted case-insensitively).
func runLyricsOffsetPlaylist(st *store.Store, name string, offsetMs int64, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset playlist: %v\n", err)
		return 1
	}
	return applyLyricsOffset(st, tracks, offsetMs, dryRun, "lyrics offset playlist", stdout, stderr)
}

// runRemoveLyricsOffsets deletes the stored lyrics_offset.* setting for the
// union of library tracks matching queries and tracks of the named playlists
// (Favorites accepted case-insensitively).  Only tracks that actually have a
// stored offset are counted; other offsets and orphaned keys are untouched.
func runRemoveLyricsOffsets(st *store.Store, playlists, queries []string, dryRun bool, stdout, stderr io.Writer) int {
	ids := make(map[string]struct{})
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove lyrics offsets: %v\n", err)
			return 1
		}
		for i := range matched {
			ids[matched[i].ID] = struct{}{}
		}
	}
	for _, name := range playlists {
		pl, ok := lookupPlaylistForCLI(st, name, stderr)
		if !ok {
			return 1
		}
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove lyrics offsets: %v\n", err)
			return 1
		}
		for i := range tracks {
			ids[tracks[i].ID] = struct{}{}
		}
	}
	offsets, err := st.SettingsWithPrefix(store.KeyLyricsOffsetPrefix)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove lyrics offsets: %v\n", err)
		return 1
	}
	drop := make([]string, 0, len(ids))
	for id := range ids {
		key := store.KeyLyricsOffsetPrefix + id
		if _, ok := offsets[key]; ok {
			drop = append(drop, key)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d lyrics offsets\n", len(drop))
		return 0
	}
	if len(drop) > 0 {
		n, err := st.DeleteSettings(drop...)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove lyrics offsets: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Removed %d lyrics offsets\n", n)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Removed 0 lyrics offsets\n")
	return 0
}

// formatLyricsTimestamp renders a lyric timestamp as MM:SS.CC (centiseconds),
// the standard LRC tag precision.  Negative durations clamp to zero.
func formatLyricsTimestamp(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	cs := int64(d/(10*time.Millisecond)) % 100
	secs := int64(d/time.Second) % 60
	mins := int64(d / time.Minute)
	return fmt.Sprintf("%02d:%02d.%02d", mins, secs, cs)
}

// lyricsExportJSON is the object printed by --lyrics-export-json.
type lyricsExportJSON struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	Artist   string             `json:"artist"`
	Path     string             `json:"path"`
	Synced   bool               `json:"synced"`
	OffsetMs int64              `json:"offset_ms"`
	Lines    []lyricsExportLine `json:"lines"`
}

// lyricsExportLine is one lyric line in --lyrics-export-json.
type lyricsExportLine struct {
	TimeMS int64  `json:"time_ms"`
	Text   string `json:"text"`
}

// loadLocalLyricsForCLI resolves a library track by path and loads its local
// lyrics (files next to the audio file, then embedded USLT) without touching
// the online cache or network.  ok is false when the track is unknown or the
// local lyrics file failed to parse (already reported on stderr).
func loadLocalLyricsForCLI(st *store.Store, path string, stderr io.Writer) (library.Track, []lyrics.Line, bool) {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return library.Track{}, nil, false
	}
	lines, err := (lyrics.LocalLRCProvider{}).Fetch(context.Background(), t)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load lyrics: %v\n", err)
		return library.Track{}, nil, false
	}
	return t, lines, true
}

// lyricsAreSynced reports whether any lyric line carries a positive timestamp
// (the same rule the TUI uses to choose highlighted vs plain rendering).
func lyricsAreSynced(lines []lyrics.Line) bool {
	for i := range lines {
		if lines[i].Time > 0 {
			return true
		}
	}
	return false
}

// runLyricsExport prints the local lyrics for the track at path as text
// ("[MM:SS.CC] text" per synced line, or plain lines) followed by "<N> lines",
// or as a single JSON object when asJSON is set.
func runLyricsExport(st *store.Store, path string, asJSON bool, stdout, stderr io.Writer) int {
	t, lines, ok := loadLocalLyricsForCLI(st, path, stderr)
	if !ok {
		return 1
	}
	synced := lyricsAreSynced(lines)
	offsetMs := savedLyricsOffsetMs(st, t.ID)
	shift := time.Duration(offsetMs) * time.Millisecond
	shiftedMS := func(d time.Duration) int64 {
		ms := (d + shift).Milliseconds()
		if ms < 0 {
			return 0
		}
		return ms
	}
	if asJSON {
		res := lyricsExportJSON{
			ID:       t.ID,
			Title:    t.DisplayTitle(),
			Artist:   cliTrackArtist(&t),
			Path:     t.Path,
			Synced:   synced,
			OffsetMs: offsetMs,
			Lines:    make([]lyricsExportLine, 0, len(lines)),
		}
		for i := range lines {
			res.Lines = append(res.Lines, lyricsExportLine{TimeMS: shiftedMS(lines[i].Time), Text: lines[i].Text})
		}
		data, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export lyrics: %v\n", err)
			return 1
		}
		_, _ = stdout.Write(append(data, '\n'))
		return 0
	}
	for i := range lines {
		if synced {
			d := lines[i].Time + shift
			if d < 0 {
				d = 0
			}
			_, _ = fmt.Fprintf(stdout, "[%s] %s\n", formatLyricsTimestamp(d), lines[i].Text)
		} else {
			_, _ = fmt.Fprintf(stdout, "%s\n", lines[i].Text)
		}
	}
	_, _ = fmt.Fprintf(stdout, "%d lines\n", len(lines))
	return 0
}

// filterSearchHistory decodes the stored search history, keeps entries
// matching every whitespace-separated substring of query, applies the sort
// field ("" keeps the stored newest-first order, "text" sorts
// case-insensitively, "length" by rune count; ties keep the stored order) and
// truncates to limit (limit <= 0 keeps every entry).
func filterSearchHistory(st *store.Store, query, sortBy string, limit int) ([]string, error) {
	raw, err := st.GetSetting(store.KeySearchHistory)
	if err != nil {
		return nil, err
	}
	entries := store.DecodeSearchHistory(raw)
	q := strings.TrimSpace(query)
	if q != "" {
		kept := make([]string, 0, len(entries))
		for _, e := range entries {
			if library.MatchSubstringTerms([]string{e}, q) {
				kept = append(kept, e)
			}
		}
		entries = kept
	}
	switch strings.TrimSpace(sortBy) {
	case "text":
		sort.SliceStable(entries, func(i, j int) bool {
			return strings.ToLower(entries[i]) < strings.ToLower(entries[j])
		})
	case "length":
		sort.SliceStable(entries, func(i, j int) bool {
			return len([]rune(entries[i])) < len([]rune(entries[j]))
		})
	}
	reverseIfSortDesc(entries)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

// runListSearchHistory prints the persisted search history (newest first by
// default) as one query per line followed by "<N> search history entries".
func runListSearchHistory(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := filterSearchHistory(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list search history: %v\n", err)
		return 1
	}
	for _, e := range entries {
		_, _ = fmt.Fprintf(stdout, "%s\n", e)
	}
	_, _ = fmt.Fprintf(stdout, "%d search history entries\n", len(entries))
	return 0
}

// runListSearchHistoryJSON prints the persisted search history as a JSON
// array of strings ([] when empty).
func runListSearchHistoryJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := filterSearchHistory(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list search history: %v\n", err)
		return 1
	}
	if entries == nil {
		entries = []string{}
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list search history: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runRemoveSearchHistory deletes every query whose trimmed text exactly
// matches one of queries from the persisted search history, keeping the
// newest-first order of the remaining entries.  Prints how many entries were
// removed ("Would remove" with dryRun).
func runRemoveSearchHistory(st *store.Store, queries []string, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeySearchHistory)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove search history: %v\n", err)
		return 1
	}
	drop := make(map[string]struct{}, len(queries))
	for _, q := range queries {
		drop[strings.TrimSpace(q)] = struct{}{}
	}
	entries := store.DecodeSearchHistory(raw)
	kept := make([]string, 0, len(entries))
	removed := 0
	for _, e := range entries {
		if _, ok := drop[e]; ok {
			removed++
			continue
		}
		kept = append(kept, e)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d search history entries\n", removed)
		return 0
	}
	if removed > 0 {
		if err := st.SetSetting(store.KeySearchHistory, store.EncodeSearchHistory(kept)); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove search history: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d search history entries\n", removed)
	return 0
}

// savedLyricsOffsetMs returns the saved lyrics offset for trackID in
// milliseconds, clamped to ±30000 like runLyricsOffset; missing or malformed
// values yield 0.
func savedLyricsOffsetMs(st *store.Store, trackID string) int64 {
	if st == nil || trackID == "" {
		return 0
	}
	raw, err := st.GetSetting(store.KeyLyricsOffsetPrefix + trackID)
	if err != nil {
		return 0
	}
	ms, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0
	}
	if ms > 30000 {
		ms = 30000
	} else if ms < -30000 {
		ms = -30000
	}
	return ms
}

// runClearSearchHistory deletes the persisted search query history setting
// (search_history) and prints how many entries it held.  Other settings are
// untouched.
func runClearSearchHistory(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeySearchHistory)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear search history: %v\n", err)
		return 1
	}
	n := len(store.DecodeSearchHistory(raw))
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d search history entries\n", n)
		return 0
	}
	if _, err := st.DeleteSettings(store.KeySearchHistory); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear search history: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d search history entries\n", n)
	return 0
}

// runClearLyricsOffsets deletes every lyrics_offset.* setting and prints how
// many offsets were removed.  Other settings are untouched.
func runClearLyricsOffsets(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		offsets, err := st.SettingsWithPrefix(store.KeyLyricsOffsetPrefix)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics offsets: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d lyrics offsets\n", len(offsets))
		return 0
	}
	n, err := st.ClearSettingsWithPrefix(store.KeyLyricsOffsetPrefix)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics offsets: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d lyrics offsets\n", n)
	return 0
}

// lyricsOffsetEntry is one saved lyrics offset resolved against the library.
// Path is "" for keys whose track ID no longer exists in the library.
type lyricsOffsetEntry struct {
	TrackID  string
	Path     string
	OffsetMs int64
}

// lyricsOffsetEntries reads every lyrics_offset.* setting and resolves it to
// the library path (when present).  Entries are sorted by path ascending with
// orphaned keys (no path) last, ordered by track ID.
func lyricsOffsetEntries(st *store.Store) ([]lyricsOffsetEntry, error) {
	settings, err := st.SettingsWithPrefix(store.KeyLyricsOffsetPrefix)
	if err != nil {
		return nil, err
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	pathByID := make(map[string]string, len(tracks))
	for i := range tracks {
		pathByID[tracks[i].ID] = tracks[i].Path
	}
	out := make([]lyricsOffsetEntry, 0, len(settings))
	for key, raw := range settings {
		id := strings.TrimPrefix(key, store.KeyLyricsOffsetPrefix)
		ms, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		out = append(out, lyricsOffsetEntry{TrackID: id, Path: pathByID[id], OffsetMs: ms})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Path == "") != (b.Path == "") {
			return a.Path != ""
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.TrackID < b.TrackID
	})
	return out, nil
}

// sortLyricsOffsetEntries orders entries by the requested field: "path" (or
// blank) keeps the default path-ascending, orphans-last order; "offset" sorts
// by offset milliseconds ascending with the path/ID order as the tie-break;
// "id" sorts by track ID ascending.
func sortLyricsOffsetEntries(entries []lyricsOffsetEntry, sortBy string) {
	switch strings.TrimSpace(sortBy) {
	case "offset":
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].OffsetMs != entries[j].OffsetMs {
				return entries[i].OffsetMs < entries[j].OffsetMs
			}
			return lyricsOffsetPathLess(entries[i], entries[j])
		})
	case "id":
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].TrackID < entries[j].TrackID
		})
	}
	reverseIfSortDesc(entries)
}

// lyricsOffsetPathLess is the default ordering predicate for two entries:
// entries with a path come first in ascending path order, then orphans by ID.
func lyricsOffsetPathLess(a, b lyricsOffsetEntry) bool {
	if (a.Path == "") != (b.Path == "") {
		return a.Path != ""
	}
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	return a.TrackID < b.TrackID
}

// filterListLyricsOffsets resolves the saved offsets, applies the requested
// sort field and truncates to limit (limit <= 0 keeps every entry).
func filterListLyricsOffsets(st *store.Store, query, sortBy string, limit int) ([]lyricsOffsetEntry, error) {
	entries, err := lyricsOffsetEntries(st)
	if err != nil {
		return nil, err
	}
	entries = filterLyricsOffsetEntries(entries, query)
	sortLyricsOffsetEntries(entries, sortBy)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

// runListLyricsOffsets prints every lyrics offset whose track still exists in
// the library as "path<TAB>ms<TAB>+s.s" lines, followed by "<N> lyrics offsets".
// Orphaned keys are skipped before the limit is applied, so the count always
// reflects the shown rows.
func runListLyricsOffsets(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := lyricsOffsetEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	entries = filterLyricsOffsetEntries(entries, query)
	sortLyricsOffsetEntries(entries, sortBy)
	shown := 0
	for _, e := range entries {
		if e.Path == "" {
			continue
		}
		if limit > 0 && shown >= limit {
			break
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%d\t%+.1fs\n", e.Path, e.OffsetMs, float64(e.OffsetMs)/1000)
		shown++
	}
	_, _ = fmt.Fprintf(stdout, "%d lyrics offsets\n", shown)
	return 0
}

// lyricsOffsetJSON is the per-entry object printed by --list-lyrics-offsets-json.
type lyricsOffsetJSON struct {
	TrackID  string  `json:"track_id"`
	Path     *string `json:"path"`
	OffsetMs int64   `json:"offset_ms"`
}

// runListLyricsOffsetsJSON prints every saved lyrics offset as a JSON array,
// keeping orphaned keys with a null path.
func runListLyricsOffsetsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	entries, err := filterListLyricsOffsets(st, query, sortBy, limit)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	out := make([]lyricsOffsetJSON, 0, len(entries))
	for _, e := range entries {
		item := lyricsOffsetJSON{TrackID: e.TrackID, OffsetMs: e.OffsetMs}
		if e.Path != "" {
			p := e.Path
			item.Path = &p
		}
		out = append(out, item)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runClearLyricsCache deletes every cached online lyrics entry and prints how
// many were removed.  The cache directory follows XDG_CACHE_HOME via
// store.LyricsCacheDir.
func runClearLyricsCache(dryRun bool, stdout, stderr io.Writer) int {
	dir, err := store.LyricsCacheDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
		return 1
	}
	cp := lyrics.NewCachedProvider(nil, dir)
	if dryRun {
		n, err := cp.CountCache()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d lyrics cache entries\n", n)
		return 0
	}
	n, err := cp.ClearCache()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d lyrics cache entries\n", n)
	return 0
}

// runLyricsCacheInfo prints "Lyrics cache: N files, X" for the online lyrics
// cache directory, counting the same cached entries that --clear-lyrics-cache
// removes plus the total size of regular files under the directory.
func runLyricsCacheInfo(_ *store.Store, stdout, stderr io.Writer) int {
	dir, err := store.LyricsCacheDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics cache: %v\n", err)
		return 1
	}
	n, err := lyrics.NewCachedProvider(nil, dir).CountCache()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics cache: %v\n", err)
		return 1
	}
	var size int64
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics cache: %v\n", err)
		return 1
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if info, err := e.Info(); err == nil {
			size += info.Size()
		}
	}
	human := library.FormatFileSize(size)
	if human == "" {
		human = "0 B"
	}
	_, _ = fmt.Fprintf(stdout, "Lyrics cache: %d files, %s\n", n, human)
	return 0
}

// coverCacheFiles lists the regular files directly under the cover cache
// directory.  A missing directory is treated as empty.
