package store

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestResumePositionCRUD(t *testing.T) {
	st := openTestStore(t)
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha", Artist: "A", Duration: 200e9},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "B", Duration: 100e9},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok, err := st.ResumePosition("a"); err != nil || ok {
		t.Fatalf("initial = ok=%v err=%v", ok, err)
	}
	if err := st.SaveResumePosition("a", 42000); err != nil {
		t.Fatal(err)
	}
	ms, ok, err := st.ResumePosition("a")
	if err != nil || !ok || ms != 42000 {
		t.Fatalf("saved = %d ok=%v err=%v", ms, ok, err)
	}
	// Overwrite replaces the position.
	if err := st.SaveResumePosition("a", 60000); err != nil {
		t.Fatal(err)
	}
	ms, _, _ = st.ResumePosition("a")
	if ms != 60000 {
		t.Fatalf("overwritten = %d, want 60000", ms)
	}
	// Zero clears.
	if err := st.SaveResumePosition("a", 0); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := st.ResumePosition("a"); ok {
		t.Fatal("zero save did not clear row")
	}
	if err := st.SaveResumePosition("", 1000); err != nil {
		t.Fatalf("empty ID = %v", err)
	}
	if n, _ := st.CountResumePositions(); n != 0 {
		t.Fatalf("count after clear = %d, want 0", n)
	}
	_ = st.SaveResumePosition("a", 31000)
	_ = st.SaveResumePosition("b", 12000)
	entries, err := st.ListResumePositions()
	if err != nil || len(entries) != 2 {
		t.Fatalf("list = %+v err=%v", entries, err)
	}
	if entries[0].TrackID != "a" || entries[0].Path != "/m/a.mp3" || entries[0].Title != "Alpha" ||
		entries[0].PositionMs != 31000 || entries[0].DurationMs != 200000 {
		t.Fatalf("first = %+v", entries[0])
	}
	if entries[1].TrackID != "b" {
		t.Fatalf("second = %+v", entries[1])
	}
	n, err := st.CountResumePositions()
	if err != nil || n != 2 {
		t.Fatalf("count = %d err=%v", n, err)
	}
	cleared, err := st.ClearAllResumePositions()
	if err != nil || cleared != 2 {
		t.Fatalf("clear all = %d err=%v", cleared, err)
	}
	if entries, _ := st.ListResumePositions(); len(entries) != 0 {
		t.Fatalf("list after clear = %+v", entries)
	}
	if err := st.ClearResumePosition("missing"); err != nil {
		t.Fatalf("clear missing = %v", err)
	}
}

func TestResumePositionsListExcludesDeletedTracksAndPruneRemovesOrphans(t *testing.T) {
	st := openTestStore(t)
	if err := st.UpsertTrack(library.Track{ID: "live", Path: "/m/live.mp3", Title: "Live", Duration: 50e9}, 1); err != nil {
		t.Fatal(err)
	}
	_ = st.SaveResumePosition("live", 9000)
	_ = st.SaveResumePosition("ghost", 5000)
	entries, err := st.ListResumePositions()
	if err != nil || len(entries) != 1 || entries[0].TrackID != "live" {
		t.Fatalf("list = %+v err=%v, want only live", entries, err)
	}
	rep, err := st.OrphanCounts()
	if err != nil || rep.ResumePositions != 1 {
		t.Fatalf("orphan resume = %+v err=%v", rep, err)
	}
	if _, err := st.PruneOrphans(); err != nil {
		t.Fatal(err)
	}
	if n, _ := st.CountResumePositions(); n != 1 {
		t.Fatalf("count after prune = %d, want 1", n)
	}
	if _, ok, _ := st.ResumePosition("live"); !ok {
		t.Fatal("prune removed live position")
	}
}
