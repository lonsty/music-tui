package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func ratingTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "rating.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, tr := range []library.Track{
		{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", Album: "Al", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", Album: "Al", FileFormat: "FLAC"},
		{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C", Album: "Al2", FileFormat: "MP3"},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func ratingTestTracks() []library.Track {
	return []library.Track{
		{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", Album: "Al", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/t2.mp3", Title: "Two", Artist: "B", Album: "Al", FileFormat: "FLAC"},
		{ID: "t3", Path: "/m/t3.mp3", Title: "Three", Artist: "C", Album: "Al2", FileFormat: "MP3"},
	}
}

func storedRating(t *testing.T, st *store.Store, id string) int {
	t.Helper()
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range tracks {
		if tr.ID == id {
			return tr.Rating
		}
	}
	t.Fatalf("track %s not in store", id)
	return 0
}

func TestRatingStars(t *testing.T) {
	cases := map[int]string{0: "☆☆☆☆☆", 1: "★☆☆☆☆", 3: "★★★☆☆", 5: "★★★★★", 7: "★★★★★", -1: "☆☆☆☆☆"}
	for in, want := range cases {
		if got := ratingStars(in); got != want {
			t.Errorf("ratingStars(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestRateKeymapScopes(t *testing.T) {
	a := testApp()
	if a.activeOvl == overlayNone {
		a.activeOvl = overlayNone
	}
	check := func(scope Scope, want ActionID) {
		t.Helper()
		got, ok := registry.Resolve([]Scope{scope, scopeGlobal}, runeMsg("v"), a)
		if !ok || got != want {
			t.Errorf("scope %s: v = %q (ok=%v), want %s", scope, got, ok, want)
		}
	}
	for _, sc := range []Scope{scopeLocalTracks, scopeTracklist, scopePlaylistTracks, scopeGroup, scopeOverlayQueue, scopeOverlayRecent, scopeOverlayTopPlayed, scopeOverlayDuplicates, scopeOverlayListeningStats, scopeOverlayInfo, scopeFullscreen} {
		check(sc, actionRate)
	}
	// Input scopes treat v as text.
	if got, ok := registry.Resolve([]Scope{scopeInputSearch, scopeGlobal}, runeMsg("v"), a); ok {
		t.Errorf("input search v resolved to %q", got)
	}
	if got := T("action_rate"); got == "" || got == "action_rate" {
		t.Fatalf("missing action_rate translation: %q", got)
	}
}

func TestRateCyclesAndPersistsInLocalList(t *testing.T) {
	st := ratingTestStore(t)
	a := testApp(ratingTestTracks()...)
	a.st = st
	a.W, a.H = 100, 30

	for i := 1; i <= 6; i++ {
		cmd := a.handleKey(runeMsg("v"))
		if cmd == nil {
			t.Fatalf("press %d: v returned nil", i)
		}
		msg, ok := cmd().(ratingChangedMsg)
		if !ok {
			t.Fatalf("press %d: msg = %T, want ratingChangedMsg", i, cmd())
		}
		a.Update(msg)
		want := i
		if i == 6 {
			want = 0
		}
		if got := storedRating(t, st, "t1"); got != want {
			t.Fatalf("press %d: stored rating = %d, want %d", i, got, want)
		}
		if got := a.tracks[0].Rating; got != want {
			t.Fatalf("press %d: in-memory rating = %d, want %d", i, got, want)
		}
		if !strings.Contains(a.statusMsg, ratingStars(want)) {
			t.Fatalf("press %d: status = %q, want stars %q", i, a.statusMsg, ratingStars(want))
		}
	}
	// Chinese status label.
	SetLang(LangZH)
	defer SetLang(LangEN)
	cmd := a.handleKey(runeMsg("v"))
	a.Update(cmd())
	if !strings.Contains(a.statusMsg, "评分") || !strings.Contains(a.statusMsg, "★☆☆☆☆") {
		t.Fatalf("zh status = %q", a.statusMsg)
	}
}

func TestRateTargetsOverlaysGroupsAndInfo(t *testing.T) {
	st := ratingTestStore(t)
	a := testApp(ratingTestTracks()...)
	a.st = st
	a.W, a.H = 100, 30

	// Queue overlay.
	a.ids = []string{"t2"}
	a.activeOvl = overlayQueue
	if cmd := a.handleQueueKey(runeMsg("v")); cmd == nil {
		t.Fatal("queue v returned nil")
	} else {
		a.Update(cmd())
	}
	if got := storedRating(t, st, "t2"); got != 1 {
		t.Fatalf("queue rating = %d, want 1", got)
	}

	// Recent overlay.
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{a.tracks[2]}
	a.recentTimes = []time.Time{time.Now()}
	a.recentLoaded = true
	a.refreshRecentFilter()
	if cmd := a.handleRecentKey(runeMsg("v")); cmd == nil {
		t.Fatal("recent v returned nil")
	} else {
		a.Update(cmd())
	}
	if got := storedRating(t, st, "t3"); got != 1 {
		t.Fatalf("recent rating = %d, want 1", got)
	}

	// Top played overlay.
	a.activeOvl = overlayTopPlayed
	a.tpEntries = []store.PlayStatEntry{{Track: a.tracks[0], PlayCount: 2, LastPlayedAt: time.Now()}}
	a.tpLoaded = true
	a.recomputeTopPlayedWindow()
	if cmd := a.handleTopPlayedKey(runeMsg("v")); cmd == nil {
		t.Fatal("top played v returned nil")
	} else {
		a.Update(cmd())
	}
	if got := storedRating(t, st, "t1"); got != 1 {
		t.Fatalf("top played rating = %d, want 1", got)
	}

	// Group view: first track of the selected group.
	b := testApp(ratingTestTracks()...)
	b.st = st
	b.view = libraryViewAlbums
	b.groupsBuilt = false
	b.groupsDirty = true
	b.rebuildGroups()
	if len(b.activeGroups()) == 0 {
		t.Fatal("no album groups")
	}
	b.W, b.H = 100, 30
	firstID := b.activeGroups()[0].IDs[0]
	if cmd := b.handleGroupKey(runeMsg("v")); cmd == nil {
		t.Fatal("group v returned nil")
	} else {
		b.Update(cmd())
	}
	if got := storedRating(t, st, firstID); got != 1 {
		t.Fatalf("group first track %s rating = %d, want 1", firstID, got)
	}

	// Playlist track layer.
	cTracks := ratingTestTracks()
	cTracks[1].Rating = 1 // store already holds t2 = 1 from the queue step
	c := testApp(cTracks...)
	c.st = st
	c.activeTab = tabPlaylist
	c.depth = playlistDepthTracks
	c.playlists = []store.Playlist{{ID: "p", Name: "Road"}}
	c.plTracks = []library.Track{c.tracks[1]}
	c.listCursor = 0
	c.W, c.H = 100, 30
	if cmd := c.handlePlaylistTracksKey(runeMsg("v")); cmd == nil {
		t.Fatal("playlist v returned nil")
	} else if msg, ok := cmd().(ratingChangedMsg); !ok || msg.trackID != "t2" {
		t.Fatalf("playlist v msg = %+v, want ratingChangedMsg for t2", msg)
	} else {
		c.Update(msg)
	}
	if got := storedRating(t, st, "t2"); got != 2 {
		t.Fatalf("playlist rating = %d, want 2", got)
	}

	// Info overlay: rates the described track and shows the row.
	d := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Rating: 0})
	d.st = st
	d.tracks = []library.Track{{ID: "t1", Path: "/m/t1.mp3", Title: "One"}}
	d.applyFilter()
	if cmd := d.handleInfoKey(runeMsg("v")); cmd == nil {
		t.Fatal("info v returned nil")
	} else {
		d.Update(cmd())
	}
	if got := storedRating(t, st, "t1"); got != 1 {
		t.Fatalf("info rating = %d, want 1", got)
	}
	out := auditANSI.ReplaceAllString(d.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_rating")) || !strings.Contains(out, "★☆☆☆☆") {
		t.Fatalf("info overlay missing rating row:\n%s", out)
	}
}

func TestInfoOverlayShowsRatingOnlyWhenRated(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Rating: 3})
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "Rating") || !strings.Contains(out, "★★★☆☆") {
		t.Fatalf("rated info overlay missing stars:\n%s", out)
	}
	b := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"})
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, "Rating") || strings.Contains(out, "☆") {
		t.Fatalf("unrated info overlay rendered a rating row:\n%s", out)
	}
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "评分") || !strings.Contains(out, "★★★☆☆") {
		t.Fatalf("zh rated info overlay missing stars:\n%s", out)
	}
}

