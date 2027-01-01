package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func newListeningStatsApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	oldLang, oldIcons := ActiveLang(), ActiveIconSet()
	t.Cleanup(func() { SetLang(oldLang); setIconSet(oldIcons) })
	SetLang(LangEN)
	setIconSet(iconSetNerdFont)
	lipgloss.SetColorProfile(termenv.Ascii)

	st, err := store.Open(filepath.Join(t.TempDir(), "listen.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Genre: "Jazz", FileFormat: "MP3", Duration: 3 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Beta", Artist: "Bill", Album: "Portrait", Genre: "Rock", FileFormat: "MP3", Duration: 2 * time.Minute},
		{ID: "t3", Path: "/m/3.flac", Title: "Gamma", Artist: "Cannonball", Album: "Else", Genre: "Jazz", FileFormat: "FLAC", Duration: time.Minute},
	}
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{{"t1", t1}, {"t1", t1.Add(time.Hour)}, {"t2", t2}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.searchInput = textinput.New()
	a.mqRow = NewMarquee("", marqueeSep)
	return a, st
}

func openListeningStats(t *testing.T, a *App) {
	t.Helper()
	cmd := a.handleKey(runeMsg("8"))
	if a.activeOvl != overlayListeningStats {
		t.Fatalf("activeOvl = %v, want listening stats (scopes=%v)", a.activeOvl, a.activeScopes())
	}
	if cmd == nil {
		t.Fatal("8 returned nil load command")
	}
	a.Update(cmd())
}

