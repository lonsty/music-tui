package tui

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Playlist tab keys ─────────────────────────────────────────────────────────

// handlePlaylistKey is the test-facing entry point for the Playlist tab.
func (a *App) handlePlaylistKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction(a.activeScopes(), msg, a.dispatchAction)
}

func (a *App) handlePlaylistListKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopePlaylistList, scopeGlobal}, msg, a.handlePlaylistListAction)
}

func (a *App) handlePlaylistListAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	n := a.playlistListViewLen()
	switch action {
	case actionNavDown:
		if a.listCursor < n-1 {
			a.listCursor++
			a.syncPlaylistRowMarquee()
		}
	case actionNavUp:
		if a.listCursor > 0 {
			a.listCursor--
			a.syncPlaylistRowMarquee()
		}
	case actionNavTop:
		a.listCursor = 0
		a.syncPlaylistRowMarquee()
	case actionNavBottom:
		if n > 0 {
			a.listCursor = n - 1
			a.syncPlaylistRowMarquee()
		}
	case actionNavPageDown:
		if n > 0 {
			a.listCursor += a.trackPageSize()
			if a.listCursor >= n {
				a.listCursor = n - 1
			}
			a.syncPlaylistRowMarquee()
		}
	case actionNavPageUp:
		if n > 0 {
			a.listCursor -= a.trackPageSize()
			if a.listCursor < 0 {
				a.listCursor = 0
			}
			a.syncPlaylistRowMarquee()
		}
	case actionClearFilter:
		if strings.TrimSpace(a.plListQuery) != "" {
			// Esc clears the name query first; a missing-only filter stays.
			selectedID := a.currentPlaylist().ID
			a.plListQuery = ""
			a.searchInput.SetValue("")
			a.searchInput.Blur()
			if a.plListMissingOnly {
				a.rebuildPlaylistListFilter(selectedID)
			} else {
				a.plListFiltered = nil
				a.listCursor = a.plListAnchor
				a.plListAnchor = 0
				a.clampPlaylistCursor()
			}
			a.syncPlaylistRowMarquee()
		} else {
			a.clearPlaylistListMissingFilter()
		}
	case actionPlaylistListFilterMissing:
		a.togglePlaylistListMissingFilter()
	case actionOpenPlaylist:
		if n == 0 {
			return nil
		}
		pl := a.currentPlaylist()
		// Opening leaves the list level: clear any list-level search filter
		// and pin the cursor to the opened playlist for when the list is
		// shown again.
		a.plListFiltered = nil
		a.plListQuery = ""
		a.plListAnchor = 0
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		if a.plListMissingOnly {
			a.rebuildPlaylistListFilter(pl.ID)
		} else if idx := a.playlistListIndexOfForID(pl.ID); idx >= 0 {
			a.listCursor = idx
		}
		a.depth = playlistDepthTracks
		a.trackCursor = 0
		a.plFiltered = nil
		a.plSearchQuery = ""
		// Keep the persisted playlist favorites-only preference; the loaded
		// tracks are filtered through applyPlaylistFilter.
		a.pendingTrackAnchor = true
		// Drop the previously opened playlist's cached tracks so the target
		// playlist does not briefly render the wrong songs while loading.
		a.plTracks = nil
		a.plTotalDurDirty = true
		a.syncPlaylistTrackMarquee()
		return a.cmdLoadPlaylistTracks(pl.ID)
	case actionPlaylistNew:
		a.inputMode = playlistInputCreate
		a.renamePlaylistID = ""
		a.nameInput.SetValue("")
		a.nameInput.Placeholder = T("playlist_new_prompt")
		return a.nameInput.Focus()
	case actionPlaylistRename:
		if pl := a.currentPlaylist(); pl.ID != "" && pl.ID != store.FavoritesPlaylistID {
			a.inputMode = playlistInputRename
			a.renamePlaylistID = pl.ID
			a.nameInput.SetValue(pl.Name)
			a.nameInput.Placeholder = T("playlist_rename_prompt")
			return a.nameInput.Focus()
		}
	case actionPlaylistDelete:
		if pl := a.currentPlaylist(); pl.ID != "" && pl.ID != store.FavoritesPlaylistID {
			a.activeOvl = overlayDeletePlaylist
			a.ovlScrollRow = 0
			a.deletePlaylistID = pl.ID
		}
	case actionPlaylistRemoveMissing:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		return a.cmdRemoveMissingFromPlaylist(pl.ID, a.playlistDisplayName(pl))
	case actionPlaylistImport:
		a.inputMode = playlistInputImport
		a.renamePlaylistID = ""
		a.nameInput.SetValue("")
		a.nameInput.Placeholder = T("playlist_import_prompt")
		return a.nameInput.Focus()
	case actionCopyPlaylistName:
		a.copyPlaylistName()
	case actionPlaylistExport:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		return a.cmdExportPlaylist(pl.ID, a.playlistDisplayName(pl))
	case actionPlaylistExportFiltered:
		if a.plListQuery == "" {
			pl := a.currentPlaylist()
			if pl.ID == "" {
				return nil
			}
			return a.cmdExportPlaylist(pl.ID, a.playlistDisplayName(pl))
		}
		selected := make([]store.Playlist, 0, a.playlistListViewLen())
		for i := 0; i < a.playlistListViewLen(); i++ {
			selected = append(selected, a.playlistListAt(i))
		}
		return a.cmdExportFilteredPlaylists(selected)
	case actionPlaylistPlay:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		// Clear any active list filter and pin the cursor, then play the
		// whole playlist from its first valid track without leaving the list.
		a.plListFiltered = nil
		a.plListQuery = ""
		a.plListAnchor = 0
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		return a.cmdPlayPlaylist(pl.ID, 0)
	case actionPlaylistShufflePlay:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		a.plListFiltered = nil
		a.plListQuery = ""
		a.plListAnchor = 0
		a.searchInput.SetValue("")
		a.searchInput.Blur()
		return a.cmdShufflePlayPlaylist(pl.ID)
	case actionPlaylistListDedupeAll:
		return a.dedupeAllPlaylists()
	case actionPlaylistUndoDelete:
		if a.dedupeAllUndo != nil {
			return a.undoPlaylistListDedupe()
		}
		undo := a.undoDelete
		if undo == nil || time.Now().After(undo.expiresAt) {
			a.undoDelete = nil
			a.statusMsg = T("undo_expired")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return nil
		}
		a.undoDelete = nil
		if undo.kind == undoPlaylistKindMove {
			if !a.playlistListOrderMatches(undo.target) {
				a.statusMsg = T("undo_expired")
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return nil
			}
			if undo.restoreCursor >= 0 && undo.restoreCursor < len(a.playlists) {
				if err := a.st.ReorderPlaylists(undo.order); err != nil {
					a.statusMsg = T("undo_expired")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return nil
				}
				a.playlists = nil
				a.statusMsg = T("playlist_order_restored")
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return func() tea.Msg {
					pls, err := a.st.GetPlaylists()
					return playlistsLoadedMsg{playlists: pls, err: err, restoreListCursorSet: true, restoreListCursor: undo.restoreCursor}
				}
			}
			return a.cmdReorderPlaylists(undo.order, undo.movedID)
		}
		return a.cmdRestorePlaylist(undo.snapshot)
	case actionPlaylistDuplicate:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		return a.cmdDuplicatePlaylist(pl.ID)
	case actionQueuePlaylistAppend, actionQueuePlaylistNext:
		pl := a.currentPlaylist()
		if pl.ID == "" {
			return nil
		}
		return a.cmdQueuePlaylist(pl.ID, a.playlistDisplayName(pl), action == actionQueuePlaylistNext)
	case actionQueueAppendVisible:
		// Append the valid tracks of every currently visible playlist (name
		// query and missing-only filter applied) in display order.
		n := a.playlistListViewLen()
		if n == 0 {
			return nil
		}
		visible := make([]store.Playlist, 0, n)
		for pos := 0; pos < n; pos++ {
			visible = append(visible, a.playlistListAt(pos))
		}
		return a.cmdQueueVisiblePlaylists(visible)
	case actionPlaylistListMoveDown, actionPlaylistListMoveUp:
		pl := a.currentPlaylist()
		if pl.ID == "" || pl.ID == store.FavoritesPlaylistID {
			return nil
		}
		delta := 1
		if action == actionPlaylistListMoveUp {
			delta = -1
		}
		if moved := movedPlaylistOrder(a.playlistListOrderIDs(), pl.ID, delta); moved != nil {
			a.dedupeAllUndo = nil
			a.undoDelete = &undoPlaylistDelete{
				kind:          undoPlaylistKindMove,
				order:         a.playlistListOrderIDs(),
				target:        moved,
				movedID:       pl.ID,
				restoreCursor: -1,
				expiresAt:     time.Now().Add(playlistUndoWindow),
			}
		}
		return a.cmdMovePlaylist(pl.ID, delta)
	case actionPlaylistListMoveTop, actionPlaylistListMoveBottom:
		pl := a.currentPlaylist()
		order := a.playlistListOrderIDs()
		if pl.ID == "" || pl.ID == store.FavoritesPlaylistID || len(order) < 2 {
			return nil
		}
		to := 0
		if action == actionPlaylistListMoveBottom {
			to = len(order) - 1
		}
		from := -1
		for i, id := range order {
			if id == pl.ID {
				from = i
				break
			}
		}
		if from < 0 || from == to {
			return nil
		}
		rest := make([]string, 0, len(order)-1)
		rest = append(rest, order[:from]...)
		rest = append(rest, order[from+1:]...)
		moved := make([]string, 0, len(order))
		moved = append(moved, rest[:to]...)
		moved = append(moved, pl.ID)
		moved = append(moved, rest[to:]...)
		a.dedupeAllUndo = nil
		a.undoDelete = &undoPlaylistDelete{
			kind:          undoPlaylistKindMove,
			order:         order,
			target:        moved,
			movedID:       pl.ID,
			restoreCursor: -1,
			expiresAt:     time.Now().Add(playlistUndoWindow),
		}
		return a.movePlaylistListOrder(moved, pl.ID)
	case actionPlaylistListReverse:
		return a.reversePlaylistList()
	case actionPlaylistListSort:
		return a.sortPlaylistList()
	case actionPlaylistListSortDesc:
		return a.togglePlaylistListSortDesc()
	case actionPause:
		return a.cmdTogglePause()
	}
	return nil
}