func TestRatingSortOrderAndResortOnRate(t *testing.T) {
	st := ratingTestStore(t)
	tracks := ratingTestTracks()
	tracks[0].Rating = 5
	tracks[1].Rating = 1
	a := testApp(tracks...)
	a.st = st
	a.W, a.H = 100, 30
	a.sortLocalTracks(a.tracks)
	a.sortOrder = library.SortRating
	a.applyFilter()
	if got := strings.Join(localIDs(a), ","); got != "t1,t2,t3" {
		t.Fatalf("rating order = %s, want t1,t2,t3", got)
	}
	if got := sortOrderLabel(library.SortRating); got == "" || got == "sort_rating" {
		t.Fatalf("sortOrderLabel(SortRating) = %q", got)
	}
	// Cursor on the unrated t3; rating it twice (2 stars) moves it between
	// t1 (5) and t2 (1), keeping the cursor on t3.
	if a.cursorPos = a.filteredPos("t3"); a.cursorPos < 0 {
		t.Fatal("t3 not filtered")
	}
	for i := 0; i < 2; i++ {
		a.Update(a.handleKey(runeMsg("v"))())
	}
	if got := strings.Join(localIDs(a), ","); got != "t1,t3,t2" {
		t.Fatalf("after rating order = %s, want t1,t3,t2", got)
	}
	if a.cursorPos != 1 {
		t.Fatalf("cursor = %d, want 1 (following t3)", a.cursorPos)
	}
	// Reverse keeps unrated last: t2 (1), t3 (2), t1 (5).
	a.toggleSortDesc()
	if got := strings.Join(localIDs(a), ","); got != "t2,t3,t1" {
		t.Fatalf("desc order = %s, want t2,t3,t1", got)
	}
	// Cycle reaches rating after plays.
	b := sortTestApp()
	b.sortOrder = library.SortPlayCount
	if cmd := b.cycleSortOrder(); cmd != nil {
		t.Fatalf("cycle to rating returned unexpected cmd")
	}
	if b.sortOrder != library.SortRating {
		t.Fatalf("sortOrder = %v, want SortRating", b.sortOrder)
	}
	if !strings.Contains(b.statusMsg, T("sort_rating")) {
		t.Fatalf("status = %q", b.statusMsg)
	}
}

