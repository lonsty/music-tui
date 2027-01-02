package tui

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

// SessionState holds the persisted state that is restored on the next launch.
type SessionState struct {
	LastTrackID    string // preferred: stable ID (since v0.4); empty = no session
	LastPositionMs int64  // 0 = start from the beginning
	WasPlaying     bool   // if true, load the track but start paused
	// Volume is the restored volume knob in [0.0, 2.0].  A negative value
	// (the -1 sentinel produced by loadSession when no valid volume was
	// saved) means "not saved" and makes NewApp fall back to 1.0.  An explicit
	// 0 means muted and is preserved so mute survives a restart.
	Volume       float64
	PlayMode     int
	RetroIdx     int
	Chip8Options string
	// QueueIDs holds the remaining play-queue track IDs restored at startup.
	QueueIDs []string
	// QueueSkipped holds the queued track IDs flagged skipped.
	QueueSkipped []string
	// LocalView is the persisted Local library browsing level ("tracks",
	// "albums", "artists" or "genres"); empty means "tracks".
	LocalView string
}

// PlaybackState holds all current playback-related state.
// It is embedded in App and accessed via a.volume, a.playMode, etc.
type PlaybackState struct {
	currentTrack *library.Track
	// currentIdx was removed.  The position of currentTrack in the filtered
	// list is computed on demand via filteredIdx(currentTrack.ID) when needed
	// (e.g. cmdPlayNext), which is O(N) but rare and correct after filter
	// changes.  Storing a cached index caused subtle bugs when the filtered
	// list was rebuilt without updating the index.
	volume        float64  // [0.0, maxVolume]; 1.0 = unity gain
	preMuteVolume float64  // volume to restore when un-muting (>0 when muted)
	playMode      playMode // sequential / loop / single / random
	retroIdx      int      // retro effect preset index (0 = off)
	// lastResumeFlush throttles periodic resume-position saves to one per
	// resumeFlushInterval.
	lastResumeFlush time.Time
	// suppressResumeFlush is set by restart so the position is not written
	// back until playback advances again.
	suppressResumeFlush bool
	// playHistory is the session back-stack of previously played track IDs,
	// oldest first, newest last (capped at playHistoryLimit).
	playHistory []string
}

// LibraryState holds the local track library and filter/cursor state.
// It is embedded in App and accessed via a.tracks, a.filteredIdxs, etc.
//
// Design: a.tracks is the single source of truth for the track list.
// a.filteredIdxs is a lightweight index table — a slice of positions into
// a.tracks — rebuilt whenever the filter changes.  All UI code accesses
// tracks via filtered() / filteredTrack(pos), which are zero-copy reads
// of a.tracks[a.filteredIdxs[pos]].
//
// a.cursorPos is the position in a.filteredIdxs (not in a.tracks).  It is
// O(1) to move and O(1) to read the corresponding track.  The cursor is
// clamped to [0, len(filteredIdxs)-1] after every filter rebuild.
//
// a.shuffleIDs stores Track.ID values in shuffled order.  Unlike the old
// []int approach, IDs remain valid after filter changes — the next-track
// logic skips IDs that are not currently in filteredIdxs.
// FavoriteState caches the set of track IDs in the built-in Favorites
// playlist so track rows can render their favorite marker without querying
// the database per row.
type FavoriteState struct {
	favoriteSet      map[string]struct{}
	favoriteSetReady bool
}

