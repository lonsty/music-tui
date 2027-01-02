package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func lyricsExportAllStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "exl.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	mk := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	syncPath := mk("one.mp3")
	txtPath := mk("two.mp3")
	nonePath := mk("three.mp3")
	if err := os.WriteFile(filepath.Join(dir, "one.lrc"), []byte("[00:00.10]Hello\n[00:05.00]World\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "two.lrc"), []byte("Plain line one\nPlain line two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i, tr := range []library.Track{
		{ID: "a", Path: syncPath, Title: "Alpha", Artist: "Y", Duration: 2 * 60e9},
		{ID: "b", Path: txtPath, Title: "Beta", Artist: "X", Duration: 3 * 60e9},
		{ID: "c", Path: nonePath, Title: "Gamma", Artist: "Z", Duration: 1 * 60e9},
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"a", "500"); err != nil {
		t.Fatal(err)
	}
	return st, dir
}

func TestParseArgsExportAllLyrics(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, args := range [][]string{
		{"--export-all-lyrics"},
		{"--export-all-lyrics", "--dry-run"},
		{"--export-all-lyrics", "--export-dir", "/tmp/l"},
		{"--export-all-lyrics", "--export-dir", "/tmp/l", "--query", "alpha", "--limit", "1", "--dry-run"},
	} {
		cli := parseArgsFull(args, &out, &errOut)
		if !cli.run || cli.code != 0 || !cli.exportAllLyrics {
			t.Fatalf("%v: cli=%+v stderr=%q", args, cli, errOut.String())
		}
	}
	_ = parseArgsFull([]string{"--help"}, &out, &errOut)
	if !strings.Contains(out.String(), "--export-all-lyrics") {
		t.Fatal("help missing --export-all-lyrics")
	}
	for _, args := range [][]string{
		{"--export-all-lyrics", "--stats"},
		{"--export-all-lyrics", "--export-all-playlists"},
	} {
		var o, e bytes.Buffer
		got := parseArgsFull(args, &o, &e)
		if got.run || got.code != 2 || e.Len() == 0 {
			t.Fatalf("%v: expected exit 2, got %+v stderr=%q", args, got, e.String())
		}
	}
}

func TestRunExportAllLyrics(t *testing.T) {
	st, _ := lyricsExportAllStore(t)
	outDir := filepath.Join(t.TempDir(), "lyr")
	var out, errOut bytes.Buffer
	if code := runExportAllLyrics(st, outDir, "", 0, true, &out, &errOut); code != 0 {
		t.Fatalf("dry: code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Would export 2 lyrics files to "+outDir+" (skipped 1 tracks without lyrics)\n" {
		t.Fatalf("dry output = %q", out.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatal("dry-run created export directory")
	}
	out.Reset()
	if code := runExportAllLyrics(st, outDir, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 2 lyrics files to "+outDir+" (skipped 1 tracks without lyrics)\n" {
		t.Fatalf("output = %q", out.String())
	}
	lrc, err := os.ReadFile(filepath.Join(outDir, "Y - Alpha.lrc"))
	if err != nil {
		t.Fatal(err)
	}
	if string(lrc) != "[00:00.60] Hello\n[00:05.50] World\n" {
		t.Fatalf("lrc = %q", lrc)
	}
	txt, err := os.ReadFile(filepath.Join(outDir, "X - Beta.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(txt) != "Plain line one\nPlain line two\n" {
		t.Fatalf("txt = %q", txt)
	}
	// Unchanged files are not rewritten on a second run.
	old := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	for _, name := range []string{"Y - Alpha.lrc", "X - Beta.txt"} {
		if err := os.Chtimes(filepath.Join(outDir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if code := runExportAllLyrics(st, outDir, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("second: code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 2 lyrics files to "+outDir+" (skipped 1 tracks without lyrics)\n" {
		t.Fatalf("second output = %q", out.String())
	}
	if fi, _ := os.Stat(filepath.Join(outDir, "Y - Alpha.lrc")); !fi.ModTime().Equal(old) {
		t.Fatal("unchanged lrc was rewritten")
	}
}

func TestRunExportAllLyricsQueryLimitAndCollision(t *testing.T) {
	st, _ := lyricsExportAllStore(t)
	outDir := filepath.Join(t.TempDir(), "lyr")
	var out, errOut bytes.Buffer
	if code := runExportAllLyrics(st, outDir, "gamma", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 0 lyrics files to "+outDir+" (skipped 1 tracks without lyrics)\n" {
		t.Fatalf("gamma output = %q", out.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Fatal("empty export created directory")
	}
	out.Reset()
	if code := runExportAllLyrics(st, outDir, "alpha", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if out.String() != "Exported 1 lyrics files to "+outDir+" (skipped 0 tracks without lyrics)\n" {
		t.Fatalf("alpha output = %q", out.String())
	}
	// A differing file at the same name gets a -2 suffix.
	if err := os.WriteFile(filepath.Join(outDir, "Y - Alpha.lrc"), []byte("other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runExportAllLyrics(st, outDir, "alpha", 1, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "Y - Alpha-2.lrc")); err != nil {
		t.Fatalf("missing suffixed file: %v", err)
	}
	// Negative offsets clamp timestamps at zero and plain lyrics ignore offsets.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"a", "-5000"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"b", "900"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runExportAllLyrics(st, filepath.Join(t.TempDir(), "neg"), "", 2, false, &out, &errOut); code != 0 {
		t.Fatalf("neg: code=%d stderr=%q", code, errOut.String())
	}
}

func TestRunExportAllLyricsAppliesOffsetTag(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "e.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(audio, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "song.lrc"), []byte("[offset:-500]\n[00:01.00]One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(library.Track{ID: "s1", Path: audio, Title: "Song", Artist: "A"}, 1); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(t.TempDir(), "lyr")
	var out, errOut bytes.Buffer
	if code := runExportAllLyrics(st, outDir, "", 0, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	got, err := os.ReadFile(filepath.Join(outDir, "A - Song.lrc"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "[00:01.50] One\n" {
		t.Fatalf("lrc = %q", got)
	}
}
