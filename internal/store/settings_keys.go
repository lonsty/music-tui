package store

// Settings key constants used throughout the application.
// Using named constants prevents typos and makes rename-safe.
const (
	// KeyMusicDir is the root directory of the local music library.
	KeyMusicDir = "music_dir"
	// KeyVolume is the playback volume level [0.0, 2.0].
	KeyVolume = "volume"
	// KeyPlayMode is the current play mode (sequential/loop/single/random).
	KeyPlayMode = "play_mode"
	// KeyRetroIdx is the retro effect preset index.
	KeyRetroIdx = "retro_idx"
	// KeyLastTrackID is the stable ID (sha256-derived hex) of the last played track.
	KeyLastTrackID = "last_track_id"
	// KeyLastPositionMs is the playback position in milliseconds of the last track.
	KeyLastPositionMs = "last_position_ms"
	// KeyWasPlaying indicates whether the player was active at last exit.
	// Use ValWasPlayingYes / ValWasPlayingNo to read and write this value.
	KeyWasPlaying = "was_playing"
	// KeyChip8Options holds extra CLI options forwarded to p2chip.
	KeyChip8Options = "chip8_options"
	// KeyLanguage stores the UI display language.
	// Use ValLanguageEN / ValLanguageZH to read and write this value.
	KeyLanguage = "language"
	// KeyFormatPreference stores the audio format display preference.
	// Valid values are defined by the formatPreference enum in the tui package.
	KeyFormatPreference = "format_preference"
	// KeyRightCollapsed stores whether the right player panel is collapsed.
	// Use ValRightCollapsed / ValRightExpanded to read and write this value.
	KeyRightCollapsed = "right_collapsed"
	// KeyRightPanelMode stores the right panel display mode.
	// Valid values are defined by the rightPanelMode enum in the tui package.
	KeyRightPanelMode = "right_panel_mode"
	// KeyIconSet stores the icon rendering style.
	// Valid values are defined by the iconSet enum in the tui package.
	// Absent or unknown values default to ValIconSetNerdFont.
	KeyIconSet = "icon_set"
	// KeyResumeMemory toggles per-track resume positions ("on" / "off";
	// missing means on).
	KeyResumeMemory = "resume_memory"
	// KeyEQPreset stores the equalizer preset (flat, bass, treble, vocal,
	// rock).  Absent or unknown values default to flat.
	KeyEQPreset      = "eq_preset"
	KeyPlaybackSpeed = "playback_speed"
	// KeyRecentPlaysLimit stores how many recent plays the track-info
	// views load (default 5, clamped to 1..20).
	KeyRecentPlaysLimit = "recent_plays_limit"
	// KeySeekStep stores the seek distance in seconds for < and > (default 5).
	KeySeekStep = "seek_step"
	// KeyVolumeStep stores the volume step as a decimal string (default 0.10).
	KeyVolumeStep = "volume_step"
	// KeyLyricsOffsetStep stores the lyrics offset adjustment step in
	// milliseconds (default 500, clamped to 50..5000).
	KeyLyricsOffsetStep = "lyrics_offset_step"
	// ValResumeMemoryOn / ValResumeMemoryOff are the values for KeyResumeMemory.
	ValResumeMemoryOn  = "on"
	ValResumeMemoryOff = "off"
	// KeyTheme stores the UI colour theme (Catppuccin flavor).
	// Absent or unknown values default to ValThemeMocha.
	KeyTheme = "theme"
	// KeyReplayGainMode stores the ReplayGain mode (off, track, album).
	// Absent or unknown values default to ValReplayGainOff.
	KeyReplayGainMode = "replay_gain_mode"
	// KeyLastActiveTab stores the numeric tabID of the last used tab.
	// It is written on every tab switch and restored on startup.
	KeyLastActiveTab = "last_active_tab"
	// KeyPlaylistDepth stores the depth within the Playlist tab.
	// "list" or "tracks".  Written on exit, restored on startup.
	KeyPlaylistDepth = "playlist_depth"
	// KeyPlaylistCursor stores the listCursor position in the playlist view.
	KeyPlaylistCursor = "playlist_cursor"
	// KeyPlaylistTrackCursor stores the trackCursor position within a playlist's track list.
	KeyPlaylistTrackCursor = "playlist_track_cursor"
	// KeyPlaylistID stores the currently open playlist ID when depth == tracks.
	KeyPlaylistID = "playlist_id"
	// KeyLocalCursor stores the Local tab list cursor position (filtered index).
	KeyLocalCursor = "local_cursor"
	// KeySortOrder stores the local library sort order.
	// Valid values are defined by library.SortOrderKey.
	KeySortOrder = "sort_order"
	// KeyQueueIDs stores the play queue as a JSON array of track IDs.
	KeyQueueIDs = "queue_ids"
	// KeyQueueSkipped stores the queued track IDs flagged skipped as a JSON
	// array.  Cleared when the queue is emptied.
	KeyQueueSkipped = "queue_skipped"
	// KeyQueueHideSkipped stores whether the queue overlay hides skipped
	// entries ("1" on, anything else off; missing means off).
	KeyQueueHideSkipped = "queue_hide_skipped"
	// KeyQueueFavoritesOnly stores whether the queue overlay shows only
	// favorite entries ("1" on, anything else off; missing means off).
	KeyQueueFavoritesOnly = "queue_favorites_only"
	// KeyRecentFavoritesOnly stores whether the recently-played overlay shows
	// only favorite entries ("1" on, anything else off; missing means off).
	KeyRecentFavoritesOnly = "recent_favorites_only"
	// KeyTopPlayedFavoritesOnly stores whether the most-played overlay shows
	// only favorite entries ("1" on, anything else off; missing means off).
	KeyTopPlayedFavoritesOnly = "top_played_favorites_only"
	// KeyDuplicatesFavoritesOnly stores whether the duplicate-report overlay
	// shows only groups with a favorite member ("1" on, anything else off;
	// missing means off).
	KeyDuplicatesFavoritesOnly = "duplicates_favorites_only"
	// KeyListeningStatsFavoritesOnly stores whether the listening-statistics
	// overlay counts only favorite tracks ("1" on, anything else off; missing
	// means off).
	KeyListeningStatsFavoritesOnly = "listening_stats_favorites_only"
	// KeyLyricsOffsetPrefix is the prefix for per-track lyrics timing offsets,
	// stored in milliseconds.  Append the Track.ID to form the full key.
	KeyLyricsOffsetPrefix = "lyrics_offset."
	// KeyLyricsOnline toggles the online lyrics fallback ("1" on, "0" off;
	// missing means on).
	KeyLyricsOnline = "lyrics_online"
	// KeySearchHistory stores committed search queries as a JSON array of
	// strings, newest first (see DecodeSearchHistory / EncodeSearchHistory).
	KeySearchHistory = "search_history"
	// KeyPlaylistSortOrder stores the playlist track-level sort field
	// (library.SortOrderKey values).
	KeyPlaylistSortOrder = "playlist_sort_order"
	// KeyPlaylistSortDesc stores whether the playlist track-level sort runs
	// in reverse ("1" yes / "0" no).
	KeyPlaylistSortDesc = "playlist_sort_desc"
	// KeyQueueSortOrder stores the queue overlay sort field.
	KeyQueueSortOrder = "queue_sort_order"
	// KeyQueueSortDesc stores whether the queue overlay sort runs in reverse.
	KeyQueueSortDesc = "queue_sort_desc"
	// KeyPlaylistListSort stores the playlist-list sort field
	// (default, name, tracks, duration, added).
	KeyPlaylistListSort = "playlist_list_sort"
	// KeyRecentSort / KeyRecentSortDesc persist the recently-played overlay
	// sort field and direction.
	KeyRecentSort     = "recent_sort"
	KeyRecentSortDesc = "recent_sort_desc"
	// KeyTopPlayedSort / KeyTopPlayedSortDesc persist the most-played overlay
	// sort field and direction.
	KeyTopPlayedSort     = "top_played_sort"
	KeyTopPlayedSortDesc = "top_played_sort_desc"
	// KeyLocalAddedWindowDays persists the Local library recently-added window
	// (N cycle) in days; 0 means all time.
	KeyLocalAddedWindowDays = "local_added_window_days"
	// KeyRecentDays / KeyTopPlayedDays / KeyListeningStatsDays persist the
	// time-window preset (days) of the recent, most-played and listening-stats
	// overlays; 0 means all time.
	KeyRecentDays         = "recent_days"
	KeyTopPlayedDays      = "top_played_days"
	KeyListeningStatsDays = "listening_stats_days"
	// KeyDuplicatesSort / KeyDuplicatesSortDesc persist the duplicate-report
	// overlay sort field and direction.
	KeyDuplicatesSort     = "duplicates_sort"
	KeyDuplicatesSortDesc = "duplicates_sort_desc"
	// KeyAddOvlSort / KeyAddOvlSortDesc / KeyAddOvlRev persist the
	// add-to-playlist overlay display sort field, descending flag and reverse
	// flag (display-only; the saved playlist order is never rewritten).
	KeyAddOvlSort     = "add_to_playlist_sort"
	KeyAddOvlSortDesc = "add_to_playlist_sort_desc"
	KeyAddOvlRev      = "add_to_playlist_rev"
	// KeyPlaylistListSortDesc stores whether the playlist-list sort runs in
	// reverse.
	KeyPlaylistListSortDesc = "playlist_list_sort_desc"
	// KeySortDesc stores whether the Local library sort order runs in reverse
	// ("1" on, anything else off; missing means off).
	KeySortDesc = "sort_desc"
	// KeyFavoritesOnly stores whether the Local library view shows only
	// Favorites tracks ("1" on, anything else off; missing means off).
	KeyFavoritesOnly = "favorites_only"
	// KeyPlaylistFavoritesOnly stores whether the playlist track level shows
	// only Favorites tracks ("1" on, anything else off; missing means off).
	// Independent of KeyFavoritesOnly.
	KeyPlaylistFavoritesOnly = "playlist_favorites_only"
	// KeyListeningStatsTopLimit stores the number of entries in each
	// listening-stats ranking (1..50, default 5).
	KeyListeningStatsTopLimit = "listening_stats_top_limit"
	// KeyPlaylistListMissingOnly stores whether the playlist list shows only
	// playlists with missing tracks ("1" on, anything else off; missing means
	// off).  Independent of the favorites-only and sort settings.
	KeyPlaylistListMissingOnly = "playlist_list_missing_only"
	// KeyLocalView stores the Local library browsing level: "tracks",
	// "albums", "artists" or "genres" (missing or unknown means "tracks").
	KeyLocalView = "local_view"
)

