package lyrics

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	id3v2 "github.com/bogem/id3v2/v2"

	"github.com/lonsty/music-tui/internal/library"
)

// ── LRC parser tests ──────────────────────────────────────────────────────────

func TestParseLRC_Standard(t *testing.T) {
	content := "[00:01.00]First line\n[00:05.50]Second line\n[00:10.00]Third line\n"
	lines := parseLRCString(t, content)

	want := []Line{
		{Time: 1 * time.Second, Text: "First line"},
		{Time: 5*time.Second + 500*time.Millisecond, Text: "Second line"},
		{Time: 10 * time.Second, Text: "Third line"},
	}
	assertLines(t, want, lines)
}

func TestParseLRC_MultipleTimestamps(t *testing.T) {
	content := "[00:10.00][00:20.00]Chorus line\n"
	lines := parseLRCString(t, content)

	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0].Time != 10*time.Second || lines[1].Time != 20*time.Second {
		t.Errorf("unexpected timestamps: %v", lines)
	}
	if lines[0].Text != "Chorus line" || lines[1].Text != "Chorus line" {
		t.Errorf("unexpected text: %v", lines)
	}
}

func TestParseLRC_MetadataTags(t *testing.T) {
	content := "[ar:Artist]\n[ti:Title]\n[00:01.00]Lyric line\n"
	lines := parseLRCString(t, content)

	if len(lines) != 1 {
		t.Fatalf("expected 1 line (metadata ignored), got %d", len(lines))
	}
	if lines[0].Text != "Lyric line" {
		t.Errorf("unexpected text: %q", lines[0].Text)
	}
}

func TestParseLRC_OffsetTagPositiveMovesEarlier(t *testing.T) {
	content := "[ar:Artist]\n[offset:+500]\n[00:01.00]Intro\n[00:02.00]Verse\n"
	lines := parseLRCString(t, content)
	want := []Line{
		{Time: 500 * time.Millisecond, Text: "Intro"},
		{Time: 1500 * time.Millisecond, Text: "Verse"},
	}
	assertLines(t, want, lines)
}

func TestParseLRC_OffsetTagNegativeDelays(t *testing.T) {
	content := "[offset:-1500]\n[00:01.00]Intro\n[00:03.00]Chorus\n"
	lines := parseLRCString(t, content)
	want := []Line{
		{Time: 2500 * time.Millisecond, Text: "Intro"},
		{Time: 4500 * time.Millisecond, Text: "Chorus"},
	}
	assertLines(t, want, lines)
}

func TestParseLRC_OffsetTagPositiveClampsAtZero(t *testing.T) {
	content := "[offset:+1500]\n[00:01.00]Intro\n[00:03.00]Chorus\n"
	lines := parseLRCString(t, content)
	want := []Line{
		{Time: 0, Text: "Intro"},
		{Time: 1500 * time.Millisecond, Text: "Chorus"},
	}
	assertLines(t, want, lines)
}

