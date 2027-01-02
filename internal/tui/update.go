package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		a.W, a.H = msg.Width, msg.Height
		a.progressBar.Width = a.miniPlayerW() - 6
		return a, nil

	case scanProgressMsg:
		if !a.loading {
			return a, nil
		}
		a.scanDone = msg.done
		a.scanTotal = msg.total
		return a, nil

	case scanDoneMsg:
		a.loading = false
		a.scanCancel = nil
		a.scanDone = 0
		a.scanTotal = 0
		// Update tracks regardless of error: cmdSyncLibrary always returns
		// whatever is in the DB even when syncErr is non-nil, so we show
		// the existing library and surface the error in the status bar.
		titleChanged := false
		if msg.tracks != nil {
			a.sortLocalTracks(msg.tracks)
			a.tracks = msg.tracks
			a.rebuildTrackPos()
			a.groupsDirty = true
			// Re-apply the current search query and format preference so the
			// filtered list stays consistent after a library reload.
			a.applyFilter()
			a.rebuildShuffleIDs()
			// Re-anchor currentIdx to the playing track's ID so the position
			// is correct after the library list is replaced.
			// If the playing track is no longer in the library, stop playback.
			// A track that still exists but is hidden by the search filter or
			// format preference must keep playing; only a missing track from
			// the full library is treated as removed.
			if a.currentTrack != nil {
				if a.trackPos(a.currentTrack.ID) >= 0 {
					// Track still exists — update cursor to its new position
					// when it is visible in the filtered list.
					if pos := a.filteredPos(a.currentTrack.ID); pos >= 0 {
						a.cursorPos = pos
					}
				} else {
					// Track no longer exists — stop immediately and drop all
					// per-track display state.
					a.stopPlayer()
					a.currentTrack = nil
					a.isFavorite = false
					a.clearLyricsState()
					a.resetChipState()
					a.syncMarquees()
					a.cursorPos = 0
					a.statusMsg = T("track_removed")
					a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
					titleChanged = true
				}
			}
			// Always clamp cursor and sync the row marquee after a
			// library reload, even when no track is playing.  Without
			// this the first render frame shows a stale/empty row.
			if n := a.filteredLen(); n > 0 {
				if a.cursorPos >= n {
					a.cursorPos = n - 1
				}
				if a.cursorPos < 0 {
					a.cursorPos = 0
				}
				a.syncRowMarquee()
			} else {
				a.cursorPos = 0
				a.mqRow.SetText("")
			}
			// The inline add-tracks panel holds indices into the old track
			// slice; rebuild them so it never renders or toggles stale rows.
			if a.addingTracks {
				a.applyAddFilter()
			}
		}
		if msg.statusMsg != "" {
			a.statusMsg = msg.statusMsg
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		} else if msg.err != nil {
			a.statusMsg = fmt.Sprintf(T("sync_error"), msg.err.Error())
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		} else if a.libScanFromReload {
			// Only show "Loaded N tracks" when the scan was explicitly
			// triggered by the reload action, not on every startup.
			a.statusMsg = fmt.Sprintf(T("loaded_tracks"), len(a.tracks))
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			a.libScanFromReload = false
		}
		// Rescanning can prune tracks that belong to playlists; refresh the
		// playlist list counts and the open playlist's track list so the
		// Playlist tab does not keep showing stale counts or removed tracks.
		var cmds []tea.Cmd
		if msg.tracks != nil && a.st != nil {
			if a.activeTab == tabPlaylist || len(a.playlists) > 0 {
				cmds = append(cmds, a.cmdLoadPlaylists())
			}
			cmds = append(cmds, a.cmdLoadFavoritesSet())
			if a.needsPlayCounts() {
				cmds = append(cmds, a.cmdLoadPlayCounts())
			}
			if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
				if pl := a.currentPlaylist(); pl.ID != "" {
					cmds = append(cmds, a.cmdLoadPlaylistTracks(pl.ID))
				}
			}
		}
		if titleChanged {
			if wt := a.windowTitleCmd(); wt != nil {
				cmds = append(cmds, wt)
			}
		}
		if len(cmds) > 0 {
			return a, tea.Batch(cmds...)
		}
		return a, nil

	case duplicatesRemovedMsg:
		return a, a.applyDuplicatesRemoved(msg)

	case playResultMsg:
		if msg.err != nil {
			// Automatic advancement skips bad tracks: try the next candidate
			// until one plays or all are exhausted (then show the error).
			if msg.auto && msg.trackID != "" {
				if cmd, ok := a.cmdAdvanceAfterFailure(msg.trackID); ok {
					return a, cmd
				}
			}
			a.playFailTried = nil
			a.statusMsg = fmt.Sprintf(T("playback_error"), msg.err.Error())
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.playFailTried = nil

		// Remember whether we were in chip mode before the track change.
		wasChipMode := a.chipMode

		// Reset all chip state unconditionally on track change.
		// Any in-flight conversion/crossfade goroutine will finish naturally
		// but its result will be ignored because the generation changed.
		a.resetChipState()

		if msg.track != nil && a.currentTrack != nil && a.currentTrack.ID != msg.track.ID {
			a.pushPlayHistory(a.currentTrack.ID)
		}
		a.currentTrack = msg.track
		// A successful play changes the history and invalidates any pending
		// recent clear/remove undo.
		a.undoRecent = nil
		// Record a successful play in the recently-played history.
		recordCmd := a.recordPlayCmd(msg.track)
		// Position the cursor on the newly playing track.
		if msg.track != nil {
			if pos := a.filteredPos(msg.track.ID); pos >= 0 {
				a.cursorPos = pos
			}
		}
		a.statusMsg = ""
		a.syncMarquees()
		// Sync the correct row marquee depending on the active view.
		// When the Playlist tab's track level is visible, mqRow must
		// reflect plTracks[trackCursor]; otherwise it follows the
		// Local tab's cursorPos.
		if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
			a.syncPlaylistTrackMarquee()
		} else {
			a.syncRowMarquee()
		}

		// Reset lyrics and kick off background load for the new track.
		a.clearLyricsState()
		a.lyricsLoading = msg.track != nil && a.provider != nil // loading until lyricsLoadedMsg arrives

		// Reset isFavorite for the new track; will be updated by cmdCheckFavorite.
		a.isFavorite = false

		var cmds []tea.Cmd
		// If we were in chip mode, automatically start converting the new track.
		if wasChipMode {
			cmds = append(cmds, a.cmdToggleChip())
		}
		if msg.track != nil {
			cmds = append(cmds, a.cmdLoadLyrics(*msg.track))
			cmds = append(cmds, a.cmdCheckFavorite(msg.track.ID))
		}
		if recordCmd != nil {
			cmds = append(cmds, recordCmd)
		}
		cmds = append(cmds, a.windowTitleCmd())
		return a, tea.Batch(cmds...)

	case playlistsDedupedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		if len(msg.changed) == 0 {
			a.statusMsg = T("playlist_list_dedupe_none")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.dedupeAllUndo = &undoPlaylistListDedupe{
			entries:   append([]dedupedPlaylist(nil), msg.changed...),
			expiresAt: time.Now().Add(playlistUndoWindow),
		}
		a.undoDelete = nil
		a.statusMsg = fmt.Sprintf(T("playlist_list_deduped"), len(msg.changed), msg.removed)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, a.cmdLoadPlaylists()

	case playlistsLoadedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		} else {
			prevPlID := a.currentPlaylist().ID
			a.playlists = msg.playlists
			a.invalidateOvlPlaylistDisplayOrder()
			// Recompute any active list-level filter against the fresh
			// playlists and clamp the cursor (e.g. after delete).
			a.refreshPlaylistListFilter(prevPlID)
			// After a reorder keep the cursor on the moved playlist so
			// repeated J/K presses continue moving the same entry.  The
			// cursor is a display index, so map through the active list
			// filter when one is applied.
			if msg.focusPlaylistID != "" {
				a.focusPlaylistInList(msg.focusPlaylistID)
				a.clampPlaylistCursor()
			} else if msg.restoreListCursorSet {
				a.listCursor = msg.restoreListCursor
				a.clampPlaylistCursor()
			}
			// Sync the playlist row marquee after any list reload.
			a.syncPlaylistRowMarquee()
			// Recompute the right-column width cache after list changes.
			a.refreshPlListMaxColW()
			// The add-to-playlist overlay holds a snapshot of the playlist
			// list.  Refresh it when it is open so a load triggered on open
			// (or any background reload) is reflected immediately.
			if a.activeOvl == overlayAddToPlaylist || a.activeOvl == overlayAddToPlaylistSearch {
				a.ovlPlaylists = msg.playlists
				a.invalidateOvlPlaylistDisplayOrder()
				a.refreshOvlPlaylistFilter()
			}
			if msg.deletedSnapshot != nil && msg.deletedSnapshot.ID != "" {
				snap := *msg.deletedSnapshot
				a.undoDelete = &undoPlaylistDelete{
					snapshot:  snap,
					expiresAt: time.Now().Add(playlistUndoWindow),
				}
			}
			if msg.successMsg != "" {
				a.statusMsg = msg.successMsg
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			}
		}
		// Restore track-level view on startup.
		restoreCmd := a.maybeRestorePlaylistTracks()
		return a, restoreCmd

	case playlistTracksLoadedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		if msg.duplicate {
			a.statusMsg = T("playlist_duplicate")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		// Keep the cached list counts fresh for every playlist mutation.
		for i := range a.playlists {
			if a.playlists[i].ID == msg.playlistID {
				a.playlists[i].TrackCount = msg.count
				a.invalidateOvlPlaylistDisplayOrder()
				a.refreshPlListMaxColW()
				break
			}
		}
		// Only replace the visible track list when the message is about the
		// playlist currently open.  Adding from another tab must not overwrite
		// the track list being viewed.
		if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks &&
			a.currentPlaylist().ID == msg.playlistID {
			a.plTracks = msg.tracks
			a.plTotalDurDirty = true
			if a.plSearchQuery != "" || a.plFavoritesOnly {
				// Keep an active playlist search or favorites-only filter
				// applied to the new track list (add/remove/undo/move/rescan
				// all arrive through this message).
				a.applyPlaylistFilter()
			}
			if a.trackCursor >= a.playlistViewLen() {
				a.trackCursor = a.playlistViewLen() - 1
			}
			if a.trackCursor < 0 {
				a.trackCursor = 0
			}
			// Anchor cursor to the currently playing track when entering
			// a playlist's track list (pendingTrackAnchor == true),
			// matching the behaviour of mature players (cmus, ncmpcpp)
			// that jump to the playing song when entering a new list.
			// Only anchor on explicit entry, not on background reloads
			// (e.g. favoriteChangedMsg) which should preserve the cursor.
			if a.pendingTrackAnchor {
				a.anchorPlaylistTrackCursor()
			}
			a.pendingTrackAnchor = false
			// Sync mqRow so the selected row renders the correct track
			// text immediately, rather than showing stale content from a
			// previous tab or playlist.
			a.syncPlaylistTrackMarquee()
		}
		return a, nil

	case favoritesSetLoadedMsg:
		if msg.ids != nil {
			a.favoriteSet = msg.ids
			a.favoriteSetReady = true
			if a.favoritesOnly {
				a.groupsDirty = true
				a.applyFilter()
				a.syncRowMarquee()
			}
			a.refreshPlaylistFavoritesFilter()
			a.refreshOverlayFavoritesFilters()
		}
		return a, nil

	case favoritesGroupChangedMsg:
		for _, id := range msg.ids {
			a.setFavoriteMembership(id, msg.favorite)
		}
		if a.favoritesOnly {
			a.groupsDirty = true
			a.applyFilter()
			a.syncRowMarquee()
		}
		a.refreshPlaylistFavoritesFilter()
		a.refreshOverlayFavoritesFilters()
		if msg.label != "" {
			if msg.favorite {
				a.statusMsg = iconHeartFilled() + " " + msg.label
			} else {
				a.statusMsg = iconHeartEmpty() + " " + msg.label
			}
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		if a.activeTab == tabPlaylist {
			return a, a.cmdLoadPlaylists()
		}
		return a, nil

	case favoriteChangedMsg:
		if msg.trackID == "" {
			return a, nil
		}
		// Update isFavorite only when this is about the currently playing track.
		if a.currentTrack != nil && msg.trackID == a.currentTrack.ID {
			a.isFavorite = msg.isFavorite
		}
		// Keep the row marker cache in sync with the toggle.
		if msg.trackTitle != "" {
			a.setFavoriteMembership(msg.trackID, msg.isFavorite)
			if a.favoritesOnly {
				a.groupsDirty = true
				a.applyFilter()
				a.syncRowMarquee()
			}
			a.refreshPlaylistFavoritesFilter()
			a.refreshOverlayFavoritesFilters()
		}
		// Show feedback only for explicit user actions (trackTitle is set by
		// cmdToggleFavorite; cmdCheckFavorite leaves it empty).
		if msg.trackTitle == "" {
			return a, nil
		}
		{
			if msg.isFavorite {
				a.statusMsg = iconHeartFilled() + " " + msg.trackTitle
			} else {
				a.statusMsg = iconHeartEmpty() + " " + msg.trackTitle
			}
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		// If we're viewing the Favorites playlist, reload its track list.
		// The playlist list is also refreshed so cached counts stay accurate.
		if a.activeTab == tabPlaylist &&
			a.depth == playlistDepthTracks &&
			a.currentPlaylist().ID == store.FavoritesPlaylistID {
			return a, tea.Batch(
				a.cmdLoadPlaylistTracks(store.FavoritesPlaylistID),
				a.cmdLoadPlaylists(),
			)
		}
		return a, a.cmdLoadPlaylists()

	case historyClearedMsg:
		return a, nil

	case trackStatsLoadedMsg:
		if msg.trackID != "" && msg.trackID == a.infoStatsTrackID {
			a.infoStats = msg.stats
			a.infoStatsHistory = msg.history
			a.infoStatsPlaylists = msg.playlists
			a.infoStatsResumeMs = msg.resumeMs
			a.infoStatsLyricsOffsetMs = msg.lyricsOffsetMs
		}
		return a, nil

	case listeningStatsLoadedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.lsRows = msg.rows
		a.lsTracks = msg.tracks
		a.recomputeListeningStats()
		a.lsLoaded = true
		a.clampListeningStatsCursor()
		if a.activeOvl == overlayListeningStats || a.activeOvl == overlayListeningStatsSearch {
			a.keepListeningStatsCursorVisible()
		}
		return a, nil

	case topPlayedLoadedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.tpEntries = msg.entries
		a.tpLoaded = true
		// Refreshed statistics reflect new plays, so they void a pending
		// clear-undo snapshot.
		if len(msg.entries) > 0 {
			a.undoTopPlay = nil
		}
		a.applyTopPlayedSort(a.tpSort)
		a.recomputeTopPlayedWindow()
		a.clampTopPlayedCursor()
		if a.activeOvl == overlayTopPlayed {
			a.keepTopPlayedCursorVisible()
		}
		return a, nil

	case recentLoadedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.recentTracks = msg.tracks
		a.recentTimes = msg.times
		a.recentLoaded = true
		a.applyRecentSort(a.recentSort)
		a.recomputeRecentWindow()
		a.clampRecentCursor()
		if a.activeOvl == overlayRecent {
			a.keepRecentCursorVisible()
		}
		return a, nil

	case playlistPlayMsg:
		// Replace the local library filteredIdxs with the playlist track order.
		// First, ensure all playlist tracks are present in a.tracks; add missing ones.
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error") + ": " + msg.err.Error()
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		existing := make(map[string]int, len(a.tracks))
		for i, t := range a.tracks {
			existing[t.ID] = i
		}
		newIdxs := make([]int, 0, len(msg.tracks))
		for _, pt := range msg.tracks {
			if idx, ok := existing[pt.ID]; ok {
				newIdxs = append(newIdxs, idx)
			}
		}
		if len(newIdxs) == 0 {
			a.statusMsg = T("no_tracks_hint")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		// Warn when some playlist tracks are no longer in the library.
		if len(newIdxs) < len(msg.tracks) {
			a.statusMsg = fmt.Sprintf(T("playlist_tracks_missing"), len(msg.tracks)-len(newIdxs))
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		}
		a.filteredIdxs = newIdxs
		a.rebuildFilteredPos()
		a.recalcLocalTotalDur()
		// The visible list is now the playlist order; invalidate any shuffle
		// sequence built from the previous Local list so random mode rebuilds
		// it from the playlist tracks on the next selection.
		a.shuffleIDs = nil
		pos := msg.startPos
		if pos >= len(newIdxs) {
			pos = 0
		}
		a.cursorPos = pos
		a.syncRowMarquee()
		return a, a.cmdPlayTrack(pos)

	case historyRestoredMsg, noopMsg:
		return a, nil

	case playlistListQueuedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.appendVisibleIDsToQueue(msg.ids)
		return a, nil

	case playlistQueuedMsg:
		if msg.err != nil {
			a.statusMsg = T("playlist_load_error")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		if len(msg.ids) == 0 {
			a.statusMsg = T("playlist_queue_empty")
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		added := 0
		snap := a.captureQueueUndo(undoQueueEnqueueOp)
		if msg.front {
			// Insert in reverse so the playlist order appears at the queue front.
			for i := len(msg.ids) - 1; i >= 0; i-- {
				if a.enqueue(msg.ids[i], true) {
					added++
				}
			}
		} else {
			for _, id := range msg.ids {
				if a.enqueue(id, false) {
					added++
				}
			}
		}
		if added == 0 {
			a.statusMsg = fmt.Sprintf(T("queue_all_in_queue"), len(msg.ids))
		} else {
			a.commitQueueUndo(snap)
			a.statusMsg = fmt.Sprintf(T("playlist_queued"), added, msg.name)
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case queueSavedMsg:
		if msg.err != nil {
			a.statusMsg = fmt.Sprintf(T("queue_save_error"), msg.err.Error())
		} else {
			a.statusMsg = fmt.Sprintf(T("queue_saved_playlist"), msg.count, msg.name)
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case playlistImportedMsg:
		if msg.err != nil {
			a.statusMsg = fmt.Sprintf(T("playlist_import_error"), msg.err.Error())
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		prevPlID := a.currentPlaylist().ID
		a.playlists = msg.playlists
		a.invalidateOvlPlaylistDisplayOrder()
		a.refreshPlaylistListFilter(prevPlID)
		a.focusPlaylistInList(msg.playlistID)
		a.clampPlaylistCursor()
		a.syncPlaylistRowMarquee()
		a.refreshPlListMaxColW()
		a.statusMsg = fmt.Sprintf(T("playlist_imported"), msg.count, msg.name)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case playlistExportedMsg:
		if msg.err != nil {
			a.statusMsg = fmt.Sprintf(T("playlist_export_error"), msg.err.Error())
		} else {
			a.statusMsg = fmt.Sprintf(T("playlist_exported"), msg.path)
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case playlistBatchExportedMsg:
		switch {
		case msg.err != nil:
			a.statusMsg = fmt.Sprintf(T("playlist_export_error"), msg.err.Error())
		case msg.count == 0:
			a.statusMsg = T("playlist_export_none")
		default:
			a.statusMsg = fmt.Sprintf(T("playlist_batch_exported"), msg.count, msg.dir)
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case groupBatchExportedMsg:
		switch {
		case msg.err != nil:
			a.statusMsg = fmt.Sprintf(T("playlist_export_error"), msg.err.Error())
		case msg.count == 0:
			a.statusMsg = T("playlist_export_none")
		default:
			a.statusMsg = fmt.Sprintf(T("playlist_batch_exported"), msg.count, msg.dir)
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case seekDoneMsg:
		a.statusMsg = formatSeekStatus(msg.pos, msg.dur)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case playModeChangedMsg:
		a.playMode = msg.mode
		if a.playMode == playModeRandom {
			a.rebuildShuffleIDs()
		}
		var loadCounts tea.Cmd
		if a.playMode == playModeWeighted {
			loadCounts = a.cmdLoadPlayCounts()
		}
		switch a.playMode {
		case playModeSequential:
			a.statusMsg = T("mode_sequential")
		case playModeLoop:
			a.statusMsg = T("mode_loop")
		case playModeSingle:
			a.statusMsg = T("mode_single")
		case playModeRandom:
			a.statusMsg = T("mode_random")
		case playModeWeighted:
			a.statusMsg = T("mode_weighted")
		}
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, loadCounts

	case ratingChangedMsg:
		a.applyRatingChanged(msg.trackID, msg.rating)
		return a, nil

	case playCountsDirtyMsg:
		if a.needsPlayCounts() || a.playMode == playModeWeighted || a.anyActiveFilterUsesPlayCount() {
			a.playCounts = nil
			return a, a.cmdLoadPlayCounts()
		}
		return a, nil

	case weightedCountsLoadedMsg:
		if a.playCounts == nil {
			a.playCounts = make(map[string]library.PlaySortStats, len(msg.counts))
		}
		// Replace with the fresh snapshot so removed or reset stats are not
		// retained from an earlier load.
		for id := range a.playCounts {
			delete(a.playCounts, id)
		}
		for id, n := range msg.counts {
			a.playCounts[id] = n
		}
		if a.needsPlayCounts() {
			a.resyncPlayCountsOrder()
		}
		a.refilterPlayCountQueries()
		return a, nil

	case retroChangedMsg:
		a.retroIdx = msg.idx
		if a.player != nil {
			a.player.SetRetroPreset(msg.idx)
		}
		a.statusMsg = fmt.Sprintf(T("retro_status"), retroLabel(a.retroIdx))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a, nil

	case chip8DoneMsg:
		// Ignore results from a previous track: the chip state was reset
		// when the track changed and must not be overwritten.
		if msg.gen != a.chipGen {
			return a, nil
		}
		if msg.err != nil {
			// Conversion failed — unlock and surface the error.
			a.chipBusy = false
			a.chipConverting = false
			a.statusMsg = fmt.Sprintf(T("chip_convert_failed"), msg.err.Error())
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		// Cache the result; conversion phase is done, crossfade phase begins.
		a.chipPath = msg.chipPath
		a.chipOrigin = msg.originPath
		a.chipConverting = false
		if a.player == nil {
			// No player to crossfade (tests / headless): release the busy lock.
			a.chipBusy = false
			return a, nil
		}
		pos := a.player.Position()
		gen := a.chipGen
		gainDB := replayGainForTrack(a.currentTrack, ActiveReplayGainMode())
		// Crossfade runs in a tea.Cmd goroutine; state mutations happen via
		// chipCrossfadeDoneMsg so we never write App fields from a goroutine.
		return a, func() tea.Msg {
			a.player.SetReplayGain(gainDB)
			applyActiveEQ(a.player)
			applyActiveSpeed(a.player)
			if err := a.player.CrossfadeTo(msg.chipPath, pos); err != nil {
				return chipCrossfadeDoneMsg{gen: gen, chipMode: false, err: err}
			}
			return chipCrossfadeDoneMsg{gen: gen, chipMode: true}
		}

	case chipCrossfadeDoneMsg:
		if msg.gen != a.chipGen {
			return a, nil
		}
		if msg.err != nil {
			// Opening the target stream failed; the previous playback state
			// is unchanged.  Unlock and surface the error.
			a.chipBusy = false
			a.statusMsg = fmt.Sprintf(T("chip_convert_failed"), msg.err.Error())
			a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
			return a, nil
		}
		a.chipMode = msg.chipMode
		a.chipBusy = false
		return a, nil

	case lyricsLoadedMsg:
		// Discard stale results: the lyrics state was reset after this
		// request started (track change, stop, replay, removal).
		if msg.gen != a.lyricsGen {
			return a, nil
		}
		// Discard stale results — track may have changed while loading.
		if a.currentTrack != nil && msg.trackID == a.currentTrack.ID {
			if msg.err != nil {
				// Fetch failed (e.g. network timeout, context cancelled).
				// Leave lines nil so the UI shows "No lyrics" rather than stale data.
				a.lines = nil
				a.synced = false
			} else {
				a.lines = msg.lines
				a.offset = msg.offset
				a.activeIdx = -1
				a.trackID = msg.trackID
				a.maxTextW = maxLineWidth(msg.lines)
				// Determine whether any line carries a real timestamp.
				// Pure plain-text lyrics (all Time=0) are shown statically
				// without any active-line highlight.
				a.synced = false
				for _, l := range msg.lines {
					if l.Time > 0 {
						a.synced = true
						break
					}
				}
			}
		}
		a.lyricsLoading = false
		return a, nil

	case playbackEndedMsg:
		// Sequential mode reached the end of the list — clear the playing
		// state so the status bar correctly shows Stopped.
		a.clearSleepTimer()
		a.currentTrack = nil
		a.isFavorite = false
		a.clearLyricsState()
		a.resetChipState()
		a.syncMarquees()
		// Re-anchor cursor row text so row 0 isn't blank.  Sync the
		// correct marquee depending on the active view.
		if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
			a.syncPlaylistTrackMarquee()
		} else {
			a.syncRowMarquee()
		}
		return a, a.windowTitleCmd()

	case tickMsg:
		a.tickMarquees()
		a.syncLyricsActive()
		a.checkSleepTimer(time.Now())
		a.flushResumePosition(true)
		// Clear transient status messages after their expiry time.
		if !a.statusMsgExpiry.IsZero() && time.Now().After(a.statusMsgExpiry) {
			a.statusMsg = ""
			a.statusMsgExpiry = time.Time{}
		}
		// Browse cursor expiry: count ticks while cursor is active.
		// Do NOT reset immediately — wait for the next line change so the
		// snap-back happens at a natural lyric boundary (smooth transition).
		if a.browseCenterIdx >= 0 && !a.browseExpired {
			a.browseTicks++
			if a.browseTicks >= browseFadeOutTicks {
				a.browseExpired = true
			}
		}
		return a, tea.Batch(tick(), a.windowTitleCmd())

	case trackDoneMsg:
		if a.stopAtEndOfTrack() {
			return a, nil
		}
		return a, a.cmdAdvance()

	case tea.KeyMsg:
		return a, a.handleKey(msg)

	case tea.MouseMsg:
		return a, a.handleMouse(msg)

	case cursor.BlinkMsg:
		return a, a.blinkActiveInput(msg)

	case progress.FrameMsg:
		prog, cmd := a.progressBar.Update(msg)
		a.progressBar = prog.(progress.Model)
		return a, cmd

	}

	// Forward to search input while search overlay is active.
	if a.activeOvl == overlaySearch || a.activeOvl == overlayHelpSearch || a.activeOvl == overlaySettingsSearch || a.activeOvl == overlayQueueSearch || a.activeOvl == overlayRecentSearch || a.activeOvl == overlayTopPlayedSearch || a.activeOvl == overlayDuplicatesSearch || a.activeOvl == overlayListeningStatsSearch || a.activeOvl == overlayAddToPlaylistSearch {
		var cmd tea.Cmd
		before := a.searchInput.Value()
		a.searchInput, cmd = a.searchInput.Update(msg)
		// Cursor-blink and other non-text messages must not re-run the whole
		// library filter; only an actual query change does.
		if a.searchInput.Value() != before {
			if a.playlistSearchScope() {
				a.applyPlaylistFilter()
				a.syncPlaylistTrackMarquee()
			} else if a.playlistListSearchScope() {
				a.applyPlaylistListFilter()
				a.syncPlaylistRowMarquee()
			} else if a.ovlAddSearchScope() {
				a.applyOvlPlaylistFilter()
			} else if a.queueSearchScope() {
				a.applyQueueFilter()
				a.keepQueueCursorVisible()
			} else if a.recentSearchScope() {
				a.applyRecentFilter()
				a.keepRecentCursorVisible()
			} else if a.topPlayedSearchScope() {
				a.applyTopPlayedFilter()
				a.keepTopPlayedCursorVisible()
			} else if a.duplicatesSearchScope() {
				a.applyDuplicatesFilter()
				a.keepDuplicatesCursorVisible()
			} else if a.listeningStatsSearchScope() {
				a.applyListeningStatsFilter()
				a.keepListeningStatsCursorVisible()
			} else {
				a.applyFilter()
			}
		}
		return a, cmd
	}

	return a, nil
}

// blinkActiveInput forwards a cursor blink message to the focused text input
// of the active input scope.  Every textinput.Focus() command chain ends in
// cursor.BlinkMsg, which must be fed back to that same input for the cursor
// to keep blinking; without this only the search box receives blink messages.
func (a *App) blinkActiveInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch {
	case a.activeOvl == overlaySettings && a.settingsEditing:
		switch a.settingsActive {
		case settingsFieldMusicDir:
			a.musicDirInput, cmd = a.musicDirInput.Update(msg)
		case settingsFieldChipOpts:
			a.settingsInput, cmd = a.settingsInput.Update(msg)
		}
	case a.activeOvl == overlayAddToPlaylist && a.overlayCreating:
		a.nameInput, cmd = a.nameInput.Update(msg)
	case a.activeTab == tabPlaylist && a.inputMode != playlistInputNone:
		a.nameInput, cmd = a.nameInput.Update(msg)
	case a.addingTracks:
		a.addInput, cmd = a.addInput.Update(msg)
	case a.activeOvl == overlaySearch, a.activeOvl == overlayHelpSearch, a.activeOvl == overlaySettingsSearch, a.activeOvl == overlayAddToPlaylistSearch:
		a.searchInput, cmd = a.searchInput.Update(msg)
	default:
		return nil
	}
	return cmd
}
