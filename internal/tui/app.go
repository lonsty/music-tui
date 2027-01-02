// Package tui implements the Bubble Tea application for music-tui.
package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/store"
)

// App is the root Bubble Tea model.
type App struct {
	player   *audio.Player
	st       *store.Store // persistent database (may be nil for tests)
	musicDir string       // current music library root

	// session holds the state loaded from the DB at startup; it is consumed
	// by cmdRestoreSession on the first Init tick and then zeroed out.
	session *SessionState

	// Embed functional sub-models for clean grouping.
	// All fields remain accessible directly on *App (e.g. a.volume, a.cursor).
	PlaybackState
	LibraryState
	FavoriteState
	ChipState
	LyricsState
	PlaylistState
	OverlayState
	QueueState
	RecentState
	TopPlayedState
	DuplicatesState
	ListeningStatsState

	// ── Search ───────────────────────────────────────────────────────────────
	searchInput textinput.Model
	// searchHistory is the per-session ring of committed queries (newest
	// first, de-duplicated); searchHistIdx is -1 while editing the draft and
	// 0..len-1 while browsing, with searchHistDraft holding the draft text.
	searchHistory   []string
	searchHistIdx   int
	searchHistDraft string
	// savedLocalQuery holds the Local tab's query while the Playlist tab is
	// active, because the shared searchInput is reused for playlist search.
	savedLocalQuery string

	// ── Settings overlay ─────────────────────────────────────────────────────
	settingsInput  textinput.Model // p2chip options
	musicDirInput  textinput.Model // music library directory
	settingsActive settingsField   // active field in the settings overlay

	// ── Progress bar ─────────────────────────────────────────────────────────
	progressBar            progress.Model
	progressFast           int8 // 0 unknown, 1 fast writer validated, -1 fallback
	libraryHeaderCache     libraryHeaderCache
	savedSearchPromptW     int
	savedSearchPromptIcons iconSet

	// framePlayback is refreshed once at the start of every render and read by
	// render helpers, so a single frame takes one player lock snapshot instead
	// of one per call site.
	framePlayback playbackFrame

	// frameHit records the rectangle of visible data rows of the focused
	// surface for the most recent frame, used for left-click hit testing.
	frameHit hitRegion

	// frameSeek records the terminal rectangle of the playback progress bar
	// of the most recent frame, used for click-to-seek hit testing.
	frameSeek seekBarHit

	// frameTabHits records the terminal geometry of the rendered tab-bar
	// segments so left clicks on a tab label switch tabs.
	frameTabHits [int(tabCount)]tabBarHit
	// frameTabHitCount is the number of valid entries in frameTabHits.
	frameTabHitCount int
	// frameLyrics records the terminal rectangle of visible synced lyric lines
	// of the mini lyrics panel for the most recent frame.
	frameLyrics hitRegion

	// footerChipRel collects the chip spans of each footer row rendered in the
	// current frame; the overlay box renderer converts them to frame coordinates.
	footerChipRel []footerChipRel
	// frameFooterHits records the terminal rectangles of clickable overlay
	// footer chips for the most recent frame.
	frameFooterHits []footerChipHit

	// frameStatusHits records the terminal rectangles of clickable status-bar
	// badges for the most recent frame.
	frameStatusHits []statusChipHit

	// sortChipRel collects sort-chip spans of overlay title rows rendered in
	// the current frame (relative to the start of each title row); the
	// overlay box renderer converts them to terminal coordinates.
	sortChipRel []sortChipRel
	// frameSortHits records the terminal rectangles of clickable sort chips
	// for the most recent frame.
	frameSortHits []sortChipHit

	// controlBarRel is the pending panel-relative geometry of the clickable
	// player control icons recorded while a player panel builds its content.
	controlBarRel controlBarRel
	// frameControls records the terminal rectangles of the clickable player
	// control icons for the most recent frame.
	frameControls []playerControlHit

	// lyricsRel is the pending panel-relative lyric-line geometry recorded
	// while the mini lyrics panel builds its content.
	lyricsRel lyricsHitRel

	// seekBarRel is the pending panel-relative progress-bar geometry recorded
	// while a player panel builds its content.
	seekBarRel seekBarRel

	// frameWidthSafe is set by render helpers when every produced line is
	// known to have display width ≤ a.W (e.g. centreBoxDirect output), letting
	// render skip the terminal-width clip pass for that frame.
	frameWidthSafe bool

	// frameLeftPanel / frameRightPanel record the geometry of the bordered
	// panels rendered for the current normal-view frame, and bodyWidthKnown
	// reports that the assembled body has every line exactly a.W wide.  The
	// frame assembly uses these to skip re-measuring lines already known to be
	// full-width padded by renderPanelBorderBlock.
	frameLeftPanel  panelBlock
	frameRightPanel panelBlock
	bodyWidthKnown  bool
	bodyWidth       int

	// ── UI state ─────────────────────────────────────────────────────────────
	W, H        int
	currentView view
	activeTab   tabID
	activeOvl   overlay
	// overlayBeforeHelp remembers the modal layer underneath the help overlay,
	// so closing help returns to the queue / picker / settings panel.
	overlayBeforeHelp overlay
	ovlScrollRow      int            // scroll offset (in rows) for the active overlay
	settingsEditing   bool           // true = text input active in settings overlay (editing mode)
	rightMode         rightPanelMode // player or lyrics content in the right panel
	rightCollapsed    bool           // true = right panel hidden, track list takes full width

	// ── Status / feedback ────────────────────────────────────────────────────
	statusMsg       string
	statusMsgExpiry time.Time // when non-zero, statusMsg is cleared after this time
	// sleepEnd is the absolute deadline of an active sleep timer; zero means
	// no timer is armed.  sleepPresetIdx remembers which preset (0=off,
	// 1=15m, 2=30m, 3=60m) is active so cycling advances predictably.
	sleepEnd       time.Time
	sleepPresetIdx int
	windowTitle    string // last window title sent to the terminal (OSC 2)

	// clipboardOut receives OSC 52 clipboard sequences; nil means os.Stdout.
	clipboardOut      io.Writer
	libScanFromReload bool      // true when the current scan was triggered by Ctrl+R (not startup)
	quitArmedAt       time.Time // first q press; a second q within the window quits

	// ── Loading ──────────────────────────────────────────────────────────────
	loading   bool
	scanDone  int // files processed by the active scan (0 when unknown)
	scanTotal int // files discovered by the active scan (0 when unknown)

	// scanSend forwards scan progress messages to the running tea.Program.
	// It is nil in tests and headless usage.
	scanSend func(tea.Msg)

	// ── Network request cancellation ─────────────────────────────────────────
	// netCancel cancels the most recent in-flight network request (lyrics fetch,
	// online search).  Call it before starting a new request so that stale
	// responses from the old request are never applied to the new track's state.
	netCancel context.CancelFunc

	// scanCancel cancels the in-flight library scan, if any.  A scan is a
	// single background job; starting a new one cancels the previous one.
	scanCancel context.CancelFunc

	// ── Marquee scrollers ─────────────────────────────────────────────────────
	// One Marquee per text field that may need to scroll.
	mqTitle  *Marquee // player title
	mqMeta   *Marquee // "artist · album" line
	mqArtist *Marquee // artist-only (fullscreen)
	mqAlbum  *Marquee // album-only  (fullscreen)
	mqRow    *Marquee // selected track-list row (Local tab + Playlist track level)
	mqPlRow  *Marquee // selected playlist-list row (Playlist list level)

	// ── Cover art cache ───────────────────────────────────────────────────────
	// Pre-rendered terminal art string for the current track's cover.
	// Invalidated whenever the track changes or the box size changes.
	coverRendered    string
	coverW           int  // outerCols value used to produce coverRendered
	coverProfile     int  // profileID() used to produce coverRendered
	coverPlaceholder bool // true when coverRendered is the no-art placeholder
	// coverCentered holds the centred form of coverRendered for target width
	// coverCenteredW at profile coverCenteredProfile.  coverCenteredSrc is
	// compared against coverRendered (same backing bytes and length) so any
	// change to the rendered cover invalidates the centred copy.
	coverCentered        string
	coverCenteredSrc     string
	coverCenteredW       int
	coverCenteredProfile int

	// restoreLocalCursor is the persisted Local tab cursor read at startup;
	// seedLibraryTracks applies and consumes it.
	restoreLocalCursor int

	// ── Favorites / Like ─────────────────────────────────────────────────────
	// isFavorite caches whether the currently playing track is in the
	// Favorites playlist.  Updated on track change and after Like/Unlike.
	isFavorite bool

	// ── Cached track-list contexts ───────────────────────────────────────────
	// The contexts' closures dereference App state at call time, so a single
	// value per tab is valid for the App's lifetime; caching avoids
	// rebuilding the closures on every frame.
	cachedLocalCtx    TrackListContext
	localCtxReady     bool
	cachedPlaylistCtx TrackListContext
	playlistCtxReady  bool

	// ── Scratch slices for key hints and scopes ──────────────────────────────
	hintsScratch  [8]keyHint
	footerScratch [8]keyHint
	scopesBuf     [8]Scope
}

