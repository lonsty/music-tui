package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestSearchCLIDurationPrefix(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/duration.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.flac", Title: "Short", Artist: "X", FileFormat: "FLAC", Duration: 90 * time.Second},
		{ID: "b", Path: "/m/b.mp3", Title: "Long", Artist: "X", FileFormat: "MP3", Duration: 6 * time.Minute},
		{ID: "c", Path: "/m/c.mp3", Title: "Mid", Artist: "Y", FileFormat: "MP3", Duration: 3*time.Minute + 45*time.Second},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runSearchTracks(st, "d:>=5:00", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("search d:>=5:00 code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Long") || strings.Contains(out.String(), "Short") || strings.Contains(out.String(), "Mid") || !strings.HasSuffix(out.String(), "Matched 1 tracks\n") {
		t.Fatalf("search d:>=5:00 out=%q", out.String())
	}
	out.Reset()
	if code := runSearchTracks(st, "d:<4:00 -d:<2:00", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("search duration range code=%d", code)
	}
	if !strings.Contains(out.String(), "Mid") || strings.Contains(out.String(), "Short") || !strings.HasSuffix(out.String(), "Matched 1 tracks\n") {
		t.Fatalf("search duration range out=%q", out.String())
	}
}