func TestListeningStatsOpenRendersSummaryDaysAndTop(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	if a.lsStats.TotalPlays != 3 || a.lsStats.TotalDurationMs != int64(8*time.Minute/time.Millisecond) {
		t.Fatalf("stats = %+v", a.lsStats)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	for _, want := range []string{
		"Listening stats", "Total plays", "3", "Total listening time", "0:08:00",
		"Busiest day", "2026-12-30", "By day", "2026-12-31", "0:02:00",
		"Top tracks", "Alpha · Miles", "2 plays", "Beta · Bill", "1 play",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("overlay output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(a.renderListeningStatsOverlay(), "\x1b[") {
		t.Fatal("Ascii listening stats output contains SGR")
	}
	first := a.renderListeningStatsOverlay()
	if second := a.renderListeningStatsOverlay(); first != second {
		t.Fatal("render not deterministic")
	}
}

func TestListeningStatsEmptyLogShowsHintAndCloseOnly(t *testing.T) {
	a := testApp(library.Track{ID: "a", Path: "/m/a.mp3", Title: "Solo"})
	a.W, a.H = 100, 30
	a.searchInput = textinput.New()
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("8"))
	if a.activeOvl != overlayListeningStats {
		t.Fatalf("activeOvl = %v", a.activeOvl)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "No listening history yet") {
		t.Fatalf("empty overlay missing message:\n%s", out)
	}
	if strings.Contains(out, "Top tracks") || strings.Contains(out, "Total plays") {
		t.Fatalf("empty overlay rendered sections:\n%s", out)
	}
	hints := a.footerHints(scopeOverlayListeningStats)
	if len(hints) != 1 || hints[0].action != actionListeningStatsClose {
		t.Fatalf("empty footer hints = %+v, want close only", hints)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("esc did not close overlay: %v", a.activeOvl)
	}
}

func TestListeningStatsNavigatesAndClamps(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	if a.lsCursor != 0 {
		t.Fatalf("initial cursor = %d", a.lsCursor)
	}
	// Only the two played tracks appear in top tracks (t3 has no plays).
	if n := a.listeningStatsTopLen(); n != 2 {
		t.Fatalf("top len = %d, want 2", n)
	}
	a.handleListeningStatsKey(runeMsg("G"))
	if want := a.listeningStatsSelectableLen() - 1; a.lsCursor != want {
		t.Fatalf("cursor after G = %d, want %d", a.lsCursor, want)
	}
	if got := a.listeningStatsSelectableLen(); got != 2+2+2+2 {
		t.Fatalf("selectable len = %d, want 8 (2 tracks + 2 artists + 2 albums + 2 genres)", got)
	}
	a.handleKey(runeMsg("j"))
	if want := a.listeningStatsSelectableLen() - 1; a.lsCursor != want {
		t.Fatalf("cursor past end = %d, want %d", a.lsCursor, want)
	}
	a.handleKey(runeMsg("g"))
	a.handleKey(runeMsg("k"))
	if a.lsCursor != 0 {
		t.Fatalf("cursor after g/k = %d, want 0", a.lsCursor)
	}
	if hints := a.footerHints(scopeOverlayListeningStats); len(hints) == 0 || hints[len(hints)-1].key != "Esc" {
		t.Fatalf("footer hints = %+v", hints)
	}
}

func TestListeningStatsPlaySelectedClosesAndPlays(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	if a.lsStats.TopTracks[0].ID != "t1" || a.lsStats.TopTracks[1].ID != "t2" {
		t.Fatalf("top order = %+v", a.lsStats.TopTracks)
	}
	cmd := a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayNone {
		t.Fatalf("enter did not close overlay: %v", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("enter returned nil command")
	}
	// The test app has no audio player, so the play command resolves to
	// noopMsg; the overlay closes and the command is issued.
	if _, ok := cmd().(noopMsg); !ok {
		t.Fatalf("play command did not return noopMsg on a nil player")
	}
	// With the cursor on the second entry, Enter targets t2.
	openListeningStats(t, a)
	a.handleKey(runeMsg("j"))
	if tr, ok := a.listeningStatsTopAt(a.lsCursor); !ok || tr.ID != "t2" {
		t.Fatalf("selected = %+v, want t2", tr)
	}
	if cmd := a.handleKey(runeMsg("enter")); cmd == nil || a.activeOvl != overlayNone {
		t.Fatalf("second enter: cmd=%v ovl=%v", cmd, a.activeOvl)
	}
}

func TestListeningStatsQueueAppendAndInsert(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.handleKey(runeMsg("e"))
	if got := strings.Join(a.ids, ","); got != "t1" {
		t.Fatalf("queue after e = %q, want t1", got)
	}
	a.handleKey(runeMsg("E"))
	if got := strings.Join(a.ids, ","); got != "t1" {
		t.Fatalf("queue after duplicate E = %q, want t1", got)
	}
	a.handleKey(runeMsg("j"))
	if a.lsCursor != 1 {
		t.Fatalf("cursor after j = %d, want 1", a.lsCursor)
	}
	// e appends the second top track to the back; E would insert at the front.
	a.handleKey(runeMsg("e"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("queue after e on t2 = %q, want t1,t2", got)
	}
	if a.statusMsg != T("queue_added_back") {
		t.Fatalf("status after e = %q", a.statusMsg)
	}
	a.handleKey(runeMsg("g"))
	a.handleKey(runeMsg("E"))
	if got := strings.Join(a.ids, ","); got != "t1,t2" {
		t.Fatalf("queue after duplicate E = %q, want t1,t2", got)
	}
	if a.activeOvl != overlayListeningStats {
		t.Fatalf("queue action closed the overlay: %v", a.activeOvl)
	}
}

func TestListeningStatsKeymapAndReadme(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	got, ok := registry.Resolve(a.activeScopes(), runeMsg("8"), a)
	if !ok || got != actionListeningStatsOpen {
		t.Fatalf("8 resolved to %q, want %s", got, actionListeningStatsOpen)
	}
	a.handleKey(runeMsg("8"))
	for key, want := range map[string]ActionID{
		"enter": actionListeningStatsPlaySel,
		"e":     actionListeningStatsQAppend,
		"E":     actionListeningStatsQInsert,
		"esc":   actionListeningStatsClose,
		"j":     actionNavDown,
		"k":     actionNavUp,
	} {
		got, ok := registry.Resolve(a.activeScopes(), runeMsg(key), a)
		if !ok || got != want {
			t.Fatalf("overlay %s resolved to %q, want %s", key, got, want)
		}
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Listening statistics") {
		t.Fatal("README key table missing Listening statistics")
	}
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	if table := ReadmeKeyTables(); !strings.Contains(table, "收听统计") {
		t.Fatal("Chinese README key table missing 收听统计")
	}
}

func TestListeningStatsLoadErrorShowsStatus(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.Update(listeningStatsLoadedMsg{err: errForTest("boom")})
	if !strings.Contains(a.statusMsg, "boom") {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

type errForTest string

func (e errForTest) Error() string { return string(e) }

func TestListeningStatsSearchFilterReaggregates(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	if a.lsStats.TotalPlays != 3 {
		t.Fatalf("total plays = %d, want 3", a.lsStats.TotalPlays)
	}
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlayListeningStatsSearch {
		t.Fatalf("activeOvl = %v, want listening stats search", a.activeOvl)
	}
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	if a.lsQuery != "s:miles" {
		t.Fatalf("query = %q", a.lsQuery)
	}
	// Only t1 (Miles) is counted: two plays on 2026-12-30, no 12-31 row.
	if a.lsStats.TotalPlays != 2 || len(a.lsStats.Days) != 1 || a.lsStats.Days[0].Date != "2026-12-30" {
		t.Fatalf("filtered stats = %+v", a.lsStats)
	}
	if len(a.lsStats.TopTracks) != 1 || a.lsStats.TopTracks[0].ID != "t1" {
		t.Fatalf("filtered top = %+v", a.lsStats.TopTracks)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "s:miles") || strings.Contains(out, "Beta") {
		t.Fatalf("filtered render wrong:\n%s", out)
	}
	// Esc in the input cancels search and clears the filter, keeping overlay open.
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayListeningStats || a.lsQuery != "" || a.lsStats.TotalPlays != 3 {
		t.Fatalf("after cancel: ovl=%v query=%q plays=%d", a.activeOvl, a.lsQuery, a.lsStats.TotalPlays)
	}
	// Filter again, close the input with Enter-less path: type then reopen via
	// clear filter path in overlay scope.
	a.handleKey(runeMsg("/"))
	for _, ch := range "bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	if len(a.lsStats.TopTracks) != 1 || a.lsStats.TopTracks[0].ID != "t2" {
		t.Fatalf("bill filter top = %+v", a.lsStats.TopTracks)
	}
	// Back to overlay scope while keeping the filter active (simulate input
	// blur via search cancel would clear; enter keeps filter and closes).
	// Use handleListeningStatsAction on overlay scope via direct state.
	a.activeOvl = overlayListeningStats
	a.searchInput.Blur()
	a.clampListeningStatsCursor()
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("esc"), a); !ok || got != actionClearFilter {
		t.Fatalf("esc with filter = %q, want clear filter", got)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayListeningStats || a.lsQuery != "" || a.lsStats.TotalPlays != 3 {
		t.Fatalf("esc clear: ovl=%v query=%q plays=%d", a.activeOvl, a.lsQuery, a.lsStats.TotalPlays)
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("esc"), a); !ok || got != actionListeningStatsClose {
		t.Fatalf("esc without filter = %q, want close", got)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("second esc did not close: %v", a.activeOvl)
	}
	// Closing drops the raw snapshot.
	if a.lsRows != nil || a.lsTracks != nil || a.lsLoaded {
		t.Fatal("close did not drop the loaded snapshot")
	}
}

func TestListeningStatsFilterNoResultsAndActions(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	a.handleKey(runeMsg("/"))
	for _, ch := range "zzznotfound" {
		a.handleKey(runeMsg(string(ch)))
	}
	if a.lsStats.TotalPlays != 0 || len(a.lsStats.TopTracks) != 0 {
		t.Fatalf("no-result stats = %+v", a.lsStats)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, `No results for "zzznotfound"`) {
		t.Fatalf("no-result render missing message:\n%s", out)
	}
	if hints := a.footerHints(scopeOverlayListeningStats); len(hints) != 1 || hints[0].action != actionListeningStatsClose {
		t.Fatalf("empty filtered footer = %+v, want close only", hints)
	}
	// Enter in search with no matching top track is a no-op and keeps search open.
	a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayListeningStatsSearch {
		t.Fatalf("enter with no rows closed search: %v", a.activeOvl)
	}
	// Clear via cancel, then filter to bill and press Enter in search: plays t2.
	a.handleKey(runeMsg("esc"))
	a.handleKey(runeMsg("/"))
	for _, ch := range "bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	// Arrow keys navigate inside the search input; j/k would be typed text.
	a.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	a.handleKey(tea.KeyMsg{Type: tea.KeyUp})
	if a.lsQuery != "bill" {
		t.Fatalf("query changed by navigation: %q", a.lsQuery)
	}
	cmd := a.handleKey(runeMsg("enter"))
	if a.activeOvl != overlayNone {
		t.Fatalf("enter in search did not close: %v", a.activeOvl)
	}
	if cmd == nil {
		t.Fatal("enter in search returned nil command")
	}
}

func TestListeningStatsFilterKeymapAndReadme(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("/"), a); !ok || got != actionSearch {
		t.Fatalf("/ resolved to %q, want search", got)
	}
	a.lsQuery = "miles"
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("esc"), a); !ok || got != actionClearFilter {
		t.Fatalf("filtered esc resolved to %q, want clear filter", got)
	}
	if !strings.Contains(a.renderListeningStatsOverlay(), "Search: miles") {
		t.Fatalf("filter chip missing from overlay:\\n%s", auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), ""))
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Clear search filter") && !strings.Contains(table, "清除搜索筛选") {
		t.Fatal("README key table missing clear-filter row for listening stats")
	}
}

func TestListeningStatsExportWritesM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	cmd := a.handleListeningStatsKey(runeMsg("w"))
	if cmd == nil {
		t.Fatal("w in listening stats returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Listening stats.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#EXTINF:180,Miles - Alpha\n/m/1.mp3\n#EXTINF:120,Bill - Beta\n/m/2.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Filtered export contains only the matching played tracks.
	a.lsQuery = "bill"
	a.recomputeListeningStats()
	fmsg := a.handleListeningStatsKey(runeMsg("w"))().(playlistExportedMsg)
	if fmsg.err != nil {
		t.Fatalf("filtered export err = %v", fmsg.err)
	}
	if data, _ := os.ReadFile(fmsg.path); !strings.Contains(string(data), "/m/2.mp3") || strings.Contains(string(data), "/m/1.mp3") {
		t.Fatalf("filtered m3u = %q", string(data))
	}
	// Empty log writes a header-only file.
	a.lsQuery = ""
	a.lsRows = nil
	a.recomputeListeningStats()
	emsg := a.handleListeningStatsKey(runeMsg("w"))().(playlistExportedMsg)
	if emsg.err != nil {
		t.Fatalf("empty export err = %v", emsg.err)
	}
	if data, _ := os.ReadFile(emsg.path); string(data) != "#EXTM3U\n" {
		t.Fatalf("empty m3u = %q", string(data))
	}
	// The binding resolves only in the listening stats scope.
	scopes := []Scope{scopeLocalTracks, scopeGlobal}
	if got, ok := registry.Resolve(scopes, runeMsg("w"), a); ok && got == actionListeningStatsExport {
		t.Fatalf("w in track list resolved to listening stats export")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export listened tracks to M3U") {
		t.Fatal("README key table missing listening stats export action")
	}
}

func TestArchitectureDocListsOverlayStates(t *testing.T) {
	data, err := os.ReadFile("../../ARCHITECTURE.md")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	for _, want := range []string{"RecentState", "TopPlayedState", "DuplicatesState", "ListeningStatsState", "关闭浮层时丢弃"} {
		if !strings.Contains(src, want) {
			t.Errorf("ARCHITECTURE.md missing %q", want)
		}
	}
}

func TestListeningStatsOverlayCursorActions(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	// Load playlists so the add-to-playlist overlay opens without waiting.
	if err := a.st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err == nil {
		_ = a.st.RemoveTrackFromPlaylist(store.FavoritesPlaylistID, "t1")
	}
	openListeningStats(t, a)
	for key, want := range map[string]ActionID{
		"a": actionAddToPlaylist,
		"L": actionLike,
		"i": actionTrackInfo,
		"c": actionJumpPlaying,
	} {
		got, ok := registry.Resolve(a.activeScopes(), runeMsg(key), a)
		if !ok || got != want {
			t.Fatalf("overlay %s resolved to %q, want %s", key, got, want)
		}
	}
	// Like target is the cursor's top track (t1, two plays).
	if target := a.likeTarget(); target == nil || target.ID != "t1" {
		t.Fatalf("likeTarget = %+v, want t1", target)
	}
	if target := a.infoTarget(); target == nil || target.ID != "t1" {
		t.Fatalf("infoTarget = %+v, want t1", target)
	}
	// L toggles the favorite through the global handler and keeps the overlay.
	a.handleKey(runeMsg("L"))
	if a.activeOvl != overlayListeningStats {
		t.Fatalf("like closed overlay: %v", a.activeOvl)
	}
	// i opens the info overlay for the selected top track.
	a.handleKey(runeMsg("i"))
	if a.activeOvl != overlayInfo || a.infoOverlayTrackID != "t1" {
		t.Fatalf("info: ovl=%v id=%q", a.activeOvl, a.infoOverlayTrackID)
	}
	a.handleKey(runeMsg("esc"))
	if a.activeOvl != overlayNone {
		t.Fatalf("esc did not close info: %v", a.activeOvl)
	}

	// c moves the cursor to the playing track's top-track row.
	b, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, b)
	playing := library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Beta", Artist: "Bill"}
	b.currentTrack = &playing
	b.handleKey(runeMsg("c"))
	if b.lsCursor != 1 {
		t.Fatalf("cursor after c = %d, want 1", b.lsCursor)
	}
	// Playing track not in the top list falls back to the first group row
	// containing it: t3 is unplayed but belongs to the Jazz genre row.
	other := library.Track{ID: "t3", Path: "/m/3.flac", Title: "Gamma"}
	b.currentTrack = &other
	b.statusMsg = ""
	b.handleKey(runeMsg("c"))
	if grp, ok := b.listeningStatsCursorGroup(); !ok || grp.kind != listeningStatsGroupGenre || grp.genre != "Jazz" {
		t.Fatalf("c on unplayed t3: cursor=%d group=%+v ok=%v status=%q, want Jazz genre row", b.lsCursor, grp, ok, b.statusMsg)
	}
	// Playing track absent from the library cannot match any group.
	missing := library.Track{ID: "ghost", Path: "/m/ghost.mp3", Title: "Ghost"}
	b.currentTrack = &missing
	b.statusMsg = ""
	before := b.lsCursor
	b.handleKey(runeMsg("c"))
	if b.lsCursor != before || b.statusMsg != T("track_not_in_list") {
		t.Fatalf("c on unknown track: cursor=%d status=%q, want %d/track_not_in_list", b.lsCursor, b.statusMsg, before)
	}
	other.ID = ""
	b.currentTrack = nil
	b.statusMsg = ""
	b.handleKey(runeMsg("c"))
	if b.statusMsg != T("no_track_selected") {
		t.Fatalf("c with no track: status=%q", b.statusMsg)
	}
}

func TestListeningStatsAddToPlaylistOpensForSelected(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	a.handleKey(runeMsg("j"))
	cmd := a.handleListeningStatsKey(runeMsg("a"))
	if a.activeOvl != overlayAddToPlaylist {
		t.Fatalf("a did not open add overlay: %v", a.activeOvl)
	}
	if a.ovlTrackID != "t2" {
		t.Fatalf("ovlTrackID = %q, want t2", a.ovlTrackID)
	}
	if cmd != nil {
		_ = cmd()
	}
}

func TestListeningStatsTopArtistsSection(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	if len(a.lsStats.TopArtists) != 2 || a.lsStats.TopArtists[0].Artist != "Miles" || a.lsStats.TopArtists[0].Plays != 2 {
		t.Fatalf("top artists = %+v", a.lsStats.TopArtists)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Top artists") {
		t.Fatalf("overlay missing Top artists section:\n%s", out)
	}
	// Artists section appears after the top-track rows.
	topIdx := strings.Index(out, "Top tracks")
	artIdx := strings.Index(out, "Top artists")
	alphaIdx := strings.Index(out, "Alpha · Miles")
	if topIdx < 0 || artIdx < topIdx || alphaIdx > artIdx {
		t.Fatalf("section order wrong: top=%d alpha=%d artists=%d\n%s", topIdx, alphaIdx, artIdx, out)
	}
	// Total rows = header + top tracks + artists rows + albums rows.
	if got, want := a.listeningStatsTotalRows(), a.listeningStatsHeaderRows()+len(a.lsStats.TopTracks)+1+len(a.lsStats.TopArtists)+a.listeningStatsAlbumRows()+a.listeningStatsGenreRows(); got != want {
		t.Fatalf("total rows = %d, want %d", got, want)
	}
	// Navigation continues past the last top track into the artist/album/genre
	// rows and clamps at the last selectable row.
	a.handleKey(runeMsg("G"))
	for i := 0; i < 5; i++ {
		a.handleKey(runeMsg("j"))
	}
	if want := a.listeningStatsSelectableLen() - 1; a.lsCursor != want {
		t.Fatalf("cursor = %d, want %d", a.lsCursor, want)
	}
	a.handleKey(runeMsg("g"))
	if a.lsCursor != 0 {
		t.Fatalf("cursor after g = %d, want 0", a.lsCursor)
	}
	// Filter re-aggregates artists too.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	if len(a.lsStats.TopArtists) != 1 || a.lsStats.TopArtists[0].Artist != "Bill" {
		t.Fatalf("filtered top artists = %+v", a.lsStats.TopArtists)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Top artists") || strings.Contains(out, "Miles") {
		t.Fatalf("filtered overlay wrong:\n%s", out)
	}
}

