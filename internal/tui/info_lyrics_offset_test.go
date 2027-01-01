package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestInfoOverlayShowsLyricsOffset(t *testing.T) {
	restoreLangIcons(t)
	SetLang(LangEN)
	st, err := store.Open(filepath.Join(t.TempDir(), "lo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	a := infoTimestampsApp(t, tr)
	a.st = st
	msg, ok := a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if !ok || msg.lyricsOffsetMs != 0 {
		t.Fatalf("unset lyrics offset msg = %+v", msg)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "500"); err != nil {
		t.Fatal(err)
	}
	msg, _ = a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if msg.lyricsOffsetMs != 500 {
		t.Fatalf("lyrics offset ms = %d, want 500", msg.lyricsOffsetMs)
	}
	a.infoStatsTrackID = "t1"
	a.infoStatsLyricsOffsetMs = msg.lyricsOffsetMs
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_lyrics_offset")) || !strings.Contains(out, "+0.5s") {
		t.Fatalf("info overlay missing lyrics offset row:\n%s", out)
	}
	a.infoStatsLyricsOffsetMs = 0
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_lyrics_offset")) {
		t.Fatalf("zero lyrics offset rendered a row:\n%s", out)
	}
}
