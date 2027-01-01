package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// runSortPlaylist reorders the named playlist's tracks with the shared
// library sort semantics and persists the new order.
func runSortPlaylist(st *store.Store, name, field string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would sort %d tracks in %s by %s\n", len(tracks), pl.Name, field)
		return 0
	}
	if len(tracks) > 1 {
		sortCLITracks(tracks, field)
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		if err := st.ReorderPlaylist(pl.ID, ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sort playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Sorted %d tracks in %s by %s\n", len(tracks), pl.Name, field)
	return 0
}

// runSortQueue stably sorts the persisted queue's library-present entries by
// field using the shared library sort semantics.  Missing entries keep their
// original queue positions, matching the TUI queue.sort behaviour.

// runShufflePlaylist shuffles the named playlist's library tracks with the
// same Fisher-Yates semantics as the TUI and prints a one-line summary.
func runShufflePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	display := pl.Name
	if pl.ID == store.FavoritesPlaylistID {
		display = "Favorites"
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would shuffle %d tracks in %s\n", len(tracks), display)
		return 0
	}
	if err := st.ShufflePlaylist(pl.ID); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: shuffle playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Shuffled %d tracks in %s\n", len(tracks), display)
	return 0
}

// runReversePlaylist reverses the order of the named playlist's library
// tracks with the same semantics as the TUI playlist.reverse action and
// prints a one-line summary.
func runReversePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	display := playlistDisplayName(pl)
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would reverse %d tracks in %s\n", len(tracks), display)
		return 0
	}
	if err := st.ReversePlaylist(pl.ID); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: reverse playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Reversed %d tracks in %s\n", len(tracks), display)
	return 0
}

// runDedupePlaylist removes duplicate songs from the named playlist using the
// lowercase artist/album/title identity of the lossless-first filter, keeping
// the highest-quality copy of each song (first occurrence on ties).
func runDedupePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	display := pl.Name
	if pl.ID == store.FavoritesPlaylistID {
		display = "Favorites"
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: dedupe playlist: %v\n", err)
		return 1
	}
	type dedupeSlot struct {
		pos     int
		quality int
	}
	kept := make(map[string]dedupeSlot, len(tracks))
	keyOf := func(tr *library.Track) string {
		return library.DuplicateIdentity(*tr)
	}
	for i := range tracks {
		key := keyOf(&tracks[i])
		q := library.QualityOf(tracks[i].Format())
		slot, ok := kept[key]
		if !ok {
			kept[key] = dedupeSlot{pos: i, quality: q}
			continue
		}
		if q > slot.quality {
			kept[key] = dedupeSlot{pos: i, quality: q}
		}
	}
	keepPos := make(map[int]bool, len(kept))
	for _, slot := range kept {
		keepPos[slot.pos] = true
	}
	ids := make([]string, 0, len(kept))
	for i := range tracks {
		if keepPos[i] {
			ids = append(ids, tracks[i].ID)
		}
	}
	removed := len(tracks) - len(ids)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would deduplicate %s: remove %d tracks\n", display, removed)
		return 0
	}
	if removed > 0 {
		if err := st.RewritePlaylistTracks(pl.ID, ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: dedupe playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Deduplicated %s: removed %d tracks\n", display, removed)
	return 0
}

// dedupePlaylistTracks computes the deduplicated track-ID order for one
// playlist using the shared identity (lower-case artist, album, title, keeping
// the highest-quality copy and the first occurrence on ties).  It returns the
// kept IDs in their original relative order and the number of removed tracks.
func dedupePlaylistTracks(tracks []library.Track) (ids []string, removed int) {
	type dedupeSlot struct {
		pos     int
		quality int
	}
	kept := make(map[string]dedupeSlot, len(tracks))
	for i := range tracks {
		key := library.DuplicateIdentity(tracks[i])
		q := library.QualityOf(tracks[i].Format())
		slot, ok := kept[key]
		if !ok {
			kept[key] = dedupeSlot{pos: i, quality: q}
			continue
		}
		if q > slot.quality {
			kept[key] = dedupeSlot{pos: i, quality: q}
		}
	}
	keepPos := make(map[int]bool, len(kept))
	for _, slot := range kept {
		keepPos[slot.pos] = true
	}
	ids = make([]string, 0, len(kept))
	for i := range tracks {
		if keepPos[i] {
			ids = append(ids, tracks[i].ID)
		}
	}
	return ids, len(tracks) - len(ids)
}

// runDedupeAllPlaylists removes duplicate songs from every playlist (Favorites
// first, in list order), printing one summary line per playlist followed by a
// grand total.
func runDedupeAllPlaylists(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
		return 1
	}
	totalRemoved := 0
	for _, pl := range pls {
		display := pl.Name
		if pl.ID == store.FavoritesPlaylistID {
			display = "Favorites"
		}
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
			return 1
		}
		ids, removed := dedupePlaylistTracks(tracks)
		if dryRun {
			totalRemoved += removed
			_, _ = fmt.Fprintf(stdout, "Would deduplicate %s: remove %d tracks\n", display, removed)
			continue
		}
		if removed > 0 {
			if err := st.RewritePlaylistTracks(pl.ID, ids); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
				return 1
			}
		}
		totalRemoved += removed
		_, _ = fmt.Fprintf(stdout, "Deduplicated %s: removed %d tracks\n", display, removed)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would deduplicate %d playlists: remove %d tracks\n", len(pls), totalRemoved)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Deduplicated %d playlists: removed %d tracks\n", len(pls), totalRemoved)
	return 0
}

