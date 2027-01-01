package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedManyArtistsListeningStore(t *testing.T, artists int) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "listen-top.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	for i := 0; i < artists; i++ {
		id := fmt.Sprintf("t%02d", i)
		tr := library.Track{
			ID: id, Path: "/m/" + id + ".mp3", Title: id, Artist: fmt.Sprintf("Artist %02d", i),
			Album: fmt.Sprintf("Album %02d", i), Genre: fmt.Sprintf("Genre %02d", i), Duration: time.Minute,
		}
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordPlayAt(id, now.Add(-time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestListeningStatsTopFlagTextAndJSON(t *testing.T) {
	st := seedManyArtistsListeningStore(t, 12)
	var out, errOut bytes.Buffer
	if code := runListeningStatsTop(st, "", 0, 0, 10, &out, &errOut); code != 0 {
		t.Fatalf("code = %d stderr=%q", code, errOut.String())
	}
	if got := strings.Count(out.String(), "Top artist: "); got != 10 {
		t.Fatalf("top artist lines = %d, want 10:\n%s", got, out.String())
	}
	out.Reset()
	if code := runListeningStatsTop(st, "", 0, 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("default code = %d", code)
	}
	if got := strings.Count(out.String(), "Top artist: "); got != 5 {
		t.Fatalf("default top artist lines = %d, want 5", got)
	}
	out.Reset()
	if code := runListeningStatsJSONTop(st, "", 0, 0, 10, &out, &errOut); code != 0 {
		t.Fatalf("json code = %d stderr=%q", code, errOut.String())
	}
	var parsed struct {
		TopArtists []struct {
			Artist string `json:"artist"`
		} `json:"top_artists"`
	}
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(parsed.TopArtists) != 10 {
		t.Fatalf("json top_artists = %d, want 10", len(parsed.TopArtists))
	}
}

func TestListeningStatsTopFlagCliValidation(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--listening-stats", "--listening-stats-top", "10"},
		{"--listening-stats-json", "--listening-stats-top", "50"},
	} {
		out.Reset()
		errOut.Reset()
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || cli.listeningStatsTop == 0 {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	for _, args := range [][]string{
		{"--listening-stats-top", "10"},
		{"--listening-stats-top", "abc", "--listening-stats"},
		{"--listening-stats-top", "0", "--listening-stats"},
		{"--listening-stats-top", "-2", "--listening-stats"},
		{"--stats", "--listening-stats-top", "10"},
	} {
		out.Reset()
		errOut.Reset()
		cli := parseArgsFull(args, &out, &errOut)
		if cli.run || cli.code != 2 {
			t.Fatalf("%v: run=%v code=%d stderr=%q, want exit 2", args, cli.run, cli.code, errOut.String())
		}
	}
	// Clamped to 50.
	cli := parseArgsFull([]string{"--listening-stats", "--listening-stats-top", "999"}, &out, &errOut)
	if cli.listeningStatsTop != store.MaxListeningStatsTopLimit {
		t.Fatalf("clamped top = %d, want %d", cli.listeningStatsTop, store.MaxListeningStatsTopLimit)
	}
}

func TestListeningStatsTopPersistedSettingApplied(t *testing.T) {
	st := seedManyArtistsListeningStore(t, 8)
	if err := st.SetSetting(store.KeyListeningStatsTopLimit, "7"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runListeningStats(st, "", 0, 0, &out, &errOut); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if got := strings.Count(out.String(), "Top artist: "); got != 7 {
		t.Fatalf("persisted top = %d, want 7", got)
	}
	out.Reset()
	if code := runListeningStatsExportArtistsTop(st, filepath.Join(t.TempDir(), "a.m3u"), "", 0, 3, false, false, false, &out, &errOut); code != 0 {
		t.Fatalf("export code = %d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Exported 3 tracks") {
		t.Fatalf("export output = %q, want 3 tracks", out.String())
	}
}
