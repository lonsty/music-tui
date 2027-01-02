package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// ActionID is a stable action name. Specs reference ActionIDs; physical keys
// live only in the registry.
type ActionID string

// Scope identifies one context layer. activeScopes returns them in priority
// order; the first scope that binds a key consumes it.
type Scope string

// KeyGroup is the fixed display order used by every hint layer.
type KeyGroup int

const (
	groupExit KeyGroup = iota
	groupPrimary
	groupNav
	groupPlayback
	groupObject
	groupView
	groupSystem
)

const (
	scopeGlobal                Scope = "global"
	scopeTracklist             Scope = "tracklist"
	scopeGroup                 Scope = "group"
	scopeLocalTracks           Scope = "local.tracks"
	scopeLocalGroups           Scope = "local.groups"
	scopePlaylistList          Scope = "playlist.list"
	scopePlaylistTracks        Scope = "playlist.tracks"
	scopeFullscreen            Scope = "fullscreen"
	scopeConfirm               Scope = "confirm"
	scopeOverlayHelp           Scope = "overlay.help"
	scopeOverlayInfo           Scope = "overlay.info"
	scopeOverlayQueue          Scope = "overlay.queue"
	scopeOverlayRecent         Scope = "overlay.recent"
	scopeOverlayTopPlayed      Scope = "overlay.top_played"
	scopeOverlayDuplicates     Scope = "overlay.duplicates"
	scopeOverlayListeningStats Scope = "overlay.listening_stats"
	scopeOverlayAddList        Scope = "overlay.add.list"
	scopeOverlayAddCreate      Scope = "overlay.add.create"
	scopeOverlaySettingsBrowse Scope = "overlay.settings.browse"
	scopeOverlaySettingsEdit   Scope = "overlay.settings.edit"
	scopeInputSearch           Scope = "input.search"
	scopeInputAddTracks        Scope = "input.addtracks"
	scopeInputName             Scope = "input.name"
)