func TestListeningStatsExportArtistsWritesM3U(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	cmd := a.handleListeningStatsKey(runeMsg("W"))
	if cmd == nil {
		t.Fatal("W in listening stats returned nil")
	}
	msg := cmd().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("export err = %v", msg.err)
	}
	wantPath := filepath.Join(dataHome, "music-tui", "exports", "Listening stats artists.m3u")
	if msg.path != wantPath {
		t.Fatalf("path = %q, want %q", msg.path, wantPath)
	}
	data, err := os.ReadFile(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	// Miles x2 then Bill x1.
	want := "#EXTM3U\n#EXTINF:180,Miles - Alpha\n/m/1.mp3\n#EXTINF:120,Bill - Beta\n/m/2.mp3\n"
	if string(data) != want {
		t.Fatalf("m3u = %q, want %q", string(data), want)
	}
	a.Update(msg)
	if !strings.Contains(a.statusMsg, wantPath) {
		t.Fatalf("status = %q", a.statusMsg)
	}
	// Binding resolves only in the listening stats scope.
	if got, ok := registry.Resolve([]Scope{scopeLocalTracks, scopeGlobal}, runeMsg("W"), a); ok && got == actionListeningStatsExportArtists {
		t.Fatalf("W outside listening stats resolved to artists export")
	}
	if got, ok := registry.Resolve(a.activeScopes(), runeMsg("W"), a); !ok || got != actionListeningStatsExportArtists {
		t.Fatalf("W in listening stats resolved to %q (ok=%v), want artists export", got, ok)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Export top artist tracks to M3U") {
		t.Fatal("README key table missing listening stats artists export action")
	}
}

