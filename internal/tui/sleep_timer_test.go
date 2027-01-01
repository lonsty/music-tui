package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
)

func sleepTestApp() *App {
	a := testApp(
		library.Track{ID: "t1", Title: "Song One", Artist: "Artist", Path: "/m/1.mp3", FileFormat: "MP3", Duration: time.Minute},
		library.Track{ID: "t2", Title: "Song Two", Artist: "Artist", Path: "/m/2.mp3", FileFormat: "MP3", Duration: time.Minute},
	)
	a.W, a.H = 120, 30
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.mqTitle = NewMarquee("", marqueeSep)
	a.mqMeta = NewMarquee("", marqueeSep)
	a.mqArtist = NewMarquee("", marqueeSep)
	a.mqAlbum = NewMarquee("", marqueeSep)
	a.mqPlRow = NewMarquee("", marqueeSep)
	return a
}

func TestSleepTimerCyclesPresets(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangEN)
	a := sleepTestApp()

	wantDur := []time.Duration{15 * time.Minute, 30 * time.Minute, 60 * time.Minute, 90 * time.Minute, 0}
	for i, want := range wantDur {
		cmd := a.handleKey(runeMsg("t"))
		if cmd != nil {
			t.Fatalf("press %d: unexpected cmd", i)
		}
		if want == 0 {
			// One more press cycles off → end of track → off.
			if !a.sleepEnd.IsZero() || a.sleepPresetIdx != sleepPresetEndOfTrack || !a.sleepTimerActive() {
				t.Fatalf("press %d: want end-of-track preset, idx=%d active=%v", i, a.sleepPresetIdx, a.sleepTimerActive())
			}
			if a.statusMsg != T("sleep_timer_end_of_track_set") {
				t.Errorf("press %d: status = %q, want end-of-track notice", i, a.statusMsg)
			}
			a.handleKey(runeMsg("t"))
			if !a.sleepEnd.IsZero() || a.sleepTimerActive() || a.sleepPresetIdx != 0 {
				t.Fatalf("press %d+1: timer should be off", i)
			}
			if a.statusMsg != T("sleep_timer_off") {
				t.Errorf("press %d+1: status = %q, want off notice", i, a.statusMsg)
			}
			continue
		}
		if !a.sleepTimerActive() {
			t.Fatalf("press %d: timer not armed", i)
		}
		if got := time.Until(a.sleepEnd); got > want+2*time.Second || got < want-5*time.Second {
			t.Errorf("press %d: remaining = %v, want ~%v", i, got, want)
		}
		wantMsg := "Sleep timer: " + formatSleepRemaining(want)
		if a.statusMsg != wantMsg {
			t.Errorf("press %d: status = %q, want %q", i, a.statusMsg, wantMsg)
		}
		if a.statusMsgExpiry.IsZero() {
			t.Errorf("press %d: status expiry not set", i)
		}
	}
}

func TestSleepTimerCancel(t *testing.T) {
	a := sleepTestApp()
	a.handleKey(runeMsg("t"))
	if !a.sleepTimerActive() {
		t.Fatal("setup: timer not armed")
	}
	a.handleKey(runeMsg("T"))
	if a.sleepTimerActive() || a.sleepEnd.IsZero() == false || a.sleepPresetIdx != 0 {
		t.Fatalf("timer not cleared: active=%v idx=%d", a.sleepTimerActive(), a.sleepPresetIdx)
	}
	if a.statusMsg != T("sleep_timer_cancelled") {
		t.Errorf("status = %q, want cancelled notice", a.statusMsg)
	}
	// Cancelling with no timer armed is harmless and still confirms.
	a.handleKey(runeMsg("T"))
	if a.sleepTimerActive() {
		t.Fatal("cancel re-armed timer")
	}
}

func TestSleepTimerExpiryPausesPlayback(t *testing.T) {
	a := sleepTestApp()
	a.player = &audio.Player{}
	// A zero-value Player is in StateStopped, so simulate an armed timer that
	// has already elapsed: checkSleepTimer clears it and shows the notice.
	a.sleepPresetIdx = 1
	a.sleepEnd = time.Now().Add(-time.Second)
	before := a.statusMsg
	a.Update(tickMsg(time.Now()))
	if a.sleepTimerActive() {
		t.Fatal("expired timer not cleared")
	}
	if a.sleepPresetIdx != 0 {
		t.Errorf("preset idx = %d after expiry, want 0", a.sleepPresetIdx)
	}
	if a.statusMsg != T("sleep_timer_done") {
		t.Errorf("status = %q (was %q), want done notice", a.statusMsg, before)
	}
}