// Action IDs. Grouped by KeyGroup for readability only; the registry order
// determines nothing except stable sorting when all else ties.
const (
	actionCancel              ActionID = "overlay.cancel"
	actionQuit                ActionID = "global.quit"
	actionForceQuit           ActionID = "global.force_quit"
	actionPlay                ActionID = "playback.play"
	actionPause               ActionID = "playback.pause"
	actionOpenPlaylist        ActionID = "playlist.open"
	actionPlaylistPlay        ActionID = "playlist.play"
	actionPlaylistShufflePlay ActionID = "playlist.shuffle_play"
	actionQueueGroupAppend    ActionID = "library.queue_group_append"
	actionQueueGroupNext      ActionID = "library.queue_group_play_next"
	actionPlayGroup           ActionID = "library.play_group"
	actionShufflePlayGroup    ActionID = "library.shuffle_play_group"
	actionShufflePlay         ActionID = "library.shuffle_play"
	actionSeekLine            ActionID = "lyrics.seek_line"
	actionConfirm             ActionID = "overlay.confirm"
	actionDeleteConfirm       ActionID = "playlist.delete_confirm"
	actionCreateAndAdd        ActionID = "playlist.create_add"
	actionCommitName          ActionID = "playlist.commit_name"
	actionAddTracksToggle     ActionID = "playlist.add_tracks_toggle"
	actionAddTracksToggleAll  ActionID = "playlist.add_tracks_toggle_all"
	actionSearchPlay          ActionID = "library.search_play"
	actionSearchPlayAll       ActionID = "library.search_play_all"
	actionSearchCancel        ActionID = "library.search_cancel"
	actionSearchHistPrev      ActionID = "library.search_history_prev"
	actionSearchHistNext      ActionID = "library.search_history_next"
	actionSearchHistDelete    ActionID = "library.search_history_delete"
	actionSettingsEdit        ActionID = "settings.edit"
	actionSettingsCommit      ActionID = "settings.commit"
	actionSettingsCancel      ActionID = "settings.cancel"
	actionSettingsClose       ActionID = "settings.close"
	actionSettingsSearch      ActionID = "settings.search"
	actionSettingsScrollUp    ActionID = "overlay.scroll_up"
	actionSettingsScrollDown  ActionID = "overlay.scroll_down"
	actionOverlayScroll       ActionID = "overlay.scroll"
	actionHelpClose           ActionID = "overlay.help_close"
	actionHelpSearch          ActionID = "overlay.help_search"
	actionInfoClose           ActionID = "overlay.info_close"

	actionNavDown     ActionID = "nav.down"
	actionNavUp       ActionID = "nav.up"
	actionNavTop      ActionID = "nav.top"
	actionNavBottom   ActionID = "nav.bottom"
	actionNavPageDown ActionID = "nav.page_down"
	actionNavPageUp   ActionID = "nav.page_up"
	actionJumpPlaying ActionID = "nav.jump_playing"
	actionBrowseUp    ActionID = "lyrics.browse_up"
	actionBrowseDown  ActionID = "lyrics.browse_down"

	actionNext              ActionID = "playback.next"
	actionPrev              ActionID = "playback.prev"
	actionSeekBack          ActionID = "playback.seek_back"
	actionSeekForward       ActionID = "playback.seek_forward"
	actionRestartTrack      ActionID = "playback.restart"
	actionVolumeUp          ActionID = "playback.volume_up"
	actionVolumeDown        ActionID = "playback.volume_down"
	actionMute              ActionID = "playback.mute"
	actionMode              ActionID = "playback.mode"
	actionChip              ActionID = "playback.chip"
	actionLofiDown          ActionID = "playback.lofi_down"
	actionLofiUp            ActionID = "playback.lofi_up"
	actionSpeedDown         ActionID = "playback.speed_down"
	actionSpeedUp           ActionID = "playback.speed_up"
	actionSpeedReset        ActionID = "playback.speed_reset"
	actionOffsetEarlier     ActionID = "lyrics.offset_earlier"
	actionOffsetLater       ActionID = "lyrics.offset_later"
	actionResetLyricsOffset ActionID = "lyrics.reset_offset"
	actionSleepTimer        ActionID = "playback.sleep_timer"
	actionSleepCancel       ActionID = "playback.sleep_cancel"
	actionMediaPlay         ActionID = "global.media_play"
	actionMediaStop         ActionID = "global.media_stop"
	actionMediaNext         ActionID = "global.media_next"
	actionMediaPrev         ActionID = "global.media_prev"
	actionMediaVolDown      ActionID = "global.media_vol_down"
	actionMediaVolUp        ActionID = "global.media_vol_up"

	actionSearch                      ActionID = "library.search"
	actionClearFilter                 ActionID = "library.clear_filter"
	actionAddToPlaylist               ActionID = "library.add_to_playlist"
	actionAddGroupToPlaylist          ActionID = "library.add_group_to_playlist"
	actionGroupExportM3U              ActionID = "library.export_group_m3u"
	actionExportM3U                   ActionID = "library.export_m3u"
	actionGroupExportAllM3U           ActionID = "library.export_all_groups_m3u"
	actionTrackInfo                   ActionID = "library.track_info"
	actionLike                        ActionID = "library.like"
	actionRate                        ActionID = "library.rate"
	actionCopyPath                    ActionID = "library.copy_path"
	actionCopyPlaylistName            ActionID = "playlist.copy_name"
	actionFavoritesOnly               ActionID = "library.only_favorites"
	actionPruneMissing                ActionID = "library.prune_missing"
	actionQueueAppend                 ActionID = "queue.append"
	actionQueueAppendVisible          ActionID = "queue.append_visible"
	actionQueueInsert                 ActionID = "queue.insert_next"
	actionQueueRemove                 ActionID = "queue.remove"
	actionQueueClear                  ActionID = "queue.clear"
	actionQueueUndoClear              ActionID = "queue.undo_clear"
	actionQueuePlaylistAppend         ActionID = "queue.playlist_append"
	actionQueuePlaylistNext           ActionID = "queue.playlist_play_next"
	actionQueueSavePlaylist           ActionID = "queue.save_playlist"
	actionQueueShuffle                ActionID = "queue.shuffle"
	actionQueueSort                   ActionID = "queue.sort"
	actionQueueSortDesc               ActionID = "queue.sort_desc"
	actionQueueDedupe                 ActionID = "queue.dedupe"
	actionQueueReverse                ActionID = "queue.reverse"
	actionQueuePrune                  ActionID = "queue.prune"
	actionQueueMissingLast            ActionID = "queue.missing_last"
	actionQueueSkip                   ActionID = "queue.skip"
	actionQueueUnskip                 ActionID = "queue.unskip"
	actionQueuePlayKeep               ActionID = "queue.play_keep"
	actionQueueDropPlayed             ActionID = "queue.drop_played"
	actionQueueClearSkipped           ActionID = "queue.clear_skipped"
	actionQueueRemoveSkipped          ActionID = "queue.remove_skipped"
	actionQueueToggleHideSkipped      ActionID = "queue.toggle_hide_skipped"
	actionQueueMoveDown               ActionID = "queue.move_down"
	actionQueueMoveUp                 ActionID = "queue.move_up"
	actionQueueMoveTop                ActionID = "queue.move_top"
	actionQueueMoveBottom             ActionID = "queue.move_bottom"
	actionQueuePlaySel                ActionID = "queue.play_selected"
	actionQueueClose                  ActionID = "queue.close"
	actionQueueExport                 ActionID = "queue.export_m3u"
	actionReplayOpen                  ActionID = "replay.open"
	actionReplayClose                 ActionID = "replay.close"
	actionReplayPlaySel               ActionID = "replay.play_selected"
	actionReplayClear                 ActionID = "replay.clear"
	actionReplayRemove                ActionID = "replay.remove"
	actionReplayUndo                  ActionID = "replay.undo"
	actionReplaySort                  ActionID = "replay.sort"
	actionReplaySortDesc              ActionID = "replay.sort_desc"
	actionReplayExport                ActionID = "replay.export_m3u"
	actionReplayCycleWindow           ActionID = "replay.cycle_window"
	actionReplaySavePlaylist          ActionID = "replay.save_playlist"
	actionTopPlayedClose              ActionID = "top_played.close"
	actionTopPlayedPlaySel            ActionID = "top_played.play_selected"
	actionTopPlayedRemove             ActionID = "top_played.remove"
	actionTopPlayedClear              ActionID = "top_played.clear"
	actionTopPlayedUndoClear          ActionID = "top_played.undo_clear"
	actionTopPlayedSort               ActionID = "top_played.sort"
	actionTopPlayedSortDesc           ActionID = "top_played.sort_desc"
	actionTopPlayedExport             ActionID = "top_played.export_m3u"
	actionTopPlayedCycleWindow        ActionID = "top_played.cycle_window"
	actionTopPlayedSavePlaylist       ActionID = "top_played.save_playlist"
	actionDuplicatesClose             ActionID = "duplicates.close"
	actionDuplicatesPlaySel           ActionID = "duplicates.play_selected"
	actionDuplicatesQueueAppend       ActionID = "duplicates.queue_append"
	actionDuplicatesQueueInsert       ActionID = "duplicates.queue_insert_next"
	actionDuplicatesExportM3U         ActionID = "duplicates.export_m3u"
	actionDuplicatesExportAllM3U      ActionID = "duplicates.export_all_m3u"
	actionDuplicatesUndoSort          ActionID = "duplicates.undo_sort"
	actionDuplicatesSort              ActionID = "duplicates.sort"
	actionDuplicatesSortDesc          ActionID = "duplicates.sort_desc"
	actionDuplicatesSavePlaylist      ActionID = "duplicates.save_playlist"
	actionDuplicatesRemoveDuplicates  ActionID = "duplicates.remove_duplicates"
	actionListeningStatsClose         ActionID = "listening_stats.close"
	actionListeningStatsPlaySel       ActionID = "listening_stats.play_selected"
	actionListeningStatsQAppend       ActionID = "listening_stats.queue_append"
	actionListeningStatsQInsert       ActionID = "listening_stats.queue_insert_next"
	actionListeningStatsExport        ActionID = "listening_stats.export_m3u"
	actionListeningStatsExportArtists ActionID = "listening_stats.export_artists_m3u"
	actionListeningStatsCycleWindow   ActionID = "listening_stats.cycle_window"
	actionListeningStatsClearPlayLog  ActionID = "listening_stats.clear_playlog"
	actionListeningStatsUndoClear     ActionID = "listening_stats.undo_clear"
	actionListeningStatsRemovePlayLog ActionID = "listening_stats.remove_playlog"
	actionListeningStatsSavePlaylist  ActionID = "listening_stats.save_playlist"
	actionTopPlayed                   ActionID = "library.top_played"
	actionDuplicatesOpen              ActionID = "library.duplicate_report"
	actionListeningStatsOpen          ActionID = "library.listening_stats"
	actionPlaylistNew                 ActionID = "playlist.new"
	actionPlaylistRename              ActionID = "playlist.rename"
	actionPlaylistDelete              ActionID = "playlist.delete"
	actionPlaylistRemoveMissing       ActionID = "playlist.remove_missing"
	actionPlaylistAddTrack            ActionID = "playlist.add_track"
	actionPlaylistRemove              ActionID = "playlist.remove_track"
	actionPlaylistClearTracks         ActionID = "playlist.clear_tracks"
	actionPlaylistRemoveBelow         ActionID = "playlist.remove_below"
	actionPlaylistUndo                ActionID = "playlist.undo"
	actionPlaylistUndoDelete          ActionID = "playlist.undo_delete"
	actionPlaylistMoveDown            ActionID = "playlist.move_down"
	actionPlaylistMoveUp              ActionID = "playlist.move_up"
	actionPlaylistMoveTop             ActionID = "playlist.move_top"
	actionPlaylistMoveBottom          ActionID = "playlist.move_bottom"
	actionPlaylistShuffle             ActionID = "playlist.shuffle"
	actionPlaylistSort                ActionID = "playlist.sort"
	actionPlaylistSortDesc            ActionID = "playlist.sort_desc"
	actionPlaylistDedupe              ActionID = "playlist.dedupe"
	actionPlaylistReverse             ActionID = "playlist.reverse"
	actionPlaylistListMoveDown        ActionID = "playlist.list_move_down"
	actionPlaylistListMoveUp          ActionID = "playlist.list_move_up"
	actionPlaylistListMoveTop         ActionID = "playlist.list_move_top"
	actionPlaylistListMoveBottom      ActionID = "playlist.list_move_bottom"
	actionPlaylistListReverse         ActionID = "playlist.list_reverse"
	actionPlaylistListSort            ActionID = "playlist.list_sort"
	actionPlaylistListSortDesc        ActionID = "playlist.list_sort_desc"
	actionPlaylistListFilterMissing   ActionID = "playlist.list_filter_missing"
	actionPlaylistListDedupeAll       ActionID = "playlist.list_dedupe_all"
	actionPlaylistDuplicate           ActionID = "playlist.duplicate"
	actionPlaylistExport              ActionID = "playlist.export_m3u"
	actionPlaylistExportFiltered      ActionID = "playlist.export_filtered"
	actionPlaylistImport              ActionID = "playlist.import_m3u"
	actionPlaylistBack                ActionID = "playlist.back"

	actionCycleSort     ActionID = "library.cycle_sort"
	actionCycleSortDesc ActionID = "library.sort_desc"
	actionViewTracks    ActionID = "library.view_tracks"
	actionViewAlbums    ActionID = "library.view_albums"
	actionViewArtists   ActionID = "library.view_artists"
	actionViewGenres    ActionID = "library.view_genres"
	actionCycleAddedWin ActionID = "library.cycle_added_window"
	actionDrillDown     ActionID = "library.drill_down"
	actionGroupBack     ActionID = "library.back"
	actionQueueOpen     ActionID = "queue.open"
	actionFullscreen    ActionID = "playback.fullscreen"
	actionRightPanel    ActionID = "playback.right_panel"
	actionCollapse      ActionID = "playback.collapse_panel"
	actionSwitchTab     ActionID = "global.switch_tab"
	actionSettingsOpen  ActionID = "settings.open"
	actionHelp          ActionID = "global.help"
	actionReload        ActionID = "global.reload"
)

// Binding is one registry row. Keys are the physical key strings understood by
// bubbles/key. DisplayKey/ShortKey are render labels, not bindings.
type Binding struct {
	Action     ActionID
	Keys       []string
	DisplayKey string
	ShortKey   string
	LabelKey   string
	DescKey    string
	Group      KeyGroup
	ShortRank  int
	Scopes     []Scope
	Enabled    func(*App) bool
}

func b(action ActionID, keys []string, display, short, label, desc string, group KeyGroup, rank int, scopes []Scope, enabled ...func(*App) bool) Binding {
	var enabledFn func(*App) bool
	if len(enabled) > 0 {
		enabledFn = enabled[0]
	}
	return Binding{
		Action: action, Keys: keys, DisplayKey: display, ShortKey: short,
		LabelKey: label, DescKey: desc, Group: group, ShortRank: rank,
		Scopes: scopes, Enabled: enabledFn,
	}
}

func allScopes(s ...Scope) []Scope { return s }