// Cleanup saves the current session state to the database and removes
// the temporary directory.  Call this when the application exits.
func (a *App) Cleanup() {
	if a.scanCancel != nil {
		a.scanCancel()
	}
	if a.chipCancel != nil {
		a.chipCancel()
	}
	a.flushResumePosition(false)
	a.saveSession()
	if a.tmpDir != "" {
		_ = os.RemoveAll(a.tmpDir)
	}
}

// saveSession persists all user-facing state to the settings table so it can
// be restored on the next launch.
//
// It must be called while the player is still active (before player.Stop),
// so that Position() returns the correct playback offset.  Cleanup() also
// calls it as a fallback for abnormal exits, but if the player has already
// been stopped the position will be 0.
func (a *App) saveSession() {
	if a.st == nil {
		return
	}
	var pos time.Duration
	state := audio.StateStopped
	if a.player != nil {
		pos = a.player.Position()
		state = a.player.State()
	}
	wasPlaying := store.ValWasPlayingNo
	if state == audio.StatePlaying || state == audio.StatePaused {
		wasPlaying = store.ValWasPlayingYes
	}

	lastTrackID := ""
	if a.currentTrack != nil {
		lastTrackID = a.currentTrack.ID
	}

	// Only write last_position_ms when the player is alive; skip the write
	// when pos==0 and the player is stopped (would overwrite a valid position
	// saved moments earlier by the quit handler).
	posMs := pos.Milliseconds()
	collapsedVal := store.ValRightExpanded
	if a.rightCollapsed {
		collapsedVal = store.ValRightCollapsed
	}
	pairs := map[string]string{
		store.KeyVolume:           strconv.FormatFloat(a.volume, 'f', 4, 64),
		store.KeyPlayMode:         strconv.Itoa(int(a.playMode)),
		store.KeyRetroIdx:         strconv.Itoa(a.retroIdx),
		store.KeyLastTrackID:      lastTrackID,
		store.KeyWasPlaying:       wasPlaying,
		store.KeyChip8Options:     a.chip8Options,
		store.KeyRightCollapsed:   collapsedVal,
		store.KeyRightPanelMode:   rightPanelModeKey(a.rightMode),
		store.KeyIconSet:          iconSetKey(ActiveIconSet()),
		store.KeyTheme:            themeKey(ActiveTheme()),
		store.KeyReplayGainMode:   replayGainModeKey(ActiveReplayGainMode()),
		store.KeyResumeMemory:     resumeMemoryKey(ActiveResumeMemory()),
		store.KeyEQPreset:         eqPresetKey(ActiveEQPreset()),
		store.KeyPlaybackSpeed:    speedKeyText(ActiveSpeed()),
		store.KeySeekStep:         seekStepKey(ActiveSeekStep()),
		store.KeyVolumeStep:       volumeStepKey(ActiveVolumeStep()),
		store.KeyLyricsOffsetStep: lyricsOffsetStepKey(ActiveLyricsOffsetStep()),
		store.KeyLastActiveTab:    strconv.Itoa(int(a.activeTab)),
		store.KeyLocalCursor:      strconv.Itoa(a.cursorPos),
		store.KeyLocalView:        localViewKey(a.view),
	}
	// Save playlist depth if currently in Playlists tab.
	if a.activeTab == tabPlaylist {
		if a.depth == playlistDepthTracks {
			pairs[store.KeyPlaylistDepth] = "tracks"
			pairs[store.KeyPlaylistCursor] = strconv.Itoa(a.listCursor)
			pairs[store.KeyPlaylistTrackCursor] = strconv.Itoa(a.trackCursor)
			pl := a.currentPlaylist()
			pairs[store.KeyPlaylistID] = pl.ID
		} else {
			pairs[store.KeyPlaylistDepth] = "list"
			pairs[store.KeyPlaylistCursor] = strconv.Itoa(a.listCursor)
		}
	}
	if posMs > 0 || state != audio.StateStopped {
		pairs[store.KeyLastPositionMs] = strconv.FormatInt(posMs, 10)
	}
	pairs[store.KeyQueueIDs] = encodeQueueIDs(a.ids)
	pairs[store.KeyQueueSkipped] = encodeQueueSkipped(a.ids, a.skipped)
	if err := a.st.SetSettings(pairs); err != nil {
		// Cleanup runs after the TUI has stopped, so there is no status bar
		// left to notify; the log is the only visible trace.
		log.Printf("persist session: %v", err)
	}
}