func TestParseLRC_OffsetTagZeroAndSpacingAndCase(t *testing.T) {
	content := "[ OFFSET: +250 ]\n[00:02.00]Line\n"
	lines := parseLRCString(t, content)
	want := []Line{{Time: 1750 * time.Millisecond, Text: "Line"}}
	assertLines(t, want, lines)

	zero := parseLRCString(t, "[offset:0]\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 2 * time.Second, Text: "Line"}}, zero)

	unsigned := parseLRCString(t, "[offset:300]\n[00:01.00]Line\n")
	assertLines(t, []Line{{Time: 700 * time.Millisecond, Text: "Line"}}, unsigned)
}

func TestParseLRC_OffsetTagAppliesToAllVariants(t *testing.T) {
	// Multi-stamp lines share the shift.
	multi := parseLRCString(t, "[offset:+200]\n[00:10.00][00:05.00]Chorus\n")
	assertLines(t, []Line{
		{Time: 4800 * time.Millisecond, Text: "Chorus"},
		{Time: 9800 * time.Millisecond, Text: "Chorus"},
	}, multi)

	// QQ word-by-word keeps its first-stamp timing, shifted.
	qq := parseLRCString(t, "[offset:+100]\n[00:29.264]故[00:29.654]事[00:30.046]的\n")
	assertLines(t, []Line{{Time: 29*time.Second + 164*time.Millisecond, Text: "故事的"}}, qq)

	// Enhanced LRC word tags are still stripped after shifting.
	enh := parseLRCString(t, "[offset:-500]\n[00:10.00]<00:10.00>Hello <00:10.50>world\n")
	assertLines(t, []Line{{Time: 10*time.Second + 500*time.Millisecond, Text: "Hello world"}}, enh)
}

func TestParseLRC_OffsetTagLastValidWinsAndInvalidIgnored(t *testing.T) {
	// No valid value at all: parsed as zero, the tag emits no text line.
	lines := parseLRCString(t, "[offset:abc]\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 2 * time.Second, Text: "Line"}}, lines)

	// Invalid tag after a valid one acts as zero (the last tag wins).
	lines = parseLRCString(t, "[offset:+500]\n[offset:+ ]\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 2 * time.Second, Text: "Line"}}, lines)

	// An empty value is an offset line with zero shift.
	lines = parseLRCString(t, "[offset:+500]\n[offset:]\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 2 * time.Second, Text: "Line"}}, lines)

	// An unterminated bracket line is not an offset tag and keeps the
	// previous offset.
	lines = parseLRCString(t, "[offset:+500]\n[offset:+\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 1500 * time.Millisecond, Text: "Line"}}, lines)

	// Two valid tags: the later one wins.
	lines = parseLRCString(t, "[offset:+500]\n[offset:-100]\n[00:02.00]Line\n")
	assertLines(t, []Line{{Time: 2*time.Second + 100*time.Millisecond, Text: "Line"}}, lines)
}

func TestParseLRC_OffsetTagTrailingTextNotTreatedAsTag(t *testing.T) {
	// A timed line is never treated as an offset tag, even when its text
	// contains an "[offset:...]" bracket (existing bracket-tag stripping
	// drops the inline bracket, but the time is not shifted).
	lines := parseLRCString(t, "[00:02.00]Sing [offset:+500]\n[00:03.00]Next\n")
	if len(lines) != 2 || lines[0].Time != 2*time.Second || lines[0].Text != "Sing" || lines[1].Time != 3*time.Second {
		t.Fatalf("lines = %v", lines)
	}
	// Trailing text after an offset tag disqualifies the line as a tag too.
	got, ok := lrcOffsetLine("[offset:+500] extra")
	if ok || got != 0 {
		t.Fatalf("lrcOffsetLine with trailing text = (%d, %v), want (0, false)", got, ok)
	}
}

func TestParseLRC_OffsetTagDoesNotAffectPlainOrEmpty(t *testing.T) {
	plain := parseLRCString(t, "[offset:+500]\nPlain one\nPlain two\n")
	assertLines(t, []Line{{Text: "Plain one"}, {Text: "Plain two"}}, plain)

	if got := parseLRCString(t, "[offset:+500]\n"); got != nil {
		t.Fatalf("offset-only LRC = %v, want nil", got)
	}
}

func TestParseLRC_OffsetClampsAllToZero(t *testing.T) {
	lines := parseLRCString(t, "[offset:+2000]\n[00:01.00]First\n[00:02.00]Second\n")
	assertLines(t, []Line{{Time: 0, Text: "First"}, {Time: 0, Text: "Second"}}, lines)
}

func TestParseLRC_EnhancedWordTags(t *testing.T) {
	// Enhanced LRC — word tags stripped, only line text retained.
	content := "[00:10.00]<00:10.00>Hello <00:10.50>world\n"
	lines := parseLRCString(t, content)

	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	if lines[0].Text != "Hello world" {
		t.Errorf("expected %q, got %q", "Hello world", lines[0].Text)
	}
}

func TestParseLRC_QQWordByWord(t *testing.T) {
	// QQ Music word-by-word format: [time]字[time]字[time]字…
	// Should produce ONE line at the first timestamp with the full sentence.
	content := "[00:29.264]故[00:29.654]事[00:30.046]的[00:30.494]小[00:31.416]黄[00:31.790]花[00:32.294]\n"
	lines := parseLRCString(t, content)

	if len(lines) != 1 {
		t.Fatalf("expected 1 merged line, got %d: %v", len(lines), lines)
	}
	if lines[0].Time != 29*time.Second+264*time.Millisecond {
		t.Errorf("expected first stamp time, got %v", lines[0].Time)
	}
	if lines[0].Text != "故事的小黄花" {
		t.Errorf("expected %q, got %q", "故事的小黄花", lines[0].Text)
	}
}

func TestParseLRC_QQWordByWordFullLine(t *testing.T) {
	// Multiple QQ word-by-word lines.
	content := "[00:10.000]从[00:10.400]前[00:10.800]从[00:11.200]前\n" +
		"[00:15.000]有[00:15.400]个[00:15.800]人[00:16.200]爱[00:16.600]你[00:17.000]很[00:17.400]久\n"
	lines := parseLRCString(t, content)

	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(lines), lines)
	}
	if lines[0].Text != "从前从前" {
		t.Errorf("line 0: expected %q, got %q", "从前从前", lines[0].Text)
	}
	if lines[1].Text != "有个人爱你很久" {
		t.Errorf("line 1: expected %q, got %q", "有个人爱你很久", lines[1].Text)
	}
}

func TestParseLRC_TwoShortLinesNotMerged(t *testing.T) {
	// Regression: two separate short-text LRC lines must NOT be merged.
	// Previously the heuristic mistook this for QQ word-by-word.
	content := "[00:10.00]好\n[00:20.00]的\n"
	lines := parseLRCString(t, content)

	if len(lines) != 2 {
		t.Fatalf("expected 2 independent lines, got %d: %v", len(lines), lines)
	}
	if lines[0].Time != 10*time.Second || lines[0].Text != "好" {
		t.Errorf("line 0: want {10s, 好}, got %v", lines[0])
	}
	if lines[1].Time != 20*time.Second || lines[1].Text != "的" {
		t.Errorf("line 1: want {20s, 的}, got %v", lines[1])
	}
}

func TestParseLRC_MultiStampShortText(t *testing.T) {
	// Multi-stamp with short text: [t1][t2]OK — both stamps share "OK".
	content := "[00:10.00][00:20.00]OK\n"
	lines := parseLRCString(t, content)

	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %v", len(lines), lines)
	}
	if lines[0].Text != "OK" || lines[1].Text != "OK" {
		t.Errorf("both stamps should share text 'OK', got %v", lines)
	}
}

func TestParseLRC_PlainTextFallback(t *testing.T) {
	// No timestamps — all non-empty lines returned with Time=0.
	content := "First line\nSecond line\n\nThird line\n"
	lines := parseLRCString(t, content)

	if len(lines) != 3 {
		t.Fatalf("expected 3 plain-text lines, got %d", len(lines))
	}
	for _, l := range lines {
		if l.Time != 0 {
			t.Errorf("plain-text line should have Time=0, got %v", l.Time)
		}
	}
	if lines[0].Text != "First line" {
		t.Errorf("unexpected first line: %q", lines[0].Text)
	}
}

// ── SRT parser tests ──────────────────────────────────────────────────────────

func TestParseSRT_Basic(t *testing.T) {
	content := "1\n00:00:01,000 --> 00:00:03,000\nFirst subtitle\n\n" +
		"2\n00:00:05,500 --> 00:00:07,000\nSecond subtitle\n"
	lines := parseSRTString(t, content)

	want := []Line{
		{Time: 1 * time.Second, Text: "First subtitle"},
		{Time: 5*time.Second + 500*time.Millisecond, Text: "Second subtitle"},
	}
	assertLines(t, want, lines)
}

func TestParseSRT_MultiLineBlock(t *testing.T) {
	content := "1\n00:00:01,000 --> 00:00:04,000\nLine one\nLine two\n\n"
	lines := parseSRTString(t, content)

	if len(lines) != 1 {
		t.Fatalf("expected 1 merged line, got %d", len(lines))
	}
	if lines[0].Text != "Line one Line two" {
		t.Errorf("unexpected text: %q", lines[0].Text)
	}
}

func TestParseSRT_HTMLTags(t *testing.T) {
	content := "1\n00:00:01,000 --> 00:00:03,000\n<b>Bold text</b>\n\n"
	lines := parseSRTString(t, content)

	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	if lines[0].Text != "Bold text" {
		t.Errorf("expected %q, got %q", "Bold text", lines[0].Text)
	}
}

// ── Timestamp parser tests ────────────────────────────────────────────────────

func TestParseTimestamp(t *testing.T) {
	cases := []struct {
		input string
		want  time.Duration
		ok    bool
	}{
		{"01:30.00", 90 * time.Second, true},
		{"01:30.50", 90*time.Second + 500*time.Millisecond, true},
		{"01:30.500", 90*time.Second + 500*time.Millisecond, true},
		{"01:30", 90 * time.Second, true},
		{"ar:Artist", 0, false},
		{"notatime", 0, false},
	}
	for _, c := range cases {
		d, ok := parseTimestamp(c.input)
		if ok != c.ok {
			t.Errorf("parseTimestamp(%q) ok=%v, want %v", c.input, ok, c.ok)
			continue
		}
		if ok && d != c.want {
			t.Errorf("parseTimestamp(%q) = %v, want %v", c.input, d, c.want)
		}
	}
}

// ── candidatePaths tests ──────────────────────────────────────────────────────

func TestCandidatePaths(t *testing.T) {
	paths := candidatePaths("/music/song.mp3")
	want := []string{
		"/music/song.lrc",
		"/music/Lyrics/song.lrc",
		"/music/lyrics/song.lrc",
		"/music/song.srt",
	}
	if len(paths) != len(want) {
		t.Fatalf("expected %d paths, got %d: %v", len(want), len(paths), paths)
	}
	for i, p := range paths {
		if p != want[i] {
			t.Errorf("path[%d] = %q, want %q", i, p, want[i])
		}
	}
}

func TestFetch_PriorityOrder(t *testing.T) {
	// Both song.lrc and Lyrics/song.lrc exist — top-level wins.
	dir := t.TempDir()
	songPath := filepath.Join(dir, "song.mp3")

	if err := os.WriteFile(filepath.Join(dir, "song.lrc"),
		[]byte("[00:01.00]Top level\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	subdir := filepath.Join(dir, "Lyrics")
	_ = os.Mkdir(subdir, 0o755)
	if err := os.WriteFile(filepath.Join(subdir, "song.lrc"),
		[]byte("[00:01.00]Sub level\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := LocalLRCProvider{}
	lines, err := p.Fetch(context.Background(), library.Track{Path: songPath})
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(lines) == 0 || lines[0].Text != "Top level" {
		t.Errorf("expected top-level lrc to win, got %v", lines)
	}
}

func TestFetch_FallsBackToSubdir(t *testing.T) {
	// Only Lyrics/song.lrc exists.
	dir := t.TempDir()
	songPath := filepath.Join(dir, "song.mp3")
	subdir := filepath.Join(dir, "Lyrics")
	_ = os.Mkdir(subdir, 0o755)
	if err := os.WriteFile(filepath.Join(subdir, "song.lrc"),
		[]byte("[00:01.00]Sub only\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	p := LocalLRCProvider{}
	lines, err := p.Fetch(context.Background(), library.Track{Path: songPath})
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(lines) == 0 || lines[0].Text != "Sub only" {
		t.Errorf("expected sub-dir lrc, got %v", lines)
	}
}

func TestFetch_SRT(t *testing.T) {
	// No .lrc exists — should fall back to .srt.
	dir := t.TempDir()
	songPath := filepath.Join(dir, "song.mp3")
	content := "1\n00:00:01,000 --> 00:00:03,000\nSRT line\n\n"
	if err := os.WriteFile(filepath.Join(dir, "song.srt"),
		[]byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	p := LocalLRCProvider{}
	lines, err := p.Fetch(context.Background(), library.Track{Path: songPath})
	if err != nil {
		t.Fatalf("Fetch error: %v", err)
	}
	if len(lines) == 0 || lines[0].Text != "SRT line" {
		t.Errorf("expected SRT line, got %v", lines)
	}
}

func TestFetch_NoLyrics(t *testing.T) {
	dir := t.TempDir()
	songPath := filepath.Join(dir, "song.mp3")

	p := LocalLRCProvider{}
	lines, err := p.Fetch(context.Background(), library.Track{Path: songPath})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lines != nil {
		t.Errorf("expected nil lines when no lyrics file exists, got %v", lines)
	}
}

func TestLoadUSLT_NonMP3(t *testing.T) {
	// loadUSLT should return nil for non-MP3 files without error.
	lines, err := loadUSLT("/some/file.flac")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lines != nil {
		t.Errorf("expected nil for non-MP3, got %v", lines)
	}
}

func TestLoadUSLT_MissingFile(t *testing.T) {
	// A path that doesn't exist should return nil, nil (treated as no lyrics).
	lines, err := loadUSLT("/nonexistent/song.mp3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lines != nil {
		t.Errorf("expected nil for missing file, got %v", lines)
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func parseLRCString(t *testing.T, content string) []Line {
	t.Helper()
	f := writeTempFile(t, content, ".lrc")
	lines, err := parseLRC(f)
	if err != nil {
		t.Fatalf("parseLRC error: %v", err)
	}
	return lines
}

func parseSRTString(t *testing.T, content string) []Line {
	t.Helper()
	f := writeTempFile(t, content, ".srt")
	lines, err := parseSRT(f)
	if err != nil {
		t.Fatalf("parseSRT error: %v", err)
	}
	return lines
}

func writeTempFile(t *testing.T, content, ext string) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*"+ext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func assertLines(t *testing.T, want, got []Line) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("line count: want %d, got %d\nwant: %v\ngot:  %v",
			len(want), len(got), want, got)
	}
	for i := range want {
		if got[i].Time != want[i].Time || got[i].Text != want[i].Text {
			t.Errorf("line[%d]: want %v, got %v", i, want[i], got[i])
		}
	}
}

func TestLoadUSLT_ReadsEmbeddedLyrics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "song.mp3")

	tag := id3v2.NewEmptyTag()
	tag.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{
		Encoding:          id3v2.EncodingUTF8,
		Language:          "eng",
		ContentDescriptor: "",
		Lyrics:            "First line\r\n\nSecond line\n",
	})
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := tag.WriteTo(f); err != nil {
		_ = f.Close()
		t.Fatalf("write tag: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// Direct loadUSLT.
	lines, err := loadUSLT(path)
	if err != nil {
		t.Fatalf("loadUSLT: %v", err)
	}
	want := []Line{{Time: 0, Text: "First line"}, {Time: 0, Text: "Second line"}}
	assertLines(t, want, lines)

	// Full provider path: no sibling .lrc/.srt, so it falls back to USLT.
	got, err := (LocalLRCProvider{}).Fetch(context.Background(), library.Track{Path: path})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	assertLines(t, want, got)
}

func TestLoadUSLT_EmptyLyrics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.mp3")

	tag := id3v2.NewEmptyTag()
	tag.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{
		Encoding:          id3v2.EncodingUTF8,
		Language:          "eng",
		ContentDescriptor: "",
		Lyrics:            "   \n\n",
	})
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := tag.WriteTo(f); err != nil {
		_ = f.Close()
		t.Fatalf("write tag: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	lines, err := loadUSLT(path)
	if err != nil {
		t.Fatalf("loadUSLT: %v", err)
	}
	if lines != nil {
		t.Errorf("expected nil for whitespace-only lyrics, got %v", lines)
	}
}

func TestPlainTextToLines(t *testing.T) {
	lines := PlainTextToLines("  first line \r\n\r\n\tsecond line\n\nthird\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %+v, want 3", lines)
	}
	want := []string{"first line", "second line", "third"}
	for i, w := range want {
		if lines[i].Text != w || lines[i].Time != 0 {
			t.Fatalf("line %d = %+v, want text %q at Time 0", i, lines[i], w)
		}
	}
	if got := PlainTextToLines("\n\n  \n"); len(got) != 0 {
		t.Fatalf("blank input = %+v, want none", got)
	}
}