// movePlaylistListOrder reorders the cached playlist list (Favorites stays
// first) to match the given non-Favorites order, keeps the cursor on focusID
// and persists the new order.
func (a *App) movePlaylistListOrder(order []string, focusID string) tea.Cmd {
	byID := make(map[string]store.Playlist, len(a.playlists))
	var fav *store.Playlist
	for i := range a.playlists {
		pl := a.playlists[i]
		if pl.ID == store.FavoritesPlaylistID {
			cp := pl
			fav = &cp
			continue
		}
		byID[pl.ID] = pl
	}
	reordered := make([]store.Playlist, 0, len(a.playlists))
	if fav != nil {
		reordered = append(reordered, *fav)
	}
	for _, id := range order {
		if pl, ok := byID[id]; ok {
			reordered = append(reordered, pl)
		}
	}
	a.playlists = reordered
	if a.plListFiltered != nil {
		a.plListFiltered = nil
		a.refreshPlaylistListFilter(focusID)
	}
	if idx := a.playlistListIndexOfForID(focusID); idx >= 0 {
		a.listCursor = idx
	}
	a.clampPlaylistCursor()
	a.syncPlaylistRowMarquee()
	return a.cmdReorderPlaylists(order, focusID)
}

// reversePlaylistList reverses every non-Favorites playlist in the list,
// keeps the cursor on the previously selected playlist and records a
// 5-second undo snapshot.  Fewer than two non-Favorites playlists is a no-op.
func (a *App) reversePlaylistList() tea.Cmd {
	order := a.playlistListOrderIDs()
	if len(order) < 2 {
		return nil
	}
	selectedID := a.currentPlaylist().ID
	selectedCursor := a.listCursor
	reversed := make([]string, len(order))
	for i := range order {
		reversed[len(order)-1-i] = order[i]
	}
	// Rebuild the local playlist cache in the new order (Favorites first).
	byID := make(map[string]store.Playlist, len(a.playlists))
	var fav *store.Playlist
	for i := range a.playlists {
		pl := a.playlists[i]
		if pl.ID == store.FavoritesPlaylistID {
			cp := pl
			fav = &cp
			continue
		}
		byID[pl.ID] = pl
	}
	reordered := make([]store.Playlist, 0, len(a.playlists))
	if fav != nil {
		reordered = append(reordered, *fav)
	}
	for _, id := range reversed {
		if pl, ok := byID[id]; ok {
			reordered = append(reordered, pl)
		}
	}
	a.playlists = reordered
	if a.plListFiltered != nil {
		a.plListFiltered = nil
		a.refreshPlaylistListFilter(selectedID)
	}
	if idx := a.playlistListIndexOfForID(selectedID); idx >= 0 {
		a.listCursor = idx
	}
	a.clampPlaylistCursor()
	a.undoDelete = &undoPlaylistDelete{
		kind:          undoPlaylistKindMove,
		order:         order,
		target:        reversed,
		movedID:       selectedID,
		restoreCursor: selectedCursor,
		expiresAt:     time.Now().Add(playlistUndoWindow),
	}
	a.statusMsg = fmt.Sprintf(T("playlist_list_reversed"), len(reversed))
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	a.syncPlaylistRowMarquee()
	return a.cmdReorderPlaylistsWithStatus(reversed, selectedID, "playlist_list_reversed")
}

