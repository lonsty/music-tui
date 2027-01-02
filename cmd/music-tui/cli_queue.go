package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"path/filepath"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// parseQueueIDs decodes the persisted play-queue JSON array.  Malformed or
// empty values yield nil so the queue simply starts empty.
func parseQueueIDs(raw string) []string {
	if raw == "" {
		return nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil
	}
	out := ids[:0]
	for _, id := range ids {
		if id != "" {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseArgs parses command-line arguments. It returns run=false with an exit
// code when the process should exit without starting the TUI (version, help
// or an invalid option). On success musicDir is the optional positional
// music directory argument (empty when absent).

// runQueueTracks appends the library tracks matching paths to the persisted
// play queue (skipping IDs already queued, keeping parameter order).  Any
// unknown or unsupported path fails the whole command without writing.
func runQueueTracks(st *store.Store, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	cleanPaths := make([]string, len(paths))
	for i, p := range paths {
		cleanPaths[i] = filepath.Clean(strings.TrimSpace(p))
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(cleanPaths))
	for i, p := range cleanPaths {
		if p == "" || !library.IsSupportedAudio(p) {
			_, _ = fmt.Fprintf(stderr, "music-tui: not an audio file: %s\n", paths[i])
			return 1
		}
		id, ok := byPath[p]
		if !ok {
			_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", paths[i])
			return 1
		}
		ids = append(ids, id)
	}

	if dryRun {
		fresh, _ := freshQueueIDs(st, ids)
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks\n", len(fresh))
		return 0
	}
	added, err := appendQueueIDs(st, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// appendQueueIDs appends ids to the persisted play queue in order, skipping
// IDs already queued, and returns how many were added.
func appendQueueIDs(st *store.Store, ids []string) (int, error) {
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(ids))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	added := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		existing = append(existing, id)
		added++
	}
	if added > 0 {
		encoded, err := json.Marshal(existing)
		if err != nil {
			return 0, fmt.Errorf("encode queue: %w", err)
		}
		if err := st.SetSetting(store.KeyQueueIDs, string(encoded)); err != nil {
			return 0, fmt.Errorf("save queue: %w", err)
		}
	}
	return added, nil
}

// prependQueueIDs inserts the fresh IDs of ids (not already queued, deduped
// in parameter order) at the front of the persisted play queue and returns
// how many were added.
// freshQueueIDs returns the IDs of ids that are not already queued, deduped
// in parameter order, together with the existing persisted queue IDs.
func freshQueueIDs(st *store.Store, ids []string) (fresh, existing []string) {
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing = parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(ids))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	fresh = make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		fresh = append(fresh, id)
	}
	return fresh, existing
}

// prependQueueIDs inserts the fresh IDs of ids (not already queued, deduped
// in parameter order) at the front of the persisted play queue and returns
// how many were added.
func prependQueueIDs(st *store.Store, ids []string) (int, error) {
	fresh, existing := freshQueueIDs(st, ids)
	if len(fresh) == 0 {
		return 0, nil
	}
	combined := make([]string, 0, len(fresh)+len(existing))
	combined = append(combined, fresh...)
	combined = append(combined, existing...)
	if err := saveQueueIDs(st, combined); err != nil {
		return 0, err
	}
	return len(fresh), nil
}

// runQueueNext inserts the library tracks matching paths at the front of the
// persisted play queue (skipping IDs already queued, keeping parameter order).
// Any unknown or unsupported path fails the whole command without writing.
func runQueueNext(st *store.Store, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	fresh, _ := freshQueueIDs(st, ids)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks\n", len(fresh))
		return 0
	}
	if _, err := prependQueueIDs(st, ids); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", len(fresh))
	return 0
}

