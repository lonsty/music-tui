package tui

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestWeightedPickExcludesCurrentAndRespectsWeights(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"},
		library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"},
		library.Track{ID: "c", Path: "/m/c.mp3", Title: "C"},
	)
	a.playMode = playModeWeighted
	a.playCounts = map[string]library.PlaySortStats{"a": {Plays: 100}}
	// Current track is a: with only b and c eligible, a is never picked.
	a.currentTrack = &library.Track{ID: "a"}
	for i := 0; i < 50; i++ {
		pos, ended, ok := a.nextTrackPos()
		if !ok || ended {
			t.Fatalf("nextTrackPos ok=%v ended=%v", ok, ended)
		}
		if id := a.filteredTrack(pos).ID; id == "a" {
			t.Fatalf("picked the current track a")
		}
	}
	// With a outside the visible list (no current-track exclusion), a's
	// weight (101) dominates b and c (1 each).
	a.currentTrack = &library.Track{ID: "outside"}
	picksA := 0
	for i := 0; i < 400; i++ {
		pos, _, ok := a.nextTrackPos()
		if !ok {
			t.Fatal("nextTrackPos not ok")
		}
		if a.filteredTrack(pos).ID == "a" {
			picksA++
		}
	}
	if picksA < 300 {
		t.Fatalf("heavy track picked %d/400 times, want domination", picksA)
	}
}

func TestWeightedPickFavouriteBoost(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"},
		library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"},
	)
	a.playMode = playModeWeighted
	a.favoriteSet = map[string]struct{}{"a": {}}
	a.favoriteSetReady = true
	// Deterministic draw: total weight 1+3 + 1 = 5; r < 4 → a, r == 4 → b.
	old := weightedRandIntn
	t.Cleanup(func() { weightedRandIntn = old })
	weightedRandIntn = func(n int) int {
		if n != 5 {
			t.Fatalf("total weight = %d, want 5", n)
		}
		return 4
	}
	if pos := a.weightedNextPos(""); a.filteredTrack(pos).ID != "b" {
		t.Fatalf("r=4 picked %s, want b", a.filteredTrack(pos).ID)
	}
	weightedRandIntn = func(n int) int { return 3 }
	if pos := a.weightedNextPos(""); a.filteredTrack(pos).ID != "a" {
		t.Fatalf("r=3 picked %s, want a", a.filteredTrack(pos).ID)
	}
	// Single visible track: the current track is still returned when it is
	// the only candidate.
	a.filteredIdxs = a.filteredIdxs[:1]
	weightedRandIntn = func(n int) int { return 0 }
	if pos := a.weightedNextPos("a"); pos != 0 || a.filteredTrack(pos).ID != "a" {
		t.Fatalf("single candidate picked pos=%d", pos)
	}
}

func TestWeightedPickWithoutStats(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"},
		library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"},
	)
	a.playMode = playModeWeighted
	// No play counts and favourites not loaded: uniform weights of 1.
	if got := a.trackWeight("a"); got != 1 {
		t.Fatalf("weight without stats = %d, want 1", got)
	}
	// Empty visible list yields -1 from the picker.
	a.filteredIdxs = nil
	if pos := a.weightedNextPos(""); pos != -1 {
		t.Fatalf("empty pick = %d, want -1", pos)
	}
	_, _, ok := a.nextTrackPos()
	if ok {
		t.Fatal("nextTrackPos ok on empty list")
	}
}

