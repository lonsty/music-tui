package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/store"
)

func TestSettingsRightPanelTogglePersists(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a, st := newSettingsTestApp(t)

	if a.rightMode != rightPanelPlayer || a.rightCollapsed {
		t.Fatalf("setup rightMode=%v collapsed=%v", a.rightMode, a.rightCollapsed)
	}
	a.settingsActive = settingsFieldRightMode
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.rightMode != rightPanelLyrics {
		t.Fatalf("rightMode after Enter = %v, want lyrics", a.rightMode)
	}
	if got, _ := st.GetSetting(store.KeyRightPanelMode); got != "lyrics" {
		t.Fatalf("persisted right panel mode = %q, want lyrics", got)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.rightMode != rightPanelPlayer {
		t.Fatalf("rightMode after second Enter = %v, want player", a.rightMode)
	}
	if got, _ := st.GetSetting(store.KeyRightPanelMode); got != "player" {
		t.Fatalf("persisted right panel mode = %q, want player", got)
	}

	a.settingsActive = settingsFieldCollapsed
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !a.rightCollapsed {
		t.Fatal("rightCollapsed did not become true")
	}
	if got, _ := st.GetSetting(store.KeyRightCollapsed); got != store.ValRightCollapsed {
		t.Fatalf("persisted collapsed = %q, want collapsed", got)
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.rightCollapsed {
		t.Fatal("rightCollapsed did not return to false")
	}
	if got, _ := st.GetSetting(store.KeyRightCollapsed); got != store.ValRightExpanded {
		t.Fatalf("persisted collapsed = %q, want expanded", got)
	}
}

func TestSettingsRightPanelNavigationReachesNewFields(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a, _ := newSettingsTestApp(t)
	a.settingsActive = settingsFieldIconSet
	rows := settingsFieldRows()

	a.settingsMoveNext()
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("next after icons = %v, want theme", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldTheme] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldTheme])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldRightMode {
		t.Fatalf("next after theme = %v, want right mode", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldRightMode] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldRightMode])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldCollapsed {
		t.Fatalf("next after right mode = %v, want collapsed", a.settingsActive)
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldSort {
		t.Fatalf("next after collapsed = %v, want library sort", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldSort] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldSort])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldOnlineLyrics {
		t.Fatalf("next after sort = %v, want online lyrics", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldOnlineLyrics] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldOnlineLyrics])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldReplayGain {
		t.Fatalf("next after online lyrics = %v, want ReplayGain", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldReplayGain] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldReplayGain])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldResumeMemory {
		t.Fatalf("next after ReplayGain = %v, want resume memory", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldResumeMemory] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldResumeMemory])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldEQ {
		t.Fatalf("next after resume memory = %v, want EQ", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldEQ] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldEQ])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldSeekStep {
		t.Fatalf("next after EQ = %v, want seek step", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldSeekStep] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldSeekStep])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldVolumeStep {
		t.Fatalf("next after seek step = %v, want volume step", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldVolumeStep] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldVolumeStep])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldRecentPlays {
		t.Fatalf("next after volume step = %v, want recent plays", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldRecentPlays] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldRecentPlays])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldPlaybackSpeed {
		t.Fatalf("next after recent plays = %v, want playback speed", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldPlaybackSpeed] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldPlaybackSpeed])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldLSTopLimit {
		t.Fatalf("next after playback speed = %v, want listening top list", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldLSTopLimit] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldLSTopLimit])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldLyricsOffsetStep {
		t.Fatalf("next after listening top list = %v, want lyrics offset step", a.settingsActive)
	}
	if a.ovlScrollRow != rows[settingsFieldLyricsOffsetStep] {
		t.Fatalf("scroll row = %d, want %d", a.ovlScrollRow, rows[settingsFieldLyricsOffsetStep])
	}
	a.settingsMoveNext()
	if a.settingsActive != settingsFieldMusicDir {
		t.Fatalf("next after lyrics offset step = %v, want wrap to music dir", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldLyricsOffsetStep {
		t.Fatalf("prev from music dir = %v, want lyrics offset step", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldLSTopLimit {
		t.Fatalf("prev from lyrics offset step = %v, want listening top list", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldPlaybackSpeed {
		t.Fatalf("prev from listening top list = %v, want playback speed", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldRecentPlays {
		t.Fatalf("prev from playback speed = %v, want recent plays", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldVolumeStep {
		t.Fatalf("prev from recent plays = %v, want volume step", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldSeekStep {
		t.Fatalf("prev from volume step = %v, want seek step", a.settingsActive)
	}
	a.settingsMovePrev()
	if a.settingsActive != settingsFieldEQ {
		t.Fatalf("prev from music dir = %v, want EQ", a.settingsActive)
	}
}

func TestSettingsRightPanelRendersValuesAndAsciiPlain(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	a, _ := newSettingsTestApp(t)
	a.W, a.H = 100, 40
	a.settingsActive = settingsFieldRightMode
	a.rightMode = rightPanelLyrics
	a.rightCollapsed = true

	lipgloss.SetColorProfile(termenv.Ascii)
	out := a.renderSettingsOverlay()
	for _, want := range []string{T("settings_section_ui"), T("settings_right_mode_label"), T("settings_right_mode_lyrics"), T("settings_collapsed_label"), T("settings_collapsed_on")} {
		if !strings.Contains(out, want) {
			t.Fatalf("settings overlay missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatalf("Ascii settings overlay contains escape sequences:\n%q", out)
	}
	// TrueColor renders the same labels with styling.
	lipgloss.SetColorProfile(termenv.TrueColor)
	tcOut := a.renderSettingsOverlay()
	plainOut := auditANSI.ReplaceAllString(tcOut, "")
	for _, want := range []string{T("settings_section_ui"), T("settings_right_mode_lyrics"), T("settings_collapsed_on")} {
		if !strings.Contains(plainOut, want) {
			t.Fatalf("TrueColor settings overlay missing %q", want)
		}
	}
}

func TestSettingsRightPanelDoesNotAffectShowMiniPlayerUntilClosed(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a, _ := newSettingsTestApp(t)
	a.W = 120
	a.settingsActive = settingsFieldCollapsed
	if !a.showMiniPlayer() {
		t.Fatal("setup: mini player should be visible on a wide terminal")
	}
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.showMiniPlayer() {
		t.Fatal("collapsing via settings did not hide the mini player")
	}
	a.settingsActive = settingsFieldRightMode
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.rightMode != rightPanelLyrics {
		t.Fatalf("right mode = %v, want lyrics", a.rightMode)
	}
}
