package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Settings overlay ──────────────────────────────────────────────────────────

// handleSettingsKey is the test-facing entry point for the settings overlay.
func (a *App) handleSettingsKey(msg tea.KeyMsg) tea.Cmd {
	scopes := []Scope{scopeOverlaySettingsBrowse, scopeGlobal}
	if a.settingsEditing {
		scopes = []Scope{scopeOverlaySettingsEdit, scopeGlobal}
	}
	return a.runAction(scopes, msg, func(action ActionID, msg tea.KeyMsg) tea.Cmd {
		return a.handleSettingsAction(action, msg, scopes[0])
	})
}

func (a *App) handleSettingsAction(action ActionID, msg tea.KeyMsg, top Scope) tea.Cmd {
	if top == scopeOverlaySettingsEdit {
		switch action {
		case actionSettingsCancel:
			a.settingsEditing = false
			a.musicDirInput.Blur()
			a.settingsInput.Blur()
			// Discard the pending input: the browse view renders the input
			// values, so they must match the effective settings again.
			a.musicDirInput.SetValue(a.musicDir)
			a.settingsInput.SetValue(a.chip8Options)
			return nil
		case actionSettingsCommit:
			return a.settingsCommitField()
		}
		return a.forwardToInput(msg, []Scope{top})
	}

	switch action {
	case actionSettingsClose, actionCancel:
		a.closeSettings()
		return nil
	case actionSettingsScrollUp:
		a.settingsMovePrev()
		return nil
	case actionSettingsScrollDown:
		a.settingsMoveNext()
		return nil
	case actionSettingsEdit:
		return a.settingsActivateField()
	}
	return nil
}

// settingsFieldLabel returns the localized label of a settings field.
func settingsFieldLabel(f settingsField) string {
	switch f {
	case settingsFieldMusicDir:
		return T("settings_dir_label")
	case settingsFieldChipOpts:
		return T("settings_opts_label")
	case settingsFieldLanguage:
		return T("settings_lang_label")
	case settingsFieldFormat:
		return T("settings_fmt_label")
	case settingsFieldIconSet:
		return T("settings_icon_set_label")
	case settingsFieldTheme:
		return T("settings_theme_label")
	case settingsFieldRightMode:
		return T("settings_right_mode_label")
	case settingsFieldCollapsed:
		return T("settings_collapsed_label")
	case settingsFieldSort:
		return T("settings_sort_label")
	case settingsFieldOnlineLyrics:
		return T("settings_online_lyrics_label")
	case settingsFieldReplayGain:
		return T("settings_replay_gain_label")
	case settingsFieldResumeMemory:
		return T("settings_resume_memory_label")
	case settingsFieldEQ:
		return T("settings_eq_label")
	case settingsFieldSeekStep:
		return T("settings_seek_step_label")
	case settingsFieldVolumeStep:
		return T("settings_volume_step_label")
	case settingsFieldRecentPlays:
		return T("settings_recent_plays_label")
	case settingsFieldPlaybackSpeed:
		return T("settings_speed_label")
	case settingsFieldLSTopLimit:
		return T("settings_ls_top_limit_label")
	case settingsFieldLyricsOffsetStep:
		return T("settings_lyrics_offset_step_label")
	}
	return ""
}

