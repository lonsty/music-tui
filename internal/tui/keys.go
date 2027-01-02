package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// cmdQuit saves the session and stops playback before quitting.
func (a *App) cmdQuit() tea.Cmd {
	return tea.Sequence(
		func() tea.Msg { a.flushResumePosition(false); a.saveSession(); a.stopPlayer(); return noopMsg{} },
		tea.Quit,
	)
}

// stopPlayer stops the audio player when one is attached.  A nil player is a
// no-op so teardown paths stay safe in tests and headless contexts.
func (a *App) stopPlayer() {
	if a.player != nil {
		a.player.Stop()
	}
}

// quitOrConfirm requires a second quit action within the status-message window.
func (a *App) quitOrConfirm() tea.Cmd {
	now := time.Now()
	if !a.quitArmedAt.IsZero() && now.Sub(a.quitArmedAt) <= statusMsgDuration {
		a.quitArmedAt = time.Time{}
		return a.cmdQuit()
	}
	a.quitArmedAt = now
	a.statusMsg = T("quit_confirm")
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return nil
}

// openSettings initialises and opens the settings overlay.
func (a *App) openSettings() {
	a.activeOvl = overlaySettings
	a.ovlScrollRow = 0
	a.settingsActive = settingsFieldMusicDir
	a.settingsEditing = false
	a.musicDirInput.SetValue(a.musicDir)
	a.musicDirInput.Blur()
	a.settingsInput.SetValue(a.chip8Options)
	a.settingsInput.Blur()
}

// restoreLocalFilter re-applies the search filter so the Local tab shows the
// full library after returning from the Playlist tab.
func (a *App) restoreLocalFilter() {
	a.applyFilter()
	if a.currentTrack != nil {
		if pos := a.filteredPos(a.currentTrack.ID); pos >= 0 {
			a.cursorPos = pos
		}
	}
	if n := a.filteredLen(); n > 0 {
		if a.cursorPos >= n {
			a.cursorPos = n - 1
		}
		if a.cursorPos < 0 {
			a.cursorPos = 0
		}
	} else {
		a.cursorPos = 0
	}
	a.syncRowMarquee()
}

func (a *App) closeSettings() {
	a.activeOvl = overlayNone
	a.ovlScrollRow = 0
	a.settingsEditing = false
	a.settingsQuery = ""
	a.searchInput.SetValue("")
	a.searchInput.Blur()
	a.musicDirInput.Blur()
	a.settingsInput.Blur()
}

func (a *App) closeOverlay() {
	if a.activeOvl == overlayHelp || a.activeOvl == overlayHelpSearch {
		a.helpQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
	}
	if a.activeOvl == overlayHelp && a.overlayBeforeHelp != overlayNone {
		a.activeOvl = a.overlayBeforeHelp
		a.overlayBeforeHelp = overlayNone
		a.ovlScrollRow = 0
		return
	}
	if a.activeOvl == overlayInfo {
		a.infoOverlayTrackID = ""
	}
	if a.activeOvl == overlayHelpSearch {
		if a.overlayBeforeHelp != overlayNone {
			a.activeOvl = a.overlayBeforeHelp
			a.overlayBeforeHelp = overlayNone
			a.ovlScrollRow = 0
			return
		}
		a.activeOvl = overlayNone
		a.ovlScrollRow = 0
		return
	}
	switch a.activeOvl {
	case overlayQueue:
		// The favorites-only filter is transient and cleared on close; the
		// search query and hide-skipped view persist across closing.
		if a.qFavoritesOnly {
			a.qFavoritesOnly = false
			a.rebuildQueueVisibleFilter()
		}
	case overlayRecent:
		// The undo snapshot is transient; the sort field, direction and day
		// window are persisted view preferences and stay as set.
		a.recentSortUndo = nil
		a.rFavoritesOnly = false
		a.rFiltered = nil
	case overlayTopPlayed:
		a.tpSortUndo = nil
		a.tpFavoritesOnly = false
		a.tpFiltered = nil
	case overlayDuplicates, overlayDuplicatesSearch:
		// Filter, query and any pending remove confirmation are transient;
		// the sort preference persists.
		a.dupRemoveArmedAt = time.Time{}
		a.dupOrder = nil
		a.dupFiltered = nil
		a.dupSortUndo = nil
		a.dupQuery = ""
		a.dupFavoritesOnly = false
		a.searchInput.SetValue("")
		a.searchInput.Blur()
	case overlayListeningStats, overlayListeningStatsSearch:
		// Drop the raw play-log snapshot and the filter; the next open
		// reloads fresh data.
		a.lsRows = nil
		a.lsTracks = nil
		a.lsQuery = ""
		a.lsStats = store.ListeningStats{}
		a.lsLoaded = false
		a.lsCursor = 0
		a.lsFavoritesOnly = false
		a.undoPlayLog = nil
		a.searchInput.SetValue("")
		a.searchInput.Blur()
	}
	// Drop any add-to-playlist target captured for the closed overlay and
	// clear its search filter.
	a.ovlTrackID = ""
	a.ovlTrackIDs = nil
	if a.activeOvl == overlayAddToPlaylistSearch || a.activeOvl == overlayAddToPlaylist {
		a.ovlPlFiltered = nil
		a.ovlPlQuery = ""
		a.searchInput.SetValue("")
		a.searchInput.Blur()
	}
	a.activeOvl = overlayNone
	a.ovlScrollRow = 0
}