// runImportQueueNext inserts the library tracks listed in the M3U file at
// path at the front of the persisted play queue, in file order.  Paths that do
// not match a library track are skipped silently.
func runImportQueueNext(st *store.Store, path string, dryRun bool, stdout, stderr io.Writer) int {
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
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		if id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			ids = append(ids, id)
		}
	}
	if dryRun {
		fresh, _ := freshQueueIDs(st, ids)
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks\n", len(fresh))
		return 0
	}
	added, err := prependQueueIDs(st, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// runImportQueue appends the library tracks listed in the M3U file at path to
// the persisted play queue, in file order.  Paths that do not match a library
// track are skipped silently.
func runImportQueue(st *store.Store, path string, dryRun bool, stdout, stderr io.Writer) int {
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
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		if id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			ids = append(ids, id)
		}
	}
	if dryRun {
		fresh, _ := freshQueueIDs(st, ids)
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks\n", len(fresh))
		return 0
	}
	added, err := appendQueueIDs(st, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// matchLibraryTracks returns the library tracks matching query in library
// order using the shared search semantics.

// runSortQueue stably sorts the persisted queue's library-present entries by
// field using the shared library sort semantics.  Missing entries keep their
// original queue positions, matching the TUI queue.sort behaviour.
func runSortQueue(st *store.Store, field string, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sort queue: %v\n", err)
		return 1
	}
	present := make([]library.Track, 0, len(ids))
	slots := make([]int, 0, len(ids))
	for i, id := range ids {
		if tr, ok := byID[id]; ok {
			present = append(present, tr)
			slots = append(slots, i)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would sort %d queued tracks\n", len(present))
		return 0
	}
	if len(present) > 1 {
		sortCLITracks(present, field)
		sorted := append([]string(nil), ids...)
		for k, slot := range slots {
			sorted[slot] = present[k].ID
		}
		if err := saveQueueIDs(st, sorted); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sort queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Sorted %d queued tracks\n", len(present))
	return 0
}

// runShufflePlaylist shuffles the named playlist's library tracks with the
// same Fisher-Yates semantics as the TUI and prints a one-line summary.

// runSaveQueuePlaylist saves the persisted play queue as a new playlist in
// queue order; missing tracks are skipped and name collisions get a numeric
// suffix. The queue itself is not modified.
func runSaveQueuePlaylist(st *store.Store, name, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
		return 1
	}
	ids := maybeDropSkippedQueueIDs(st, parseQueueIDs(raw))
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
		return 1
	}
	byID := make(map[string]library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = tracks[i]
	}
	// Resolve queue IDs to library tracks in queue order, skipping missing and
	// duplicate IDs, then apply the shared filter, sort and limit modifiers.
	seen := make(map[string]bool, len(ids))
	queueTracks := make([]library.Track, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		tr, ok := byID[id]
		if !ok {
			continue
		}
		seen[id] = true
		queueTracks = append(queueTracks, tr)
	}
	queueTracks = filterTracksByQuery(queueTracks, query)
	sortTracksByField(queueTracks, sortBy)
	queueTracks = applyLimit(queueTracks, limit)
	saveIDs := make([]string, len(queueTracks))
	for i := range queueTracks {
		saveIDs[i] = queueTracks[i].ID
	}
	if dryRun {
		unique, err := st.NewPlaylistNameAvoidingFavorites(strings.TrimSpace(name))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would save %d tracks to %s\n", len(saveIDs), unique)
		return 0
	}
	pl, count, err := st.CreatePlaylistFromTrackIDs(name, saveIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Saved %d tracks to %s\n", count, pl.Name)
	return 0
}

// runClearQueue clears the persisted play queue and prints how many entries
// were removed.  History, stats and playlists are untouched.
func runClearQueue(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue: %v\n", err)
		return 1
	}
	n := len(parseQueueIDs(raw))
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d queued tracks\n", n)
		return 0
	}
	if err := st.SetSetting(store.KeyQueueIDs, "[]"); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue: %v\n", err)
		return 1
	}
	if err := st.SetSetting(store.KeyQueueSkipped, ""); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d queued tracks\n", n)
	return 0
}

// countQueuedSkippedMarkers counts the skip markers of queue_skipped whose ID
// is still present in the persisted queue ids.
func countQueuedSkippedMarkers(ids, skippedIDs []string) int {
	inQueue := make(map[string]bool, len(ids))
	for _, id := range ids {
		inQueue[id] = true
	}
	seen := make(map[string]bool, len(skippedIDs))
	n := 0
	for _, id := range skippedIDs {
		if inQueue[id] && !seen[id] {
			seen[id] = true
			n++
		}
	}
	return n
}

// runClearQueueSkipped clears every skip marker of the persisted play queue
// while leaving queue_ids untouched.
func runClearQueueSkipped(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	rawIDs, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue skipped: %v\n", err)
		return 1
	}
	rawSkipped, err := st.GetSetting(store.KeyQueueSkipped)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue skipped: %v\n", err)
		return 1
	}
	n := countQueuedSkippedMarkers(parseQueueIDs(rawIDs), parseQueueIDs(rawSkipped))
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d skip markers\n", n)
		return 0
	}
	if err := st.SetSetting(store.KeyQueueSkipped, ""); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue skipped: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d skip markers\n", n)
	return 0
}