func TestListeningStatsTopAlbumsSection(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 60
	openListeningStats(t, a)
	if len(a.lsStats.TopAlbums) != 2 || a.lsStats.TopAlbums[0].Album != "Kind" || a.lsStats.TopAlbums[0].Artist != "Miles" || a.lsStats.TopAlbums[0].Plays != 2 {
		t.Fatalf("top albums = %+v", a.lsStats.TopAlbums)
	}
	if a.lsStats.TopAlbums[1].Album != "Portrait" || a.lsStats.TopAlbums[1].Plays != 1 {
		t.Fatalf("second album = %+v", a.lsStats.TopAlbums[1])
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	artIdx := strings.Index(out, "Top artists")
	albIdx := strings.Index(out, "Top albums")
	kindIdx := strings.Index(out, "Kind · Miles")
	portIdx := strings.Index(out, "Portrait · Bill")
	if artIdx < 0 || albIdx < artIdx || kindIdx < albIdx || portIdx < kindIdx {
		t.Fatalf("album section order wrong: artists=%d albums=%d kind=%d portrait=%d\n%s", artIdx, albIdx, kindIdx, portIdx, out)
	}
	if !strings.Contains(out, "2 plays") || !strings.Contains(out, "1 play") {
		t.Fatalf("album plays label missing:\n%s", out)
	}
	// Filter re-aggregates albums too.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	if len(a.lsStats.TopAlbums) != 1 || a.lsStats.TopAlbums[0].Album != "Portrait" {
		t.Fatalf("filtered top albums = %+v", a.lsStats.TopAlbums)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Portrait · Bill") || strings.Contains(out, "Kind") {
		t.Fatalf("filtered album section wrong:\n%s", out)
	}
}

func TestListeningStatsTopGenresSection(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 60
	openListeningStats(t, a)
	// Seeded plays: t1 (Jazz) x2, t2 (Rock) x1; t3 (Jazz) was never played.
	if len(a.lsStats.TopGenres) != 2 || a.lsStats.TopGenres[0].Genre != "Jazz" || a.lsStats.TopGenres[0].Plays != 2 {
		t.Fatalf("top genres = %+v", a.lsStats.TopGenres)
	}
	if a.lsStats.TopGenres[1].Genre != "Rock" || a.lsStats.TopGenres[1].Plays != 1 {
		t.Fatalf("second genre = %+v", a.lsStats.TopGenres[1])
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	albIdx := strings.Index(out, "Top albums")
	genIdx := strings.Index(out, "Top genres")
	jazzIdx := strings.Index(out, "Jazz")
	rockIdx := strings.Index(out, "Rock")
	portIdx := strings.Index(out, "Portrait · Bill")
	if albIdx < 0 || genIdx < albIdx || jazzIdx < genIdx || rockIdx < jazzIdx || portIdx < 0 || portIdx > genIdx {
		t.Fatalf("genre section order wrong: albums=%d genres=%d jazz=%d rock=%d portrait=%d\n%s", albIdx, genIdx, jazzIdx, rockIdx, portIdx, out)
	}
	wantRows := a.listeningStatsHeaderRows() + len(a.lsStats.TopTracks) + a.listeningStatsArtistRows() + a.listeningStatsAlbumRows() + 1 + len(a.lsStats.TopGenres)
	if got := a.listeningStatsTotalRows(); got != wantRows {
		t.Fatalf("total rows = %d, want %d", got, wantRows)
	}
	// Filter narrows genres to the matching track and keeps row totals in sync.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	if len(a.lsStats.TopGenres) != 1 || a.lsStats.TopGenres[0].Genre != "Rock" {
		t.Fatalf("filtered top genres = %+v", a.lsStats.TopGenres)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Top genres") || !strings.Contains(out, "Rock") || strings.Contains(out, "Jazz") {
		t.Fatalf("filtered genre section wrong:\n%s", out)
	}
	if got, want := a.listeningStatsTotalRows(), a.listeningStatsHeaderRows()+len(a.lsStats.TopTracks)+1+len(a.lsStats.TopArtists)+a.listeningStatsAlbumRows()+a.listeningStatsGenreRows(); got != want {
		t.Fatalf("filtered total rows = %d, want %d", got, want)
	}
}

func TestListeningStatsTopGenresCycleWindow(t *testing.T) {
	oldNow := listeningStatsNow
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	listeningStatsNow = func() time.Time { return now }
	t.Cleanup(func() { listeningStatsNow = oldNow })
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// Add an older play 20 days ago of a track with its own genre.
	a.lsTracks = append(a.lsTracks, library.Track{ID: "t4", Path: "/m/4.mp3", Title: "Delta", Artist: "Sonny", Genre: "Folk", FileFormat: "MP3", Duration: time.Minute})
	a.lsRows = append(a.lsRows, store.PlayHistoryEntry{TrackID: "t4", PlayedAt: now.AddDate(0, 0, -20)})
	a.recomputeListeningStats()
	if got := a.lsStats.TopGenres; len(got) != 3 || got[0].Genre != "Jazz" || got[1].Genre != "Folk" {
		t.Fatalf("all-time genres = %+v, want Folk present", got)
	}
	// Cycle to 1 day (today only -> empty), then 7 days (Jazz x2, Rock x1, no Folk).
	a.handleListeningStatsKey(runeMsg("d"))
	if len(a.lsStats.TopGenres) != 0 || a.listeningStatsGenreRows() != 0 {
		t.Fatalf("1-day genres = %+v rows=%d, want none", a.lsStats.TopGenres, a.listeningStatsGenreRows())
	}
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 7 {
		t.Fatalf("days = %d, want 7", a.lsDays)
	}
	if got := a.lsStats.TopGenres; len(got) != 2 || got[0].Genre != "Jazz" || got[0].Plays != 2 || got[1].Genre != "Rock" {
		t.Fatalf("7-day genres = %+v, want Jazz x2 then Rock x1", got)
	}
}