// sortPlaylistList cycles the playlist-list sort field (name, tracks,
// duration, added), reorders the non-Favorites playlists, keeps the cursor on
// the previously selected playlist and records a 5-second undo snapshot.
func (a *App) sortPlaylistList() tea.Cmd {
	next := a.plListSort + 1
	if next >= playlistListSortOrderCount {
		next = playlistListSortName
	}
	a.plListSort = next
	a.plListSortDesc = false
	a.saveSetting(store.KeyPlaylistListSort, playlistListSortValue(next))
	a.saveSetting(store.KeyPlaylistListSortDesc, sortDescValue(false))
	return a.applyPlaylistListSort()
}

// togglePlaylistListSortDesc reverses the current playlist-list sort field
// (defaulting to name when no field was chosen yet) and re-applies the sort.
func (a *App) togglePlaylistListSortDesc() tea.Cmd {
	if a.plListSort == playlistListSortDefault {
		a.plListSort = playlistListSortName
		a.plListSortDesc = false
	}
	a.plListSortDesc = !a.plListSortDesc
	a.saveSetting(store.KeyPlaylistListSort, playlistListSortValue(a.plListSort))
	a.saveSetting(store.KeyPlaylistListSortDesc, sortDescValue(a.plListSortDesc))
	return a.applyPlaylistListSort()
}

// playlistListSortKey maps the TUI playlist-list sort field to the shared
// comparator key used by the CLI --sort-playlists mode.
func playlistListSortKey(o playlistListSortOrder) string {
	switch o {
	case playlistListSortTracks:
		return "tracks"
	case playlistListSortDuration:
		return "duration"
	case playlistListSortAdded:
		return "added"
	case playlistListSortMissing:
		return "missing"
	default:
		return "name"
	}
}

// sortPlaylistSlice stably sorts playlists in place by field (name, tracks,
// duration or added, mapping unknown fields to name).  Favorites ordering is
// the caller's responsibility.
func sortPlaylistSlice(pls []store.Playlist, field string) {
	sort.SliceStable(pls, func(i, j int) bool {
		return playlistSortLess(pls[i], pls[j], field)
	})
}

// applyPlaylistListSort reorders the cached non-Favorites playlists using the
// current playlist-list field and direction, keeps the cursor on the selected
// playlist, records an undo snapshot and persists the new order.
func (a *App) applyPlaylistListSort() tea.Cmd {
	order := a.playlistListOrderIDs()
	if len(order) < 2 {
		return nil
	}
	selectedID := a.currentPlaylist().ID
	selectedCursor := a.listCursor
	var fav *store.Playlist
	nonFav := make([]store.Playlist, 0, len(order))
	for i := range a.playlists {
		pl := a.playlists[i]
		if pl.ID == store.FavoritesPlaylistID {
			cp := pl
			fav = &cp
			continue
		}
		nonFav = append(nonFav, pl)
	}
	sortPlaylistSlice(nonFav, playlistListSortKey(a.plListSort))
	if a.plListSortDesc {
		slices.Reverse(nonFav)
	}
	reordered := make([]store.Playlist, 0, len(a.playlists))
	if fav != nil {
		reordered = append(reordered, *fav)
	}
	reordered = append(reordered, nonFav...)
	newOrder := make([]string, 0, len(nonFav))
	for i := range nonFav {
		newOrder = append(newOrder, nonFav[i].ID)
	}
	a.playlists = reordered
	if a.plListFiltered != nil {
		a.plListFiltered = nil
		a.refreshPlaylistListFilter(selectedID)
	}
	if idx := a.playlistListIndexOfForID(selectedID); idx >= 0 {
		a.listCursor = idx
	}
	a.clampPlaylistCursor()
	a.undoDelete = &undoPlaylistDelete{
		kind:          undoPlaylistKindMove,
		order:         order,
		target:        newOrder,
		movedID:       selectedID,
		restoreCursor: selectedCursor,
		expiresAt:     time.Now().Add(playlistUndoWindow),
	}
	a.statusMsg = fmt.Sprintf(T("sort_status"), playlistListSortLabel(a.plListSort))
	if a.plListSortDesc {
		a.statusMsg += " " + T("sort_desc_suffix")
	}
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	a.syncPlaylistRowMarquee()
	return a.cmdReorderPlaylistsWithStatus(newOrder, selectedID, "playlist_list_sorted")
}

// handlePlaylistTracksKey is the test-facing entry point for playlist tracks.
func (a *App) handlePlaylistTracksKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopePlaylistTracks, scopeTracklist, scopeGlobal}, msg,
		func(action ActionID, msg tea.KeyMsg) tea.Cmd {
			return a.handleSharedTrackListAction(a.playlistTrackCtx(), action, msg)
		})
}

// handleInputAction routes actions resolved in text-input scopes.
func (a *App) handleInputAction(action ActionID, msg tea.KeyMsg, top Scope) tea.Cmd {
	switch top {
	case scopeInputName:
		return a.handleNameInputAction(action, msg)
	case scopeInputAddTracks:
		return a.handleAddTracksAction(action, msg)
	case scopeInputSearch:
		return a.handleSearchAction(action, msg)
	case scopeOverlayAddCreate:
		return a.handleAddCreateAction(action, msg)
	case scopeOverlaySettingsEdit:
		return a.handleSettingsAction(action, msg, top)
	}
	return a.forwardToInput(msg, []Scope{top})
}