// runCopyPlaylist duplicates the named playlist, optionally under copyTo.
func runCopyPlaylist(st *store.Store, name, copyTo string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		// The built-in favorites row may not exist yet; make sure it does
		// and use its stored name for the copy.  Dry-run never creates it.
		if !dryRun {
			if err := st.EnsureFavorites(); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
				return 1
			}
		}
		pl.Name = store.FavoritesPlaylistID
	} else if stored, err := st.GetPlaylistByName(name); err == nil {
		// Look up the stored row so the copy uses the real stored name.
		pl = stored
	}
	if dryRun {
		var (
			newName string
			err     error
		)
		if pl.ID == store.FavoritesPlaylistID {
			if _, lookupErr := st.GetPlaylistByName(store.FavoritesPlaylistID); lookupErr != nil {
				// Favorites row absent: resolve the name without creating it.
				newName, err = st.CopyNameFor(store.FavoritesPlaylistID, copyTo)
			} else {
				newName, err = st.UniqueCopyName(pl.ID, copyTo)
			}
		} else {
			newName, err = st.UniqueCopyName(pl.ID, copyTo)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would copy %s to %s\n", pl.Name, newName)
		return 0
	}
	cp, err := st.DuplicatePlaylistNamed(pl.ID, copyTo)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Copied %s to %s\n", pl.Name, cp.Name)
	return 0
}

// playlistDiffResult is the computed comparison of two playlists.
type playlistDiffResult struct {
	source string          // resolved source display name
	target string          // resolved target display name
	mode   string          // "source_only", "common" or "target_only"
	tracks []library.Track // matching tracks in the documented order
}

// computePlaylistDiff loads both playlists, validates them and returns the
// tracks selected by the comparison mode.  Errors are reported on stderr and
// ok is false.
func computePlaylistDiff(st *store.Store, srcName, targetName string, common, onlyInTarget bool, query, sortBy string, limit int, stderr io.Writer) (playlistDiffResult, bool) {
	src, ok := lookupPlaylistForCLI(st, srcName, stderr)
	if !ok {
		return playlistDiffResult{}, false
	}
	target, ok := lookupPlaylistForCLI(st, targetName, stderr)
	if !ok {
		return playlistDiffResult{}, false
	}
	srcTracks, err := st.GetPlaylistTracks(src.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return playlistDiffResult{}, false
	}
	targetTracks, err := st.GetPlaylistTracks(target.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return playlistDiffResult{}, false
	}
	inTarget := make(map[string]struct{}, len(targetTracks))
	for i := range targetTracks {
		inTarget[targetTracks[i].ID] = struct{}{}
	}
	inSrc := make(map[string]struct{}, len(srcTracks))
	for i := range srcTracks {
		inSrc[srcTracks[i].ID] = struct{}{}
	}
	res := playlistDiffResult{source: playlistDisplayName(src), target: playlistDisplayName(target)}
	switch {
	case common:
		res.mode = "common"
		for i := range srcTracks {
			if _, ok := inTarget[srcTracks[i].ID]; ok {
				res.tracks = append(res.tracks, srcTracks[i])
			}
		}
	case onlyInTarget:
		res.mode = "target_only"
		for i := range targetTracks {
			if _, ok := inSrc[targetTracks[i].ID]; !ok {
				res.tracks = append(res.tracks, targetTracks[i])
			}
		}
	default:
		res.mode = "source_only"
		for i := range srcTracks {
			if _, ok := inTarget[srcTracks[i].ID]; !ok {
				res.tracks = append(res.tracks, srcTracks[i])
			}
		}
	}
	res.tracks = filterTracksByQuery(res.tracks, query)
	sortTracksByField(res.tracks, sortBy)
	res.tracks = applyLimit(res.tracks, limit)
	return res, true
}

