package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

// ── View ─────────────────────────────────────────────────────────────────────

// tickInterval is the period between progress-refresh ticks.
// It is also the time unit for browseFadeOutTicks in actions.go.
const tickInterval = 500 * time.Millisecond

// view represents the top-level screen being shown.
type view int

const (
	viewNormal     view = iota // Two-panel: track list + mini player
	viewFullscreen             // Full-screen player + lyrics
)

// ── Library browsing ─────────────────────────────────────────────────────────

// libraryView selects the grouping of the Local tab.
type libraryView int

const (
	libraryViewTracks  libraryView = iota // flat track list
	libraryViewAlbums                     // album groups
	libraryViewArtists                    // artist groups
	libraryViewGenres                     // genre groups
	libraryViewCount                      // sentinel — must be last
)

// trackGroup is one album or artist row in a grouped library view.
type trackGroup struct {
	Key      string
	Title    string
	Subtitle string
	IDs      []string
}

// groupRef identifies the group currently drilled into.
type groupRef struct {
	kind libraryView
	key  string
	ids  map[string]bool
}

// ── Settings overlay fields ───────────────────────────────────────────────────

// settingsField identifies the active input field in the settings overlay.
// The numeric values are used as the settingsActive index; the order determines
// the settings field navigation order.
type settingsField int

const (
	settingsFieldMusicDir         settingsField = iota // music library directory input
	settingsFieldChipOpts                              // p2chip options input
	settingsFieldLanguage                              // language toggle (no text input)
	settingsFieldFormat                                // format preference toggle (no text input)
	settingsFieldIconSet                               // icon set toggle (no text input)
	settingsFieldTheme                                 // UI colour theme toggle (no text input)
	settingsFieldRightMode                             // right panel mode toggle (player / lyrics)
	settingsFieldCollapsed                             // collapse right panel toggle (on / off)
	settingsFieldSort                                  // local library sort order cycle
	settingsFieldOnlineLyrics                          // online lyrics fallback on / off
	settingsFieldReplayGain                            // ReplayGain mode cycle (off / track / album)
	settingsFieldResumeMemory                          // per-track resume positions on / off
	settingsFieldEQ                                    // equalizer preset cycle
	settingsFieldSeekStep                              // seek distance cycle
	settingsFieldVolumeStep                            // volume step cycle
	settingsFieldRecentPlays                           // recent plays limit cycle
	settingsFieldPlaybackSpeed                         // playback speed preset cycle
	settingsFieldLSTopLimit                            // listening-stats top list limit cycle
	settingsFieldLyricsOffsetStep                      // lyrics offset step cycle
	settingsFieldCount                                 // sentinel — must be last
)

// ── Right panel mode ─────────────────────────────────────────────────────────

// rightPanelMode controls the content shown in the right mini-player panel
// when the normal view is active and the panel is not collapsed.
type rightPanelMode int

const (
	rightPanelPlayer rightPanelMode = iota // default: cover art + single lyric line + controls
	rightPanelLyrics                       // scrolling lyrics panel (same as fullscreen) + controls
)

// rightPanelModeKey returns the settings-DB string for a rightPanelMode value.
func rightPanelModeKey(m rightPanelMode) string {
	switch m {
	case rightPanelLyrics:
		return "lyrics"
	default:
		return "player"
	}
}

// parseRightPanelMode converts a DB string back to a rightPanelMode value.
// Unknown or empty strings map to rightPanelPlayer (the default).
func parseRightPanelMode(s string) rightPanelMode {
	switch s {
	case "lyrics":
		return rightPanelLyrics
	default:
		return rightPanelPlayer
	}
}

// settingsRow identifies one row of the settings overlay body.  The render
// path and keyboard navigation both derive positions from settingsBodyPlan,
// so adding or moving a row cannot silently desynchronise them.
type settingsRow int