type LibraryState struct {
	tracks        []library.Track
	filteredIdxs  []int          // positions in a.tracks that pass the current filter
	identityIdxs  []int          // cached 0..len(tracks)-1 slice for the unfiltered view
	posByID       map[string]int // Track.ID → position in filteredIdxs (O(1) lookup)
	posByIdentity bool           // filteredIdxs is the identity table; filteredPos uses trackPos
	trackPosByID  map[string]int // Track.ID → position in tracks (O(1) lookup)
	shuffleIDs    []string       // Track.ID values in shuffled order (random play mode)
	// playCounts holds cumulative play statistics used to weight the
	// weighted shuffle mode and to sort by play count or last play; loaded
	// asynchronously when needed.
	playCounts map[string]library.PlaySortStats
	cursorPos  int               // position in filteredIdxs of the cursor-selected track
	formatPref formatPreference  // active format-display preference
	sortOrder  library.SortOrder // active local library sort order
	sortDesc   bool              // reverse the local library sort order
	// favoritesOnly hides non-Favorites tracks in the Local library views.
	favoritesOnly bool
	// addedWindowDays restricts the Local library views to tracks added
	// within the last N UTC days (0 = all time).  Persisted to
	// local_added_window_days.
	addedWindowDays int
	lastQuery       string // last applied search query; used to detect query changes

	// Grouped browsing.  The group caches are rebuilt lazily whenever tracks or
	// the format preference change; render and key handling only read them.
	view          libraryView
	prevView      libraryView // view to restore when a search filter is cleared
	groupCursor   int
	albumGroups   []trackGroup
	artistGroups  []trackGroup
	genreGroups   []trackGroup
	groupsBuilt   bool
	groupsDirty   bool
	groupsPref    formatPreference // format preference the group caches were built with
	groupsFavOnly bool             // favoritesOnly flag the group caches were built with
	groupsAdded   int              // addedWindowDays the group caches were built with
	// albumGroupMaxN / artistGroupMaxN hold the largest track count of any
	// group in the corresponding cache, so renderGroupList can size the count
	// column without walking every group each frame.
	albumGroupMaxN  int
	artistGroupMaxN int
	genreGroupMaxN  int
	drilldown       *groupRef // non-nil while showing one album/artist's tracks
	// searchDrilldown remembers the drilldown that was active when a search
	// started so cancelling or clearing the search can return to it.
	searchDrilldown *groupRef

	// trackRightColMaxW is the cached width of the widest "FORMAT mm:ss"
	// right column across a.tracks, with a floor of trackRightColMinW.
	// Recomputed by rebuildTrackPos whenever the track set changes.
	trackRightColMaxW int

	// filteredTotalDur caches the summed duration of the filtered view shown
	// in the local track list; filteredTotalDurDirty marks it stale after any
	// change to the filtered indices or the track set.
	filteredTotalDur      time.Duration
	filteredTotalDurDirty bool
}

// ChipState holds the 8-bit chip conversion state.
// It is embedded in App and accessed via a.chipMode, a.chipBusy, etc.
type ChipState struct {
	chipMode       bool   // currently playing the 8-bit converted version
	chipBusy       bool   // conversion or crossfade in progress (locked)
	chipConverting bool   // true only during p2chip conversion (not crossfade)
	chipPath       string // path to the cached 8-bit mp3 (in tmpDir)
	chipOrigin     string // Track.Path for which chipPath was generated
	tmpDir         string // temp directory; created on startup, removed on exit
	chip8Options   string // extra CLI options forwarded to p2chip

	// chipCtx is cancelled when the app exits so any in-flight p2chip
	// conversion stops promptly instead of waiting for its timeout.
	chipCtx    context.Context
	chipCancel context.CancelFunc

	// playFailTried remembers the track IDs that already failed to load in
	// the current consecutive auto-advance failure chain, so a track is
	// never retried (loop/single modes cannot spin forever).
	playFailTried map[string]bool

	// chipGen is a monotonic generation counter incremented whenever the
	// playing track changes.  Chip conversion / crossfade commands capture
	// the generation they were started for; results arriving after a track
	// change are discarded so stale chip state never leaks onto the new track.
	chipGen uint64
}

// undoKind selects what a playlist undo snapshot restores.
type undoKind int

const (
	// undoKindRemove restores a removed track at its original position.
	undoKindRemove undoKind = iota
	// undoKindOrder restores the full track order before a shuffle or sort.
	undoKindOrder
	// undoKindClear restores every track removed when the playlist was
	// cleared; the playlist must still be empty for the undo to apply.
	undoKindClear
	// undoKindTrim restores the tail removed by "remove from here down";
	// the playlist must still match the truncated sequence for the undo.
	undoKindTrim
)

// undoRemove records a removed playlist track or a pre-reorder track order
// so it can be restored within the undo window.
type undoRemove struct {
	playlistID string
	trackID    string
	position   int
	title      string
	expiresAt  time.Time

	// Order snapshots (undoKindOrder) keep the full ID sequence before the
	// operation (order), the sequence after it (target, used to detect that
	// the playlist changed since) and the track selected before it.
	kind     undoKind
	order    []string
	target   []string
	cursorID string
	// orderPos is the cursor position to restore for an order undo when
	// orderPosSet is true (used by dedupe, where the previously selected
	// track may have been removed); otherwise cursorID is looked up.
	orderPos    int
	orderPosSet bool
}

// undoPlaylistKind selects what a playlist-list undo snapshot restores.
type undoPlaylistKind int

const (
	// undoPlaylistKindDelete restores a deleted playlist from its snapshot.
	undoPlaylistKindDelete undoPlaylistKind = iota
	// undoPlaylistKindMove restores the playlist list order before a J/K move.
	undoPlaylistKindMove
)

