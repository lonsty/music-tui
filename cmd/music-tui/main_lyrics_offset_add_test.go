package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsLyricsOffsetAdd(t *testing.T) {
	var out, errOut bytes.Buffer
	cli := parseArgsFull([]string{"--lyrics-offset", "/m/a.mp3", "--lyrics-offset-add", "500"}, &out, &errOut)
	if !cli.run || cli.code != 0 || !cli.lyricsOffsetAddSet || cli.lyricsOffsetAdd != 500 {
		t.Fatalf("cli = %+v stderr=%q", cli, errOut.String())
	}
	for _, args := range [][]string{
		{"--lyrics-offset-add", "500"},
		{"--lyrics-offset", "/m/a.mp3", "--lyrics-offset-add", "500", "--offset-ms", "100"},
		{"--lyrics-offset", "/m/a.mp3"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2 with error, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunLyricsOffsetAddRelative(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	defer setLyricsOffsetAdjust(false, 0)
	var out, errOut bytes.Buffer
	setLyricsOffsetAdjust(true, 500)
	if code := runLyricsOffset(st, "/m/a.mp3", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("first code=%d stderr=%q", code, errOut.String())
	}
	if got, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); got != "500" {
		t.Fatalf("offset = %q, want 500", got)
	}
	out.Reset()
	if code := runLyricsOffset(st, "/m/a.mp3", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("second code=%d stderr=%q", code, errOut.String())
	}
	if got, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); got != "1000" {
		t.Fatalf("offset = %q, want 1000", got)
	}
	if !strings.Contains(out.String(), "+1.0s") {
		t.Fatalf("out = %q", out.String())
	}
	// Dry-run previews and does not write.
	out.Reset()
	if code := runLyricsOffset(st, "/m/a.mp3", 0, true, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Would set lyrics offset") {
		t.Fatalf("dry-run code=%d out=%q", code, out.String())
	}
	if got, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); got != "1000" {
		t.Fatalf("dry-run changed offset to %q", got)
	}
	// Clamps at the upper bound.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"a", "30000"); err != nil {
		t.Fatal(err)
	}
	setLyricsOffsetAdjust(true, 1000)
	if code := runLyricsOffset(st, "/m/a.mp3", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("clamp code=%d stderr=%q", code, errOut.String())
	}
	if got, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); got != "30000" {
		t.Fatalf("clamped offset = %q, want 30000", got)
	}
	// Batch adjust mode via search.
	setLyricsOffsetAdjust(true, -250)
	out.Reset()
	if code := runLyricsOffsetSearch(st, "alpha", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("search adjust code=%d stderr=%q", code, errOut.String())
	}
	if got, _ := st.GetSetting(store.KeyLyricsOffsetPrefix + "a"); got != "29750" {
		t.Fatalf("search adjusted offset = %q, want 29750", got)
	}
	if !strings.Contains(out.String(), "Adjusted lyrics offset for 1 tracks by -0.2s") {
		t.Fatalf("search out = %q", out.String())
	}
}