func (a *App) scrollOverlay(delta int) {
	a.ovlScrollRow += delta
	if a.ovlScrollRow < 0 {
		a.ovlScrollRow = 0
	}
}

func (a *App) trackByID(id string) *library.Track {
	if pos, ok := a.trackPosByID[id]; ok && pos >= 0 && pos < len(a.tracks) {
		t := a.tracks[pos]
		return &t
	}
	for i := range a.tracks {
		if a.tracks[i].ID == id {
			t := a.tracks[i]
			return &t
		}
	}
	return nil
}

// likeTarget returns the track the like action applies to. Grouped views use
// the first track of the selected group; the recently-played overlay uses its
// selected history row; track lists use the cursor row.
func (a *App) likeTarget() *library.Track {
	if a.activeOvl == overlayNone && a.currentView == viewFullscreen {
		return a.currentTrack
	}
	if a.activeOvl == overlayQueue {
		return a.queueCursorTrack()
	}
	if a.activeOvl == overlayRecent {
		return a.recentCursorTrack()
	}
	if a.activeOvl == overlayTopPlayed {
		return a.topPlayedCursorTrack()
	}
	if a.activeOvl == overlayListeningStats || a.activeOvl == overlayListeningStatsSearch {
		return a.listeningStatsCursorTrack()
	}
	if a.activeOvl == overlayDuplicates || a.activeOvl == overlayDuplicatesSearch {
		return a.duplicatesCursorTrack()
	}
	if a.activeTab == tabLocal && a.view != libraryViewTracks && a.currentView == viewNormal {
		groups := a.activeGroups()
		if a.groupCursor >= 0 && a.groupCursor < len(groups) {
			ids := groups[a.groupCursor].IDs
			if len(ids) > 0 {
				return a.trackByID(ids[0])
			}
		}
		return nil
	}
	ctx := a.activeTrackListCtx()
	if ctx.LikeTarget != nil {
		return ctx.LikeTarget(a)
	}
	return nil
}

