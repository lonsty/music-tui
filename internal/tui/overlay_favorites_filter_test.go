package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func overlayFavoritesTestApp(t *testing.T, tracks []library.Track, favs ...string) *App {
	t.Helper()
	a := testApp(tracks...)
	a.W, a.H = 110, 32
	a.mqRow = NewMarquee("", marqueeSep)
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.favoriteSet = make(map[string]struct{}, len(favs))
	for _, id := range favs {
		a.favoriteSet[id] = struct{}{}
	}
	a.favoriteSetReady = true
	return a
}

func TestRecentOverlayFavoritesOnly(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2": {}}
	a.activeOvl = overlayRecent
	// F resolves to library.only_favorites in the recent overlay.
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent}, runeMsg("F"), a); !ok || got != actionFavoritesOnly {
		t.Fatalf("F in recent = %q ok=%v", got, ok)
	}
	a.handleRecentKey(runeMsg("F"))
	if !a.rFavoritesOnly || a.recentViewLen() != 1 {
		t.Fatalf("fav view len=%d on=%v, want 1", a.recentViewLen(), a.rFavoritesOnly)
	}
	if a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("row 0 = %q, want t2", a.recentTrackAt(0).ID)
	}
	if a.statusMsg != T("favorites_only_on") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if !strings.Contains(out, "Favorites only") {
		t.Fatalf("title missing favorites chip:\n%s", out)
	}
	// Combined with search.
	a.searchInput.SetValue("blue")
	a.applyRecentFilter()
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("combined = len %d", a.recentViewLen())
	}
	// Esc clears the query first, keeping favorites-only.
	a.activeOvl = overlayRecentSearch
	a.handleRecentSearchAction(actionSearchCancel, runeMsg("esc"))
	if a.rQuery != "" || !a.rFavoritesOnly || a.recentViewLen() != 1 {
		t.Fatalf("after search cancel: q=%q fav=%v len=%d", a.rQuery, a.rFavoritesOnly, a.recentViewLen())
	}
	// Next Esc clears favorites-only, next closes the overlay.
	a.handleRecentKey(runeMsg("esc"))
	if a.rFavoritesOnly || a.recentViewLen() != 3 || a.activeOvl != overlayRecent {
		t.Fatalf("after esc: fav=%v len=%d ovl=%v", a.rFavoritesOnly, a.recentViewLen(), a.activeOvl)
	}
	// Favorites-only is not persisted and closes with the overlay.
	a.handleRecentKey(runeMsg("F"))
	if !a.rFavoritesOnly {
		t.Fatal("F did not re-enable")
	}
	a.handleRecentKey(runeMsg("esc"))
	a.handleRecentKey(runeMsg("esc"))
	if a.activeOvl != overlayNone || a.rFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v", a.activeOvl, a.rFavoritesOnly)
	}
	// Empty state when favorites are not loaded / empty.
	b := overlayFavoritesTestApp(t, []library.Track{{ID: "x", Path: "/m/x.mp3", Title: "X", FileFormat: "MP3"}})
	b.favoriteSet = map[string]struct{}{}
	b.activeOvl = overlayRecent
	b.recentTracks = []library.Track{{ID: "x", Path: "/m/x.mp3", Title: "X", FileFormat: "MP3"}}
	b.handleRecentKey(runeMsg("F"))
	empty := auditANSI.ReplaceAllString(b.renderRecentOverlay(), "")
	if !strings.Contains(empty, T("overlay_favorites_empty")) {
		t.Fatalf("empty favorites state missing:\n%s", empty)
	}
}

func TestTopPlayedOverlayFavoritesOnly(t *testing.T) {
	a, _ := newTopPlayedApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2": {}}
	openTopPlayed(t, a)
	a.handleTopPlayedKey(runeMsg("F"))
	if !a.tpFavoritesOnly || a.topPlayedViewLen() != 1 {
		t.Fatalf("fav len=%d on=%v", a.topPlayedViewLen(), a.tpFavoritesOnly)
	}
	if a.topPlayedAt(0).Track.ID != "t2" {
		t.Fatalf("row 0 = %q", a.topPlayedAt(0).Track.ID)
	}
	out := auditANSI.ReplaceAllString(a.renderTopPlayedOverlay(), "")
	if !strings.Contains(out, "Favorites only") {
		t.Fatalf("title missing chip:\n%s", out)
	}
	// Search combines and Esc cascades.
	a.searchInput.SetValue("autumn")
	a.applyTopPlayedFilter()
	if a.topPlayedViewLen() != 0 {
		t.Fatalf("combined len=%d, want 0", a.topPlayedViewLen())
	}
	a.handleTopPlayedKey(runeMsg("esc"))
	if a.tpQuery != "" || !a.tpFavoritesOnly {
		t.Fatalf("esc order: q=%q fav=%v", a.tpQuery, a.tpFavoritesOnly)
	}
	a.handleTopPlayedKey(runeMsg("F"))
	a.closeOverlay()
	if a.tpFavoritesOnly {
		t.Fatal("close did not reset favorites-only")
	}
}