// runPlaylistDiff compares two playlists by library track ID.  By default it
// prints the source-only tracks followed by "<N> tracks in <src> only"; with
// common set it prints the common tracks and "<N> common tracks"; with
// onlyInTarget set it prints the tracks only in the target playlist (in target
// order) and "<N> tracks in <target> only".
func runPlaylistDiff(st *store.Store, srcName, targetName string, common, onlyInTarget bool, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	res, ok := computePlaylistDiff(st, srcName, targetName, common, onlyInTarget, query, sortBy, limit, stderr)
	if !ok {
		return 1
	}
	for i := range res.tracks {
		tr := &res.tracks[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
	}
	var summary string
	switch res.mode {
	case "common":
		summary = fmt.Sprintf("%d common tracks", len(res.tracks))
	case "target_only":
		summary = fmt.Sprintf("%d tracks in %s only", len(res.tracks), res.target)
	default:
		summary = fmt.Sprintf("%d tracks in %s only", len(res.tracks), res.source)
	}
	_, _ = fmt.Fprintf(stdout, "%s\n", summary)
	return 0
}

// playlistDiffJSONResult is the JSON shape printed by --playlist-diff-json.
type playlistDiffJSONResult struct {
	Source string              `json:"source"`
	Target string              `json:"target"`
	Mode   string              `json:"mode"`
	Count  int                 `json:"count"`
	Tracks []playlistTrackJSON `json:"tracks"`
}

// runPlaylistDiffJSON prints the same comparison as --playlist-diff as a
// single JSON object.  An empty selection prints "tracks": [].
func runPlaylistDiffJSON(st *store.Store, srcName, targetName string, common, onlyInTarget bool, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	res, ok := computePlaylistDiff(st, srcName, targetName, common, onlyInTarget, query, sortBy, limit, stderr)
	if !ok {
		return 1
	}
	out := playlistDiffJSONResult{
		Source: res.source,
		Target: res.target,
		Mode:   res.mode,
		Count:  len(res.tracks),
		Tracks: make([]playlistTrackJSON, 0, len(res.tracks)),
	}
	for i := range res.tracks {
		out.Tracks = append(out.Tracks, playlistTrackJSONFrom(&res.tracks[i]))
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist diff: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// playlistTrackJSONFrom converts a track to the shared playlist track JSON
// shape used by --playlist-tracks-json and --playlist-diff-json.
func playlistTrackJSONFrom(tr *library.Track) playlistTrackJSON {
	return playlistTrackJSON{
		ID:       tr.ID,
		Artist:   cliTrackArtist(tr),
		Title:    tr.DisplayTitle(),
		Path:     tr.Path,
		Duration: tr.Duration.Milliseconds(),
		Format:   jsonTrackFormat(tr),
		Rating:   store.NormalizeRating(tr.Rating),
	}
}

// runMergePlaylist appends the source playlist's tracks (still in the
// library, in source order) to the destination playlist, skipping tracks
// already there. When the destination does not exist it is created under
// that name (unique suffix on collision) with all source tracks.
func runMergePlaylist(st *store.Store, srcName, dstName, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	src, ok := lookupPlaylistForCLI(st, srcName, stderr)
	if !ok {
		return 1
	}
	if !dryRun && src.ID == store.FavoritesPlaylistID {
		if err := st.EnsureFavorites(); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
	}
	srcTracks, err := st.GetPlaylistTracks(src.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	srcTracks = filterTracksByQuery(srcTracks, query)
	sortTracksByField(srcTracks, sortBy)
	srcTracks = applyLimit(srcTracks, limit)
	dstNameTrim := strings.TrimSpace(dstName)
	if strings.EqualFold(dstNameTrim, store.FavoritesPlaylistID) {
		dst := store.Playlist{ID: store.FavoritesPlaylistID, Name: store.FavoritesPlaylistID}
		if dryRun {
			// The built-in favorites row may not exist yet; without it there
			// are no tracks to skip.
			added := len(srcTracks)
			if _, err := st.GetPlaylistByName(store.FavoritesPlaylistID); err == nil {
				added = countMissingPlaylistTracks(st, dst.ID, srcTracks)
				if added < 0 {
					_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
					return 1
				}
			}
			_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", added, dst.Name)
			return 0
		}
		if err := st.EnsureFavorites(); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
		added := appendMissingPlaylistTracks(st, dst.ID, srcTracks)
		if added < 0 {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", added, dst.Name)
		return 0
	}
	dst, ok := lookupPlaylistForCLI(st, dstNameTrim, stderr)
	if !ok {
		if dryRun {
			unique, err := st.UniquePlaylistName(dstNameTrim)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
				return 1
			}
			_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", len(srcTracks), unique)
			return 0
		}
		// Create a new playlist with all source tracks under the requested
		// name (numeric suffix when taken).
		ids := make([]string, len(srcTracks))
		for i := range srcTracks {
			ids[i] = srcTracks[i].ID
		}
		pl, count, err := st.CreatePlaylistFromTrackIDs(dstNameTrim, ids)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", count, pl.Name)
		return 0
	}
	if dryRun {
		added := countMissingPlaylistTracks(st, dst.ID, srcTracks)
		if added < 0 {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", added, dst.Name)
		return 0
	}
	added := appendMissingPlaylistTracks(st, dst.ID, srcTracks)
	if added < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", added, dst.Name)
	return 0
}

// appendMissingPlaylistTracks appends tracks not yet in playlistID to its end
// and returns how many were added, or -1 on a database error.
func appendMissingPlaylistTracks(st *store.Store, playlistID string, tracks []library.Track) int {
	added := 0
	for i := range tracks {
		id := tracks[i].ID
		in, err := st.IsTrackInPlaylist(playlistID, id)
		if err != nil {
			return -1
		}
		if in {
			continue
		}
		count, _ := st.PlaylistTrackCount(playlistID)
		if err := st.AddTrackToPlaylist(playlistID, id, count); err != nil {
			return -1
		}
		added++
	}
	return added
}

// countMissingPlaylistTracks returns how many of tracks are not yet in
// playlistID, or -1 on a database error.  It performs the same lookups as
// appendMissingPlaylistTracks without writing anything (used by --dry-run).
func countMissingPlaylistTracks(st *store.Store, playlistID string, tracks []library.Track) int {
	added := 0
	for i := range tracks {
		in, err := st.IsTrackInPlaylist(playlistID, tracks[i].ID)
		if err != nil {
			return -1
		}
		if !in {
			added++
		}
	}
	return added
}

// uniqueCLIExportPath returns path unchanged when free, otherwise path with
// "-2", "-3", ... inserted before the extension (mirrors the TUI batch export).
func uniqueCLIExportPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d%s", base, n, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
}

// runExportAllPlaylists writes every playlist as its own M3U file under dir
// (default: <data dir>/exports), never overwriting existing files.
func runExportAllPlaylists(st *store.Store, dir, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
		return 1
	}
	if strings.TrimSpace(dir) == "" {
		if d, err := store.DataDir(); err == nil {
			dir = filepath.Join(d, "exports")
		} else {
			dir = filepath.Join(os.TempDir(), "exports")
		}
	} else {
		dir = filepath.Clean(strings.TrimSpace(dir))
	}
	count := 0
	for i := range pls {
		pl := pls[i]
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
			return 1
		}
		if strings.TrimSpace(query) != "" {
			tracks = filterTracksByQuery(tracks, query)
		}
		sortTracksByField(tracks, sortBy)
		tracks = applyLimit(tracks, limit)
		name := pl.Name
		if pl.ID == store.FavoritesPlaylistID {
			name = "Favorites"
		}
		if dryRun {
			count++
			continue
		}
		ext := ".m3u"
		if csv {
			ext = ".csv"
		}
		data := []byte(formatTrackList(tracks, absolute, csv))
		base := filepath.Join(dir, library.SanitizeFilename(name)+ext)
		if existing, err := os.ReadFile(base); err == nil && string(existing) == string(data) {
			count++
			continue
		}
		path := uniqueCLIExportPath(base)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
			return 1
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
			return 1
		}
		count++
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d playlists to %s\n", count, dir)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d playlists to %s\n", count, dir)
	return 0
}

// runImportAllPlaylists imports every .m3u file directly in dir (file-name
// order, non-recursive) as a new playlist named after the file base name,
// expanded through nameTemplate when non-empty (see library.ExpandImportName).
func runImportAllPlaylists(st *store.Store, dir, nameTemplate string, dryRun bool, stdout, stderr io.Writer) int {
	info, err := os.Stat(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %v\n", err)
		return 1
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %s is not a directory\n", dir)
		return 1
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %v\n", err)
		return 1
	}
	playlists, tracks := 0, 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if ext := filepath.Ext(e.Name()); !strings.EqualFold(ext, ".m3u") && !strings.EqualFold(ext, ".csv") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		allTracks, err := st.AllTracks()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		paths, missing, err := library.ResolveTrackListFile(path, allTracks)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: read m3u %s: %v\n", e.Name(), err)
			return 1
		}
		for _, title := range missing {
			_, _ = fmt.Fprintf(stderr, "music-tui: %s: no track matches %q\n", path, title)
		}
		if dryRun {
			count, err := countM3ULibraryTracks(st, paths)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: import playlist %s: %v\n", e.Name(), err)
				return 1
			}
			playlists++
			tracks += count
			continue
		}
		name := library.ExpandImportName(nameTemplate, library.M3UImportName(path))
		_, count, err := st.ImportPlaylist(name, paths)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: import playlist %s: %v\n", e.Name(), err)
			return 1
		}
		playlists++
		tracks += count
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would import %d playlists (%d tracks)\n", playlists, tracks)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Imported %d playlists (%d tracks)\n", playlists, tracks)
	return 0
}