func TestListeningStatsStreakRows(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	busyIdx := strings.Index(out, "Busiest day")
	curIdx := strings.Index(out, "Current streak")
	longIdx := strings.Index(out, "Longest streak")
	if busyIdx < 0 || curIdx < busyIdx || longIdx < curIdx {
		t.Fatalf("streak rows missing or misordered:\n%s", out)
	}
	if !strings.Contains(out, "2 days") {
		t.Fatalf("longest streak label missing:\n%s", out)
	}
	// Filter retains only t1 (2026-12-30): longest streak collapses to 1 day.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	if a.lsStats.CurrentStreak != 0 || a.lsStats.LongestStreak != 1 {
		t.Fatalf("filtered streaks = %d/%d, want 0/1", a.lsStats.CurrentStreak, a.lsStats.LongestStreak)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "1 day") {
		t.Fatalf("filtered longest streak label missing:\n%s", out)
	}
	// Empty log renders no summary rows.
	a.lsQuery = ""
	a.lsRows = nil
	a.recomputeListeningStats()
	if a.listeningStatsHeaderRows() != 0 {
		t.Fatalf("header rows = %d for empty log", a.listeningStatsHeaderRows())
	}
	if out := a.renderListeningStatsOverlay(); strings.Contains(out, "Current streak") || strings.Contains(out, "Longest streak") {
		t.Fatalf("empty overlay shows streak rows:\n%s", out)
	}
}

func TestListeningStatsWeekdaySection(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// t1 x2 on Wed 2026-12-30, t2 x1 on Thu 2026-12-31.
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	dayIdx := strings.Index(out, "By day")
	wdIdx := strings.Index(out, "By weekday")
	topIdx := strings.Index(out, "Top tracks")
	wedIdx := strings.Index(out, "Wed")
	thuIdx := strings.Index(out, "Thu")
	if dayIdx < 0 || wdIdx < dayIdx || topIdx < wdIdx || wedIdx < wdIdx || thuIdx < wedIdx || topIdx < thuIdx {
		t.Fatalf("weekday section order wrong: day=%d wd=%d wed=%d thu=%d top=%d\n%s", dayIdx, wdIdx, wedIdx, thuIdx, topIdx, out)
	}
	if strings.Contains(out, "Mon") || strings.Contains(out, "Sun") {
		t.Fatalf("weekday section lists unplayed days:\n%s", out)
	}
	if got := listeningStatsWeekdayRows(a.lsStats); got != 3 {
		t.Fatalf("weekday rows = %d, want 3 (heading + Wed + Thu)", got)
	}
	// Filter to t1 (Miles, Wed only): Thu row disappears.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "By weekday") || !strings.Contains(out, "Wed") || strings.Contains(out, "Thu") {
		t.Fatalf("filtered weekday section wrong:\n%s", out)
	}
	// Empty log drops the section entirely.
	a.lsQuery = ""
	a.lsRows = nil
	a.recomputeListeningStats()
	if got := listeningStatsWeekdayRows(a.lsStats); got != 0 {
		t.Fatalf("empty weekday rows = %d", got)
	}
	if out := a.renderListeningStatsOverlay(); strings.Contains(out, "By weekday") {
		t.Fatalf("empty overlay shows weekday section:\n%s", out)
	}
}

func TestListeningStatsCycleWindow(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)
	oldNow := listeningStatsNow
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	listeningStatsNow = func() time.Time { return now }
	t.Cleanup(func() { listeningStatsNow = oldNow })
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// The seeded log has t1 x2 on 2026-12-30 (2 days ago) and t2 x1 on 2026-12-31.
	// Add an older play (20 days ago) for t3 to exercise the windows.
	a.lsRows = append(a.lsRows, store.PlayHistoryEntry{TrackID: "t3", PlayedAt: now.AddDate(0, 0, -20)})
	a.recomputeListeningStats()
	if a.lsStats.TotalPlays != 4 || a.lsDays != 0 {
		t.Fatalf("initial stats: plays=%d days=%d", a.lsStats.TotalPlays, a.lsDays)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if strings.Contains(out, "Last ") {
		t.Fatalf("all-time overlay shows window chip:\n%s", out)
	}
	// d -> 1 day: only today's plays (none of the seeded plays are today).
	cmd := a.handleListeningStatsKey(runeMsg("d"))
	if cmd != nil {
		t.Fatal("cycle window returned a command")
	}
	if a.lsDays != 1 || a.lsStats.TotalPlays != 0 {
		t.Fatalf("after one d: days=%d plays=%d, want 1/0", a.lsDays, a.lsStats.TotalPlays)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Last 1 day") {
		t.Fatalf("1-day overlay missing singular window chip:\n%s", out)
	}
	// d -> 7 days: drops the 20-day-old play.
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 7 || a.lsStats.TotalPlays != 3 {
		t.Fatalf("after two d: days=%d plays=%d, want 7/3", a.lsDays, a.lsStats.TotalPlays)
	}
	if len(a.lsStats.TopArtists) != 2 {
		t.Fatalf("7-day top artists = %+v", a.lsStats.TopArtists)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "Last 7 days") {
		t.Fatalf("7-day overlay missing window chip:\n%s", out)
	}
	// Windowed export only contains tracks played inside the window.
	msg := a.handleListeningStatsKey(runeMsg("w"))().(playlistExportedMsg)
	if msg.err != nil {
		t.Fatalf("windowed export err = %v", msg.err)
	}
	if data, _ := os.ReadFile(msg.path); strings.Contains(string(data), "/m/3.flac") || !strings.Contains(string(data), "/m/1.mp3") {
		t.Fatalf("windowed m3u = %q", string(data))
	}
	// d -> 30 days: includes the old play and shows the 30-day chip.
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 30 || a.lsStats.TotalPlays != 4 {
		t.Fatalf("after three d: days=%d plays=%d, want 30/4", a.lsDays, a.lsStats.TotalPlays)
	}
	if out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), ""); !strings.Contains(out, "Last 30 days") {
		t.Fatalf("30-day overlay missing chip:\n%s", out)
	}
	// d -> 90 -> 365 -> all time.
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 90 {
		t.Fatalf("after four d: days=%d, want 90", a.lsDays)
	}
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 365 {
		t.Fatalf("after five d: days=%d, want 365", a.lsDays)
	}
	if out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), ""); !strings.Contains(out, "Last 365 days") {
		t.Fatalf("365-day overlay missing chip:\n%s", out)
	}
	a.handleListeningStatsKey(runeMsg("d"))
	if a.lsDays != 0 {
		t.Fatalf("after six d: days=%d, want 0 (all time)", a.lsDays)
	}
	if out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), ""); strings.Contains(out, "Last ") {
		t.Fatalf("all-time overlay still shows window chip:\n%s", out)
	}
	// Window composes with the / filter; cursor and scroll reset on cycle.
	a.handleListeningStatsKey(runeMsg("d")) // 1 day
	a.handleListeningStatsKey(runeMsg("d")) // 7 days: seeded plays still in window
	a.lsCursor = 1
	a.ovlScrollRow = 1
	a.handleListeningStatsKey(runeMsg("/"))
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	if a.lsRows != nil && len(a.lsRows) != 4 {
		t.Fatalf("rows mutated: %d", len(a.lsRows))
	}
	if a.lsStats.TopTracks[0].Artist != "Miles" || len(a.lsStats.TopArtists) != 1 {
		t.Fatalf("filtered windowed stats = %+v", a.lsStats)
	}
	// Ensure search input's d does not resolve to cycle_window.
	if got, ok := registry.Resolve([]Scope{scopeInputSearch}, runeMsg("d"), a); ok && got == actionListeningStatsCycleWindow {
		t.Fatalf("d in search input resolved to cycle_window")
	}
	if got, ok := registry.Resolve([]Scope{scopeOverlayListeningStats}, runeMsg("d"), a); !ok || got != actionListeningStatsCycleWindow {
		t.Fatalf("d in listening stats resolved to %q (ok=%v)", got, ok)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Cycle statistics window") {
		t.Fatal("README key table missing listening stats cycle window action")
	}
	// Closing keeps the persisted window (7 days).
	a.closeOverlay()
	if a.lsDays != 7 {
		t.Fatalf("lsDays after close = %d, want 7", a.lsDays)
	}
}

