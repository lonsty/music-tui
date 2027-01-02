package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// dbCheckResult holds the outcome of --check-db / --check-db-json.
type dbCheckResult struct {
	OK        bool     `json:"ok"`
	Messages  []string `json:"messages"`
	Tracks    int      `json:"tracks"`
	Playlists int      `json:"playlists"`
	History   int      `json:"history"`
	Settings  int      `json:"settings"`
}

// checkDatabase runs PRAGMA integrity_check and gathers the table counters.
func checkDatabase(st *store.Store) (dbCheckResult, error) {
	msgs, err := st.IntegrityCheck()
	if err != nil {
		return dbCheckResult{}, err
	}
	res := dbCheckResult{OK: len(msgs) == 0, Messages: msgs}
	if res.Messages == nil {
		res.Messages = []string{}
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return res, err
	}
	res.Tracks = len(tracks)
	pls, err := st.GetPlaylists()
	if err != nil {
		return res, err
	}
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			res.Playlists++
		}
	}
	if res.History, err = st.HistoryCount(); err != nil {
		return res, err
	}
	settings, err := st.AllSettings()
	if err != nil {
		return res, err
	}
	res.Settings = len(settings)
	return res, nil
}

// runCheckDB prints the integrity check result and summary counts; a corrupt
// database prints "Corrupt: ..." lines and exits 1.
func runCheckDB(st *store.Store, stdout, stderr io.Writer) int {
	res, err := checkDatabase(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	if !res.OK {
		for _, m := range res.Messages {
			_, _ = fmt.Fprintf(stdout, "Corrupt: %s\n", m)
		}
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Database OK\nTracks: %d\nPlaylists: %d\nHistory: %d\nSettings: %d\n", res.Tracks, res.Playlists, res.History, res.Settings)
	return 0
}

// runCheckDBJSON prints the integrity check result as one JSON object; a
// corrupt database still prints the object and exits 1.
func runCheckDBJSON(st *store.Store, stdout, stderr io.Writer) int {
	res, err := checkDatabase(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	if !res.OK {
		return 1
	}
	return 0
}

// pathsInfo holds the resolved application directories printed by --paths.

// duplicateTrackGroup is one set of tracks sharing DuplicateIdentity, with
// the member tracks kept in library default order.
type duplicateTrackGroup struct {
	Artist     string
	Album      string
	Title      string
	BestFormat string
	BestIndex  int // index into Tracks of the highest-quality member
	Tracks     []library.Track
}

// collectDuplicateGroups scans every library track and returns the groups with
// two or more members, sorted by lower-cased artist, album and title.
func collectDuplicateGroups(st *store.Store) ([]duplicateTrackGroup, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	shared := library.DuplicateGroups(tracks)
	dups := make([]duplicateTrackGroup, 0, len(shared))
	for _, g := range shared {
		first := g.Tracks[0]
		best := g.Tracks[g.BestIndex]
		dups = append(dups, duplicateTrackGroup{
			Artist:     library.SanitizeDisplayText(first.DisplayArtist()),
			Album:      library.SanitizeDisplayText(first.Album),
			Title:      first.DisplayTitle(),
			BestFormat: jsonTrackFormat(&best),
			BestIndex:  g.BestIndex,
			Tracks:     g.Tracks,
		})
	}
	return dups, nil
}

// sortDuplicateGroups orders duplicate groups for --duplicate-report sorting:
// identity leaves the default identity order, count sorts by member count
// descending and quality by best-format quality ascending; ties keep the
// identity order.
func sortDuplicateGroups(groups []duplicateTrackGroup, field string) []duplicateTrackGroup {
	defer func() { reverseIfSortDesc(groups) }()
	switch strings.TrimSpace(field) {
	case "count":
		sort.SliceStable(groups, func(i, j int) bool {
			return len(groups[i].Tracks) > len(groups[j].Tracks)
		})
	case "quality":
		sort.SliceStable(groups, func(i, j int) bool {
			return library.QualityOf(groups[i].BestFormat) < library.QualityOf(groups[j].BestFormat)
		})
	}
	return groups
}

// filterDuplicateGroups keeps the groups with at least one member matching
// the shared search query; a blank query keeps every group.
func filterDuplicateGroups(groups []duplicateTrackGroup, query string) []duplicateTrackGroup {
	if strings.TrimSpace(query) == "" {
		return groups
	}
	out := make([]duplicateTrackGroup, 0, len(groups))
	for i := range groups {
		if len(filterTracksByQuery(groups[i].Tracks, query)) > 0 {
			out = append(out, groups[i])
		}
	}
	return out
}

// applyLimitGroups keeps the first limit groups; a non-positive limit keeps
// all of them.
func applyLimitGroups(groups []duplicateTrackGroup, limit int) []duplicateTrackGroup {
	if limit > 0 && limit < len(groups) {
		return groups[:limit]
	}
	return groups
}

// collectMissingFiles returns the library tracks whose file path does not
// exist on disk, in library order.  A stat error other than NotExist also
// counts as missing (the file cannot be played).
func collectMissingFiles(st *store.Store) ([]library.Track, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	missing := make([]library.Track, 0)
	for i := range tracks {
		p := strings.TrimSpace(tracks[i].Path)
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			missing = append(missing, tracks[i])
		}
	}
	return missing, nil
}

// runMissingFiles prints one "<artist>\t<title>\t<path>" line per missing
// file followed by "<N> missing files".  Read-only.
func runMissingFiles(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	missing, err := collectMissingFiles(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	missing = filterTracksByQuery(missing, query)
	sortTracksByField(missing, sortBy)
	missing = applyLimit(missing, limit)
	for i := range missing {
		tr := &missing[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
	}
	_, _ = fmt.Fprintf(stdout, "%d missing files\n", len(missing))
	return 0
}

// runMissingFilesExport writes the filtered, sorted and limited missing-file
// tracks to outPath as M3U (or CSV with csv). With dryRun it only prints the
// preview line.
func runMissingFilesExport(st *store.Store, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	missing, err := collectMissingFiles(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	missing = filterTracksByQuery(missing, query)
	sortTracksByField(missing, sortBy)
	missing = applyLimit(missing, limit)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(missing), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, missing, absolute, csv, "missing files")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export missing files: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(missing), unchanged)
	return 0
}

// missingFileJSON is the per-track object printed by --missing-files-json.
type missingFileJSON struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Format   string `json:"format"`
	Duration int64  `json:"duration_ms"`
	Rating   int    `json:"rating"`
}

// runMissingFilesJSON prints the missing files as a JSON array ([] when none).
func runMissingFilesJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	missing, err := collectMissingFiles(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	missing = filterTracksByQuery(missing, query)
	sortTracksByField(missing, sortBy)
	missing = applyLimit(missing, limit)
	out := make([]missingFileJSON, 0, len(missing))
	for i := range missing {
		tr := &missing[i]
		out = append(out, missingFileJSON{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			Path:     tr.Path,
			Format:   jsonTrackFormat(tr),
			Duration: tr.Duration.Milliseconds(),
			Rating:   store.NormalizeRating(tr.Rating),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runPruneMissing removes library tracks whose file is missing on disk (or
// whose path is empty), mirroring the sync prune: playlist references, play
// history, play stats and lyrics offsets for removed tracks are cleaned up.
// With dryRun it only prints how many tracks would be removed.
func runPruneMissing(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune missing: %v\n", err)
		return 1
	}
	existing := make(map[string]struct{}, len(tracks))
	missing := 0
	for i := range tracks {
		p := strings.TrimSpace(tracks[i].Path)
		if p == "" {
			missing++
			continue
		}
		if _, statErr := os.Stat(p); statErr != nil {
			missing++
			continue
		}
		existing[tracks[i].Path] = struct{}{}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks\n", missing)
		return 0
	}
	removed, err := st.PruneMissing(existing)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune missing: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks\n", removed)
	return 0
}

// pruneDuplicateIDs returns the IDs of the non-best copies of every group in
// groups, skipping the best member (BestIndex) of each group.  The result is
// de-duplicated and keeps group and member order.
func pruneDuplicateIDs(groups []duplicateTrackGroup) []string {
	seen := make(map[string]struct{})
	var ids []string
	for i := range groups {
		g := &groups[i]
		if len(g.Tracks) < 2 {
			continue
		}
		for j := range g.Tracks {
			if j == g.BestIndex {
				continue
			}
			id := g.Tracks[j].ID
			if id == "" {
				continue
			}
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

// pruneQueuedIDs returns ids with every ID in drop removed, preserving order,
// and reports how many entries were removed.
func pruneQueuedIDs(ids []string, drop map[string]struct{}) ([]string, int) {
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, gone := drop[id]; gone {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	return kept, removed
}

// pruneQueueSkippedRaw removes every ID in drop from the JSON array stored in
// the queue_skipped setting, preserving the remaining order.  It returns the
// new encoded value ("" when no markers remain) and whether it changed.
func pruneQueueSkippedRaw(raw string, drop map[string]struct{}) (string, bool) {
	if raw == "" || len(drop) == 0 {
		return raw, false
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return raw, false
	}
	kept := make([]string, 0, len(ids))
	changed := false
	for _, id := range ids {
		if _, gone := drop[id]; gone {
			changed = true
			continue
		}
		kept = append(kept, id)
	}
	if !changed {
		return raw, false
	}
	if len(kept) == 0 {
		return "", true
	}
	b, err := json.Marshal(kept)
	if err != nil {
		return raw, false
	}
	return string(b), true
}

// runPruneDuplicates removes the non-best copies of every displayed duplicate
// group (honouring query, sort-by and limit like --duplicate-report), deleting
// the track rows with their playlist, history, stats, play-log, resume and
// lyrics-offset references, then dropping the removed IDs from the persisted
// play queue and skip markers.  With dryRun it only prints how many copies
// would be removed.
func runPruneDuplicates(st *store.Store, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune duplicates: %v\n", err)
		return 1
	}
	groups = filterDuplicateGroups(groups, query)
	groups = sortDuplicateGroups(groups, sortBy)
	groups = applyLimitGroups(groups, limit)
	ids := pruneDuplicateIDs(groups)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d duplicate tracks\n", len(ids))
		return 0
	}
	if len(ids) == 0 {
		_, _ = fmt.Fprintf(stdout, "Removed 0 duplicate tracks\n")
		return 0
	}
	drop := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		drop[id] = struct{}{}
	}
	removed, err := st.DeleteTracksByID(ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune duplicates: %v\n", err)
		return 1
	}
	if raw, err := st.GetSetting(store.KeyQueueIDs); err == nil {
		if kept, n := pruneQueuedIDs(parseQueueIDs(raw), drop); n > 0 {
			if err := saveQueueIDs(st, kept); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
				return 1
			}
		}
	}
	if raw, err := st.GetSetting(store.KeyQueueSkipped); err == nil {
		if next, changed := pruneQueueSkippedRaw(raw, drop); changed {
			if err := st.SetSetting(store.KeyQueueSkipped, next); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
				return 1
			}
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d duplicate tracks\n", removed)
	return 0
}

// runDuplicateReportM3U writes the best-format member of every duplicate
// group (after query and limit) as an M3U file at outPath.  With dryRun it
// prints the preview line and writes nothing.
func runDuplicateReportM3U(st *store.Store, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	groups = filterDuplicateGroups(groups, query)
	groups = sortDuplicateGroups(groups, sortBy)
	groups = applyLimitGroups(groups, limit)
	best := make([]library.Track, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		if g.BestIndex < 0 || g.BestIndex >= len(g.Tracks) {
			continue
		}
		best = append(best, g.Tracks[g.BestIndex])
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(best), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, best, absolute, csv, "duplicate report")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export duplicate report: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(best), unchanged)
	return 0
}

// runDuplicateReportM3UAll writes every member of every displayed duplicate
// group (honouring query and limit) to outPath as M3U or CSV, preserving
// display order and each group's member order.
func runDuplicateReportM3UAll(st *store.Store, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	groups = filterDuplicateGroups(groups, query)
	groups = sortDuplicateGroups(groups, sortBy)
	groups = applyLimitGroups(groups, limit)
	all := make([]library.Track, 0, len(groups)*2)
	for i := range groups {
		all = append(all, groups[i].Tracks...)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(all), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, all, absolute, csv, "duplicate report all")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export duplicate report: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(all), unchanged)
	return 0
}

// runDuplicateReport prints one "<artist>\t<album>\t<title>\t<count>\t<best format>"
// line per duplicate group followed by "<N> duplicate groups".
func runDuplicateReport(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	groups = filterDuplicateGroups(groups, query)
	groups = sortDuplicateGroups(groups, sortBy)
	groups = applyLimitGroups(groups, limit)
	for i := range groups {
		g := &groups[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%d\t%s\n", g.Artist, g.Album, g.Title, len(g.Tracks), g.BestFormat)
	}
	_, _ = fmt.Fprintf(stdout, "%d duplicate groups\n", len(groups))
	return 0
}

// duplicateReportJSONTrack is one member of a duplicate group in JSON output.
type duplicateReportJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Format   string `json:"format"`
	Duration int64  `json:"duration_ms"`
	Size     int64  `json:"size_bytes"`
	Rating   int    `json:"rating"`
}

// duplicateReportJSONGroup is one duplicate group in JSON output.
type duplicateReportJSONGroup struct {
	Artist     string                     `json:"artist"`
	Album      string                     `json:"album"`
	Title      string                     `json:"title"`
	BestFormat string                     `json:"best_format"`
	Tracks     []duplicateReportJSONTrack `json:"tracks"`
}

// runDuplicateReportJSON prints the duplicate groups as a JSON array.
func runDuplicateReportJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	groups = filterDuplicateGroups(groups, query)
	groups = sortDuplicateGroups(groups, sortBy)
	groups = applyLimitGroups(groups, limit)
	out := make([]duplicateReportJSONGroup, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		item := duplicateReportJSONGroup{
			Artist:     g.Artist,
			Album:      g.Album,
			Title:      g.Title,
			BestFormat: g.BestFormat,
			Tracks:     make([]duplicateReportJSONTrack, 0, len(g.Tracks)),
		}
		for j := range g.Tracks {
			tr := &g.Tracks[j]
			item.Tracks = append(item.Tracks, duplicateReportJSONTrack{
				ID:       tr.ID,
				Artist:   cliTrackArtist(tr),
				Title:    tr.DisplayTitle(),
				Album:    library.SanitizeDisplayText(tr.Album),
				Path:     tr.Path,
				Format:   jsonTrackFormat(tr),
				Duration: tr.Duration.Milliseconds(),
				Size:     tr.Size,
				Rating:   store.NormalizeRating(tr.Rating),
			})
		}
		out = append(out, item)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runStats prints library statistics and returns the exit code.
func runStats(st *store.Store, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	var total time.Duration
	formats := map[string]int{}
	for i := range tracks {
		total += tracks[i].Duration
		f := tracks[i].Format()
		if f == "" {
			f = "Unknown"
		}
		formats[f]++
	}
	names := make([]string, 0, len(formats))
	for name := range formats {
		names = append(names, name)
	}
	sort.Strings(names)
	formatLine := "-"
	if len(names) > 0 {
		parts := make([]string, len(names))
		for i, name := range names {
			parts[i] = fmt.Sprintf("%s %d", name, formats[name])
		}
		formatLine = strings.Join(parts, ", ")
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	playlists := 0
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			playlists++
		}
	}
	history, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	favorites, err := st.PlaylistTrackCount(store.FavoritesPlaylistID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	playLog, err := st.PlayLogCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	var totalSize int64
	for i := range tracks {
		totalSize += tracks[i].Size
	}
	dist, rated := ratingDistribution(tracks)
	_, completion := listenedCompletion(tracks, st)
	resumeCount, _ := st.ListResumePositions()
	_, _ = fmt.Fprintf(stdout, "Tracks: %d\n", len(tracks))
	_, _ = fmt.Fprintf(stdout, "Total size: %s\n", library.FormatFileSize(totalSize))
	_, _ = fmt.Fprintf(stdout, "Total duration: %s\n", formatTotalDuration(total))
	_, _ = fmt.Fprintf(stdout, "Completion: %.1f%%\n", completion)
	_, _ = fmt.Fprintf(stdout, "Formats: %s\n", formatLine)
	_, _ = fmt.Fprintf(stdout, "Playlists: %d\n", playlists)
	_, _ = fmt.Fprintf(stdout, "Play history entries: %d\n", history)
	_, _ = fmt.Fprintf(stdout, "Favorites: %d\n", favorites)
	_, _ = fmt.Fprintf(stdout, "Play log entries: %d\n", playLog)
	_, _ = fmt.Fprintf(stdout, "Rated: %d/%d\n", rated, len(tracks))
	_, _ = fmt.Fprintf(stdout, "Rating distribution: 5★ %d, 4★ %d, 3★ %d, 2★ %d, 1★ %d, 0★ %d\n",
		dist[5], dist[4], dist[3], dist[2], dist[1], dist[0])
	_, _ = fmt.Fprintf(stdout, "Resume positions: %d\n", len(resumeCount))
	return 0
}

// listenedCompletion returns the total duration of tracks played at least
// once and the percentage (one decimal) of the library's total duration it
// covers.  An empty library or zero total duration yields 0%.
func listenedCompletion(tracks []library.Track, st *store.Store) (time.Duration, float64) {
	var total, listened time.Duration
	for i := range tracks {
		if tracks[i].Duration > 0 {
			total += tracks[i].Duration
		}
	}
	if total <= 0 {
		return 0, 0
	}
	counts, err := st.TrackPlayCounts()
	if err != nil {
		return 0, 0
	}
	for i := range tracks {
		if counts[tracks[i].ID] > 0 && tracks[i].Duration > 0 {
			listened += tracks[i].Duration
		}
	}
	pct := float64(listened) / float64(total) * 100
	pct = math.Round(pct*10) / 10
	if pct > 100 {
		pct = 100
	}
	return listened, pct
}

// ratingDistribution counts library tracks per star rating bucket (0..5,
// out-of-range ratings clamped) and how many tracks are rated above 0.
func ratingDistribution(tracks []library.Track) ([library.MaxRating + 1]int, int) {
	var dist [library.MaxRating + 1]int
	rated := 0
	for i := range tracks {
		r := store.NormalizeRating(tracks[i].Rating)
		dist[r]++
		if r > 0 {
			rated++
		}
	}
	return dist, rated
}

// statsJSONResult is the machine-readable shape printed by --stats-json.
type statsJSONResult struct {
	Tracks             int            `json:"tracks"`
	TotalDurationMs    int64          `json:"total_duration_ms"`
	TotalSizeBytes     int64          `json:"total_size_bytes"`
	Formats            map[string]int `json:"formats"`
	Playlists          int            `json:"playlists"`
	HistoryEntries     int            `json:"history_entries"`
	Favorites          int            `json:"favorites"`
	PlayLogEntries     int            `json:"play_log_entries"`
	Rated              int            `json:"rated"`
	RatingDistribution map[string]int `json:"rating_distribution"`
	ListenedDurationMs int64          `json:"listened_duration_ms"`
	CompletionPercent  float64        `json:"completion_percent"`
	ResumePositions    int            `json:"resume_positions"`
}

// runStatsJSON prints library statistics as a single JSON object.
func runStatsJSON(st *store.Store, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res := statsJSONResult{Tracks: len(tracks), Formats: map[string]int{}}
	var total time.Duration
	for i := range tracks {
		total += tracks[i].Duration
		res.TotalSizeBytes += tracks[i].Size
		f := tracks[i].Format()
		if f == "" {
			f = "Unknown"
		}
		res.Formats[f]++
	}
	res.TotalDurationMs = total.Milliseconds()
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			res.Playlists++
		}
	}
	history, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res.HistoryEntries = history
	favorites, err := st.PlaylistTrackCount(store.FavoritesPlaylistID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res.Favorites = favorites
	playLog, err := st.PlayLogCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res.PlayLogEntries = playLog
	dist, rated := ratingDistribution(tracks)
	res.Rated = rated
	res.RatingDistribution = make(map[string]int, len(dist))
	for r := library.MaxRating; r >= 0; r-- {
		res.RatingDistribution[strconv.Itoa(r)] = dist[r]
	}
	listened, completion := listenedCompletion(tracks, st)
	res.ListenedDurationMs = listened.Milliseconds()
	res.CompletionPercent = completion
	resumeEntries, _ := st.ListResumePositions()
	res.ResumePositions = len(resumeEntries)
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runExportQueue writes the persisted play queue as an extended M3U file in
// queue order (missing tracks skipped) and prints a one-line summary.

// listeningStatsResult aliases the store type so the CLI output and tests
// share one definition with the TUI overlay.
type listeningStatsResult = store.ListeningStats

// cliListeningStatsTopLimit returns the effective listening-stats ranking cap:
// an explicit override (>0) wins, otherwise the persisted
// listening_stats_top_limit setting (default 5).
func cliListeningStatsTopLimit(st *store.Store, override int) int {
	if override > 0 {
		return store.ParseListeningStatsTopLimit(strconv.Itoa(override))
	}
	raw, _ := st.GetSetting(store.KeyListeningStatsTopLimit)
	return store.ParseListeningStatsTopLimit(raw)
}

// computeListeningStatsTop delegates to Store's aggregation (UTC day buckets,
// newest first, top-N tracks/artists/albums/genres with an optional query,
// day limit and top override; topOverride <= 0 uses the persisted setting).
func computeListeningStatsTop(st *store.Store, query string, limit, days, topOverride int) (listeningStatsResult, error) {
	top := cliListeningStatsTopLimit(st, topOverride)
	if days <= 0 {
		rows, err := st.PlayLogRows()
		if err != nil {
			return listeningStatsResult{}, err
		}
		tracks, err := st.AllTracks()
		if err != nil {
			return listeningStatsResult{}, err
		}
		var plays map[string]int
		if library.QueryHasPlayCount(query) {
			if counts, cerr := st.TrackPlayCounts(); cerr == nil {
				plays = counts
			}
		}
		return store.AggregateListeningStatsWithPlaysTop(rows, tracks, query, limit, top, plays), nil
	}
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		return listeningStatsResult{}, err
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return listeningStatsResult{}, err
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		return listeningStatsResult{}, err
	}
	return store.AggregateListeningStatsWithPlaysTop(rows, tracks, query, limit, top, plays), nil
}

// loadListeningStatsRows reads the play log, restricted to the last days UTC
// days when days > 0.
func loadListeningStatsRows(st *store.Store, days int) ([]store.PlayHistoryEntry, error) {
	rows, err := st.PlayLogRows()
	if err != nil {
		return nil, err
	}
	return store.FilterPlayLogDays(rows, listeningStatsClock(), days), nil
}

// listeningStatsClock returns the current time for the days window; tests
// override it.
var listeningStatsClock = time.Now

// runListeningStatsExport writes the listened tracks (restricted to query)
// as an M3U file at outPath: played tracks still present in the library in
// play-count order (plays desc, title asc, ID asc).  With dryRun it prints
// the preview line and writes nothing.
func runListeningStatsExport(st *store.Store, outPath, query string, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	listened := store.ListeningStatsTracksWithPlays(rows, tracks, query, plays)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(listened), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, listened, absolute, csv, "listening stats")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export listening stats: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(listened), unchanged)
	return 0
}

// runListeningStatsExportArtists writes the played tracks of the top ranked
// artists (restricted to query and days) as an M3U or CSV file at outPath in
// artist-ranking order, tie-breaking by plays desc, title asc, ID asc.
func runListeningStatsExportArtists(st *store.Store, outPath, query string, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	return runListeningStatsExportArtistsTop(st, outPath, query, days, 0, absolute, csv, dryRun, stdout, stderr)
}

func runListeningStatsExportArtistsTop(st *store.Store, outPath, query string, days, topOverride int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats artists: %v\n", err)
		return 1
	}
	artists := store.ListeningStatsArtistTracksWithPlaysTop(rows, tracks, query, cliListeningStatsTopLimit(st, topOverride), plays)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(artists), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, artists, absolute, csv, "listening stats artists")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export listening stats artists: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(artists), unchanged)
	return 0
}