// undoPlaylistDelete records the most recently deleted playlist or playlist
// list move so it can be undone within the undo window.
type undoPlaylistDelete struct {
	snapshot  store.PlaylistSnapshot
	expiresAt time.Time

	kind    undoPlaylistKind
	order   []string // order before the move (Favorites excluded)
	target  []string // order after the move, used to detect later changes
	movedID string   // playlist moved by J/K, focused on undo
	// restoreCursor, when >= 0, is a display index in the full playlist list
	// (including Favorites) to restore on undo; used by list reverse.
	restoreCursor int
}

// undoPlaylistListDedupe records the playlists changed by
// playlist.list_dedupe_all so u can restore their previous track order.
type undoPlaylistListDedupe struct {
	entries   []dedupedPlaylist
	expiresAt time.Time
}

// PlaylistState holds playlist management state.
// It is embedded in App and accessed via a.playlists, a.listCursor, etc.
type PlaylistState struct {
	depth       playlistDepth     // current navigation level
	playlists   []store.Playlist  // cached list of all playlists (index 0 = Favorites)
	listCursor  int               // cursor in the playlist list (depth == list)
	plTracks    []library.Track   // tracks of the currently open playlist
	trackCursor int               // cursor in the track list (depth == tracks)
	inputMode   playlistInputMode // purpose of nameInput (none / create / rename)
	nameInput   textinput.Model   // inline input for new-playlist name or rename

	// renamePlaylistID is the playlist being renamed (set when entering the
	// rename input).  Commit resolves the target from this ID so a playlist
	// list refresh during typing cannot rename a different playlist.
	renamePlaylistID string

	// undoRemove is the most recent track removal, kept for the 5-second
	// undo window.
	undoRemove *undoRemove

	// undoDelete is the most recently deleted playlist, kept for the
	// 5-second undo window.  A newer deletion replaces it.
	undoDelete *undoPlaylistDelete

	// dedupeAllUndo is the 5-second undo snapshot of the last
	// playlist.list_dedupe_all run (changed playlists and their previous
	// track order).
	dedupeAllUndo *undoPlaylistListDedupe

	// plListMaxColW caches the max display width of the right-column
	// track count across all playlists.  Recomputed in playlistsLoadedMsg
	// so the render loop never queries the DB.
	plListMaxColW int

	// pendingTrackAnchor is set to true when entering a playlist's track
	// list and the cursor should be anchored to the currently playing track
	// once the tracks are loaded.  Cleared in the playlistTracksLoadedMsg
	// handler after the anchor is resolved.
	pendingTrackAnchor bool

	// plTrackIDSet caches the set of track IDs in plTracks so render and key
	// handlers do not rebuild a map on every frame / key press.  The cache is
	// keyed by the backing data pointer, length and current playlist ID.
	plTrackIDSet   map[string]struct{}
	plTrackSetData *library.Track
	plTrackSetLen  int
	plTrackSetID   string
	// restorePlaylistID is set on startup when the session was inside a
	// playlist's track list.  The playlistsLoadedMsg handler reads this
	// and triggers a track load if the playlist still exists.
	restorePlaylistID string

	// Playlist-scoped search state.  plFiltered holds positions into plTracks
	// of the rows that pass plSearchQuery; nil means the full playlist is
	// shown.  trackCursor is an index into plFiltered while a filter is
	// active, otherwise into plTracks.
	plFiltered      []int
	plSearchQuery   string
	plFavoritesOnly bool // persisted favorites-only filter for the playlist track level (playlist_favorites_only)

	// plSortOrder is the playlist track-level sort mode cycled by
	// playlist.sort.  It is session-only and independent of the local
	// library sort order.
	plSortOrder library.SortOrder
	// plSortDesc reverses the playlist track-level sort field.
	plSortDesc bool

	// plTotalDur caches the summed duration of the displayed playlist rows;
	// plTotalDurDirty marks it stale after plTracks or plFiltered changes.
	// The key fields record the backing slices the cache was computed from so
	// direct fixture assignments (tests, restore paths) still recompute.
	plTotalDur          time.Duration
	plTotalDurDirty     bool
	plTotalDurKeyTracks *library.Track
	plTotalDurKeyLen    int
	plTotalDurKeyFilt   *int
	plTotalDurKeyFiltN  int

	// Playlist list-level search state.  plListFiltered holds positions into
	// playlists of the rows that pass plListQuery; nil means the full list is
	// shown.  listCursor is an index into plListFiltered while a filter is
	// active, otherwise into playlists.
	plListFiltered []int
	plListQuery    string
	// plListAnchor is the real playlist index selected before the list-level
	// filter was applied; clearing the filter returns the cursor to it.
	plListAnchor int

	// plListSort is the last playlist-list sort field chosen with
	// playlist.list_sort; the default (0) means no cycle position yet.
	plListSort playlistListSortOrder
	// plListSortDesc reverses the playlist-list sort direction while
	// playlist.list_sort_desc is active.
	plListSortDesc bool

	// plListMissingOnly restricts the playlist list to playlists with
	// missing tracks (session-only, toggled by playlist.list_filter_missing).
	plListMissingOnly bool
}