// settingsFieldValueLabel returns the plain current value text of a field (used
// for search matching; color/styling is not included).
func (a *App) settingsFieldValueLabel(f settingsField) string {
	switch f {
	case settingsFieldMusicDir:
		return a.musicDir
	case settingsFieldChipOpts:
		return a.chip8Options
	case settingsFieldLanguage:
		if ActiveLang() == LangZH {
			return T("settings_lang_zh")
		}
		return T("settings_lang_en")
	case settingsFieldFormat:
		return formatPrefLabel(a.formatPref)
	case settingsFieldIconSet:
		return iconSetDisplayLabel(ActiveIconSet())
	case settingsFieldTheme:
		return themeDisplayLabel(ActiveTheme())
	case settingsFieldRightMode:
		if a.rightMode == rightPanelLyrics {
			return T("settings_right_mode_lyrics")
		}
		return T("settings_right_mode_player")
	case settingsFieldCollapsed:
		if a.rightCollapsed {
			return T("settings_collapsed_on")
		}
		return T("settings_collapsed_off")
	case settingsFieldSort:
		return sortOrderLabel(a.sortOrder)
	case settingsFieldOnlineLyrics:
		if a.lyricsOnline {
			return T("settings_online_lyrics_on")
		}
		return T("settings_online_lyrics_off")
	case settingsFieldReplayGain:
		return replayGainModeDisplayLabel(ActiveReplayGainMode())
	case settingsFieldResumeMemory:
		return resumeMemoryDisplayLabel(ActiveResumeMemory())
	case settingsFieldEQ:
		return eqPresetDisplayLabel(ActiveEQPreset())
	case settingsFieldSeekStep:
		return seekStepLabel(ActiveSeekStep())
	case settingsFieldVolumeStep:
		return volumeStepLabel(ActiveVolumeStep())
	case settingsFieldRecentPlays:
		return recentPlaysLimitLabel(ActiveRecentPlaysLimit())
	case settingsFieldPlaybackSpeed:
		return fmt.Sprintf("%.2fx", ActiveSpeed())
	case settingsFieldLSTopLimit:
		return strconv.Itoa(a.listeningStatsTopLimit())
	case settingsFieldLyricsOffsetStep:
		return lyricsOffsetStepLabel(ActiveLyricsOffsetStep())
	}
	return ""
}

// settingsFilteredFields returns the fields matching settingsQuery in display
// order.  An empty query returns every field.
func (a *App) settingsFilteredFields() []settingsField {
	q := strings.TrimSpace(a.settingsQuery)
	if q == "" {
		out := make([]settingsField, settingsFieldCount)
		for i := range out {
			out[i] = settingsField(i)
		}
		return out
	}
	tokens := library.TokenizeSearch(q)
	out := make([]settingsField, 0, settingsFieldCount)
	for f := settingsField(0); f < settingsFieldCount; f++ {
		if library.SearchTermsMatch([]string{settingsFieldLabel(f), a.settingsFieldValueLabel(f)}, tokens) {
			out = append(out, f)
		}
	}
	return out
}

// settingsSyncActiveToFilter keeps settingsActive on a field still visible
// under the active query (first match when the old one is hidden).
func (a *App) settingsSyncActiveToFilter() {
	fields := a.settingsFilteredFields()
	if len(fields) == 0 {
		return
	}
	for _, f := range fields {
		if f == a.settingsActive {
			return
		}
	}
	a.settingsActive = fields[0]
}

// settingsMoveNext moves the selection to the next visible field, wrapping
// around, and scrolls ovlScrollRow to keep the selected field visible.
func (a *App) settingsMoveNext() {
	fields := a.settingsFilteredFields()
	if len(fields) == 0 {
		return
	}
	rows := settingsFieldRows()
	for i, f := range fields {
		if f == a.settingsActive {
			a.settingsActive = fields[(i+1)%len(fields)]
			a.ovlScrollRow = rows[a.settingsActive]
			return
		}
	}
	a.settingsActive = fields[0]
	a.ovlScrollRow = rows[a.settingsActive]
}

// settingsMovePrev moves the selection to the previous visible field, wrapping around.
func (a *App) settingsMovePrev() {
	fields := a.settingsFilteredFields()
	if len(fields) == 0 {
		return
	}
	rows := settingsFieldRows()
	for i, f := range fields {
		if f == a.settingsActive {
			a.settingsActive = fields[(i+len(fields)-1)%len(fields)]
			a.ovlScrollRow = rows[a.settingsActive]
			return
		}
	}
	a.settingsActive = fields[len(fields)-1]
	a.ovlScrollRow = rows[a.settingsActive]
}