func TestListeningStatsCycleWindowResetsCursorAndScroll(t *testing.T) {
	oldNow := listeningStatsNow
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	listeningStatsNow = func() time.Time { return now }
	t.Cleanup(func() { listeningStatsNow = oldNow })
	a, _ := newListeningStatsApp(t)
	openListeningStats(t, a)
	a.lsCursor = 1
	a.ovlScrollRow = 3
	a.handleListeningStatsAction(actionListeningStatsCycleWindow, runeMsg("d"))
	if a.lsCursor != 0 || a.ovlScrollRow != 0 {
		t.Fatalf("cursor=%d scroll=%d, want 0/0", a.lsCursor, a.ovlScrollRow)
	}
	// Re-opening the overlay keeps the persisted window.
	a.lsDays = 30
	a.activeOvl = overlayNone
	a.openListeningStatsOverlay()
	if a.lsDays != 30 {
		t.Fatalf("open reset lsDays: %d, want 30", a.lsDays)
	}
}

func TestListeningStatsClearPlayLogAndUndo(t *testing.T) {
	a, st := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	if a.lsStats.TotalPlays != 3 {
		t.Fatalf("initial total plays = %d, want 3", a.lsStats.TotalPlays)
	}
	// Search input state: C is typed as a query character, not a clear.
	a.handleKey(runeMsg("/"))
	cmd := a.handleKey(runeMsg("C"))
	if a.activeOvl != overlayListeningStatsSearch || a.searchInput.Value() != "C" {
		t.Fatalf("search input C: ovl=%v value=%q", a.activeOvl, a.searchInput.Value())
	}
	if got, ok := registry.Resolve([]Scope{scopeInputSearch, scopeGlobal}, runeMsg("C"), a); ok && got == actionListeningStatsClearPlayLog {
		t.Fatalf("C in search input resolved to clear play log")
	}
	_ = cmd
	a.searchInput.SetValue("")
	a.activeOvl = overlayListeningStats
	a.clearListeningStatsFilter()

	// Clear from the overlay: in-memory stats empty, store cleared, status set.
	clearCmd := a.handleListeningStatsKey(runeMsg("C"))
	if clearCmd == nil {
		t.Fatal("C returned nil cmd")
	}
	if a.lsStats.TotalPlays != 0 || len(a.lsStats.Days) != 0 || len(a.lsStats.TopTracks) != 0 {
		t.Fatalf("stats after clear = %+v", a.lsStats)
	}
	if a.statusMsg != T("playlog_cleared") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	a.Update(clearCmd())
	if n, _ := st.PlayLogCount(); n != 0 {
		t.Fatalf("store play log count after clear = %d", n)
	}
	if h, _ := st.HistoryCount(); h != 2 {
		t.Fatalf("history count after clear = %d, want 2 (untouched)", h)
	}
	if stat, _ := st.TrackPlayStats("t1"); stat.PlayCount != 2 {
		t.Fatalf("track stats after clear = %+v, want 2 plays", stat)
	}

	// Undo within the window restores rows, stats and store.
	undoCmd := a.handleListeningStatsKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u returned nil cmd")
	}
	if a.lsStats.TotalPlays != 3 || len(a.lsRows) != 3 {
		t.Fatalf("stats after undo = %+v rows=%d", a.lsStats, len(a.lsRows))
	}
	if !strings.Contains(a.statusMsg, "3") {
		t.Fatalf("undo status = %q", a.statusMsg)
	}
	a.Update(undoCmd())
	rows, err := st.PlayLogRows()
	if err != nil || len(rows) != 3 {
		t.Fatalf("store rows after undo = %+v err=%v", rows, err)
	}
	if rows[0].PlayedAt.UTC().Format(time.RFC3339) != "2026-12-31T09:00:00Z" {
		t.Fatalf("restored newest row = %+v", rows[0])
	}
}

func TestListeningStatsClearPlayLogExpiredAndEmpty(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// Expired undo: clear, but the snapshot is stale/expired.
	a.handleListeningStatsKey(runeMsg("C"))
	if a.undoPlayLog == nil {
		t.Fatal("missing undo snapshot")
	}
	a.undoPlayLog.expiresAt = time.Now().Add(-time.Second)
	if cmd := a.handleListeningStatsKey(runeMsg("u")); cmd != nil {
		t.Fatal("expired undo returned cmd")
	}
	if a.statusMsg != T("undo_expired") || a.lsStats.TotalPlays != 0 {
		t.Fatalf("after expired undo status=%q plays=%d", a.statusMsg, a.lsStats.TotalPlays)
	}
	// Empty log: C is a no-op.
	a.statusMsg = ""
	if cmd := a.handleListeningStatsKey(runeMsg("C")); cmd != nil {
		t.Fatal("clear on empty log returned cmd")
	}
	if a.statusMsg != "" {
		t.Fatalf("clear on empty log set status %q", a.statusMsg)
	}
}

func TestListeningStatsClearPlayLogRespectsFilterWindow(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// Filter to Miles (t1, 2 plays), clear, then undo: filter and window stay.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	a.activeOvl = overlayListeningStats
	if a.lsQuery != "s:miles" {
		t.Fatalf("query after typing = %q", a.lsQuery)
	}
	// No window (days=0): all 2 plays visible.
	a.handleListeningStatsKey(runeMsg("C"))
	if a.lsStats.TotalPlays != 0 {
		t.Fatalf("after clear plays=%d", a.lsStats.TotalPlays)
	}
	a.handleListeningStatsKey(runeMsg("u"))
	if a.lsStats.TotalPlays != 2 || a.lsQuery != "s:miles" {
		t.Fatalf("after undo query=%q plays=%d", a.lsQuery, a.lsStats.TotalPlays)
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Clear play log") || !strings.Contains(table, "Undo clear play log") {
		t.Fatalf("README key table missing clear/undo bindings")
	}
}

