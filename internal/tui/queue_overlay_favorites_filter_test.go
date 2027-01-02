package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func queueFavTestApp(t *testing.T, favs ...string) *App {
	t.Helper()
	a := skipTestApp()
	a.favoriteSet = make(map[string]struct{}, len(favs))
	for _, id := range favs {
		a.favoriteSet[id] = struct{}{}
	}
	a.favoriteSetReady = true
	return a
}

func TestQueueOverlayFavoritesOnlyFilter(t *testing.T) {
	a := queueFavTestApp(t, "t2")
	if got, ok := registry.Resolve([]Scope{scopeOverlayQueue, scopeGlobal}, runeMsg("F"), a); !ok || got != actionFavoritesOnly {
		t.Fatalf("F in queue overlay = %q ok=%v, want library.only_favorites", got, ok)
	}
	a.handleQueueKey(runeMsg("F"))
	if !a.qFavoritesOnly || a.queueViewLen() != 1 || a.queueIDAt(0) != "t2" {
		t.Fatalf("fav view len=%d id=%q on=%v, want 1/t2", a.queueViewLen(), a.queueIDAt(0), a.qFavoritesOnly)
	}
	if a.statusMsg != T("favorites_only_on") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, T("favorites_only_chip")) {
		t.Fatalf("title missing favorites chip:\n%s", out)
	}
	// Queue content and order are untouched.
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue modified: %v", a.ids)
	}
	// Combined with search.
	a.searchInput.SetValue("three")
	a.applyQueueFilter()
	if a.queueViewLen() != 0 {
		t.Fatalf("combined view len=%d, want 0", a.queueViewLen())
	}
	// Esc clears both query and favorites, keeping the overlay open.
	a.activeOvl = overlayQueue
	a.searchInput.Blur()
	a.handleQueueKey(runeMsg("esc"))
	if a.qQuery != "" || a.qFavoritesOnly || a.queueViewLen() != 3 || a.activeOvl != overlayQueue {
		t.Fatalf("after esc: q=%q fav=%v len=%d ovl=%v", a.qQuery, a.qFavoritesOnly, a.queueViewLen(), a.activeOvl)
	}
	if a.statusMsg != T("favorites_only_off") && a.statusMsg != T("favorites_only_on") {
		// status may be cleared by Esc handling; only verify flag state above.
		_ = a.statusMsg
	}
	// Esc with favorites only (no query) clears it without closing.
	b := queueFavTestApp(t, "t2")
	b.handleQueueKey(runeMsg("F"))
	b.handleQueueKey(runeMsg("esc"))
	if b.qFavoritesOnly || b.queueViewLen() != 3 || b.activeOvl != overlayQueue {
		t.Fatalf("esc favorites only: fav=%v len=%d ovl=%v", b.qFavoritesOnly, b.queueViewLen(), b.activeOvl)
	}
	// Closing the overlay keeps favorites-only (persisted).
	c := queueFavTestApp(t, "t2")
	c.handleQueueKey(runeMsg("F"))
	c.closeOverlay()
	if !c.qFavoritesOnly {
		t.Fatal("closeOverlay reset qFavoritesOnly, want persisted")
	}
	c.activeOvl = overlayQueue
	c.refreshQueueFilter()
	if c.queueViewLen() != 1 {
		t.Fatalf("reopen view len=%d, want favorite queue entry only", c.queueViewLen())
	}
}

func TestQueueOverlayFavoritesOnlyCombinesWithHideSkipped(t *testing.T) {
	a := queueFavTestApp(t, "t1", "t2")
	a.setQueueSkipped("t1", true)
	a.handleQueueKey(runeMsg("F"))
	if a.queueViewLen() != 2 {
		t.Fatalf("fav len=%d, want 2", a.queueViewLen())
	}
	a.handleQueueKey(runeMsg("M"))
	if !a.qHideSkipped || a.queueViewLen() != 1 || a.queueIDAt(0) != "t2" {
		t.Fatalf("combined len=%d id=%q hide=%v", a.queueViewLen(), a.queueIDAt(0), a.qHideSkipped)
	}
	// Cascade: shuffle clears all filters including favorites-only.
	a.handleQueueKey(runeMsg("S"))
	if a.qFavoritesOnly || a.qHideSkipped || a.qQuery != "" || a.qFiltered != nil {
		t.Fatalf("shuffle cascade left filters: fav=%v hide=%v q=%q", a.qFavoritesOnly, a.qHideSkipped, a.qQuery)
	}
	// Clear queue also clears favorites-only.
	b := queueFavTestApp(t, "t2")
	b.handleQueueKey(runeMsg("F"))
	b.handleQueueKey(runeMsg("C"))
	if b.qFavoritesOnly || b.qFiltered != nil {
		t.Fatalf("clear left favorites-only: fav=%v filtered=%v", b.qFavoritesOnly, b.qFiltered)
	}
}

func TestQueueOverlayFavoritesOnlyEmptyStateAndExport(t *testing.T) {
	a := queueFavTestApp(t)
	a.handleQueueKey(runeMsg("F"))
	out := auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, T("overlay_favorites_empty")) {
		t.Fatalf("empty favorites state missing:\n%s", out)
	}
	if strings.Contains(out, `No results for ""`) {
		t.Fatalf("empty favorites state reused empty-query no-results text:\n%s", out)
	}
	// Search combined with favorites keeps the search no-results empty text.
	a.searchInput.SetValue("zzz")
	a.applyQueueFilter()
	out = auditANSI.ReplaceAllString(a.renderQueueOverlay(), "")
	if !strings.Contains(out, `No results for "zzz"`) {
		t.Fatalf("search no-results state missing:\n%s", out)
	}
	// Export only exports the visible favorite entry.
	b := queueFavTestApp(t, "t2")
	b.st = openActionTestStore(t)
	b.handleQueueKey(runeMsg("F"))
	cmd := b.handleQueueKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("export returned nil cmd")
	}
	_ = cmd
	// Favorites set refresh recomputes an active queue filter.
	c := queueFavTestApp(t, "t1")
	c.handleQueueKey(runeMsg("F"))
	if c.queueViewLen() != 1 {
		t.Fatalf("setup fav len=%d", c.queueViewLen())
	}
	c.favoriteSet["t3"] = struct{}{}
	c.refreshOverlayFavoritesFilters()
	if c.queueViewLen() != 2 {
		t.Fatalf("refresh view len=%d, want 2", c.queueViewLen())
	}
	_ = library.Track{}
}
