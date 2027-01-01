package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Playlist list search ─────────────────────────────────────────────────────
//
// The Playlist tab's list level has its own filter state, independent of the
// playlist track-level filter and the Local library filter.  While a filter is
// active, listCursor is a displayed index into plListFiltered; currentPlaylist
// resolves it to the real playlist.

// playlistListViewLen returns the number of rows in the playlist list
// (filtered count while a list search is active).
func (a *App) playlistListViewLen() int {
	if a.plListFiltered != nil {
		return len(a.plListFiltered)
	}
	return len(a.playlists)
}

// playlistListIndexOf maps a displayed row position to the real index in
// playlists. Returns -1 when pos is out of range.
func (a *App) playlistListIndexOf(pos int) int {
	if a.plListFiltered != nil {
		if pos < 0 || pos >= len(a.plListFiltered) {
			return -1
		}
		return a.plListFiltered[pos]
	}
	if pos < 0 || pos >= len(a.playlists) {
		return -1
	}
	return pos
}

// playlistListAt returns the playlist at displayed position pos.
func (a *App) playlistListAt(pos int) store.Playlist {
	idx := a.playlistListIndexOf(pos)
	if idx < 0 {
		return store.Playlist{}
	}
	return a.playlists[idx]
}

// playlistListCursor returns the playlist under the list cursor.
func (a *App) playlistListCursor() store.Playlist {
	return a.playlistListAt(a.listCursor)
}

// playlistListFilterVisible reports whether a playlist list-level filter is
// active; used by the registry to enable library.clear_filter.
func (a *App) playlistListFilterVisible() bool {
	return a.plListQuery != "" || a.plListMissingOnly
}

// playlistListMatches reports whether playlist pl passes the active list-level
// name query (q, trimmed) and missing-only filter.
func (a *App) playlistListMatches(pl store.Playlist, q string) bool {
	if a.plListMissingOnly && pl.MissingCount <= 0 {
		return false
	}
	if q == "" {
		return true
	}
	return playlistNameMatches(a.playlistDisplayName(pl), q)
}

// rebuildPlaylistListFilter rebuilds plListFiltered from a.playlists for the
// active query and missing-only filter, keeps the cursor on wantID when it is
// still visible and clamps it otherwise.  With no active filter plListFiltered
// stays nil and the cursor maps directly into playlists.
func (a *App) rebuildPlaylistListFilter(wantID string) {
	q := strings.TrimSpace(a.plListQuery)
	if q == "" && !a.plListMissingOnly {
		keep := a.playlistListIndexOfForID(wantID)
		a.plListFiltered = nil
		if keep >= 0 {
			a.listCursor = keep
		}
		a.clampPlaylistCursor()
		return
	}
	idxs := make([]int, 0, len(a.playlists))
	for i := range a.playlists {
		if a.playlistListMatches(a.playlists[i], q) {
			idxs = append(idxs, i)
		}
	}
	a.plListFiltered = idxs
	a.listCursor = 0
	if wantID != "" {
		for i, idx := range idxs {
			if a.playlists[idx].ID == wantID {
				a.listCursor = i
				break
			}
		}
	}
	a.clampPlaylistCursor()
}