// Settings value constants for the lyrics_online toggle.
const (
	ValLyricsOnlineYes = "1"
	ValLyricsOnlineNo  = "0"
)

// Settings value constants for the favorites-only library filter.
const (
	// ValFavoritesOnlyYes / ValFavoritesOnlyNo are the two states for KeyFavoritesOnly.
	ValFavoritesOnlyYes = "1"
	ValFavoritesOnlyNo  = "0"
	// ValSortDescYes / ValSortDescNo are the two states for KeySortDesc.
	ValSortDescYes = "1"
	ValSortDescNo  = "0"
)

// Settings value constants for keys with a fixed set of valid values.
// Grouping values alongside their keys prevents scattered string literals.
const (
	// ValWasPlayingYes / ValWasPlayingNo are the two states for KeyWasPlaying.
	ValWasPlayingYes = "yes"
	ValWasPlayingNo  = "no"

	// ValLanguageEN / ValLanguageZH are the two states for KeyLanguage.
	ValLanguageEN = "en"
	ValLanguageZH = "zh"

	// ValRightCollapsed / ValRightExpanded are the two states for KeyRightCollapsed.
	ValRightCollapsed = "collapsed"
	ValRightExpanded  = "expanded"

	// ValLocalViewTracks / Albums / Artists / Genres are the values for KeyLocalView.
	ValLocalViewTracks  = "tracks"
	ValLocalViewAlbums  = "albums"
	ValLocalViewArtists = "artists"
	ValLocalViewGenres  = "genres"

	// ValIconSetNerdFont / ValIconSetEmoji / ValIconSetPlain are the three
	// states for KeyIconSet.
	ValIconSetNerdFont = "nerd"
	ValIconSetEmoji    = "emoji"
	ValIconSetPlain    = "plain"

	// ValThemeMocha / ValThemeMacchiato / ValThemeFrappe / ValThemeLatte are
	// the four values for KeyTheme.
	ValThemeMocha     = "mocha"
	ValThemeMacchiato = "macchiato"
	ValThemeFrappe    = "frappe"
	ValThemeLatte     = "latte"

	// ValReplayGainOff / ValReplayGainTrack / ValReplayGainAlbum are the three
	// states for KeyReplayGainMode.
	ValReplayGainOff   = "off"
	ValReplayGainTrack = "track"
	ValReplayGainAlbum = "album"
)
