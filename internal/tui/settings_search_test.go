package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func settingsSearchApp(t *testing.T) *App {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	a := testApp()
	a.W, a.H = 110, 40
	a.activeOvl = overlaySettings
	a.settingsActive = settingsFieldMusicDir
	a.ovlScrollRow = 0
	return a
}

func TestSettingsSearchFiltersFields(t *testing.T) {
	a := settingsSearchApp(t)
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlaySettingsSearch {
		t.Fatalf("activeOvl = %v, want overlaySettingsSearch", a.activeOvl)
	}
	for _, r := range "theme" {
		a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.settingsQuery != "theme" {
		t.Fatalf("settingsQuery = %q, want theme", a.settingsQuery)
	}
	if a.settingsActive != settingsFieldTheme {
		t.Fatalf("settingsActive = %v, want theme", a.settingsActive)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlaySettings {
		t.Fatalf("after Enter activeOvl = %v, want overlaySettings", a.activeOvl)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "Theme") || !strings.Contains(out, "theme") {
		t.Fatalf("filtered settings missing Theme row:\n%s", out)
	}
	if strings.Contains(out, "Format filter") || strings.Contains(out, "Library sort") {
		t.Fatalf("filtered settings kept unrelated fields:\n%s", out)
	}
}

func TestSettingsSearchMatchesValuesAndSections(t *testing.T) {
	a := settingsSearchApp(t)
	a.activeOvl = overlaySettings
	a.settingsQuery = "player"
	out := auditANSI.ReplaceAllString(a.renderSettingsOverlay(), "")
	if !strings.Contains(out, "Right panel") {
		t.Fatalf("value match missing Right panel row:\n%s", out)
	}
	if strings.Contains(out, "Format filter") {
		t.Fatalf("unrelated field shown:\n%s", out)
	}
	// Section header shown for the matched field.
	if !strings.Contains(out, T("settings_section_ui")) {
		t.Fatalf("section header missing:\n%s", out)
	}
}

func TestSettingsSearchCancelAndCloseClear(t *testing.T) {
	a := settingsSearchApp(t)
	a.W, a.H = 120, 70
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("sort")
	a.applySearchInputValue()
	if a.settingsActive != settingsFieldSort {
		t.Fatalf("active = %v, want sort", a.settingsActive)
	}
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlaySettings || a.settingsQuery != "" {
		t.Fatalf("after Esc ovl=%v query=%q", a.activeOvl, a.settingsQuery)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "Format filter") || !strings.Contains(out, "Library sort") {
		t.Fatalf("full settings not restored:\n%s", out)
	}
	// Filter then close: reopening shows all fields and empty input.
	a.settingsQuery = "sort"
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone || a.settingsQuery != "" || a.searchInput.Value() != "" {
		t.Fatalf("close left ovl=%v query=%q input=%q", a.activeOvl, a.settingsQuery, a.searchInput.Value())
	}
	a.handleKey(runeMsg(","))
	if a.activeOvl != overlaySettings || a.settingsQuery != "" {
		t.Fatalf("reopen ovl=%v query=%q", a.activeOvl, a.settingsQuery)
	}
}

func TestSettingsSearchEmptyStateAndNavigation(t *testing.T) {
	a := settingsSearchApp(t)
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("zzzzzz")
	a.applySearchInputValue()
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "zzzzzz") {
		t.Fatalf("empty state missing query:\n%s", out)
	}
	if strings.Contains(out, "Format filter") {
		t.Fatalf("empty state shows fields:\n%s", out)
	}
	// Enter with no matches does not change settings.
	before := a.settingsActive
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.settingsActive != before {
		t.Fatalf("empty filter moved active field: %v -> %v", before, a.settingsActive)
	}

	// Filter to the three step fields and navigate within them.
	b := settingsSearchApp(t)
	b.settingsQuery = "step"
	b.settingsActive = settingsFieldSeekStep
	b.handleKey(runeMsg("j"))
	if b.settingsActive != settingsFieldVolumeStep {
		t.Fatalf("j on filtered = %v, want volume step", b.settingsActive)
	}
	b.handleKey(runeMsg("j"))
	if b.settingsActive != settingsFieldLyricsOffsetStep {
		t.Fatalf("j on filtered = %v, want lyrics offset step", b.settingsActive)
	}
	b.handleKey(runeMsg("j"))
	if b.settingsActive != settingsFieldSeekStep {
		t.Fatalf("j wrap = %v, want seek step", b.settingsActive)
	}
	b.handleKey(runeMsg("k"))
	if b.settingsActive != settingsFieldLyricsOffsetStep {
		t.Fatalf("k = %v, want lyrics offset step", b.settingsActive)
	}
}

func TestSettingsSearchEditRetainsQuery(t *testing.T) {
	a := settingsSearchApp(t)
	a.settingsQuery = "speed"
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlaySettingsSearch || a.searchInput.Value() != "speed" {
		t.Fatalf("re-edit ovl=%v input=%q", a.activeOvl, a.searchInput.Value())
	}
}
