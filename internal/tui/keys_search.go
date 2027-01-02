package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/store"
)

// ── Search overlay ────────────────────────────────────────────────────────────

// handleSearchKey is the test-facing entry point for the inline search input.
func (a *App) handleSearchKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeInputSearch, scopeGlobal}, msg, a.handleSearchAction)
}

// playlistSearchScope reports whether the shared search input currently
// drives the Playlist tab's track list rather than the Local library.
func (a *App) playlistSearchScope() bool {
	return a.activeTab == tabPlaylist && a.depth == playlistDepthTracks &&
		(a.activeOvl == overlaySearch || a.activeOvl == overlayNone)
}

// playlistListSearchScope reports whether the shared search input currently
// drives the Playlist tab's list of playlists.
func (a *App) playlistListSearchScope() bool {
	return a.activeTab == tabPlaylist && a.depth == playlistDepthList && a.playlists != nil &&
		(a.activeOvl == overlaySearch || a.activeOvl == overlayNone)
}

func (a *App) handleSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev:
		a.searchHistoryStep(true)
		return nil
	case actionSearchHistNext:
		a.searchHistoryStep(false)
		return nil
	case actionSearchHistDelete:
		a.deleteSelectedSearchHistory()
		return nil
	case actionSearchPlay, actionSearchPlayAll:
		a.recordSearchQuery(a.searchInput.Value())
	}
	// Ctrl+Enter plays from the first visible match in the library search
	// input; every other scope keeps the plain Enter semantics.
	if action == actionSearchPlayAll {
		action = actionSearchPlay
		if !a.playlistSearchScope() && !a.playlistListSearchScope() && !a.ovlAddSearchScope() &&
			!a.queueSearchScope() && !a.recentSearchScope() && !a.topPlayedSearchScope() &&
			!a.duplicatesSearchScope() && !a.listeningStatsSearchScope() {
			a.cursorPos = 0
			a.syncRowMarquee()
		}
	}
	if a.playlistSearchScope() {
		return a.handlePlaylistSearchAction(action, msg)
	}
	if a.playlistListSearchScope() {
		return a.handlePlaylistListSearchAction(action, msg)
	}
	if a.ovlAddSearchScope() {
		return a.handleAddToPlaylistSearchAction(action, msg)
	}
	if a.queueSearchScope() {
		return a.handleQueueSearchAction(action, msg)
	}
	if a.recentSearchScope() {
		return a.handleRecentSearchAction(action, msg)
	}
	if a.topPlayedSearchScope() {
		return a.handleTopPlayedSearchAction(action, msg)
	}
	if a.duplicatesSearchScope() {
		return a.handleDuplicatesSearchAction(action, msg)
	}
	if a.listeningStatsSearchScope() {
		return a.handleListeningStatsSearchAction(action, msg)
	}
	if a.activeOvl == overlayHelpSearch {
		return a.handleHelpSearchAction(action, msg)
	}
	switch action {
	case actionSearchPlay:
		// Play cursor track and close search. Keep lastQuery in sync with the
		// active filter query so later filter re-runs (e.g. a format-preference
		// toggle) are not mistaken for a brand-new search and do not reset the
		// result cursor to row 0.
		a.activeOvl = overlayNone
		a.searchInput.Blur()
		a.lastQuery = strings.TrimSpace(a.searchInput.Value())
		if a.filteredLen() > 0 {
			return a.cmdPlayTrack(a.cursorPos)
		}
		return nil
	case actionSearchCancel:
		a.activeOvl = overlayNone
		a.searchInput.Blur()
		a.searchInput.SetValue("")
		a.applyFilter()
		a.syncSearchLibraryView(false)
		if a.currentTrack != nil {
			if pos := a.filteredPos(a.currentTrack.ID); pos >= 0 {
				a.cursorPos = pos
			}
		}
		a.syncRowMarquee()
		return nil
	case actionNavDown:
		if a.cursorPos < a.filteredLen()-1 {
			a.cursorPos++
			a.syncRowMarquee()
		}
		return nil
	case actionNavUp:
		if a.cursorPos > 0 {
			a.cursorPos--
			a.syncRowMarquee()
		}
		return nil
	case actionNavPageDown:
		if n := a.filteredLen(); n > 0 {
			a.cursorPos += a.searchPageSize()
			if a.cursorPos >= n {
				a.cursorPos = n - 1
			}
			a.syncRowMarquee()
		}
		return nil
	case actionNavPageUp:
		if n := a.filteredLen(); n > 0 {
			a.cursorPos -= a.searchPageSize()
			if a.cursorPos < 0 {
				a.cursorPos = 0
			}
			a.syncRowMarquee()
		}
		return nil
	case actionNavTop:
		if a.filteredLen() > 0 {
			a.cursorPos = 0
			a.syncRowMarquee()
		}
		return nil
	case actionNavBottom:
		if n := a.filteredLen(); n > 0 {
			a.cursorPos = n - 1
			a.syncRowMarquee()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// handleSearchHistoryAction handles the shared query-history keys (Ctrl+P /
// Ctrl+N / Ctrl+X) for any search input scope.  Callers match the three
// actions up front so recalled queries re-run their own scope filter.
func (a *App) handleSearchHistoryAction(action ActionID) {
	switch action {
	case actionSearchHistPrev:
		a.searchHistoryStep(true)
	case actionSearchHistNext:
		a.searchHistoryStep(false)
	case actionSearchHistDelete:
		a.deleteSelectedSearchHistory()
	}
}

// searchHistoryLimit caps the per-session search history ring.
const searchHistoryLimit = 50

// recordSearchQuery remembers a committed query: trimmed, non-empty and
// de-duplicated (moved to the front), capped at searchHistoryLimit.
func (a *App) recordSearchQuery(raw string) {
	q := strings.TrimSpace(raw)
	if q == "" {
		return
	}
	out := make([]string, 0, len(a.searchHistory)+1)
	out = append(out, q)
	for _, prev := range a.searchHistory {
		if prev != q {
			out = append(out, prev)
		}
	}
	if len(out) > searchHistoryLimit {
		out = out[:searchHistoryLimit]
	}
	a.searchHistory = out
	a.resetSearchHistoryCursor()
	a.saveSetting(store.KeySearchHistory, store.EncodeSearchHistory(out))
}

// resetSearchHistoryCursor returns browsing to the live draft.
func (a *App) resetSearchHistoryCursor() {
	a.searchHistIdx = -1
	a.searchHistDraft = ""
}

// deleteSelectedSearchHistory removes the history entry currently recalled by
// Ctrl+P / Ctrl+N and persists the shortened history.  The cursor moves on to
// the next older entry; when the oldest entry is deleted it returns to the
// draft.  It is a no-op unless an entry is selected.
func (a *App) deleteSelectedSearchHistory() {
	idx := a.searchHistIdx
	if idx < 0 || idx >= len(a.searchHistory) {
		return
	}
	removed := a.searchHistory[idx]
	a.searchHistory = append(a.searchHistory[:idx:idx], a.searchHistory[idx+1:]...)
	if idx >= len(a.searchHistory) {
		a.searchHistIdx = -1
		a.searchInput.SetValue(a.searchHistDraft)
	} else {
		a.searchHistIdx = idx
		a.searchInput.SetValue(a.searchHistory[idx])
	}
	a.searchInput.CursorEnd()
	a.applySearchInputValue()
	a.saveSetting(store.KeySearchHistory, store.EncodeSearchHistory(a.searchHistory))
	a.statusMsg = fmt.Sprintf(T("search_history_removed"), removed)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// searchHistoryStep moves through recorded queries: back (older) or forward
// (newer, finally restoring the draft).  Filling the input re-evaluates the
// active scope filter.
func (a *App) searchHistoryStep(older bool) {
	n := len(a.searchHistory)
	if n == 0 {
		return
	}
	if older {
		if a.searchHistIdx == -1 {
			a.searchHistDraft = a.searchInput.Value()
			a.searchHistIdx = 0
		} else if a.searchHistIdx < n-1 {
			a.searchHistIdx++
		} else {
			return
		}
		a.searchInput.SetValue(a.searchHistory[a.searchHistIdx])
		a.searchInput.CursorEnd()
		a.applySearchInputValue()
		return
	}
	if a.searchHistIdx <= -1 {
		return
	}
	if a.searchHistIdx == 0 {
		a.searchHistIdx = -1
		a.searchInput.SetValue(a.searchHistDraft)
	} else {
		a.searchHistIdx--
		a.searchInput.SetValue(a.searchHistory[a.searchHistIdx])
	}
	a.searchInput.CursorEnd()
	a.applySearchInputValue()
}

// handlePlaylistSearchAction is the playlist-scoped counterpart of
// handleSearchAction: cursor and play operate on plFiltered/plTracks and
// never touch the Local library view.
func (a *App) handlePlaylistSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		// Close the input but keep the filter applied; play the selected row
		// through the playlist context so playback follows the playlist order.
		a.activeOvl = overlayNone
		a.searchInput.Blur()
		if a.playlistViewLen() > 0 {
			return a.playlistTrackCtx().OnEnter(a, a.trackCursor)
		}
		return nil
	case actionSearchCancel:
		a.activeOvl = overlayNone
		a.clearPlaylistSearch(true)
		a.syncPlaylistTrackMarquee()
		return nil
	case actionNavDown:
		if a.trackCursor < a.playlistViewLen()-1 {
			a.trackCursor++
			a.syncPlaylistTrackMarquee()
		}
		return nil
	case actionNavUp:
		if a.trackCursor > 0 {
			a.trackCursor--
			a.syncPlaylistTrackMarquee()
		}
		return nil
	case actionNavPageDown:
		if n := a.playlistViewLen(); n > 0 {
			a.trackCursor += a.searchPageSize()
			if a.trackCursor >= n {
				a.trackCursor = n - 1
			}
			a.syncPlaylistTrackMarquee()
		}
		return nil
	case actionNavPageUp:
		if n := a.playlistViewLen(); n > 0 {
			a.trackCursor -= a.searchPageSize()
			if a.trackCursor < 0 {
				a.trackCursor = 0
			}
			a.syncPlaylistTrackMarquee()
		}
		return nil
	case actionNavTop:
		if a.playlistViewLen() > 0 {
			a.trackCursor = 0
			a.syncPlaylistTrackMarquee()
		}
		return nil
	case actionNavBottom:
		if n := a.playlistViewLen(); n > 0 {
			a.trackCursor = n - 1
			a.syncPlaylistTrackMarquee()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// handlePlaylistListSearchAction is the playlist list-level counterpart of
// handleSearchAction: navigation and play operate on the filtered list of
// playlists and never touch the Local library view.
func (a *App) handlePlaylistListSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		// Close the input but keep the filter applied; the selected playlist
		// is opened through the list-level open action.
		a.activeOvl = overlayNone
		a.searchInput.Blur()
		a.syncPlaylistRowMarquee()
		if a.playlistListViewLen() > 0 {
			return a.handlePlaylistListAction(actionOpenPlaylist, msg)
		}
		return nil
	case actionSearchCancel:
		a.activeOvl = overlayNone
		a.searchInput.Blur()
		if a.plListMissingOnly {
			// A missing-only filter is active underneath: Esc clears the name
			// query first and keeps the missing filter.
			selectedID := a.currentPlaylist().ID
			a.plListQuery = ""
			a.searchInput.SetValue("")
			a.rebuildPlaylistListFilter(selectedID)
		} else {
			a.clearPlaylistListSearch()
		}
		a.syncPlaylistRowMarquee()
		return nil
	case actionNavDown:
		if a.listCursor < a.playlistListViewLen()-1 {
			a.listCursor++
			a.syncPlaylistRowMarquee()
		}
		return nil
	case actionNavUp:
		if a.listCursor > 0 {
			a.listCursor--
			a.syncPlaylistRowMarquee()
		}
		return nil
	case actionNavPageDown:
		if n := a.playlistListViewLen(); n > 0 {
			a.listCursor += a.searchPageSize()
			if a.listCursor >= n {
				a.listCursor = n - 1
			}
			a.syncPlaylistRowMarquee()
		}
		return nil
	case actionNavPageUp:
		if n := a.playlistListViewLen(); n > 0 {
			a.listCursor -= a.searchPageSize()
			if a.listCursor < 0 {
				a.listCursor = 0
			}
			a.syncPlaylistRowMarquee()
		}
		return nil
	case actionNavTop:
		if a.playlistListViewLen() > 0 {
			a.listCursor = 0
			a.syncPlaylistRowMarquee()
		}
		return nil
	case actionNavBottom:
		if n := a.playlistListViewLen(); n > 0 {
			a.listCursor = n - 1
			a.syncPlaylistRowMarquee()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// handleQueueSearchAction routes actions resolved in the queue overlay's
// search input: Enter plays the selected queue entry, Esc cancels and clears
// the filter, navigation moves the displayed cursor, and all other keys go
// to the shared text input.
func (a *App) handleQueueSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.playSelectedQueueItem()
	case actionSearchCancel:
		a.activeOvl = overlayQueue
		a.clearQueueFilter()
		a.keepQueueCursorVisible()
		return nil
	case actionNavDown:
		if a.cursor < a.queueViewLen()-1 {
			a.cursor++
			a.keepQueueCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.cursor > 0 {
			a.cursor--
			a.keepQueueCursorVisible()
		}
		return nil
	case actionNavTop:
		a.cursor = 0
		a.keepQueueCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.queueViewLen(); n > 0 {
			a.cursor = n - 1
			a.keepQueueCursorVisible()
		}
		return nil
	case actionNavPageDown:
		if n := a.queueViewLen(); n > 0 {
			a.cursor += a.overlayBodyAvail()
			if a.cursor >= n {
				a.cursor = n - 1
			}
			a.keepQueueCursorVisible()
		}
		return nil
	case actionNavPageUp:
		if n := a.queueViewLen(); n > 0 {
			a.cursor -= a.overlayBodyAvail()
			if a.cursor < 0 {
				a.cursor = 0
			}
			a.keepQueueCursorVisible()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// handleRecentSearchAction routes actions resolved in the recent overlay's
// search input: Enter plays the selected history entry, Esc cancels and clears
// the filter, navigation moves the displayed cursor, and all other keys go to
// the shared text input.
func (a *App) handleRecentSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.handleRecentAction(actionReplayPlaySel, msg)
	case actionSearchCancel:
		a.activeOvl = overlayRecent
		a.clearRecentFilter()
		a.keepRecentCursorVisible()
		return nil
	case actionQueueAppend, actionQueueInsert:
		return a.handleRecentAction(action, msg)
	case actionNavDown:
		if a.recentCursor < a.recentViewLen()-1 {
			a.recentCursor++
			a.keepRecentCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.recentCursor > 0 {
			a.recentCursor--
			a.keepRecentCursorVisible()
		}
		return nil
	case actionNavTop:
		a.recentCursor = 0
		a.keepRecentCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor = n - 1
			a.keepRecentCursorVisible()
		}
		return nil
	case actionNavPageDown:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor += a.overlayBodyAvail()
			if a.recentCursor >= n {
				a.recentCursor = n - 1
			}
			a.keepRecentCursorVisible()
		}
		return nil
	case actionNavPageUp:
		if n := a.recentViewLen(); n > 0 {
			a.recentCursor -= a.overlayBodyAvail()
			if a.recentCursor < 0 {
				a.recentCursor = 0
			}
			a.keepRecentCursorVisible()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}
