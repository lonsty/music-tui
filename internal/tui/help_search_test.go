package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
)

func helpSearchApp() *App {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "Artist A"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "Artist B"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.activeOvl = overlayHelp
	a.ovlScrollRow = 0
	return a
}

func TestHelpSearchFiltersByQuery(t *testing.T) {
	a := helpSearchApp()
	cmd := a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayHelpSearch {
		t.Fatalf("activeOvl = %v, want overlayHelpSearch", a.activeOvl)
	}
	_ = cmd
	for _, r := range "queue" {
		a.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.helpQuery != "queue" {
		t.Fatalf("helpQuery = %q, want queue", a.helpQuery)
	}
	// Enter closes the input keeping the filter.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.activeOvl != overlayHelp {
		t.Fatalf("after Enter activeOvl = %v, want overlayHelp", a.activeOvl)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "Open play queue") {
		t.Fatalf("filtered help missing queue rows:\n%s", out)
	}
	if strings.Contains(out, "Toggle 8-bit") {
		t.Fatalf("filtered help kept unrelated row:\n%s", out)
	}
	if !strings.Contains(out, "queue") {
		t.Fatalf("filtered title missing query chip:\n%s", out)
	}
}

func TestHelpSearchCancelClearsFilter(t *testing.T) {
	a := helpSearchApp()
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("queue")
	a.applySearchInputValue()
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayHelp || a.helpQuery != "" {
		t.Fatalf("after Esc ovl=%v query=%q", a.activeOvl, a.helpQuery)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "Add all visible tracks to queue tail") || !strings.Contains(out, "Rate track") {
		t.Fatalf("full help rows not restored:\n%s", out)
	}
}

func TestHelpSearchEmptyState(t *testing.T) {
	a := helpSearchApp()
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("zzzzzz")
	a.applySearchInputValue()
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "zzzzzz") {
		t.Fatalf("empty state missing query:\n%s", out)
	}
	if strings.Contains(out, "Global") {
		t.Fatalf("empty state should not show sections:\n%s", out)
	}
}

func TestHelpSearchClosingHelpClearsQuery(t *testing.T) {
	a := helpSearchApp()
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("queue")
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if a.helpQuery != "queue" || a.activeOvl != overlayHelp {
		t.Fatalf("setup failed: %q %v", a.helpQuery, a.activeOvl)
	}
	// Esc on the help overlay closes it and clears the query.
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("help not closed: %v", a.activeOvl)
	}
	if a.helpQuery != "" {
		t.Fatalf("helpQuery not cleared: %q", a.helpQuery)
	}
	a.handleKey(runeMsg("?"))
	if a.activeOvl != overlayHelp || a.helpQuery != "" || a.searchInput.Value() != "" {
		t.Fatalf("reopen state: ovl=%v query=%q input=%q", a.activeOvl, a.helpQuery, a.searchInput.Value())
	}
}

func TestHelpSearchReEditPreservesQuery(t *testing.T) {
	a := helpSearchApp()
	a.handleKey(runeMsg("/"))
	a.searchInput.SetValue("sort")
	a.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayHelpSearch {
		t.Fatalf("activeOvl = %v, want overlayHelpSearch", a.activeOvl)
	}
	if a.searchInput.Value() != "sort" {
		t.Fatalf("input = %q, want sort", a.searchInput.Value())
	}
	// Esc inside search returns to filtered help (does not close help).
	a.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayHelp || a.helpQuery != "" {
		t.Fatalf("after search Esc: ovl=%v query=%q", a.activeOvl, a.helpQuery)
	}
}

func TestHelpSearchKeyResolves(t *testing.T) {
	a := helpSearchApp()
	got, ok := registry.Resolve([]Scope{scopeOverlayHelp, scopeGlobal}, runeMsg("/"), a)
	if !ok || got != actionHelpSearch {
		t.Fatalf("/ in help resolved to %q ok=%v", got, ok)
	}
}