func TestSleepTimerNotYetExpiredStaysArmed(t *testing.T) {
	a := sleepTestApp()
	a.sleepPresetIdx = 2
	a.sleepEnd = time.Now().Add(10 * time.Minute)
	a.Update(tickMsg(time.Now()))
	if !a.sleepTimerActive() {
		t.Fatal("unexpired timer was cleared")
	}
}

func TestSleepTimerSurvivesTrackChangeClearedOnStop(t *testing.T) {
	a := sleepTestApp()
	a.handleKey(runeMsg("t"))
	if !a.sleepTimerActive() {
		t.Fatal("setup: timer not armed")
	}
	// A play result (track change) must keep the timer.
	a.Update(playResultMsg{track: &a.tracks[1]})
	if !a.sleepTimerActive() {
		t.Fatal("track change cleared the sleep timer")
	}
	// Sequential end clears the timer.
	a.Update(playbackEndedMsg{})
	if a.sleepTimerActive() {
		t.Fatal("playbackEndedMsg did not clear the sleep timer")
	}
	// media_stop clears the timer too.
	a.handleKey(runeMsg("t"))
	a.handleKey(tea.KeyMsg{Type: tea.KeyF8})
	if a.sleepTimerActive() {
		t.Fatal("media stop did not clear the sleep timer")
	}
}