// countM3ULibraryTracks counts the distinct library tracks whose paths appear
// in paths (the same matching ImportPlaylist uses), without writing anything.
func countM3ULibraryTracks(st *store.Store, paths []string) (int, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return 0, err
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[tracks[i].Path] = tracks[i].ID
	}
	seen := make(map[string]bool)
	count := 0
	for _, p := range paths {
		id, ok := byPath[p]
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		count++
	}
	return count, nil
}

// runExportBackup writes a consistent snapshot of st to path.

// runCreatePlaylist creates a new playlist, appending a numeric suffix when
// the name is already taken.  When paths is non-empty every path is resolved
// against the library first (any unknown path aborts without creating the
// playlist) and the matching tracks are appended in parameter order, each
// track at most once; the summary then reports the track count.
func runCreatePlaylist(st *store.Store, name string, paths []string, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	if strings.EqualFold(strings.TrimSpace(name), store.FavoritesPlaylistID) {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot create the reserved name %s\n", store.FavoritesPlaylistID)
		return 1
	}
	var ids []string
	if strings.TrimSpace(query) != "" {
		matched, err := matchLibraryTracks(st, query)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		if len(paths) == 0 {
			sortTracksByField(matched, sortBy)
			matched = applyLimit(matched, limit)
		}
		ids = make([]string, len(matched))
		for i := range matched {
			ids[i] = matched[i].ID
		}
	}
	hasTracks := len(paths) > 0 || strings.TrimSpace(query) != ""
	if len(paths) > 0 {
		var ok bool
		ids, ok = resolveCLITrackIDs(st, paths, stderr)
		if !ok {
			return 1
		}
	}
	if dryRun {
		unique, err := st.UniquePlaylistName(strings.TrimSpace(name))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: create playlist: %v\n", err)
			return 1
		}
		if hasTracks {
			seen := make(map[string]struct{}, len(ids))
			added := 0
			for _, id := range ids {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				added++
			}
			_, _ = fmt.Fprintf(stdout, "Would create playlist %s (%d tracks)\n", unique, added)
			return 0
		}
		_, _ = fmt.Fprintf(stdout, "Would create playlist %s\n", unique)
		return 0
	}
	pl, err := st.CreateUniquePlaylist(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: create playlist: %v\n", err)
		return 1
	}
	added := 0
	if len(ids) > 0 {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			if err := st.AddTrackToPlaylist(pl.ID, id, added); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: create playlist: %v\n", err)
				return 1
			}
			added++
		}
	}
	if hasTracks {
		_, _ = fmt.Fprintf(stdout, "Created playlist %s (%d tracks)\n", pl.Name, added)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Created playlist %s\n", pl.Name)
	return 0
}

// runSaveQueuePlaylist saves the persisted play queue as a new playlist in
// queue order; missing tracks are skipped and name collisions get a numeric
// suffix. The queue itself is not modified.

// runListPlaylists prints one tab-separated "name<TAB>track count" line per
// playlist in display order (Favorites first), after the optional sort field
// and limit, and returns the exit code.
func runListPlaylists(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	pls = filterPlaylistList(pls, query)
	sortPlaylistList(pls, sortBy)
	pls = applyLimitPlaylists(pls, limit)
	for _, pl := range pls {
		_, _ = fmt.Fprintf(stdout, "%s\t%d\n", pl.Name, pl.TrackCount)
	}
	return 0
}

