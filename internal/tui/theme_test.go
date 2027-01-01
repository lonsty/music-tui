package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func restoreTheme(t *testing.T) {
	t.Helper()
	old := ActiveTheme()
	t.Cleanup(func() { setTheme(old) })
}

func TestThemePaletteCycleAndKeys(t *testing.T) {
	restoreTheme(t)
	wantKeys := []string{"macchiato", "frappe", "latte", "mocha"}
	wantLab := []string{"Macchiato", "Frappé", "Latte", "Mocha"}
	SetLang(LangEN)
	defer SetLang(LangEN)
	for i, key := range wantKeys {
		next := (ActiveTheme() + 1) % themeCount
		setTheme(next)
		if got := themeKey(ActiveTheme()); got != key {
			t.Fatalf("step %d: key = %q, want %q", i, got, key)
		}
		if got := parseTheme(key); got != ActiveTheme() {
			t.Fatalf("parseTheme(%q) = %v, want %v", key, got, ActiveTheme())
		}
		if got := themeDisplayLabel(ActiveTheme()); got != wantLab[i] {
			t.Fatalf("step %d: label = %q, want %q", i, got, wantLab[i])
		}
	}
	if parseTheme("") != themeMocha || parseTheme("bogus") != themeMocha {
		t.Fatal("unknown theme should fall back to Mocha")
	}
}

func TestThemePaletteValues(t *testing.T) {
	restoreTheme(t)
	cases := []struct {
		theme theme
		text  string
		blue  string
		mauve string
	}{
		{themeMocha, "#CDD6F4", "#89B4FA", "#CBA6F7"},
		{themeMacchiato, "#CAD3F5", "#8AADF4", "#C6A0F6"},
		{themeFrappe, "#C6D0F5", "#8CAAEE", "#CA9EE6"},
		{themeLatte, "#4C4F69", "#1E66F5", "#8839EF"},
	}
	for _, tc := range cases {
		setTheme(tc.theme)
		if text != tc.text || blue != tc.blue || mauve != tc.mauve {
			t.Errorf("theme %d: text=%s blue=%s mauve=%s", tc.theme, text, blue, mauve)
		}
		if gradientColors[0] != tc.blue || gradientColors[1] != tc.mauve {
			t.Errorf("theme %d: gradientColors = %v", tc.theme, gradientColors)
		}
		if gradientStops[0] != parseHexStop(tc.blue) || gradientStops[2] != parseHexStop(pink) {
			t.Errorf("theme %d: gradientStops not rebuilt", tc.theme)
		}
		if lyricRuleStopsLeft[0] != parseHexStop(overlay0) {
			t.Errorf("theme %d: lyric stops not rebuilt", tc.theme)
		}
		_ = progressRampA.Hex()
		if r, g, b := progressRampRGB(0); r != 0x89 && tc.theme == themeMocha {
			t.Errorf("mocha ramp start = %d,%d,%d", r, g, b)
		}
	}
	setTheme(themeLatte)
	r, g, b := progressRampRGB(0)
	if r != 0x1E || g != 0x66 || b != 0xF5 {
		t.Errorf("latte ramp start = %#x,%#x,%#x, want #1E66F5", r, g, b)
	}
}

func TestSettingsThemeFieldCyclesPersistsAndRenders(t *testing.T) {
	restoreTheme(t)
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })

	a, st := newSettingsTestApp(t)
	a.W, a.H = 100, 44
	a.settingsActive = settingsFieldTheme
	a.progressBar = newProgressBarModel()
	a.coverRendered = "stale"
	a.coverCentered = "stale"

	// Render in TrueColor and verify the overlay shows the Mocha label and
	// that the border uses the Mocha mauve.
	lipgloss.SetColorProfile(termenv.TrueColor)
	out := a.renderSettingsOverlay()
	if !strings.Contains(out, T("settings_theme_label")) || !strings.Contains(out, "Mocha") {
		t.Fatalf("settings overlay missing theme row:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	if a.progressBar.ViewAs(0.5) == "" {
		t.Fatal("progress bar model not set")
	}

	// Enter cycles Mocha → Macchiato and persists.
	before := ActiveTheme()
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveTheme() == before || ActiveTheme() != themeMacchiato {
		t.Fatalf("theme = %v, want macchiato", ActiveTheme())
	}
	if got, _ := st.GetSetting(store.KeyTheme); got != "macchiato" {
		t.Fatalf("persisted theme = %q, want macchiato", got)
	}
	if !strings.Contains(a.statusMsg, "Macchiato") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if a.coverRendered != "" || a.coverCentered != "" {
		t.Fatal("cover caches not cleared on theme switch")
	}
	if a.progressFast != 0 {
		t.Fatalf("progressFast = %d, want reset", a.progressFast)
	}
	out = a.renderSettingsOverlay()
	if !strings.Contains(out, "Macchiato") {
		t.Fatalf("settings overlay did not render Macchiato:\n%s", auditANSI.ReplaceAllString(out, ""))
	}
	if !strings.Contains(out, "38;2;198;160;246") {
		t.Fatalf("Macchiato mauve #C6A0F6 not rendered in overlay:\n%q", out)
	}
	// Cycle to Latte and check the light palette is rendered.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter}) // frappe
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter}) // latte
	if ActiveTheme() != themeLatte {
		t.Fatalf("theme = %v, want latte", ActiveTheme())
	}
	out = a.renderSettingsOverlay()
	if !strings.Contains(out, "Latte") || !strings.Contains(out, "38;2;136;56;239") {
		t.Fatalf("Latte overlay missing expected colour:\n%q", out)
	}
	if got, _ := st.GetSetting(store.KeyTheme); got != "latte" {
		t.Fatalf("persisted theme = %q, want latte", got)
	}
	// Wrap back to Mocha.
	a.handleSettingsKey(tea.KeyMsg{Type: tea.KeyEnter})
	if ActiveTheme() != themeMocha {
		t.Fatalf("theme = %v, want mocha after wrap", ActiveTheme())
	}
}