func (a *App) handleNameInputAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionCommitName:
		name := strings.TrimSpace(a.nameInput.Value())
		prevMode := a.inputMode
		targetID := a.renamePlaylistID
		a.inputMode = playlistInputNone
		a.renamePlaylistID = ""
		a.nameInput.SetValue("")
		a.nameInput.Blur()
		if name == "" {
			return nil
		}
		if prevMode == playlistInputCreate {
			return a.cmdCreatePlaylist(name)
		}
		if prevMode == playlistInputImport {
			return a.cmdImportPlaylist(name, library.M3UImportName(name))
		}
		if targetID == "" {
			// Hand-built test states may enter rename mode without an ID.
			targetID = a.currentPlaylist().ID
		}
		if targetID != "" {
			return a.cmdRenamePlaylist(targetID, name)
		}
	case actionCancel:
		a.inputMode = playlistInputNone
		a.renamePlaylistID = ""
		a.nameInput.SetValue("")
		a.nameInput.Blur()
	}
	return nil
}

// handleAddTracksKey is the test-facing entry point for the add-tracks panel.
func (a *App) handleAddTracksKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeInputAddTracks, scopeGlobal}, msg, a.handleAddTracksAction)
}

func (a *App) handleAddTracksAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionCancel:
		a.addingTracks = false
		a.addInput.Blur()
		a.addInput.SetValue("")
		var addN, remN int
		for _, v := range a.addDelta {
			if v > 0 {
				addN++
			} else if v < 0 {
				remN++
			}
		}
		if addN > 0 || remN > 0 {
			a.statusMsg = fmt.Sprintf(T("playlist_add_remove_summary"), addN, remN)
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		a.addDelta = nil
		return nil
	case actionAddTracksToggle:
		if a.addCursor < 0 || a.addCursor >= len(a.addResults) {
			return nil
		}
		idx := a.addResults[a.addCursor]
		if idx < 0 || idx >= len(a.tracks) {
			return nil
		}
		t := a.tracks[idx]
		pl := a.currentPlaylist()
		inPlaylist := a.playlistHasTrack(t.ID)
		if v := a.addDelta[t.ID]; v != 0 {
			inPlaylist = v > 0
		}
		if a.addDelta[t.ID] > 0 {
			a.addDelta[t.ID] = 0
			return a.cmdRemoveTrackFromPlaylist(pl.ID, t.ID)
		}
		if a.addDelta[t.ID] < 0 {
			a.addDelta[t.ID] = 0
			return a.cmdAddTrackToPlaylist(pl.ID, t.ID)
		}
		if inPlaylist {
			a.addDelta[t.ID] = -1
			return a.cmdRemoveTrackFromPlaylist(pl.ID, t.ID)
		}
		a.addDelta[t.ID] = +1
		return a.cmdAddTrackToPlaylist(pl.ID, t.ID)
	case actionAddTracksToggleAll:
		if len(a.addResults) == 0 {
			return nil
		}
		pl := a.currentPlaylist()
		inSet := a.playlistTrackSet()
		inPlaylist := func(id string) bool {
			if v := a.addDelta[id]; v != 0 {
				return v > 0
			}
			_, ok := inSet[id]
			return ok
		}
		listed := make([]library.Track, 0, len(a.addResults))
		addMode := false
		for _, idx := range a.addResults {
			if idx < 0 || idx >= len(a.tracks) {
				continue
			}
			t := a.tracks[idx]
			listed = append(listed, t)
			if !inPlaylist(t.ID) {
				addMode = true
			}
		}
		var cmds []tea.Cmd
		for _, t := range listed {
			if addMode {
				if inPlaylist(t.ID) {
					continue
				}
				a.addDelta[t.ID] = +1
				cmds = append(cmds, a.cmdAddTrackToPlaylist(pl.ID, t.ID))
				continue
			}
			if !inPlaylist(t.ID) {
				continue
			}
			a.addDelta[t.ID] = -1
			cmds = append(cmds, a.cmdRemoveTrackFromPlaylist(pl.ID, t.ID))
		}
		if len(cmds) == 0 {
			return nil
		}
		return tea.Batch(cmds...)
	case actionNavDown:
		if a.addCursor < len(a.addResults)-1 {
			a.addCursor++
		}
		return nil
	case actionNavUp:
		if a.addCursor > 0 {
			a.addCursor--
		}
		return nil
	case actionNavPageDown:
		if n := len(a.addResults); n > 0 {
			a.addCursor += a.addTracksPageSize()
			if a.addCursor >= n {
				a.addCursor = n - 1
			}
		}
		return nil
	case actionNavPageUp:
		if n := len(a.addResults); n > 0 {
			a.addCursor -= a.addTracksPageSize()
			if a.addCursor < 0 {
				a.addCursor = 0
			}
		}
		return nil
	case actionNavTop:
		if len(a.addResults) > 0 {
			a.addCursor = 0
		}
		return nil
	case actionNavBottom:
		if n := len(a.addResults); n > 0 {
			a.addCursor = n - 1
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputAddTracks})
}

// handleAddToPlaylistKey is the test-facing entry point for the picker overlay.
func (a *App) handleAddToPlaylistKey(msg tea.KeyMsg) tea.Cmd {
	scopes := []Scope{scopeOverlayAddList, scopeGlobal}
	if a.overlayCreating {
		scopes = []Scope{scopeOverlayAddCreate, scopeGlobal}
	} else if a.activeOvl == overlayAddToPlaylistSearch {
		scopes = []Scope{scopeInputSearch, scopeGlobal}
	}
	return a.runAction(scopes, msg, func(action ActionID, msg tea.KeyMsg) tea.Cmd {
		return a.handleAddToPlaylistAction(action, msg, scopes[0])
	})
}

