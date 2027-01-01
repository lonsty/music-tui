package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/lonsty/music-tui/internal/store"
)

func TestParseArgsDryRunCreateImportSettings(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--create-playlist", "Road", "--dry-run"},
		{"--create-playlist", "Road", "--track", "/m/a.mp3", "--dry-run"},
		{"--import-playlist", "q.m3u", "--dry-run"},
		{"--import-playlist", "q.m3u", "--import-name", "Mix", "--dry-run"},
		{"--import-all-playlists", "/tmp/dir", "--dry-run"},
		{"--save-queue-playlist", "Saved", "--dry-run"},
		{"--set-setting", "volume=0.5", "--dry-run"},
		{"--lyrics-offset", "/m/a.mp3", "--offset-ms", "1500", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.dryRun {
			t.Fatalf("%v: cli = %+v stderr=%q", args, cli, errOut.String())
		}
	}
}

func TestRunDryRunCreateImportPreviewsDoNotWrite(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	// Road exists already.
	var out, errOut bytes.Buffer
	// Create with tracks, unique suffix preview.
	if code := runCreatePlaylist(st, "Road", []string{"/m/b.mp3", "/m/a.mp3", "/m/a.mp3"}, "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would create playlist Road (2) (2 tracks)\n" {
		t.Fatalf("create dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runCreatePlaylist(st, "Fresh", nil, "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would create playlist Fresh\n" {
		t.Fatalf("create empty dry-run code=%d out=%q", code, out.String())
	}
	// Validation errors remain exit 1.
	out.Reset()
	errOut.Reset()
	if code := runCreatePlaylist(st, "favorites", []string{"/m/a.mp3"}, "", "", 0, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("favorites dry-run code=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := runCreatePlaylist(st, "Aborted", []string{"/m/missing.mp3"}, "", "", 0, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("unknown path dry-run code=%d stderr=%q", code, errOut.String())
	}
	// Import single M3U, favorites-avoiding name.
	dir := t.TempDir()
	m3u := filepath.Join(dir, "mix.m3u")
	if err := os.WriteFile(m3u, []byte("/m/a.mp3\n/m/unknown.mp3\n/m/c.mp3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportPlaylist(st, m3u, "favorites", true, &out, &errOut); code != 0 || out.String() != "Would import 2 tracks into favorites (2)\n" {
		t.Fatalf("import dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runImportPlaylist(st, m3u, "", true, &out, &errOut); code != 0 || out.String() != "Would import 2 tracks into mix\n" {
		t.Fatalf("import default-name dry-run code=%d out=%q", code, out.String())
	}
	// Save queue playlist preview.
	if err := saveQueueIDs(st, []string{"a", "ghost", "b", "a"}); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runSaveQueuePlaylist(st, "Road", "", "", 0, true, &out, &errOut); code != 0 || out.String() != "Would save 2 tracks to Road (2)\n" {
		t.Fatalf("save dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Import all playlists preview (two M3U files).
	dirAll := t.TempDir()
	for name, body := range map[string]string{"a.m3u": "/m/a.mp3\n", "b.m3u": "/m/b.mp3\n/m/c.mp3\n", "skip.txt": "x"} {
		if err := os.WriteFile(filepath.Join(dirAll, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runImportAllPlaylists(st, dirAll, "", true, &out, &errOut); code != 0 || out.String() != "Would import 2 playlists (3 tracks)\n" {
		t.Fatalf("import-all dry-run code=%d out=%q stderr=%q", code, out.String(), errOut.String())
	}
	// Nothing was created: playlists still only Road.
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	if len(pls) != 1 || pls[0].Name != "Road" {
		t.Fatalf("playlists changed by dry-run: %+v", pls)
	}
}

func TestRunDryRunSettingsAndLyricsOffset(t *testing.T) {
	st, _ := seedPlaylistCLIStore(t)
	var out, errOut bytes.Buffer
	if code := runSetSettings(st, []string{"volume=0.8", "volume=0.5", "a=1"}, true, &out, &errOut); code != 0 || out.String() != "Would set 2 settings\n" {
		t.Fatalf("set dry-run code=%d out=%q", code, out.String())
	}
	if v, _ := st.GetSetting("volume"); v != "" {
		t.Fatalf("dry-run wrote setting volume=%q", v)
	}
	out.Reset()
	if code := runLyricsOffset(st, "/m/a.mp3", 1500, true, &out, &errOut); code != 0 || out.String() != "Would set lyrics offset for Alpha to +1.5s\n" {
		t.Fatalf("lyrics dry-run code=%d out=%q", code, out.String())
	}
	all, err := st.AllSettings()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := all[store.KeyLyricsOffsetPrefix+"a"]; ok {
		t.Fatalf("dry-run wrote lyrics offset")
	}
	out.Reset()
	errOut.Reset()
	if code := runLyricsOffset(st, "/m/nope.mp3", 500, true, &out, &errOut); code != 1 || errOut.Len() == 0 {
		t.Fatalf("missing track dry-run code=%d stderr=%q", code, errOut.String())
	}
}