// playlistListSortOrder selects the playlist-list sort field cycled by
// playlist.list_sort (o).
type playlistListSortOrder int

const (
	playlistListSortDefault playlistListSortOrder = iota
	playlistListSortName
	playlistListSortTracks
	playlistListSortDuration
	playlistListSortAdded
	playlistListSortMissing
	playlistListSortOrderCount
)

// parsePlaylistListSort converts a stored playlist-list sort value back to
// its enum; unknown or empty values map to the default (no field).
func parsePlaylistListSort(s string) playlistListSortOrder {
	switch s {
	case "name":
		return playlistListSortName
	case "tracks":
		return playlistListSortTracks
	case "duration":
		return playlistListSortDuration
	case "added":
		return playlistListSortAdded
	case "missing":
		return playlistListSortMissing
	default:
		return playlistListSortDefault
	}
}

// playlistListSortValue returns the stored settings string for a
// playlist-list sort field.
func playlistListSortValue(o playlistListSortOrder) string {
	switch o {
	case playlistListSortName:
		return "name"
	case playlistListSortTracks:
		return "tracks"
	case playlistListSortDuration:
		return "duration"
	case playlistListSortAdded:
		return "added"
	case playlistListSortMissing:
		return "missing"
	default:
		return "default"
	}
}

// playlistListSortLabel returns the localized label for a list sort order.
func playlistListSortLabel(o playlistListSortOrder) string {
	switch o {
	case playlistListSortTracks:
		return T("sort_playlist_tracks")
	case playlistListSortDuration:
		return T("sort_playlist_duration")
	case playlistListSortAdded:
		return T("sort_playlist_added")
	case playlistListSortMissing:
		return T("sort_playlist_missing")
	default:
		return T("sort_name")
	}
}

// OverlayState holds transient UI state for panels layered over the playlist
// view: the add-to-playlist picker and the inline add-tracks search panel.
type OverlayState struct {
	// helpQuery is the active help-overlay search filter (empty = all rows).
	helpQuery string
	// settingsQuery is the active settings-overlay search filter (empty = all
	// fields).
	settingsQuery string

	// infoStats holds the play statistics of the track the track-info overlay
	// is currently showing; infoStatsTrackID guards against stale async loads.
	infoStats               store.PlayStat
	infoStatsHistory        store.PlayHistorySummary
	infoStatsPlaylists      []string
	infoStatsResumeMs       int64
	infoStatsLyricsOffsetMs int64
	infoStatsTrackID        string
	// infoOverlayTrackID captures the track the info overlay was opened for
	// so the rendered fields stay stable while the underlying cursor moves.
	infoOverlayTrackID string

	// addingTracks is true while the inline "add tracks" search panel is open.
	addingTracks bool
	addInput     textinput.Model // search box inside the add-tracks panel
	addResults   []int           // indices into a.tracks that match addInput
	addCursor    int             // cursor in addResults
	addDelta     map[string]int  // net change per track: +1 added, -1 removed, 0 cancelled

	// overlayCreating is true while the add-to-playlist overlay shows its
	// inline "create playlist" input.  ovlNewTrackID remembers which track
	// should be added to the newly created playlist.
	overlayCreating bool
	ovlNewTrackID   string

	// ovlTrackID is the Track.ID the add-to-playlist overlay was opened for.
	// Confirm / new-playlist actions resolve the target from this ID so
	// cursor movement behind the overlay cannot redirect the add operation.
	ovlTrackID string

	// ovlTrackIDs holds the full ordered target list when the overlay was
	// opened for a whole group (library.add_group_to_playlist).  Non-empty
	// takes precedence over ovlTrackID; a single-track opening leaves it nil.
	ovlTrackIDs []string

	// ovlPlaylists is the cached playlist list used by overlayAddToPlaylist.
	// It is loaded when the overlay opens.
	ovlPlaylists []store.Playlist
	ovlPlCursor  int // cursor inside the overlay list (display row while filtered)

	// Add-to-playlist overlay search state.  ovlPlFiltered holds positions
	// into ovlPlaylists of the rows that pass ovlPlQuery; nil means the full
	// playlist list is shown.
	ovlPlFiltered []int
	ovlPlQuery    string
	// Display-only sort state of the add-to-playlist overlay (o / O / V).
	// Persisted to add_to_playlist_sort / add_to_playlist_sort_desc /
	// add_to_playlist_rev and restored at startup and on reopen.
	ovlSortOrder playlistListSortOrder
	ovlSortDesc  bool
	ovlSortRev   bool
	// ovlOrderCache holds the cached display order of ovlPlaylists (indices
	// into ovlPlaylists) and ovlOrderKey records the slice identity and sort
	// state it was built from; the cache is rebuilt whenever the key changes
	// or invalidateOvlPlaylistDisplayOrder is called.
	ovlOrderCache []int
	ovlOrderKey   ovlOrderCacheKey
	// ovlPlSelectedID carries the selected playlist across an overlay sort
	// change so the cursor can follow it after reordering.
	ovlPlSelectedID string

	// deletePlaylistID is the playlist ID for which the delete-confirm
	// overlay was opened.  Confirm/display resolve the target from this ID
	// so a list refresh or cursor change behind the overlay cannot delete or
	// display a different playlist.
	deletePlaylistID string
}