func (a *App) handleAddToPlaylistAction(action ActionID, msg tea.KeyMsg, top Scope) tea.Cmd {
	if top == scopeOverlayAddCreate {
		return a.handleAddCreateAction(action, msg)
	}
	if top == scopeInputSearch {
		return a.handleAddToPlaylistSearchAction(action, msg)
	}
	switch action {
	case actionCancel:
		a.closeOverlay()
	case actionClearFilter:
		a.clearOvlPlaylistFilter()
	case actionPlaylistNew:
		ct := a.ovlPickedTrack()
		if ct == nil && len(a.ovlTrackIDs) == 0 {
			return nil
		}
		a.overlayCreating = true
		a.ovlNewTrackID = ""
		if ct != nil {
			a.ovlNewTrackID = ct.ID
		}
		a.nameInput.Placeholder = T("playlist_new_prompt")
		a.nameInput.SetValue("")
		return a.nameInput.Focus()
	case actionNavDown:
		if a.ovlPlCursor < a.ovlPlaylistViewLen()-1 {
			a.ovlPlCursor++
			a.keepOvlCursorVisible()
		}
	case actionNavUp:
		if a.ovlPlCursor > 0 {
			a.ovlPlCursor--
			a.keepOvlCursorVisible()
		}
	case actionNavTop:
		a.ovlPlCursor = 0
		a.keepOvlCursorVisible()
	case actionNavBottom:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor = n - 1
			a.keepOvlCursorVisible()
		}
	case actionNavPageDown:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor += a.overlayBodyAvail()
			if a.ovlPlCursor >= n {
				a.ovlPlCursor = n - 1
			}
			a.keepOvlCursorVisible()
		}
	case actionNavPageUp:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor -= a.overlayBodyAvail()
			if a.ovlPlCursor < 0 {
				a.ovlPlCursor = 0
			}
			a.keepOvlCursorVisible()
		}
	case actionConfirm:
		return a.confirmAddToPlaylist()
	case actionPlaylistListSort:
		a.ovlPlSelectedID = a.ovlPlaylistAt(a.ovlPlCursor).ID
		next := a.ovlSortOrder + 1
		if next >= playlistListSortOrderCount {
			next = playlistListSortName
		}
		a.ovlSortOrder = next
		a.ovlSortDesc = false
		a.ovlSortRev = false
		a.saveSetting(store.KeyAddOvlSort, playlistListSortValue(next))
		a.saveSetting(store.KeyAddOvlSortDesc, sortDescValue(false))
		a.saveSetting(store.KeyAddOvlRev, sortDescValue(false))
		a.applyOvlPlaylistSort()
		a.statusMsg = fmt.Sprintf(T("sort_status"), playlistListSortLabel(next))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionPlaylistListSortDesc:
		a.ovlPlSelectedID = a.ovlPlaylistAt(a.ovlPlCursor).ID
		if a.ovlSortOrder == playlistListSortDefault {
			a.ovlSortOrder = playlistListSortName
		}
		a.ovlSortDesc = !a.ovlSortDesc
		a.ovlSortRev = false
		a.saveSetting(store.KeyAddOvlSort, playlistListSortValue(a.ovlSortOrder))
		a.saveSetting(store.KeyAddOvlSortDesc, sortDescValue(a.ovlSortDesc))
		a.saveSetting(store.KeyAddOvlRev, sortDescValue(false))
		a.applyOvlPlaylistSort()
		a.statusMsg = fmt.Sprintf(T("sort_status"), playlistListSortLabel(a.ovlSortOrder)) + " " + T("sort_desc_suffix")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	case actionPlaylistListReverse:
		a.ovlPlSelectedID = a.ovlPlaylistAt(a.ovlPlCursor).ID
		if len(a.ovlPlaylists) <= 1 {
			return nil
		}
		a.ovlSortRev = !a.ovlSortRev
		a.saveSetting(store.KeyAddOvlRev, sortDescValue(a.ovlSortRev))
		a.applyOvlPlaylistSort()
		a.statusMsg = T("overlay_list_reversed")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	}
	return nil
}

// ── Add-to-playlist overlay filter ───────────────────────────────────────────

// ovlPlaylistDisplayOrder returns the indices into ovlPlaylists in display
// order: manual playlist order, or sorted by the overlay's own field and
// direction (descending when ovlSortDesc, reversed when ovlSortRev).  The
// real playlist list and database are never touched.  The returned slice is
// a fresh copy the caller may modify.
func (a *App) ovlPlaylistDisplayOrder() []int {
	order := a.ovlPlaylistDisplayOrderView()
	out := make([]int, len(order))
	copy(out, order)
	return out
}

// ovlPlaylistDisplayOrderView returns the cached display-order indices into
// ovlPlaylists, rebuilding them only when the playlist slice or the overlay
// sort state changed since the last build.  Callers must treat the result as
// read-only.
func (a *App) ovlPlaylistDisplayOrderView() []int {
	key := a.ovlOrderCacheKey()
	if len(a.ovlOrderCache) != len(a.ovlPlaylists) || a.ovlOrderKey != key {
		a.rebuildOvlPlaylistDisplayOrder(key)
	}
	return a.ovlOrderCache
}

// ovlOrderCacheKey identifies the overlay playlist slice and sort state the
// cached display order was built from.
type ovlOrderCacheKey struct {
	data  *store.Playlist
	n     int
	order playlistListSortOrder
	desc  bool
	rev   bool
}

// ovlOrderCacheKey returns the current cache key.  data is nil for an empty
// slice so any empty slice shares the same key.
func (a *App) ovlOrderCacheKey() ovlOrderCacheKey {
	k := ovlOrderCacheKey{
		n:     len(a.ovlPlaylists),
		order: a.ovlSortOrder,
		desc:  a.ovlSortDesc,
		rev:   a.ovlSortRev,
	}
	if k.n > 0 {
		k.data = &a.ovlPlaylists[0]
	}
	return k
}

// rebuildOvlPlaylistDisplayOrder recomputes ovlOrderCache in place (reusing
// its backing array) for the current ovlPlaylists and overlay sort state and
// stores key as the cache key.
func (a *App) rebuildOvlPlaylistDisplayOrder(key ovlOrderCacheKey) {
	n := len(a.ovlPlaylists)
	if cap(a.ovlOrderCache) < n {
		a.ovlOrderCache = make([]int, n)
	} else {
		a.ovlOrderCache = a.ovlOrderCache[:n]
	}
	order := a.ovlOrderCache
	if a.ovlSortOrder == playlistListSortDefault {
		for i := range order {
			order[i] = i
		}
		if a.ovlSortDesc {
			slices.Reverse(order)
		}
	} else {
		for i := range order {
			order[i] = i
		}
		// Sort indices instead of copying the playlist slice: the comparator
		// mirrors sortPlaylistSlice's stable order on the indexed elements.
		field := playlistListSortKey(a.ovlSortOrder)
		sort.SliceStable(order, func(i, j int) bool {
			return playlistSortLess(a.ovlPlaylists[order[i]], a.ovlPlaylists[order[j]], field)
		})
		if a.ovlSortDesc {
			slices.Reverse(order)
		}
	}
	if a.ovlSortRev {
		slices.Reverse(order)
	}
	a.ovlOrderKey = key
}

// invalidateOvlPlaylistDisplayOrder drops the cached display order.  Call it
// after modifying ovlPlaylists in place (including through a slice that
// shares its backing array with a.playlists) so the next lookup rebuilds.
func (a *App) invalidateOvlPlaylistDisplayOrder() {
	a.ovlOrderKey = ovlOrderCacheKey{}
	a.ovlOrderCache = a.ovlOrderCache[:0]
}

