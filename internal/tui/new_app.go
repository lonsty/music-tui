package tui

import (
	"context"
	"os"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// NewApp creates the application model. Call WithProgram after tea.NewProgram.
//
// st may be nil (useful in tests). tracks is the pre-loaded library from the DB.
// sess carries the persisted state from the previous run (may be nil).
func NewApp(player *audio.Player, st *store.Store, musicDir string, tracks []library.Track, sess *SessionState) *App {
	chip8Opts := ""
	if sess != nil {
		chip8Opts = sess.Chip8Options
	}

	// Restore global process preferences (language, icon set) before any
	// rendering occurs; then restore per-view preferences.
	applyGlobalPrefs(st)
	prefs := restorePreferences(st)

	ti := textinput.New()
	ti.Placeholder = T("search_placeholder")
	ti.CharLimit = 128

	si := textinput.New()
	si.Placeholder = "--sf2 nes --onset 0.6"
	si.CharLimit = 256
	si.Width = 42

	di := textinput.New()
	di.Placeholder = "/path/to/music"
	di.CharLimit = 512
	di.Width = 42

	// Playlist inline name-input (new / rename).
	ni := textinput.New()
	ni.Placeholder = T("playlist_new_prompt")
	ni.CharLimit = 64

	// Playlist "add tracks" search input.
	ai := textinput.New()
	ai.Placeholder = T("search_placeholder")
	ai.CharLimit = 128

	// Ensure the built-in Favorites playlist exists in the DB.
	if st != nil {
		_ = st.EnsureFavorites()
	}

	// Cumulative play counts drive the SortPlayCount library order and the
	// weighted shuffle mode; load them once at startup for an immediate
	// correct first frame.
	var initialPlayCounts map[string]library.PlaySortStats
	if st != nil {
		if counts, err := st.TrackPlayStatsMap(); err == nil {
			initialPlayCounts = counts
		}
	}

	prog := newProgressBarModel()

	tmpDir, err := os.MkdirTemp("", "music-tui-*")
	if err != nil {
		// Fall back to the system temp directory; p2chip will still work.
		tmpDir = os.TempDir()
	}

	// Build the lyrics provider chain using the factory function so it can be
	// rebuilt later when the user changes provider settings.  The persisted
	// lyrics_online setting turns the online fallback on (default) or off.
	lyricsOnline := true
	if st != nil {
		if raw, err := st.GetSetting(store.KeyLyricsOnline); err == nil && raw == store.ValLyricsOnlineNo {
			lyricsOnline = false
		}
	}
	lyricsProvider := buildLyricsProviderFor(lyricsOnline)

	vol := 1.0
	mode := playModeLoop
	rIdx := 0
	if sess != nil {
		// Volume < 0 is the "not saved" sentinel from loadSession; an explicit
		// 0 means muted and must be preserved across restarts.
		if sess.Volume >= 0 {
			vol = clampVolume(sess.Volume)
		}
		mode = clampPlayMode(playMode(sess.PlayMode))
		rIdx = clampRetroIdx(sess.RetroIdx)
	}

	chipCtx, chipCancel := context.WithCancel(context.Background())

	app := &App{
		player:         player,
		st:             st,
		musicDir:       musicDir,
		activeTab:      prefs.tab,
		searchInput:    ti,
		settingsInput:  si,
		musicDirInput:  di,
		progressBar:    prog,
		loading:        false,
		mqTitle:        NewMarquee("", marqueeSep),
		mqMeta:         NewMarquee("", marqueeSep),
		mqArtist:       NewMarquee("", marqueeSep),
		mqAlbum:        NewMarquee("", marqueeSep),
		mqRow:          NewMarquee("", marqueeSep),
		mqPlRow:        NewMarquee("", marqueeSep),
		session:        sess,
		netCancel:      func() {}, // no-op until a network request is started
		rightCollapsed: prefs.rightCollapsed,
		rightMode:      prefs.rightMode,
		PlaylistState: PlaylistState{
			depth:             prefs.depth,
			listCursor:        prefs.listCursor,
			trackCursor:       prefs.trackCursor,
			nameInput:         ni,
			restorePlaylistID: prefs.playlistID,
			plFavoritesOnly:   prefs.plFavoritesOnly,
			plListMissingOnly: prefs.plListMissingOnly,
			plSortOrder:       prefs.plSortOrder,
			plSortDesc:        prefs.plSortDesc,
			plListSort:        prefs.plListSort,
			plListSortDesc:    prefs.plListSortDesc,
		},
		OverlayState: OverlayState{
			addInput:     ai,
			ovlSortOrder: prefs.ovlSortOrder,
			ovlSortDesc:  prefs.ovlSortDesc,
			ovlSortRev:   prefs.ovlSortRev,
		},
		RecentState: RecentState{
			recentSort:     prefs.recentSort,
			recentSortDesc: prefs.recentSortDesc,
			recentDays:     prefs.recentDays,
			rFavoritesOnly: prefs.rFavoritesOnly,
		},
		TopPlayedState: TopPlayedState{
			tpSort:          prefs.tpSort,
			tpSortDesc:      prefs.tpSortDesc,
			tpDays:          prefs.tpDays,
			tpFavoritesOnly: prefs.tpFavoritesOnly,
		},
		ListeningStatsState: ListeningStatsState{
			lsDays:          prefs.lsDays,
			lsTopLimit:      prefs.lsTopLimit,
			lsFavoritesOnly: prefs.lsFavoritesOnly,
		},
		DuplicatesState: DuplicatesState{
			dupSort:          prefs.dupSort,
			dupSortDesc:      prefs.dupSortDesc,
			dupFavoritesOnly: prefs.dupFavoritesOnly,
		},
		PlaybackState: PlaybackState{
			volume:   vol,
			playMode: mode,
			retroIdx: rIdx,
		},
		QueueState: QueueState{
			queueSortOrder: prefs.queueSortOrder,
			queueSortDesc:  prefs.queueSortDesc,
			qHideSkipped:   prefs.qHideSkipped,
			qFavoritesOnly: prefs.qFavoritesOnly,
		},
		LibraryState: LibraryState{
			formatPref:      prefs.formatPref,
			sortOrder:       prefs.sortOrder,
			sortDesc:        prefs.sortDesc,
			favoritesOnly:   prefs.favoritesOnly,
			view:            prefs.localView,
			addedWindowDays: prefs.addedWindowDays,
		},
		ChipState: ChipState{
			tmpDir:       tmpDir,
			chip8Options: chip8Opts,
			chipCtx:      chipCtx,
			chipCancel:   chipCancel,
		},
		LyricsState: LyricsState{
			activeIdx:       -1,
			prevActiveIdx:   -1,
			browseCenterIdx: -1,
			provider:        lyricsProvider,
			lyricsOnline:    lyricsOnline,
		},
		restoreLocalCursor: prefs.localCursor,
		searchHistory:      append([]string(nil), prefs.searchHistory...),
	}

	// Apply volume and retro preset to the player when one is attached.
	// A nil player is tolerated so headless tests can exercise startup.
	if player != nil {
		player.SetVolume(vol)
		player.SetRetroPreset(rIdx)
	}

	app.playCounts = initialPlayCounts
	app.seedLibraryTracks(tracks, sess)
	app.restoreQueue(sess)
	return app
}

// restoreQueue fills the play queue from the persisted session IDs, keeping
// order and dropping duplicates and IDs no longer present in the library.
// It never touches the cursor, current track or player.
func (a *App) restoreQueue(sess *SessionState) {
	if sess == nil || len(sess.QueueIDs) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(sess.QueueIDs))
	for _, id := range sess.QueueIDs {
		if id == "" || a.findTrackByID(id) == nil {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		a.ids = append(a.ids, id)
	}
	if len(sess.QueueSkipped) > 0 {
		skipSet := make(map[string]struct{}, len(sess.QueueSkipped))
		for _, id := range sess.QueueSkipped {
			skipSet[id] = struct{}{}
		}
		for _, id := range a.ids {
			if _, ok := skipSet[id]; ok {
				a.setQueueSkipped(id, true)
			}
		}
	}
}

// restoredPrefs holds the persisted UI preferences read from the settings
// table at startup.
type restoredPrefs struct {
	tab            tabID
	formatPref     formatPreference
	sortOrder      library.SortOrder
	sortDesc       bool
	rightCollapsed bool
	rightMode      rightPanelMode
	depth          playlistDepth
	listCursor     int
	trackCursor    int
	playlistID     string
	localCursor    int
	favoritesOnly  bool
	localView      libraryView
	searchHistory  []string
	// Per-view sort preferences restored at startup.
	plSortOrder    library.SortOrder
	plSortDesc     bool
	queueSortOrder library.SortOrder
	queueSortDesc  bool
	plListSort     playlistListSortOrder
	plListSortDesc bool
	// Overlay sort preferences restored at startup.
	recentSort     recentSortOrder
	recentSortDesc bool
	tpSort         topPlayedSortOrder
	tpSortDesc     bool
	dupSort        duplicatesSortOrder
	dupSortDesc    bool
	// Overlay time-window presets restored at startup (days; 0 = all time).
	recentDays int
	tpDays     int
	lsDays     int
	lsTopLimit int
	// Local library recently-added window restored at startup (days; 0 = all).
	addedWindowDays int
	// Playlist track-level favorites-only filter restored at startup.
	plFavoritesOnly bool
	// Add-to-playlist overlay display sort state restored at startup.
	ovlSortOrder playlistListSortOrder
	ovlSortDesc  bool
	ovlSortRev   bool
	// Playlist-list missing-only filter restored at startup.
	plListMissingOnly bool
	// Queue hide-skipped view restored at startup.
	qHideSkipped bool
	// Overlay favorites-only filters restored at startup.
	qFavoritesOnly   bool
	rFavoritesOnly   bool
	tpFavoritesOnly  bool
	dupFavoritesOnly bool
	lsFavoritesOnly  bool
}

// applyGlobalPrefs restores process-global preferences (UI language and icon
// set) from st. It is a no-op when st is nil.
func applyGlobalPrefs(st *store.Store) {
	applyGlobalPrefsMap(loadSettingMap(st, store.KeyLanguage, store.KeyIconSet, store.KeyTheme, store.KeyReplayGainMode, store.KeyResumeMemory, store.KeyEQPreset, store.KeyPlaybackSpeed, store.KeySeekStep, store.KeyVolumeStep, store.KeyRecentPlaysLimit, store.KeyLyricsOffsetStep))
}

func applyGlobalPrefsMap(settings map[string]string) {
	if settings[store.KeyLanguage] == store.ValLanguageZH {
		SetLang(LangZH)
	}
	if v := settings[store.KeyIconSet]; v != "" {
		setIconSet(parseIconSet(v))
	}
	if v := settings[store.KeyTheme]; v != "" {
		setTheme(parseTheme(v))
	}
	if v := settings[store.KeyReplayGainMode]; v != "" {
		setReplayGainMode(parseReplayGainMode(v))
	}
	setResumeMemory(parseResumeMemory(settings[store.KeyResumeMemory]))
	if v := settings[store.KeyEQPreset]; v != "" {
		setEQPreset(parseEQPreset(v))
	} else {
		setEQPreset(eqFlat)
	}
	setActiveSpeed(parsePlaybackSpeed(settings[store.KeyPlaybackSpeed]))
	setSeekStep(parseSeekStep(settings[store.KeySeekStep]))
	setVolumeStep(parseVolumeStep(settings[store.KeyVolumeStep]))
	setRecentPlaysLimit(parseRecentPlaysLimit(settings[store.KeyRecentPlaysLimit]))
	setLyricsOffsetStep(parseLyricsOffsetStep(settings[store.KeyLyricsOffsetStep]))
}

// restorePreferences reads the persisted view preferences from st, falling
// back to defaults on missing or malformed values. It has no global side
// effects and returns zero-value defaults when st is nil.
func restorePreferences(st *store.Store) restoredPrefs {
	if st == nil {
		return restoredPrefs{tab: tabLocal, depth: playlistDepthList}
	}
	return restorePreferencesMap(loadSettingMap(st, store.KeyFormatPreference,
		store.KeySortOrder, store.KeyRightCollapsed, store.KeyLocalCursor, store.KeyRightPanelMode,
		store.KeyLastActiveTab, store.KeyPlaylistDepth, store.KeyPlaylistCursor,
		store.KeyPlaylistTrackCursor, store.KeyPlaylistID, store.KeySearchHistory, store.KeyFavoritesOnly, store.KeySortDesc, store.KeyLocalView,
		store.KeyPlaylistSortOrder, store.KeyPlaylistSortDesc, store.KeyQueueSortOrder, store.KeyQueueSortDesc,
		store.KeyPlaylistListSort, store.KeyPlaylistListSortDesc,
		store.KeyRecentSort, store.KeyRecentSortDesc, store.KeyTopPlayedSort, store.KeyTopPlayedSortDesc,
		store.KeyDuplicatesSort, store.KeyDuplicatesSortDesc,
		store.KeyAddOvlSort, store.KeyAddOvlSortDesc, store.KeyAddOvlRev,
		store.KeyRecentDays, store.KeyTopPlayedDays, store.KeyListeningStatsDays,
		store.KeyLocalAddedWindowDays, store.KeyPlaylistFavoritesOnly, store.KeyPlaylistListMissingOnly,
		store.KeyListeningStatsTopLimit, store.KeyQueueHideSkipped,
		store.KeyQueueFavoritesOnly, store.KeyRecentFavoritesOnly, store.KeyTopPlayedFavoritesOnly,
		store.KeyDuplicatesFavoritesOnly, store.KeyListeningStatsFavoritesOnly))
}

// loadSettingMap reads the given keys in one batched query (nil store yields
// an empty map).  Read errors fall back to the empty map so every preference
// keeps its default, matching the previous per-key behaviour.
func loadSettingMap(st *store.Store, keys ...string) map[string]string {
	if st == nil {
		return nil
	}
	m, err := st.GetSettings(keys...)
	if err != nil {
		return nil
	}
	return m
}

func restorePreferencesMap(settings map[string]string) restoredPrefs {
	prefs := restoredPrefs{tab: tabLocal, depth: playlistDepthList}

	if raw := settings[store.KeyFormatPreference]; raw != "" {
		prefs.formatPref = parseFormatPref(raw)
	}
	if raw := settings[store.KeySortOrder]; raw != "" {
		prefs.sortOrder = library.ParseSortOrder(raw)
	}
	if v := settings[store.KeyRightCollapsed]; v == store.ValRightCollapsed {
		prefs.rightCollapsed = true
	}
	if n, ok := settingNonNegativeIntMap(settings, store.KeyLocalCursor); ok {
		prefs.localCursor = n
	}
	if v := settings[store.KeyRightPanelMode]; v != "" {
		prefs.rightMode = parseRightPanelMode(v)
	}

	if raw := settings[store.KeySearchHistory]; raw != "" {
		prefs.searchHistory = store.DecodeSearchHistory(raw)
	}
	prefs.favoritesOnly = settings[store.KeyFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.plFavoritesOnly = settings[store.KeyPlaylistFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.plListMissingOnly = settings[store.KeyPlaylistListMissingOnly] == store.ValFavoritesOnlyYes
	prefs.qHideSkipped = settings[store.KeyQueueHideSkipped] == store.ValFavoritesOnlyYes
	prefs.qFavoritesOnly = settings[store.KeyQueueFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.rFavoritesOnly = settings[store.KeyRecentFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.tpFavoritesOnly = settings[store.KeyTopPlayedFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.dupFavoritesOnly = settings[store.KeyDuplicatesFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.lsFavoritesOnly = settings[store.KeyListeningStatsFavoritesOnly] == store.ValFavoritesOnlyYes
	prefs.sortDesc = settings[store.KeySortDesc] == store.ValSortDescYes
	prefs.localView = parseLocalView(settings[store.KeyLocalView])
	if raw := settings[store.KeyPlaylistSortOrder]; raw != "" {
		prefs.plSortOrder = library.ParseSortOrder(raw)
	}
	prefs.plSortDesc = settings[store.KeyPlaylistSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyQueueSortOrder]; raw != "" {
		prefs.queueSortOrder = library.ParseSortOrder(raw)
	}
	prefs.queueSortDesc = settings[store.KeyQueueSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyPlaylistListSort]; raw != "" {
		prefs.plListSort = parsePlaylistListSort(raw)
	}
	prefs.plListSortDesc = settings[store.KeyPlaylistListSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyRecentSort]; raw != "" {
		prefs.recentSort = parseRecentSort(raw)
	}
	prefs.recentSortDesc = settings[store.KeyRecentSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyTopPlayedSort]; raw != "" {
		prefs.tpSort = parseTopPlayedSort(raw)
	}
	prefs.tpSortDesc = settings[store.KeyTopPlayedSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyDuplicatesSort]; raw != "" {
		prefs.dupSort = parseDuplicatesSort(raw)
	}
	prefs.dupSortDesc = settings[store.KeyDuplicatesSortDesc] == store.ValSortDescYes
	if raw := settings[store.KeyAddOvlSort]; raw != "" {
		prefs.ovlSortOrder = parsePlaylistListSort(raw)
	}
	prefs.ovlSortDesc = settings[store.KeyAddOvlSortDesc] == store.ValSortDescYes
	prefs.ovlSortRev = settings[store.KeyAddOvlRev] == store.ValSortDescYes
	prefs.recentDays = parseWindowDays(settings[store.KeyRecentDays])
	prefs.tpDays = parseWindowDays(settings[store.KeyTopPlayedDays])
	prefs.lsDays = parseWindowDays(settings[store.KeyListeningStatsDays])
	prefs.lsTopLimit = store.ParseListeningStatsTopLimit(settings[store.KeyListeningStatsTopLimit])
	prefs.addedWindowDays = parseWindowDays(settings[store.KeyLocalAddedWindowDays])

	// Restore last active tab. Default to tabLocal on first run.
	if v := settings[store.KeyLastActiveTab]; v != "" {
		if id, err := strconv.Atoi(v); err == nil && id >= 0 && id < int(tabCount) {
			prefs.tab = tabID(id)
		}
	}

	// Restore playlist view depth if the last active tab was Playlists.
	if prefs.tab == tabPlaylist {
		if v := settings[store.KeyPlaylistDepth]; v == "tracks" {
			prefs.depth = playlistDepthTracks
			if n, ok := settingNonNegativeIntMap(settings, store.KeyPlaylistCursor); ok {
				prefs.listCursor = n
			}
			if n, ok := settingNonNegativeIntMap(settings, store.KeyPlaylistTrackCursor); ok {
				prefs.trackCursor = n
			}
			prefs.playlistID = settings[store.KeyPlaylistID]
		} else {
			prefs.depth = playlistDepthList
			if n, ok := settingNonNegativeIntMap(settings, store.KeyPlaylistCursor); ok {
				prefs.listCursor = n
			}
		}
	}
	return prefs
}

// settingNonNegativeIntMap reads an integer setting, reporting false when the
// key is missing, malformed, or negative.
func settingNonNegativeIntMap(settings map[string]string, key string) (int, bool) {
	v := settings[key]
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// seedLibraryTracks populates app.tracks from tracks, sorts them, applies the
// current filter, and pre-selects the last session track. When tracks is empty
// it sets the empty-library hint status message.
func (a *App) seedLibraryTracks(tracks []library.Track, sess *SessionState) {
	if len(tracks) == 0 {
		a.statusMsg = T("no_tracks_hint")
		return
	}
	a.sortLocalTracks(tracks)
	a.tracks = tracks
	a.rebuildTrackPos()
	a.groupsDirty = true
	// Apply format preference and any existing search query so the initial
	// filtered list is consistent with the user's persisted settings.
	a.applyFilter()
	a.rebuildShuffleIDs()
	// DO NOT set statusMsg here — the "Loaded N tracks" message should
	// only appear after an explicit reload action (scanDoneMsg).
	// Setting it on every startup causes a visible status-bar flash/jump.
	// Restore the persisted Local tab cursor before any session-track anchor,
	// clamping it to the filtered list.
	if a.restoreLocalCursor > 0 {
		if n := a.filteredLen(); n > 0 {
			pos := a.restoreLocalCursor
			if pos >= n {
				pos = n - 1
			}
			a.cursorPos = pos
		}
		a.restoreLocalCursor = 0
	}
	// Pre-populate currentTrack so the first rendered frame already shows
	// the correct playing state (no flash/blank period while the async
	// restore Cmd is in flight).
	if sess != nil && sess.LastTrackID != "" {
		for _, t := range a.tracks {
			if t.ID != sess.LastTrackID {
				continue
			}
			tc := t
			a.currentTrack = &tc
			// Position the cursor on the current track.
			if pos := a.filteredPos(t.ID); pos >= 0 {
				a.cursorPos = pos
			}
			a.syncMarquees()
			a.syncRowMarquee()
			break
		}
	}
	// Always initialise mqRow for the cursor position so that row 0 is
	// never blank on startup (e.g. after sequential playback ended and
	// currentTrack was cleared before the last quit).
	if a.currentTrack == nil {
		a.syncRowMarquee()
	}
}