// QueueState holds the temporary play queue.  It is never persisted: quitting
// discards it.
type QueueState struct {
	ids     []string        // Track.ID values in play order
	skipped map[string]bool // queued IDs the user marked skipped (nil = none)
	cursor  int             // cursor inside the queue overlay (display index while filtered)

	// Queue overlay search state.  qFiltered holds positions into ids of the
	// queue entries that pass qQuery; nil means the whole queue is shown.
	qFiltered []int
	qQuery    string
	// qHideSkipped hides skipped entries from the queue overlay view while
	// active (combined with qQuery into qFiltered).
	qHideSkipped bool
	// qFavoritesOnly restricts the queue overlay view to favorite entries
	// while active (persisted to queue_favorites_only; combined with qQuery
	// and qHideSkipped into qFiltered).
	qFavoritesOnly bool

	// undoClear remembers the queue snapshot taken by the most recent
	// queue.clear so it can be restored within the undo window.
	undoClear *undoQueueClear

	// queueSortOrder is the independent sort cycle state of the queue
	// overlay (queue.sort).  It never affects the library sort order.
	queueSortOrder library.SortOrder
	// queueSortDesc reverses the queue overlay sort field.
	queueSortDesc bool
}

// undoQueueKind distinguishes the queue mutation captured by an undo
// snapshot: clearing the whole queue or removing a single entry.
type undoQueueKind int

const (
	undoQueueClearOp undoQueueKind = iota
	undoQueueRemoveOp
	undoQueueShuffleOp
	undoQueueMoveOp
	undoQueueSortOp
	// undoQueueEnqueueOp restores the queue before an enqueue (single track,
	// playlist or group) so u can take back a mistaken e/E press.
	undoQueueEnqueueOp
	// undoQueueDedupeOp restores the queue before a duplicate-ID removal.
	undoQueueDedupeOp
	// undoQueueReverseOp restores the queue before a full-order reversal.
	undoQueueReverseOp
	// undoQueuePruneOp restores the queue before missing entries are removed.
	undoQueuePruneOp
	// undoQueueSkipOp restores the skipped flags before h / H toggled one.
	undoQueueSkipOp
	// undoQueueDropPlayedOp restores the queue before entries up to the
	// playing track were dropped.
	undoQueueDropPlayedOp
	// undoQueueMissingLastOp restores the queue before missing entries were
	// moved to the end.
	undoQueueMissingLastOp
	// undoQueueRemoveSkippedOp restores the queue and skip markers before
	// skipped entries were removed.
	undoQueueRemoveSkippedOp
)

// undoQueueClear is the snapshot restored by queue.undo_clear: the full
// queue order and the real cursor index before the mutation.  For a remove
// snapshot expected holds the queue contents right after the removal so the
// undo only applies while the queue is still in that state.
type undoQueueClear struct {
	kind      undoQueueKind
	ids       []string
	expected  []string
	skipped   map[string]bool
	cursor    int
	expiresAt time.Time
}

// undoRecentKind identifies which destructive recent-history action the
// snapshot belongs to.
type undoRecentKind int

const (
	undoRecentClear undoRecentKind = iota
	undoRecentRemove
)