const (
	settingsRowBlank settingsRow = iota
	settingsRowSectionLib
	settingsRowDir
	settingsRowReload
	settingsRowSectionChip
	settingsRowOpts
	settingsRowOptsHint
	settingsRowOptsEx
	settingsRowSectionLang
	settingsRowLang
	settingsRowSectionFmt
	settingsRowFmt
	settingsRowSectionIcon
	settingsRowIcon
	settingsRowTheme
	settingsRowSectionUI
	settingsRowRightMode
	settingsRowCollapsed
	settingsRowSort
	settingsRowOnlineLyrics
	settingsRowReplayGain
	settingsRowResumeMemory
	settingsRowEQ
	settingsRowSeekStep
	settingsRowVolumeStep
	settingsRowRecentPlays
	settingsRowPlaybackSpeed
	settingsRowLSTopLimit
	settingsRowLyricsOffsetStep
)

var settingsBodyPlan = []settingsRow{
	settingsRowBlank,
	settingsRowSectionLib,
	settingsRowBlank,
	settingsRowDir,
	settingsRowReload,
	settingsRowBlank,
	settingsRowSectionChip,
	settingsRowBlank,
	settingsRowOpts,
	settingsRowBlank,
	settingsRowOptsHint,
	settingsRowOptsEx,
	settingsRowBlank,
	settingsRowSectionLang,
	settingsRowBlank,
	settingsRowLang,
	settingsRowBlank,
	settingsRowSectionFmt,
	settingsRowBlank,
	settingsRowFmt,
	settingsRowBlank,
	settingsRowSectionIcon,
	settingsRowBlank,
	settingsRowIcon,
	settingsRowTheme,
	settingsRowBlank,
	settingsRowSectionUI,
	settingsRowBlank,
	settingsRowRightMode,
	settingsRowCollapsed,
	settingsRowSort,
	settingsRowOnlineLyrics,
	settingsRowReplayGain,
	settingsRowResumeMemory,
	settingsRowEQ,
	settingsRowSeekStep,
	settingsRowVolumeStep,
	settingsRowRecentPlays,
	settingsRowPlaybackSpeed,
	settingsRowLSTopLimit,
	settingsRowLyricsOffsetStep,
}

// settingsFieldRows returns the body row index of each settings field.
func settingsFieldRows() [settingsFieldCount]int {
	var rows [settingsFieldCount]int
	for i, row := range settingsBodyPlan {
		switch row {
		case settingsRowDir:
			rows[settingsFieldMusicDir] = i
		case settingsRowOpts:
			rows[settingsFieldChipOpts] = i
		case settingsRowLang:
			rows[settingsFieldLanguage] = i
		case settingsRowFmt:
			rows[settingsFieldFormat] = i
		case settingsRowIcon:
			rows[settingsFieldIconSet] = i
		case settingsRowTheme:
			rows[settingsFieldTheme] = i
		case settingsRowRightMode:
			rows[settingsFieldRightMode] = i
		case settingsRowCollapsed:
			rows[settingsFieldCollapsed] = i
		case settingsRowSort:
			rows[settingsFieldSort] = i
		case settingsRowOnlineLyrics:
			rows[settingsFieldOnlineLyrics] = i
		case settingsRowReplayGain:
			rows[settingsFieldReplayGain] = i
		case settingsRowResumeMemory:
			rows[settingsFieldResumeMemory] = i
		case settingsRowEQ:
			rows[settingsFieldEQ] = i
		case settingsRowSeekStep:
			rows[settingsFieldSeekStep] = i
		case settingsRowVolumeStep:
			rows[settingsFieldVolumeStep] = i
		case settingsRowRecentPlays:
			rows[settingsFieldRecentPlays] = i
		case settingsRowPlaybackSpeed:
			rows[settingsFieldPlaybackSpeed] = i
		case settingsRowLSTopLimit:
			rows[settingsFieldLSTopLimit] = i
		case settingsRowLyricsOffsetStep:
			rows[settingsFieldLyricsOffsetStep] = i
		}
	}
	return rows
}

// ── Icon set serialisation ────────────────────────────────────────────────────

