package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

// seekClickTestApp builds a normal-view local app with a loaded two-second
// test stream so click-to-seek has a real duration.
func seekClickTestApp(t *testing.T) *App {
	t.Helper()
	oldProf := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(oldProf) })
	lipgloss.SetColorProfile(termenv.TrueColor)
	wav := writePCMTestWAV(t, 88200, 44100) // 2 seconds
	p := loadedTestPlayer(t, wav)
	tracks := []library.Track{
		{ID: "t1", Path: wav, Title: "Song", Artist: "Artist", Album: "Album", FileFormat: "WAV", Duration: 2 * time.Second},
		{ID: "t2", Path: wav, Title: "Other", Artist: "Artist", Album: "Album", FileFormat: "WAV", Duration: 2 * time.Second},
	}
	a := &App{
		W: 120, H: 30,
		searchInput:   textinput.New(),
		progressBar:   progress.New(progress.WithoutPercentage()),
		mqTitle:       NewMarquee("Song", marqueeSep),
		mqMeta:        NewMarquee("Artist · Album", marqueeSep),
		mqArtist:      NewMarquee("Artist", marqueeSep),
		mqAlbum:       NewMarquee("Album", marqueeSep),
		mqRow:         NewMarquee("", marqueeSep),
		mqPlRow:       NewMarquee("", marqueeSep),
		player:        p,
		PlaybackState: PlaybackState{volume: 0.8},
		LibraryState:  LibraryState{tracks: tracks},
		LyricsState:   LyricsState{activeIdx: -1, prevActiveIdx: -1, browseCenterIdx: -1},
	}
	a.currentTrack = &a.tracks[0]
	a.applyFilter()
	a.syncMarquees()
	return a
}

func TestProgressBarClickFullscreenDirect(t *testing.T) {
	a := seekClickTestApp(t)
	a.currentView = viewFullscreen
	a.W, a.H = 120, 30
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("fullscreen direct frame did not record seek bar")
	}
	assertSeekBarOnFrame(t, a)
	p := a.player
	if p.State() != audio.StatePlaying {
		t.Fatalf("state = %v, want playing", p.State())
	}
	// Click the bar column at ~75% width: target ~1.5s of the 2s stream.
	col := s.x0 + (s.x1-s.x0)*3/4
	cmd := a.handleLeftClick(col, s.y)
	if cmd == nil {
		t.Fatal("click on progress bar returned nil command")
	}
	msg, ok := cmd().(seekDoneMsg)
	if !ok {
		t.Fatalf("cmd returned %T, want seekDoneMsg", cmd())
	}
	if msg.dur != 2*time.Second {
		t.Fatalf("dur = %v, want 2s", msg.dur)
	}
	if got := p.Position(); got < 1300*time.Millisecond || got > 1800*time.Millisecond {
		t.Fatalf("position = %v, want ~1.5s", got)
	}
	if p.State() != audio.StatePlaying {
		t.Fatalf("state after seek = %v, want playing preserved", p.State())
	}
}

// assertSeekBarOnFrame verifies that the recorded seek bar rectangle matches a
// progress-bar row in the rendered frame (full or empty bar glyph at x0..x1).
func assertSeekBarOnFrame(t *testing.T, a *App) {
	t.Helper()
	frame := auditANSI.ReplaceAllString(a.View(), "")
	lines := strings.Split(frame, "\n")
	s := a.frameSeek
	if !s.valid {
		t.Fatal("seek bar not recorded")
	}
	if s.y < 0 || s.y >= len(lines) {
		t.Fatalf("seek row %d out of frame (%d lines)", s.y, len(lines))
	}
	row := []rune(lines[s.y])
	if s.x1 >= len(row) {
		t.Fatalf("seek bar x1=%d past row width %d", s.x1, len(row))
	}
	for x := s.x0; x <= s.x1; x++ {
		if row[x] != '█' && row[x] != '░' {
			t.Fatalf("cell (%d,%d) = %q, want progress bar glyph; row=%q", x, s.y, string(row[x]), string(row))
		}
	}
	for _, x := range []int{s.x0 - 1, s.x1 + 1} {
		if x >= 0 && x < len(row) && (row[x] == '█' || row[x] == '░') {
			t.Fatalf("cell (%d,%d) outside recorded bar is a bar glyph", x, s.y)
		}
	}
}

func TestProgressBarClickFullscreenLegacy(t *testing.T) {
	a := seekClickTestApp(t)
	a.currentView = viewFullscreen
	a.W, a.H = 80, 30
	// Force the legacy path by leaving marquees out of sync with the track.
	a.mqArtist = NewMarquee("a very long artist name that will not fit", marqueeSep)
	a.syncMarquees()
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("fullscreen legacy frame did not record seek bar")
	}
	assertSeekBarOnFrame(t, a)
	// Click the leftmost column -> small positive target near 0.
	cmd := a.handleLeftClick(s.x0, s.y)
	if cmd == nil {
		t.Fatal("legacy bar click returned nil")
	}
	_ = cmd()
	if got := a.player.Position(); got >= 500*time.Millisecond {
		t.Fatalf("leftmost click position = %v, want near 0", got)
	}
}