// undoRecentEntry is one history row captured for undo.
type undoRecentEntry struct {
	track    library.Track
	playedAt time.Time
}

// undoRecent is the snapshot restored by replay.undo: either the full history
// before a clear, or the single entry removed at index.  expected holds the
// track IDs right after the action so the undo only applies while the history
// is still in that state.
type undoRecent struct {
	kind      undoRecentKind
	entries   []undoRecentEntry
	index     int
	title     string
	expected  []string
	cursor    int
	expiresAt time.Time
}

// RecentState holds the recently-played history shown in the recent overlay.
// history is loaded from the store when the overlay opens and after a play.
type RecentState struct {
	recentTracks []library.Track // recent tracks, newest first
	recentTimes  []time.Time     // latest play time per recentTracks entry (parallel; zero = unknown)
	recentCursor int             // cursor inside the recent overlay (display index while filtered)
	recentLoaded bool            // true once history has been fetched
	undoRecent   *undoRecent     // 5-second undo snapshot for clear/remove

	// Recent overlay search state.  rFiltered holds positions into
	// recentTracks that pass rQuery; nil means the whole history is shown.
	rFiltered []int
	rQuery    string
	// recentDays limits the overlay to the last N UTC days (0 = all time).
	// recentWindow holds the positions in recentTracks that pass the window,
	// newest first; nil when recentDays == 0.
	recentDays   int
	recentWindow []int

	// recentSort is the overlay's display order cycle (replay.sort).  It is
	// reset to the default (recent first) when the overlay closes.
	recentSort recentSortOrder
	// recentSortDesc reverses the recent overlay display order (replay.sort_desc).
	recentSortDesc bool

	// rFavoritesOnly keeps only favorite tracks in the recent overlay
	// (F, persisted to recent_favorites_only).
	rFavoritesOnly bool

	// recentSortUndo is the 5-second undo snapshot for the last replay.sort
	// (pre-sort ID order and cursor).  It shares the undo slot with clear /
	// remove: the newest operation wins.
	recentSortUndo *undoOverlaySort
}

// undoTopPlayedKind identifies which destructive top-played action the
// snapshot belongs to.
type undoTopPlayedKind int

const (
	undoTopPlayedClear undoTopPlayedKind = iota
	undoTopPlayedRemove
)

// undoTopPlayed is the snapshot restored by top_played.undo_clear: either the
// full stats list before a clear, or the single entry removed at index.
// expected holds the track IDs right after the action so the undo only
// applies while the stats are still in that state.
type undoTopPlayed struct {
	kind      undoTopPlayedKind
	entries   []store.PlayStatEntry
	index     int
	title     string
	cursor    int
	expected  []string
	expiresAt time.Time
}

// TopPlayedState holds the most-played overlay loaded from cumulative play
// statistics.
type TopPlayedState struct {
	tpEntries   []store.PlayStatEntry
	tpCursor    int
	tpLoaded    bool
	tpFiltered  []int // positions into tpEntries passing tpQuery; nil = unfiltered
	tpQuery     string
	tpDays      int   // day window in UTC days (0 = all time)
	tpWindow    []int // positions into tpEntries passing tpDays; nil when tpDays == 0
	undoTopPlay *undoTopPlayed
	// tpSort is the overlay's display order cycle (top_played.sort).  It is
	// reset to the default (play count) when the overlay closes.
	tpSort topPlayedSortOrder
	// tpSortDesc reverses the top-played overlay display order.
	tpSortDesc bool

	// tpFavoritesOnly keeps only favorite tracks in the top-played overlay
	// (F, persisted to top_played_favorites_only).
	tpFavoritesOnly bool

	// tpSortUndo is the 5-second undo snapshot for the last top_played.sort.
	// It shares the undo slot with stats clear: the newest operation wins.
	tpSortUndo *undoOverlaySort
}

// DuplicatesState holds the duplicate report overlay computed from the
// in-memory library when the overlay opens.
type DuplicatesState struct {
	dupGroups   []library.DuplicateGroup
	dupCursor   int
	dupLoaded   bool
	dupFiltered []int // positions into dupGroups passing dupQuery; nil = unfiltered
	dupQuery    string
	dupOrder    []int // display order into dupGroups for dupSort; nil = identity
	dupSort     duplicatesSortOrder
	// dupSortDesc reverses the duplicate report display order.
	dupSortDesc bool
	// dupSortUndo is the 5-second undo snapshot for the last duplicates.sort
	// or duplicates.sort_desc action (pre/post display group keys and cursor).
	dupSortUndo *undoOverlaySort
	// dupFavoritesOnly keeps only duplicate groups with a favorite member
	// (F, persisted to duplicates_favorites_only).
	dupFavoritesOnly bool
	// dupRemoveArmedAt is when the first X of the remove-duplicates
	// confirmation was pressed; zero when the confirmation is not active.
	dupRemoveArmedAt time.Time
}