// settingsActivateField handles the edit action in browse mode.
func (a *App) settingsActivateField() tea.Cmd {
	if len(a.settingsFilteredFields()) == 0 {
		return nil
	}
	switch a.settingsActive {
	case settingsFieldMusicDir:
		a.settingsEditing = true
		cmd := a.musicDirInput.Focus()
		a.musicDirInput.CursorEnd()
		return cmd

	case settingsFieldChipOpts:
		a.settingsEditing = true
		cmd := a.settingsInput.Focus()
		a.settingsInput.CursorEnd()
		return cmd

	case settingsFieldLanguage:
		if ActiveLang() == LangEN {
			SetLang(LangZH)
		} else {
			SetLang(LangEN)
		}
		if a.st != nil {
			langVal := store.ValLanguageEN
			if ActiveLang() == LangZH {
				langVal = store.ValLanguageZH
			}
			a.saveSetting(store.KeyLanguage, langVal)
		}
		a.refreshLocalizedUI()
		return nil

	case settingsFieldFormat:
		a.formatPref = (a.formatPref + 1) % formatPrefCount
		if a.st != nil {
			a.saveSetting(store.KeyFormatPreference, formatPrefKey(a.formatPref))
		}
		// The filtered list changed and cursorPos may now point to a
		// different track; refresh cached selected-row text for the view
		// actually on screen and any open add-tracks panel that also honours
		// the format preference.  The Playlist tab's track level shares mqRow
		// with the Local tab and must not be overwritten by the Local cursor;
		// it also recomputes its own playlist-scoped filter.
		if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
			if a.plSearchQuery != "" || a.plFavoritesOnly {
				a.applyPlaylistFilter()
			}
			a.clampPlaylistTrackCursor()
			a.syncPlaylistTrackMarquee()
		} else {
			a.applyFilter()
			a.syncRowMarquee()
		}
		if a.addingTracks {
			a.applyAddFilter()
		}
		return nil

	case settingsFieldIconSet:
		next := (ActiveIconSet() + 1) % iconSetCount
		setIconSet(next)
		if a.st != nil {
			a.saveSetting(store.KeyIconSet, iconSetKey(next))
		}
		// The cached cover placeholder renders an icon-set glyph; drop it so
		// the next frame re-renders with the new set.
		a.coverRendered = ""
		return nil

	case settingsFieldTheme:
		next := (ActiveTheme() + 1) % themeCount
		setTheme(next)
		if a.st != nil {
			a.saveSetting(store.KeyTheme, themeKey(next))
		}
		// Rebuild the progress bar with the new gradient and drop the
		// cached cover/centred blocks so the next frame renders in the new
		// palette; profile-keyed caches are invalidated by profileID's theme
		// component.
		a.progressBar = newProgressBarModel()
		a.progressFast = 0
		a.coverRendered = ""
		a.coverCentered = ""
		a.statusMsg = fmt.Sprintf(T("theme_status"), themeDisplayLabel(next))
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return nil

	case settingsFieldRightMode:
		if a.rightMode == rightPanelLyrics {
			a.rightMode = rightPanelPlayer
		} else {
			a.rightMode = rightPanelLyrics
		}
		if a.st != nil {
			a.saveSetting(store.KeyRightPanelMode, rightPanelModeKey(a.rightMode))
		}
		return nil

	case settingsFieldCollapsed:
		a.rightCollapsed = !a.rightCollapsed
		if a.st != nil {
			val := store.ValRightExpanded
			if a.rightCollapsed {
				val = store.ValRightCollapsed
			}
			a.saveSetting(store.KeyRightCollapsed, val)
		}
		return nil

	case settingsFieldSort:
		return a.cycleSortOrder()

	case settingsFieldOnlineLyrics:
		return a.toggleLyricsOnline()

	case settingsFieldReplayGain:
		next := a.cycleReplayGainMode(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyReplayGainMode, replayGainModeKey(next))
		}
		a.applyReplayGainForTrack(a.currentTrack)
		return nil

	case settingsFieldResumeMemory:
		next := a.cycleResumeMemory(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyResumeMemory, resumeMemoryKey(next))
		}
		return nil

	case settingsFieldEQ:
		next := a.cycleEQPreset(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyEQPreset, eqPresetKey(next))
		}
		return nil

	case settingsFieldSeekStep:
		next := a.cycleSeekStep(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeySeekStep, seekStepKey(next))
		}
		return nil

	case settingsFieldVolumeStep:
		next := a.cycleVolumeStep(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyVolumeStep, volumeStepKey(next))
		}
		return nil

	case settingsFieldRecentPlays:
		next := a.cycleRecentPlaysLimit(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyRecentPlaysLimit, recentPlaysLimitKey(next))
		}
		return nil

	case settingsFieldPlaybackSpeed:
		a.cyclePlaybackSpeedPreset(time.Now())
		return nil

	case settingsFieldLSTopLimit:
		return a.cycleListeningStatsTopLimit(time.Now())

	case settingsFieldLyricsOffsetStep:
		next := a.cycleLyricsOffsetStep(time.Now())
		if a.st != nil {
			a.saveSetting(store.KeyLyricsOffsetStep, lyricsOffsetStepKey(next))
		}
		return nil
	}
	return nil
}

