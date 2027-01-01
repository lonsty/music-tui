package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func seedReplayGainCLIStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/rg.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	for _, tr := range []library.Track{
		{ID: "rg", Path: "/m/rg.flac", Title: "Gain", ReplayGainDB: -6.5, ReplayAlbumGainDB: -5},
		{ID: "one", Path: "/m/one.flac", Title: "One", ReplayGainDB: 1.25},
		{ID: "none", Path: "/m/none.flac", Title: "None"},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	return st
}

func TestTrackInfoReplayGainText(t *testing.T) {
	st := seedReplayGainCLIStore(t)

	var out, errOut bytes.Buffer
	if code := runTrackInfo(st, "/m/rg.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Replay gain: -6.5 dB / -5 dB\n") {
		t.Fatalf("track info missing Replay gain line:\n%s", out.String())
	}
	// Track-only gain prints just the track value.
	out.Reset()
	if code := runTrackInfo(st, "/m/one.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Replay gain: 1.25 dB\n") {
		t.Fatalf("track info missing single Replay gain line:\n%s", out.String())
	}
	// Untagged tracks omit the line entirely.
	out.Reset()
	if code := runTrackInfo(st, "/m/none.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	if strings.Contains(out.String(), "Replay gain") {
		t.Fatalf("untagged track should omit Replay gain:\n%s", out.String())
	}
}

func TestTrackInfoReplayGainJSON(t *testing.T) {
	st := seedReplayGainCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runTrackInfoJSON(st, "/m/rg.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	var got trackInfoJSON
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out.String(), err)
	}
	if got.ReplayGainDB != -6.5 || got.ReplayAlbumGainDB != -5 {
		t.Fatalf("json gains = %v/%v, want -6.5/-5", got.ReplayGainDB, got.ReplayAlbumGainDB)
	}
	if !strings.Contains(out.String(), `"replay_gain_db": -6.5`) || !strings.Contains(out.String(), `"replay_album_gain_db": -5`) {
		t.Fatalf("json missing replay gain keys:\n%s", out.String())
	}
	out.Reset()
	if code := runTrackInfoJSON(st, "/m/one.flac", &out, &errOut); code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut.String())
	}
	got = trackInfoJSON{}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ReplayGainDB != 1.25 || got.ReplayAlbumGainDB != 0 {
		t.Fatalf("json gains = %v/%v, want 1.25/0", got.ReplayGainDB, got.ReplayAlbumGainDB)
	}
}

func TestReplayGainText(t *testing.T) {
	cases := []struct {
		track, album float64
		want         string
	}{
		{0, 0, ""},
		{-6.5, -5, "-6.5 dB / -5 dB"},
		{2, 0, "2 dB"},
		{0, -3.25, "-3.25 dB"},
	}
	for _, c := range cases {
		if got := replayGainText(c.track, c.album); got != c.want {
			t.Errorf("replayGainText(%v, %v) = %q, want %q", c.track, c.album, got, c.want)
		}
	}
}
