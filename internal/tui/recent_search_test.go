package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newRecentSearchApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	a, st := newRecentTestApp(t)
	base := time.Unix(8000, 0)
	_ = st.RecordPlayAt("t1", base)
	_ = st.RecordPlayAt("t2", base.Add(time.Second))
	_ = st.RecordPlayAt("t3", base.Add(2*time.Second))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.activeOvl = overlayRecent
	return a, st
}

func (a *App) openRecentSearch(t *testing.T) {
	t.Helper()
	if cmd := a.handleKey(runeMsg("/")); cmd == nil && a.activeOvl != overlayRecentSearch {
		t.Fatal("slash did not open recent search")
	}
	if a.activeOvl != overlayRecentSearch {
		t.Fatalf("activeOvl = %v, want overlayRecentSearch", a.activeOvl)
	}
}

func (a *App) typeRecentQuery(q string) {
	a.searchInput.SetValue(q)
	a.applyRecentFilter()
}

func TestRecentSearchFiltersHistoryRows(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.openRecentSearch(t)
	for _, r := range "blue" {
		a.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.searchInput.Value() != "blue" {
		t.Fatalf("input = %q, want blue", a.searchInput.Value())
	}
	// History (newest first): t3 Autumn Leaves, t2 Blue Moon, t1 Blue in Green.
	if a.recentViewLen() != 2 {
		t.Fatalf("filtered rows = %d, want 2", a.recentViewLen())
	}
	if got := a.recentTrackAt(0).ID; got != "t2" {
		t.Fatalf("row 0 = %q, want t2", got)
	}
	if got := a.recentTrackAt(1).ID; got != "t1" {
		t.Fatalf("row 1 = %q, want t1", got)
	}
	if len(a.recentTracks) != 3 {
		t.Fatalf("history modified: %d entries", len(a.recentTracks))
	}
}

func TestRecentSearchNavigationAndActionsMapToRealRows(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("blue")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyDown})
	if got := a.recentTrackAt(a.recentCursor).ID; got != "t1" {
		t.Fatalf("cursor row = %q, want t1", got)
	}
	// Closing the input keeps the filter; queue/like actions then map to the
	// real history row under the display cursor (t1, real index 2).
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	a.handleRecentKey(runeMsg("e"))
	if len(a.ids) != 1 || a.ids[0] != "t1" {
		t.Fatalf("queue after e = %v, want [t1]", a.ids)
	}
	a.handleKey(runeMsg("L"))
	_ = st
	if got := a.likeTarget(); got == nil || got.ID != "t1" {
		t.Fatalf("like target = %v, want t1", got)
	}
	a.activeOvl = overlayRecentSearch
	// Enter plays the mapped track and closes the overlay.
	cmd := a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter on filtered recent row returned nil cmd")
	}
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay = %v after Enter, want closed", a.activeOvl)
	}
}

func TestRecentSearchEscCascadesAndChip(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("blue")
	a.handleSearchKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayRecent {
		t.Fatalf("overlay after Esc = %v, want recent", a.activeOvl)
	}
	if a.rQuery != "" || a.recentViewLen() != 3 {
		t.Fatalf("filter not cleared: q=%q len=%d", a.rQuery, a.recentViewLen())
	}
	// Chip visible after closing the input.
	a.typeRecentQuery("blue")
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	action, ok := registry.Resolve([]Scope{scopeOverlayRecent, scopeGlobal}, tea.KeyMsg{Type: tea.KeyEsc}, a)
	if !ok || action != actionClearFilter {
		t.Fatalf("esc with filter resolved to %q ok=%v, want clear_filter", action, ok)
	}
	out := a.View()
	if !strings.Contains(out, "blue") {
		t.Fatalf("filter chip missing query:\n%s", out)
	}
	a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayRecent || a.rQuery != "" || a.recentViewLen() != 3 {
		t.Fatalf("clear_filter did not stay open and clear: ovl=%v q=%q len=%d", a.activeOvl, a.rQuery, a.recentViewLen())
	}
	a.handleRecentKey(tea.KeyMsg{Type: tea.KeyEsc})
	if a.activeOvl != overlayNone {
		t.Fatalf("overlay after second Esc = %v, want closed", a.activeOvl)
	}
}