// encodeQueueIDs serialises the play queue as a JSON array of track IDs.  An
// empty queue is stored as the empty string so a previous value is cleared.
func encodeQueueIDs(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return ""
	}
	return string(b)
}

// saveSetting persists one setting and reports failures instead of silently
// dropping them.  Call it from Update handlers.
func (a *App) saveSetting(key, value string) {
	if a.st == nil {
		return
	}
	a.reportPersistErr(a.st.SetSetting(key, value))
}

// reportPersistErr logs a failed settings write and surfaces it in the status
// bar.  A nil error is ignored.
func (a *App) reportPersistErr(err error) {
	if err == nil {
		return
	}
	log.Printf("persist settings: %v", err)
	a.statusMsg = fmt.Sprintf(T("settings_save_error"), err)
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// WithProgram wires the audio "done" callback to send a trackDoneMsg.
// Must be called after tea.NewProgram is created.
func (a *App) WithProgram(p *tea.Program) {
	a.scanSend = p.Send
	if a.player == nil {
		return
	}
	a.player.SetOnDone(func() {
		p.Send(trackDoneMsg{})
	})
}

// appWindowTitle is the terminal window title suffix shown after the track
// information (or alone when nothing is playing).
const appWindowTitle = "music-tui"

// desiredWindowTitle computes the terminal window title for the current track
// and playback state: "▶ Title · Artist — music-tui" while playing,
// "⏸ Title · Artist — music-tui" when paused or stopped with a track, and
// "music-tui" when no track is loaded.
func (a *App) desiredWindowTitle() string {
	if a.currentTrack == nil {
		return appWindowTitle
	}
	marker := "⏸"
	if a.playingState() == audio.StatePlaying {
		marker = "▶"
	}
	title := a.currentTrack.DisplayTitle()
	artist := displayArtist(*a.currentTrack)
	if artist != "" {
		title += " · " + artist
	}
	return marker + " " + title + " — " + appWindowTitle
}

// playingState reports the current audio state, treating a nil player as
// stopped so tests and headless runs stay deterministic.
func (a *App) playingState() audio.State {
	if a.player == nil {
		return audio.StateStopped
	}
	return a.player.State()
}

// windowTitleCmd returns a command that sets the terminal window title when it
// differs from the title last sent; otherwise nil.  Deduplication keeps ticks
// from re-emitting the OSC 2 sequence.
func (a *App) windowTitleCmd() tea.Cmd {
	title := a.desiredWindowTitle()
	if title == a.windowTitle {
		return nil
	}
	a.windowTitle = title
	return tea.SetWindowTitle(title)
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{tick(), a.windowTitleCmd()}
	if a.session != nil && a.session.LastTrackID != "" {
		cmds = append(cmds, a.cmdRestoreSession())
	}
	// Sync the library on every launch so files added while the app was
	// closed show up without requiring a manual reload.
	if a.st != nil && a.musicDir != "" {
		a.loading = true
		cmds = append(cmds, a.cmdSyncLibrary())
	}
	// Preload playlists when the initial tab is Playlists.
	if a.activeTab == tabPlaylist && a.st != nil {
		cmds = append(cmds, a.cmdLoadPlaylists())
	}
	// Load the Favorites membership so track rows can show their favorite
	// marker from the first frame.
	if a.st != nil {
		cmds = append(cmds, a.cmdLoadFavoritesSet())
	}
	return tea.Batch(cmds...)
}

// View implements tea.Model.
func (a *App) View() string {
	if a.W == 0 {
		return "Loading…"
	}
	return a.render()
}