// runQueueRemoveSkipped removes every persisted queue entry flagged skipped
// (queue_skipped) and clears the skip markers, printing how many entries were
// removed.  With dryRun it only prints the preview and writes nothing.
func runQueueRemoveSkipped(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	rawIDs, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove queue skipped: %v\n", err)
		return 1
	}
	rawSkipped, err := st.GetSetting(store.KeyQueueSkipped)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: remove queue skipped: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(rawIDs)
	skipSet := make(map[string]bool, len(rawSkipped))
	for _, id := range parseQueueIDs(rawSkipped) {
		skipSet[id] = true
	}
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if skipSet[id] {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d skipped tracks from the queue\n", removed)
		return 0
	}
	if err := saveQueueIDs(st, kept); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
		return 1
	}
	if err := st.SetSetting(store.KeyQueueSkipped, ""); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue skipped: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d skipped tracks from the queue\n", removed)
	return 0
}

// saveQueueIDs persists ids as the JSON queue_ids setting, storing an empty
// array rather than null when ids is empty.
func saveQueueIDs(st *store.Store, ids []string) error {
	if ids == nil {
		ids = []string{}
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("encode queue: %w", err)
	}
	return st.SetSetting(store.KeyQueueIDs, string(encoded))
}

// runQueueRemove drops every queued entry whose track path matches one of
// paths (cleaned comparison against the library).  Paths that match no library
// track or are not queued are skipped silently.  The printed count is the
// number of queue entries removed.
func runQueueRemove(st *store.Store, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	drop := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		if id, ok := idByPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			drop[id] = struct{}{}
		}
	}
	return removeQueueIDs(st, drop, dryRun, stdout, stderr)
}

// runQueueRemoveMixed combines --queue-remove <path>, --queue-remove-playlist
// <name> and --queue-remove-search <query> removals: the union of the matched
// track IDs is dropped from the persisted queue in one pass.  Search queries
// share the TUI search semantics and match library tracks only.
func runQueueRemoveMixed(st *store.Store, names, paths, queries []string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	drop := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		if id, ok := idByPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			drop[id] = struct{}{}
		}
	}
	for _, name := range names {
		pl, ok := lookupPlaylistForCLI(st, name, stderr)
		if !ok {
			return 1
		}
		plTracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
			return 1
		}
		for i := range plTracks {
			drop[plTracks[i].ID] = struct{}{}
		}
	}
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		for i := range matched {
			drop[matched[i].ID] = struct{}{}
		}
	}
	return removeQueueIDs(st, drop, dryRun, stdout, stderr)
}

// removeQueueIDs drops every persisted queue entry whose ID is in drop.
func removeQueueIDs(st *store.Store, drop map[string]struct{}, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue remove: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, ok := drop[id]; ok {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d tracks from the queue\n", removed)
		return 0
	}
	if removed > 0 {
		if err := saveQueueIDs(st, kept); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d tracks from the queue\n", removed)
	return 0
}

// runDedupeQueue removes duplicate track IDs from the persisted play queue,
// keeping the first occurrence of each ID in order (dangling IDs included).
func runDedupeQueue(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: dedupe queue: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(ids))
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			removed++
			continue
		}
		seen[id] = struct{}{}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d duplicate tracks from the queue\n", removed)
		return 0
	}
	if removed > 0 {
		if err := saveQueueIDs(st, kept); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d duplicate tracks from the queue\n", removed)
	return 0
}

// runQueuePruneDuplicates removes the non-best copies of every duplicate
// song identity from the persisted play queue.  Queue entries that resolve to
// library tracks are grouped by library.DuplicateIdentity; groups with two or
// more entries keep the highest-quality entry (the earliest one on ties) and
// drop the rest.  Dangling IDs and unique entries keep their original
// positions.  Skip markers of removed entries are dropped from
// queue_skipped.  With dryRun it only prints how many entries would go.
func runQueuePruneDuplicates(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue prune duplicates: %v\n", err)
		return 1
	}
	type dupMember struct {
		pos     int
		quality int
		id      string
	}
	members := make(map[string][]dupMember)
	for pos, id := range ids {
		tr, ok := byID[id]
		if !ok {
			continue
		}
		key := library.DuplicateIdentity(tr)
		members[key] = append(members[key], dupMember{pos: pos, quality: library.QualityOf(tr.Format()), id: id})
	}
	dropPos := make(map[int]struct{})
	dropID := make(map[string]struct{})
	for _, group := range members {
		if len(group) < 2 {
			continue
		}
		best := 0
		for i := 1; i < len(group); i++ {
			if group[i].quality > group[best].quality {
				best = i
			}
		}
		for i, m := range group {
			if i == best {
				continue
			}
			dropPos[m.pos] = struct{}{}
			dropID[m.id] = struct{}{}
		}
	}
	removed := len(dropPos)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d duplicate tracks from the queue\n", removed)
		return 0
	}
	if removed == 0 {
		_, _ = fmt.Fprintf(stdout, "Removed 0 duplicate tracks from the queue\n")
		return 0
	}
	kept := make([]string, 0, len(ids)-removed)
	for pos, id := range ids {
		if _, drop := dropPos[pos]; drop {
			continue
		}
		kept = append(kept, id)
	}
	if err := saveQueueIDs(st, kept); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
		return 1
	}
	if raw, err := st.GetSetting(store.KeyQueueSkipped); err == nil {
		if next, changed := pruneQueueSkippedRaw(raw, dropID); changed {
			if err := st.SetSetting(store.KeyQueueSkipped, next); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
				return 1
			}
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d duplicate tracks from the queue\n", len(ids)-len(kept))
	return 0
}