// iconSetKey returns the settings-DB string for an iconSet value.
func iconSetKey(s iconSet) string {
	switch s {
	case iconSetEmoji:
		return "emoji"
	case iconSetPlain:
		return "plain"
	default:
		return "nerd"
	}
}

// parseIconSet converts a DB string back to an iconSet value.
// Unknown or empty strings map to iconSetNerdFont (the default).
func parseIconSet(s string) iconSet {
	switch s {
	case "emoji":
		return iconSetEmoji
	case "plain":
		return iconSetPlain
	default:
		return iconSetNerdFont
	}
}

// iconSetDisplayLabel returns a short localised label for the given iconSet,
// used in the Settings overlay value column.
func iconSetDisplayLabel(s iconSet) string {
	switch s {
	case iconSetEmoji:
		return T("icon_set_emoji")
	case iconSetPlain:
		return T("icon_set_plain")
	default:
		return T("icon_set_nerd")
	}
}

// ── Overlay ───────────────────────────────────────────────────────────────────

// overlay is a modal layer drawn on top of the current view.
type overlay int

const (
	overlayNone                 overlay = iota
	overlayHelp                         // ? key
	overlayHelpSearch                   // / inside the help overlay — filter help rows
	overlaySettingsSearch               // / inside the settings overlay — filter fields
	overlaySearch                       // / key
	overlayInfo                         // i key — track detail
	overlaySettings                     // , key — settings
	overlayAddToPlaylist                // a key in Library tab — add cursor track to a playlist
	overlayAddToPlaylistSearch          // / inside the add-to-playlist overlay — filter playlists
	overlayDeletePlaylist               // d key in Playlist list — confirm delete
	overlayQueue                        // Q key — temporary play queue
	overlayRecent                       // 5 key — recently played history
	overlayQueueSearch                  // / inside the queue overlay — filter the queue
	overlayRecentSearch                 // / inside the recent overlay — filter history
	overlayTopPlayed                    // 6 key — most played tracks
	overlayTopPlayedSearch              // / inside the top-played overlay — filter stats
	overlayDuplicates                   // 7 key — duplicate report
	overlayDuplicatesSearch             // / inside the duplicate report — filter groups
	overlayListeningStats               // 8 key — listening statistics
	overlayListeningStatsSearch         // / inside listening stats — filter by track query
)

// ── Tab ───────────────────────────────────────────────────────────────────────

// tabID identifies the active top-level tab.
type tabID int

const (
	tabPlaylist tabID = iota // playlist management
	tabLocal                 // local music library
	tabCount                 // sentinel — must be the last constant
)

// ── Playlist navigation ───────────────────────────────────────────────────────

// playlistDepth controls which level of the playlist tab is shown.
type playlistDepth int

const (
	playlistDepthList   playlistDepth = iota // top level: list of all playlists
	playlistDepthTracks                      // drill-down: tracks inside one playlist
)

// playlistInputMode identifies the purpose of the inline text-input box.
type playlistInputMode int

const (
	playlistInputNone   playlistInputMode = iota // no input active
	playlistInputCreate                          // creating a new playlist
	playlistInputRename                          // renaming the selected playlist
	playlistInputImport                          // importing an M3U file path
)

// ── Play mode ────────────────────────────────────────────────────────────────

// playMode controls how the next track is chosen when the current one ends.
type playMode int

const (
	playModeSequential playMode = iota // play list top-to-bottom, stop at end
	playModeLoop                       // repeat list indefinitely
	playModeSingle                     // repeat current track
	playModeRandom                     // pick a random next track
	playModeWeighted                   // pick by play-count and favourite weight
	playModeCount                      // sentinel — must be the last constant
)

// clampPlayMode keeps m inside the valid playMode range, falling back to
// playModeSequential for values restored from corrupted or outdated storage.
func clampPlayMode(m playMode) playMode {
	if m < 0 || m >= playModeCount {
		return playModeSequential
	}
	return m
}

// clampRetroIdx keeps idx inside the valid Lo-Fi preset range (0 = off).
func clampRetroIdx(idx int) int {
	if idx < 0 || idx >= audio.RetroPresetCount {
		return 0
	}
	return idx
}

