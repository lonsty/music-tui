package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestRecentAndTopPlayedSortChips(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a, _ := newRecentSearchApp(t)
	if out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), ""); strings.Contains(out, "↓") {
		t.Fatalf("default recent overlay rendered a descending chip:\n%s", out)
	}
	// Sort by title ascending shows chip "Title" only.
	a.recentSort = recentSortTitle
	a.recentSortDesc = false
	out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if !strings.Contains(out, "Title") || strings.Contains(out, "↓") {
		t.Fatalf("recent title chip wrong:\n%s", out)
	}
	// Descending shows "Title ↓".
	a.recentSortDesc = true
	out = auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if !strings.Contains(out, "Title ↓") {
		t.Fatalf("recent descending chip missing:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii recent overlay contains SGR")
	}
	// Search mode hides the chip.
	a.activeOvl = overlayRecentSearch
	a.searchInput.SetValue("blue")
	a.applyRecentFilter()
	out = auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if strings.Contains(out, "Title ↓") {
		t.Fatalf("recent search mode rendered sort chip:\n%s", out)
	}
	// Chinese label.
	a.activeOvl = overlayRecent
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if !strings.Contains(out, T("sort_title")+" ↓") {
		t.Fatalf("zh recent sort chip missing:\n%s", out)
	}
	SetLang(LangEN)

	// Top played overlay: default shows no chip; rating shows "Rating".
	b, _ := newTopPlayedApp(t)
	openTopPlayed(t, b)
	if out := auditANSI.ReplaceAllString(b.renderTopPlayedOverlay(), ""); strings.Contains(out, "↓") {
		t.Fatalf("default top-played overlay rendered a descending chip:\n%s", out)
	}
	b.tpSort = topPlayedSortRating
	b.tpSortDesc = false
	out = auditANSI.ReplaceAllString(b.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "Rating") || strings.Contains(out, "↓") {
		t.Fatalf("top-played rating chip wrong:\n%s", out)
	}
	b.tpSortDesc = true
	out = auditANSI.ReplaceAllString(b.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "Rating ↓") {
		t.Fatalf("top-played descending chip missing:\n%s", out)
	}
	// Narrow terminal: chip omitted when the title would overflow.
	b.W = 40
	b.H = 24
	innerW := b.overlayInnerW(idealOverlayW, minOverlayW)
	out = auditANSI.ReplaceAllString(b.renderTopPlayedOverlay(), "")
	for _, line := range strings.Split(out, "\n") {
		if w := strWidth(line); w > b.W && strings.TrimSpace(line) != "" {
			t.Fatalf("narrow top-played line overflows (inner %d): %q", innerW, line)
		}
	}
	// Helper directly reflects default vs non-default.
	c, _ := newTopPlayedApp(t)
	if chip := c.topPlayedOverlaySortChip(); chip != "" {
		t.Fatalf("default top-played chip = %q, want empty", chip)
	}
	d, _ := newRecentSearchApp(t)
	if chip := d.recentOverlaySortChip(); chip != "" {
		t.Fatalf("default recent chip = %q, want empty", chip)
	}
}