// runQueuePrune removes queued IDs that no longer exist in the library while
// keeping the remaining entries in order.
func runQueuePrune(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue prune: %v\n", err)
		return 1
	}
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, ok := byID[id]; !ok {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks from the queue\n", removed)
		return 0
	}
	if removed > 0 {
		if err := saveQueueIDs(st, kept); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks from the queue\n", removed)
	return 0
}

// runQueueMissingLast reorders the persisted queue so entries still present
// in the library come first and dangling IDs move to the end, each group
// keeping its relative order.  Prints how many missing entries moved.
func runQueueMissingLast(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue missing last: %v\n", err)
		return 1
	}
	present := make([]string, 0, len(ids))
	missing := make([]string, 0)
	for _, id := range ids {
		if _, ok := byID[id]; ok {
			present = append(present, id)
		} else {
			missing = append(missing, id)
		}
	}
	combined := append(present, missing...)
	changed := len(combined) != len(ids)
	if !changed {
		for i := range ids {
			if ids[i] != combined[i] {
				changed = true
				break
			}
		}
	}
	moved := 0
	if changed {
		moved = len(missing)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would move %d missing entries to the end of the queue\n", moved)
		return 0
	}
	if changed {
		if err := saveQueueIDs(st, combined); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Moved %d missing entries to the end of the queue\n", moved)
	return 0
}

// runQueueMove moves the first queued entry matching path to the zero-based
// target index (clamped to the queue bounds) and persists the new order.  It
// prints a one-line summary with the track title and 1-based position.
func runQueueMove(st *store.Store, path string, toIndex int, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	targetID, ok := idByPath[filepath.Clean(strings.TrimSpace(path))]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: track not in library: %s\n", path)
		return 1
	}
	from := -1
	for i, id := range ids {
		if id == targetID {
			from = i
			break
		}
	}
	if from < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: track not in queue: %s\n", path)
		return 1
	}
	to := toIndex
	if to > len(ids)-1 {
		to = len(ids) - 1
	}
	if to < 0 {
		to = 0
	}
	if dryRun {
		title := ""
		for i := range tracks {
			if tracks[i].ID == targetID {
				title = tracks[i].DisplayTitle()
				break
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would move %s to position %d\n", title, to+1)
		return 0
	}
	moved := ids[from]
	rest := make([]string, 0, len(ids)-1)
	rest = append(rest, ids[:from]...)
	rest = append(rest, ids[from+1:]...)
	reordered := make([]string, 0, len(ids))
	reordered = append(reordered, rest[:to]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, rest[to:]...)
	if err := saveQueueIDs(st, reordered); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
		return 1
	}
	title := ""
	for i := range tracks {
		if tracks[i].ID == targetID {
			title = tracks[i].DisplayTitle()
			break
		}
	}
	_, _ = fmt.Fprintf(stdout, "Moved %s to position %d\n", title, to+1)
	return 0
}

// runQueueInsertAt inserts the library tracks matching paths into the
// persisted queue at the zero-based index (clamped to [0, len]) in parameter
// order, skipping IDs already queued.  Any unknown or unsupported path fails
// the whole command without writing.
func runQueueInsertAt(st *store.Store, paths []string, index int, dryRun bool, stdout, stderr io.Writer) int {
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	return insertQueueIDs(st, ids, index, dryRun, stdout, stderr)
}

// runQueueInsertSearch matches library tracks with each query using the
// shared search syntax, sorts and limits the combined result, then inserts
// the tracks not already queued at the zero-based queue index.
func runQueueInsertSearch(st *store.Store, queries []string, sortBy string, limit, index int, dryRun bool, stdout, stderr io.Writer) int {
	var ids []string
	seenQuery := make(map[string]struct{})
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		sortTracksByField(matched, sortBy)
		matched = applyLimit(matched, limit)
		for i := range matched {
			if _, dup := seenQuery[matched[i].ID]; dup {
				continue
			}
			seenQuery[matched[i].ID] = struct{}{}
			ids = append(ids, matched[i].ID)
		}
	}
	return insertQueueIDs(st, ids, index, dryRun, stdout, stderr)
}

