package lyrics

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	id3v2 "github.com/bogem/id3v2/v2"

	"github.com/lonsty/music-tui/internal/library"
)

func TestParseTimestampEdgeCases(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"00:01", time.Second, true},
		{"01:02.5", time.Minute + 2*time.Second + 500*time.Millisecond, true},
		{"01:02.1234", time.Minute + 2*time.Second + 123*time.Millisecond, true},
		{"00:00.000", 0, true},
		{"1:2.3", time.Minute + 2*time.Second + 300*time.Millisecond, true},
		{"ar:Artist", 0, false},
		{"ti:Song", 0, false},
		{"", 0, false},
		{"12", 0, false},
		{"ab:cd", 0, false},
		{"00:xx", 0, false},
		{"00:01.abc", 0, false},
	}
	for _, tt := range tests {
		got, ok := parseTimestamp(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("parseTimestamp(%q) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestParseSRTTimestampEdgeCases(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"00:01:02,300", time.Minute + 2*time.Second + 300*time.Millisecond, true},
		{"00:01:02.5", time.Minute + 2*time.Second + 500*time.Millisecond, true},
		{"01:00:00", time.Hour, true},
		{"00:00:01.1234", time.Second + 123*time.Millisecond, true},
		{"00:01", 0, false},
		{"aa:bb:cc", 0, false},
		{"00:01:xx", 0, false},
		{"00:01:02,xxx", 0, false},
	}
	for _, tt := range tests {
		got, ok := parseSRTTimestamp(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("parseSRTTimestamp(%q) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestParseLRCReaderMetadataOnlyAndEmpty(t *testing.T) {
	if lines, err := parseLRCReader(strings.NewReader("")); err != nil || lines != nil {
		t.Fatalf("empty reader = (%v, %v), want (nil, nil)", lines, err)
	}
	lines := parseLRCString(t, "[ar:Someone]\n[ti:Title]\n[by:me]\n")
	if lines != nil {
		t.Fatalf("metadata-only LRC = %v, want nil", lines)
	}
}

func TestParseLRCOffsetMsEdgeCases(t *testing.T) {
	tests := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"0", 0, true},
		{"+0", 0, true},
		{"-0", 0, true},
		{"500", 500, true},
		{"+500", 500, true},
		{"-500", -500, true},
		{" 250 ", 250, true},
		{"+0075", 75, true},
		{"86400000", 86400000, true},
		{"999999999999", 86400000, true},
		{"-999999999999", -86400000, true},
		{"", 0, false},
		{"+", 0, false},
		{"-", 0, false},
		{"abc", 0, false},
		{"1.5", 0, false},
		{"+5x", 0, false},
		{"--5", 0, false},
		{"++5", 0, false},
	}
	for _, tt := range tests {
		got, ok := parseLRCOffsetMs(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("parseLRCOffsetMs(%q) = (%d, %v), want (%d, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestLRCOffsetLineEdgeCases(t *testing.T) {
	tests := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"[offset:+500]", 500, true},
		{"[offset:-500]", -500, true},
		{"[OFFSET:250]", 250, true},
		{"[ offset: 250 ]", 250, true},
		{"[offset:bad]", 0, true},
		{"[offset:]", 0, true},
		{"[offset:+500]text", 0, false},
		{"[offset:+500][00:01.00]text", 0, false},
		{"[ar:Artist]", 0, false},
		{"[offset:+500", 0, false},
		{"[", 0, false},
		{"", 0, false},
		{"offset:+500]", 0, false},
	}
	for _, tt := range tests {
		got, ok := lrcOffsetLine(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("lrcOffsetLine(%q) = (%d, %v), want (%d, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestParseLRCReaderOffsetTagWithCRLF(t *testing.T) {
	content := "[offset:+250]\r\n[00:01.00]One\r\n[00:02.00]Two\r\n"
	lines := ParseLRCString(content)
	if len(lines) != 2 || lines[0].Time != 750*time.Millisecond || lines[1].Time != 1750*time.Millisecond {
		t.Fatalf("lines = %v", lines)
	}
}

func TestParseSRTIgnoresOffsetTag(t *testing.T) {
	content := "1\n00:00:01,000 --> 00:00:02,000\nLine\n\n"
	lines := parseSRTString(t, content)
	if len(lines) != 1 || lines[0].Time != time.Second {
		t.Fatalf("lines = %v", lines)
	}
}

func TestParseLRCLineMalformedBracket(t *testing.T) {
	lines, plain := parseLRCLine("[unclosed bracket text")
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want none", lines)
	}
	if plain != "[unclosed bracket text" {
		t.Fatalf("plain = %q, want raw text", plain)
	}
}

func TestStripHTMLTagsEdgeCases(t *testing.T) {
	if got := stripHTMLTags("<b>Hello</b> <i>world</i>"); got != "Hello world" {
		t.Errorf("strip = %q", got)
	}
	if got := stripHTMLTags("unclosed <tag"); got != "unclosed <tag" {
		t.Errorf("unclosed = %q", got)
	}
	if got := stripHTMLTags("<no-close"); got != "<no-close" {
		t.Errorf("trailing open = %q", got)
	}
	if got := stripHTMLTags("plain"); got != "plain" {
		t.Errorf("plain = %q", got)
	}
}

func TestParseSRTMalformedBlocks(t *testing.T) {
	content := "not-a-number\n\n" +
		"1\n" +
		"bad timestamp line\n" +
		"\n" +
		"2\n" +
		"00:00:01,000 --> 00:00:02,000\n" +
		"<b>Hello</b>\n" +
		"world\n\n" +
		"3\n" +
		"00:00:03,000 --> 00:00:04,000\n" +
		"trailing line without blank"
	lines := parseSRTString(t, content)
	if len(lines) != 2 {
		t.Fatalf("lines = %v, want 2", lines)
	}
	if lines[0].Time != time.Second || lines[0].Text != "Hello world" {
		t.Errorf("lines[0] = %v", lines[0])
	}
	if lines[1].Time != 3*time.Second || lines[1].Text != "trailing line without blank" {
		t.Errorf("lines[1] = %v", lines[1])
	}
}

func TestCachedProviderCorruptCacheRefetches(t *testing.T) {
	dir := t.TempDir()
	track := library.Track{ID: "corrupt"}
	path := filepath.Join(dir, cacheKey(track)+".json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	stub := &stubProvider{lines: []Line{{Time: time.Second, Text: "fresh"}}}
	cp := NewCachedProvider(stub, dir)
	lines, err := cp.Fetch(context.Background(), track)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(lines) != 1 || lines[0].Text != "fresh" || stub.calls != 1 {
		t.Fatalf("lines=%v calls=%d, want fresh once", lines, stub.calls)
	}
}

func TestCachedProviderNegativeCacheNotExpired(t *testing.T) {
	dir := t.TempDir()
	track := library.Track{ID: "neg"}
	path := filepath.Join(dir, cacheKey(track)+".json")
	if err := os.WriteFile(path, []byte(`{"fetched_at":`+fmt.Sprint(time.Now().Unix())+`}`), 0o644); err != nil {
		t.Fatal(err)
	}
	stub := &stubProvider{lines: []Line{{Text: "should not fetch"}}}
	lines, err := NewCachedProvider(stub, dir).Fetch(context.Background(), track)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if lines != nil || stub.calls != 0 {
		t.Fatalf("lines=%v calls=%d, want negative cache hit", lines, stub.calls)
	}
}

func TestLoadUSLTValidTagWithoutUSLT(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain.mp3")
	tag := id3v2.NewEmptyTag()
	tag.SetTitle("No lyrics")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tag.WriteTo(f); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	lines, err := loadUSLT(path)
	if err != nil || lines != nil {
		t.Fatalf("loadUSLT = (%v, %v), want (nil, nil)", lines, err)
	}
}

func TestParseUTF8BOMLyrics(t *testing.T) {
	lrc := "\ufeff[00:01.00]first line\n[00:05.00]second line"
	lines := ParseLRCString(lrc)
	if len(lines) != 2 {
		t.Fatalf("BOM LRC lines = %d, want 2: %+v", len(lines), lines)
	}
	if lines[0].Text != "first line" || lines[0].Time != time.Second {
		t.Fatalf("BOM LRC first line = %+v, want timed first line", lines[0])
	}

	srt := "\ufeff1\n00:00:01,000 --> 00:00:02,000\nfirst subtitle\n\n2\n00:00:03,000 --> 00:00:04,000\nsecond subtitle\n"
	f, err := os.CreateTemp(t.TempDir(), "bom*.srt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(srt); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	slines, err := parseSRT(f)
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if len(slines) != 2 || slines[0].Text != "first subtitle" {
		t.Fatalf("BOM SRT lines = %+v, want first block parsed", slines)
	}

	// A zero-width no-break space in the middle of a line is preserved.
	if got := stripUTF8BOM("mid\ufeffline"); got != "mid\ufeffline" {
		t.Fatalf("stripUTF8BOM altered middle text: %q", got)
	}
	if got := stripUTF8BOM("\ufeffabc"); got != "abc" {
		t.Fatalf("stripUTF8BOM = %q, want abc", got)
	}
}
