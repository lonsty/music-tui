package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// playlistTrackCtx returns the TrackListContext for the Playlist tab's track
// level (depth == playlistDepthTracks).  It re-uses the shared track-list
// engine so that every shared registry action works identically inside
// a playlist without any extra code.
func (a *App) playlistTrackCtx() TrackListContext {
	if a.playlistCtxReady {
		return a.cachedPlaylistCtx
	}
	a.playlistCtxReady = true
	a.cachedPlaylistCtx = TrackListContext{
		// ── Data ─────────────────────────────────────────────────────────
		Count: func() int {
			return a.playlistViewLen()
		},
		TrackAt:    a.playlistTrackAt,
		CursorPos:  &a.trackCursor,
		HitKind:    hitPlaylistTracks,
		PlayingPos: a.playlistPlayingPos,
		PageSize:   a.trackPageSize,

		// ── Rendering ────────────────────────────────────────────────────
		HeaderTitle: func() string {
			pl := a.currentPlaylist()
			return ansiStyled(
				iconWithSpace(iconPlaylist())+T("playlist_header")+
					breadcrumbSep()+a.playlistDisplayName(pl), lavender, "", true)
		},
		HeaderRight: func() string {
			return ansiStyled(" "+T("playlist_back_hint"), overlay0, "", false)
		},
		TotalDuration: a.playlistTotalDuration,
		// Enable marquee so the selected track row scrolls just like Local tab.
		UseMarquee:        true,
		ShowSearchBar:     true,
		ShowFavoritesChip: true,
		SortChip:          a.playlistSortChip,
		SortAction:        actionPlaylistSort,

		// ── Key callbacks ─────────────────────────────────────────────────
		OnEnter: func(a *App, pos int) tea.Cmd {
			pl := a.currentPlaylist()
			// pos is a position in the displayed (possibly filtered) view; the
			// play command loads the full playlist and starts at the real index.
			if real := a.playlistIndexOf(pos); real >= 0 {
				return a.cmdPlayPlaylist(pl.ID, real)
			}
			return nil
		},
		OnExtraKeys: func(a *App, action ActionID, msg tea.KeyMsg) (bool, tea.Cmd) {
			switch action {
			case actionExportM3U:
				// Export the currently displayed (filtered, sorted) playlist tracks.
				tracks := make([]library.Track, 0, a.playlistViewLen())
				for pos := 0; pos < a.playlistViewLen(); pos++ {
					tracks = append(tracks, a.playlistTrackAt(pos))
				}
				return true, a.cmdExportTracks(a.playlistDisplayName(a.currentPlaylist()), tracks)
			case actionPlaylistRemove:
				// Remove cursor track from the playlist and arm undo.
				if t, realIdx, ok := a.playlistCursorTrackInfo(); ok {
					pl := a.currentPlaylist()
					a.undoRemove = &undoRemove{
						playlistID: pl.ID,
						trackID:    t.ID,
						position:   realIdx,
						title:      t.DisplayTitle(),
						expiresAt:  time.Now().Add(playlistUndoWindow),
					}
					a.statusMsg = fmt.Sprintf(T("playlist_removed_detail"), t.DisplayTitle())
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, a.cmdRemoveTrackFromPlaylist(pl.ID, t.ID)
				}
				return true, nil
			case actionPlaylistRemoveBelow:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) == 0 {
					return true, nil
				}
				t, realIdx, ok := a.playlistCursorTrackInfo()
				if !ok || realIdx < 0 || realIdx >= len(a.plTracks) {
					return true, nil
				}
				order := playlistIDSequence(a.plTracks)
				removed := len(order) - realIdx - 1
				if removed <= 0 {
					return true, nil
				}
				kept := append([]library.Track(nil), a.plTracks[:realIdx+1]...)
				target := playlistIDSequence(kept)
				a.undoRemove = &undoRemove{
					kind:       undoKindTrim,
					playlistID: pl.ID,
					order:      order,
					target:     target,
					cursorID:   t.ID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = kept
				a.plTotalDurDirty = true
				a.trackCursor = realIdx
				a.clampPlaylistTrackCursor()
				a.syncPlaylistTrackMarquee()
				a.statusMsg = fmt.Sprintf(T("playlist_removed_below"), removed, a.playlistDisplayName(pl))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdTrimPlaylistFrom(pl.ID, realIdx+1)
			case actionPlaylistClearTracks:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) == 0 {
					return true, nil
				}
				cursorID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					cursorID = t.ID
				}
				order := playlistIDSequence(a.plTracks)
				count := len(order)
				a.undoRemove = &undoRemove{
					kind:       undoKindClear,
					playlistID: pl.ID,
					order:      order,
					target:     []string{},
					cursorID:   cursorID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = nil
				a.plTotalDurDirty = true
				a.trackCursor = 0
				a.syncPlaylistTrackMarquee()
				a.statusMsg = fmt.Sprintf(T("playlist_cleared"), count, a.playlistDisplayName(pl))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdClearPlaylistTracks(pl.ID)
			case actionPlaylistUndo:
				undo := a.undoRemove
				// Undo is scoped to the playlist where the operation happened:
				// restoring into another playlist would silently edit a
				// playlist the user is no longer looking at.
				cur := a.currentPlaylist().ID
				if undo == nil || time.Now().After(undo.expiresAt) ||
					(cur != "" && undo.playlistID != cur) {
					a.undoRemove = nil
					a.statusMsg = T("undo_expired")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, nil
				}
				a.undoRemove = nil
				if undo.kind == undoKindTrim {
					if len(a.plTracks) != len(undo.target) {
						a.statusMsg = T("undo_expired")
						a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
						return true, nil
					}
					for i := range undo.target {
						if a.plTracks[i].ID != undo.target[i] {
							a.statusMsg = T("undo_expired")
							a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
							return true, nil
						}
					}
					byID := make(map[string]library.Track, len(a.tracks))
					for i := range a.tracks {
						byID[a.tracks[i].ID] = a.tracks[i]
					}
					restored := make([]library.Track, 0, len(undo.order))
					for _, id := range undo.order {
						if tr, ok := byID[id]; ok {
							restored = append(restored, tr)
						}
					}
					a.plTracks = restored
					a.plTotalDurDirty = true
					if a.plFiltered != nil {
						a.applyPlaylistFilter()
					}
					a.trackCursor = 0
					if undo.cursorID != "" {
						if pos := a.playlistRealPos(undo.cursorID); pos >= 0 {
							a.trackCursor = pos
						}
					}
					a.clampPlaylistTrackCursor()
					a.syncPlaylistTrackMarquee()
					a.statusMsg = T("playlist_order_restored")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, a.cmdRestoreClearedPlaylist(undo.playlistID, undo.order)
				}
				if undo.kind == undoKindClear {
					if len(a.plTracks) != 0 || len(undo.order) == 0 {
						a.statusMsg = T("undo_expired")
						a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
						return true, nil
					}
					byID := make(map[string]library.Track, len(a.tracks))
					for i := range a.tracks {
						byID[a.tracks[i].ID] = a.tracks[i]
					}
					restored := make([]library.Track, 0, len(undo.order))
					for _, id := range undo.order {
						if tr, ok := byID[id]; ok {
							restored = append(restored, tr)
						}
					}
					a.plTracks = restored
					a.plTotalDurDirty = true
					if a.plFiltered != nil {
						a.applyPlaylistFilter()
					}
					a.trackCursor = 0
					if undo.cursorID != "" {
						if pos := a.playlistRealPos(undo.cursorID); pos >= 0 {
							a.trackCursor = pos
						}
					}
					a.clampPlaylistTrackCursor()
					a.syncPlaylistTrackMarquee()
					a.statusMsg = T("playlist_order_restored")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, a.cmdRestoreClearedPlaylist(undo.playlistID, undo.order)
				}
				if undo.kind == undoKindOrder {
					restored, ok := a.restoredPlaylistOrder(undo)
					if !ok {
						a.statusMsg = T("undo_expired")
						a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
						return true, nil
					}
					a.plTracks = restored
					a.plTotalDurDirty = true
					if a.plFiltered != nil {
						// A search filter applied after the reorder indexes
						// plTracks positions; rebuild it for the restored order.
						a.applyPlaylistFilter()
					}
					if undo.kind == undoKindOrder && undo.orderPosSet && undo.orderPos >= 0 && undo.orderPos < len(a.plTracks) {
						a.trackCursor = undo.orderPos
					} else if undo.cursorID != "" {
						if pos := a.playlistRealPos(undo.cursorID); pos >= 0 {
							if a.plFiltered != nil {
								for i, idx := range a.plFiltered {
									if idx == pos {
										pos = i
										break
									}
								}
							}
							a.trackCursor = pos
						}
					}
					a.clampPlaylistTrackCursor()
					a.syncPlaylistTrackMarquee()
					a.statusMsg = T("playlist_order_restored")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					return true, a.cmdReorderPlaylist(undo.playlistID, undo.order)
				}
				a.statusMsg = fmt.Sprintf(T("undo_restored"), undo.title)
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdInsertTrackAt(undo.playlistID, undo.trackID, undo.position)
			case actionPlaylistMoveDown, actionPlaylistMoveUp:
				delta := 1
				if action == actionPlaylistMoveUp {
					delta = -1
				}
				t, realIdx, ok := a.playlistCursorTrackInfo()
				next := realIdx + delta
				if !ok || next < 0 || next >= len(a.plTracks) {
					return true, nil
				}
				pl := a.currentPlaylist()
				if a.plFiltered == nil {
					a.trackCursor = next
					a.syncPlaylistTrackMarquee()
				}
				order := playlistIDSequence(a.plTracks)
				if target := movedPlaylistOrder(order, t.ID, delta); target != nil {
					a.undoRemove = &undoRemove{
						kind:       undoKindOrder,
						playlistID: pl.ID,
						order:      order,
						target:     target,
						cursorID:   t.ID,
						expiresAt:  time.Now().Add(playlistUndoWindow),
					}
				}
				return true, a.cmdMoveTrack(pl.ID, t.ID, delta)
			case actionPlaylistMoveTop, actionPlaylistMoveBottom:
				t, realIdx, ok := a.playlistCursorTrackInfo()
				if !ok || len(a.plTracks) <= 1 {
					return true, nil
				}
				to := 0
				if action == actionPlaylistMoveBottom {
					to = len(a.plTracks) - 1
				}
				if realIdx == to {
					return true, nil
				}
				pl := a.currentPlaylist()
				order := playlistIDSequence(a.plTracks)
				moved := append([]library.Track(nil), a.plTracks[realIdx])
				moved[0] = a.plTracks[realIdx]
				rest := make([]library.Track, 0, len(a.plTracks)-1)
				rest = append(rest, a.plTracks[:realIdx]...)
				rest = append(rest, a.plTracks[realIdx+1:]...)
				nextTracks := make([]library.Track, 0, len(a.plTracks))
				nextTracks = append(nextTracks, rest[:to]...)
				nextTracks = append(nextTracks, moved...)
				nextTracks = append(nextTracks, rest[to:]...)
				target := playlistIDSequence(nextTracks)
				a.undoRemove = &undoRemove{
					kind:       undoKindOrder,
					playlistID: pl.ID,
					order:      order,
					target:     target,
					cursorID:   t.ID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = nextTracks
				a.plTotalDurDirty = true
				a.trackCursor = to
				a.clampPlaylistTrackCursor()
				a.syncPlaylistTrackMarquee()
				return true, a.cmdMoveTrackToPosition(pl.ID, t.ID, to)
			case actionPlaylistShuffle:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) <= 1 {
					return true, nil
				}
				cursorID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					cursorID = t.ID
				}
				order := playlistIDSequence(a.plTracks)
				shuffled := append([]library.Track(nil), a.plTracks...)
				for i := len(shuffled) - 1; i > 0; i-- {
					j := playlistShuffleRand(i + 1)
					if j < 0 || j > i {
						j = i
					}
					shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
				}
				target := playlistIDSequence(shuffled)
				a.undoRemove = &undoRemove{
					kind:       undoKindOrder,
					playlistID: pl.ID,
					order:      order,
					target:     target,
					cursorID:   cursorID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = shuffled
				a.plTotalDurDirty = true
				a.trackCursor = 0
				a.syncPlaylistTrackMarquee()
				a.statusMsg = fmt.Sprintf(T("playlist_shuffled"), len(a.plTracks))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdReorderPlaylist(pl.ID, target)
			case actionPlaylistReverse:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) <= 1 {
					return true, nil
				}
				cursorID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					cursorID = t.ID
				}
				order := playlistIDSequence(a.plTracks)
				reversed := make([]library.Track, len(a.plTracks))
				for i := range a.plTracks {
					reversed[len(a.plTracks)-1-i] = a.plTracks[i]
				}
				target := playlistIDSequence(reversed)
				a.undoRemove = &undoRemove{
					kind:       undoKindOrder,
					playlistID: pl.ID,
					order:      order,
					target:     target,
					cursorID:   cursorID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = reversed
				a.plTotalDurDirty = true
				a.trackCursor = 0
				a.syncPlaylistTrackMarquee()
				a.statusMsg = fmt.Sprintf(T("playlist_reversed"), len(a.plTracks))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdReorderPlaylist(pl.ID, target)
			case actionPlaylistSort, actionPlaylistSortDesc:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) == 0 {
					return true, nil
				}
				prevID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					prevID = t.ID
				}
				var next library.SortOrder
				if action == actionPlaylistSortDesc {
					a.plSortDesc = !a.plSortDesc
					next = a.plSortOrder
				} else {
					next = library.NextSortOrder(a.plSortOrder)
					a.plSortOrder = next
					a.plSortDesc = false
					a.saveSetting(store.KeyPlaylistSortOrder, library.SortOrderKey(next))
				}
				a.saveSetting(store.KeyPlaylistSortDesc, sortDescValue(a.plSortDesc))
				order := playlistIDSequence(a.plTracks)
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				sorted := append([]library.Track(nil), a.plTracks...)
				sortTracksByOrder(sorted, next, a.plSortDesc, a.playCounts)
				target := playlistIDSequence(sorted)
				a.undoRemove = &undoRemove{
					kind:       undoKindOrder,
					playlistID: pl.ID,
					order:      order,
					target:     target,
					cursorID:   prevID,
					expiresAt:  time.Now().Add(playlistUndoWindow),
				}
				a.plTracks = sorted
				a.plTotalDurDirty = true
				if prevID != "" {
					if pos := a.playlistRealPos(prevID); pos >= 0 {
						a.trackCursor = pos
					}
				}
				a.clampPlaylistTrackCursor()
				a.syncPlaylistTrackMarquee()
				if action == actionPlaylistSortDesc {
					if a.plSortDesc {
						a.statusMsg = T("sort_desc_on")
					} else {
						a.statusMsg = T("sort_desc_off")
					}
				} else {
					a.statusMsg = fmt.Sprintf(T("sort_status"), sortOrderLabel(next))
				}
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				reorder := a.cmdReorderPlaylist(pl.ID, target)
				if a.needsPlayCountsFor(next) && action == actionPlaylistSort {
					return true, tea.Batch(reorder, a.cmdLoadPlayCounts())
				}
				return true, reorder
			case actionPlaylistDedupe:
				pl := a.currentPlaylist()
				if pl.ID == "" || len(a.plTracks) <= 1 {
					return true, nil
				}
				kept, removed := dedupePlaylistTracksOrder(a.plTracks)
				if removed == 0 {
					return true, nil
				}
				cursorID := ""
				if t, ok := a.playlistCursorTrack(); ok {
					cursorID = t.ID
				}
				order := playlistIDSequence(a.plTracks)
				target := playlistIDSequence(kept)
				a.undoRemove = &undoRemove{
					kind:        undoKindOrder,
					playlistID:  pl.ID,
					order:       order,
					target:      target,
					cursorID:    cursorID,
					orderPos:    a.trackCursor,
					orderPosSet: true,
					expiresAt:   time.Now().Add(playlistUndoWindow),
				}
				if a.plFiltered != nil {
					a.clearPlaylistSearch(false)
				}
				a.plTracks = kept
				a.plTotalDurDirty = true
				if cursorID != "" {
					if pos := a.playlistRealPos(cursorID); pos >= 0 {
						a.trackCursor = pos
					}
				}
				a.clampPlaylistTrackCursor()
				a.syncPlaylistTrackMarquee()
				a.statusMsg = fmt.Sprintf(T("playlist_deduped"), removed, a.playlistDisplayName(pl))
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				return true, a.cmdReorderPlaylist(pl.ID, target)
			case actionPlaylistAddTrack:
				// Open inline add-tracks search panel.
				a.addingTracks = true
				a.addDelta = make(map[string]int)
				a.addInput.SetValue("")
				cmd := a.addInput.Focus()
				a.applyAddFilter()
				a.addCursor = 0
				return true, cmd
			}
			return false, nil
		},
		OnEsc: func(a *App) {
			// Return to the playlist list level; leaving the level also drops
			// any playlist-scoped search filter.
			a.clearPlaylistSearch(false)
			a.depth = playlistDepthList
			// Sync the playlist row marquee so the selected row
			// shows the correct playlist name immediately.
			a.syncPlaylistRowMarquee()
		},
		SyncMarquee: func(a *App) {
			// Update mqRow from the playlist track under the cursor,
			// NOT from filteredIdxs[cursorPos] which belongs to the Local tab.
			a.syncPlaylistTrackMarquee()
		},
		LikeTarget: func(a *App) *library.Track {
			// Like the track under the cursor, consistent with Local tab.
			if t, ok := a.playlistCursorTrack(); ok {
				return &t
			}
			return nil
		},

		EmptyMsg:   "playlist_tracks_empty",
		EmptyHints: []ActionID{actionPlaylistAddTrack, actionReload},
	}
	return a.cachedPlaylistCtx
}