func TestDuplicatesOverlayFavoritesOnly(t *testing.T) {
	a := duplicatesSortApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"r1": {}}
	a.handleDuplicatesKey(runeMsg("F"))
	if !a.dupFavoritesOnly || a.duplicatesViewLen() != 1 {
		t.Fatalf("fav len=%d on=%v", a.duplicatesViewLen(), a.dupFavoritesOnly)
	}
	g, ok := a.duplicatesAt(0)
	if !ok || len(g.Tracks) == 0 || g.Tracks[0].Title != "Red" {
		t.Fatalf("fav group = %+v ok=%v", g, ok)
	}
	out := auditANSI.ReplaceAllString(a.renderDuplicatesOverlay(), "")
	if !strings.Contains(out, "Favorites only") {
		t.Fatalf("title missing chip:\n%s", out)
	}
	// Search combine + Esc cascade.
	a.searchInput.SetValue("Red")
	a.applyDuplicatesFilter()
	if a.duplicatesViewLen() != 1 {
		t.Fatalf("combined len=%d", a.duplicatesViewLen())
	}
	a.handleDuplicatesKey(runeMsg("esc"))
	if a.dupQuery != "" || !a.dupFavoritesOnly {
		t.Fatalf("esc order q=%q fav=%v", a.dupQuery, a.dupFavoritesOnly)
	}
	a.handleDuplicatesKey(runeMsg("esc"))
	if a.dupFavoritesOnly || a.activeOvl != overlayDuplicates {
		t.Fatalf("second esc: fav=%v ovl=%v, want favorites cleared with overlay open", a.dupFavoritesOnly, a.activeOvl)
	}
	a.handleDuplicatesKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("third esc: ovl=%v, want closed", a.activeOvl)
	}
}

func TestListeningStatsOverlayFavoritesOnly(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t1": {}}
	a.handleListeningStatsKey(runeMsg("F"))
	if !a.lsFavoritesOnly {
		t.Fatal("F did not enable favorites-only")
	}
	if a.lsStats.TotalPlays != 2 || len(a.lsStats.TopTracks) != 1 || a.lsStats.TopTracks[0].ID != "t1" {
		t.Fatalf("fav stats = %+v", a.lsStats)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Favorites only") {
		t.Fatalf("title missing chip:\n%s", out)
	}
	// Search + Esc cascade.
	a.searchInput.SetValue("gamma")
	a.applyListeningStatsFilter()
	if a.lsStats.TotalPlays != 0 {
		t.Fatalf("combined plays = %d, want 0", a.lsStats.TotalPlays)
	}
	a.handleListeningStatsKey(runeMsg("esc"))
	if a.lsQuery != "" || !a.lsFavoritesOnly || a.lsStats.TotalPlays != 2 {
		t.Fatalf("after esc: q=%q fav=%v plays=%d", a.lsQuery, a.lsFavoritesOnly, a.lsStats.TotalPlays)
	}
	a.handleListeningStatsKey(runeMsg("esc"))
	if a.lsFavoritesOnly || a.lsStats.TotalPlays != 3 {
		t.Fatalf("after second esc: fav=%v plays=%d", a.lsFavoritesOnly, a.lsStats.TotalPlays)
	}
	a.handleListeningStatsKey(runeMsg("F"))
	a.handleListeningStatsKey(runeMsg("esc"))
	a.handleListeningStatsKey(runeMsg("esc"))
	if a.activeOvl != overlayNone || a.lsFavoritesOnly {
		t.Fatalf("close: ovl=%v fav=%v", a.activeOvl, a.lsFavoritesOnly)
	}
}

func TestOverlayFavoritesRefreshOnMemberChange(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2": {}}
	a.handleRecentKey(runeMsg("F"))
	if a.recentViewLen() != 1 {
		t.Fatalf("fav len = %d", a.recentViewLen())
	}
	// Removing t2 from favorites recomputes the overlay view.
	a.Update(favoriteChangedMsg{trackID: "t2", isFavorite: false, trackTitle: "Blue Moon"})
	if a.recentViewLen() != 0 {
		t.Fatalf("after unfavorite len = %d, want 0", a.recentViewLen())
	}
	// Adding t1 shows it again.
	a.Update(favoriteChangedMsg{trackID: "t1", isFavorite: true, trackTitle: "Blue in Green"})
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t1" {
		t.Fatalf("after favorite len=%d id=%q", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
}

func TestOverlayFavoritesKeyListedInReadme(t *testing.T) {
	if !strings.Contains(ReadmeKeyTables(), "Toggle favorites-only filter") {
		t.Fatal("README key tables missing favorites-only action")
	}
}