func TestWeightedModeLoadsCountsAndPersists(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/w.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := st.RecordPlayAt("t1", time.Unix(9000+int64(i), 0)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tr)
	a.st = st
	a.playMode = playModeRandom
	cmd := a.cmdNextPlayMode()
	if cmd == nil {
		t.Fatal("cmdNextPlayMode returned nil")
	}
	msg := cmd().(playModeChangedMsg)
	if msg.mode != playModeWeighted {
		t.Fatalf("next mode = %v, want weighted", msg.mode)
	}
	_, next := a.Update(msg)
	if a.playMode != playModeWeighted || a.statusMsg != "Weighted shuffle" {
		t.Fatalf("mode=%v status=%q", a.playMode, a.statusMsg)
	}
	if next == nil {
		t.Fatal("switching to weighted did not request play counts")
	}
	a.Update(next())
	if a.playCounts["t1"].Plays != 3 {
		t.Fatalf("playCounts = %+v, want t1=3", a.playCounts)
	}
	if got := a.trackWeight("t1"); got != 4 {
		t.Fatalf("weight = %d, want 4 (1 + 3 plays)", got)
	}
	// The persisted session value round-trips through clampPlayMode.
	a2 := NewApp(nil, nil, "", nil, &SessionState{PlayMode: int(playModeWeighted)})
	if a2.playMode != playModeWeighted {
		t.Fatalf("restored mode = %v, want weighted", a2.playMode)
	}
	if clampPlayMode(playModeCount) != playModeSequential || clampPlayMode(playModeWeighted) != playModeWeighted {
		t.Fatal("clampPlayMode range wrong")
	}
}

func TestWeightedAdvanceAfterFailureSkipsTried(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "A"},
		library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"},
		library.Track{ID: "c", Path: "/m/c.mp3", Title: "C"},
	)
	a.playMode = playModeWeighted
	a.playFailTried = map[string]bool{"a": true}
	old := weightedRandIntn
	t.Cleanup(func() { weightedRandIntn = old })
	// Always draw the first eligible weight bucket (a at position 0 is
	// excluded as failedID, so the first bucket is b).
	weightedRandIntn = func(n int) int { return 0 }
	cmd, ok := a.nextUntriedCandidate("a")
	if !ok || cmd == nil {
		t.Fatalf("candidate ok=%v cmd=%v", ok, cmd)
	}
	// With every track tried except one, it is still returned.
	a.playFailTried["b"] = true
	cmd, ok = a.nextUntriedCandidate("a")
	if !ok || cmd == nil {
		t.Fatalf("last untried candidate ok=%v", ok)
	}
	// All tried: no candidate remains.
	a.playFailTried["c"] = true
	if _, ok := a.nextUntriedCandidate("a"); ok {
		t.Fatal("candidate returned with every track tried")
	}
}

func TestWeightedPickRatingBoost(t *testing.T) {
	a := testApp(
		library.Track{ID: "a", Path: "/m/a.mp3", Title: "A", Rating: 5},
		library.Track{ID: "b", Path: "/m/b.mp3", Title: "B"},
	)
	a.playMode = playModeWeighted
	// a: 1 + 2*5 = 11, b: 1 → total 12. r < 11 picks a, r == 11 picks b.
	if got := a.trackWeight("a"); got != 11 {
		t.Fatalf("weight of 5-star track = %d, want 11", got)
	}
	if got := a.trackWeight("b"); got != 1 {
		t.Fatalf("weight of unrated track = %d, want 1", got)
	}
	old := weightedRandIntn
	t.Cleanup(func() { weightedRandIntn = old })
	weightedRandIntn = func(n int) int {
		if n != 12 {
			t.Fatalf("total weight = %d, want 12", n)
		}
		return 11
	}
	if pos := a.weightedNextPos(""); a.filteredTrack(pos).ID != "b" {
		t.Fatalf("r=11 picked %s, want b", a.filteredTrack(pos).ID)
	}
	weightedRandIntn = func(n int) int { return 10 }
	if pos := a.weightedNextPos(""); a.filteredTrack(pos).ID != "a" {
		t.Fatalf("r=10 picked %s, want a", a.filteredTrack(pos).ID)
	}
	// Rating changes take effect immediately for the next draw.
	a.tracks[0].Rating = 0
	if got := a.trackWeight("a"); got != 1 {
		t.Fatalf("weight after clearing rating = %d, want 1", got)
	}
	// Out-of-range ratings are clamped to 0..5.
	a.tracks[0].Rating = 9
	if got := a.trackWeight("a"); got != 11 {
		t.Fatalf("weight with rating 9 = %d, want 11 (clamped)", got)
	}
}