// ── Format preference ─────────────────────────────────────────────────────────

// formatPreference controls which format versions of a track are shown in the
// library when multiple copies exist in different formats (e.g. both .mp3 and
// .flac for the same album).
type formatPreference int

const (
	// formatPrefAll shows every file regardless of format (default).
	// No deduplication is applied; the user sees all copies.
	formatPrefAll formatPreference = iota

	// formatPrefLosslessFirst deduplicates tracks that share the same
	// (artist, album, title) triple.  For each group, only the highest-quality
	// format version is retained (FLAC > WAV > OGG > MP3).  If only a lossy
	// copy exists it is still shown.
	formatPrefLosslessFirst

	// formatPrefLosslessOnly shows only lossless tracks (FLAC, WAV).
	// Lossy-only tracks (MP3, OGG) are hidden entirely.
	formatPrefLosslessOnly

	// formatPrefMP3Only shows only MP3 tracks.
	formatPrefMP3Only

	formatPrefCount // sentinel — must be the last constant
)

// formatPrefLabel returns a short display label for a formatPreference value.
func formatPrefLabel(p formatPreference) string {
	switch p {
	case formatPrefLosslessFirst:
		return T("fmt_pref_lossless_first")
	case formatPrefLosslessOnly:
		return T("fmt_pref_lossless_only")
	case formatPrefMP3Only:
		return T("fmt_pref_mp3_only")
	default:
		return T("fmt_pref_all")
	}
}

// formatPrefKey returns the settings-DB string for a formatPreference value.
func formatPrefKey(p formatPreference) string {
	switch p {
	case formatPrefLosslessFirst:
		return "lossless_first"
	case formatPrefLosslessOnly:
		return "lossless_only"
	case formatPrefMP3Only:
		return "mp3_only"
	default:
		return "all"
	}
}

// parseFormatPref converts a DB string back to a formatPreference value.
// Unknown strings map to formatPrefAll.
func parseFormatPref(s string) formatPreference {
	switch s {
	case "lossless_first":
		return formatPrefLosslessFirst
	case "lossless_only":
		return formatPrefLosslessOnly
	case "mp3_only":
		return formatPrefMP3Only
	default:
		return formatPrefAll
	}
}

// ── Library sort order ────────────────────────────────────────────────────────

// sortOrderLabel returns the localised display label for a sort order.
func sortOrderLabel(o library.SortOrder) string {
	switch o {
	case library.SortTitle:
		return T("sort_title")
	case library.SortAlbum:
		return T("sort_album")
	case library.SortYear:
		return T("sort_year")
	case library.SortDuration:
		return T("sort_duration")
	case library.SortFormat:
		return T("sort_format")
	case library.SortRecentlyAdded:
		return T("sort_recently_added")
	case library.SortGenre:
		return T("sort_genre")
	case library.SortPlayCount:
		return T("sort_plays")
	case library.SortRating:
		return T("sort_rating")
	case library.SortLastPlayed:
		return T("sort_last_played")
	default:
		return T("sort_artist_album")
	}
}

// ── Tea messages ─────────────────────────────────────────────────────────────

// tickMsg is fired every 500 ms to refresh the progress bar.
type tickMsg time.Time

// trackDoneMsg is sent by the audio player when a track ends naturally.
type trackDoneMsg struct{}

// scanDoneMsg carries the result of a background library scan.
type scanDoneMsg struct {
	tracks []library.Track
	err    error
	// statusMsg, when non-empty, overrides the default reload status line
	// (used by the prune-missing action to report its summary).
	statusMsg string
}

// playResultMsg is returned after a play attempt.
// track is nil on error.  The position in the filtered list is intentionally
// not included — the UI layer resolves position from track.ID on the Update
// path, so the message is stable across filter changes that occur between
// the Cmd goroutine launch and the message delivery.
type playResultMsg struct {
	track *library.Track
	err   error
	// trackID is the ID of the track that was attempted (set on failure so
	// the auto-advance failure chain can remember it).
	trackID string
	// auto is true when the play came from automatic advancement
	// (playback.next, track end, queue consumption).  Failed automatic
	// plays skip to the next candidate; manual plays keep their error.
	auto bool
}

