package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestQueueOverlaySortChip(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := queueSortApp()
	// Default order: no sort chip.
	if out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), ""); strings.Contains(out, "↓") || strings.Contains(out, "Title") {
		t.Fatalf("default order rendered a sort chip:\n%s", out)
	}
	// Cycle to title order: chip shows "Title".
	a.handleQueueKey(runeMsg("o"))
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "Title") {
		t.Fatalf("title sort chip missing:\n%s", out)
	}
	if strings.Contains(out, "↓") {
		t.Fatalf("ascending sort chip has descending suffix:\n%s", out)
	}
	// Descending: chip shows "Title ↓".
	a.handleQueueKey(runeMsg("O"))
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "Title ↓") {
		t.Fatalf("descending sort chip missing:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii sort chip view contains SGR")
	}
	// Search mode hides the chip.
	a.activeOvl = overlayQueueSearch
	a.searchInput.SetValue("e")
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if strings.Contains(out, "Title ↓") {
		t.Fatalf("search mode rendered sort chip:\n%s", out)
	}
	// Chinese label follows the active language.
	a.activeOvl = overlayQueue
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, T("sort_title")+" ↓") {
		t.Fatalf("zh descending sort chip missing (%q):\n%s", T("sort_title")+" ↓", out)
	}
}

func TestQueueOverlaySortChipOmittedWhenNarrow(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := queueSortApp()
	a.queueSortOrder = library.SortPlayCount
	a.queueSortDesc = true
	if chip := a.queueSortChip(); !strings.Contains(chip, "↓") {
		t.Fatalf("chip = %q, want descending suffix", chip)
	}
	// Very long query chip leaves no budget for the sort chip.
	a.qQuery = "a-very-long-search-query-that-fills-the-title-row"
	a.rebuildQueueVisibleFilter()
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if strings.Contains(out, "↓") {
		t.Fatalf("sort chip shown despite narrow title budget:\n%s", out)
	}
}