// infoTarget returns the track the track-info overlay describes: the track
// selected by the current view (local list cursor, playlist track cursor or
// the selected group's first track), falling back to the playing track only
// when the view has no selected track.
func (a *App) infoTarget() *library.Track {
	if a.infoOverlayTrackID != "" {
		if t := a.trackByID(a.infoOverlayTrackID); t != nil {
			return t
		}
	}
	switch a.activeOvl {
	case overlayQueue:
		return a.queueCursorTrack()
	case overlayRecent:
		return a.recentCursorTrack()
	case overlayTopPlayed:
		return a.topPlayedCursorTrack()
	case overlayListeningStats, overlayListeningStatsSearch:
		return a.listeningStatsCursorTrack()
	case overlayDuplicates, overlayDuplicatesSearch:
		return a.duplicatesCursorTrack()
	}
	if a.activeTab == tabLocal && a.view != libraryViewTracks && a.currentView == viewNormal {
		groups := a.activeGroups()
		if a.groupCursor >= 0 && a.groupCursor < len(groups) {
			if ids := groups[a.groupCursor].IDs; len(ids) > 0 {
				return a.trackByID(ids[0])
			}
		}
		return nil
	}
	ctx := a.activeTrackListCtx()
	if ctx.LikeTarget != nil {
		if t := ctx.LikeTarget(a); t != nil {
			return t
		}
	}
	return a.currentTrack
}

func (a *App) activeTrackListCtx() TrackListContext {
	if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
		return a.playlistTrackCtx()
	}
	return a.localTrackListCtx()
}

// runAction resolves a key against the given scopes and runs the action.
// Shared global actions are handled before the scope-specific handler.
func (a *App) runAction(scopes []Scope, msg tea.KeyMsg, handler func(ActionID, tea.KeyMsg) tea.Cmd) tea.Cmd {
	action, ok := registry.Resolve(scopes, msg, a)
	if !ok {
		return a.forwardToInput(msg, scopes)
	}
	if action != actionQuit {
		a.quitArmedAt = time.Time{}
	}
	if cmd, handled := a.globalAction(action, msg); handled {
		return cmd
	}
	return handler(action, msg)
}

// handleKey resolves a key through the registry, then runs the action.
func (a *App) handleKey(msg tea.KeyMsg) tea.Cmd {
	return a.runAction(a.activeScopes(), msg, a.dispatchAction)
}