// playlistJSON is the per-playlist object printed by --list-playlists-json.
type playlistJSON struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Tracks    int    `json:"tracks"`
	Duration  int64  `json:"duration_ms"`
	Favorites bool   `json:"favorites"`
	Missing   int    `json:"missing"`
}

// runListPlaylistsJSON prints every playlist (Favorites first, optionally
// sorted and limited) as a JSON array.
func runListPlaylistsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	pls = filterPlaylistList(pls, query)
	sortPlaylistList(pls, sortBy)
	pls = applyLimitPlaylists(pls, limit)
	out := make([]playlistJSON, 0, len(pls))
	for _, pl := range pls {
		out = append(out, playlistJSON{
			ID:        pl.ID,
			Name:      pl.Name,
			Tracks:    pl.TrackCount,
			Duration:  pl.TotalDuration.Milliseconds(),
			Favorites: pl.ID == store.FavoritesPlaylistID,
			Missing:   pl.MissingCount,
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runImportPlaylist parses the M3U file at path and creates a new playlist
// (named name, or derived from the file name when empty), printing a
// one-line summary.  It returns the process exit code.
func runImportPlaylist(st *store.Store, path, name string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	paths, missing, err := library.ResolveTrackListFile(path, tracks)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: read m3u: %v\n", err)
		return 1
	}
	for _, title := range missing {
		_, _ = fmt.Fprintf(stderr, "music-tui: %s: no track matches %q\n", path, title)
	}
	if strings.TrimSpace(name) == "" {
		name = library.M3UImportName(path)
	}
	if dryRun {
		unique, err := st.NewPlaylistNameAvoidingFavorites(strings.TrimSpace(name))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: import playlist: %v\n", err)
			return 1
		}
		count, err := countM3ULibraryTracks(st, paths)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: import playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would import %d tracks into %s\n", count, unique)
		return 0
	}
	pl, count, err := st.ImportPlaylist(name, paths)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Imported %d tracks into %s\n", count, pl.Name)
	return 0
}

// runPlaylistSearchMutation adds (add=true) or removes tracks matching query
// in library default order to/from the named playlist, printing the change
// count.  Already-present tracks are skipped when adding and absent tracks are
// skipped when removing.
func runPlaylistSearchMutation(st *store.Store, name, query, sortBy string, limit int, add, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	sortTracksByField(matched, sortBy)
	matched = applyLimit(matched, limit)
	count, err := st.PlaylistTrackCount(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	changed := 0
	for i := range matched {
		id := matched[i].ID
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
			return 1
		}
		if add {
			if in {
				continue
			}
			if dryRun {
				changed++
				continue
			}
			if err := st.AddTrackToPlaylist(pl.ID, id, count); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
				return 1
			}
			count++
			changed++
			continue
		}
		if !in {
			continue
		}
		if dryRun {
			changed++
			continue
		}
		if err := st.RemoveTrackFromPlaylist(pl.ID, id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
			return 1
		}
		changed++
	}
	if dryRun {
		verb, prep := "remove", "from"
		if add {
			verb, prep = "add", "to"
		}
		_, _ = fmt.Fprintf(stdout, "Would %s %d tracks %s %s\n", verb, changed, prep, playlistDisplayName(pl))
		return 0
	}
	verb, prep := "Removed", "from"
	if add {
		verb, prep = "Added", "to"
	}
	_, _ = fmt.Fprintf(stdout, "%s %d tracks %s %s\n", verb, changed, prep, playlistDisplayName(pl))
	return 0
}

// runExportPlaylist writes the named playlist to a M3U file and prints a
// one-line summary.  It returns the process exit code.  The lookup accepts
// the built-in Favorites name ("favorites") in addition to stored names.
// lookupPlaylistForCLI resolves a playlist by name for the one-shot CLI
// modes.  The literal name "favorites" (case-insensitive) maps to the built-in
// favorites playlist.  Returns ok=false (already reported on stderr) when no
// playlist matches.
func lookupPlaylistForCLI(st *store.Store, name string, stderr io.Writer) (store.Playlist, bool) {
	if strings.EqualFold(name, store.FavoritesPlaylistID) {
		return store.Playlist{ID: store.FavoritesPlaylistID, Name: store.FavoritesPlaylistID}, true
	}
	pl, err := st.GetPlaylistByName(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist not found: %s\n", name)
		return store.Playlist{}, false
	}
	return pl, true
}

// runRenamePlaylist renames a user playlist and prints a one-line summary.
// The built-in favorites playlist and the reserved name "favorites" as the
// new name are rejected.
func runRenamePlaylist(st *store.Store, oldName, newName string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, oldName, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename the built-in favorites playlist\n")
		return 1
	}
	newName = strings.TrimSpace(newName)
	if strings.EqualFold(newName, store.FavoritesPlaylistID) {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename a playlist to the reserved name %s\n", newName)
		return 1
	}
	if newName == "" {
		_, _ = fmt.Fprintf(stderr, "music-tui: --rename-to requires a non-empty name\n")
		return 1
	}
	// Dry-run validates the target name exactly like a real rename: renaming
	// to another playlist's name is rejected without printing a preview.
	if existing, err := st.GetPlaylistByName(newName); err == nil && existing.ID != pl.ID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename playlist to an existing name: %s\n", newName)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would rename %s to %s\n", pl.Name, newName)
		return 0
	}
	if err := st.RenamePlaylist(pl.ID, newName); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: rename playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Renamed %s to %s\n", pl.Name, newName)
	return 0
}