// playlistSortLess is the strict weak ordering used by sortPlaylistSlice:
// field name compares lower-cased names, tracks/duration/missing compare the
// descending numeric fields and added compares creation times (zero last).
func playlistSortLess(a, b store.Playlist, field string) bool {
	switch field {
	case "tracks":
		return a.TrackCount > b.TrackCount
	case "duration":
		return a.TotalDuration > b.TotalDuration
	case "added":
		ca, cb := a.CreatedAt, b.CreatedAt
		if ca.IsZero() != cb.IsZero() {
			return cb.IsZero()
		}
		return ca.Before(cb)
	case "missing":
		return a.MissingCount > b.MissingCount
	default:
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	}
}

// ovlPlaylistDisplayRows returns display-order indices into ovlPlaylists
// after applying the active search filter and overlay sort.
func (a *App) ovlPlaylistDisplayRows() []int {
	order := a.ovlPlaylistDisplayOrderView()
	if a.ovlPlQuery == "" {
		out := make([]int, len(order))
		copy(out, order)
		return out
	}
	filtered := make([]int, 0, len(order))
	for _, idx := range order {
		if playlistNameMatches(a.playlistDisplayName(a.ovlPlaylists[idx]), a.ovlPlQuery) {
			filtered = append(filtered, idx)
		}
	}
	return filtered
}

// applyOvlPlaylistSort rebuilds the active overlay filter/sort view while
// keeping the cursor on the previously selected playlist when possible.
func (a *App) applyOvlPlaylistSort() {
	prevID := a.ovlPlSelectedID
	a.ovlPlSelectedID = ""
	a.invalidateOvlPlaylistDisplayOrder()
	rows := a.ovlPlaylistDisplayRows()
	if a.ovlPlQuery != "" {
		a.ovlPlFiltered = rows
	} else {
		a.ovlPlFiltered = nil
		// Remember the sorted order without a filter via ovlSortOrder.
	}
	a.ovlPlCursor = 0
	if prevID != "" {
		for pos := 0; pos < a.ovlPlaylistViewLen(); pos++ {
			if pl := a.ovlPlaylistAt(pos); pl.ID == prevID {
				a.ovlPlCursor = pos
				break
			}
		}
	}
	a.clampOvlPlCursor()
	a.keepOvlCursorVisible()
}

// ovlPlaylistViewLen returns the number of playlist rows shown by the
// add-to-playlist overlay (filtered count while a filter is active).
func (a *App) ovlPlaylistViewLen() int {
	if a.ovlPlFiltered != nil {
		return len(a.ovlPlFiltered)
	}
	return len(a.ovlPlaylists)
}

// ovlPlaylistIndexOf maps a displayed row position to the real index in
// ovlPlaylists. Returns -1 when pos is out of range.
func (a *App) ovlPlaylistIndexOf(pos int) int {
	if a.ovlPlFiltered != nil {
		if pos < 0 || pos >= len(a.ovlPlFiltered) {
			return -1
		}
		return a.ovlPlFiltered[pos]
	}
	order := a.ovlPlaylistDisplayOrderView()
	if pos < 0 || pos >= len(order) {
		return -1
	}
	return order[pos]
}

// ovlPlaylistAt returns the playlist at displayed position pos.
func (a *App) ovlPlaylistAt(pos int) store.Playlist {
	idx := a.ovlPlaylistIndexOf(pos)
	if idx < 0 {
		return store.Playlist{}
	}
	return a.ovlPlaylists[idx]
}

// ovlAddSearchScope reports whether the shared search input currently drives
// the add-to-playlist overlay filter.
func (a *App) ovlAddSearchScope() bool {
	return a.activeOvl == overlayAddToPlaylistSearch
}

// applyOvlPlaylistFilter rebuilds ovlPlFiltered from ovlPlaylists and the
// shared search input.  An empty query clears the filter while the selected
// playlist keeps its position in the full list.
func (a *App) applyOvlPlaylistFilter() {
	raw := strings.TrimSpace(a.searchInput.Value())
	if raw == "" {
		if a.ovlPlFiltered == nil && a.ovlPlQuery == "" {
			return
		}
		keepIdx := -1
		if a.ovlPlFiltered != nil && a.ovlPlCursor >= 0 && a.ovlPlCursor < len(a.ovlPlFiltered) {
			keepIdx = a.ovlPlFiltered[a.ovlPlCursor]
		}
		a.ovlPlFiltered = nil
		a.ovlPlQuery = ""
		if keepIdx >= 0 {
			a.ovlPlCursor = a.ovlDisplayPosOf(keepIdx)
		}
		a.clampOvlPlCursor()
		return
	}
	prevReal := -1
	if a.ovlPlFiltered != nil && a.ovlPlCursor >= 0 && a.ovlPlCursor < len(a.ovlPlFiltered) {
		prevReal = a.ovlPlFiltered[a.ovlPlCursor]
	}
	idxs := make([]int, 0, len(a.ovlPlaylists))
	for _, i := range a.ovlPlaylistDisplayOrderView() {
		if playlistNameMatches(a.playlistDisplayName(a.ovlPlaylists[i]), raw) {
			idxs = append(idxs, i)
		}
	}
	a.ovlPlFiltered = idxs
	a.ovlPlQuery = raw
	a.ovlPlCursor = 0
	if prevReal >= 0 {
		for i, idx := range idxs {
			if idx == prevReal {
				a.ovlPlCursor = i
				break
			}
		}
	}
	a.clampOvlPlCursor()
	a.keepOvlCursorVisible()
}

// refreshOvlPlaylistFilter recomputes an active add-to-playlist filter after
// the playlist list changed, keeping the cursor on the selected playlist.
func (a *App) refreshOvlPlaylistFilter() {
	prevReal := a.ovlPlaylistIndexOf(a.ovlPlCursor)
	a.invalidateOvlPlaylistDisplayOrder()
	if a.ovlPlQuery == "" {
		a.ovlPlFiltered = nil
	} else {
		idxs := make([]int, 0, len(a.ovlPlaylists))
		for _, i := range a.ovlPlaylistDisplayOrderView() {
			if playlistNameMatches(a.playlistDisplayName(a.ovlPlaylists[i]), a.ovlPlQuery) {
				idxs = append(idxs, i)
			}
		}
		a.ovlPlFiltered = idxs
	}
	a.ovlPlCursor = 0
	if prevReal >= 0 {
		if a.ovlPlFiltered == nil {
			a.ovlPlCursor = a.ovlDisplayPosOf(prevReal)
		} else {
			for i, idx := range a.ovlPlFiltered {
				if idx == prevReal {
					a.ovlPlCursor = i
					break
				}
			}
		}
	}
	a.clampOvlPlCursor()
	a.keepOvlCursorVisible()
}