// insertQueueIDs inserts ids into the persisted queue starting at index
// (clamped to [0, len(queue)]), skipping IDs already queued.
func insertQueueIDs(st *store.Store, ids []string, index int, dryRun bool, stdout, stderr io.Writer) int {
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(ids))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	fresh := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		fresh = append(fresh, id)
	}
	at := index
	if at < 0 {
		at = 0
	}
	if at > len(existing) {
		at = len(existing)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would insert %d tracks into the queue at position %d\n", len(fresh), at+1)
		return 0
	}
	if len(fresh) > 0 {
		combined := make([]string, 0, len(existing)+len(fresh))
		combined = append(combined, existing[:at]...)
		combined = append(combined, fresh...)
		combined = append(combined, existing[at:]...)
		if err := saveQueueIDs(st, combined); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Inserted %d tracks into the queue at position %d\n", len(fresh), at+1)
	return 0
}

// runQueueReverse reverses the persisted queue order and prints how many
// entries it contains.
func runQueueReverse(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue reverse: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would reverse %d queued tracks\n", len(ids))
		return 0
	}
	if len(ids) > 1 {
		rev := make([]string, len(ids))
		for i := range ids {
			rev[len(ids)-1-i] = ids[i]
		}
		if err := saveQueueIDs(st, rev); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Reversed %d queued tracks\n", len(ids))
	return 0
}

// shuffleIDsWithRand shuffles ids in place with Fisher-Yates using intn as
// the random source (nil falls back to math/rand.Intn), matching the TUI
// queue.shuffle semantics.  Slices of length < 2 are untouched.
func shuffleIDsWithRand(ids []string, intn func(int) int) {
	if len(ids) < 2 {
		return
	}
	if intn == nil {
		intn = rand.Intn
	}
	for i := len(ids) - 1; i > 0; i-- {
		j := intn(i + 1)
		if j < 0 || j > i {
			j = i
		}
		ids[i], ids[j] = ids[j], ids[i]
	}
}

// runShuffleQueue randomly reorders every persisted queue entry (dangling IDs
// included) using the same Fisher-Yates semantics as the TUI queue.shuffle.
// With dryRun it only prints how many entries would be shuffled.
func runShuffleQueue(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: shuffle queue: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would shuffle %d queued tracks\n", len(ids))
		return 0
	}
	if len(ids) > 1 {
		shuffled := append([]string(nil), ids...)
		shuffleIDsWithRand(shuffled, rand.Intn)
		if err := saveQueueIDs(st, shuffled); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: shuffle queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Shuffled %d queued tracks\n", len(ids))
	return 0
}

// playlistDisplayName returns the user-facing name for a playlist, mapping
// the built-in favorites ID to "Favorites".

// runQueueFromPlaylist queues the named playlist's tracks in playlist order,
// skipping IDs already queued.  front=false appends to the tail; front=true
// inserts the fresh IDs (in playlist order) at the head of the queue.  It
// prints "Queued N tracks from <name>".
// preparePlaylistForQueue resolves the named playlist and returns its tracks
// after applying the optional query filter, sort field and limit.
func preparePlaylistForQueue(st *store.Store, name, query, sortBy string, limit int, stderr io.Writer) (store.Playlist, []library.Track, bool) {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return store.Playlist{}, nil, false
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return store.Playlist{}, nil, false
	}
	tracks = filterTracksByQuery(tracks, query)
	sortTracksByField(tracks, sortBy)
	tracks = applyLimit(tracks, limit)
	return pl, tracks, true
}

