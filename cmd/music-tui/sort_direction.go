package main

import (
	"slices"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// sortDesc is set from the --sort-desc flag once per CLI invocation. The CLI
// runs single-threaded, so the helpers below read it directly instead of
// threading a boolean through every list mode.
var (
	sortDesc    bool
	sortByField string // --sort-by value of the current CLI invocation
)

// reverseIfSortDesc flips a sorted slice when --sort-desc is active.  For
// stable sorts this yields the reverse comparison with tied items reversed too.
func reverseIfSortDesc[T any](s []T) {
	if sortDesc && len(s) > 1 {
		slices.Reverse(s)
	}
}

// cachedPlayCounts holds the play statistics loaded once per invocation after
// the database is opened; only populated when --sort-by is "plays" or
// "last_played".
var cachedPlayCounts map[string]library.PlaySortStats

// primePlayCounts loads the cumulative play statistics for sortByField
// "plays" or "last_played" once the database is open, so every
// sortTracksByField call in the mode uses the same snapshot without
// re-querying.
func primePlayCounts(st *store.Store) {
	cachedPlayCounts = nil
	cachedSearchPlays = nil
	cachedSearchPlaysStore = st
	field := strings.TrimSpace(sortByField)
	if (field != "plays" && field != "last_played") || st == nil {
		return
	}
	if counts, err := st.TrackPlayStatsMap(); err == nil {
		cachedPlayCounts = counts
	}
}

// cachedSearchPlays holds the id->play-count lookup primed for the CLI
// search filter so k: play-count tokens work in every --query mode.
var (
	cachedSearchPlays      map[string]int
	cachedSearchPlaysStore *store.Store
)

// primeSearchPlayCounts loads the k: play-count lookup from st (if it is not
// already cached for that store) and returns it.
func primeSearchPlayCounts(st *store.Store) map[string]int {
	if st == nil {
		return nil
	}
	if cachedSearchPlaysStore == st && cachedSearchPlays != nil {
		return cachedSearchPlays
	}
	counts, err := st.TrackPlayCounts()
	if err != nil {
		return nil
	}
	cachedSearchPlays = counts
	cachedSearchPlaysStore = st
	return counts
}

// cliSearchPlayCounts returns the play-count lookup needed by a filter query;
// it loads the snapshot lazily when query contains a k: token.
func cliSearchPlayCounts(st *store.Store, query string) (map[string]int, error) {
	if !library.QueryHasPlayCount(query) {
		return nil, nil
	}
	counts, err := st.TrackPlayCounts()
	if err != nil {
		return nil, err
	}
	cachedSearchPlays = counts
	cachedSearchPlaysStore = st
	return counts, nil
}

// cliSearchPlayCountsFromCache returns the primed play-count lookup when
// query contains a k: token, or nil otherwise; helpers whose caller has no
// error return path use it after primeSearchPlayCounts ran in main.
func cliSearchPlayCountsFromCache(query string) map[string]int {
	if !library.QueryHasPlayCount(query) {
		return nil
	}
	return cachedSearchPlays
}

// sortTracksWithPlays sorts tracks in place by order, injecting the loaded
// play statistics for library.SortPlayCount and library.SortLastPlayed and
// applying --sort-desc with the field-aware semantics (unplayed tracks stay
// last when reversed).
func sortTracksWithPlays(tracks []library.Track, order library.SortOrder, plays map[string]library.PlaySortStats) {
	library.SortTracksWithStats(tracks, order, plays, sortDesc)
}

// sortCLITracks sorts tracks in place by the named sort field using the
// shared play-count snapshot and the --sort-desc direction semantics.
func sortCLITracks(tracks []library.Track, field string) {
	field = strings.TrimSpace(field)
	if field == "" {
		return
	}
	order := library.ParseSortOrder(field)
	var plays map[string]library.PlaySortStats
	if order == library.SortPlayCount || order == library.SortLastPlayed {
		plays = cachedPlayCounts
	}
	sortTracksWithPlays(tracks, order, plays)
}