// clearOvlPlaylistFilter resets the add-to-playlist filter and the shared
// input, returning the cursor to the selected real playlist.
func (a *App) clearOvlPlaylistFilter() {
	keepIdx := -1
	if a.ovlPlFiltered != nil && a.ovlPlCursor >= 0 && a.ovlPlCursor < len(a.ovlPlFiltered) {
		keepIdx = a.ovlPlFiltered[a.ovlPlCursor]
	}
	a.ovlPlFiltered = nil
	a.ovlPlQuery = ""
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	if keepIdx >= 0 {
		a.ovlPlCursor = a.ovlDisplayPosOf(keepIdx)
	}
	a.clampOvlPlCursor()
	a.keepOvlCursorVisible()
}

// ovlDisplayPosOf maps a real index into ovlPlaylists to its displayed row
// position under the current overlay filter/sort (0 when not found).
func (a *App) ovlDisplayPosOf(realIdx int) int {
	if a.ovlPlFiltered != nil {
		for i, idx := range a.ovlPlFiltered {
			if idx == realIdx {
				return i
			}
		}
		return 0
	}
	for i, idx := range a.ovlPlaylistDisplayOrderView() {
		if idx == realIdx {
			return i
		}
	}
	return 0
}

// clampOvlPlCursor keeps ovlPlCursor inside the displayed playlist rows.
func (a *App) clampOvlPlCursor() {
	n := a.ovlPlaylistViewLen()
	if a.ovlPlCursor >= n {
		a.ovlPlCursor = n - 1
	}
	if a.ovlPlCursor < 0 {
		a.ovlPlCursor = 0
	}
}

// handleAddToPlaylistSearchAction routes actions resolved in the
// add-to-playlist overlay's search input: Enter confirms the displayed
// playlist, Esc cancels and clears the filter, navigation moves the displayed
// cursor, and all other keys go to the shared text input.
func (a *App) handleAddToPlaylistSearchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionSearchHistPrev, actionSearchHistNext, actionSearchHistDelete:
		a.handleSearchHistoryAction(action)
		return nil
	case actionSearchPlay:
		return a.confirmAddToPlaylist()
	case actionSearchCancel:
		// Return to the browse view with the filter still applied; a later
		// Esc in browse clears the filter first (library.clear_filter).
		a.activeOvl = overlayAddToPlaylist
		a.searchInput.Blur()
		a.keepOvlCursorVisible()
		return nil
	case actionNavDown:
		if a.ovlPlCursor < a.ovlPlaylistViewLen()-1 {
			a.ovlPlCursor++
			a.keepOvlCursorVisible()
		}
		return nil
	case actionNavUp:
		if a.ovlPlCursor > 0 {
			a.ovlPlCursor--
			a.keepOvlCursorVisible()
		}
		return nil
	case actionNavTop:
		a.ovlPlCursor = 0
		a.keepOvlCursorVisible()
		return nil
	case actionNavBottom:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor = n - 1
			a.keepOvlCursorVisible()
		}
		return nil
	case actionNavPageDown:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor += a.overlayBodyAvail()
			if a.ovlPlCursor >= n {
				a.ovlPlCursor = n - 1
			}
			a.keepOvlCursorVisible()
		}
		return nil
	case actionNavPageUp:
		if n := a.ovlPlaylistViewLen(); n > 0 {
			a.ovlPlCursor -= a.overlayBodyAvail()
			if a.ovlPlCursor < 0 {
				a.ovlPlCursor = 0
			}
			a.keepOvlCursorVisible()
		}
		return nil
	}
	return a.forwardToInput(msg, []Scope{scopeInputSearch})
}

// confirmAddToPlaylist adds the overlay target track(s) to the playlist under
// the overlay cursor and closes the overlay.  Shared by the browse confirm
// action and the search input's Enter.
func (a *App) confirmAddToPlaylist() tea.Cmd {
	pl := a.ovlPlaylistAt(a.ovlPlCursor)
	if pl.ID == "" {
		a.closeOverlay()
		return nil
	}
	ids := a.ovlPickedTrackIDs()
	if len(ids) == 0 {
		a.closeOverlay()
		return nil
	}
	wasGroup := len(a.ovlTrackIDs) > 1
	a.closeOverlay()
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
	if wasGroup {
		a.statusMsg = fmt.Sprintf(T("playlist_group_added"), len(ids), pl.Name)
		return a.cmdAddTracksToPlaylist(pl.ID, ids)
	}
	a.statusMsg = fmt.Sprintf(T("playlist_added"), pl.Name)
	return a.cmdAddTrackToPlaylist(pl.ID, ids[0])
}

// openAddToPlaylistOverlay opens the add-to-playlist picker for ids (one ID
// for a single track, the whole group for library.add_group_to_playlist).
func (a *App) openAddToPlaylistOverlay(ids []string) tea.Cmd {
	if len(ids) == 0 {
		return nil
	}
	a.activeOvl = overlayAddToPlaylist
	a.ovlScrollRow = 0
	a.ovlPlaylists = a.playlists
	a.ovlPlCursor = 0
	a.ovlPlFiltered = nil
	a.ovlPlQuery = ""
	a.ovlTrackID = ids[0]
	if len(ids) > 1 {
		a.ovlTrackIDs = append([]string(nil), ids...)
	} else {
		a.ovlTrackIDs = nil
	}
	if len(a.ovlPlaylists) == 0 {
		return a.cmdLoadPlaylists()
	}
	return nil
}

// ovlPickedTrackIDs returns the ordered (still existing) track IDs the
// add-to-playlist overlay targets.  For a group opening it returns the full
// captured list; otherwise the single captured track ID (or cursor fallback
// for hand-built test states).
func (a *App) ovlPickedTrackIDs() []string {
	if len(a.ovlTrackIDs) > 0 {
		out := make([]string, 0, len(a.ovlTrackIDs))
		for _, id := range a.ovlTrackIDs {
			if a.findTrackByID(id) != nil {
				out = append(out, id)
			}
		}
		return out
	}
	if ct := a.ovlPickedTrack(); ct != nil {
		return []string{ct.ID}
	}
	return nil
}

// ovlPickedTrack returns the track the add-to-playlist overlay targets.
// It prefers the track ID captured when the overlay opened so cursor changes
// behind the overlay cannot redirect the add; hand-built test states without
// a captured ID fall back to the current cursor track.
func (a *App) ovlPickedTrack() *library.Track {
	if a.ovlTrackID != "" {
		return a.findTrackByID(a.ovlTrackID)
	}
	return a.cursorTrack()
}

