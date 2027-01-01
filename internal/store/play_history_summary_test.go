package store

import (
	"testing"
	"time"
)

func TestTrackPlaySummaryPerTrackAndLimit(t *testing.T) {
	st := openHistoryStore(t)
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for i := 0; i < 7; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.RecordPlayAt("b", base.Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	sum, err := st.TrackPlaySummary("a", 5)
	if err != nil {
		t.Fatal(err)
	}
	if !sum.First.Equal(base) {
		t.Fatalf("first = %v, want %v", sum.First, base)
	}
	if len(sum.Recent) != 5 {
		t.Fatalf("recent len = %d, want 5", len(sum.Recent))
	}
	for i, ts := range sum.Recent {
		want := base.Add(time.Duration(6-i) * time.Minute)
		if !ts.Equal(want) {
			t.Fatalf("recent[%d] = %v, want %v", i, ts, want)
		}
	}
	// Non-positive limit falls back to the default.
	def, err := st.TrackPlaySummary("a", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Recent) != DefaultPlayHistoryRecent || !def.First.Equal(base) {
		t.Fatalf("default summary = %+v", def)
	}
	// Other tracks are unaffected.
	other, err := st.TrackPlaySummary("b", 5)
	if err != nil {
		t.Fatal(err)
	}
	if !other.First.Equal(base.Add(24*time.Hour)) || len(other.Recent) != 1 {
		t.Fatalf("other summary = %+v", other)
	}
}

func TestTrackPlaySummaryEmptyAndCleared(t *testing.T) {
	st := openHistoryStore(t)
	if err := st.RecordPlayAt("a", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "missing"} {
		sum, err := st.TrackPlaySummary(id, 5)
		if err != nil || !sum.First.IsZero() || len(sum.Recent) != 0 {
			t.Fatalf("summary(%q) = %+v, %v", id, sum, err)
		}
		recent, err := st.TrackPlayHistory(id, 5)
		if err != nil || len(recent) != 0 {
			t.Fatalf("history(%q) = %v, %v", id, recent, err)
		}
	}
	// A zero-time log row is ignored.
	if err := st.RecordPlayAt("a", time.Time{}); err != nil {
		t.Fatal(err)
	}
	// Removing the track's log rows empties the summary.
	if _, err := st.RemovePlayLogTrack("a"); err != nil {
		t.Fatal(err)
	}
	sum, err := st.TrackPlaySummary("a", 5)
	if err != nil || !sum.First.IsZero() || len(sum.Recent) != 0 {
		t.Fatalf("after remove summary = %+v, %v", sum, err)
	}
	// Restoring then clearing the whole log also empties it.
	if err := st.RecordPlayAt("a", time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if _, err := st.ClearPlayLog(); err != nil {
		t.Fatal(err)
	}
	sum, err = st.TrackPlaySummary("a", 5)
	if err != nil || !sum.First.IsZero() || len(sum.Recent) != 0 {
		t.Fatalf("after clear summary = %+v, %v", sum, err)
	}
}
