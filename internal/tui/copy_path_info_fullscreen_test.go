package tui

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestCopyPathResolvesInfoOverlayAndFullscreen(t *testing.T) {
	tracks := []library.Track{
		{ID: "t1", Path: "/music/a.flac", Title: "A", Artist: "X", Album: "Y"},
		{ID: "t2", Path: "/music/b.mp3", Title: "B", Artist: "X", Album: "Y"},
	}
	a := testApp(tracks...)
	a.W, a.H = 100, 30

	// Info overlay copies the track it describes (its pinned target).
	a.activeOvl = overlayInfo
	a.infoOverlayTrackID = "t2"
	var buf bytes.Buffer
	a.clipboardOut = &buf
	cmd := a.handleKey(runeMsg("y"))
	if cmd != nil {
		t.Fatalf("y in info overlay returned a command: %T", cmd)
	}
	seq := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("/music/b.mp3")) + "\x07"
	if got := buf.String(); got != seq {
		t.Fatalf("info clipboard = %q, want %q", got, seq)
	}
	if !strings.Contains(a.statusMsg, "/music/b.mp3") {
		t.Fatalf("info status = %q", a.statusMsg)
	}

	// Fullscreen copies the currently playing track.
	a.activeOvl = overlayNone
	a.currentView = viewFullscreen
	a.currentTrack = &a.tracks[0]
	buf.Reset()
	if cmd := a.handleKey(runeMsg("y")); cmd != nil {
		t.Fatalf("y in fullscreen returned a command: %T", cmd)
	}
	seq = "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("/music/a.flac")) + "\x07"
	if got := buf.String(); got != seq {
		t.Fatalf("fullscreen clipboard = %q, want %q", got, seq)
	}
}

func TestCopyPathInfoAndFullscreenResolutionScopes(t *testing.T) {
	a := testApp()
	if got, ok := registry.Resolve([]Scope{scopeOverlayInfo, scopeGlobal}, runeMsg("y"), a); !ok || got != actionCopyPath {
		t.Fatalf("info y resolved to %q (ok=%v), want %s", got, ok, actionCopyPath)
	}
	if got, ok := registry.Resolve([]Scope{scopeFullscreen, scopeGlobal}, runeMsg("y"), a); !ok || got != actionCopyPath {
		t.Fatalf("fullscreen y resolved to %q (ok=%v), want %s", got, ok, actionCopyPath)
	}
	if got, ok := registry.Resolve([]Scope{scopePlaylistList, scopeGlobal}, runeMsg("y"), a); !ok || got != actionPlaylistDuplicate {
		t.Fatalf("playlist list y resolved to %q (ok=%v), want %s", got, ok, actionPlaylistDuplicate)
	}
}

func TestCopyPathInfoOverlayEmptyPathShowsNoTrackMessage(t *testing.T) {
	tracks := []library.Track{{ID: "t1", Path: "", Title: "A"}}
	a := testApp(tracks...)
	a.W, a.H = 100, 30
	a.activeOvl = overlayInfo
	a.infoOverlayTrackID = "t1"
	var buf bytes.Buffer
	a.clipboardOut = &buf
	a.handleKey(runeMsg("y"))
	if buf.Len() != 0 {
		t.Fatalf("empty path wrote clipboard bytes: %q", buf.String())
	}
	if a.statusMsg != T("no_track_to_copy") {
		t.Fatalf("status = %q, want no_track_to_copy", a.statusMsg)
	}
}