// togglePlaylistListMissingFilter flips the missing-only playlist-list filter
// and shows a status message with the number of playlists now shown.
func (a *App) togglePlaylistListMissingFilter() {
	selectedID := a.currentPlaylist().ID
	a.plListMissingOnly = !a.plListMissingOnly
	a.saveSetting(store.KeyPlaylistListMissingOnly, sortDescValue(a.plListMissingOnly))
	a.rebuildPlaylistListFilter(selectedID)
	a.syncPlaylistRowMarquee()
	if a.plListMissingOnly {
		a.statusMsg = fmt.Sprintf(T("playlist_missing_filter_on"), a.playlistListViewLen())
	} else {
		a.statusMsg = T("playlist_missing_filter_off")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clearPlaylistListMissingFilter turns off the missing-only filter while
// keeping any active name query.
func (a *App) clearPlaylistListMissingFilter() {
	if !a.plListMissingOnly {
		return
	}
	selectedID := a.currentPlaylist().ID
	a.plListMissingOnly = false
	a.saveSetting(store.KeyPlaylistListMissingOnly, sortDescValue(false))
	a.rebuildPlaylistListFilter(selectedID)
	a.syncPlaylistRowMarquee()
}

// applyPlaylistListFilter rebuilds plListFiltered from playlists and the
// current searchInput value.  When the query becomes empty the filter is
// cleared while the selected playlist keeps its position in the full list.
func (a *App) applyPlaylistListFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	if raw == "" {
		if a.plListMissingOnly {
			selectedID := a.currentPlaylist().ID
			a.plListQuery = ""
			a.rebuildPlaylistListFilter(selectedID)
			return
		}
		if a.plListFiltered == nil && a.plListQuery == "" {
			return
		}
		keepIdx := -1
		if a.plListFiltered != nil && a.listCursor >= 0 && a.listCursor < len(a.plListFiltered) {
			keepIdx = a.plListFiltered[a.listCursor]
		}
		a.plListFiltered = nil
		a.plListQuery = ""
		a.plListAnchor = 0
		if keepIdx >= 0 {
			a.listCursor = keepIdx
		}
		a.clampPlaylistCursor()
		return
	}
	queryChanged := raw != a.plListQuery
	prevReal := -1
	if !queryChanged && a.plListFiltered != nil && a.listCursor >= 0 && a.listCursor < len(a.plListFiltered) {
		prevReal = a.plListFiltered[a.listCursor]
	}
	if a.plListQuery == "" && a.plListFiltered == nil {
		// Remember the pre-filter selection so clearing restores it, even
		// when the first keystroke moves the cursor to row 0.
		if a.listCursor >= 0 && a.listCursor < len(a.playlists) {
			a.plListAnchor = a.listCursor
		} else {
			a.plListAnchor = 0
		}
	}
	idxs := make([]int, 0, len(a.playlists))
	for i := range a.playlists {
		if a.playlistListMatches(a.playlists[i], raw) {
			idxs = append(idxs, i)
		}
	}
	a.plListFiltered = idxs
	a.plListQuery = raw
	if queryChanged || len(idxs) == 0 {
		a.listCursor = 0
		if len(idxs) > 0 && prevReal >= 0 {
			for i, idx := range idxs {
				if idx == prevReal {
					a.listCursor = i
					break
				}
			}
		}
	} else {
		// Same query: keep the selected playlist if it still matches.
		real := a.plListAnchor
		if prevReal >= 0 {
			real = prevReal
		}
		found := false
		if real >= 0 {
			for i, idx := range idxs {
				if idx == real {
					a.listCursor = i
					found = true
					break
				}
			}
		}
		if !found {
			a.clampPlaylistCursor()
		}
	}
	a.clampPlaylistCursor()
}

// playlistNameMatches reports whether the playlist display name matches the
// raw list-level query.  The query uses the same whitespace-separated AND
// tokenisation and double-quote phrase syntax as track search; field prefixes
// are parsed out by the tokenizer and the resulting term is matched as a
// case-insensitive substring of the name.  An empty query matches every name.
func playlistNameMatches(name, raw string) bool {
	return library.MatchSubstringTerms([]string{name}, raw)
}

// clearPlaylistListSearch resets the playlist list filter and the shared
// input.  The cursor returns to the real playlist that was selected.
func (a *App) clearPlaylistListSearch() {
	a.plListFiltered = nil
	a.plListQuery = ""
	if a.plListMissingOnly {
		a.plListMissingOnly = false
		a.saveSetting(store.KeyPlaylistListMissingOnly, sortDescValue(false))
	}
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	a.listCursor = a.plListAnchor
	a.plListAnchor = 0
	a.clampPlaylistCursor()
}

// refreshPlaylistListFilter recomputes the active list filter after playlists
// are reloaded.  prevID is the playlist that was selected before the reload;
// the cursor stays on it when it is still visible.
func (a *App) refreshPlaylistListFilter(prevID string) {
	if a.plListQuery == "" && !a.plListMissingOnly {
		a.clampPlaylistCursor()
		return
	}
	a.rebuildPlaylistListFilter(prevID)
}

// playlistListIndexOfForID returns the real index of playlist id, or -1.
func (a *App) playlistListIndexOfForID(id string) int {
	for i := range a.playlists {
		if a.playlists[i].ID == id {
			return i
		}
	}
	return -1
}

// focusPlaylistInList moves listCursor to the display row of playlist id,
// honouring an active list-level filter.  Unknown IDs leave the cursor
// untouched.
func (a *App) focusPlaylistInList(id string) {
	real := a.playlistListIndexOfForID(id)
	if real < 0 {
		return
	}
	if a.plListFiltered != nil {
		for i, idx := range a.plListFiltered {
			if idx == real {
				a.listCursor = i
				return
			}
		}
		return
	}
	a.listCursor = real
}
