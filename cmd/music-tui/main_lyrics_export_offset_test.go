package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func lyricsOffsetExportStore(t *testing.T, lrc string) (*store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "lyr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	dir := t.TempDir()
	audio := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(audio, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "song.lrc"), []byte(lrc), 0o644); err != nil {
		t.Fatal(err)
	}
	tr := library.Track{ID: "t1", Path: audio, Title: "Song", Artist: "A"}
	if err := st.UpsertTrack(tr, 1); err != nil {
		t.Fatal(err)
	}
	return st, audio
}

func TestLyricsExportAppliesSavedOffset(t *testing.T) {
	st, audio := lyricsOffsetExportStore(t, "[00:01.00]Hello\n[00:02.50]World\n")
	var out, errOut bytes.Buffer
	// No offset: unchanged output and offset_ms 0.
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "[00:01.00] Hello\n[00:02.50] World\n2 lines\n" {
		t.Fatalf("plain: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d err=%q", code, errOut.String())
	}
	var res lyricsExportJSON
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.OffsetMs != 0 || len(res.Lines) != 2 || res.Lines[0].TimeMS != 1000 {
		t.Fatalf("json res = %+v", res)
	}
	// Positive offset shifts timestamps.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "500"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "[00:01.50] Hello\n[00:03.00] World\n2 lines\n" {
		t.Fatalf("positive: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("json positive code=%d", code)
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.OffsetMs != 500 || res.Lines[0].TimeMS != 1500 || res.Lines[1].TimeMS != 3000 {
		t.Fatalf("json positive = %+v", res)
	}
	// Negative offset clamps at zero.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "-1500"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "[00:00.00] Hello\n[00:01.00] World\n2 lines\n" {
		t.Fatalf("negative: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("json negative code=%d", code)
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.OffsetMs != -1500 || res.Lines[0].TimeMS != 0 || res.Lines[1].TimeMS != 1000 {
		t.Fatalf("json negative = %+v", res)
	}
	// Out-of-range and malformed offsets are clamped / ignored.
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "999999"); err != nil {
		t.Fatal(err)
	}
	if got := savedLyricsOffsetMs(st, "t1"); got != 30000 {
		t.Fatalf("clamped = %d", got)
	}
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "abc"); err != nil {
		t.Fatal(err)
	}
	if got := savedLyricsOffsetMs(st, "t1"); got != 0 {
		t.Fatalf("malformed = %d", got)
	}
	if got := savedLyricsOffsetMs(nil, "t1"); got != 0 {
		t.Fatalf("nil store = %d", got)
	}
}

func TestLyricsExportOffsetPlainLyricsUnchanged(t *testing.T) {
	st, audio := lyricsOffsetExportStore(t, "Plain one\nPlain two\n")
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "1000"); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "Plain one\nPlain two\n2 lines\n" {
		t.Fatalf("plain lyrics = %q code=%d", out.String(), code)
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"offset_ms": 1000`) {
		t.Fatalf("json = %q", out.String())
	}
}

func TestLyricsExportAppliesLRCFileOffsetTag(t *testing.T) {
	st, audio := lyricsOffsetExportStore(t, "[offset:+500]\n[00:01.00]Hello\n[00:02.50]World\n")
	var out, errOut bytes.Buffer
	if code := runLyricsExport(st, audio, false, &out, &errOut); code != 0 || out.String() != "[00:00.50] Hello\n[00:02.00] World\n2 lines\n" {
		t.Fatalf("file offset tag: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// The per-track saved offset stacks on top of the file's own tag
	// (positive saved offset delays lyrics).
	if err := st.SetSetting(store.KeyLyricsOffsetPrefix+"t1", "250"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runLyricsExport(st, audio, true, &out, &errOut); code != 0 {
		t.Fatalf("json code=%d err=%q", code, errOut.String())
	}
	var res lyricsExportJSON
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.OffsetMs != 250 || len(res.Lines) != 2 || res.Lines[0].TimeMS != 750 || res.Lines[1].TimeMS != 2250 {
		t.Fatalf("json res = %+v", res)
	}
}
