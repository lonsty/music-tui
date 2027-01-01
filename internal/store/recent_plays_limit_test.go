package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRecentPlaysLimitDefaultClampAndParse(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "rpl.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if got := st.RecentPlaysLimit(); got != DefaultPlayHistoryRecent {
		t.Fatalf("default = %d, want %d", got, DefaultPlayHistoryRecent)
	}
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"10", 10},
		{"1", 1},
		{"20", 20},
		{"99", MaxRecentPlaysLimit},
		{"0", DefaultPlayHistoryRecent},
		{"-3", DefaultPlayHistoryRecent},
		{"abc", DefaultPlayHistoryRecent},
		{" 7 ", 7},
	} {
		if err := st.SetSetting(KeyRecentPlaysLimit, tc.raw); err != nil {
			t.Fatal(err)
		}
		if got := st.RecentPlaysLimit(); got != tc.want {
			t.Errorf("RecentPlaysLimit(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestRecentPlaysLimitControlsSummaryLength(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "rpl2.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 8; i++ {
		if err := st.RecordPlayAt("tid", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	sum, err := st.TrackPlaySummary("tid", st.RecentPlaysLimit())
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Recent) != 5 {
		t.Fatalf("default recent = %d, want 5", len(sum.Recent))
	}
	if err := st.SetSetting(KeyRecentPlaysLimit, "7"); err != nil {
		t.Fatal(err)
	}
	sum, err = st.TrackPlaySummary("tid", st.RecentPlaysLimit())
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Recent) != 7 {
		t.Fatalf("configured recent = %d, want 7", len(sum.Recent))
	}
}
