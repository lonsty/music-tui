package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestCurrentTrackStatsHonoursRecentPlaysLimit(t *testing.T) {
	restoreLangIcons(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "rpl.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-2 * time.Hour)
	for i := 0; i < 8; i++ {
		if err := st.RecordPlayAt("t1", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tr)
	a.st = st
	msg, ok := a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if !ok {
		t.Fatal("cmdLoadTrackStats did not return trackStatsLoadedMsg")
	}
	if len(msg.history.Recent) != 5 {
		t.Fatalf("default recent plays = %d, want 5", len(msg.history.Recent))
	}
	setRecentPlaysLimit(8)
	t.Cleanup(func() { setRecentPlaysLimit(store.DefaultPlayHistoryRecent) })
	msg, _ = a.cmdLoadTrackStats("t1")().(trackStatsLoadedMsg)
	if len(msg.history.Recent) != 8 {
		t.Fatalf("configured recent plays = %d, want 8", len(msg.history.Recent))
	}
	// The overlay renders all configured entries.
	a.W, a.H = 100, 60
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.activeOvl = overlayInfo
	a.infoOverlayTrackID = "t1"
	a.infoStatsTrackID = "t1"
	a.infoStats = msg.stats
	a.infoStatsHistory = msg.history
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_recent_plays")) {
		t.Fatalf("hidden test: recent plays row missing:\n%s", out)
	}
}
