package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestSearchCLICommentPrefix(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/comment.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	for i, tr := range []library.Track{
		{ID: "a", Path: "/m/a.flac", Title: "Alpha", Artist: "X", FileFormat: "FLAC"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta", Artist: "X", FileFormat: "MP3", Comment: "Live take, Tokyo"},
		{ID: "c", Path: "/m/c.mp3", Title: "Gamma", Artist: "Y", FileFormat: "MP3", Comment: "Studio demo"},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := runSearchTracks(st, "c:live", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("search c:live code=%d err=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Beta") || strings.Contains(out.String(), "Gamma") || !strings.HasSuffix(out.String(), "Matched 1 tracks\n") {
		t.Fatalf("search c:live out=%q", out.String())
	}
	out.Reset()
	if code := runSearchTracks(st, "c:demo -c:studio", false, false, "", 0, &out, &errOut); code != 0 {
		t.Fatalf("search negated code=%d", code)
	}
	if !strings.HasSuffix(out.String(), "Matched 0 tracks\n") {
		t.Fatalf("search negated out=%q", out.String())
	}
}