// runListeningStatsExportAlbums writes the played tracks of the top ranked
// albums (restricted to query and days) as an M3U or CSV file at outPath in
// album-ranking order, tie-breaking by plays desc, title asc, ID asc.
func runListeningStatsExportAlbums(st *store.Store, outPath, query string, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	return runListeningStatsExportAlbumsTop(st, outPath, query, days, 0, absolute, csv, dryRun, stdout, stderr)
}

func runListeningStatsExportAlbumsTop(st *store.Store, outPath, query string, days, topOverride int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats albums: %v\n", err)
		return 1
	}
	albums := store.ListeningStatsAlbumTracksWithPlaysTop(rows, tracks, query, cliListeningStatsTopLimit(st, topOverride), plays)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(albums), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, albums, absolute, csv, "listening stats albums")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export listening stats albums: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(albums), unchanged)
	return 0
}

// runListeningStatsExportGenres writes the played tracks of the top ranked
// genres (restricted to query and days) as an M3U or CSV file at outPath in
// genre-ranking order, tie-breaking by plays desc, title asc, ID asc.
func runListeningStatsExportGenres(st *store.Store, outPath, query string, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	return runListeningStatsExportGenresTop(st, outPath, query, days, 0, absolute, csv, dryRun, stdout, stderr)
}