func TestRecentSearchEmptyStateAndAscii(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("zzz")
	if a.recentViewLen() != 0 {
		t.Fatalf("no-match view len = %d, want 0", a.recentViewLen())
	}
	out := a.View()
	if !strings.Contains(out, "zzz") || !strings.Contains(out, T("search_clear_hint")) {
		t.Fatalf("empty state missing query or hint:\n%s", out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Fatal("Ascii recent search view contains SGR")
	}
}

func TestRecentSearchClearHistoryClearsFilter(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("blue")
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	a.handleRecentKey(runeMsg("C"))
	if len(a.recentTracks) != 0 || a.rQuery != "" || a.rFiltered != nil || a.searchInput.Value() != "" {
		t.Fatalf("after clear: tracks=%d q=%q filtered=%v input=%q", len(a.recentTracks), a.rQuery, a.rFiltered, a.searchInput.Value())
	}
}

func TestRecentSearchReopenKeepsFilterAndReloadSyncs(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.openRecentSearch(t)
	a.typeRecentQuery("blue")
	a.activeOvl = overlayRecent
	a.searchInput.Blur()
	// A play records t3 again (it moves to the front); reopening reloads.
	_ = st.RecordPlayAt("t3", time.Unix(9000, 0))
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	if a.rQuery != "blue" || a.recentViewLen() != 2 {
		t.Fatalf("filter after reopen: q=%q len=%d, want blue/2", a.rQuery, a.recentViewLen())
	}
	if a.searchInput.Value() != "blue" {
		t.Fatalf("input after reopen = %q, want blue", a.searchInput.Value())
	}
	if got := a.recentTrackAt(0).ID; got != "t2" {
		t.Fatalf("first filtered row after reload = %q, want t2", got)
	}
}

func TestQueueSearchOnPlaylistTabNotHijacked(t *testing.T) {
	a, _ := newRecentTestApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthTracks
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.plTracks = append([]library.Track(nil), a.tracks...)
	a.ids = []string{"t1", "t2", "t3"}
	a.searchInput = textinput.New()
	a.activeOvl = overlayQueue
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayQueueSearch {
		t.Fatalf("overlay = %v, want overlayQueueSearch", a.activeOvl)
	}
	if a.playlistSearchScope() {
		t.Fatal("playlist track search scope still claimed the shared input")
	}
	for _, r := range "blue" {
		a.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.queueViewLen() != 2 {
		t.Fatalf("queue filtered rows = %d, want 2 (playlist filter must stay untouched)", a.queueViewLen())
	}
	if a.plSearchQuery != "" || a.plFiltered != nil {
		t.Fatalf("playlist track filter was modified: q=%q filtered=%v", a.plSearchQuery, a.plFiltered)
	}
}

func TestRecentSearchOnPlaylistTabNotHijacked(t *testing.T) {
	a, st := newRecentSearchApp(t)
	a.activeTab = tabPlaylist
	a.depth = playlistDepthList
	a.playlists = []store.Playlist{{ID: "p1", Name: "Mix"}}
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayRecentSearch {
		t.Fatalf("overlay = %v, want overlayRecentSearch", a.activeOvl)
	}
	if a.playlistListSearchScope() {
		t.Fatal("playlist list search scope still claimed the shared input")
	}
	for _, r := range "autumn" {
		a.handleSearchKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t3" {
		t.Fatalf("recent filtered = len %d, want t3", a.recentViewLen())
	}
	if a.plListQuery != "" || a.plListFiltered != nil {
		t.Fatal("playlist list filter was modified")
	}
	_ = st
}

func TestRecentSearchPrefixSemantics(t *testing.T) {
	a, _ := newRecentSearchApp(t)
	a.recentTracks = []library.Track{
		{ID: "r1", Path: "/m/1.mp3", Title: "Blue in Green", Artist: "Miles Davis", Album: "Kind of Blue", Genre: "Jazz", Year: "1959", FileFormat: "FLAC"},
		{ID: "r2", Path: "/m/2.mp3", Title: "Blue Moon", Artist: "Bill Evans", Album: "Portrait", Genre: "Jazz", Year: "1960", FileFormat: "MP3"},
		{ID: "r3", Path: "/m/3.mp3", Title: "Night Train", Artist: "Oscar Peterson", Album: "Night Train", Genre: "Blues", Year: "1963", FileFormat: "MP3"},
	}
	cases := []struct {
		q    string
		want []string
	}{
		{"blue", []string{"r1", "r2"}},
		{"a:kind", []string{"r1"}},
		{"s:bill", []string{"r2"}},
		{"g:blues", []string{"r3"}},
		{"y:1960", []string{"r2"}},
		{"f:flac", []string{"r1"}},
	}
	for _, tc := range cases {
		a.searchInput.SetValue(tc.q)
		a.applyRecentFilter()
		var got []string
		for i := 0; i < a.recentViewLen(); i++ {
			got = append(got, a.recentTrackAt(i).ID)
		}
		if strings.Join(got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("recent query %q => %v, want %v", tc.q, got, tc.want)
		}
	}
}

func TestRecentCycleWindow(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	oldClock := recentClock
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	recentClock = func() time.Time { return now }
	t.Cleanup(func() { recentClock = oldClock })
	a, st := newRecentTestApp(t)
	if err := st.RecordPlayAt("t1", now.AddDate(0, 0, -20)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t2", now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t3", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.activeOvl = overlayRecent
	if a.recentViewLen() != 3 || a.recentDays != 0 {
		t.Fatalf("initial view=%d days=%d", a.recentViewLen(), a.recentDays)
	}
	out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if strings.Contains(out, "Last ") {
		t.Fatalf("all-time recent overlay shows window chip:\n%s", out)
	}
	// d -> 1 day: today's two entries only (the 20-day-old entry is dropped).
	if cmd := a.handleRecentKey(runeMsg("d")); cmd != nil {
		t.Fatal("cycle window returned a command")
	}
	if a.recentDays != 1 || a.recentViewLen() != 2 {
		t.Fatalf("after one d: days=%d view=%d, want 1/2", a.recentDays, a.recentViewLen())
	}
	if out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), ""); !strings.Contains(out, "Last 1 day") {
		t.Fatalf("1-day recent overlay missing singular chip:\n%s", out)
	}
	// d -> 7 days still drops the 20-day-old entry.
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 7 || a.recentViewLen() != 2 {
		t.Fatalf("after two d: days=%d view=%d, want 7/2", a.recentDays, a.recentViewLen())
	}
	if a.recentTrackAt(0).ID != "t3" || a.recentTrackAt(1).ID != "t2" {
		t.Fatalf("windowed order = %s, %s", a.recentTrackAt(0).ID, a.recentTrackAt(1).ID)
	}
	out = auditANSI.ReplaceAllString(a.renderRecentOverlay(), "")
	if !strings.Contains(out, "Last 7 days") || strings.Contains(out, "t1") {
		t.Fatalf("7-day recent overlay wrong:\n%s", out)
	}
	// Windowed export contains only windowed tracks.
	msg := a.handleRecentKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("windowed export err = %v", msg.err)
	}
	if data, _ := os.ReadFile(msg.path); strings.Contains(string(data), "/m/1.mp3") || !strings.Contains(string(data), "/m/3.mp3") {
		t.Fatalf("windowed m3u = %q", string(data))
	}
	// d -> 30 days restores all three.
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 30 || a.recentViewLen() != 3 {
		t.Fatalf("after three d: days=%d view=%d, want 30/3", a.recentDays, a.recentViewLen())
	}
	if out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), ""); !strings.Contains(out, "Last 30 days") {
		t.Fatalf("30-day overlay missing chip:\n%s", out)
	}
	// d -> 90 -> 365 -> all.
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 90 {
		t.Fatalf("after four d: days=%d, want 90", a.recentDays)
	}
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 365 || a.recentViewLen() != 3 {
		t.Fatalf("after five d: days=%d view=%d, want 365/3", a.recentDays, a.recentViewLen())
	}
	if out := auditANSI.ReplaceAllString(a.renderRecentOverlay(), ""); !strings.Contains(out, "Last 365 days") {
		t.Fatalf("365-day overlay missing chip:\n%s", out)
	}
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 0 || a.recentWindow != nil {
		t.Fatalf("after six d: days=%d window=%v, want 0/nil", a.recentDays, a.recentWindow)
	}
	// Window composes with / filter; cursor/scroll reset on cycle.
	for i := 0; i < 4; i++ { // 1, 7, 30, 90 days
		a.handleRecentKey(runeMsg("d"))
	}
	a.recentCursor = 1
	a.ovlScrollRow = 2
	a.handleRecentKey(runeMsg("d")) // 365 days
	if a.recentCursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("cursor=%d scroll=%d, want 0/0", a.recentCursor, a.ovlScrollRow)
	}
	a.handleRecentKey(runeMsg("d")) // back to all
	a.handleRecentKey(runeMsg("/"))
	a.activeOvl = overlayRecentSearch
	a.searchInput.SetValue("t:Moon")
	a.applyRecentFilter()
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("filtered view = %d first=%s", a.recentViewLen(), a.recentTrackAt(0).ID)
	}
	// Key resolution: d is not cycle_window in the search input scope.
	if got, ok := registry.Resolve([]Scope{scopeInputSearch}, runeMsg("d"), a); ok && got == actionReplayCycleWindow {
		t.Fatalf("d in search input resolved to cycle_window")
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayRecent}, runeMsg("d"), a); !ok || got != actionReplayCycleWindow {
		t.Fatalf("d in recent overlay resolved to %q (ok=%v)", got, ok)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Cycle history window") {
		t.Fatal("README key table missing recent cycle window action")
	}
	// Closing keeps the persisted window (7 days after one d from all time,
	// then 1 day below); reopening restores it.
	a.activeOvl = overlayRecent
	a.clearRecentFilter()
	a.handleRecentKey(runeMsg("d"))
	if a.recentDays != 1 {
		t.Fatalf("days before close = %d, want 1", a.recentDays)
	}
	a.closeOverlay()
	if a.recentDays != 1 {
		t.Fatalf("after close: days=%d, want 1", a.recentDays)
	}
	a.handleKey(runeMsg("5"))
	if a.recentDays != 1 || a.recentWindow == nil {
		t.Fatalf("after reopen: days=%d window=%v, want 1/active", a.recentDays, a.recentWindow)
	}
}

func TestRecentCycleWindowRemovesWindowedEntry(t *testing.T) {
	oldClock := recentClock
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	recentClock = func() time.Time { return now }
	t.Cleanup(func() { recentClock = oldClock })
	a, st := newRecentTestApp(t)
	if err := st.RecordPlayAt("t1", now.AddDate(0, 0, -20)); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("t2", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	a.handleKey(runeMsg("5"))
	a.Update(a.cmdLoadRecent()())
	a.activeOvl = overlayRecent
	a.handleRecentKey(runeMsg("d"))
	if a.recentViewLen() != 1 || a.recentTrackAt(0).ID != "t2" {
		t.Fatalf("windowed view = %d", a.recentViewLen())
	}
	a.handleRecentKey(runeMsg("x"))
	if len(a.recentTracks) != 1 || a.recentTracks[0].ID != "t1" {
		t.Fatalf("after removing windowed entry: %+v", a.recentTracks)
	}
	if a.recentViewLen() != 0 {
		t.Fatalf("windowed view after removal = %d, want 0", a.recentViewLen())
	}
}