// runQueuePlaylistInsert inserts the playlist's (filtered, sorted, limited)
// tracks that are not already queued at the zero-based queue index.
func runQueuePlaylistInsert(st *store.Store, name, query, sortBy string, limit, index int, dryRun bool, stdout, stderr io.Writer) int {
	_, tracks, ok := preparePlaylistForQueue(st, name, query, sortBy, limit, stderr)
	if !ok {
		return 1
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return insertQueueIDs(st, ids, index, dryRun, stdout, stderr)
}

func runQueueFromPlaylist(st *store.Store, name string, front bool, query, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	pl, tracks, ok := preparePlaylistForQueue(st, name, query, sortBy, limit, stderr)
	if !ok {
		return 1
	}
	if !front {
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		if dryRun {
			raw, err := st.GetSetting(store.KeyQueueIDs)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
				return 1
			}
			seen := map[string]struct{}{}
			for _, id := range parseQueueIDs(raw) {
				seen[id] = struct{}{}
			}
			added := 0
			for _, id := range ids {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				added++
			}
			_, _ = fmt.Fprintf(stdout, "Would queue %d tracks from %s\n", added, playlistDisplayName(pl))
			return 0
		}
		added, err := appendQueueIDs(st, ids)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Queued %d tracks from %s\n", added, playlistDisplayName(pl))
		return 0
	}
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
		return 1
	}
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(tracks))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	fresh := make([]string, 0, len(tracks))
	for i := range tracks {
		id := tracks[i].ID
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		fresh = append(fresh, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks from %s\n", len(fresh), playlistDisplayName(pl))
		return 0
	}
	if len(fresh) > 0 {
		combined := append(fresh, existing...)
		if err := saveQueueIDs(st, combined); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks from %s\n", len(fresh), playlistDisplayName(pl))
	return 0
}

// runClearHistory removes every play-history row and prints how many entries
// were removed.  Cumulative play statistics are untouched.

// runExportQueue writes the persisted play queue as an extended M3U file in
// queue order (missing tracks skipped) and prints a one-line summary.
func runExportQueue(st *store.Store, path, query string, absolute, csv bool, sortBy string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export queue: %v\n", err)
		return 1
	}
	ids = maybeDropSkippedQueueIDs(st, ids)
	entries := queueListEntries(ids, byID, query, sortBy)
	queue := make([]library.Track, 0, len(entries))
	for i := range entries {
		if entries[i].present {
			queue = append(queue, entries[i].track)
		}
	}
	queue = applyLimit(queue, limit)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d tracks to %s\n", len(queue), path)
		return 0
	}
	unchanged, err := writeTrackListChecked(path, queue, absolute, csv, "queue")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export queue: %v\n", err)
		return 1
	}
	printExportResult(stdout, path, len(queue), unchanged)
	return 0
}

// queueTrackEntries returns the persisted queue IDs in order together with a
// by-ID map of library tracks.  IDs missing from the library stay in the
// returned slice but have no map entry.
func queueTrackEntries(st *store.Store) ([]string, map[string]library.Track, error) {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		return nil, nil, err
	}
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[string]library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = tracks[i]
	}
	return ids, byID, nil
}

// runQueueTracksList prints the persisted queue's library-present tracks in
// queue order as "artist<TAB>title<TAB>path" lines followed by "<N> tracks".
func runQueueTracksList(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue tracks: %v\n", err)
		return 1
	}
	ids = maybeDropSkippedQueueIDs(st, ids)
	entries := queueListEntries(ids, byID, query, sortBy)
	rawSkipped, _ := st.GetSetting(store.KeyQueueSkipped)
	skipped := make(map[string]bool, len(ids))
	for _, id := range parseQueueIDs(rawSkipped) {
		skipped[id] = true
	}
	n := 0
	for i := range entries {
		if limit > 0 && n >= limit {
			break
		}
		e := &entries[i]
		if !e.present {
			continue
		}
		tr := &e.track
		if skipped[e.id] {
			_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t⊘\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
		} else {
			_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
		}
		n++
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", n)
	return 0
}

// queueListEntry is one slot of the persisted queue for the read-only
// --queue-tracks / --queue-json listings after optional query filtering and
// field sorting.  Missing slots (ID not in the library) have present=false.
type queueListEntry struct {
	id      string
	track   library.Track
	present bool
}

// queueListEntries resolves the persisted queue IDs against the library and
// applies the optional query filter and sort field for the read-only queue
// listings.  With a query only library-present matching entries are kept
// (in queue order) and sorted by field.  Without a query the full queue order
// is kept; a non-empty sort field reorders only the library-present entries
// within their original slots, matching --sort-queue.
func queueListEntries(ids []string, byID map[string]library.Track, query, sortBy string) []queueListEntry {
	tokens := library.TokenizeSearch(query)
	field := strings.TrimSpace(sortBy)
	if len(tokens) > 0 {
		plan := library.NewTrackMatchPlan(tokens, library.TokenASCIIFlags(tokens))
		plays := cliSearchPlayCountsFromCache(query)
		out := make([]queueListEntry, 0, len(ids))
		for _, id := range ids {
			tr, ok := byID[id]
			if !ok || !plan.MatchPlays(tr, plays[id]) {
				continue
			}
			out = append(out, queueListEntry{id: id, track: tr, present: true})
		}
		if field != "" && len(out) > 1 {
			tracks := make([]library.Track, len(out))
			for i := range out {
				tracks[i] = out[i].track
			}
			sortCLITracks(tracks, field)
			for i := range out {
				out[i] = queueListEntry{id: tracks[i].ID, track: tracks[i], present: true}
			}
		}
		return out
	}
	out := make([]queueListEntry, len(ids))
	slots := make([]int, 0, len(ids))
	present := make([]library.Track, 0, len(ids))
	for i, id := range ids {
		tr, ok := byID[id]
		out[i] = queueListEntry{id: id, track: tr, present: ok}
		if ok {
			slots = append(slots, i)
			present = append(present, tr)
		}
	}
	if field != "" && len(present) > 1 {
		sortCLITracks(present, field)
		for k, slot := range slots {
			out[slot] = queueListEntry{id: present[k].ID, track: present[k], present: true}
		}
	}
	return out
}