func TestRateNilTargetNoop(t *testing.T) {
	a := testApp()
	a.st = nil
	if cmd := a.handleKey(runeMsg("v")); cmd != nil {
		t.Fatal("empty library returned a command")
	}
}

func fullscreenRatingApp(tracks []library.Track) *App {
	a := &App{
		W: 100, H: 30,
		activeTab:     tabLocal,
		currentView:   viewFullscreen,
		searchInput:   textinput.New(),
		progressBar:   progress.New(progress.WithoutPercentage()),
		mqTitle:       NewMarquee("", marqueeSep),
		mqArtist:      NewMarquee("", marqueeSep),
		mqAlbum:       NewMarquee("", marqueeSep),
		mqRow:         NewMarquee("", marqueeSep),
		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{tracks: tracks},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.applyFilter()
	a.syncMarquees()
	return a
}

func TestFullscreenRateCurrentTrack(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	st := ratingTestStore(t)
	a := fullscreenRatingApp(ratingTestTracks())
	a.st = st
	a.cursorPos = 2 // cursor on t3, playing t1
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One", Artist: "A", Album: "Al", FileFormat: "MP3"}
	playing := a.currentTrack

	for i := 1; i <= 2; i++ {
		cmd := a.handleFullscreenKey(runeMsg("v"))
		if cmd == nil {
			t.Fatalf("fullscreen v press %d returned nil", i)
		}
		msg, ok := cmd().(ratingChangedMsg)
		if !ok || msg.trackID != "t1" {
			t.Fatalf("press %d: msg = %+v, want ratingChangedMsg for t1", i, msg)
		}
		a.Update(msg)
		if got := storedRating(t, st, "t1"); got != i {
			t.Fatalf("press %d: stored rating = %d, want %d", i, got, i)
		}
		if playing.Rating != i {
			t.Fatalf("press %d: currentTrack rating = %d, want %d", i, playing.Rating, i)
		}
		if got := storedRating(t, st, "t3"); got != 0 {
			t.Fatalf("press %d: cursor track t3 was rated %d", i, got)
		}
		if a.cursorPos != 2 {
			t.Fatalf("press %d: cursor moved to %d", i, a.cursorPos)
		}
		if !strings.Contains(a.statusMsg, ratingStars(i)) {
			t.Fatalf("press %d: status = %q", i, a.statusMsg)
		}
	}
	out := auditANSI.ReplaceAllString(a.renderFullscreen(), "")
	if !strings.Contains(out, "★★☆☆☆") {
		t.Fatalf("fullscreen missing stars after rating:\n%s", out)
	}
}

func TestFullscreenRateNoTrackNoop(t *testing.T) {
	a := fullscreenRatingApp(ratingTestTracks())
	a.currentTrack = nil
	if cmd := a.handleFullscreenKey(runeMsg("v")); cmd != nil {
		t.Fatalf("fullscreen v without playing track returned a command")
	}
	if a.statusMsg != "" {
		t.Fatalf("status = %q, want empty", a.statusMsg)
	}
}

func TestFullscreenRateOverlayStillTargetsOverlay(t *testing.T) {
	st := ratingTestStore(t)
	a := fullscreenRatingApp(ratingTestTracks())
	a.st = st
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"}
	a.ids = []string{"t2"}
	a.activeOvl = overlayQueue
	cmd := a.handleKey(runeMsg("v"))
	if cmd == nil {
		t.Fatal("queue overlay v on fullscreen returned nil")
	}
	msg, ok := cmd().(ratingChangedMsg)
	if !ok || msg.trackID != "t2" {
		t.Fatalf("msg = %+v, want ratingChangedMsg for t2", msg)
	}
	a.Update(msg)
	if got := storedRating(t, st, "t2"); got != 1 {
		t.Fatalf("queue track rating = %d, want 1", got)
	}
	if got := storedRating(t, st, "t1"); got != 0 {
		t.Fatalf("playing track was rated from overlay: %d", got)
	}
}

func TestFullscreenRatingRowOnlyWhenRated(t *testing.T) {
	restoreLangIcons(t)
	old := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(old) })
	lipgloss.SetColorProfile(termenv.TrueColor)

	tracks := []library.Track{
		{ID: "t1", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "FLAC", Duration: 5 * time.Minute},
	}
	newApp := func(rating int) *App {
		a := &App{
			W: 120, H: 30,
			currentView:   viewFullscreen,
			searchInput:   textinput.New(),
			progressBar:   progress.New(progress.WithoutPercentage()),
			mqTitle:       NewMarquee("Song", marqueeSep),
			mqArtist:      NewMarquee("Artist", marqueeSep),
			mqAlbum:       NewMarquee("Album", marqueeSep),
			mqRow:         NewMarquee("", marqueeSep),
			PlaybackState: PlaybackState{volume: 0.8},
			LibraryState:  LibraryState{tracks: tracks},
			LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
		}
		if rating > 0 {
			a.tracks[0].Rating = rating
		}
		a.currentTrack = &a.tracks[0]
		a.framePlayback = playbackFrame{position: time.Minute, duration: 5 * time.Minute, state: audio.StatePlaying}
		a.syncMarquees()
		return a
	}

	out := auditANSI.ReplaceAllString(newApp(0).renderFullPlayer(), "")
	if strings.Contains(out, "★") || strings.Contains(out, "☆") {
		t.Fatalf("unrated fullscreen rendered a rating row:\n%s", out)
	}
	rated := auditANSI.ReplaceAllString(newApp(3).renderFullPlayer(), "")
	if !strings.Contains(rated, "★★★☆☆") {
		t.Fatalf("rated fullscreen missing stars:\n%s", rated)
	}
	// Stars sit directly below the album line.
	lines := strings.Split(rated, "\n")
	albumIdx, starIdx := -1, -1
	for i, ln := range lines {
		if strings.Contains(ln, "Album") && albumIdx < 0 {
			albumIdx = i
		}
		if strings.Contains(ln, "★★★☆☆") {
			starIdx = i
		}
	}
	if starIdx < 0 || starIdx != albumIdx+1 {
		t.Fatalf("rating row at %d, album at %d", starIdx, albumIdx)
	}
	// Direct and legacy paths agree for rated and unrated tracks.
	for _, rating := range []int{0, 1, 5} {
		a := newApp(rating)
		if got, want := a.buildFullPlayerContent(a.fullPlayerInnerW(), a.fullBodyH()), a.buildFullPlayerContentLegacy(a.fullPlayerInnerW(), a.fullBodyH()); got != want {
			t.Fatalf("rating %d: direct != legacy", rating)
		}
	}
	// Narrow terminal: no line exceeds the terminal width.
	for _, w := range []int{20, 40, 60} {
		a := newApp(5)
		a.W, a.H = w, 24
		for _, ln := range strings.Split(a.renderFullscreen(), "\n") {
			if got := strWidth(ln); got > w {
				t.Errorf("W=%d fullscreen line width %d exceeds terminal: %q", w, got, ln)
			}
		}
	}
}

