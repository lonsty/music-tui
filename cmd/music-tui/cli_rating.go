package main

import (
	"fmt"
	"io"

	"github.com/lonsty/music-tui/internal/store"
)

// runRateTracks sets the star rating (clamped to 0..5) of the given track
// paths, counting only tracks whose stored rating changed.
func runRateTracks(st *store.Store, paths []string, rating int, dryRun bool, stdout, stderr io.Writer) int {
	ids, ok := favoriteTrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	return applyRatingChange(st, ids, rating, dryRun, stdout, stderr)
}

// applyRatingChange sets rating on ids and prints the rated/updated summary
// (or its dry-run preview), counting only tracks whose rating really changes.
func applyRatingChange(st *store.Store, ids []string, rating int, dryRun bool, stdout, stderr io.Writer) int {
	rating = store.NormalizeRating(rating)
	if dryRun {
		changed, err := countRatingChanges(st, ids, rating)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: rate: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would rate %d tracks\n", changed)
		return 0
	}
	changed, err := st.SetTrackRatings(ids, rating)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: rate: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Rated %d tracks\n", changed)
	return 0
}

// countRatingChanges returns how many of ids exist in the library with a
// different stored rating than rating.
func countRatingChanges(st *store.Store, ids []string, rating int) (int, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return 0, err
	}
	byID := make(map[string]int, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = store.NormalizeRating(tracks[i].Rating)
	}
	seen := make(map[string]struct{}, len(ids))
	changed := 0
	for _, id := range ids {
		if _, ok := byID[id]; !ok {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if byID[id] != rating {
			changed++
		}
	}
	return changed, nil
}

// runRatePlaylist sets the star rating of every library track of the named
// playlist (Favorites accepted case-insensitively).
func runRatePlaylist(st *store.Store, name string, rating int, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: rate: %v\n", err)
		return 1
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return applyRatingChange(st, ids, rating, dryRun, stdout, stderr)
}

// runRateSearch sets the star rating of every library track matching any of
// queries using the shared search semantics; multiple queries are unioned and
// deduplicated.
func runRateSearch(st *store.Store, queries []string, rating int, dryRun bool, stdout, stderr io.Writer) int {
	seen := make(map[string]struct{})
	var ids []string
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		for i := range matched {
			if _, dup := seen[matched[i].ID]; dup {
				continue
			}
			seen[matched[i].ID] = struct{}{}
			ids = append(ids, matched[i].ID)
		}
	}
	return applyRatingChange(st, ids, rating, dryRun, stdout, stderr)
}

// runClearRatings resets every non-zero track rating to 0.
func runClearRatings(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	n, err := countRatedTracks(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear ratings: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d ratings\n", n)
		return 0
	}
	cleared, err := st.ClearTrackRatings()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear ratings: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d ratings\n", cleared)
	return 0
}

// countRatedTracks returns how many library tracks have a non-zero rating.
func countRatedTracks(st *store.Store) (int, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return 0, err
	}
	n := 0
	for i := range tracks {
		if store.NormalizeRating(tracks[i].Rating) > 0 {
			n++
		}
	}
	return n, nil
}

// ratingSummary formats the "Rating: N/5" value used by --track-info.
func ratingSummary(r int) string {
	return fmt.Sprintf("%d/%d", store.NormalizeRating(r), store.MaxTrackRating)
}
