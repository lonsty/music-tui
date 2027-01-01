package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func miniLyricsClickApp(t *testing.T) *App {
	t.Helper()
	oldNow := addedWindowNow
	addedWindowNow = func() time.Time { return time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { addedWindowNow = oldNow })
	tracks := []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: 3 * time.Minute},
		{ID: "t2", Path: "/m/2.mp3", Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: 2 * time.Minute},
	}
	a := testApp(tracks...)
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.rightMode = rightPanelLyrics
	a.currentTrack = &a.tracks[0]
	a.synced = true
	a.lines = []lyrics.Line{
		{Time: 0, Text: "line zero"},
		{Time: 10 * time.Second, Text: "line one"},
		{Time: 20 * time.Second, Text: "line two"},
		{Time: 30 * time.Second, Text: "line three"},
		{Time: 40 * time.Second, Text: "line four"},
		{Time: 50 * time.Second, Text: "line five"},
		{Time: 60 * time.Second, Text: "line six"},
		{Time: 70 * time.Second, Text: "line seven"},
	}
	a.progressBar = progress.New(progress.WithoutPercentage())
	a.mqTitle = NewMarquee("Song", marqueeSep)
	a.mqMeta = NewMarquee("Artist · Album", marqueeSep)
	a.mqArtist = NewMarquee("Artist", marqueeSep)
	a.mqAlbum = NewMarquee("Album", marqueeSep)
	a.mqPlRow = NewMarquee("", marqueeSep)
	a.syncMarquees()
	a.activeIdx = 2
	a.browseCenterIdx = -1
	_ = a.View()
	return a
}

func TestMiniLyricsClickPinsAndSeeks(t *testing.T) {
	a := miniLyricsClickApp(t)
	if !a.frameLyrics.valid || a.frameLyrics.kind != hitMiniLyrics {
		t.Fatalf("frameLyrics = %+v, want valid mini lyrics", a.frameLyrics)
	}
	h := a.frameLyrics
	// The centre row displays the active lyric line (follow mode, activeIdx 2)
	// and the next row displays line 3.
	frame := auditANSI.ReplaceAllString(a.View(), "")
	lines := strings.Split(frame, "\n")
	centreY := h.rowTop + (h.rowEnd-h.rowTop)/2
	if !strings.Contains(lines[centreY], "line two") {
		t.Fatalf("centre row %d = %q, want line two", centreY, lines[centreY])
	}
	if !strings.Contains(lines[centreY+1], "line three") {
		t.Fatalf("centre+1 row %d = %q, want line three", centreY+1, lines[centreY+1])
	}
	// Click the centre row + 1: the clicked line is 3.
	x := (h.x0 + h.x1) / 2
	click(a, x, centreY+1)
	if a.browseCenterIdx != 3 {
		t.Fatalf("browseCenterIdx = %d, want 3", a.browseCenterIdx)
	}
	// Second click on the same line (now pinned at the centre row) seeks and
	// returns to follow mode.
	_ = a.View()
	y := a.frameLyrics.rowTop + (a.frameLyrics.rowEnd-a.frameLyrics.rowTop)/2
	cmd := a.handleMouse(tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if cmd == nil {
		t.Fatal("second click did not return seek command")
	}
	if a.browseCenterIdx != -1 {
		t.Fatalf("browseCenterIdx after seek = %d, want -1 (follow)", a.browseCenterIdx)
	}
}

func TestMiniLyricsClickIgnoresChromeAndUnsynchronized(t *testing.T) {
	a := miniLyricsClickApp(t)
	h := a.frameLyrics
	x := (h.x0 + h.x1) / 2
	// Border / player-panel columns are ignored.
	click(a, h.x0-1, h.rowTop+2)
	click(a, h.x1+1, h.rowTop+2)
	if a.browseCenterIdx != -1 {
		t.Fatalf("chrome click moved browse cursor: %d", a.browseCenterIdx)
	}
	// Clicking below the lyric area (progress bar / controls) is ignored.
	click(a, x, h.rowEnd+1)
	if a.browseCenterIdx != -1 {
		t.Fatalf("below-area click moved browse cursor: %d", a.browseCenterIdx)
	}
	// Unsynchronised lyrics record no hit region.
	a.synced = false
	_ = a.View()
	if a.frameLyrics.valid {
		t.Fatal("unsynced lyrics recorded a hit region")
	}
	// With an overlay open the lyric region is cleared.
	a.synced = true
	a.activeOvl = overlayHelp
	_ = a.View()
	if a.frameLyrics.valid {
		t.Fatal("overlay frame exposed mini lyrics hit region")
	}
}

func TestMiniLyricsClickLegacyPathRecordsHit(t *testing.T) {
	a := miniLyricsClickApp(t)
	// Force the legacy path: meta text wider than the panel.
	a.mqMeta = NewMarquee(string(make([]byte, 0)), marqueeSep)
	a.mqMeta = NewMarquee("a very long artist and album line that will not fit the mini lyrics panel width", marqueeSep)
	a.syncMarquees()
	_ = a.View()
	if !a.frameLyrics.valid {
		t.Fatal("legacy mini lyrics path did not record hit region")
	}
	// Click the centre lyric row: follow centre is activeIdx (2).
	click(a, (a.frameLyrics.x0+a.frameLyrics.x1)/2, a.frameLyrics.rowTop+(a.frameLyrics.rowEnd-a.frameLyrics.rowTop)/2)
	if a.browseCenterIdx != 2 {
		t.Fatalf("legacy click pinned %d, want 2 (frame=%+v)", a.browseCenterIdx, a.frameLyrics)
	}
}