func TestProgressBarClickMiniPlayer(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 120, 30
	a.rightMode = rightPanelPlayer
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("mini player frame did not record seek bar")
	}
	assertSeekBarOnFrame(t, a)
	// Second column from the left of the bar: (1.5/barW)*dur.
	cmd := a.handleLeftClick(s.x0+1, s.y)
	if cmd == nil {
		t.Fatal("mini player bar click returned nil")
	}
	msg, ok := cmd().(seekDoneMsg)
	if !ok {
		t.Fatalf("got %T, want seekDoneMsg", cmd())
	}
	barW := s.x1 - s.x0 + 1
	want := time.Duration((1.5 / float64(barW)) * float64(2*time.Second))
	if diff := msg.pos - want; diff < -time.Millisecond || diff > time.Millisecond {
		t.Fatalf("pos = %v, want %v", msg.pos, want)
	}
}

func TestProgressBarClickMiniLyrics(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 120, 30
	a.rightMode = rightPanelLyrics
	a.synced = true
	a.lines = []lyrics.Line{{Time: 0, Text: "line one"}, {Time: time.Second, Text: "line two"}}
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("mini lyrics frame did not record seek bar")
	}
	assertSeekBarOnFrame(t, a)
	cmd := a.handleLeftClick(s.x1, s.y)
	if cmd == nil {
		t.Fatal("mini lyrics bar click returned nil")
	}
	msg, ok := cmd().(seekDoneMsg)
	if !ok {
		t.Fatalf("got %T, want seekDoneMsg", cmd())
	}
	if msg.pos >= msg.dur {
		t.Fatalf("rightmost click pos = %v, want < dur %v", msg.pos, msg.dur)
	}
	if msg.pos < msg.dur*85/100 {
		t.Fatalf("rightmost click pos = %v, want near end", msg.pos)
	}
}

func TestProgressBarClickOutsideBarIgnored(t *testing.T) {
	a := seekClickTestApp(t)
	a.currentView = viewFullscreen
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("seek bar not recorded")
	}
	onBar := func(cmd tea.Cmd) bool { return cmd != nil }
	if onBar(a.handleLeftClick(s.x0, s.y-1)) {
		t.Fatal("click above bar returned a command")
	}
	if onBar(a.handleLeftClick(s.x0, s.y+1)) {
		t.Fatal("click below bar returned a command")
	}
	if onBar(a.handleLeftClick(s.x0-1, s.y)) {
		t.Fatal("click left of bar returned a command")
	}
	if onBar(a.handleLeftClick(s.x1+1, s.y)) {
		t.Fatal("click right of bar returned a command")
	}
	if got := a.player.Position(); got != 0 {
		t.Fatalf("position changed after ignored clicks: %v", got)
	}
}

func TestProgressBarClickPreservesPausedState(t *testing.T) {
	a := seekClickTestApp(t)
	a.W, a.H = 120, 30
	a.rightMode = rightPanelPlayer
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("seek bar not recorded")
	}
	a.player.Pause()
	if a.player.State() != audio.StatePaused {
		t.Fatalf("state = %v, want paused", a.player.State())
	}
	cmd := a.handleLeftClick((s.x0+s.x1)/2, s.y)
	if cmd == nil {
		t.Fatal("bar click while paused returned nil")
	}
	_ = cmd()
	if a.player.State() != audio.StatePaused {
		t.Fatalf("state after click-seek = %v, want paused preserved", a.player.State())
	}
}

func TestProgressBarClickUnknownDurationIgnored(t *testing.T) {
	a := seekClickTestApp(t)
	a.currentView = viewFullscreen
	a.W, a.H = 120, 30
	_ = a.View()
	s := a.frameSeek
	if !s.valid {
		t.Fatal("seek bar not recorded")
	}
	// A zero-value player has no stream, so Duration() is 0.
	a.player = &audio.Player{}
	if cmd := a.handleLeftClick(s.x0+1, s.y); cmd != nil {
		t.Fatal("click with zero duration returned a command")
	}
	// A nil player is ignored too.
	a.player = nil
	if cmd := a.handleLeftClick(s.x0+1, s.y); cmd != nil {
		t.Fatal("click with nil player returned a command")
	}
}

func TestProgressBarClickOverlayHidden(t *testing.T) {
	a := seekClickTestApp(t)
	a.currentView = viewFullscreen
	_ = a.View()
	if !a.frameSeek.valid {
		t.Fatal("seek bar not recorded")
	}
	// With an overlay open the frame has no seek bar recorded.
	a.activeOvl = overlayHelp
	_ = a.View()
	if a.frameSeek.valid {
		t.Fatal("overlay frame must not expose a seek bar")
	}
}