func TestListeningStatsHourSection(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 60
	openListeningStats(t, a)
	// Seeded plays: t1 at 10:00 and 11:00, t2 at 09:00 (UTC).
	hrs := listeningStatsHourEntries(a.lsStats)
	if len(hrs) != 3 || hrs[0].Hour != "09" || hrs[1].Hour != "10" || hrs[2].Hour != "11" {
		t.Fatalf("hour entries = %+v", hrs)
	}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	wdIdx := strings.Index(out, "By weekday")
	hrIdx := strings.Index(out, "By hour")
	topIdx := strings.Index(out, "Top tracks")
	h09 := strings.Index(out, "09:00")
	h10 := strings.Index(out, "10:00")
	h11 := strings.Index(out, "11:00")
	if wdIdx < 0 || hrIdx < wdIdx || topIdx < hrIdx || h09 < hrIdx || h10 < h09 || h11 < h10 || topIdx < h11 {
		t.Fatalf("hour section order wrong: wd=%d hr=%d 09=%d 10=%d 11=%d top=%d\n%s", wdIdx, hrIdx, h09, h10, h11, topIdx, out)
	}
	if strings.Contains(out, "00:00") {
		t.Fatalf("hour section lists unplayed hours:\n%s", out)
	}
	if got := listeningStatsHourRows(a.lsStats); got != 4 {
		t.Fatalf("hour rows = %d, want 4 (heading + 09 + 10 + 11)", got)
	}
	// Filter to Bill (t2, 09:00 only) narrows the hour section to 09:00.
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:bill" {
		a.handleKey(runeMsg(string(ch)))
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if !strings.Contains(out, "By hour") || !strings.Contains(out, "09:00") || strings.Contains(out, "10:00") || strings.Contains(out, "11:00") {
		t.Fatalf("filtered hour section wrong:\n%s", out)
	}
	if got := listeningStatsHourRows(a.lsStats); got != 2 {
		t.Fatalf("filtered hour rows = %d, want 2", got)
	}
	// Header rows include the hour section (5 summary + By day + 2 days + By weekday + 2 + By hour + 1 + Top tracks heading).
	wantHeader := 5 + 1 + len(a.lsStats.Days) + listeningStatsWeekdayRows(a.lsStats) + listeningStatsHourRows(a.lsStats) + 1
	if got := a.listeningStatsHeaderRows(); got != wantHeader {
		t.Fatalf("header rows = %d, want %d", got, wantHeader)
	}
	// Empty log drops the section.
	a.handleListeningStatsKey(runeMsg("C"))
	if got := listeningStatsHourRows(a.lsStats); got != 0 {
		t.Fatalf("empty hour rows = %d", got)
	}
}

func TestListeningStatsTopTracksFavoriteMarks(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 60
	openListeningStats(t, a)
	// Favorites not loaded: no favorite mark column (unchanged layout).
	if out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), ""); strings.Contains(out, iconHeartFilled()) {
		t.Fatalf("unexpected favorite mark before set loaded:\n%s", out)
	}
	// Load favorites with t1 (the first top track) favorited.
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t1": {}}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	lines := strings.Split(out, "\n")
	heart := iconHeartFilled()
	var alphaLine, betaLine, milesLine string
	for _, ln := range lines {
		switch {
		case strings.Contains(ln, "Alpha · Miles"):
			alphaLine = ln
		case strings.Contains(ln, "Beta · Bill"):
			betaLine = ln
		case strings.TrimSpace(strings.Trim(ln, "│ ")) == "1  Miles                                                       2 plays":
			milesLine = ln
		case strings.Contains(ln, "1  Miles") && strings.HasSuffix(strings.TrimSpace(ln), "2 plays    │"):
			if !strings.Contains(ln, "·") {
				milesLine = ln
			}
		}
	}
	if alphaLine == "" || betaLine == "" || milesLine == "" {
		t.Fatalf("missing rows:\nalpha=%q\nbeta=%q\nmiles=%q\n%s", alphaLine, betaLine, milesLine, out)
	}
	if !strings.Contains(alphaLine, heart+"   1  Alpha") {
		t.Fatalf("favorited top-track row missing heart before number: %q", alphaLine)
	}
	if strings.Contains(betaLine, heart) || !strings.Contains(betaLine, "   2  Beta · Bill") {
		t.Fatalf("unfavorited top-track row wrong: %q", betaLine)
	}
	// Artist and album rows show the same favorite column: Miles and Kind are
	// marked because their member t1 is favorited, Bill and Portrait are not.
	if !strings.Contains(milesLine, heart) || !strings.Contains(milesLine, heart+"   1  Miles") {
		t.Fatalf("artist row missing favorite mark: %q", milesLine)
	}
	var billLine, kindLine, portraitLine string
	for _, ln := range lines {
		switch {
		case strings.Contains(ln, " 2  Bill") && !strings.Contains(ln, "·"):
			billLine = ln
		case strings.Contains(ln, "Kind · Miles"):
			kindLine = ln
		case strings.Contains(ln, "Portrait · Bill"):
			portraitLine = ln
		}
	}
	if billLine == "" || kindLine == "" || portraitLine == "" {
		t.Fatalf("missing artist/album rows:\nbill=%q\nkind=%q\nportrait=%q\n%s", billLine, kindLine, portraitLine, out)
	}
	if strings.Contains(billLine, heart) {
		t.Fatalf("unfavorited artist row should not show heart: %q", billLine)
	}
	if !strings.Contains(kindLine, heart+"   1  Kind · Miles") {
		t.Fatalf("favorited album row missing heart: %q", kindLine)
	}
	if strings.Contains(portraitLine, heart) {
		t.Fatalf("unfavorited album row should not show heart: %q", portraitLine)
	}
	// Toggling the like updates track, artist and album marks immediately
	// without reopening. The stored favorite state drives the async toggle.
	if err := a.st.AddTrackToPlaylist(store.FavoritesPlaylistID, "t1", 0); err != nil {
		t.Fatal(err)
	}
	for _, msg := range []tea.Msg{runeMsg("L"), favoritesSetLoadedMsg{ids: map[string]struct{}{}}} {
		a.Update(msg)
	}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, heart) {
			t.Fatalf("heart not removed after unlike: %q", ln)
		}
	}
	// Every overlay line stays inside the screen width (no wrapping/overflow).
	for _, ln := range strings.Split(out, "\n") {
		if w := strWidth(ln); w > a.W {
			t.Fatalf("line wider than screen: %d > %d: %q", w, a.W, ln)
		}
	}
}

func TestListeningStatsRemoveTrackPlayLogAndUndo(t *testing.T) {
	a, st := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	if a.lsStats.TotalPlays != 3 || len(a.lsRows) != 3 {
		t.Fatalf("initial plays=%d rows=%d", a.lsStats.TotalPlays, len(a.lsRows))
	}
	// Cursor on t1 (Alpha, Miles) with 2 plays; x removes its rows.
	cmd := a.handleListeningStatsKey(runeMsg("x"))
	if cmd == nil {
		t.Fatal("x returned nil cmd")
	}
	if a.lsStats.TotalPlays != 1 || len(a.lsRows) != 1 || a.lsRows[0].TrackID != "t2" {
		t.Fatalf("after x: plays=%d rows=%+v", a.lsStats.TotalPlays, a.lsRows)
	}
	if !strings.Contains(a.statusMsg, "Alpha") || !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if len(a.lsStats.TopTracks) != 1 || a.lsStats.TopTracks[0].ID != "t2" {
		t.Fatalf("top tracks after x = %+v", a.lsStats.TopTracks)
	}
	a.Update(cmd())
	rows, err := st.PlayLogRows()
	if err != nil || len(rows) != 1 || rows[0].TrackID != "t2" {
		t.Fatalf("store rows after x = %+v err=%v", rows, err)
	}
	// History and cumulative stats are untouched by the removal.
	if n, _ := st.HistoryCount(); n != 2 {
		t.Fatalf("history count = %d, want 2", n)
	}
	if stat, _ := st.TrackPlayStats("t1"); stat.PlayCount != 2 {
		t.Fatalf("t1 stats = %+v, want 2 plays", stat)
	}
	// Undo within 5 seconds restores the removed rows in place.
	undoCmd := a.handleListeningStatsKey(runeMsg("u"))
	if undoCmd == nil {
		t.Fatal("u returned nil cmd")
	}
	if a.lsStats.TotalPlays != 3 || len(a.lsRows) != 3 {
		t.Fatalf("after undo: plays=%d rows=%d", a.lsStats.TotalPlays, len(a.lsRows))
	}
	if a.lsRows[0].TrackID != "t2" || a.lsRows[1].TrackID != "t1" || a.lsRows[2].TrackID != "t1" {
		t.Fatalf("restored row order = %+v", a.lsRows)
	}
	if !strings.Contains(a.statusMsg, "2") {
		t.Fatalf("undo status = %q", a.statusMsg)
	}
	a.Update(undoCmd())
	rows, _ = st.PlayLogRows()
	if len(rows) != 3 {
		t.Fatalf("store rows after undo = %+v", rows)
	}
	// The newest row is still t2 at 2026-12-31 09:00.
	if rows[0].TrackID != "t2" || rows[0].PlayedAt.UTC().Format(time.RFC3339) != "2026-12-31T09:00:00Z" {
		t.Fatalf("newest row after undo = %+v", rows[0])
	}
}