// queueJSONTrack is a library-present queue slot printed by --queue-json.
type queueJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
	Rating   int    `json:"rating"`
	Missing  bool   `json:"missing"`
	Skipped  bool   `json:"skipped"`
}

// queueJSONMissing is a dangling queue ID: only id and missing=true are kept.
type queueJSONMissing struct {
	ID      string `json:"id"`
	Missing bool   `json:"missing"`
}

// runQueueJSON prints the persisted queue as a JSON array in queue order.
// Dangling IDs are kept with only id and missing=true.
func runQueueJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue json: %v\n", err)
		return 1
	}
	ids = maybeDropSkippedQueueIDs(st, ids)
	entries := queueListEntries(ids, byID, query, sortBy)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	rawSkipped, _ := st.GetSetting(store.KeyQueueSkipped)
	skippedIDs := parseQueueIDs(rawSkipped)
	skipped := make(map[string]bool, len(skippedIDs))
	for _, id := range skippedIDs {
		skipped[id] = true
	}
	out := make([]any, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		if !e.present {
			out = append(out, queueJSONMissing{ID: e.id, Missing: true})
			continue
		}
		tr := &e.track
		out = append(out, queueJSONTrack{
			ID:       e.id,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
			Rating:   store.NormalizeRating(tr.Rating),
			Skipped:  skipped[e.id],
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue json: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runListPlaylists prints one tab-separated "name<TAB>track count" line per
// playlist in display order (Favorites first) and returns the exit code.

// runQueueSkip marks (skipPaths, skipPlaylists, skipQueries) and clears
// (unskipPaths) skipped flags for queued library tracks, persisting the
// queue_skipped setting in queue order.  Unknown paths, playlist members not
// queued and non-matching search results are ignored.  All lists may be
// combined; clearing wins for a track matched by both.  An unknown playlist
// fails with exit code 1.  With dryRun the counts are printed without writing.
// queueSkipRequest collects the skip / unskip targets of one runQueueSkip
// invocation: explicit track paths, playlist names and search queries.
type queueSkipRequest struct {
	skipPaths       []string
	skipPlaylists   []string
	skipQueries     []string
	unskipPaths     []string
	unskipPlaylists []string
	unskipQueries   []string
}

// hasSkip reports whether any skip target flag was provided.
func (r queueSkipRequest) hasSkip() bool {
	return len(r.skipPaths) > 0 || len(r.skipPlaylists) > 0 || len(r.skipQueries) > 0
}

// hasUnskip reports whether any unskip target flag was provided.
func (r queueSkipRequest) hasUnskip() bool {
	return len(r.unskipPaths) > 0 || len(r.unskipPlaylists) > 0 || len(r.unskipQueries) > 0
}

// resolveQueueSkipPlaylistIDs returns the IDs of every track of the named
// playlists.  An unknown playlist fails the whole command with exit code 1.
func resolveQueueSkipPlaylistIDs(st *store.Store, names []string, stderr io.Writer) (map[string]bool, bool) {
	out := make(map[string]bool)
	for _, name := range names {
		pl, ok := lookupPlaylistForCLI(st, name, stderr)
		if !ok {
			return nil, false
		}
		plTracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
			return nil, false
		}
		for i := range plTracks {
			out[plTracks[i].ID] = true
		}
	}
	return out, true
}

// resolveQueueSkipQueryIDs returns the union of the library tracks matching
// every query using the shared search semantics.
func resolveQueueSkipQueryIDs(st *store.Store, queries []string, stderr io.Writer) (map[string]bool, bool) {
	out := make(map[string]bool)
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return nil, false
		}
		for i := range matched {
			out[matched[i].ID] = true
		}
	}
	return out, true
}

