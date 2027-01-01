package tui

import (
	"time"

	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Playlist track search ────────────────────────────────────────────────────
//
// The Playlist tab's track level has its own filter state so a search inside
// a playlist never touches the Local library's filteredIdxs / cursorPos.  The
// shared searchInput holds whichever query belongs to the scope that is
// currently visible: entering the Playlist tab saves the Local query and
// clears the input, leaving the Playlist tab clears the playlist query and
// restores the saved Local query.

// playlistViewLen returns the number of rows in the playlist track list
// (filtered count while a playlist search is active).
func (a *App) playlistViewLen() int {
	if a.plFiltered != nil {
		return len(a.plFiltered)
	}
	return len(a.plTracks)
}

// playlistIndexOf maps a displayed row position to the real index in plTracks.
// Returns -1 when pos is out of range.
func (a *App) playlistIndexOf(pos int) int {
	if a.plFiltered != nil {
		if pos < 0 || pos >= len(a.plFiltered) {
			return -1
		}
		return a.plFiltered[pos]
	}
	if pos < 0 || pos >= len(a.plTracks) {
		return -1
	}
	return pos
}

// playlistTotalDuration returns the cached total duration of the displayed
// playlist rows, recomputing lazily when the cache was invalidated.
func (a *App) playlistTotalDuration() time.Duration {
	var trackKey *library.Track
	if len(a.plTracks) > 0 {
		trackKey = &a.plTracks[0]
	}
	var filtKey *int
	if len(a.plFiltered) > 0 {
		filtKey = &a.plFiltered[0]
	}
	if a.plTotalDurDirty || a.plTotalDurKeyTracks != trackKey || a.plTotalDurKeyLen != len(a.plTracks) ||
		a.plTotalDurKeyFilt != filtKey || a.plTotalDurKeyFiltN != len(a.plFiltered) {
		var d time.Duration
		for i := 0; i < a.playlistViewLen(); i++ {
			d += a.playlistTrackAt(i).Duration
		}
		a.plTotalDur = d
		a.plTotalDurDirty = false
		a.plTotalDurKeyTracks = trackKey
		a.plTotalDurKeyLen = len(a.plTracks)
		a.plTotalDurKeyFilt = filtKey
		a.plTotalDurKeyFiltN = len(a.plFiltered)
	}
	return a.plTotalDur
}

// playlistTrackAt returns the track at displayed position pos.
func (a *App) playlistTrackAt(pos int) library.Track {
	idx := a.playlistIndexOf(pos)
	if idx < 0 {
		return library.Track{}
	}
	return a.plTracks[idx]
}

// playlistPlayingPos returns the displayed position of track id, or -1.
func (a *App) playlistPlayingPos(id string) int {
	if a.plFiltered != nil {
		for i, idx := range a.plFiltered {
			if idx >= 0 && idx < len(a.plTracks) && a.plTracks[idx].ID == id {
				return i
			}
		}
		return -1
	}
	for i := range a.plTracks {
		if a.plTracks[i].ID == id {
			return i
		}
	}
	return -1
}

// playlistRealPos returns the real position of track id in plTracks, or -1.
func (a *App) playlistRealPos(id string) int {
	for i := range a.plTracks {
		if a.plTracks[i].ID == id {
			return i
		}
	}
	return -1
}

// playlistCursorTrackInfo returns the track under the playlist cursor and its
// real index in plTracks.
func (a *App) playlistCursorTrackInfo() (t library.Track, realIdx int, ok bool) {
	idx := a.playlistIndexOf(a.trackCursor)
	if idx < 0 || idx >= len(a.plTracks) {
		return t, -1, false
	}
	return a.plTracks[idx], idx, true
}

// playlistCursorTrack returns a copy of the track under the playlist cursor.
func (a *App) playlistCursorTrack() (library.Track, bool) {
	t, _, ok := a.playlistCursorTrackInfo()
	return t, ok
}

// clampPlaylistTrackCursor keeps trackCursor inside the displayed playlist
// track view (filtered count when a search is active).
func (a *App) clampPlaylistTrackCursor() {
	n := a.playlistViewLen()
	if n <= 0 {
		a.trackCursor = 0
		return
	}
	if a.trackCursor >= n {
		a.trackCursor = n - 1
	}
	if a.trackCursor < 0 {
		a.trackCursor = 0
	}
}

// searchFilterVisible reports whether the active track-list context has a
// visible search filter; used by the registry to enable library.clear_filter.
func (a *App) searchFilterVisible() bool {
	if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
		return a.plSearchQuery != "" || a.plFavoritesOnly
	}
	if a.activeTab == tabLocal && a.drilldown != nil {
		return a.favoritesOnly || a.addedWindowDays > 0 || strings.TrimSpace(a.searchInput.Value()) != ""
	}
	if a.activeTab == tabLocal && a.currentView == viewNormal {
		// Group list scopes: the conditional Esc clear binding lets Esc clear
		// the favorites filter and added window without leaving the group view.
		return a.favoritesOnly || a.addedWindowDays > 0
	}
	if a.activeTab == tabPlaylist && a.depth == playlistDepthList {
		return a.playlistListFilterVisible()
	}
	if a.activeTab == tabLocal {
		return a.addedWindowDays > 0 || strings.TrimSpace(a.searchInput.Value()) != ""
	}
	return strings.TrimSpace(a.searchInput.Value()) != ""
}