func TestListeningStatsRemoveTrackPlayLogStates(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, a)
	// Cursor on t1, remove t1, then move cursor to t2 and remove it too: the
	// newest removal replaces the undo snapshot (after only t2 remains).
	if cmd := a.handleListeningStatsKey(runeMsg("x")); cmd == nil {
		t.Fatal("first x returned nil")
	}
	// Undo restores the first removal, then remove again from a filtered view:
	// the filter is kept and statistics recompute.
	a.handleListeningStatsKey(runeMsg("u"))
	a.handleKey(runeMsg("/"))
	for _, ch := range "s:miles" {
		a.handleKey(runeMsg(string(ch)))
	}
	a.activeOvl = overlayListeningStats
	if a.lsStats.TotalPlays != 2 || len(a.lsStats.TopTracks) != 1 {
		t.Fatalf("filtered before x: %+v", a.lsStats)
	}
	if cmd := a.handleListeningStatsKey(runeMsg("x")); cmd == nil {
		t.Fatal("filtered x returned nil")
	}
	if a.lsStats.TotalPlays != 0 || a.lsQuery != "s:miles" || len(a.lsRows) != 1 {
		t.Fatalf("filtered after x: plays=%d query=%q rows=%d", a.lsStats.TotalPlays, a.lsQuery, len(a.lsRows))
	}
	a.handleListeningStatsKey(runeMsg("u"))
	if a.lsStats.TotalPlays != 2 || a.lsQuery != "s:miles" {
		t.Fatalf("filtered after undo: plays=%d query=%q", a.lsStats.TotalPlays, a.lsQuery)
	}

	// Expired undo: snapshot stale -> undo expired, no write.
	a.handleListeningStatsKey(runeMsg("x"))
	a.undoPlayLog.expiresAt = time.Now().Add(-time.Second)
	if cmd := a.handleListeningStatsKey(runeMsg("u")); cmd != nil {
		t.Fatal("expired undo returned cmd")
	}
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("expired status = %q", a.statusMsg)
	}

	// Log changed after removal (a new row appeared): undo expires.
	b, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, b)
	b.handleListeningStatsKey(runeMsg("x"))
	b.lsRows = append(b.lsRows, store.PlayHistoryEntry{TrackID: "t1", PlayedAt: time.Now().UTC()})
	if cmd := b.handleListeningStatsKey(runeMsg("u")); cmd != nil {
		t.Fatal("changed-log undo returned cmd")
	}
	if b.statusMsg != T("undo_expired") {
		t.Fatalf("changed-log status = %q", b.statusMsg)
	}

	// Empty log: x is a no-op.
	c, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	openListeningStats(t, c)
	c.handleListeningStatsKey(runeMsg("C"))
	c.statusMsg = ""
	if cmd := c.handleListeningStatsKey(runeMsg("x")); cmd != nil {
		t.Fatal("x on empty log returned cmd")
	}
	if c.statusMsg != "" {
		t.Fatalf("x on empty log set status %q", c.statusMsg)
	}
	// Search input: x is typed as a query character, not the remove action.
	c.handleKey(runeMsg("/"))
	c.handleKey(runeMsg("x"))
	if c.activeOvl != overlayListeningStatsSearch || c.searchInput.Value() != "x" {
		t.Fatalf("search input x: ovl=%v value=%q", c.activeOvl, c.searchInput.Value())
	}
	if got, ok := registry.Resolve([]Scope{scopeInputSearch, scopeGlobal}, runeMsg("x"), c); ok && got == actionListeningStatsRemovePlayLog {
		t.Fatalf("x in search input resolved to remove play log")
	}
	if table := ReadmeKeyTables(); !strings.Contains(table, "Remove selected track's play log entries") {
		t.Fatalf("README key table missing remove play log action")
	}
}

func TestListeningStatsArtistAlbumFavoriteAnyMember(t *testing.T) {
	a, _ := newListeningStatsApp(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	a.W, a.H = 100, 60
	// Second Miles track, same album group, not played yet: it is a loaded
	// member for the favorite grouping but not part of the top ranking.
	openListeningStats(t, a)
	a.lsTracks = append(a.lsTracks, library.Track{
		ID: "t2b", Path: "/m/2b.mp3", Title: "Beta", Artist: "Miles", Album: "Kind", Genre: "Jazz", FileFormat: "MP3", Duration: time.Minute,
	})
	// Only the unplayed second Miles track is favorited: the artist row and
	// album row must still be marked via the any-member rule.
	a.favoriteSetReady = true
	a.favoriteSet = map[string]struct{}{"t2b": {}}
	out := auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	heart := iconHeartFilled()
	var miles, bill, kind, portrait, jazz string
	for _, ln := range strings.Split(out, "\n") {
		switch {
		case strings.Contains(ln, " 1  Miles") && !strings.Contains(ln, "·"):
			miles = ln
		case strings.Contains(ln, " 2  Bill") && !strings.Contains(ln, "·"):
			bill = ln
		case strings.Contains(ln, "Kind · Miles"):
			kind = ln
		case strings.Contains(ln, "Portrait · Bill"):
			portrait = ln
		case strings.Contains(ln, "Jazz"):
			jazz = ln
		}
	}
	if miles == "" || bill == "" || kind == "" || portrait == "" {
		t.Fatalf("missing rows:\n%s", out)
	}
	if !strings.Contains(miles, heart) || !strings.Contains(kind, heart) {
		t.Fatalf("any-member favorite not shown: miles=%q kind=%q", miles, kind)
	}
	if strings.Contains(bill, heart) || strings.Contains(portrait, heart) {
		t.Fatalf("unrelated rows marked: bill=%q portrait=%q", bill, portrait)
	}
	// The Jazz genre row covers the favorited Miles track, so it is marked too.
	if jazz == "" || !strings.Contains(jazz, heart) {
		t.Fatalf("genre row missing favorite mark: %q", jazz)
	}
	// Clearing the only favorite clears both group marks.
	a.favoriteSet = map[string]struct{}{}
	out = auditANSI.ReplaceAllString(a.renderListeningStatsOverlay(), "")
	if strings.Contains(out, heart) {
		t.Fatalf("heart remained with empty favorite set:\n%s", out)
	}
}