// globalAction handles actions whose behaviour is identical in every scope.
func (a *App) globalAction(action ActionID, msg tea.KeyMsg) (tea.Cmd, bool) {
	switch action {
	case actionForceQuit:
		return a.cmdQuit(), true
	case actionQuit:
		return a.quitOrConfirm(), true
	case actionHelp:
		if a.activeOvl != overlayNone && a.activeOvl != overlayHelp {
			a.overlayBeforeHelp = a.activeOvl
		}
		a.activeOvl = overlayHelp
		a.ovlScrollRow = 0
		return nil, true
	case actionReload:
		if a.activeOvl == overlaySettings || a.activeOvl == overlaySettingsSearch {
			return a.settingsReloadLibrary(), true
		}
		return a.reloadLibrary(), true
	case actionPause:
		a.flushResumePosition(false)
		return a.cmdTogglePause(), true
	case actionNext:
		return a.cmdAdvance(), true
	case actionPrev:
		return a.cmdPlayPrev(), true
	case actionSeekBack:
		return a.cmdSeek(-ActiveSeekStep()), true
	case actionSeekForward:
		return a.cmdSeek(+ActiveSeekStep()), true
	case actionRestartTrack:
		if a.currentTrack == nil {
			return nil, true
		}
		if a.st != nil && a.currentTrack.ID != "" {
			_ = a.st.ClearResumePosition(a.currentTrack.ID)
		}
		a.suppressResumeFlush = true
		a.statusMsg = T("restart_status")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return a.cmdSeekAndResume(0), true
	case actionVolumeUp:
		a.adjustVolume(+ActiveVolumeStep())
		return nil, true
	case actionVolumeDown:
		a.adjustVolume(-ActiveVolumeStep())
		return nil, true
	case actionMute:
		a.toggleMute()
		return nil, true
	case actionMode:
		return a.cmdNextPlayMode(), true
	case actionChip:
		return a.cmdToggleChip(), true
	case actionLofiDown:
		return a.cmdRetroUp(), true
	case actionLofiUp:
		return a.cmdRetroDown(), true
	case actionSpeedUp:
		return a.cycleSpeed(+speedStep, time.Now()), true
	case actionSpeedDown:
		return a.cycleSpeed(-speedStep, time.Now()), true
	case actionSpeedReset:
		return a.resetSpeed(time.Now()), true
	case actionOffsetEarlier:
		a.adjustLyricsOffset(-ActiveLyricsOffsetStep())
		return nil, true
	case actionOffsetLater:
		a.adjustLyricsOffset(+ActiveLyricsOffsetStep())
		return nil, true
	case actionResetLyricsOffset:
		a.resetLyricsOffset()
		return nil, true
	case actionSleepTimer:
		a.cycleSleepTimer()
		return nil, true
	case actionSleepCancel:
		a.cancelSleepTimer()
		return nil, true
	case actionMediaPlay:
		return a.cmdTogglePause(), true
	case actionMediaStop:
		a.flushResumePosition(false)
		a.saveSession()
		a.stopPlayer()
		a.clearSleepTimer()
		a.currentTrack = nil
		a.isFavorite = false
		a.clearLyricsState()
		a.resetChipState()
		a.syncMarquees()
		return a.windowTitleCmd(), true
	case actionMediaNext:
		return a.cmdAdvance(), true
	case actionMediaPrev:
		return a.cmdPlayPrev(), true
	case actionMediaVolDown:
		a.adjustVolume(-volumeStep)
		return nil, true
	case actionMediaVolUp:
		a.adjustVolume(+volumeStep)
		return nil, true
	case actionFullscreen:
		if a.currentView == viewFullscreen {
			a.currentView = viewNormal
		} else {
			a.currentView = viewFullscreen
		}
		return nil, true
	case actionRightPanel:
		if a.showMiniPlayer() {
			if a.rightMode == rightPanelLyrics {
				a.rightMode = rightPanelPlayer
			} else {
				a.rightMode = rightPanelLyrics
			}
		}
		return nil, true
	case actionCollapse:
		a.rightCollapsed = !a.rightCollapsed
		return nil, true
	case actionSwitchTab:
		return a.switchTab(), true
	case actionQueueOpen:
		a.activeOvl = overlayQueue
		a.ovlScrollRow = 0
		if a.qQuery != "" {
			a.searchInput.SetValue(a.qQuery)
		}
		a.refreshQueueFilter()
		// Keep the previously selected queue item, clamped to the current
		// queue length, and scroll so it is visible.
		a.clampQueueCursor()
		a.keepQueueCursorVisible()
		return nil, true
	case actionReplayOpen:
		a.activeOvl = overlayRecent
		a.ovlScrollRow = 0
		// Keep the persisted day window; recompute the windowed view for the
		// current history snapshot.
		a.recomputeRecentWindow()
		if a.rQuery != "" {
			a.searchInput.SetValue(a.rQuery)
		}
		a.refreshRecentFilter()
		a.clampRecentCursor()
		a.keepRecentCursorVisible()
		return a.cmdLoadRecent(), true
	case actionTopPlayed:
		a.activeOvl = overlayTopPlayed
		a.ovlScrollRow = 0
		// Keep the persisted day window; recompute the windowed view for the
		// current statistics snapshot.
		a.recomputeTopPlayedWindow()
		if a.tpQuery != "" {
			a.searchInput.SetValue(a.tpQuery)
		}
		a.recomputeTopPlayedWindow()
		a.clampTopPlayedCursor()
		a.keepTopPlayedCursorVisible()
		return a.cmdLoadTopPlayed(), true
	case actionDuplicatesOpen:
		a.openDuplicatesOverlay()
		return nil, true
	case actionListeningStatsOpen:
		a.openListeningStatsOverlay()
		return a.cmdLoadListeningStats(), true
	case actionSettingsOpen:
		a.openSettings()
		return nil, true
	case actionTrackInfo:
		// Resolve the target against the current view/overlay before switching
		// activeOvl so overlay-scoped targets (queue/recent/top-played) are
		// still visible; layer overlays do not open info for missing entries.
		target := a.infoTarget()
		if a.activeOvl == overlayQueue || a.activeOvl == overlayRecent || a.activeOvl == overlayTopPlayed ||
			a.activeOvl == overlayListeningStatsSearch || a.activeOvl == overlayDuplicatesSearch {
			if target == nil {
				return nil, true
			}
		}
		a.activeOvl = overlayInfo
		a.ovlScrollRow = 0
		a.infoStats = store.PlayStat{}
		a.infoStatsHistory = store.PlayHistorySummary{}
		a.infoStatsPlaylists = nil
		a.infoStatsResumeMs = 0
		a.infoStatsLyricsOffsetMs = 0
		a.infoStatsTrackID = ""
		a.infoOverlayTrackID = ""
		if target != nil {
			a.infoStatsTrackID = target.ID
			a.infoOverlayTrackID = target.ID
			return a.cmdLoadTrackStats(target.ID), true
		}
		return nil, true
	case actionHelpSearch:
		if a.activeOvl == overlayHelp {
			a.enterHelpSearch()
		}
		return nil, true
	case actionSettingsSearch:
		if a.activeOvl == overlaySettings && !a.settingsEditing {
			a.enterSettingsSearch()
		}
		return nil, true
	case actionSearch:
		a.resetSearchHistoryCursor()
		if a.activeOvl == overlayQueue {
			// Queue overlay search: reuse the shared input to filter the
			// displayed queue rows without touching queue order.
			a.activeOvl = overlayQueueSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.qQuery != "":
				a.searchInput.SetValue(a.qQuery)
			case a.searchInput.Value() != "":
				// Input belongs to another list; start the queue query empty.
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeOvl == overlayRecent {
			// Recent overlay search: reuse the shared input to filter the
			// displayed history rows without touching the history itself.
			a.activeOvl = overlayRecentSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.rQuery != "":
				a.searchInput.SetValue(a.rQuery)
			case a.searchInput.Value() != "":
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeOvl == overlayTopPlayed {
			a.activeOvl = overlayTopPlayedSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.tpQuery != "":
				a.searchInput.SetValue(a.tpQuery)
			case a.searchInput.Value() != "":
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeOvl == overlayDuplicates {
			a.activeOvl = overlayDuplicatesSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.dupQuery != "":
				a.searchInput.SetValue(a.dupQuery)
			case a.searchInput.Value() != "":
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeOvl == overlayAddToPlaylist && !a.overlayCreating {
			// Add-to-playlist overlay search: reuse the shared input to
			// filter the displayed playlists without touching playlist data.
			a.activeOvl = overlayAddToPlaylistSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.ovlPlQuery != "":
				a.searchInput.SetValue(a.ovlPlQuery)
			case a.searchInput.Value() != "":
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeOvl == overlayListeningStats {
			a.activeOvl = overlayListeningStatsSearch
			a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW))
			switch {
			case a.lsQuery != "":
				a.searchInput.SetValue(a.lsQuery)
			case a.searchInput.Value() != "":
				a.searchInput.SetValue("")
			}
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		a.activeOvl = overlaySearch
		if a.activeTab == tabPlaylist && a.depth == playlistDepthList {
			// List-level search: the input reuses the active list query; typing
			// filters playlists without touching the Local or track filters.
			a.syncSearchInputWidth(a.trackListInnerW())
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
			// Playlist-scoped search: the input reuses whatever playlist query
			// is active; typing filters plTracks without touching the Local tab.
			a.syncSearchInputWidth(a.trackListInnerW())
			cmd := a.searchInput.Focus()
			a.searchInput.CursorEnd()
			return cmd, true
		}
		// Opening search from a grouped or drilled view switches to the flat
		// track list immediately so the search input and footer are visible
		// before the first character is typed. The previous view/drilldown is
		// remembered and restored when the search is cancelled or cleared.
		hadDrilldown := a.drilldown != nil
		a.syncSearchLibraryView(true)
		if hadDrilldown {
			a.applyFilter()
			a.syncRowMarquee()
		}
		cmd := a.searchInput.Focus()
		a.searchInput.CursorEnd()
		return cmd, true
	case actionRate:
		return a.handleRateAction(), true
	case actionLike:
		if a.activeOvl == overlayNone && a.currentView == viewNormal && a.activeTab == tabPlaylist && a.depth == playlistDepthList {
			pl := a.currentPlaylist()
			if pl.ID == "" {
				return nil, true
			}
			return a.cmdToggleFavoritePlaylist(pl.ID), true
		}
		if a.activeOvl == overlayNone && a.activeTab == tabLocal && a.view != libraryViewTracks && a.currentView == viewNormal {
			groups := a.activeGroups()
			if a.groupCursor < 0 || a.groupCursor >= len(groups) {
				return nil, true
			}
			g := groups[a.groupCursor]
			ids := make([]string, 0, len(g.IDs))
			for _, id := range g.IDs {
				if a.findTrackByID(id) != nil {
					ids = append(ids, id)
				}
			}
			if len(ids) == 0 {
				return nil, true
			}
			return a.toggleFavoriteGroup(ids, a.groupTitle(g)), true
		}
		if a.activeOvl == overlayListeningStats || a.activeOvl == overlayListeningStatsSearch {
			if grp, ok := a.listeningStatsCursorGroup(); ok {
				return a.listeningStatsGroupLike(grp), true
			}
		}
		if a.activeOvl == overlayDuplicates || a.activeOvl == overlayDuplicatesSearch {
			return a.duplicatesGroupLike(), true
		}
		if target := a.likeTarget(); target != nil {
			return a.cmdToggleFavorite(*target), true
		}
		return nil, true
	case actionCopyPath:
		return a.copyPath(), true
	case actionViewTracks:
		return a.setLibraryView(libraryViewTracks), true
	case actionViewAlbums:
		return a.setLibraryView(libraryViewAlbums), true
	case actionViewArtists:
		return a.setLibraryView(libraryViewArtists), true
	case actionViewGenres:
		return a.setLibraryView(libraryViewGenres), true
	case actionCycleAddedWin:
		if a.activeTab == tabLocal {
			a.cycleAddedWindow()
		}
		return nil, true
	}
	return nil, false
}

func (a *App) setLibraryView(v libraryView) tea.Cmd {
	if a.activeTab != tabLocal || a.currentView != viewNormal {
		return nil
	}
	if strings.TrimSpace(a.searchInput.Value()) != "" {
		a.statusMsg = T("clear_search_first")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil
	}
	if a.drilldown != nil {
		a.drilldown = nil
		a.searchDrilldown = nil
		a.applyFilter()
		// Leaving a drilldown may not change a.view (it is already
		// libraryViewTracks), so refresh the selected-row marquee here
		// instead of relying on the view-change path below.
		a.syncRowMarquee()
	}
	a.searchDrilldown = nil
	if a.view == v {
		return nil
	}
	a.view = v
	a.prevView = libraryViewTracks
	a.groupCursor = 0
	a.rebuildGroups()
	a.persistLocalView()
	a.syncRowMarquee()
	return nil
}

func (a *App) switchTab() tea.Cmd {
	prev := a.activeTab
	a.activeTab = (a.activeTab + 1) % tabCount
	if prev == tabPlaylist && a.activeTab != tabPlaylist {
		// Leaving the Playlist tab drops the playlist-scoped filters and hands
		// the shared input back to the Local tab's saved query.
		a.clearPlaylistSearch(false)
		a.clearPlaylistListSearch()
		a.activeOvl = overlayNone
		a.searchInput.SetValue(a.savedLocalQuery)
		a.savedLocalQuery = ""
	}
	switch a.activeTab {
	case tabLocal:
		a.restoreLocalFilter()
	case tabPlaylist:
		// Stash the Local query so the shared input can hold the playlist's
		// own query while the Playlist tab is visible.  The Local input is
		// never edited while on this tab, so savedLocalQuery is already the
		// right thing to restore and the shared input starts empty.
		if prev == tabLocal {
			a.savedLocalQuery = a.searchInput.Value()
		}
		a.searchInput.SetValue(a.plListQuery)
		a.searchInput.Blur()
		if len(a.playlists) == 0 {
			return a.cmdLoadPlaylists()
		}
		a.syncPlaylistRowMarquee()
		if a.depth == playlistDepthTracks {
			a.anchorPlaylistTrackCursor()
			a.syncPlaylistTrackMarquee()
			if pl := a.currentPlaylist(); pl.ID != "" {
				return a.cmdLoadPlaylistTracks(pl.ID)
			}
		}
		return a.cmdLoadPlaylists()
	}
	return nil
}

// dispatchAction routes a resolved action to the scope-specific handler.
func (a *App) dispatchAction(action ActionID, msg tea.KeyMsg) tea.Cmd {
	scopes := a.activeScopes()
	top := scopes[0]
	switch {
	case isInputScope(top):
		if a.activeOvl == overlaySettingsSearch {
			return a.handleSettingsSearchAction(action, msg)
		}
		return a.handleInputAction(action, msg, top)
	case top == scopeConfirm:
		return a.handleDeletePlaylistAction(action, msg)
	case top == scopeOverlayQueue:
		return a.handleQueueAction(action, msg)
	case top == scopeOverlayRecent:
		return a.handleRecentAction(action, msg)
	case top == scopeOverlayTopPlayed:
		return a.handleTopPlayedAction(action, msg)
	case top == scopeOverlayDuplicates:
		return a.handleDuplicatesAction(action, msg)
	case top == scopeOverlayListeningStats:
		return a.handleListeningStatsAction(action, msg)
	case top == scopeOverlayHelp, top == scopeOverlayInfo:
		return a.handleOverlayScrollAction(action, msg)
	case top == scopeOverlayAddList, top == scopeOverlayAddCreate:
		return a.handleAddToPlaylistAction(action, msg, top)
	case top == scopeOverlaySettingsBrowse, top == scopeOverlaySettingsEdit:
		return a.handleSettingsAction(action, msg, top)
	case top == scopeFullscreen:
		return a.handleFullscreenAction(action, msg)
	case top == scopeGroup:
		return a.handleGroupAction(action, msg)
	case top == scopePlaylistList:
		return a.handlePlaylistListAction(action, msg)
	default:
		return a.handleSharedTrackListAction(a.activeTrackListCtx(), action, msg)
	}
}

// forwardToInput sends unbound keys to the active text input. Input scopes are
// modal: only their own bindings are resolved before this point.
func (a *App) forwardToInput(msg tea.KeyMsg, scopes []Scope) tea.Cmd {
	if len(scopes) == 0 || !isInputScope(scopes[0]) {
		return nil
	}
	var cmd tea.Cmd
	switch scopes[0] {
	case scopeInputSearch:
		// Keep the input width in sync with the panel before feeding keys so
		// bubbles can scroll long queries horizontally with the cursor visible.
		a.syncSearchInputWidth(a.trackListInnerW())
		a.searchInput, cmd = a.searchInput.Update(msg)
		a.applySearchInputValue()
	case scopeInputAddTracks:
		// Only reset the cursor when the query actually changed: arrow keys
		// and other navigation-only updates must keep the selected row.
		a.syncAddInputWidth(a.trackListInnerW())
		before := a.addInput.Value()
		a.addInput, cmd = a.addInput.Update(msg)
		if a.addInput.Value() != before {
			a.addCursor = 0
		}
		a.applyAddFilter()
	case scopeInputName, scopeOverlayAddCreate:
		a.syncNameInputWidth(a.trackListInnerW())
		a.nameInput, cmd = a.nameInput.Update(msg)
	case scopeOverlaySettingsEdit:
		switch a.settingsActive {
		case settingsFieldMusicDir:
			a.musicDirInput, cmd = a.musicDirInput.Update(msg)
		case settingsFieldChipOpts:
			a.settingsInput, cmd = a.settingsInput.Update(msg)
		}
	}
	return cmd
}

// applySearchInputValue re-evaluates the active search scope after the
// shared search input text changed (typing or a history recall).
func (a *App) applySearchInputValue() {
	if a.activeOvl == overlayHelpSearch {
		a.helpQuery = strings.TrimSpace(a.searchInput.Value())
		a.ovlScrollRow = 0
		return
	}
	if a.activeOvl == overlaySettingsSearch {
		a.settingsQuery = strings.TrimSpace(a.searchInput.Value())
		a.settingsSyncActiveToFilter()
		return
	}
	if a.ovlAddSearchScope() {
		// Add-to-playlist overlay search: filter displayed playlists only.
		a.applyOvlPlaylistFilter()
		return
	}
	if a.queueSearchScope() {
		// Queue overlay search: filter displayed queue rows only.
		a.applyQueueFilter()
		a.keepQueueCursorVisible()
		return
	}
	if a.recentSearchScope() {
		// Recent overlay search: filter displayed history rows only.
		a.applyRecentFilter()
		a.keepRecentCursorVisible()
		return
	}
	if a.topPlayedSearchScope() {
		a.applyTopPlayedFilter()
		a.keepTopPlayedCursorVisible()
		return
	}
	if a.duplicatesSearchScope() {
		a.applyDuplicatesFilter()
		a.keepDuplicatesCursorVisible()
		return
	}
	if a.listeningStatsSearchScope() {
		a.applyListeningStatsFilter()
		a.keepListeningStatsCursorVisible()
		return
	}
	if a.playlistSearchScope() {
		// Playlist-scoped search: filter plTracks only.
		a.applyPlaylistFilter()
		a.syncPlaylistTrackMarquee()
		return
	}
	if a.playlistListSearchScope() {
		// Playlist list-scoped search: filter playlists only.
		a.applyPlaylistListFilter()
		a.syncPlaylistRowMarquee()
		return
	}
	// Only switch to the flat search view while a query is present; an
	// emptied query keeps the search input open (the previous view is
	// restored only when the search is cancelled or the filter is cleared).
	if strings.TrimSpace(a.searchInput.Value()) != "" {
		a.syncSearchLibraryView(true)
	}
	a.applyFilter()
	a.syncRowMarquee()
}

// reloadLibrary starts an incremental scan of the current music directory.
func (a *App) reloadLibrary() tea.Cmd {
	if a.st == nil || a.musicDir == "" {
		return nil
	}
	if a.loading {
		// A scan is already running: do not cancel or queue another one, but
		// re-show the scanning feedback so the key press is acknowledged.
		a.statusMsg = T("reloading_library")
		a.statusMsgExpiry = time.Time{}
		return nil
	}
	a.loading = true
	a.statusMsg = T("reloading_library")
	a.statusMsgExpiry = time.Time{}
	a.libScanFromReload = true
	return a.cmdSyncLibrary()
}

// settingsReloadLibrary saves the current dir value and triggers a library scan.
func (a *App) settingsReloadLibrary() tea.Cmd {
	a.settingsEditing = false
	a.musicDirInput.Blur()
	a.settingsInput.Blur()

	// Save the field currently being edited before reloading.  For p2chip
	// options that is simply the trimmed input; for the music directory the
	// candidate is validated first so a failed stat leaves the in-memory
	// directory in sync with the saved one.  An empty directory input keeps
	// the current directory instead of treating the placeholder as a path.
	if a.settingsActive == settingsFieldChipOpts {
		a.saveChipOptions(strings.TrimSpace(a.settingsInput.Value()))
	}
	candidate := strings.TrimSpace(a.musicDirInput.Value())
	if candidate == "" {
		candidate = a.musicDir
	}
	if info, err := os.Stat(candidate); err != nil || !info.IsDir() {
		a.statusMsg = fmt.Sprintf(T("dir_not_found"), candidate)
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		// The browse view renders the input values; restore the effective
		// values so the rejected path is not left on screen.
		a.musicDirInput.SetValue(a.musicDir)
		a.settingsInput.SetValue(a.chip8Options)
		return nil
	}
	a.musicDir = candidate
	if a.st != nil {
		a.saveSetting(store.KeyMusicDir, a.musicDir)
	}
	// Normalise both text inputs to the effective values so the browse view
	// (which renders the input values) cannot show raw whitespace input.
	a.musicDirInput.SetValue(a.musicDir)
	a.settingsInput.SetValue(a.chip8Options)
	// The settings overlay stays open while the incremental scan runs.
	return a.reloadLibrary()
}