// applyPlaylistFilter rebuilds plFiltered from plTracks and the current
// searchInput value, mirroring applyFilter's cursor rules for the playlist
// track list.  When the query becomes empty the filter is cleared while the
// selected track keeps its position in the full playlist.
func (a *App) applyPlaylistFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	if raw == "" && !a.plFavoritesOnly {
		if a.plFiltered == nil && a.plSearchQuery == "" {
			return
		}
		keepIdx := -1
		if a.plFiltered != nil && a.trackCursor >= 0 && a.trackCursor < len(a.plFiltered) {
			keepIdx = a.plFiltered[a.trackCursor]
		}
		a.plFiltered = nil
		a.plSearchQuery = ""
		a.plTotalDurDirty = true
		if keepIdx >= 0 {
			a.trackCursor = keepIdx
		}
		a.clampPlaylistTrackCursor()
		return
	}
	a.ensurePlayCountsForQuery(raw)
	queryChanged := raw != a.plSearchQuery
	prevReal := -1
	if !queryChanged && a.plFiltered != nil && a.trackCursor >= 0 && a.trackCursor < len(a.plFiltered) {
		prevReal = a.plFiltered[a.trackCursor]
	}
	var idxs []int
	if raw == "" {
		// Favorites-only without a query: every track is a search candidate.
		idxs = make([]int, len(a.plTracks))
		for i := range idxs {
			idxs[i] = i
		}
	} else {
		idxs = selectTrackIndicesWithStats(a.plTracks, raw, a.formatPref, a.playCounts)
	}
	if a.plFavoritesOnly {
		kept := idxs[:0]
		for _, idx := range idxs {
			if idx >= 0 && idx < len(a.plTracks) {
				if _, ok := a.favoriteSet[a.plTracks[idx].ID]; ok {
					kept = append(kept, idx)
				}
			}
		}
		idxs = kept
	}
	a.plFiltered = idxs
	a.plSearchQuery = raw
	a.plTotalDurDirty = true
	if queryChanged || len(idxs) == 0 {
		a.trackCursor = 0
		if len(idxs) > 0 && prevReal >= 0 {
			for i, idx := range idxs {
				if idx == prevReal {
					a.trackCursor = i
					break
				}
			}
		}
	} else if prevReal >= 0 {
		found := false
		for i, idx := range idxs {
			if idx == prevReal {
				a.trackCursor = i
				found = true
				break
			}
		}
		if !found {
			a.clampPlaylistTrackCursor()
		}
	}
	a.clampPlaylistTrackCursor()
}

// clearPlaylistSearch resets the playlist search filter and the shared input.
// When anchor is true and the playing track is in this playlist the cursor is
// moved to it, matching the "clear filter returns to playing track" contract.
// clearPlaylistSearchWithFavorites also clears the persisted favorites-only
// filter (Esc / cancel paths); structural mutations keep that preference.
func (a *App) clearPlaylistSearch(anchor bool) {
	a.clearPlaylistSearchWithFavorites(anchor, true)
}

func (a *App) clearPlaylistSearchWithFavorites(anchor, clearFav bool) {
	keepIdx := -1
	if a.plFiltered != nil && a.trackCursor >= 0 && a.trackCursor < len(a.plFiltered) {
		keepIdx = a.plFiltered[a.trackCursor]
	}
	a.plFiltered = nil
	a.plSearchQuery = ""
	if clearFav && a.plFavoritesOnly {
		a.plFavoritesOnly = false
		a.saveSetting(store.KeyPlaylistFavoritesOnly, sortDescValue(false))
	}
	a.plTotalDurDirty = true
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	if anchor && a.currentTrack != nil {
		if pos := a.playlistRealPos(a.currentTrack.ID); pos >= 0 {
			a.trackCursor = pos
			return
		}
	}
	if keepIdx >= 0 {
		a.trackCursor = keepIdx
	}
	a.clampPlaylistTrackCursor()
}

// localSearchQuery returns the query that applies to the Local library.  While
// the Playlist tab is active the shared searchInput holds the playlist query,
// and the Local query lives in savedLocalQuery.
func (a *App) localSearchQuery() string {
	if a.activeTab == tabPlaylist && a.playlistOwnsSearchInput() {
		return a.savedLocalQuery
	}
	return a.searchInput.Value()
}

// playlistOwnsSearchInput reports whether the shared search input currently
// holds a playlist-scoped query rather than the Local library query.
func (a *App) playlistOwnsSearchInput() bool {
	return a.depth == playlistDepthTracks ||
		(a.depth == playlistDepthList && (a.playlists != nil || a.plListQuery != "" || a.plListFiltered != nil))
}

// togglePlaylistFavoritesOnly flips the favorites-only filter of the playlist
// track level, persists it to playlist_favorites_only and reports the state
// in the status bar.  It is independent of the Local library favorites_only
// setting.
func (a *App) togglePlaylistFavoritesOnly() {
	on := !a.plFavoritesOnly
	a.plFavoritesOnly = on
	a.saveSetting(store.KeyPlaylistFavoritesOnly, sortDescValue(on))
	a.applyPlaylistFilter()
	a.syncPlaylistTrackMarquee()
	if on {
		a.statusMsg = T("favorites_only_on")
	} else {
		a.statusMsg = T("favorites_only_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// favoritesFilterActive reports whether the favorites-only filter that applies
// to the active list context is on: the playlist-scoped filter inside a
// playlist's track list, otherwise the Local library filter.
func (a *App) favoritesFilterActive() bool {
	if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
		return a.plFavoritesOnly
	}
	return a.favoritesOnly
}

// refreshPlaylistFavoritesFilter recomputes the playlist track filter when a
// favorites-only filter is active (after favorites membership changed).
func (a *App) refreshPlaylistFavoritesFilter() {
	if !a.plFavoritesOnly {
		return
	}
	a.applyPlaylistFilter()
	if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
		a.syncPlaylistTrackMarquee()
	}
}