func runQueueSkip(st *store.Store, req queueSkipRequest, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	// Resolve playlist and search targets to track IDs before touching the
	// queue so an unknown playlist fails the whole command without writing.
	skipIDs := make(map[string]bool)
	if plIDs, ok := resolveQueueSkipPlaylistIDs(st, req.skipPlaylists, stderr); !ok {
		return 1
	} else {
		for id := range plIDs {
			skipIDs[id] = true
		}
	}
	if qIDs, ok := resolveQueueSkipQueryIDs(st, req.skipQueries, stderr); !ok {
		return 1
	} else {
		for id := range qIDs {
			skipIDs[id] = true
		}
	}
	for _, p := range req.skipPaths {
		if id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			skipIDs[id] = true
		}
	}
	unskipIDs := make(map[string]bool)
	if plIDs, ok := resolveQueueSkipPlaylistIDs(st, req.unskipPlaylists, stderr); !ok {
		return 1
	} else {
		for id := range plIDs {
			unskipIDs[id] = true
		}
	}
	if qIDs, ok := resolveQueueSkipQueryIDs(st, req.unskipQueries, stderr); !ok {
		return 1
	} else {
		for id := range qIDs {
			unskipIDs[id] = true
		}
	}
	for _, p := range req.unskipPaths {
		if id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			unskipIDs[id] = true
		}
	}
	rawQueue, _ := st.GetSetting(store.KeyQueueIDs)
	ids := parseQueueIDs(rawQueue)
	inQueue := make(map[string]bool, len(ids))
	for _, id := range ids {
		inQueue[id] = true
	}
	rawSkipped, _ := st.GetSetting(store.KeyQueueSkipped)
	skipped := make(map[string]bool)
	for _, id := range parseQueueIDs(rawSkipped) {
		if inQueue[id] {
			skipped[id] = true
		}
	}
	hadSkipFlags := req.hasSkip()
	hadUnskipFlags := req.hasUnskip()
	skippedCount := 0
	unskippedCount := 0
	for _, id := range ids {
		if !skipIDs[id] || skipped[id] {
			continue
		}
		skipped[id] = true
		skippedCount++
	}
	for _, id := range ids {
		if !unskipIDs[id] || !skipped[id] {
			continue
		}
		delete(skipped, id)
		unskippedCount++
	}
	if dryRun {
		if hadSkipFlags {
			_, _ = fmt.Fprintf(stdout, "Would skip %d queued tracks\n", skippedCount)
		}
		if hadUnskipFlags {
			_, _ = fmt.Fprintf(stdout, "Would unskip %d queued tracks\n", unskippedCount)
		}
		return 0
	}
	if err := st.SetSetting(store.KeyQueueSkipped, encodeQueueSkippedIDs(ids, skipped)); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue skip: %v\n", err)
		return 1
	}
	if hadSkipFlags {
		_, _ = fmt.Fprintf(stdout, "Skipped %d queued tracks\n", skippedCount)
	}
	if hadUnskipFlags {
		_, _ = fmt.Fprintf(stdout, "Unskipped %d queued tracks\n", unskippedCount)
	}
	return 0
}

// encodeQueueSkippedIDs serialises the skipped IDs of ids in queue order as a
// JSON array ("" when none are flagged, matching the TUI encoder).
func encodeQueueSkippedIDs(ids []string, skipped map[string]bool) string {
	if len(skipped) == 0 || len(ids) == 0 {
		return ""
	}
	out := make([]string, 0, len(skipped))
	seen := make(map[string]bool, len(skipped))
	for _, id := range ids {
		if skipped[id] && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return ""
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

// runSearchQueueNext inserts the tracks matching query at the front of the
// persisted play queue in result order (sharing --search semantics, --sort-by
// and --limit), skipping IDs already queued.  With dryRun it only prints the
// preview.
func runSearchQueueNext(st *store.Store, query string, dryRun bool, sortBy string, limit int, stdout, stderr io.Writer) int {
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
	fresh, _ := freshQueueIDs(st, ids)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks next\n", len(fresh))
		return 0
	}
	if _, err := prependQueueIDs(st, ids); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks next\n", len(fresh))
	return 0
}

// excludeSkippedQueue is set from the --exclude-skipped flag once per CLI
// invocation; the queue export/save/list helpers read it directly.
var excludeSkippedQueue bool

// maybeDropSkippedQueueIDs removes IDs flagged skipped in queue_skipped from
// ids when excludeSkippedQueue is enabled.  The input slice is not modified.
func maybeDropSkippedQueueIDs(st *store.Store, ids []string) []string {
	if !excludeSkippedQueue || len(ids) == 0 {
		return ids
	}
	raw, _ := st.GetSetting(store.KeyQueueSkipped)
	skippedIDs := parseQueueIDs(raw)
	if len(skippedIDs) == 0 {
		return ids
	}
	skipped := make(map[string]bool, len(skippedIDs))
	for _, id := range skippedIDs {
		skipped[id] = true
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !skipped[id] {
			out = append(out, id)
		}
	}
	return out
}