func (a *App) handleAddCreateAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionCancel:
		// Cancel the inline create step, clear the pending track, and close
		// the overlay in one step instead of returning to the picker.
		a.overlayCreating = false
		a.ovlNewTrackID = ""
		a.nameInput.Blur()
		a.nameInput.SetValue("")
		a.closeOverlay()
		return nil
	case actionCreateAndAdd:
		name := strings.TrimSpace(a.nameInput.Value())
		if name == "" {
			return nil
		}
		trackID := a.ovlNewTrackID
		ids := a.ovlPickedTrackIDs()
		if trackID == "" && len(ids) == 0 {
			return nil
		}
		wasGroup := len(a.ovlTrackIDs) > 1
		a.overlayCreating = false
		a.ovlNewTrackID = ""
		a.nameInput.Blur()
		a.nameInput.SetValue("")
		a.closeOverlay()
		if wasGroup {
			return a.cmdCreatePlaylistAndAddMany(name, ids)
		}
		if trackID == "" && len(ids) == 1 {
			trackID = ids[0]
		}
		return a.cmdCreatePlaylistAndAdd(name, trackID)
	}
	return a.forwardToInput(msg, []Scope{scopeOverlayAddCreate})
}

// handleDeletePlaylistKey is the test-facing entry point for the confirm overlay.
func (a *App) handleDeletePlaylistKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction([]Scope{scopeConfirm, scopeGlobal}, msg, a.handleDeletePlaylistAction)
}

func (a *App) handleDeletePlaylistAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	switch action {
	case actionDeleteConfirm:
		a.activeOvl = overlayNone
		id := a.deletePlaylistID
		a.deletePlaylistID = ""
		if id == "" {
			// Hand-built test states may open the overlay without an ID.
			id = a.currentPlaylist().ID
		}
		if id != "" && id != store.FavoritesPlaylistID {
			return a.cmdDeletePlaylist(id)
		}
	case actionCancel:
		a.activeOvl = overlayNone
		a.deletePlaylistID = ""
	}
	return nil
}

// dedupedPlaylist describes one playlist changed by playlist.list_dedupe_all:
// its ID, the track IDs before the dedupe and the kept IDs after it.
type dedupedPlaylist struct {
	id     string
	before []string
	after  []string
}

// playlistsDedupedMsg reports the result of playlist.list_dedupe_all.
type playlistsDedupedMsg struct {
	changed []dedupedPlaylist
	removed int
	err     error
}

// dedupeTrackIDs applies the shared playlist dedupe rule to tracks: lower-cased
// artist / album / title identity, keep the highest-quality copy, first on
// ties.  It returns the kept track IDs in their original order and the number
// of removed tracks.
func dedupeTrackIDs(tracks []library.Track) (kept []string, removed int) {
	best, _ := dedupePlaylistTracksOrder(tracks)
	kept = make([]string, 0, len(best))
	for i := range best {
		kept = append(kept, best[i].ID)
	}
	return kept, len(tracks) - len(kept)
}

// dedupeAllPlaylists deduplicates every playlist (including Favorites) in the
// store using the playlist.dedupe rule.  The database work runs in a command;
// playlistsDedupedMsg arms the 5-second undo snapshot and refreshes the list.
func (a *App) dedupeAllPlaylists() tea.Cmd {
	if a.st == nil {
		return nil
	}
	ids := make([]string, 0, len(a.playlists))
	for i := range a.playlists {
		ids = append(ids, a.playlists[i].ID)
	}
	st := a.st
	return func() tea.Msg {
		var changed []dedupedPlaylist
		removed := 0
		for _, id := range ids {
			tracks, err := st.GetPlaylistTracks(id)
			if err != nil {
				return playlistsDedupedMsg{err: err}
			}
			if len(tracks) <= 1 {
				continue
			}
			kept, n := dedupeTrackIDs(tracks)
			if n == 0 {
				continue
			}
			before := make([]string, len(tracks))
			for i := range tracks {
				before[i] = tracks[i].ID
			}
			if err := st.RewritePlaylistTracks(id, kept); err != nil {
				return playlistsDedupedMsg{err: err}
			}
			changed = append(changed, dedupedPlaylist{id: id, before: before, after: kept})
			removed += n
		}
		return playlistsDedupedMsg{changed: changed, removed: removed}
	}
}

// undoPlaylistListDedupe restores every playlist changed by the last
// playlist.list_dedupe_all run to its previous track order.  The snapshot is
// always consumed; an expired snapshot reports undo_expired.
func (a *App) undoPlaylistListDedupe() tea.Cmd {
	snap := a.dedupeAllUndo
	a.dedupeAllUndo = nil
	if snap == nil || time.Now().After(snap.expiresAt) {
		a.statusMsg = T("undo_expired")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	a.statusMsg = ""
	entries := snap.entries
	st := a.st
	return func() tea.Msg {
		restored := 0
		for _, e := range entries {
			if st == nil {
				break
			}
			tracks, err := st.GetPlaylistTracks(e.id)
			if err != nil {
				return playlistsLoadedMsg{err: err, successMsg: T("undo_expired")}
			}
			current := make([]string, len(tracks))
			for i := range tracks {
				current[i] = tracks[i].ID
			}
			if len(current) != len(e.after) {
				return a.reloadPlaylistsWithStatus(T("undo_expired"))
			}
			same := true
			for i := range current {
				if current[i] != e.after[i] {
					same = false
					break
				}
			}
			if !same {
				return a.reloadPlaylistsWithStatus(T("undo_expired"))
			}
			// RestorePlaylistTracks re-adds the removed duplicates (still in
			// the library) in their original order; tracks that vanished from
			// the library are skipped.
			if _, err := st.RestorePlaylistTracks(e.id, e.before); err != nil {
				return playlistsLoadedMsg{err: err, successMsg: T("undo_expired")}
			}
			restored++
		}
		pls, err := st.GetPlaylists()
		status := T("undo_expired")
		if restored > 0 {
			status = fmt.Sprintf(T("playlist_list_undo_restored"), restored)
		}
		return playlistsLoadedMsg{playlists: pls, err: err, successMsg: status}
	}
}

// reloadPlaylistsWithStatus loads the playlist list and attaches successMsg.
func (a *App) reloadPlaylistsWithStatus(status string) tea.Msg {
	if a.st == nil {
		return playlistsLoadedMsg{successMsg: status}
	}
	pls, err := a.st.GetPlaylists()
	return playlistsLoadedMsg{playlists: pls, err: err, successMsg: status}
}