// toggleLyricsOnline flips the online lyrics fallback, persists the setting,
// rebuilds the provider chain and reloads the current track's lyrics without
// touching playback state.
func (a *App) toggleLyricsOnline() tea.Cmd {
	a.lyricsOnline = !a.lyricsOnline
	if a.st != nil {
		val := store.ValLyricsOnlineNo
		if a.lyricsOnline {
			val = store.ValLyricsOnlineYes
		}
		a.saveSetting(store.KeyLyricsOnline, val)
	}
	a.provider = buildLyricsProviderFor(a.lyricsOnline)
	if a.currentTrack == nil {
		return nil
	}
	a.clearLyricsState()
	a.lyricsLoading = true
	return a.cmdLoadLyrics(*a.currentTrack)
}

// settingsCommitField saves the current text-field value and exits editing mode.
func (a *App) settingsCommitField() tea.Cmd {
	a.settingsEditing = false
	a.musicDirInput.Blur()
	a.settingsInput.Blur()

	newDir := strings.TrimSpace(a.musicDirInput.Value())
	newOpts := strings.TrimSpace(a.settingsInput.Value())

	if a.settingsActive == settingsFieldMusicDir {
		if newDir == "" {
			// Empty input discards the edit; keep the browse view showing
			// the effective directory instead of a blank field.
			a.musicDirInput.SetValue(a.musicDir)
			return nil
		}
		if newDir != a.musicDir {
			if info, err := os.Stat(newDir); err != nil || !info.IsDir() {
				a.statusMsg = fmt.Sprintf(T("dir_not_found"), newDir)
				a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
				a.musicDirInput.SetValue(a.musicDir)
				return nil
			}
			a.musicDir = newDir
			if a.st != nil {
				a.saveSetting(store.KeyMusicDir, newDir)
			}
		}
		// Normalise the input to the effective directory: trimming and the
		// unchanged-path case must not leave raw input on the browse view.
		a.musicDirInput.SetValue(a.musicDir)
	}

	if a.settingsActive == settingsFieldChipOpts {
		a.saveChipOptions(newOpts)
		a.settingsInput.SetValue(a.chip8Options)
	}
	return nil
}

// saveChipOptions stores p2chip options and invalidates cached conversions
// when the value changed.  Used by both Enter commit and Ctrl+R reload while
// editing the options field.
func (a *App) saveChipOptions(opts string) {
	if opts == a.chip8Options {
		return
	}
	a.chip8Options = opts
	if a.st != nil {
		a.saveSetting(store.KeyChip8Options, opts)
	}
	a.chipPath = ""
	a.chipOrigin = ""
}

// refreshLocalizedUI refreshes every display state that caches text derived
// from the active UI language: input placeholders, the playback marquee texts
// (e.g. the localized unknown-artist label), the selected playlist row text
// (localized Favorites name), and the playlist track-count column width.
// Call it after a runtime language change.
func (a *App) refreshLocalizedUI() {
	a.refreshLocalizedPlaceholders()
	a.setTrackMarqueeTexts()
	a.syncPlaylistRowMarquee()
	a.refreshPlListMaxColW()
	// The selected track row's marquee text is cached and may include the
	// localised unknown-artist label; refresh it for the view on screen.
	if a.activeTab == tabPlaylist && a.depth == playlistDepthTracks {
		a.syncPlaylistTrackMarquee()
	} else {
		a.syncRowMarquee()
	}
}

// refreshLocalizedPlaceholders updates every textinput placeholder that is
// derived from the active UI language.  Call it after a runtime language
// change so open and future input boxes show the new language immediately.
func (a *App) refreshLocalizedPlaceholders() {
	search := T("search_placeholder")
	a.searchInput.Placeholder = search
	a.addInput.Placeholder = search
	if a.inputMode == playlistInputRename {
		a.nameInput.Placeholder = T("playlist_rename_prompt")
	} else {
		a.nameInput.Placeholder = T("playlist_new_prompt")
	}
}