func runListeningStatsExportGenresTop(st *store.Store, outPath, query string, days, topOverride int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats genres: %v\n", err)
		return 1
	}
	genres := store.ListeningStatsGenreTracksWithPlaysTop(rows, tracks, query, cliListeningStatsTopLimit(st, topOverride), plays)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(genres), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, genres, absolute, csv, "listening stats genres")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export listening stats genres: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(genres), unchanged)
	return 0
}

// playLogEntries loads the play-log rows joined with library tracks,
// restricted to the days window and the query filter, then truncated to
// limit rows.  Rows keep newest-first order.
func playLogEntries(st *store.Store, query string, limit, days int) ([]store.PlayLogTrackEntry, error) {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		return nil, err
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	entries := store.PlayLogTrackEntries(rows, tracks)
	if strings.TrimSpace(query) != "" {
		matched := make(map[string]bool)
		for _, tr := range filterTracksByQuery(tracks, query) {
			matched[tr.ID] = true
		}
		out := entries[:0]
		for _, e := range entries {
			if matched[e.TrackID] {
				out = append(out, e)
			}
		}
		entries = out
	}
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries, nil
}

// runPlayLogExport writes the tracks listed by --play-log (newest first,
// honouring --days, --query and --limit, repetitions kept) as an M3U file.
func runPlayLogExport(st *store.Store, outPath, query string, limit, days int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := playLogEntries(st, query, limit, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: play log: %v\n", err)
		return 1
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "play log")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export play log: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(tracks), unchanged)
	return 0
}