// runMovePlaylistTrack moves the single --track track within the named
// playlist to the zero-based target position (clamped) and prints the 1-based
// resulting position.  The track must exist in the library and in the playlist.
func runMovePlaylistTrack(st *store.Store, name string, paths []string, to int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	trackID := ids[0]
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: move playlist track: %v\n", err)
		return 1
	}
	from := -1
	title := ""
	for i := range tracks {
		if tracks[i].ID == trackID {
			from = i
			title = tracks[i].DisplayTitle()
			break
		}
	}
	if from < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: track not in playlist: %s\n", paths[0])
		return 1
	}
	target := to
	if target < 0 {
		target = 0
	}
	if target > len(tracks)-1 {
		target = len(tracks) - 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would move %s to position %d\n", title, target+1)
		return 0
	}
	if err := st.MoveTrackToPosition(pl.ID, trackID, target); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: move playlist track: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Moved %s to position %d\n", title, target+1)
	return 0
}

// runMovePlaylist moves a user playlist to the zero-based target position
// among the non-Favorites playlists (clamped to the valid range) and prints
// the 1-based resulting position.  The built-in favorites playlist is
// rejected; dry-run validates and previews without changing the order.
func runMovePlaylist(st *store.Store, name string, to int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot move the built-in favorites playlist\n")
		return 1
	}
	order, err := st.PlaylistOrder()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: move playlist: %v\n", err)
		return 1
	}
	from := -1
	for i, id := range order {
		if id == pl.ID {
			from = i
			break
		}
	}
	if from < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist not found: %s\n", name)
		return 1
	}
	target := to
	if target < 0 {
		target = 0
	}
	if target > len(order)-1 {
		target = len(order) - 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would move %s to position %d\n", pl.Name, target+1)
		return 0
	}
	if err := st.MovePlaylistToPosition(pl.ID, target); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: move playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Moved %s to position %d\n", pl.Name, target+1)
	return 0
}

// nonFavoritesPlaylists returns a copy of pls with the built-in Favorites
// playlist removed (Favorites stays pinned first and is never reordered).
func nonFavoritesPlaylists(pls []store.Playlist) []store.Playlist {
	out := make([]store.Playlist, 0, len(pls))
	for _, pl := range pls {
		if pl.ID == store.FavoritesPlaylistID {
			continue
		}
		out = append(out, pl)
	}
	return out
}

// runSortPlaylists sorts every non-Favorites playlist by field (name, tracks,
// duration or added, honouring --sort-desc via reverseIfSortDesc) and
// persists the new order.  Prints the number of reordered playlists.
func runSortPlaylists(st *store.Store, field string, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sort playlists: %v\n", err)
		return 1
	}
	nonFav := nonFavoritesPlaylists(pls)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would sort %d playlists\n", len(nonFav))
		return 0
	}
	if len(nonFav) > 1 {
		sortPlaylistList(nonFav, field)
		ids := make([]string, len(nonFav))
		for i := range nonFav {
			ids[i] = nonFav[i].ID
		}
		if err := st.ReorderPlaylists(ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sort playlists: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Sorted %d playlists\n", len(nonFav))
	return 0
}

// runReversePlaylists reverses the non-Favorites playlist order in place and
// persists it.  Prints the number of playlists in the reversed list.
func runReversePlaylists(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: reverse playlists: %v\n", err)
		return 1
	}
	nonFav := nonFavoritesPlaylists(pls)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would reverse %d playlists\n", len(nonFav))
		return 0
	}
	if len(nonFav) > 1 {
		ids := make([]string, len(nonFav))
		for i := range nonFav {
			ids[len(nonFav)-1-i] = nonFav[i].ID
		}
		if err := st.ReorderPlaylists(ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: reverse playlists: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Reversed %d playlists\n", len(nonFav))
	return 0
}

// runDeletePlaylist deletes a user playlist and prints a one-line summary.
func runDeletePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot delete the built-in favorites playlist\n")
		return 1
	}
	if dryRun {
		count, err := st.PlaylistTrackCount(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: delete playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would delete playlist %s with %d tracks\n", pl.Name, count)
		return 0
	}
	if err := st.DeletePlaylist(pl.ID); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: delete playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Deleted playlist %s\n", pl.Name)
	return 0
}

// resolveCLITrackIDs maps the --track paths to library track IDs in parameter
// order using the same path rules as --queue.  Any invalid, unsupported or
// unknown path aborts the whole command (reported on stderr) before anything
// is written.
func resolveCLITrackIDs(st *store.Store, paths []string, stderr io.Writer) ([]string, bool) {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return nil, false
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(paths))
	for _, raw := range paths {
		p := filepath.Clean(strings.TrimSpace(raw))
		if p == "" || p == "." || !library.IsSupportedAudio(p) {
			_, _ = fmt.Fprintf(stderr, "music-tui: not an audio file: %s\n", raw)
			return nil, false
		}
		id, ok := byPath[p]
		if !ok {
			_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", raw)
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// runPlaylistTracks prints the tracks of the named playlist one
// "artist<TAB>title<TAB>path" line each, followed by "<N> tracks".
func runPlaylistTracks(st *store.Store, name, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	tracks = filterTracksByQuery(tracks, query)
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	if outPath != "" {
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
			return 0
		}
		unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "playlist")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlist: %v\n", err)
			return 1
		}
		printExportResult(stdout, outPath, len(tracks), unchanged)
		return 0
	}
	for i := range tracks {
		tr := &tracks[i]
		artist := ""
		if tr.Artist != "" {
			artist = library.SanitizeDisplayText(tr.Artist)
		} else if tr.AlbumArtist != "" {
			artist = library.SanitizeDisplayText(tr.AlbumArtist)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", artist, tr.DisplayTitle(), tr.Path)
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", len(tracks))
	return 0
}

// playlistTrackJSON is the per-track object printed by --playlist-tracks-json.
type playlistTrackJSON struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
	Rating   int    `json:"rating"`
}