func TestThemeCacheInvalidationAndPlainAscii(t *testing.T) {
	restoreTheme(t)
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.TrueColor)

	setTheme(themeMocha)
	idMocha := profileID()
	a := &App{
		W: 100, H: 30,
		activeTab:    tabLocal,
		searchInput:  textinput.New(),
		mqRow:        NewMarquee("", marqueeSep),
		LibraryState: LibraryState{tracks: []library.Track{{ID: "t1", Title: "One", Artist: "A", Album: "Al", Duration: 60e9}}},
	}
	a.applyFilter()
	a.syncRowMarquee()
	mochaFrame := a.View()
	setTheme(themeLatte)
	if profileID() == idMocha {
		t.Fatal("profileID did not change with theme")
	}
	_ = a.View()
	latteFrame := a.View()
	if mochaFrame == latteFrame {
		t.Fatal("frames are identical after theme switch; cache not invalidated")
	}
	if strings.Contains(latteFrame, "38;2;205;214;243") { // Mocha text #CDD6F4
		t.Fatalf("Latte frame still uses Mocha text colour:\n%q", latteFrame)
	}
	if !strings.Contains(latteFrame, "38;2;136;56;239") { // Latte mauve #8839EF
		t.Fatalf("Latte frame missing Latte tab colour:\n%q", latteFrame)
	}
	if strings.Contains(latteFrame, "38;2;203;166;247") { // Mocha mauve #CBA6F7
		t.Fatalf("Latte frame still uses Mocha mauve:\n%q", latteFrame)
	}
	if !strings.Contains(mochaFrame, "38;2;203;166;247") {
		t.Fatalf("Mocha frame missing Mocha mauve:\n%q", mochaFrame)
	}

	// Colourless output stays plain in every theme.
	lipgloss.SetColorProfile(termenv.Ascii)
	for th := theme(0); th < themeCount; th++ {
		setTheme(th)
		out := a.View()
		if strings.Contains(out, "\x1b[") {
			t.Errorf("theme %d Ascii output contains SGR: %q", th, out)
		}
	}
}

func TestApplyGlobalPrefsRestoresTheme(t *testing.T) {
	restoreTheme(t)
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() {
		SetLang(oldLang)
		setIconSet(oldIcons)
	})
	st := openSettingsStore(t)
	if err := st.SetSettings(map[string]string{store.KeyTheme: "frappe"}); err != nil {
		t.Fatal(err)
	}
	applyGlobalPrefs(st)
	if ActiveTheme() != themeFrappe {
		t.Fatalf("theme = %v, want frappe", ActiveTheme())
	}
	if err := st.SetSetting(store.KeyTheme, "nonsense"); err != nil {
		t.Fatal(err)
	}
	setTheme(themeLatte)
	applyGlobalPrefs(st)
	if ActiveTheme() != themeMocha {
		t.Fatalf("unknown persisted theme = %v, want mocha", ActiveTheme())
	}
}

func TestSaveSessionPersistsTheme(t *testing.T) {
	restoreTheme(t)
	st := openSettingsStore(t)
	setTheme(themeMacchiato)
	a := &App{st: st, activeTab: tabLocal}
	a.saveSession()
	got, err := st.GetSetting(store.KeyTheme)
	if err != nil || got != "macchiato" {
		t.Fatalf("saved theme = %q (%v), want macchiato", got, err)
	}
}