// ListeningStatsState holds the aggregated play-log statistics shown by the
// listening-statistics overlay (8 key).
type ListeningStatsState struct {
	// lsTopLimit is the configured Top-N cap for the listening-stats
	// rankings (listening_stats_top_limit; default 5).
	lsTopLimit int
	lsStats    store.ListeningStats
	lsLoaded   bool
	lsCursor   int // index into lsStats.TopTracks
	lsQuery    string
	lsDays     int // listening-statistics window in UTC days (0 = all time)
	// lsFavoritesOnly restricts the statistics to favorite tracks (F,
	// persisted to listening_stats_favorites_only).
	lsFavoritesOnly bool
	// lsRows and lsTracks are the raw play log and library snapshot loaded
	// when the overlay opens, kept so a search filter can re-aggregate in
	// memory.  Dropped when the overlay closes.
	lsRows   []store.PlayHistoryEntry
	lsTracks []library.Track
	// undoPlayLog is the 5-second undo snapshot for listening_stats.clear_playlog.
	undoPlayLog *undoPlayLog
}

// undoPlayLogKind distinguishes the listening-stats action an undo snapshot
// restores.
type undoPlayLogKind int

const (
	// undoPlayLogClear restores the whole play log cleared by C.
	undoPlayLogClear undoPlayLogKind = iota
	// undoPlayLogRemove restores the rows of one track removed by x.
	undoPlayLogRemove
)

// undoPlayLog is the snapshot restored by listening_stats.undo_clear: the
// loaded play-log rows before the action (before), the rows expected right
// after it (after, used to detect a changed log), the rows that were deleted
// and must be persisted back (removed), plus the cursor and scroll position.
type undoPlayLog struct {
	kind      undoPlayLogKind
	before    []store.PlayHistoryEntry
	after     []store.PlayHistoryEntry
	removed   []store.PlayHistoryEntry
	cursor    int
	scroll    int
	expiresAt time.Time
}

// undoOverlaySort snapshots a recent/top-played overlay sort so u can put
// the previous display order back within the undo window.
type undoOverlaySort struct {
	order     []string // track IDs in the order before the sort
	after     []string // track IDs in the order after the sort (validation)
	cursorID  string   // track selected before the sort
	expiresAt time.Time
}

// duplicatesSortOrder selects the display order of the duplicate report
// overlay. The default keeps library.DuplicateGroups identity order.
type duplicatesSortOrder int

const (
	duplicatesSortIdentity duplicatesSortOrder = iota
	duplicatesSortCount
	duplicatesSortQuality
	duplicatesSortOrderCount
)

// recentSortOrder selects the display order of the recently-played overlay.
type recentSortOrder int

const (
	recentSortRecent recentSortOrder = iota
	recentSortTitle
	recentSortArtist
	recentSortAlbum
	recentSortFormat
	recentSortYear
	recentSortDuration
	recentSortGenre
	recentSortRating
	recentSortOrderCount
)

// topPlayedSortOrder selects the display order of the most-played overlay.
type topPlayedSortOrder int

const (
	topPlayedSortCount topPlayedSortOrder = iota
	topPlayedSortTitle
	topPlayedSortArtist
	topPlayedSortAlbum
	topPlayedSortFormat
	topPlayedSortYear
	topPlayedSortDuration
	topPlayedSortGenre
	topPlayedSortRating
	topPlayedSortOrderCount
)

// parseWindowDays maps a persisted overlay window setting back to a day
// count.  Only the shared window presets are valid; missing, malformed or
// unlisted values fall back to 0 (all time).
func parseWindowDays(raw string) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0
	}
	for _, p := range windowPresets {
		if p == n {
			return n
		}
	}
	return 0
}

// windowDaysValue maps a window day count to its persisted setting value.
func windowDaysValue(days int) string {
	return strconv.Itoa(days)
}

// parseRecentSort maps a persisted recent_sort value back to an order.
func parseRecentSort(s string) recentSortOrder {
	switch s {
	case "title":
		return recentSortTitle
	case "artist":
		return recentSortArtist
	case "album":
		return recentSortAlbum
	case "format":
		return recentSortFormat
	case "year":
		return recentSortYear
	case "duration":
		return recentSortDuration
	case "genre":
		return recentSortGenre
	case "rating":
		return recentSortRating
	default:
		return recentSortRecent
	}
}