// runPlaylistTracksJSON prints the named playlist's tracks as a JSON array in
// playlist order.  An empty playlist prints [].
func runPlaylistTracksJSON(st *store.Store, name, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	tracks = filterTracksByQuery(tracks, query)
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	out := make([]playlistTrackJSON, 0, len(tracks))
	for i := range tracks {
		out = append(out, playlistTrackJSONFrom(&tracks[i]))
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist tracks: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runPlaylistAddTracks appends the tracks matching paths to the named
// playlist in parameter order, skipping tracks already in the playlist.
func runPlaylistAddTracks(st *store.Store, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	added := 0
	if dryRun {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			in, err := st.IsTrackInPlaylist(pl.ID, id)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
				return 1
			}
			if !in {
				added++
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would add %d tracks to %s\n", added, pl.Name)
		return 0
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
			return 1
		}
		if in {
			continue
		}
		count, _ := st.PlaylistTrackCount(pl.ID)
		if err := st.AddTrackToPlaylist(pl.ID, id, count); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
			return 1
		}
		added++
	}
	_, _ = fmt.Fprintf(stdout, "Added %d tracks to %s\n", added, pl.Name)
	return 0
}

// runPlaylistRemoveTracks removes the tracks matching paths from the named
// playlist, skipping tracks that are not in it.
// runPlaylistInsertTracks inserts the library tracks matching paths into the
// named playlist starting at the zero-based position (clamped to the end) in
// parameter order, skipping tracks already in the playlist.  Each inserted
// track advances the next position by one.
func runPlaylistInsertTracks(st *store.Store, name string, paths []string, position int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	return insertPlaylistTrackIDs(st, pl, ids, position, dryRun, stdout, stderr)
}

// runPlaylistInsertSearch matches library tracks with query (sorted by
// sortBy and truncated to limit), then inserts them into the named playlist
// starting at position like --playlist-insert.
func runPlaylistInsertSearch(st *store.Store, name, query, sortBy string, limit, position int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	sortTracksByField(matched, sortBy)
	matched = applyLimit(matched, limit)
	ids := make([]string, len(matched))
	for i := range matched {
		ids[i] = matched[i].ID
	}
	return insertPlaylistTrackIDs(st, pl, ids, position, dryRun, stdout, stderr)
}

// insertPlaylistTrackIDs inserts the given track IDs into pl starting at
// position (clamped to the playlist end), skipping IDs already in the
// playlist and reporting the inserted count.  Shared by --playlist-insert and
// --playlist-insert-search.
func insertPlaylistTrackIDs(st *store.Store, pl store.Playlist, ids []string, position int, dryRun bool, stdout, stderr io.Writer) int {
	at := position
	if at < 0 {
		at = 0
	}
	seen := make(map[string]struct{}, len(ids))
	inserted := 0
	pos := at
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist insert: %v\n", err)
			return 1
		}
		if in {
			continue
		}
		if dryRun {
			inserted++
			pos++
			continue
		}
		ok, err := st.InsertTrackAtPosition(pl.ID, id, pos)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist insert: %v\n", err)
			return 1
		}
		if ok {
			inserted++
			pos++
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would insert %d tracks into %s at position %d\n", inserted, pl.Name, at+1)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Inserted %d tracks into %s at position %d\n", inserted, pl.Name, at+1)
	return 0
}

// runClearPlaylist removes every track from the named playlist and prints
// how many were removed (or would be removed with dryRun).
func runClearPlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if dryRun {
		n, err := st.PlaylistTrackCount(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d tracks from %s\n", n, pl.Name)
		return 0
	}
	cleared, err := st.ClearPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d tracks from %s\n", cleared, pl.Name)
	return 0
}

// runRemoveMissingFromPlaylist deletes dangling playlist rows (tracks no
// longer in the library) from the named playlist and prints the count.
func runRemoveMissingFromPlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if dryRun {
		n, err := st.MissingTrackCount(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove missing from playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks from %s\n", n, pl.Name)
		return 0
	}
	removed, err := st.RemoveMissingTracksFromPlaylist(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove missing from playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks from %s\n", removed, pl.Name)
	return 0
}

// runRemoveMissingFromAllPlaylists deletes dangling playlist rows from every
// non-Favorites playlist, printing one row per playlist with missing tracks
// and a final summary.
func runRemoveMissingFromAllPlaylists(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove missing from all playlists: %v\n", err)
		return 1
	}
	total := 0
	affected := 0
	for i := range pls {
		pl := pls[i]
		if pl.ID == store.FavoritesPlaylistID {
			continue
		}
		var n int
		if dryRun {
			n, err = st.MissingTrackCount(pl.ID)
		} else {
			n, err = st.RemoveMissingTracksFromPlaylist(pl.ID)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: remove missing from all playlists: %v\n", err)
			return 1
		}
		if n == 0 {
			continue
		}
		total += n
		affected++
		if dryRun {
			_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks from %s\n", n, pl.Name)
		} else {
			_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks from %s\n", n, pl.Name)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks from %d playlists\n", total, affected)
	} else {
		_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks from %d playlists\n", total, affected)
	}
	return 0
}

