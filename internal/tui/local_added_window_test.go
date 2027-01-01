package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func addedWindowApp(t *testing.T) *App {
	t.Helper()
	restoreLangIcons(t)
	SetLang(LangEN)
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	old := addedWindowNow
	addedWindowNow = func() time.Time { return now }
	t.Cleanup(func() { addedWindowNow = old })
	tracks := []library.Track{
		{ID: "today", Path: "/m/today.mp3", Title: "Today", Artist: "A", Album: "Fresh", Duration: time.Minute, AddedAt: now.Add(-time.Hour)},
		{ID: "week", Path: "/m/week.mp3", Title: "Week", Artist: "B", Album: "Fresh", Duration: time.Minute, AddedAt: now.Add(-5 * 24 * time.Hour)},
		{ID: "month", Path: "/m/month.mp3", Title: "Month", Artist: "A", Album: "Older", Duration: time.Minute, AddedAt: now.Add(-20 * 24 * time.Hour)},
		{ID: "m-year", Path: "/m/year.mp3", Title: "Year", Artist: "C", Album: "Older", Duration: time.Minute, AddedAt: now.Add(-200 * 24 * time.Hour)},
		{ID: "zero", Path: "/m/zero.mp3", Title: "Zero", Artist: "D", Album: "Unknown", Duration: time.Minute},
	}
	a := testApp(tracks...)
	a.W, a.H = 110, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.applyFilter()
	return a
}

func TestAddedWindowCycleAndFilter(t *testing.T) {
	a := addedWindowApp(t)
	check := func(query string, want string) {
		t.Helper()
		a.searchInput.SetValue(query)
		a.applyFilter()
		var ids []string
		for i := 0; i < a.filteredLen(); i++ {
			ids = append(ids, a.filteredTrack(i).ID)
		}
		if got := strings.Join(ids, ","); got != want {
			t.Fatalf("query %q = %q, want %q (window=%d)", query, got, want, a.addedWindowDays)
		}
	}
	a.handleKey(runeMsg("N"))
	if a.addedWindowDays != 1 {
		t.Fatalf("window = %d, want 1", a.addedWindowDays)
	}
	if !strings.Contains(a.statusMsg, "1 day") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.searchInput.SetValue("")
	a.applyFilter()
	if got := filteredIDs(a); strings.Join(got, ",") != "today" {
		t.Fatalf("1d filtered = %v", got)
	}
	out := auditANSI.ReplaceAllString(a.View(), "")
	if !strings.Contains(out, "Added: last 1 day") {
		t.Fatalf("header missing window chip:\n%s", out)
	}
	a.handleKey(runeMsg("N")) // 7 days
	if got := filteredIDs(a); strings.Join(got, ",") != "today,week" {
		t.Fatalf("7d filtered = %v", got)
	}
	a.handleKey(runeMsg("N")) // 30 days
	if got := filteredIDs(a); len(got) != 3 {
		t.Fatalf("30d filtered = %v", got)
	}
	check("a:older", "month")
	check("t:month", "month")
	a.searchInput.SetValue("")
	a.applyFilter()
	a.handleKey(runeMsg("N")) // 90
	if got := filteredIDs(a); len(got) != 3 {
		t.Fatalf("90d filtered = %v, zero AddedAt must be excluded", got)
	}
	a.handleKey(runeMsg("N")) // 365
	if got := filteredIDs(a); len(got) != 4 {
		t.Fatalf("365d filtered = %v, zero AddedAt must be excluded", got)
	}
	a.handleKey(runeMsg("N")) // all
	a.searchInput.SetValue("")
	a.applyFilter()
	if a.addedWindowDays != 0 {
		t.Fatalf("window did not wrap to all: %d", a.addedWindowDays)
	}
	if a.addedWindowChip() != "" {
		t.Fatalf("chip still rendered: %q", a.addedWindowChip())
	}
	if got := filteredIDs(a); len(got) != 5 {
		t.Fatalf("all filtered = %v", got)
	}
}

func TestAddedWindowFiltersGroupsAndDrilldown(t *testing.T) {
	a := addedWindowApp(t)
	a.handleKey(runeMsg("N"))
	a.handleKey(runeMsg("N")) // 7 days
	a.view = libraryViewAlbums
	a.groupsBuilt = false
	groups := a.activeGroups()
	total := 0
	for _, g := range groups {
		total += len(g.IDs)
		if g.Title != "Fresh" {
			t.Fatalf("group %q outside window", g.Title)
		}
	}
	if total != 2 {
		t.Fatalf("group tracks = %d, want 2 (zero AddedAt excluded)", total)
	}
	for i, g := range groups {
		if len(g.IDs) == 2 {
			a.groupCursor = i
		}
	}
	a.enterGroup()
	ids := filteredIDs(a)
	if len(ids) != 1 {
		t.Fatalf("drilldown = %v, want one track of the selected group", ids)
	}
}

func TestAddedWindowEscCascadeAndFavorites(t *testing.T) {
	a, _ := favoritesOnlyApp(t)
	addedWindowNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC) }
	a.tracks[0].AddedAt = addedWindowNow()
	a.tracks[1].AddedAt = addedWindowNow()
	a.tracks[2].AddedAt = addedWindowNow().AddDate(0, 0, -30)
	a.handleKey(runeMsg("N")) // 1 day
	a.handleKey(runeMsg("F")) // favorites only (t1)
	a.searchInput.SetValue("song")
	a.lastQuery = "song"
	a.applyFilter()
	if got := filteredIDs(a); strings.Join(got, ",") != "t1" {
		t.Fatalf("combined = %v", got)
	}
	// First Esc clears the query and the favorites filter, keeping the window.
	a.handleKey(runeMsg("esc"))
	if strings.TrimSpace(a.searchInput.Value()) != "" || a.favoritesOnly || a.addedWindowDays == 0 {
		t.Fatalf("after first esc query=%q fav=%v window=%d", a.searchInput.Value(), a.favoritesOnly, a.addedWindowDays)
	}
	if got := filteredIDs(a); strings.Join(got, ",") != "t1,t2" {
		t.Fatalf("after first esc = %v", got)
	}
	// Second Esc clears the window.
	a.handleKey(runeMsg("esc"))
	if a.addedWindowDays != 0 {
		t.Fatalf("after second esc window=%d", a.addedWindowDays)
	}
	if got := filteredIDs(a); len(got) != 3 {
		t.Fatalf("after second esc = %v", got)
	}
}

func TestAddedWindowPersistedAndPlaylistUnaffected(t *testing.T) {
	a, st := favoritesOnlyApp(t)
	a.handleKey(runeMsg("N"))
	if raw, _ := st.GetSetting(store.KeyLocalAddedWindowDays); raw != "1" {
		t.Fatalf("added window setting = %q, want 1", raw)
	}
	// N in the playlist list scope creates a playlist prompt rather than
	// cycling a local window.
	b := addedWindowApp(t)
	scopes := []Scope{scopePlaylistList, scopeGlobal}
	if got, ok := registry.Resolve(scopes, runeMsg("N"), b); !ok || got != actionPlaylistNew {
		t.Fatalf("playlist N resolved to %q", got)
	}
}
