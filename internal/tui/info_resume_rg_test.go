package tui

import (
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestInfoOverlayReplayGainAndResumeRows(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)
	a, st := overlayInfoApp(t)
	// t1 has ReplayGain and a saved resume position.
	if err := st.UpsertTrack(library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "Alpha", FileFormat: "MP3", ReplayGainDB: -6.5, ReplayAlbumGainDB: -5}, 1); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveResumePosition("t1", 42000); err != nil {
		t.Fatal(err)
	}
	a.tracks[0].ReplayGainDB = -6.5
	a.tracks[0].ReplayAlbumGainDB = -5
	// Load the stats the same way opening the overlay does.
	a.infoStatsTrackID = "t1"
	a.infoOverlayTrackID = "t1"
	a.activeOvl = overlayInfo
	if msg, ok := a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg); ok {
		a.infoStats = msg.stats
		a.infoStatsHistory = msg.history
		a.infoStatsPlaylists = msg.playlists
		a.infoStatsResumeMs = msg.resumeMs
	} else {
		t.Fatal("cmdLoadTrackStats did not return trackStatsLoadedMsg")
	}
	if a.infoStatsResumeMs != 42000 {
		t.Fatalf("loaded resume ms = %d, want 42000", a.infoStatsResumeMs)
	}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "ReplayGain") || !strings.Contains(out, "-6.5 dB / -5 dB") {
		t.Fatalf("info overlay missing ReplayGain row:\n%s", out)
	}
	if !strings.Contains(out, "Resume at") || !strings.Contains(out, "00:42") {
		t.Fatalf("info overlay missing Resume at row:\n%s", out)
	}
	// Track-only gain shows one side.
	if got := overlayReplayGainText(1.25, 0); got != "1.25 dB" {
		t.Fatalf("overlayReplayGainText(1.25, 0) = %q", got)
	}
	if got := overlayReplayGainText(0, 0); got != "" {
		t.Fatalf("overlayReplayGainText(0, 0) = %q", got)
	}
	// t2 has neither → rows omitted.
	a.infoStatsTrackID = "t2"
	a.infoOverlayTrackID = "t2"
	a.infoStatsResumeMs = 0
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if strings.Contains(out, "ReplayGain") || strings.Contains(out, "Resume at") {
		t.Fatalf("info overlay showed rows for untagged track:\n%s", out)
	}
}
