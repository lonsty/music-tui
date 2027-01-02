package tui

import (
	"github.com/lonsty/music-tui/internal/library"
)

// searchField identifies the field selected by a search prefix.
type searchField = library.SearchField

const (
	searchFieldAny         = library.SearchFieldAny
	searchFieldArtist      = library.SearchFieldArtist
	searchFieldAlbum       = library.SearchFieldAlbum
	searchFieldTitle       = library.SearchFieldTitle
	searchFieldFormat      = library.SearchFieldFormat
	searchFieldGenre       = library.SearchFieldGenre
	searchFieldYear        = library.SearchFieldYear
	searchFieldPath        = library.SearchFieldPath
	searchFieldTrackNumber = library.SearchFieldTrackNumber
	searchFieldComment     = library.SearchFieldComment
	searchFieldRating      = library.SearchFieldRating
)

// parseSearchQuery splits the raw query into an optional field prefix and the
// lower-cased search term.  Prefixes are: s: artist, a: album, t: title,
// f: format, g: genre, y: year, p: path, n: track number.  Unknown prefixes
// are treated as plain text.
func parseSearchQuery(raw string) (searchField, string) { return library.ParseSearchQuery(raw) }

// isASCII reports whether s contains no byte >= 0x80.
func isASCII(s string) bool { return library.IsASCII(s) }

// containsFold reports whether s contains the lower-cased query q
// case-insensitively.
func containsFold(s, q string) bool { return library.ContainsFold(s, q) }

// containsFoldPre is containsFold with the query's ASCII-ness precomputed.
func containsFoldPre(s, q string, qASCII bool) bool { return library.ContainsFoldPre(s, q, qASCII) }

// searchPlayCount returns the cumulative play count for id from stats; a nil
// map or a missing entry counts as 0 plays.
func searchPlayCount(stats map[string]library.PlaySortStats, id string) int {
	if stats == nil {
		return 0
	}
	return stats[id].Plays
}

// queryHasPlayCount reports whether raw contains a k: play-count token, used
// to trigger a lazy play-count load before filtering.
func queryHasPlayCount(raw string) bool {
	return library.QueryHasPlayCount(raw)
}

// trackMatchesQuery reports whether t matches the parsed search query.
func trackMatchesQuery(t library.Track, field searchField, q string) bool {
	return library.TrackMatchesQuery(t, field, q)
}

// searchToken is one whitespace-delimited term of a multi-token search
// query, with its optional field prefix already parsed.
type searchToken = library.SearchToken

// tokenizeSearch splits raw into AND-ed search tokens.
func tokenizeSearch(raw string) []searchToken { return library.TokenizeSearch(raw) }

// tokenASCIIFlags precomputes isASCII for every token term once per scan.
func tokenASCIIFlags(tokens []searchToken) []bool { return library.TokenASCIIFlags(tokens) }

// matchTrackQuery reports whether t matches the raw search query using the
// shared search semantics (k: tokens never match without play statistics).
func matchTrackQuery(t library.Track, raw string) bool { return library.MatchTrackQuery(t, raw) }

// matchTrackQueryInStats matches t against raw using the loaded play-count
// map so k: tokens work everywhere in the TUI.  Single-track callers compile
// raw on demand; scanning loops hoist compileTrackQuery out of the loop.
func (a *App) matchTrackQueryInStats(t library.Track, raw string) bool {
	return a.planMatchesTrack(compileTrackQuery(raw), t)
}

// compileTrackQuery compiles raw once for scanning many candidate tracks.
// A nil plan matches every track (empty query); otherwise the plan is built
// with the same tokenisation and ASCII flags as selectTrackIndicesWithStats.
func compileTrackQuery(raw string) *library.TrackMatchPlan {
	tokens := tokenizeSearch(raw)
	if len(tokens) == 0 {
		return nil
	}
	return library.NewTrackMatchPlan(tokens, tokenASCIIFlags(tokens))
}

// planMatchesTrack reports whether t satisfies a compiled plan with plays
// consulted by k: tokens.  A nil plan matches every track.
func (a *App) planMatchesTrack(plan *library.TrackMatchPlan, t library.Track) bool {
	return plan.MatchPlays(t, searchPlayCount(a.playCounts, t.ID))
}

// ensurePlayCountsForQuery lazily loads the play-count snapshot when a k:
// query runs before any counts were cached (the normal startup path loads
// them in newApp; this covers apps whose store became available later).
func (a *App) ensurePlayCountsForQuery(raw string) {
	if a.playCounts != nil || a.st == nil || !queryHasPlayCount(raw) {
		return
	}
	if counts, err := a.st.TrackPlayStatsMap(); err == nil {
		a.playCounts = counts
	}
}