// playLogJSONEntry is one play-log row printed by --play-log-json.
type playLogJSONEntry struct {
	TrackID  string  `json:"track_id"`
	Artist   string  `json:"artist"`
	Title    string  `json:"title"`
	Album    string  `json:"album"`
	Path     string  `json:"path"`
	Duration int64   `json:"duration_ms"`
	Format   string  `json:"format"`
	Rating   int     `json:"rating"`
	PlayedAt *string `json:"played_at"`
}

// runPlayLog prints every play-log row as
// "<played_at>\t<artist>\t<title>\t<album>" lines followed by "<N> plays".
func runPlayLog(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := playLogEntries(st, query, limit, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: play log: %v\n", err)
		return 1
	}
	for i := range entries {
		tr := &entries[i].Track
		played := "-"
		if !entries[i].PlayedAt.IsZero() {
			played = entries[i].PlayedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", played, cliTrackArtist(tr), tr.DisplayTitle(), library.SanitizeDisplayText(tr.Album))
	}
	_, _ = fmt.Fprintf(stdout, "%d plays\n", len(entries))
	return 0
}

// runPlayLogJSON prints every play-log row as a JSON array (newest first).
func runPlayLogJSON(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	entries, err := playLogEntries(st, query, limit, days)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: play log: %v\n", err)
		return 1
	}
	out := make([]playLogJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, playLogJSONEntry{
			TrackID:  entries[i].TrackID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
			Rating:   store.NormalizeRating(tr.Rating),
			PlayedAt: jsonTimePtr(entries[i].PlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: play log: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runListeningStats prints the aggregated listening statistics as text.
func runListeningStats(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	return runListeningStatsTop(st, query, limit, days, 0, stdout, stderr)
}

func runListeningStatsTop(st *store.Store, query string, limit, days, topOverride int, stdout, stderr io.Writer) int {
	res, err := computeListeningStatsTop(st, query, limit, days, topOverride)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	busiest := "-"
	if res.BusiestDay != nil {
		busiest = *res.BusiestDay
	}
	_, _ = fmt.Fprintf(stdout, "Total plays: %d\n", res.TotalPlays)
	_, _ = fmt.Fprintf(stdout, "Total listening time: %s\n", formatTotalDuration(time.Duration(res.TotalDurationMs)*time.Millisecond))
	_, _ = fmt.Fprintf(stdout, "Tracks listened: %d\n", listenedTrackCount(st, query, days))
	_, _ = fmt.Fprintf(stdout, "Busiest day: %s\n", busiest)
	_, _ = fmt.Fprintf(stdout, "Current streak: %s\n", store.ListenStreakLabel(res.CurrentStreak))
	_, _ = fmt.Fprintf(stdout, "Longest streak: %s\n", store.ListenStreakLabel(res.LongestStreak))
	for _, d := range res.Days {
		_, _ = fmt.Fprintf(stdout, "%s\t%d\t%s\n", d.Date, d.Plays, formatTotalDuration(time.Duration(d.DurationMs)*time.Millisecond))
	}
	for _, w := range res.Weekdays {
		if w.Plays == 0 {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "Weekday: %s\t%d\t%s\n", w.Weekday, w.Plays, formatTotalDuration(time.Duration(w.DurationMs)*time.Millisecond))
	}
	for _, h := range res.Hours {
		if h.Plays == 0 {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "Hour: %s\t%d\t%s\n", h.Hour, h.Plays, formatTotalDuration(time.Duration(h.DurationMs)*time.Millisecond))
	}
	for _, t := range res.TopTracks {
		_, _ = fmt.Fprintf(stdout, "Top: %s\t%s\t%d\n", t.Artist, t.Title, t.Plays)
	}
	for _, a := range res.TopArtists {
		_, _ = fmt.Fprintf(stdout, "Top artist: %s\t%d\n", a.Artist, a.Plays)
	}
	for _, a := range res.TopAlbums {
		_, _ = fmt.Fprintf(stdout, "Top album: %s\t%s\t%d\n", a.Album, a.Artist, a.Plays)
	}
	for _, g := range res.TopGenres {
		_, _ = fmt.Fprintf(stdout, "Top genre: %s\t%d\n", g.Genre, g.Plays)
	}
	return 0
}

// runListeningStatsJSON prints the aggregated listening statistics as JSON.
func runListeningStatsJSON(st *store.Store, query string, limit, days int, stdout, stderr io.Writer) int {
	return runListeningStatsJSONTop(st, query, limit, days, 0, stdout, stderr)
}

func runListeningStatsJSONTop(st *store.Store, query string, limit, days, topOverride int, stdout, stderr io.Writer) int {
	res, err := computeListeningStatsTop(st, query, limit, days, topOverride)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	out := listeningStatsJSONOut{
		ListeningStats: res,
		TracksListened: listenedTrackCount(st, query, days),
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: listening stats: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// listeningStatsJSONOut is the JSON shape printed by --listening-stats-json:
// the shared listening-stats payload plus the distinct-track count.
type listeningStatsJSONOut struct {
	store.ListeningStats
	TracksListened int `json:"tracks_listened"`
}

// listenedTrackCount returns the number of distinct library tracks that
// appear in the play log under query and the days window.
func listenedTrackCount(st *store.Store, query string, days int) int {
	rows, err := loadListeningStatsRows(st, days)
	if err != nil {
		return 0
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return 0
	}
	plays, err := cliSearchPlayCounts(st, query)
	if err != nil {
		return 0
	}
	return len(store.ListeningStatsTracksWithPlays(rows, tracks, query, plays))
}

// dbOrphansResult is the JSON shape printed by --db-orphans-json.
type dbOrphansResult struct {
	PlaylistTracks int `json:"playlist_tracks"`
	PlayHistory    int `json:"play_history"`
	TrackStats     int `json:"track_stats"`
	PlayLog        int `json:"play_log"`
	LyricsOffsets  int `json:"lyrics_offsets"`
	Total          int `json:"total"`
}

func orphanReportToJSON(r store.OrphanReport) dbOrphansResult {
	return dbOrphansResult{
		PlaylistTracks: r.PlaylistTracks,
		PlayHistory:    r.PlayHistory,
		TrackStats:     r.TrackStats,
		PlayLog:        r.PlayLog,
		LyricsOffsets:  r.LyricsOffsets,
		Total:          r.Total(),
	}
}

// runDBOrphans prints the orphan row counts (text or JSON).  Read-only.
func runDBOrphans(st *store.Store, asJSON bool, stdout, stderr io.Writer) int {
	rep, err := st.OrphanCounts()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: db orphans: %v\n", err)
		return 1
	}
	if asJSON {
		data, err := json.MarshalIndent(orphanReportToJSON(rep), "", "  ")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: db orphans: %v\n", err)
			return 1
		}
		_, _ = stdout.Write(append(data, '\n'))
		return 0
	}
	if rep.Total() == 0 {
		_, _ = fmt.Fprintln(stdout, "No orphan rows")
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Playlist tracks: %d\nHistory: %d\nPlay stats: %d\nPlay log: %d\nLyrics offsets: %d\n%d orphan rows\n",
		rep.PlaylistTracks, rep.PlayHistory, rep.TrackStats, rep.PlayLog, rep.LyricsOffsets, rep.Total())
	return 0
}

// runPruneOrphans deletes every orphan row (or previews the count with
// dryRun).
func runPruneOrphans(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		rep, err := st.OrphanCounts()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: prune orphans: %v\n", err)
			return 1
		}
		if rep.Total() == 0 {
			_, _ = fmt.Fprintln(stdout, "No orphan rows")
			return 0
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d orphan rows\n", rep.Total())
		return 0
	}
	rep, err := st.OrphanCounts()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune orphans: %v\n", err)
		return 1
	}
	if rep.Total() == 0 {
		_, _ = fmt.Fprintln(stdout, "No orphan rows")
		return 0
	}
	removed, err := st.PruneOrphans()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune orphans: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d orphan rows\n", removed)
	return 0
}

// runVacuumDB compacts the database file (or previews with dryRun).
func runVacuumDB(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		_, _ = fmt.Fprintln(stdout, "Would vacuum database")
		return 0
	}
	if err := st.Vacuum(); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: vacuum db: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "Vacuumed database")
	return 0
}
