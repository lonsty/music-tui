package main

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

func TestTrackInfoRecentPlaysLimitSetting(t *testing.T) {
	st := seedResumeCLIStore(t)
	base := time.Now().Add(-2 * time.Hour)
	for i := 0; i < 7; i++ {
		if err := st.RecordPlayAt("a", base.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	// Default: 5 recent plays.
	var got trackInfoJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.RecentPlays) != store.DefaultPlayHistoryRecent {
		t.Fatalf("default recent = %d, want %d", len(got.RecentPlays), store.DefaultPlayHistoryRecent)
	}
	if err := st.SetSetting(store.KeyRecentPlaysLimit, "7"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/a.mp3", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.RecentPlays) != 7 {
		t.Fatalf("configured recent = %d, want 7", len(got.RecentPlays))
	}
}