// recentSortValue maps a recentSortOrder to its persisted settings value.
func recentSortValue(o recentSortOrder) string {
	switch o {
	case recentSortTitle:
		return "title"
	case recentSortArtist:
		return "artist"
	case recentSortAlbum:
		return "album"
	case recentSortFormat:
		return "format"
	case recentSortYear:
		return "year"
	case recentSortDuration:
		return "duration"
	case recentSortGenre:
		return "genre"
	case recentSortRating:
		return "rating"
	default:
		return "recent"
	}
}

// parseTopPlayedSort maps a persisted top_played_sort value back to an order.
func parseTopPlayedSort(s string) topPlayedSortOrder {
	switch s {
	case "title":
		return topPlayedSortTitle
	case "artist":
		return topPlayedSortArtist
	case "album":
		return topPlayedSortAlbum
	case "format":
		return topPlayedSortFormat
	case "year":
		return topPlayedSortYear
	case "duration":
		return topPlayedSortDuration
	case "genre":
		return topPlayedSortGenre
	case "rating":
		return topPlayedSortRating
	default:
		return topPlayedSortCount
	}
}

// topPlayedSortValue maps a topPlayedSortOrder to its persisted value.
func topPlayedSortValue(o topPlayedSortOrder) string {
	switch o {
	case topPlayedSortTitle:
		return "title"
	case topPlayedSortArtist:
		return "artist"
	case topPlayedSortAlbum:
		return "album"
	case topPlayedSortFormat:
		return "format"
	case topPlayedSortYear:
		return "year"
	case topPlayedSortDuration:
		return "duration"
	case topPlayedSortGenre:
		return "genre"
	case topPlayedSortRating:
		return "rating"
	default:
		return "count"
	}
}

// parseDuplicatesSort maps a persisted duplicates_sort value back to an order.
func parseDuplicatesSort(s string) duplicatesSortOrder {
	switch s {
	case "count":
		return duplicatesSortCount
	case "quality":
		return duplicatesSortQuality
	default:
		return duplicatesSortIdentity
	}
}

// duplicatesSortValue maps a duplicatesSortOrder to its persisted value.
func duplicatesSortValue(o duplicatesSortOrder) string {
	switch o {
	case duplicatesSortCount:
		return "count"
	case duplicatesSortQuality:
		return "quality"
	default:
		return "identity"
	}
}

// LyricsState holds the lyrics for the currently playing track.
// It is embedded in App and accessed via a.lines, a.activeIdx, etc.
type LyricsState struct {
	lines         []lyrics.Line   // parsed LRC lines sorted by timestamp; nil = no lyrics
	activeIdx     int             // index of the currently highlighted line (-1 = none)
	prevActiveIdx int             // activeIdx from the previous tick, for change detection
	trackID       string          // Track.ID for which lines was loaded (stale-check)
	provider      lyrics.Provider // chain of local + online providers; set in NewApp
	lyricsLoading bool            // true while a background fetch is in-flight
	// lyricsOnline controls whether the lyrics provider chain includes the
	// cached lrclib.net online fallback (settings key lyrics_online).
	lyricsOnline bool
	synced       bool          // true when at least one line has a non-zero timestamp
	offset       time.Duration // per-track timing offset; positive delays lyrics
	maxTextW     int           // widest lyric line, computed once per load

	// lyricsGen is a monotonic generation counter incremented by
	// clearLyricsState whenever the per-track lyrics state is reset (track
	// change, stop, removal, playback end).  Lyrics requests capture the
	// generation they started under; responses from an older generation are
	// discarded so cancelled requests cannot clear or overwrite current lyrics.
	lyricsGen uint64

	// Manual browse state (fullscreen lyrics panel only).
	//
	// browseCenterIdx is the absolute index of the line pinned at the centre
	// of the visible window.  -1 means "follow playback" (centre = activeIdx).
	// Once set by ↑/↓ it does NOT move with activeIdx — the playing line
	// scrolls past independently while the cursor stays put.
	//
	// browseTicks counts tickInterval ticks since the last manual scroll.
	// When browseTicks reaches browseFadeOutTicks, browseExpired is set to
	// true.  The cursor is NOT immediately reset; instead, the next time
	// activeIdx advances to a new line, the cursor smoothly snaps back to
	// follow playback by clearing browseCenterIdx.
	browseCenterIdx int
	browseTicks     int
	browseExpired   bool
}