// keyBindings is the single source of truth for physical keys.
var keyBindings = []Binding{
	// ── Exit / cancel ────────────────────────────────────────────────────────
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayAddList), func(a *App) bool { return a.ovlPlQuery != "" }),
	b(actionCancel, []string{"esc"}, "Esc", "Esc", "overlay_cancel", "action_cancel", groupExit, 100,
		allScopes(scopeOverlayHelp, scopeOverlayInfo, scopeOverlayAddList, scopeConfirm, scopeGlobal)),
	b(actionCancel, []string{"?"}, "?", "?", "action_close", "action_close", groupExit, 97,
		allScopes(scopeOverlayHelp)),
	b(actionCancel, []string{"i"}, "i", "i", "action_close", "action_close", groupExit, 97,
		allScopes(scopeOverlayInfo)),
	b(actionQuit, []string{"q"}, "q", "q", "hint_quit", "action_quit", groupExit, 95,
		allScopes(scopeGlobal)),
	b(actionForceQuit, []string{"ctrl+c"}, "Ctrl+C", "Ctrl+C", "hint_quit", "action_force_quit", groupExit, 99,
		allScopes(scopeGlobal)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeLocalTracks), func(a *App) bool { return a.searchFilterVisible() }),
	// In playlist.tracks Esc clears an active search filter first and falls
	// back to leaving the playlist when no filter is applied.  The conditional
	// clear binding is listed before the unconditional back fallback so
	// resolution picks the filter clear while a query is visible.
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 97,
		allScopes(scopePlaylistTracks), func(a *App) bool { return a.searchFilterVisible() }),
	// At the playlist list level Esc clears an active list filter before
	// falling back to the global cancel binding.
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 97,
		allScopes(scopePlaylistList), func(a *App) bool { return a.searchFilterVisible() }),
	b(actionPlaylistBack, []string{"esc"}, "Esc", "Esc", "hint_back", "action_playlist_back", groupExit, 98,
		allScopes(scopePlaylistTracks)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeLocalGroups, scopeGroup), func(a *App) bool { return a.searchFilterVisible() }),
	b(actionGroupBack, []string{"esc"}, "Esc", "Esc", "hint_back", "action_back", groupExit, 98,
		allScopes(scopeGroup)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayQueue), func(a *App) bool { return a.queueFilterVisible() }),
	b(actionQueueClose, []string{"esc"}, "Esc", "Esc", "queue_close", "action_close", groupExit, 98,
		allScopes(scopeOverlayQueue)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayRecent), func(a *App) bool { return a.recentFilterVisible() }),
	b(actionReplayClose, []string{"esc"}, "Esc", "Esc", "queue_close", "action_close", groupExit, 98,
		allScopes(scopeOverlayRecent)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayTopPlayed), func(a *App) bool { return a.topPlayedFilterVisible() }),
	b(actionTopPlayedClose, []string{"esc"}, "Esc", "Esc", "queue_close", "action_close", groupExit, 98,
		allScopes(scopeOverlayTopPlayed)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayDuplicates), func(a *App) bool { return a.duplicatesFilterVisible() }),
	b(actionDuplicatesClose, []string{"esc"}, "Esc", "Esc", "queue_close", "action_close", groupExit, 98,
		allScopes(scopeOverlayDuplicates)),
	b(actionClearFilter, []string{"esc"}, "Esc", "Esc", "hint_clear", "action_clear_filter", groupExit, 99,
		allScopes(scopeOverlayListeningStats), func(a *App) bool { return a.listeningStatsFilterVisible() }),
	b(actionListeningStatsClose, []string{"esc"}, "Esc", "Esc", "queue_close", "action_close", groupExit, 98,
		allScopes(scopeOverlayListeningStats)),
	b(actionSettingsSearch, []string{"/"}, "/", "/", "hint_search", "action_settings_search", groupObject, 36,
		allScopes(scopeOverlaySettingsBrowse)),
	b(actionSettingsClose, []string{"esc"}, "Esc", "Esc", "settings_cancel", "action_close", groupExit, 98,
		allScopes(scopeOverlaySettingsBrowse)),
	b(actionSettingsCancel, []string{"esc"}, "Esc", "Esc", "settings_cancel", "action_cancel", groupExit, 98,
		allScopes(scopeOverlaySettingsEdit)),
	b(actionSearchCancel, []string{"esc"}, "Esc", "Esc", "overlay_cancel", "action_cancel", groupExit, 98,
		allScopes(scopeInputSearch)),
	b(actionCancel, []string{"esc"}, "Esc", "Esc", "overlay_cancel", "action_cancel", groupExit, 98,
		allScopes(scopeOverlayAddCreate, scopeInputName, scopeInputAddTracks)),
	b(actionFullscreen, []string{"esc", "f"}, "Esc / f", "Esc", "hint_back", "action_fullscreen", groupExit, 96,
		allScopes(scopeFullscreen)),

	// ── Primary ─────────────────────────────────────────────────────────────
	b(actionPlay, []string{"enter"}, "Enter", "Enter", "hint_play", "action_play", groupPrimary, 90,
		allScopes(scopeLocalTracks, scopePlaylistTracks)),
	b(actionPause, []string{" "}, "Space", "Space", "hint_pause", "action_pause_resume", groupPrimary, 90,
		allScopes(scopeGlobal)),
	b(actionOpenPlaylist, []string{"enter"}, "Enter", "Enter", "hint_enter_playlist", "action_open_playlist", groupPrimary, 90,
		allScopes(scopePlaylistList)),
	b(actionPlaylistPlay, []string{"P"}, "P", "P", "hint_play", "action_play_playlist", groupPrimary, 89,
		allScopes(scopePlaylistList)),
	b(actionPlaylistShufflePlay, []string{"S"}, "S", "S", "hint_shuffle_play", "action_shuffle_play_playlist", groupPrimary, 88,
		allScopes(scopePlaylistList)),
	b(actionDrillDown, []string{"enter"}, "Enter", "Enter", "hint_open_group", "action_open_group", groupPrimary, 90,
		allScopes(scopeGroup)),
	b(actionPlayGroup, []string{"P"}, "P", "P", "hint_play", "action_play_group", groupPrimary, 89,
		allScopes(scopeGroup)),
	b(actionShufflePlayGroup, []string{"S"}, "S", "S", "hint_shuffle_play", "action_shuffle_play_group", groupPrimary, 88,
		allScopes(scopeGroup)),
	b(actionShufflePlay, []string{"S"}, "S", "S", "hint_shuffle_play", "action_shuffle_play_library", groupPrimary, 88,
		allScopes(scopeLocalTracks)),
	b(actionAddGroupToPlaylist, []string{"a"}, "a", "a", "action_add_group_to_playlist", "action_add_group_to_playlist", groupObject, 53,
		allScopes(scopeGroup)),
	b(actionGroupExportM3U, []string{"w"}, "w", "w", "hint_playlist_export", "action_group_export_m3u", groupObject, 40,
		allScopes(scopeGroup)),
	b(actionGroupExportAllM3U, []string{"W"}, "W", "W", "hint_playlist_export_all", "action_group_export_all_m3u", groupObject, 39,
		allScopes(scopeGroup)),
	b(actionQueueGroupAppend, []string{"I"}, "I", "I", "hint_queue", "action_queue_group_append", groupObject, 43,
		allScopes(scopeGroup)),
	b(actionQueueGroupNext, []string{"H"}, "H", "H", "hint_queue", "action_queue_group_play_next", groupObject, 42,
		allScopes(scopeGroup)),
	b(actionSeekLine, []string{"enter"}, "Enter", "Enter", "hint_seek_line", "action_seek_line", groupPrimary, 90,
		allScopes(scopeFullscreen)),
	b(actionConfirm, []string{"enter"}, "Enter", "Enter", "overlay_confirm", "action_confirm", groupPrimary, 90,
		allScopes(scopeOverlayAddList)),
	b(actionDeleteConfirm, []string{"enter"}, "Enter", "Enter", "overlay_confirm", "action_delete_playlist", groupPrimary, 90,
		allScopes(scopeConfirm)),
	b(actionCreateAndAdd, []string{"enter"}, "Enter", "Enter", "settings_save", "action_create_add", groupPrimary, 90,
		allScopes(scopeOverlayAddCreate)),
	b(actionCommitName, []string{"enter"}, "Enter", "Enter", "settings_save", "action_save", groupPrimary, 90,
		allScopes(scopeInputName)),
	b(actionAddTracksToggle, []string{"enter"}, "Enter", "Enter", "hint_add_remove", "action_add_track", groupPrimary, 90,
		allScopes(scopeInputAddTracks)),
	b(actionAddTracksToggleAll, []string{"ctrl+a"}, "Ctrl+A", "Ctrl+A", "hint_add_all", "action_add_tracks_toggle_all", groupPrimary, 89,
		allScopes(scopeInputAddTracks)),
	b(actionSearchHistPrev, []string{"ctrl+p"}, "Ctrl+P", "Ctrl+P", "action_search_history_prev", "action_search_history_prev", groupNav, 72,
		allScopes(scopeInputSearch)),
	b(actionSearchHistNext, []string{"ctrl+n"}, "Ctrl+N", "Ctrl+N", "action_search_history_next", "action_search_history_next", groupNav, 71,
		allScopes(scopeInputSearch)),
	b(actionSearchHistDelete, []string{"ctrl+x"}, "Ctrl+X", "Ctrl+X", "action_search_history_delete", "action_search_history_delete", groupNav, 70,
		allScopes(scopeInputSearch)),
	b(actionSearchPlay, []string{"enter"}, "Enter", "Enter", "hint_play", "action_play", groupPrimary, 90,
		allScopes(scopeInputSearch)),
	b(actionSearchPlayAll, []string{"ctrl+j"}, "Ctrl+J", "Ctrl+J", "hint_search_play_all", "action_search_play_all", groupPrimary, 89,
		allScopes(scopeInputSearch)),
	b(actionSettingsEdit, []string{"enter"}, "Enter", "Enter", "settings_edit", "action_settings_edit", groupPrimary, 90,
		allScopes(scopeOverlaySettingsBrowse)),
	b(actionSettingsCommit, []string{"enter"}, "Enter", "Enter", "settings_save", "action_save", groupPrimary, 90,
		allScopes(scopeOverlaySettingsEdit)),

	// ── Navigation ──────────────────────────────────────────────────────────
	b(actionNavDown, []string{"j", "down"}, "j / ↓", "j/k", "hint_nav", "action_move_down", groupNav, 80,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayHelp, scopeOverlayInfo, scopeOverlayQueue, scopeOverlayAddList, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionNavUp, []string{"k", "up"}, "k / ↑", "↑/↓", "hint_nav", "action_move_up", groupNav, 79,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayHelp, scopeOverlayInfo, scopeOverlayQueue, scopeOverlayAddList, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionNavTop, []string{"g"}, "g", "g", "action_top", "action_top", groupNav, 70,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayQueue, scopeOverlayAddList, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionNavBottom, []string{"G"}, "G", "G", "action_bottom", "action_bottom", groupNav, 69,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayQueue, scopeOverlayAddList, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionNavPageDown, []string{"pgdown", "ctrl+d"}, "PgDn / Ctrl+D", "PgDn", "action_page_down", "action_page_down", groupNav, 68,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayQueue, scopeOverlayHelp, scopeOverlayInfo, scopeOverlayAddList, scopeInputSearch, scopeInputAddTracks, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionNavPageUp, []string{"pgup", "ctrl+u"}, "PgUp / Ctrl+U", "PgUp", "action_page_up", "action_page_up", groupNav, 67,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayQueue, scopeOverlayHelp, scopeOverlayInfo, scopeOverlayAddList, scopeInputSearch, scopeInputAddTracks, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionJumpPlaying, []string{"c"}, "c", "c", "hint_jump_playing", "action_jump_playing", groupNav, 66,
		allScopes(scopeTracklist, scopeGroup, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionBrowseUp, []string{"up", "k"}, "↑ / k", "↑/↓", "hint_browse", "action_browse_up", groupNav, 78,
		allScopes(scopeFullscreen)),
	b(actionBrowseDown, []string{"down", "j"}, "↓ / j", "↑/↓", "hint_browse", "action_browse_down", groupNav, 77,
		allScopes(scopeFullscreen)),
	b(actionSettingsScrollUp, []string{"up", "k"}, "↑ / k", "↑/↓", "hint_scroll", "action_scroll_up", groupNav, 78,
		allScopes(scopeOverlaySettingsBrowse)),
	b(actionSettingsScrollDown, []string{"down", "j"}, "↓ / j", "↑/↓", "hint_scroll", "action_scroll_down", groupNav, 77,
		allScopes(scopeOverlaySettingsBrowse)),
	// Display-only chip for help/info footers; scroll keys are already bound
	// by actionNavUp/actionNavDown in those scopes.
	b(actionOverlayScroll, []string{"up", "down"}, "↑ / ↓", "↑/↓", "hint_scroll", "action_scroll", groupNav, 76,
		allScopes()),
	// Display-only chips for help/info footers; the real keys already
	// close those overlays via actionCancel bindings.
	b(actionHelpClose, []string{"?"}, "?", "?", "action_close", "action_close", groupExit, 75,
		allScopes()),
	b(actionHelpSearch, []string{"/"}, "/", "/", "hint_search", "action_help_search", groupObject, 35,
		allScopes(scopeOverlayHelp)),
	b(actionInfoClose, []string{"i"}, "i", "i", "action_close", "action_close", groupExit, 75,
		allScopes()),
	b(actionNavDown, []string{"down"}, "↓", "↓", "hint_nav", "action_move_down", groupNav, 76,
		allScopes(scopeInputSearch)),
	b(actionNavUp, []string{"up"}, "↑", "↑", "hint_nav", "action_move_up", groupNav, 75,
		allScopes(scopeInputSearch)),
	b(actionNavTop, []string{"ctrl+g"}, "Ctrl+G", "Ctrl+G", "action_top", "action_top", groupNav, 74,
		allScopes(scopeInputSearch, scopeInputAddTracks)),
	b(actionNavBottom, []string{"ctrl+o"}, "Ctrl+O", "Ctrl+O", "action_bottom", "action_bottom", groupNav, 73,
		allScopes(scopeInputSearch, scopeInputAddTracks)),
	b(actionNavDown, []string{"down"}, "↓", "↓", "hint_nav", "action_move_down", groupNav, 76,
		allScopes(scopeInputAddTracks)),
	b(actionNavUp, []string{"up"}, "↑", "↑", "hint_nav", "action_move_up", groupNav, 75,
		allScopes(scopeInputAddTracks)),

	// ── Playback ────────────────────────────────────────────────────────────
	b(actionNext, []string{"n"}, "n", "n/p", "hint_next_prev", "action_next", groupPlayback, 74,
		allScopes(scopeGlobal)),
	b(actionPrev, []string{"p"}, "p", "n/p", "hint_next_prev", "action_prev", groupPlayback, 73,
		allScopes(scopeGlobal)),
	b(actionSeekBack, []string{"<"}, "<", "< >", "hint_seek", "action_seek_back", groupPlayback, 72,
		allScopes(scopeGlobal)),
	b(actionSeekForward, []string{">"}, ">", "< >", "hint_seek", "action_seek_forward", groupPlayback, 71,
		allScopes(scopeGlobal)),
	b(actionRestartTrack, []string{"z"}, "z", "z", "hint_restart", "action_restart_track", groupPlayback, 71,
		allScopes(scopeLocalTracks, scopePlaylistTracks, scopeFullscreen)),
	b(actionVolumeUp, []string{"+", "="}, "+ / =", "+/-", "hint_vol", "action_volume_up", groupPlayback, 70,
		allScopes(scopeGlobal)),
	b(actionVolumeDown, []string{"-"}, "-", "+/-", "hint_vol", "action_volume_down", groupPlayback, 69,
		allScopes(scopeGlobal)),
	b(actionMute, []string{"M"}, "M", "M", "hint_mute", "action_mute", groupPlayback, 68,
		allScopes(scopeGlobal)),
	b(actionMode, []string{"m"}, "m", "m", "hint_mode", "action_cycle_mode", groupPlayback, 68,
		allScopes(scopeGlobal)),
	b(actionChip, []string{"b"}, "b", "b", "hint_chip", "action_chip", groupPlayback, 67,
		allScopes(scopeGlobal)),
	b(actionLofiDown, []string{"r"}, "r", "r/R", "hint_retro", "action_lofi_down", groupPlayback, 66,
		allScopes(scopeGlobal)),
	b(actionLofiUp, []string{"R"}, "R", "r/R", "hint_retro", "action_lofi_up", groupPlayback, 65,
		allScopes(scopeGlobal)),
	b(actionSpeedUp, []string{"}"}, "}", "} / {", "hint_speed", "action_speed_up", groupPlayback, 64,
		allScopes(scopeGlobal)),
	b(actionSpeedDown, []string{"{"}, "{", "} / {", "hint_speed", "action_speed_down", groupPlayback, 63,
		allScopes(scopeGlobal)),
	b(actionSpeedReset, []string{"|"}, "|", "|", "hint_speed_reset", "action_speed_reset", groupPlayback, 62,
		allScopes(scopeGlobal)),
	b(actionOffsetEarlier, []string{"[", ","}, "[ / ,", "[ ]", "hint_offset", "action_offset_earlier", groupPlayback, 64,
		allScopes(scopeFullscreen)),
	b(actionOffsetLater, []string{"]", "."}, "] / .", "[ ]", "hint_offset", "action_offset_later", groupPlayback, 63,
		allScopes(scopeFullscreen)),
	b(actionResetLyricsOffset, []string{"Z"}, "Z", "Z", "hint_offset_reset", "action_reset_offset", groupPlayback, 63,
		allScopes(scopeFullscreen, scopeTracklist)),
	b(actionOffsetEarlier, []string{"["}, "[", "[ ]", "hint_offset", "action_offset_earlier", groupPlayback, 62,
		allScopes(scopeTracklist)),
	b(actionOffsetLater, []string{"]"}, "]", "[ ]", "hint_offset", "action_offset_later", groupPlayback, 61,
		allScopes(scopeTracklist)),
	b(actionSleepTimer, []string{"t"}, "t", "t", "hint_sleep", "action_sleep_timer", groupPlayback, 60,
		allScopes(scopeGlobal)),
	b(actionSleepCancel, []string{"T"}, "T", "T", "hint_sleep", "action_sleep_cancel", groupPlayback, 59,
		allScopes(scopeGlobal)),
	b(actionMediaPlay, []string{"f7"}, "F7", "F7", "hint_play_pause", "action_media_play", groupPlayback, 60,
		allScopes(scopeGlobal)),
	b(actionMediaStop, []string{"f8"}, "F8", "F8", "hint_stop", "action_media_stop", groupPlayback, 59,
		allScopes(scopeGlobal)),
	b(actionMediaNext, []string{"f9"}, "F9", "F9", "hint_next", "action_media_next", groupPlayback, 58,
		allScopes(scopeGlobal)),
	b(actionMediaPrev, []string{"f6"}, "F6", "F6", "hint_prev", "action_media_prev", groupPlayback, 57,
		allScopes(scopeGlobal)),
	b(actionMediaVolDown, []string{"f11"}, "F11", "F11", "hint_vol", "action_media_vol_down", groupPlayback, 56,
		allScopes(scopeGlobal)),
	b(actionMediaVolUp, []string{"f12"}, "F12", "F12", "hint_vol", "action_media_vol_up", groupPlayback, 55,
		allScopes(scopeGlobal)),

	// ── Object actions ──────────────────────────────────────────────────────
	b(actionSearch, []string{"/"}, "/", "/", "hint_search", "action_search", groupObject, 54,
		allScopes(scopeLocalTracks, scopeGroup, scopePlaylistTracks, scopePlaylistList, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeOverlayAddList)),
	b(actionAddToPlaylist, []string{"a"}, "a", "a", "action_add_to_playlist", "action_add_to_playlist", groupObject, 53,
		allScopes(scopeLocalTracks, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionTrackInfo, []string{"i"}, "i", "i", "hint_info", "action_track_info", groupObject, 52,
		allScopes(scopeLocalTracks, scopePlaylistTracks, scopeGroup, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionLike, []string{"L"}, "L", "L", "hint_like_toggle", "action_like", groupObject, 51,
		allScopes(scopeTracklist, scopeGroup, scopePlaylistList, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeFullscreen)),
	b(actionRate, []string{"v"}, "v", "v", "hint_rate", "action_rate", groupObject, 50,
		allScopes(scopeLocalTracks, scopePlaylistTracks, scopeTracklist, scopeGroup, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeOverlayInfo, scopeFullscreen)),
	b(actionCopyPlaylistName, []string{"ctrl+y"}, "Ctrl+Y", "Ctrl+Y", "hint_copy_playlist_name", "action_copy_playlist_name", groupObject, 52,
		allScopes(scopePlaylistList)),
	b(actionCopyPath, []string{"y"}, "y", "y", "hint_copy_path", "action_copy_path", groupObject, 51,
		allScopes(scopeTracklist, scopeGroup, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeOverlayInfo, scopeFullscreen)),
	b(actionFavoritesOnly, []string{"F"}, "F", "F", "hint_favorites_only", "action_favorites_only", groupObject, 49,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup, scopePlaylistTracks, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionPruneMissing, []string{"X"}, "X", "X", "hint_prune_missing", "action_prune_missing", groupObject, 45,
		allScopes(scopeLocalTracks)),
	b(actionQueueAppend, []string{"e"}, "e", "e", "hint_queue", "action_queue_append", groupObject, 50,
		allScopes(scopeTracklist, scopeOverlayRecent, scopeOverlayTopPlayed)),
	b(actionQueueAppendVisible, []string{"A"}, "A", "A", "hint_queue", "action_queue_append_visible", groupObject, 48,
		allScopes(scopeLocalTracks, scopePlaylistTracks, scopePlaylistList, scopeGroup, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats)),
	b(actionQueueInsert, []string{"E"}, "E", "E", "hint_queue", "action_queue_insert_next", groupObject, 49,
		allScopes(scopeTracklist, scopeOverlayRecent, scopeOverlayTopPlayed)),
	b(actionQueueRemove, []string{"x", "delete"}, "x", "x", "queue_remove", "action_remove_track", groupObject, 48,
		allScopes(scopeOverlayQueue)),
	b(actionQueueClear, []string{"C"}, "C", "C", "queue_clear", "action_queue_clear", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueueUndoClear, []string{"u"}, "u", "u", "hint_undo", "action_queue_undo_clear", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueuePlaylistAppend, []string{"I"}, "I", "I", "hint_queue", "action_queue_playlist_append", groupObject, 43,
		allScopes(scopePlaylistList)),
	b(actionQueuePlaylistNext, []string{"H"}, "H", "H", "hint_queue", "action_queue_playlist_play_next", groupObject, 42,
		allScopes(scopePlaylistList)),
	b(actionQueueSavePlaylist, []string{"s"}, "s", "s", "hint_queue_save", "action_queue_save_playlist", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueShuffle, []string{"S"}, "S", "S", "hint_shuffle", "action_queue_shuffle", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_queue_sort_desc", groupObject, 45,
		allScopes(scopeOverlayQueue)),
	b(actionQueueSort, []string{"o"}, "o", "o", "hint_sort", "action_queue_sort", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueDedupe, []string{"D"}, "D", "D", "hint_dedupe", "action_queue_dedupe", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueReverse, []string{"V"}, "V", "V", "hint_reverse", "action_queue_reverse", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueuePrune, []string{"X"}, "X", "X", "hint_prune_missing", "action_queue_prune", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueMissingLast, []string{"m"}, "m", "m", "hint_queue_missing_last", "action_queue_missing_last", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueSkip, []string{"h"}, "h", "h", "hint_queue_skip", "action_queue_skip", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueUnskip, []string{"H"}, "H", "H", "hint_queue_unskip", "action_queue_unskip", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueuePlayKeep, []string{"l"}, "l", "l", "hint_queue_play_keep", "action_queue_play_keep", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueueDropPlayed, []string{"r"}, "r", "r", "hint_queue_drop_played", "action_queue_drop_played", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueueClearSkipped, []string{"U"}, "U", "U", "hint_queue_clear_skipped", "action_queue_clear_skipped", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueueRemoveSkipped, []string{"Y"}, "Y", "Y", "hint_queue_remove_skipped", "action_queue_remove_skipped", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionQueueToggleHideSkipped, []string{"M"}, "M", "M", "hint_queue_hide_skipped", "action_queue_hide_skipped", groupObject, 47,
		allScopes(scopeOverlayQueue)),
	b(actionExportM3U, []string{"w"}, "w", "w", "hint_playlist_export", "action_export_m3u", groupObject, 44,
		allScopes(scopeLocalTracks, scopePlaylistTracks)),
	b(actionQueueExport, []string{"w"}, "w", "w", "hint_playlist_export", "action_queue_export", groupObject, 44,
		allScopes(scopeOverlayQueue)),
	b(actionQueueMoveDown, []string{"J"}, "J", "J/K", "hint_move_track", "action_move_track_down", groupObject, 46,
		allScopes(scopeOverlayQueue)),
	b(actionQueueMoveUp, []string{"K"}, "K", "J/K", "hint_move_track", "action_move_track_up", groupObject, 45,
		allScopes(scopeOverlayQueue)),
	b(actionQueueMoveTop, []string{"T"}, "T", "T/B", "hint_move_top", "action_move_track_top", groupObject, 44,
		allScopes(scopeOverlayQueue)),
	b(actionQueueMoveBottom, []string{"B"}, "B", "T/B", "hint_move_bottom", "action_move_track_bottom", groupObject, 43,
		allScopes(scopeOverlayQueue)),
	b(actionQueuePlaySel, []string{"enter"}, "Enter", "Enter", "hint_play", "action_queue_play_selected", groupPrimary, 90,
		allScopes(scopeOverlayQueue)),
	b(actionReplayPlaySel, []string{"enter"}, "Enter", "Enter", "hint_play", "action_replay_play_selected", groupPrimary, 90,
		allScopes(scopeOverlayRecent)),
	b(actionReplayClear, []string{"C"}, "C", "C", "action_replay_clear", "action_replay_clear", groupObject, 47,
		allScopes(scopeOverlayRecent)),
	b(actionReplayRemove, []string{"x"}, "x", "x", "queue_remove", "action_replay_remove", groupObject, 46,
		allScopes(scopeOverlayRecent)),
	b(actionReplayUndo, []string{"u"}, "u", "u", "hint_undo", "action_replay_undo", groupObject, 45,
		allScopes(scopeOverlayRecent)),
	b(actionReplayExport, []string{"w"}, "w", "w", "hint_playlist_export", "action_replay_export", groupObject, 39,
		allScopes(scopeOverlayRecent)),
	b(actionReplaySavePlaylist, []string{"s"}, "s", "s", "hint_queue_save", "action_replay_save_playlist", groupObject, 38,
		allScopes(scopeOverlayRecent)),
	b(actionReplayCycleWindow, []string{"d"}, "d", "d", "hint_window", "action_replay_cycle_window", groupObject, 37,
		allScopes(scopeOverlayRecent)),
	b(actionReplaySortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_replay_sort_desc", groupObject, 39,
		allScopes(scopeOverlayRecent)),
	b(actionReplaySort, []string{"o"}, "o", "o", "hint_sort", "action_replay_sort", groupObject, 40,
		allScopes(scopeOverlayRecent)),
	b(actionTopPlayedPlaySel, []string{"enter"}, "Enter", "Enter", "hint_play", "action_top_played_play_selected", groupPrimary, 90,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedRemove, []string{"x"}, "x", "x", "queue_remove", "action_top_played_remove", groupObject, 46,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedClear, []string{"C"}, "C", "C", "action_top_played_clear", "action_top_played_clear", groupObject, 47,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedUndoClear, []string{"u"}, "u", "u", "hint_undo", "action_top_played_undo_clear", groupObject, 46,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedExport, []string{"w"}, "w", "w", "hint_playlist_export", "action_top_played_export", groupObject, 39,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedSavePlaylist, []string{"s"}, "s", "s", "hint_queue_save", "action_top_played_save_playlist", groupObject, 38,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedCycleWindow, []string{"d"}, "d", "d", "hint_window", "action_top_played_cycle_window", groupObject, 37,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_top_played_sort_desc", groupObject, 39,
		allScopes(scopeOverlayTopPlayed)),
	b(actionTopPlayedSort, []string{"o"}, "o", "o", "hint_sort", "action_top_played_sort", groupObject, 40,
		allScopes(scopeOverlayTopPlayed)),
	b(actionDuplicatesPlaySel, []string{"enter"}, "Enter", "Enter", "hint_play", "action_duplicates_play_selected", groupPrimary, 90,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesQueueAppend, []string{"e"}, "e", "e", "hint_queue", "action_duplicates_queue_append", groupObject, 50,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesQueueInsert, []string{"E"}, "E", "E", "hint_queue", "action_duplicates_queue_insert", groupObject, 49,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesExportM3U, []string{"w"}, "w", "w", "hint_playlist_export", "action_duplicates_export_m3u", groupObject, 39,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesExportAllM3U, []string{"W"}, "W", "W", "hint_playlist_export_all", "action_duplicates_export_all_m3u", groupObject, 39,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesSavePlaylist, []string{"s"}, "s", "s", "hint_queue_save", "action_duplicates_save_playlist", groupObject, 38,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_duplicates_sort_desc", groupObject, 39,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesUndoSort, []string{"u"}, "u", "u", "hint_undo", "action_duplicates_undo_sort", groupObject, 40,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesSort, []string{"o"}, "o", "o", "hint_sort", "action_duplicates_sort", groupObject, 40,
		allScopes(scopeOverlayDuplicates)),
	b(actionDuplicatesRemoveDuplicates, []string{"X"}, "X", "X", "hint_remove_duplicates", "action_duplicates_remove_duplicates", groupObject, 37,
		allScopes(scopeOverlayDuplicates)),
	b(actionListeningStatsPlaySel, []string{"enter"}, "Enter", "Enter", "hint_play", "action_listening_stats_play_selected", groupPrimary, 90,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsQAppend, []string{"e"}, "e", "e", "hint_queue", "action_listening_stats_queue_append", groupObject, 50,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsQInsert, []string{"E"}, "E", "E", "hint_queue", "action_listening_stats_queue_insert_next", groupObject, 49,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsExport, []string{"w"}, "w", "w", "hint_playlist_export", "action_listening_stats_export", groupObject, 39,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsExportArtists, []string{"W"}, "W", "W", "hint_playlist_export", "action_listening_stats_export_artists", groupObject, 36,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsSavePlaylist, []string{"s"}, "s", "s", "hint_queue_save", "action_listening_stats_save_playlist", groupObject, 38,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsCycleWindow, []string{"d"}, "d", "d", "hint_window", "action_listening_stats_cycle_window", groupObject, 37,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsClearPlayLog, []string{"C"}, "C", "C", "action_listening_stats_clear", "action_listening_stats_clear", groupObject, 38,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsUndoClear, []string{"u"}, "u", "u", "hint_undo", "action_listening_stats_undo_clear", groupObject, 38,
		allScopes(scopeOverlayListeningStats)),
	b(actionListeningStatsRemovePlayLog, []string{"x"}, "x", "x", "queue_remove", "action_listening_stats_remove_playlog", groupObject, 46,
		allScopes(scopeOverlayListeningStats)),
	b(actionPlaylistNew, []string{"N"}, "N", "N", "hint_playlist_new", "action_new_playlist", groupObject, 46,
		allScopes(scopePlaylistList, scopeOverlayAddList)),
	b(actionPlaylistRename, []string{"f2"}, "F2", "F2", "hint_playlist_rename", "action_rename_playlist", groupObject, 45,
		allScopes(scopePlaylistList)),
	b(actionPlaylistDelete, []string{"d"}, "d", "d", "hint_playlist_delete", "action_delete_playlist", groupObject, 44,
		allScopes(scopePlaylistList)),
	b(actionPlaylistRemoveMissing, []string{"X"}, "X", "X", "hint_playlist_remove_missing", "action_playlist_remove_missing", groupObject, 42,
		allScopes(scopePlaylistList)),
	b(actionPlaylistAddTrack, []string{"a"}, "a", "a", "hint_playlist_add_track", "action_add_track", groupObject, 43,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistRemove, []string{"x"}, "x", "x", "hint_playlist_remove_track", "action_remove_track", groupObject, 42,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistClearTracks, []string{"C"}, "C", "C", "hint_playlist_clear", "action_playlist_clear_tracks", groupObject, 42,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistRemoveBelow, []string{"X"}, "X", "X", "hint_playlist_remove_below", "action_playlist_remove_below", groupObject, 42,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistUndo, []string{"u"}, "u", "u", "hint_undo", "action_undo", groupObject, 41,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistUndoDelete, []string{"u"}, "u", "u", "hint_undo", "action_playlist_undo_delete", groupObject, 41,
		allScopes(scopePlaylistList)),
	b(actionPlaylistMoveDown, []string{"J"}, "J", "J/K", "hint_move_track", "action_move_track_down", groupObject, 40,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistMoveUp, []string{"K"}, "K", "J/K", "hint_move_track", "action_move_track_up", groupObject, 39,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistMoveTop, []string{"T"}, "T", "T/B", "hint_move_top", "action_move_track_top", groupObject, 38,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistMoveBottom, []string{"B"}, "B", "T/B", "hint_move_bottom", "action_move_track_bottom", groupObject, 37,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistShuffle, []string{"S"}, "S", "S", "hint_shuffle", "action_playlist_shuffle", groupObject, 38,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_playlist_sort_desc", groupObject, 36,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistSort, []string{"o"}, "o", "o", "hint_sort", "action_playlist_sort", groupObject, 37,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistDedupe, []string{"D"}, "D", "D", "hint_dedupe", "action_playlist_dedupe", groupObject, 36,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistReverse, []string{"V"}, "V", "V", "hint_reverse", "action_playlist_reverse", groupObject, 36,
		allScopes(scopePlaylistTracks)),
	b(actionPlaylistListMoveDown, []string{"J"}, "J", "J/K", "hint_move_playlist", "action_playlist_list_move_down", groupObject, 39,
		allScopes(scopePlaylistList)),
	b(actionPlaylistListMoveUp, []string{"K"}, "K", "J/K", "hint_move_playlist", "action_playlist_list_move_up", groupObject, 39,
		allScopes(scopePlaylistList)),
	b(actionPlaylistListMoveTop, []string{"T"}, "T", "T/B", "hint_move_playlist_top", "action_playlist_list_move_top", groupObject, 38,
		allScopes(scopePlaylistList)),
	b(actionPlaylistListMoveBottom, []string{"B"}, "B", "T/B", "hint_move_playlist_bottom", "action_playlist_list_move_bottom", groupObject, 37,
		allScopes(scopePlaylistList)),
	b(actionPlaylistListReverse, []string{"V"}, "V", "V", "hint_reverse", "action_playlist_list_reverse", groupObject, 39,
		allScopes(scopePlaylistList, scopeOverlayAddList)),
	b(actionPlaylistListSort, []string{"o"}, "o", "o", "hint_sort", "action_playlist_list_sort", groupObject, 38,
		allScopes(scopePlaylistList, scopeOverlayAddList)),
	b(actionPlaylistListSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_playlist_list_sort_desc", groupObject, 37,
		allScopes(scopePlaylistList, scopeOverlayAddList)),
	b(actionPlaylistListFilterMissing, []string{"M"}, "M", "M", "hint_playlist_missing_filter", "action_playlist_list_filter_missing", groupObject, 35,
		allScopes(scopePlaylistList)),
	b(actionPlaylistListDedupeAll, []string{"D"}, "D", "D", "hint_dedupe", "action_playlist_list_dedupe", groupObject, 36,
		allScopes(scopePlaylistList)),
	b(actionPlaylistDuplicate, []string{"y"}, "y", "y", "hint_playlist_duplicate", "action_playlist_duplicate", groupObject, 38,
		allScopes(scopePlaylistList)),
	b(actionPlaylistExport, []string{"w"}, "w", "w", "hint_playlist_export", "action_playlist_export", groupObject, 37,
		allScopes(scopePlaylistList)),
	b(actionPlaylistExportFiltered, []string{"W"}, "W", "W", "hint_playlist_export_all", "action_playlist_export_filtered", groupObject, 36,
		allScopes(scopePlaylistList)),
	b(actionPlaylistImport, []string{"b"}, "b", "b", "hint_playlist_import", "action_playlist_import", groupObject, 36,
		allScopes(scopePlaylistList)),

	// ── Views / panels ──────────────────────────────────────────────────────
	b(actionViewTracks, []string{"1"}, "1", "1/2/3", "hint_view", "action_view_tracks", groupView, 38,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionViewAlbums, []string{"2"}, "2", "1/2/3", "hint_view", "action_view_albums", groupView, 37,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionViewArtists, []string{"3"}, "3", "1/2/3", "hint_view", "action_view_artists", groupView, 36,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionViewGenres, []string{"0"}, "0", "0", "hint_view", "action_view_genres", groupView, 35,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionCycleAddedWin, []string{"N"}, "N", "N", "hint_added_window", "action_cycle_added_window", groupView, 34,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionQueueOpen, []string{"4"}, "4", "4", "hint_queue", "action_queue_open", groupView, 35,
		allScopes(scopeGlobal)),
	b(actionReplayOpen, []string{"5"}, "5", "5", "hint_recent", "action_replay_open", groupView, 34,
		allScopes(scopeGlobal)),
	b(actionTopPlayed, []string{"6"}, "6", "6", "hint_top_played", "action_top_played", groupView, 34,
		allScopes(scopeGlobal)),
	b(actionDuplicatesOpen, []string{"7"}, "7", "7", "hint_duplicates", "action_duplicates_open", groupView, 33,
		allScopes(scopeGlobal)),
	b(actionListeningStatsOpen, []string{"8"}, "8", "8", "hint_listening_stats", "action_listening_stats_open", groupView, 32,
		allScopes(scopeGlobal)),
	b(actionFullscreen, []string{"f"}, "f", "f", "hint_fullscreen", "action_fullscreen", groupView, 34,
		allScopes(scopeGlobal)),
	b(actionRightPanel, []string{"l"}, "l", "l", "hint_lyrics", "action_lyrics_mode", groupView, 33,
		allScopes(scopeGlobal), func(a *App) bool { return a.showMiniPlayer() }),
	b(actionCollapse, []string{`\`}, `\`, `\`, "hint_collapse", "action_collapse_panel", groupView, 32,
		allScopes(scopeGlobal)),
	b(actionSwitchTab, []string{"tab"}, "Tab", "Tab", "hint_switch_tab", "action_switch_tab", groupView, 31,
		allScopes(scopeGlobal)),
	b(actionCycleSortDesc, []string{"O"}, "O", "O", "hint_sort_desc", "action_sort_desc", groupView, 30,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionCycleSort, []string{"o"}, "o", "o", "hint_sort", "action_cycle_sort", groupView, 31,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup)),
	b(actionSettingsOpen, []string{","}, ",", ",", "hint_settings", "action_settings", groupView, 30,
		allScopes(scopeLocalTracks, scopeLocalGroups, scopeGroup, scopePlaylistTracks, scopePlaylistList)),

	// ── System ──────────────────────────────────────────────────────────────
	b(actionHelp, []string{"?"}, "?", "?", "hint_help", "action_this_help", groupSystem, 29,
		allScopes(scopeGlobal)),
	b(actionReload, []string{"ctrl+r"}, "Ctrl+R", "Ctrl+R", "hint_reload", "action_reload_library", groupSystem, 28,
		allScopes(scopeGlobal, scopeOverlaySettingsBrowse, scopeOverlaySettingsEdit)),
}

// forbiddenKeys are legacy terminal encodings that cannot be distinguished
// reliably. Ctrl+C is intentionally present because the app owns SIGINT in
// raw mode; it is handled before all other scopes.
var forbiddenKeys = map[string]string{
	"alt+":       "Alt is ESC-prefixed and collides with CSI",
	"ctrl+i":     "indistinguishable from tab",
	"ctrl+m":     "indistinguishable from enter",
	"ctrl+[":     "indistinguishable from esc",
	"ctrl+@":     "indistinguishable from ctrl+space",
	"ctrl+space": "produces NUL",
	"ctrl+s":     "terminal flow control",
	"ctrl+q":     "terminal flow control",
	"ctrl+z":     "terminal suspend",
}

type keyRegistry struct {
	bindings []Binding
	byScope  map[Scope][]int
	byAction map[ActionID][]int
}

var registry = newRegistry(keyBindings)

func newRegistry(bindings []Binding) *keyRegistry {
	r := &keyRegistry{
		bindings: bindings,
		byScope:  make(map[Scope][]int),
		byAction: make(map[ActionID][]int),
	}
	for i, bd := range r.bindings {
		for _, s := range bd.Scopes {
			r.byScope[s] = append(r.byScope[s], i)
		}
		r.byAction[bd.Action] = append(r.byAction[bd.Action], i)
	}
	return r
}

func (r *keyRegistry) bindingFor(action ActionID) (Binding, bool) {
	idx := r.byAction[action]
	if len(idx) == 0 {
		return Binding{}, false
	}
	return r.bindings[idx[0]], true
}

func (r *keyRegistry) keyBinding(bd Binding, app *App) key.Binding {
	kb := key.NewBinding(
		key.WithKeys(bd.Keys...),
		key.WithHelp(bd.DisplayKey, T(bd.DescKey)),
	)
	if bd.Enabled != nil && app != nil && !bd.Enabled(app) {
		kb.SetEnabled(false)
	}
	return kb
}

// Resolve returns the first ActionID whose binding matches msg in scope order.
// Input and overlay scopes are modal: only their own bindings plus the small
// always-allowed set (force quit, help, reload, media keys) can fire.
func (r *keyRegistry) Resolve(scopes []Scope, msg tea.KeyMsg, app *App) (ActionID, bool) {
	top := Scope("")
	if len(scopes) > 0 {
		top = scopes[0]
	}
	modal := isInputScope(top) || isOverlayScope(top) || top == scopeConfirm
	keyStr := msg.String()
	for i, s := range scopes {
		for _, idx := range r.byScope[s] {
			bd := r.bindings[idx]
			if modal && i > 0 && !alwaysAllowedInModal(bd.Action, top) {
				continue
			}
			if !bindingMatchesKey(bd, keyStr) {
				continue
			}
			if bd.Enabled != nil && app != nil && !bd.Enabled(app) {
				continue
			}
			return bd.Action, true
		}
	}
	return "", false
}

// bindingMatchesKey reports whether the canonical key string ks (from
// tea.KeyMsg.String) matches one of the binding's declared keys, following
// bubbles/key.Matches semantics for string keys.
func bindingMatchesKey(bd Binding, ks string) bool {
	for _, k := range bd.Keys {
		if k == ks {
			return true
		}
	}
	return false
}

func alwaysAllowedInModal(action ActionID, scope Scope) bool {
	if action == actionForceQuit {
		return true
	}
	if action == actionReload {
		return scope == scopeOverlaySettingsEdit || !isInputScope(scope)
	}
	if action == actionHelp {
		return !isInputScope(scope)
	}
	switch action {
	case actionMediaPlay, actionMediaStop, actionMediaNext, actionMediaPrev,
		actionMediaVolDown, actionMediaVolUp:
		return !isInputScope(scope)
	}
	return false
}

func isInputScope(s Scope) bool {
	switch s {
	case scopeInputSearch, scopeInputAddTracks, scopeInputName,
		scopeOverlayAddCreate, scopeOverlaySettingsEdit:
		return true
	}
	return false
}

func isOverlayScope(s Scope) bool {
	switch s {
	case scopeConfirm, scopeOverlayHelp, scopeOverlayInfo, scopeOverlayQueue,
		scopeOverlayRecent, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeOverlayAddList, scopeOverlayAddCreate,
		scopeOverlaySettingsBrowse, scopeOverlaySettingsEdit:
		return true
	}
	return false
}

// activeScopes returns scopes in fixed priority order.
func (a *App) activeScopes() []Scope {
	scopes := a.scopesBuf[:0]

	// 1. Text input scopes (modal).
	switch {
	case a.activeOvl == overlaySettings && a.settingsEditing:
		scopes = append(scopes, scopeOverlaySettingsEdit)
	case a.activeOvl == overlaySearch, a.activeOvl == overlayHelpSearch, a.activeOvl == overlaySettingsSearch, a.activeOvl == overlayQueueSearch, a.activeOvl == overlayRecentSearch, a.activeOvl == overlayTopPlayedSearch || a.activeOvl == overlayDuplicatesSearch, a.activeOvl == overlayListeningStatsSearch, a.activeOvl == overlayAddToPlaylistSearch:
		scopes = append(scopes, scopeInputSearch)
	case a.activeOvl == overlayAddToPlaylist && a.overlayCreating:
		scopes = append(scopes, scopeOverlayAddCreate)
	case a.activeTab == tabPlaylist && a.inputMode != playlistInputNone:
		scopes = append(scopes, scopeInputName)
	case a.addingTracks:
		scopes = append(scopes, scopeInputAddTracks)
	}

	// 2. Confirm.
	if a.activeOvl == overlayDeletePlaylist {
		scopes = append(scopes, scopeConfirm)
	}

	// 3. Overlay layers (rendered above fullscreen).
	switch a.activeOvl {
	case overlayHelp:
		scopes = append(scopes, scopeOverlayHelp)
	case overlayInfo:
		scopes = append(scopes, scopeOverlayInfo)
	case overlayQueue:
		scopes = append(scopes, scopeOverlayQueue)
	case overlayRecent:
		scopes = append(scopes, scopeOverlayRecent)
	case overlayTopPlayed:
		scopes = append(scopes, scopeOverlayTopPlayed)
	case overlayDuplicates:
		scopes = append(scopes, scopeOverlayDuplicates)
	case overlayListeningStats:
		scopes = append(scopes, scopeOverlayListeningStats)
	case overlayAddToPlaylist:
		if !a.overlayCreating {
			scopes = append(scopes, scopeOverlayAddList)
		}
	case overlayAddToPlaylistSearch:
		// handled above as scopeInputSearch (modal)
	case overlaySettings:
		if !a.settingsEditing {
			scopes = append(scopes, scopeOverlaySettingsBrowse)
		}
	case overlaySettingsSearch:
		// handled above as scopeInputSearch (modal)
	}

	// 4. Fullscreen.
	if a.currentView == viewFullscreen {
		scopes = append(scopes, scopeFullscreen)
	}

	// 5. Group view.
	if a.activeTab == tabLocal && a.view != libraryViewTracks && a.currentView == viewNormal && a.activeOvl == overlayNone {
		scopes = append(scopes, scopeGroup, scopeLocalGroups)
	}

	// 6. Track-list scopes.
	if a.currentView == viewNormal && a.activeOvl == overlayNone {
		switch {
		case a.activeTab == tabPlaylist && a.depth == playlistDepthList:
			scopes = append(scopes, scopePlaylistList)
		case a.activeTab == tabPlaylist && a.depth == playlistDepthTracks:
			scopes = append(scopes, scopePlaylistTracks, scopeTracklist)
		case a.activeTab == tabLocal && a.view == libraryViewTracks:
			scopes = append(scopes, scopeLocalTracks, scopeTracklist)
		}
	}

	// 7. Global fallback.
	scopes = append(scopes, scopeGlobal)
	return scopes
}

func (a *App) resolveAction(msg tea.KeyMsg) (ActionID, bool) {
	return registry.Resolve(a.activeScopes(), msg, a)
}

// sortedBindings returns enabled bindings for one scope in fixed display order.
func (r *keyRegistry) sortedBindings(s Scope, app *App) []Binding {
	var out []Binding
	for _, idx := range r.byScope[s] {
		bd := r.bindings[idx]
		if bd.Enabled != nil && app != nil && !bd.Enabled(app) {
			continue
		}
		out = append(out, bd)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		if out[i].ShortRank != out[j].ShortRank {
			return out[i].ShortRank > out[j].ShortRank
		}
		return out[i].Action < out[j].Action
	})
	return out
}

// ValidateKeyRegistry checks the registry invariants at application startup.
func ValidateKeyRegistry() error { return registry.Validate() }

// Validate checks duplicate keys, forbidden encodings and i18n coverage.
func (r *keyRegistry) Validate() error {
	for s, idxs := range r.byScope {
		seen := map[string]ActionID{}
		seenConditional := map[string]bool{}
		for _, idx := range idxs {
			bd := r.bindings[idx]
			for _, k := range bd.Keys {
				if prev, ok := seen[k]; ok && prev != bd.Action {
					// A conditional binding (Enabled != nil) listed before an
					// unconditional fallback may share its key: resolution
					// picks the conditional one while it is enabled and the
					// fallback otherwise.  Two unconditional bindings, or a
					// conditional binding after the fallback, are conflicts.
					if !seenConditional[k] || bd.Enabled != nil {
						return fmt.Errorf("scope %s: key %q bound to both %s and %s", s, k, prev, bd.Action)
					}
				}
				if _, ok := seen[k]; !ok {
					seen[k] = bd.Action
					seenConditional[k] = bd.Enabled != nil
				}
				lower := strings.ToLower(k)
				for bad, reason := range forbiddenKeys {
					if strings.HasPrefix(lower, bad) {
						return fmt.Errorf("scope %s: %s uses forbidden key %q: %s", s, bd.Action, k, reason)
					}
				}
				if strings.Contains(lower, "ctrl+shift+") {
					return fmt.Errorf("scope %s: %s uses forbidden ctrl+shift key %q", s, bd.Action, k)
				}
			}
		}
	}
	for _, k := range []string{"hint_resume", "hint_player", "hint_expand"} {
		for _, lang := range []Lang{LangEN, LangZH} {
			if strings.TrimSpace(translations[lang][k]) == "" {
				return fmt.Errorf("missing %v conditional label translation for %q", lang, k)
			}
		}
	}
	for _, bd := range r.bindings {
		for _, lang := range []Lang{LangEN, LangZH} {
			for _, k := range []string{bd.LabelKey, bd.DescKey} {
				if k == "" {
					continue
				}
				if strings.TrimSpace(translations[lang][k]) == "" {
					return fmt.Errorf("action %s: missing %v translation for %q", bd.Action, lang, k)
				}
			}
		}
	}
	return nil
}

// appKeyMap implements help.KeyMap from the registry.
type appKeyMap struct {
	app   *App
	scope Scope
}

var _ help.KeyMap = appKeyMap{}

func (m appKeyMap) ShortHelp() []key.Binding {
	var out []key.Binding
	for _, h := range m.app.shortHints(m.scope) {
		bd, ok := registry.bindingFor(h.action)
		if !ok {
			continue
		}
		out = append(out, registry.keyBinding(bd, m.app))
	}
	return out
}

func (m appKeyMap) FullHelp() [][]key.Binding {
	var out [][]key.Binding
	for _, sec := range m.app.helpSectionsRendered(m.scope) {
		var col []key.Binding
		for _, row := range sec.rows {
			bd, ok := registry.bindingFor(row.action)
			if !ok {
				continue
			}
			col = append(col, registry.keyBinding(bd, m.app))
		}
		out = append(out, col)
	}
	return out
}

func (a *App) keyMapFor(s Scope) help.KeyMap { return appKeyMap{app: a, scope: s} }