// trackStatsLoadedMsg carries the cumulative play statistics for a track,
// fetched when the track-info overlay opens.
type trackStatsLoadedMsg struct {
	trackID        string
	stats          store.PlayStat
	history        store.PlayHistorySummary
	playlists      []string
	resumeMs       int64
	lyricsOffsetMs int64
}

// noopMsg is returned by Cmds that have no state to communicate.
// Never return nil from a tea.Cmd — it causes a panic.
type noopMsg struct{}

// playbackEndedMsg is sent when Sequential mode reaches the end of the list
// and playback should stop completely.
type playbackEndedMsg struct{}

// playlistsLoadedMsg carries the result of loading all playlists from the DB.
type playlistsLoadedMsg struct {
	playlists  []store.Playlist
	err        error
	successMsg string // optional status-bar message shown on success
	// focusPlaylistID, when non-empty, makes the handler keep the cursor on
	// this playlist after the list is replaced (used after reordering).
	focusPlaylistID string
	// deletedSnapshot, when non-nil, arms the playlist-delete undo snapshot
	// after a successful deletion.
	deletedSnapshot *store.PlaylistSnapshot
	// restoreListCursorSet positions the playlist list cursor at
	// restoreListCursor (a full-list index) after the list is replaced; used
	// by list reverse undo.
	restoreListCursorSet bool
	restoreListCursor    int
}

// playlistTracksLoadedMsg carries the tracks for one playlist.
type playlistTracksLoadedMsg struct {
	playlistID string
	tracks     []library.Track
	count      int
	duplicate  bool
	err        error
}

// ratingChangedMsg is sent after cmdSetRating writes a track's star rating.
type ratingChangedMsg struct {
	trackID string
	rating  int
}

// playCountsDirtyMsg is sent after a successful play has been recorded so
// the App can refresh its cached play counts when an order or mode uses them.
type playCountsDirtyMsg struct{}

// favoriteChangedMsg is sent after a Like/Unlike operation completes.
// isFavorite is the new state after the toggle.
// trackTitle carries the display title of the toggled track for the status chip.
type favoriteChangedMsg struct {
	trackID    string
	trackTitle string
	isFavorite bool
}

// favoritesGroupChangedMsg is sent after a listening-stats group-row Like
// toggles every member track in Favorites. ids lists the tracks whose
// membership changed; favorite is the new membership state.
type favoritesGroupChangedMsg struct {
	ids      []string
	favorite bool
	changed  int
	label    string
}

// chip8DoneMsg is sent by the background goroutine that runs p2chip.
// On success chipPath holds the converted mp3 path; err is non-nil on failure.
type chip8DoneMsg struct {
	gen        uint64 // chipGen captured when the conversion started
	originPath string // Track.Path of the source file
	chipPath   string // path to the generated 8-bit mp3
	err        error
}

// chipCrossfadeDoneMsg is sent after a chip-mode crossfade (on or off) completes.
// chipMode is the new desired state: true = now playing 8-bit, false = back to original.
// err is non-nil when the crossfade could not open the target stream; the
// previous playback state is then left untouched.
type chipCrossfadeDoneMsg struct {
	gen      uint64 // chipGen captured when the crossfade started
	chipMode bool
	err      error
}

// lyricsLoadedMsg is sent by cmdLoadLyrics when lyrics have been fetched.
// lines is nil when no lyrics are available (not an error).
// err is non-nil when the fetch itself failed; the UI should handle it
// gracefully (e.g. display "No lyrics" rather than crashing).
type lyricsLoadedMsg struct {
	gen     uint64 // lyricsGen captured when the request started
	trackID string
	lines   []lyrics.Line
	offset  time.Duration
	err     error
}

// tick fires a tickMsg after tickInterval.
func tick() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
