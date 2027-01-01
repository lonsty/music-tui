package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
)

func TestQueueHideSkippedChipAndEmptyState(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := skipTestApp()
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("M"))
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, "⊘ 1 hidden") {
		t.Fatalf("hidden chip missing:\n%s", out)
	}
	if !strings.Contains(out, "❮M❯") {
		t.Fatalf("hidden chip key hint missing:\n%s", out)
	}
	if strings.Contains(out, "⊘ 1 ") && strings.Contains(out, "\n"+strings.Repeat(" ", 5)+"⊘ 1") {
		// Only the hidden chip should carry the ⊘ 1 prefix on the title row.
		if strings.Count(out, "⊘ 1") != 1 {
			t.Fatalf("unexpected skip-count badge alongside hidden chip:\n%s", out)
		}
	}
	// Ascii output must stay free of SGR.
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii hidden chip view contains SGR")
	}
	// Toggling off removes the chip.
	a.handleQueueKey(runeMsg("M"))
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if strings.Contains(out, "hidden") {
		t.Fatalf("hidden chip still shown after M toggle:\n%s", out)
	}
}

func TestQueueHideSkippedAllHiddenEmptyState(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := skipTestApp()
	for _, id := range []string{"t1", "t2", "t3"} {
		a.setQueueSkipped(id, true)
	}
	a.handleQueueKey(runeMsg("M"))
	if a.queueViewLen() != 0 {
		t.Fatalf("view len = %d, want 0", a.queueViewLen())
	}
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, T("queue_hide_skipped_empty")) {
		t.Fatalf("all-hidden empty state missing:\n%s", out)
	}
	if !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("clear hint missing in all-hidden empty state:\n%s", out)
	}
	if strings.Contains(out, `No results for ""`) {
		t.Fatalf("all-hidden state reused empty-query no-results text:\n%s", out)
	}
	if !strings.Contains(out, "⊘ 3 hidden") {
		t.Fatalf("hidden chip missing with all entries hidden:\n%s", out)
	}
	// Adding a non-matching search query switches to the search empty state.
	a.searchInput.SetValue("zzz")
	a.applyQueueFilter()
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, `No results for "zzz"`) {
		t.Fatalf("search no-results state missing:\n%s", out)
	}
	if strings.Contains(out, T("queue_hide_skipped_empty")) {
		t.Fatalf("search empty state still showed all-hidden text:\n%s", out)
	}
}

func TestQueueHideSkippedChipOmittedWhenNarrow(t *testing.T) {
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	a := skipTestApp()
	// A long query makes the title row too narrow to also carry the hidden
	// chip, so the chip must be omitted instead of overflowing the panel.
	a.setQueueSkipped("t2", true)
	a.handleQueueKey(runeMsg("M"))
	if !a.qHideSkipped {
		t.Fatal("hide-skipped not active")
	}
	a.qQuery = "zzz-no-match-query-long-title-budget"
	a.rebuildQueueVisibleFilter()
	if chip := a.queueHideSkippedChip(); chip == "" {
		t.Fatal("helper returned empty chip")
	}
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if strings.Contains(out, "hidden") {
		t.Fatalf("hidden chip shown despite narrow title budget:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if w := strWidth(line); w > a.W {
			t.Fatalf("overlay line overflows: width %d: %q", w, line)
		}
	}
	_ = library.Track{}
}
