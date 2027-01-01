package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// seedPrefixSearchStore builds a store with three tracks that differ in path
// directory and track number so path and track-number prefixes can be
// exercised end to end through the CLI search modes.
func seedPrefixSearchStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/extra.db")
	if err != nil {
		t.Fatal(err)
	}
	tracks := []library.Track{
		{ID: "id-live-3", Title: "Live Three", Artist: "Artist A", Album: "Live Set", Year: "2001", TrackNumber: "3/12", FileFormat: "FLAC", Path: "/m/live/a.flac", Duration: 180000},
		{ID: "id-studio-7", Title: "Studio Seven", Artist: "Artist A", Album: "Studio", Year: "2002", TrackNumber: "7", FileFormat: "MP3", Path: "/m/studio/b.mp3", Duration: 150000},
		{ID: "id-live-12", Title: "Live Twelve", Artist: "Artist B", Album: "Live Set", Year: "2003", TrackNumber: "12", FileFormat: "MP3", Path: "/m/live/c.mp3", Duration: 200000},
	}
	for i := range tracks {
		if err := st.UpsertTrack(tracks[i], 1); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestSearchWithPathAndTrackNumberPrefixes(t *testing.T) {
	st := seedPrefixSearchStore(t)
	defer func() { _ = st.Close() }()

	var out, errOut bytes.Buffer
	if code := runSearchTracks(st, "p:live/ -n:3", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "Live Twelve") || strings.Contains(got, "Live Three") || strings.Contains(got, "Studio Seven") {
		t.Fatalf("stdout = %q", got)
	}
	if !strings.Contains(got, "Matched 1 tracks") {
		t.Fatalf("stdout missing count: %q", got)
	}

	out.Reset()
	errOut.Reset()
	if code := runSearchTracks(st, "p:studio/", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Studio Seven") || !strings.Contains(out.String(), "Matched 1 tracks") {
		t.Fatalf("stdout = %q", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := runSearchTracks(st, "n:3", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Live Three") || !strings.Contains(out.String(), "Matched 1 tracks") {
		t.Fatalf("stdout = %q", out.String())
	}
}