func TestFormatSleepRemaining(t *testing.T) {
	cases := map[time.Duration]string{
		-time.Minute:                    "0m",
		0:                               "0m",
		time.Second:                     "1m",
		time.Minute:                     "1m",
		time.Minute + 1:                 "2m",
		15 * time.Minute:                "15m",
		14*time.Minute + 59*time.Second: "15m",
		60 * time.Minute:                "60m",
		59*time.Minute + 1*time.Second:  "60m",
	}
	for d, want := range cases {
		if got := formatSleepRemaining(d); got != want {
			t.Errorf("formatSleepRemaining(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestSleepTimerChipRenderingAndWidth(t *testing.T) {
	oldProf := lipgloss.ColorProfile()
	oldLang := ActiveLang()
	t.Cleanup(func() {
		lipgloss.SetColorProfile(oldProf)
		SetLang(oldLang)
	})
	SetLang(LangEN)
	a := sleepTestApp()
	a.framePlayback.state = audio.StatePlaying
	a.offset = time.Second
	a.synced = true
	a.lines = []lyrics.Line{{Time: time.Second, Text: "one"}}
	a.currentTrack = &a.tracks[0]
	if got := a.sleepTimerChip(time.Now()); got != "" {
		t.Fatalf("inactive timer chip = %q, want empty", got)
	}
	a.handleKey(runeMsg("t"))
	for _, prof := range []termenv.Profile{termenv.TrueColor, termenv.ANSI256, termenv.ANSI, termenv.Ascii} {
		lipgloss.SetColorProfile(prof)
		bar := a.renderStatusBar()
		plain := auditANSI.ReplaceAllString(bar, "")
		if !strings.Contains(plain, "Sleep 15m") {
			t.Errorf("%s: status bar missing sleep chip: %q", prof.Name(), plain)
		}
		if got, want := bar, a.renderStatusBarQuantized(a.playbackDisplayState()); got != want {
			t.Errorf("%s: direct/quantized mismatch:\n got %q\nwant %q", prof.Name(), got, want)
		}
		if prof == termenv.Ascii && strings.Contains(bar, "\x1b[") {
			t.Errorf("Ascii status bar contains SGR: %q", bar)
		}
	}
	// The chip must never overflow the terminal width on narrow screens, in
	// both the direct and quantized status-bar paths.
	for _, w := range []int{20, 30, 40, 60, 80} {
		a.W = w
		bar := a.renderStatusBar()
		if got := strWidth(bar); got > w {
			t.Errorf("W=%d status bar width %d: %q", w, got, auditANSI.ReplaceAllString(bar, ""))
		}
		lipgloss.SetColorProfile(termenv.ANSI256)
		qbar := a.renderStatusBar()
		if got, want := qbar, a.renderStatusBarQuantized(a.playbackDisplayState()); got != want {
			t.Errorf("W=%d ANSI256 direct/quantized mismatch", w)
		}
		if got := strWidth(qbar); got > w {
			t.Errorf("W=%d quantized status bar width %d", w, got)
		}
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	// On a very narrow terminal the sleep chip is dropped rather than
	// overflowing; neither the chip nor the offset badge may remain when the
	// fixed prefix alone exceeds the width.
	a.W = 16
	a.statusMsg = strings.Repeat("status ", 5)
	bar := a.renderStatusBar()
	plain := auditANSI.ReplaceAllString(bar, "")
	if strWidth(bar) > a.W {
		t.Errorf("W=16 status bar width %d: %q", strWidth(bar), plain)
	}
	if strings.Contains(plain, "Sleep") {
		t.Errorf("W=16 retained the sleep chip: %q", plain)
	}
	a.W = 120
	a.statusMsg = ""
	lipgloss.SetColorProfile(termenv.Ascii)
	a.handleKey(runeMsg("T"))
	plain = auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if strings.Contains(plain, "Sleep 1") {
		t.Fatalf("cancelled timer still shows chip: %q", plain)
	}
}

func TestSleepTimerChineseChip(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	a := sleepTestApp()
	a.handleKey(runeMsg("t"))
	plain := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(plain, "睡眠 15m") {
		t.Fatalf("Chinese status bar missing sleep chip: %q", plain)
	}
}

func TestSleepTimerKeysPassThroughInput(t *testing.T) {
	a := sleepTestApp()
	// Open the local search input and type t / T: the characters go into the
	// input and never arm or cancel the timer.
	a.handleKey(runeMsg("/"))
	if a.activeOvl != overlaySearch {
		t.Fatalf("activeOvl = %v, want search overlay", a.activeOvl)
	}
	a.handleKey(runeMsg("t"))
	a.handleKey(runeMsg("T"))
	if got := a.searchInput.Value(); got != "tT" {
		t.Errorf("search input = %q, want %q", got, "tT")
	}
	if a.sleepTimerActive() {
		t.Fatal("typing in search input armed the sleep timer")
	}
	// Name input in the playlist tab is also modal.
	b := sleepTestApp()
	b.nameInput = textinput.New()
	b.activeTab = tabPlaylist
	b.depth = playlistDepthList
	b.handleKey(runeMsg("N"))
	if b.inputMode != playlistInputCreate {
		t.Fatalf("name input mode = %v, want create", b.inputMode)
	}
	b.handleKey(runeMsg("t"))
	b.handleKey(runeMsg("T"))
	if got := b.nameInput.Value(); got != "tT" {
		t.Errorf("name input = %q, want %q", got, "tT")
	}
	if b.sleepTimerActive() {
		t.Fatal("typing in playlist name input armed the sleep timer")
	}
}

func TestSleepTimerEndOfTrackStopsWithoutAdvancing(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangEN)
	a := sleepTestApp()
	a.player = &audio.Player{}
	// Arm end of track directly.
	a.sleepPresetIdx = sleepPresetEndOfTrack
	if !a.sleepTimerActive() || !a.sleepEndOfTrackArmed() {
		t.Fatal("end-of-track preset not active")
	}
	if got := a.sleepTimerChip(time.Now()); got != " Sleep: End of track " {
		t.Fatalf("chip = %q", got)
	}
	_, cmd := a.Update(trackDoneMsg{})
	if cmd != nil {
		t.Fatal("trackDoneMsg advanced despite end-of-track sleep timer")
	}
	if a.sleepTimerActive() || a.sleepPresetIdx != 0 {
		t.Fatalf("timer not cleared: active=%v idx=%d", a.sleepTimerActive(), a.sleepPresetIdx)
	}
	if a.statusMsg != T("sleep_timer_done") {
		t.Fatalf("status = %q, want done", a.statusMsg)
	}
	// After the timer is cleared, track completion advances normally.
	a.currentTrack = &a.tracks[0]
	_, cmd = a.Update(trackDoneMsg{})
	if a.sleepEndOfTrackArmed() {
		t.Fatal("timer re-armed after completion")
	}
	_ = cmd
}

func TestSleepTimerCancelEndOfTrack(t *testing.T) {
	a := sleepTestApp()
	for i := 0; i < sleepPresetEndOfTrack; i++ {
		a.handleKey(runeMsg("t"))
	}
	if !a.sleepEndOfTrackArmed() {
		t.Fatal("setup: end-of-track not armed")
	}
	a.handleKey(runeMsg("T"))
	if a.sleepTimerActive() || a.sleepPresetIdx != 0 {
		t.Fatal("cancel did not clear end-of-track preset")
	}
	if a.statusMsg != T("sleep_timer_cancelled") {
		t.Fatalf("status = %q", a.statusMsg)
	}
}

func TestSleepTimerEndOfTrackChineseChip(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangZH)
	a := sleepTestApp()
	for i := 0; i < sleepPresetEndOfTrack; i++ {
		a.handleKey(runeMsg("t"))
	}
	plain := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(plain, "播完当前曲目") {
		t.Fatalf("Chinese status bar missing end-of-track chip: %q", plain)
	}
}
