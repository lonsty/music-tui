package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHelpSearchEmptyStateShowsEditHint(t *testing.T) {
	a := helpSearchApp()
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("zzzzzz")
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	out := auditANSI.ReplaceAllString(a.renderHelpOverlay(), "")
	if !strings.Contains(out, `No results for "zzzzzz"`) {
		t.Fatalf("missing no-results text:\n%s", out)
	}
	if !strings.Contains(out, T("search_edit_hint")) {
		t.Fatalf("missing edit-search hint:\n%s", out)
	}
	bd, ok := registry.bindingFor(actionHelpSearch)
	if !ok {
		t.Fatal("no help search binding")
	}
	if !strings.Contains(out, bd.ShortKey) {
		t.Fatalf("missing help search chip %q:\n%s", bd.ShortKey, out)
	}
	if strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("help empty state should not say Clear the filter:\n%s", out)
	}
}

func TestSettingsSearchEmptyStateShowsEditHint(t *testing.T) {
	a := settingsSearchApp(t)
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("zzzzzz")
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	out := auditANSI.ReplaceAllString(a.renderSettingsOverlay(), "")
	if !strings.Contains(out, `No results for "zzzzzz"`) {
		t.Fatalf("missing no-results text:\n%s", out)
	}
	if !strings.Contains(out, T("search_edit_hint")) {
		t.Fatalf("missing edit-search hint:\n%s", out)
	}
	bd, ok := registry.bindingFor(actionSettingsSearch)
	if !ok {
		t.Fatal("no settings search binding")
	}
	if !strings.Contains(out, bd.ShortKey) {
		t.Fatalf("missing settings search chip %q:\n%s", bd.ShortKey, out)
	}
	if strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("settings empty state should not say Clear the filter:\n%s", out)
	}
}

func TestOtherSearchEmptyStatesKeepClearHint(t *testing.T) {
	a := testApp()
	a.W, a.H = 100, 30
	a.searchInput.SetValue("zzzz-nothing")
	a.applyFilter()
	out := auditANSI.ReplaceAllString(a.renderSharedTrackList(a.localTrackListCtx(), 80, 12), "")
	if !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("local no-results state lost clear hint:\n%s", out)
	}
	if strings.Contains(out, T("search_edit_hint")) {
		t.Fatalf("local no-results state should keep clear hint:\n%s", out)
	}
}
