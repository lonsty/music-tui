package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

func historyApp() *App {
	a := testApp(
		library.Track{ID: "a", Title: "A", Path: "/m/a.mp3"},
		library.Track{ID: "b", Title: "B", Path: "/m/b.mp3"},
		library.Track{ID: "c", Title: "C", Path: "/m/c.mp3"},
	)
	a.activeTab = tabLocal
	a.player = &audio.Player{}
	return a
}

func TestPlayHistoryStackPushPopAndCap(t *testing.T) {
	a := historyApp()
	a.pushPlayHistory("")
	if len(a.playHistory) != 0 {
		t.Fatal("empty ID pushed")
	}
	a.pushPlayHistory("a")
	a.pushPlayHistory("a")
	if len(a.playHistory) != 1 {
		t.Fatalf("duplicate consecutive ID pushed: %v", a.playHistory)
	}
	a.pushPlayHistory("b")
	if got := a.popPlayHistory(); got != "b" {
		t.Fatalf("pop = %q, want b", got)
	}
	if got := a.popPlayHistory(); got != "a" {
		t.Fatalf("pop = %q, want a", got)
	}
	if got := a.popPlayHistory(); got != "" {
		t.Fatalf("empty pop = %q", got)
	}
	// Unknown IDs are dropped while popping.
	a.pushPlayHistory("ghost")
	a.pushPlayHistory("c")
	if got := a.popPlayHistory(); got != "c" {
		t.Fatalf("pop past ghost = %q, want c", got)
	}
	// The older ghost entry is dropped when the next pop reaches it.
	if got := a.popPlayHistory(); got != "" || len(a.playHistory) != 0 {
		t.Fatalf("pop over ghost = %q history=%v", got, a.playHistory)
	}
	// Cap keeps the newest entries.
	a.playHistory = nil
	for i := 0; i < playHistoryLimit+10; i++ {
		a.pushPlayHistory(itoa(i))
	}
	if len(a.playHistory) != playHistoryLimit {
		t.Fatalf("len = %d, want %d", len(a.playHistory), playHistoryLimit)
	}
	if a.playHistory[len(a.playHistory)-1] != itoa(playHistoryLimit+9) {
		t.Fatalf("newest = %q", a.playHistory[len(a.playHistory)-1])
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

func TestTrackChangePushesPreviousToHistory(t *testing.T) {
	a := historyApp()
	// Simulate the Update playResultMsg path by driving the reduce step.
	a.currentTrack = &a.tracks[0]
	a2, _ := a.Update(playResultMsg{track: &a.tracks[1], trackID: "b"})
	app := a2.(*App)
	if app.currentTrack == nil || app.currentTrack.ID != "b" {
		t.Fatalf("current = %+v, want b", app.currentTrack)
	}
	if len(app.playHistory) != 1 || app.playHistory[0] != "a" {
		t.Fatalf("history = %v, want [a]", app.playHistory)
	}
	// Re-playing the same track does not push.
	a3, _ := app.Update(playResultMsg{track: &app.tracks[1], trackID: "b"})
	app = a3.(*App)
	if len(app.playHistory) != 1 {
		t.Fatalf("same-track replay pushed: %v", app.playHistory)
	}
}

func TestPrevRestartsCurrentTrackAfterThreshold(t *testing.T) {
	wav := writePCMTestWAV(t, 44100*10, 44100)
	a := historyApp()
	a.tracks[0].Path = wav
	a.tracks[1].Path = wav
	p := loadedTestPlayer(t, wav)
	a.player = p
	a.currentTrack = &a.tracks[1]
	a.pushPlayHistory("a")
	_ = p.Seek(4 * time.Second)
	cmd := a.cmdPlayPrev()
	if cmd == nil {
		t.Fatal("prev returned nil")
	}
	_ = cmd()
	if got := p.Position(); got != 0 {
		t.Fatalf("position after prev restart = %v, want 0", got)
	}
	if a.statusMsg != T("restart_status") {
		t.Fatalf("status = %q", a.statusMsg)
	}
	if len(a.playHistory) != 1 {
		t.Fatalf("restart consumed history: %v", a.playHistory)
	}
}

func TestPrevPopsHistoryWhenEarly(t *testing.T) {
	wav := writePCMTestWAV(t, 44100*10, 44100)
	a := historyApp()
	a.tracks[0].Path = wav
	a.tracks[1].Path = wav
	a.player = loadedTestPlayer(t, wav)
	a.currentTrack = &a.tracks[1]
	a.pushPlayHistory("a")
	// At position 0 (< 3s) prev pops the stack and plays a.
	msg, ok := a.cmdPlayPrev()().(playResultMsg)
	if !ok || msg.trackID != "a" || msg.err != nil {
		t.Fatalf("prev = %+v, want track a", msg)
	}
	if len(a.playHistory) != 0 {
		t.Fatalf("history not popped: %v", a.playHistory)
	}
}

func TestPrevFallsBackToLinearWhenHistoryEmpty(t *testing.T) {
	a := historyApp()
	a.currentTrack = &a.tracks[0]
	msg, ok := a.cmdPlayPrev()().(playResultMsg)
	if !ok || msg.trackID != "c" {
		t.Fatalf("fallback prev = %+v, want c", msg)
	}
}
