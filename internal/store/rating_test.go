package store

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func seedRatingStore(t *testing.T) *Store {
	t.Helper()
	st := openTestStore(t)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "A", Artist: "X"},
		{ID: "b", Path: "/m/b.mp3", Title: "B", Artist: "X"},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestSetTrackRatingClampsAndReportsChanges(t *testing.T) {
	if NormalizeRating(-3) != 0 || NormalizeRating(9) != MaxTrackRating || NormalizeRating(3) != 3 {
		t.Fatal("NormalizeRating out of range")
	}
	st := seedRatingStore(t)
	changed, err := st.SetTrackRating("a", 4)
	if err != nil || !changed {
		t.Fatalf("SetTrackRating(a,4) = %v, %v", changed, err)
	}
	changed, err = st.SetTrackRating("a", 4)
	if err != nil || changed {
		t.Fatalf("repeat SetTrackRating(a,4) = %v, %v", changed, err)
	}
	if changed, err = st.SetTrackRating("a", 99); err != nil || !changed {
		t.Fatalf("clamp = %v, %v", changed, err)
	}
	if changed, err = st.SetTrackRating("missing", 2); err != nil || changed {
		t.Fatalf("unknown id = %v, %v", changed, err)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]int{}
	for _, tr := range tracks {
		byID[tr.ID] = tr.Rating
	}
	if byID["a"] != 5 || byID["b"] != 0 {
		t.Fatalf("ratings = %v", byID)
	}
}

func TestSetTrackRatingsBulkAndClear(t *testing.T) {
	st := seedRatingStore(t)
	n, err := st.SetTrackRatings([]string{"a", "a", "", "b", "missing"}, 3)
	if err != nil || n != 2 {
		t.Fatalf("bulk = %d, %v", n, err)
	}
	n, err = st.SetTrackRatings([]string{"a", "b"}, 3)
	if err != nil || n != 0 {
		t.Fatalf("repeat bulk = %d, %v", n, err)
	}
	tracks, _ := st.AllTracks()
	for _, tr := range tracks {
		if tr.Rating != 3 {
			t.Fatalf("%s rating = %d, want 3", tr.ID, tr.Rating)
		}
	}
	cleared, err := st.ClearTrackRatings()
	if err != nil || cleared != 2 {
		t.Fatalf("clear = %d, %v", cleared, err)
	}
	cleared, err = st.ClearTrackRatings()
	if err != nil || cleared != 0 {
		t.Fatalf("repeat clear = %d, %v", cleared, err)
	}
}

func TestRescanPreservesRating(t *testing.T) {
	st := seedRatingStore(t)
	if _, err := st.SetTrackRating("a", 5); err != nil {
		t.Fatal(err)
	}
	// A changed mtime re-upserts the row with fresh tags.
	if err := st.UpsertTrack(library.Track{ID: "a", Path: "/m/a.mp3", Title: "A2", Artist: "Y"}, 99); err != nil {
		t.Fatal(err)
	}
	tracks, _ := st.AllTracks()
	found := false
	for _, tr := range tracks {
		if tr.ID == "a" {
			found = true
			if tr.Title != "A2" || tr.Rating != 5 {
				t.Fatalf("after rescan: title=%q rating=%d, want A2 / 5", tr.Title, tr.Rating)
			}
		}
	}
	if !found {
		t.Fatal("track a missing after rescan")
	}
}

func TestRatingCarriedByJoinQueries(t *testing.T) {
	st := seedRatingStore(t)
	if _, err := st.SetTrackRating("a", 4); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlay("a"); err != nil {
		t.Fatal(err)
	}
	pl, err := st.CreatePlaylist("Road")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTrackToPlaylist(pl.ID, "a", 0); err != nil {
		t.Fatal(err)
	}
	pt, err := st.GetPlaylistTracks(pl.ID)
	if err != nil || len(pt) != 1 || pt[0].Rating != 4 {
		t.Fatalf("playlist tracks = %+v, %v", pt, err)
	}
	recent, err := st.RecentTrackEntries(0)
	if err != nil || len(recent) != 1 || recent[0].Track.Rating != 4 {
		t.Fatalf("recent = %+v, %v", recent, err)
	}
	top, err := st.TopPlayedTracks(0)
	if err != nil || len(top) != 1 || top[0].Track.Rating != 4 {
		t.Fatalf("top = %+v, %v", top, err)
	}
}