// playCountLookupForQuery returns an id->plays map for store helpers that
// filter by the shared search query; nil when raw has no k: token.
func (a *App) playCountLookupForQuery(raw string) map[string]int {
	if !queryHasPlayCount(raw) || len(a.playCounts) == 0 {
		return nil
	}
	out := make(map[string]int, len(a.playCounts))
	for id, st := range a.playCounts {
		out[id] = st.Plays
	}
	return out
}

// anyActiveFilterUsesPlayCount reports whether any active search filter holds
// a k: play-count token, so reloaded counts must re-run the filter.
func (a *App) anyActiveFilterUsesPlayCount() bool {
	for _, q := range []string{a.lastQuery, a.plSearchQuery, a.addInput.Value(), a.qQuery, a.rQuery, a.tpQuery, a.dupQuery, a.lsQuery, a.helpQuery} {
		if queryHasPlayCount(q) {
			return true
		}
	}
	return false
}

// refilterPlayCountQueries re-runs every active search filter that contains a
// k: play-count token after the play-count snapshot changed.
func (a *App) refilterPlayCountQueries() {
	if queryHasPlayCount(a.lastQuery) {
		a.applyFilter()
	}
	if a.playlistOwnsSearchInput() && queryHasPlayCount(a.plSearchQuery) {
		a.applyPlaylistFilter()
	}
	if queryHasPlayCount(a.addInput.Value()) {
		a.applyAddFilter()
	}
	if queryHasPlayCount(a.qQuery) {
		a.rebuildQueueVisibleFilter()
	}
	if queryHasPlayCount(a.rQuery) && a.recentSearchScope() {
		a.applyRecentFilter()
	}
	if queryHasPlayCount(a.tpQuery) && a.topPlayedSearchScope() {
		a.applyTopPlayedFilter()
	}
	if queryHasPlayCount(a.dupQuery) && a.duplicatesSearchScope() {
		a.applyDuplicatesFilter()
	}
	if queryHasPlayCount(a.lsQuery) {
		a.recomputeListeningStats()
	}
}

// selectTrackIndices filters tracks by the raw query and the active format
// preference, returning positions into tracks.  It is shared by the Local tab
// search and the add-to-playlist panel so both use identical semantics.
//
// The scan works on positions only: tracks are never copied, and the format
// preference is applied to the position list rather than to a materialised
// slice of Track values.
func selectTrackIndices(tracks []library.Track, raw string, pref formatPreference) []int {
	return selectTrackIndicesWithStats(tracks, raw, pref, nil)
}

// selectTrackIndicesWithStats is selectTrackIndices with the play-count map
// consulted by k: tokens.
func selectTrackIndicesWithStats(tracks []library.Track, raw string, pref formatPreference, stats map[string]library.PlaySortStats) []int {
	tokens := tokenizeSearch(raw)
	if len(tokens) == 0 {
		// Empty query matches every track: build the identity positions
		// directly instead of running the per-track matcher and stats lookup.
		positions := make([]int, len(tracks))
		for i := range positions {
			positions[i] = i
		}
		return applyFormatPreferenceIndices(tracks, positions, pref)
	}
	plan := library.NewTrackMatchPlan(tokens, tokenASCIIFlags(tokens))
	needsPlays := plan.NeedsPlays()

	positions := make([]int, 0, len(tracks))
	for i := range tracks {
		plays := 0
		if needsPlays {
			plays = searchPlayCount(stats, tracks[i].ID)
		}
		if plan.MatchPlaysPtr(&tracks[i], plays) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}

// selectDrilldownIndices filters the full track slice restricted to the
// track IDs of a drilled-down group.  It returns positions into tracks
// directly, avoiding the intermediate copy and ID remapping of the generic
// path.
func selectDrilldownIndices(tracks []library.Track, ids map[string]bool, raw string, pref formatPreference) []int {
	return selectDrilldownIndicesWithStats(tracks, ids, raw, pref, nil)
}

// selectDrilldownIndicesWithStats is selectDrilldownIndices with the
// play-count map consulted by k: tokens.
func selectDrilldownIndicesWithStats(tracks []library.Track, ids map[string]bool, raw string, pref formatPreference, stats map[string]library.PlaySortStats) []int {
	tokens := tokenizeSearch(raw)
	if len(tokens) == 0 {
		positions := make([]int, 0, len(ids))
		for i := range tracks {
			if ids[tracks[i].ID] {
				positions = append(positions, i)
			}
		}
		return applyFormatPreferenceIndices(tracks, positions, pref)
	}
	plan := library.NewTrackMatchPlan(tokens, tokenASCIIFlags(tokens))
	needsPlays := plan.NeedsPlays()

	positions := make([]int, 0, len(ids))
	for i := range tracks {
		if !ids[tracks[i].ID] {
			continue
		}
		plays := 0
		if needsPlays {
			plays = searchPlayCount(stats, tracks[i].ID)
		}
		if plan.MatchPlaysPtr(&tracks[i], plays) {
			positions = append(positions, i)
		}
	}
	return applyFormatPreferenceIndices(tracks, positions, pref)
}