func TestFullscreenLikeCurrentTrack(t *testing.T) {
	st := ratingTestStore(t)
	a := fullscreenRatingApp(ratingTestTracks())
	a.st = st
	a.cursorPos = 2
	a.currentTrack = &library.Track{ID: "t1", Path: "/m/t1.mp3", Title: "One"}
	cmd := a.handleFullscreenKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("fullscreen L returned nil")
	}
	msg, ok := cmd().(favoriteChangedMsg)
	if !ok || msg.trackID != "t1" || !msg.isFavorite {
		t.Fatalf("msg = %+v, want favoriteChangedMsg t1 favorite", msg)
	}
	a.Update(msg)
	if !a.isFavorite {
		t.Fatal("isFavorite not set for playing track")
	}
	in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1")
	if err != nil || !in {
		t.Fatalf("t1 not in favorites: in=%v err=%v", in, err)
	}
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t3"); in {
		t.Fatal("cursor track t3 was favorited from fullscreen")
	}
	// Second press unfavorites.
	cmd = a.handleFullscreenKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("second fullscreen L returned nil")
	}
	a.Update(cmd())
	if in, _ := st.IsTrackInPlaylist(store.FavoritesPlaylistID, "t1"); in {
		t.Fatal("t1 still in favorites after toggle off")
	}
	// Overlay above fullscreen still targets the overlay row.
	a.ids = []string{"t2"}
	a.activeOvl = overlayQueue
	cmd = a.handleKey(runeMsg("L"))
	if cmd == nil {
		t.Fatal("queue L above fullscreen returned nil")
	}
	if msg, ok := cmd().(favoriteChangedMsg); !ok || msg.trackID != "t2" {
		t.Fatalf("overlay msg = %+v, want favoriteChangedMsg t2", msg)
	}
}