// runTrimPlaylist removes the track at zero-based position and every track
// after it from the named playlist, printing how many were removed (or would
// be removed with dryRun).
func runTrimPlaylist(st *store.Store, name string, position int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if position < 0 {
		position = 0
	}
	if dryRun {
		n, err := st.PlaylistTrackCount(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: trim playlist: %v\n", err)
			return 1
		}
		removed := n - position
		if removed < 0 {
			removed = 0
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d tracks from %s\n", removed, pl.Name)
		return 0
	}
	removed, err := st.TrimPlaylistFrom(pl.ID, position)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: trim playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d tracks from %s\n", removed, pl.Name)
	return 0
}

func runPlaylistRemoveTracks(st *store.Store, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	removed := 0
	if dryRun {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			in, err := st.IsTrackInPlaylist(pl.ID, id)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
				return 1
			}
			if in {
				removed++
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d tracks from %s\n", removed, pl.Name)
		return 0
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
			return 1
		}
		if !in {
			continue
		}
		if err := st.RemoveTrackFromPlaylist(pl.ID, id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
			return 1
		}
		removed++
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d tracks from %s\n", removed, pl.Name)
	return 0
}

func runExportPlaylist(st *store.Store, name, outPath, query, sortBy string, limit int, absolute, csv bool, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if strings.TrimSpace(query) != "" {
		tracks = filterTracksByQuery(tracks, query)
	}
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	if outPath == "" {
		outPath = defaultExportPath(name)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(tracks), outPath)
		return 0
	}
	unchanged, err := writeTrackListChecked(outPath, tracks, absolute, csv, "playlist")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export playlist: %v\n", err)
		return 1
	}
	printExportResult(stdout, outPath, len(tracks), unchanged)
	return 0
}

// runPlaylistPrepend inserts the library tracks matching paths at the front
// of the named playlist, preserving argument order and skipping tracks
// already present.
func runPlaylistPrepend(st *store.Store, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	return prependPlaylistTrackIDs(st, pl, ids, dryRun, stdout, stderr)
}

// prependPlaylistTrackIDs inserts ids at the head of pl in order, skipping
// duplicates and IDs already in the playlist.  Prints the Prepended/Would
// prepend summary.
func prependPlaylistTrackIDs(st *store.Store, pl store.Playlist, ids []string, dryRun bool, stdout, stderr io.Writer) int {
	seen := make(map[string]struct{}, len(ids))
	inserted := 0
	pos := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist prepend: %v\n", err)
			return 1
		}
		if in {
			continue
		}
		if dryRun {
			inserted++
			pos++
			continue
		}
		ok, err := st.InsertTrackAtPosition(pl.ID, id, pos)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist prepend: %v\n", err)
			return 1
		}
		if ok {
			inserted++
			pos++
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would prepend %d tracks to %s\n", inserted, pl.Name)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Prepended %d tracks to %s\n", inserted, pl.Name)
	return 0
}

// runPrependPlaylist inserts the source playlist's tracks (filtered, sorted
// and limited) at the front of the destination playlist, skipping tracks
// already there.  A missing destination is created under that name (unique
// suffix on collision) with the source tracks.
func runPrependPlaylist(st *store.Store, srcName, dstName, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	src, ok := lookupPlaylistForCLI(st, srcName, stderr)
	if !ok {
		return 1
	}
	srcTracks, err := st.GetPlaylistTracks(src.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	srcTracks = filterTracksByQuery(srcTracks, query)
	sortTracksByField(srcTracks, sortBy)
	srcTracks = applyLimit(srcTracks, limit)
	ids := make([]string, len(srcTracks))
	for i := range srcTracks {
		ids[i] = srcTracks[i].ID
	}
	dstNameTrim := strings.TrimSpace(dstName)
	if strings.EqualFold(dstNameTrim, store.FavoritesPlaylistID) {
		dst := store.Playlist{ID: store.FavoritesPlaylistID, Name: store.FavoritesPlaylistID}
		if dryRun {
			n := len(ids)
			if _, err := st.GetPlaylistByName(store.FavoritesPlaylistID); err == nil {
				n = countMissingPlaylistTracks(st, dst.ID, srcTracks)
				if n < 0 {
					_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: write failed\n")
					return 1
				}
			}
			_, _ = fmt.Fprintf(stdout, "Would prepend %d tracks into %s\n", n, dst.Name)
			return 0
		}
		if err := st.EnsureFavorites(); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: %v\n", err)
			return 1
		}
		return prependPlaylistTrackIDs(st, dst, ids, false, stdout, stderr)
	}
	dst, ok := lookupPlaylistForCLI(st, dstNameTrim, stderr)
	if !ok {
		if dryRun {
			unique, err := st.UniquePlaylistName(dstNameTrim)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: %v\n", err)
				return 1
			}
			_, _ = fmt.Fprintf(stdout, "Would prepend %d tracks into %s\n", len(ids), unique)
			return 0
		}
		pl, count, err := st.CreatePlaylistFromTrackIDs(dstNameTrim, ids)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Prepended %d tracks into %s\n", count, pl.Name)
		return 0
	}
	if dryRun {
		added := countMissingPlaylistTracks(st, dst.ID, srcTracks)
		if added < 0 {
			_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: write failed\n")
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would prepend %d tracks into %s\n", added, dst.Name)
		return 0
	}
	seen := make(map[string]struct{}, len(ids))
	added := 0
	pos := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(dst.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: %v\n", err)
			return 1
		}
		if in {
			continue
		}
		ok, err := st.InsertTrackAtPosition(dst.ID, id, pos)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: prepend playlist: %v\n", err)
			return 1
		}
		if ok {
			added++
			pos++
		}
	}
	_, _ = fmt.Fprintf(stdout, "Prepended %d tracks into %s\n", added, dst.Name)
	return 0
}
