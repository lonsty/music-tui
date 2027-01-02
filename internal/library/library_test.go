package library

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	id3v2 "github.com/bogem/id3v2/v2"
)

func TestIsSupportedAudio(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"song.mp3", true},
		{"song.MP3", true},
		{"song.flac", true},
		{"song.wav", true},
		{"song.wave", true},
		{"song.ogg", true},
		{"song.oga", true},
		{"song.m4a", false},
		{"song.txt", false},
		{"noext", false},
	}
	for _, tt := range tests {
		if got := IsSupportedAudio(tt.path); got != tt.want {
			t.Errorf("IsSupportedAudio(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestQualityOf(t *testing.T) {
	tests := []struct {
		format string
		want   int
	}{
		{"FLAC", 40},
		{"flac", 40},
		{"WAV", 30},
		{"OGG", 20},
		{"MP3", 10},
		{"m4a", 0},
		{"", 0},
	}
	for _, tt := range tests {
		if got := QualityOf(tt.format); got != tt.want {
			t.Errorf("QualityOf(%q) = %d, want %d", tt.format, got, tt.want)
		}
	}
	// Lossless formats must outrank lossy ones: the format-preference filter
	// relies on this ordering.
	if QualityOf("FLAC") <= QualityOf("MP3") {
		t.Fatal("FLAC must score above MP3")
	}
}

func TestTrackDisplayFallbacks(t *testing.T) {
	full := &Track{
		Title:       "Title",
		Artist:      "Artist",
		AlbumArtist: "AlbumArtist",
		Path:        "/music/song.flac",
		FileFormat:  "FLAC",
	}
	if got := full.DisplayTitle(); got != "Title" {
		t.Errorf("DisplayTitle = %q, want Title", got)
	}
	if got := full.DisplayArtist(); got != "Artist" {
		t.Errorf("DisplayArtist = %q, want Artist", got)
	}
	if got := full.DisplayAlbumArtist(); got != "AlbumArtist" {
		t.Errorf("DisplayAlbumArtist = %q, want AlbumArtist", got)
	}
	if got := full.Format(); got != "FLAC" {
		t.Errorf("Format = %q, want FLAC", got)
	}

	bare := &Track{Path: "/music/No Tags/07 - Untitled.mp3"}
	if got := bare.DisplayTitle(); got != "07 - Untitled" {
		t.Errorf("DisplayTitle fallback = %q, want filename without extension", got)
	}
	if got := bare.DisplayArtist(); got != "Unknown Artist" {
		t.Errorf("DisplayArtist fallback = %q, want Unknown Artist", got)
	}
	if got := bare.DisplayAlbumArtist(); got != "Unknown Artist" {
		t.Errorf("DisplayAlbumArtist fallback = %q, want Unknown Artist", got)
	}
	if got := bare.Format(); got != "MP3" {
		t.Errorf("Format fallback = %q, want MP3", got)
	}

	// AlbumArtist falls back to Artist before the unknown sentinel.
	partial := &Track{Artist: "Artist", Path: "/music/x.flac"}
	if got := partial.DisplayAlbumArtist(); got != "Artist" {
		t.Errorf("DisplayAlbumArtist fallback = %q, want Artist", got)
	}
}

func TestSortByArtistAlbum(t *testing.T) {
	tracks := []Track{
		{ID: "beta", Artist: "Beta", Year: "2001", Album: "b", TrackNumber: "2"},
		{ID: "alpha10", AlbumArtist: "alpha", Year: "2000", Album: "a", TrackNumber: "10"},
		{ID: "alpha2", AlbumArtist: "alpha", Year: "2000", Album: "a", TrackNumber: "2"},
		{ID: "zeta", AlbumArtist: "Zeta", Album: "z", TrackNumber: "1"},
		{ID: "alpha1999", AlbumArtist: "alpha", Year: "1999", Album: "a", TrackNumber: "3/12"},
	}
	SortByArtistAlbum(tracks)

	want := []string{"alpha1999", "alpha2", "alpha10", "beta", "zeta"}
	for i, id := range want {
		if tracks[i].ID != id {
			got := make([]string, len(tracks))
			for j := range tracks {
				got[j] = tracks[j].ID
			}
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestNormaliseYear(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"2003", 2003},
		{" 2003 ", 2003},
		{"2003-01-15", 2003},
		{"", 0},
		{"unknown", 0},
	}
	for _, tt := range tests {
		if got := normaliseYear(tt.in); got != tt.want {
			t.Errorf("normaliseYear(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestTrackNum(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"3", 3},
		{"3/12", 3},
		{" 7 / 9 ", 7},
		{"", 0},
		{"A1", 0},
	}
	for _, tt := range tests {
		if got := trackNum(tt.in); got != tt.want {
			t.Errorf("trackNum(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

// TestParseTrackWithCoverGracefulDegradation covers files whose tags and audio
// frames are both unreadable: the track must still be returned with path,
// format and a stable ID rather than failing the whole scan.
func TestParseTrackWithCoverGracefulDegradation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Untagged.mp3")
	if err := os.WriteFile(path, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	coverDir := filepath.Join(dir, "covers")
	if err := os.MkdirAll(coverDir, 0o755); err != nil {
		t.Fatal(err)
	}

	track, err := ParseTrackWithCover(path, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.Path != path {
		t.Errorf("Path = %q, want %q", track.Path, path)
	}
	if track.FileFormat != "MP3" {
		t.Errorf("FileFormat = %q, want MP3", track.FileFormat)
	}
	if track.ID == "" {
		t.Error("ID must be derived from the path")
	}
	if track.CoverPath != "" {
		t.Errorf("CoverPath = %q, want empty when no cover exists", track.CoverPath)
	}

	// The ID is stable across parses of the same path.
	again, err := ParseTrackWithCover(path, "")
	if err != nil {
		t.Fatalf("second ParseTrackWithCover: %v", err)
	}
	if again.ID != track.ID {
		t.Errorf("ID changed between parses: %q vs %q", track.ID, again.ID)
	}
}

// writeTaggedMP3 writes an ID3v2 tag with metadata, USLT lyrics and an APIC
// picture followed by a few dummy bytes (so the file is not a valid MPEG
// stream; duration parsing degrades to 0).  It returns the file path.
func writeTaggedMP3(t *testing.T, dir, name string, withCover bool) string {
	t.Helper()
	tag := id3v2.NewEmptyTag()
	tag.SetTitle("Blue in Green")
	tag.SetArtist("Miles Davis")
	tag.SetAlbum("Kind of Blue")
	tag.SetYear("1959")
	tag.SetGenre("Jazz")
	tag.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{
		Encoding:          id3v2.EncodingUTF8,
		Language:          "eng",
		ContentDescriptor: "",
		Lyrics:            "First lyric line\n\nSecond lyric line\n",
	})
	if withCover {
		tag.AddAttachedPicture(id3v2.PictureFrame{
			Encoding:    id3v2.EncodingUTF8,
			MimeType:    "image/jpeg",
			PictureType: id3v2.PTFrontCover,
			Description: "cover",
			Picture:     []byte("\xff\xd8\xff\xe0fake-jpeg"),
		})
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	if _, err := tag.WriteTo(f); err != nil {
		_ = f.Close()
		t.Fatalf("write tag: %v", err)
	}
	if _, err := f.Write([]byte("dummy audio payload")); err != nil {
		_ = f.Close()
		t.Fatalf("write payload: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return path
}

func TestParseTrackWithCoverReadsTags(t *testing.T) {
	dir := t.TempDir()
	mp3 := writeTaggedMP3(t, dir, "song.mp3", false)

	track, err := ParseTrackWithCover(mp3, filepath.Join(dir, "covers"))
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.Title != "Blue in Green" {
		t.Errorf("Title = %q", track.Title)
	}
	if track.Artist != "Miles Davis" {
		t.Errorf("Artist = %q", track.Artist)
	}
	if track.Album != "Kind of Blue" {
		t.Errorf("Album = %q", track.Album)
	}
	if track.Year != "1959" {
		t.Errorf("Year = %q", track.Year)
	}
	if track.Genre != "Jazz" {
		t.Errorf("Genre = %q", track.Genre)
	}
	if track.FileFormat != "MP3" {
		t.Errorf("FileFormat = %q", track.FileFormat)
	}
	if track.Comment != "" {
		t.Errorf("Comment = %q, want empty without a COMM tag (embedded lyrics must not fill it)", track.Comment)
	}
	if track.CoverPath != "" {
		t.Errorf("CoverPath = %q, want empty without APIC", track.CoverPath)
	}
}

// TestParseTrackCommentTagSeparateFromLyrics verifies that the track comment
// comes from the COMM tag and that embedded USLT lyrics never leak into it.
func TestParseTrackCommentTagSeparateFromLyrics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "comment.mp3")
	tg := id3v2.NewEmptyTag()
	tg.SetTitle("So What")
	tg.SetArtist("Miles Davis")
	tg.AddCommentFrame(id3v2.CommentFrame{
		Encoding:    id3v2.EncodingUTF8,
		Language:    "eng",
		Description: "",
		Text:        "Mono pressing remaster",
	})
	tg.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{
		Encoding:          id3v2.EncodingUTF8,
		Language:          "eng",
		ContentDescriptor: "",
		Lyrics:            "[00:01.00]lyric line",
	})
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tg.WriteTo(f); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("dummy audio payload")); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	track, err := ParseTrackWithCover(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if track.Comment != "Mono pressing remaster" {
		t.Fatalf("Comment = %q, want COMM tag text", track.Comment)
	}
	if strings.Contains(track.Comment, "lyric line") {
		t.Fatalf("Comment = %q leaked embedded lyrics", track.Comment)
	}
}

func TestParseTrackWithCoverWritesCoverCache(t *testing.T) {
	dir := t.TempDir()
	coverDir := filepath.Join(dir, "covers")
	if err := os.MkdirAll(coverDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mp3 := writeTaggedMP3(t, dir, "with-cover.mp3", true)

	track, err := ParseTrackWithCover(mp3, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.CoverPath == "" {
		t.Fatal("CoverPath is empty, want cached cover file")
	}
	if filepath.Dir(track.CoverPath) != coverDir {
		t.Errorf("CoverPath dir = %q, want %q", filepath.Dir(track.CoverPath), coverDir)
	}
	if len(track.CoverArt) != 0 {
		t.Errorf("CoverArt should be released after caching, got %d bytes", len(track.CoverArt))
	}
	data, err := os.ReadFile(track.CoverPath)
	if err != nil {
		t.Fatalf("read cached cover: %v", err)
	}
	if string(data) != "\xff\xd8\xff\xe0fake-jpeg" {
		t.Errorf("cached cover bytes = %q", data)
	}

	// Without a cover cache directory the bytes stay in memory and no file
	// is written.
	noCoverDir, err := ParseTrackWithCover(mp3, "")
	if err != nil {
		t.Fatalf("ParseTrackWithCover(no cover dir): %v", err)
	}
	if len(noCoverDir.CoverArt) == 0 {
		t.Error("CoverArt should stay in memory when coverCacheDir is empty")
	}
	if noCoverDir.CoverPath != "" {
		t.Errorf("CoverPath = %q, want empty without cache dir", noCoverDir.CoverPath)
	}
}

func TestSidecarCoverFallback(t *testing.T) {
	dir := t.TempDir()
	coverDir := filepath.Join(dir, "covers")
	if err := os.MkdirAll(coverDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Embedded cover still wins over a directory cover file.
	withEmbedded := writeTaggedMP3(t, dir, "embedded.mp3", true)
	if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), []byte("sidecar"), 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err := ParseTrackWithCover(withEmbedded, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover(embedded): %v", err)
	}
	if data, err := os.ReadFile(tr.CoverPath); err != nil || string(data) != "\xff\xd8\xff\xe0fake-jpeg" {
		t.Fatalf("embedded cover data = %q, %v", data, err)
	}
	// A track without embedded art picks up folder.jpg (case-insensitive match
	// and priority: cover.jpg outranks folder.jpg).
	plain := filepath.Join(dir, "plain.mp3")
	if err := os.WriteFile(plain, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err = ParseTrackWithCover(plain, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover(plain): %v", err)
	}
	if tr.CoverPath == "" {
		t.Fatal("expected sidecar cover to be cached")
	}
	if data, _ := os.ReadFile(tr.CoverPath); string(data) != "sidecar" {
		t.Fatalf("sidecar cover data = %q, want cover.jpg", data)
	}
	// Only Cover.PNG and folder.jpg present: cover outranks folder regardless of case.
	dir2 := t.TempDir()
	other := filepath.Join(dir2, "song.mp3")
	if err := os.WriteFile(other, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir2, "Cover.PNG"), []byte("png-cover"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir2, "folder.jpg"), []byte("folder"), 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err = ParseTrackWithCover(other, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover(priority): %v", err)
	}
	if data, _ := os.ReadFile(tr.CoverPath); string(data) != "png-cover" {
		t.Fatalf("priority cover data = %q, want Cover.PNG", data)
	}
	// No cover at all: path stays empty.
	dir3 := t.TempDir()
	none := filepath.Join(dir3, "bare.flac")
	if err := os.WriteFile(none, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	tr, err = ParseTrackWithCover(none, coverDir)
	if err != nil {
		t.Fatalf("ParseTrackWithCover(none): %v", err)
	}
	if tr.CoverPath != "" {
		t.Fatalf("CoverPath = %q, want empty without any cover", tr.CoverPath)
	}
}

// writeTestWAV writes a minimal valid 16-bit mono PCM WAV file with the given
// number of samples at sampleRate Hz.
func writeTestWAV(t *testing.T, path string, samples, sampleRate int) {
	t.Helper()
	const (
		channels   = 1
		bitsPer    = 16
		blockAlign = channels * bitsPer / 8
	)
	dataSize := samples * blockAlign
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+dataSize))
	b.WriteString("WAVE")
	b.WriteString("fmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&b, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate*blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(bitsPer))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(dataSize))
	for i := 0; i < samples; i++ {
		_ = binary.Write(&b, binary.LittleEndian, int16(0))
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatalf("write wav: %v", err)
	}
}

func TestParseTrackWithCoverReadsFileSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sized.wav")
	writeTestWAV(t, path, 800, 8000)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	track, err := ParseTrackWithCover(path, "")
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.Size != info.Size() || track.Size == 0 {
		t.Fatalf("Size = %d, want %d", track.Size, info.Size())
	}
}

func TestParseTrackWithCoverReadsAudioProperties(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stereo.wav")
	writeTestWAV(t, path, 8000, 8000)
	track, err := ParseTrackWithCover(path, "")
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.SampleRate != 8000 || track.Channels != 1 || track.BitsPerSample != 16 {
		t.Fatalf("audio properties = (%d,%d,%d), want (8000,1,16)", track.SampleRate, track.Channels, track.BitsPerSample)
	}
	// Corrupt audio: properties stay zero.
	bad := filepath.Join(dir, "broken.mp3")
	if err := os.WriteFile(bad, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	bt, err := ParseTrackWithCover(bad, "")
	if err != nil {
		t.Fatalf("ParseTrackWithCover(bad): %v", err)
	}
	if bt.SampleRate != 0 || bt.Channels != 0 || bt.BitsPerSample != 0 {
		t.Fatalf("broken audio properties = (%d,%d,%d), want zeros", bt.SampleRate, bt.Channels, bt.BitsPerSample)
	}
}

func TestParseTrackWithCoverReadsWAVDuration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Ambient Track.wav")
	// 1.5 s at 8000 Hz = 12000 samples.
	writeTestWAV(t, path, 12000, 8000)

	track, err := ParseTrackWithCover(path, "")
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if track.FileFormat != "WAV" {
		t.Errorf("FileFormat = %q, want WAV", track.FileFormat)
	}
	if want := 1500 * time.Millisecond; track.Duration < want-2*time.Millisecond || track.Duration > want+2*time.Millisecond {
		t.Errorf("Duration = %v, want ~%v", track.Duration, want)
	}
	if track.Title != "" {
		t.Errorf("Title = %q, want empty without tag", track.Title)
	}
	if got := track.DisplayTitle(); got != "Ambient Track" {
		t.Errorf("DisplayTitle = %q, want filename fallback", got)
	}
	if track.ID == "" {
		t.Error("ID is empty")
	}
}

func TestSortByArtistAlbumMatchesSQLEmptyKeys(t *testing.T) {
	tracks := []Track{
		{ID: "untagged", Path: "/7.mp3"},
		{ID: "unicode", Artist: "Élodie", Album: "Z", Title: "Éclair"},
		{ID: "ascii", Artist: "Zed", Album: "A", Title: "Plain"},
	}
	SortByArtistAlbum(tracks)
	// Empty artist sorts first (empty key), then Zed, then Élodie (É > Z in
	// byte order and SQLite LOWER does not fold it).
	want := []string{"untagged", "ascii", "unicode"}
	for i, id := range want {
		if tracks[i].ID != id {
			got := make([]string, len(tracks))
			for j := range tracks {
				got[j] = tracks[j].ID
			}
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestFoldASCII(t *testing.T) {
	cases := map[string]string{
		"":        "",
		"ABC":     "abc",
		"abc":     "abc",
		"AbC-dEf": "abc-def",
		"Élodie":  "Élodie", // non-ASCII untouched, like SQLite LOWER
	}
	for in, want := range cases {
		if got := foldASCII(in); got != want {
			t.Errorf("foldASCII(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSanitizeDisplayText(t *testing.T) {
	cases := map[string]string{
		"Normal Title":      "Normal Title",
		"  padded  title  ": "padded  title",
		"Line1\nLine2":      "Line1 Line2",
		"Tab\tSeparated":    "Tab Separated",
		"CR\r\nNew":         "CR New",
		"A  B":              "A  B",
		"":                  "",
		"\n\t  ":            "",
	}
	for in, want := range cases {
		if got := SanitizeDisplayText(in); got != want {
			t.Errorf("SanitizeDisplayText(%q) = %q, want %q", in, got, want)
		}
	}
	tr := Track{Title: "Line1\nLine2", Artist: "Art\nist", AlbumArtist: "Alb\tArt"}
	if tr.DisplayTitle() != "Line1 Line2" || tr.DisplayArtist() != "Art ist" || tr.DisplayAlbumArtist() != "Alb Art" {
		t.Errorf("display methods not sanitized: %q %q %q", tr.DisplayTitle(), tr.DisplayArtist(), tr.DisplayAlbumArtist())
	}
}

func TestSortByArtistAlbumMatchesOldComparator(t *testing.T) {
	oldLess := func(a, b *Track) bool {
		aa, ba := sortArtistKey(a), sortArtistKey(b)
		if aa != ba {
			return aa < ba
		}
		ay, by := normaliseYear(a.Year), normaliseYear(b.Year)
		if ay != by {
			if ay == 0 {
				return false
			}
			if by == 0 {
				return true
			}
			return ay < by
		}
		alb, blb := foldASCII(a.Album), foldASCII(b.Album)
		if alb != blb {
			return alb < blb
		}
		at, bt := trackNum(a.TrackNumber), trackNum(b.TrackNumber)
		if at != bt {
			if at == 0 {
				return false
			}
			if bt == 0 {
				return true
			}
			return at < bt
		}
		return foldASCII(a.Title) < foldASCII(b.Title)
	}

	artists := []string{"", "Adele", "adele", "Beta", "Élodie", "Zed"}
	albums := []string{"", "Alpha", "alpha", "Beta"}
	years := []string{"", "1999", "2000", "2000-05-01", "unknown"}
	tracks := []string{"", "1", "2", "10", "3/12", "x"}
	titles := []string{"", "One", "one", "Two"}
	var list []Track
	idx := 0
	for _, ar := range artists {
		for _, al := range albums {
			for _, yr := range years {
				for _, tn := range tracks {
					for _, ti := range titles {
						if idx%7 != 0 {
							idx++
							continue
						}
						list = append(list, Track{
							ID:          fmt.Sprintf("t%d", idx),
							Artist:      ar,
							Album:       al,
							Year:        yr,
							TrackNumber: tn,
							Title:       ti,
						})
						idx++
					}
				}
			}
		}
	}
	want := append([]Track(nil), list...)
	sort.SliceStable(want, func(i, j int) bool { return oldLess(&want[i], &want[j]) })

	got := append([]Track(nil), list...)
	SortByArtistAlbum(got)
	for i := range want {
		if got[i].ID != want[i].ID {
			t.Fatalf("order mismatch at %d: got %s want %s", i, got[i].ID, want[i].ID)
		}
	}
}

func BenchmarkSortByArtistAlbum10KSorted(b *testing.B) {
	base := make([]Track, 10000)
	for i := range base {
		base[i] = Track{
			ID:          fmt.Sprintf("id-%d", i),
			Title:       fmt.Sprintf("Track %d", i),
			Artist:      fmt.Sprintf("Artist %d", i/20),
			AlbumArtist: fmt.Sprintf("Artist %d", i/20),
			Album:       fmt.Sprintf("Album %d", i/100),
			Year:        "2000",
			TrackNumber: "1",
			Duration:    3 * time.Minute,
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tracks := append([]Track(nil), base...)
		SortByArtistAlbum(tracks)
	}
}

func BenchmarkSortByArtistAlbum10K(b *testing.B) {
	base := make([]Track, 10000)
	for i := range base {
		base[i] = Track{
			ID:          fmt.Sprintf("id-%d", i),
			Title:       fmt.Sprintf("Track %d", (i*7919)%10000),
			Artist:      fmt.Sprintf("Artist %d", i%250),
			AlbumArtist: fmt.Sprintf("Artist %d", i%250),
			Album:       fmt.Sprintf("Album %d", i%500),
			Year:        fmt.Sprintf("%d", 1980+(i%40)),
			TrackNumber: fmt.Sprintf("%d", i%20+1),
			Duration:    3 * time.Minute,
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tracks := append([]Track(nil), base...)
		SortByArtistAlbum(tracks)
	}
}

func TestKeyBufferFoldedCompareMatchesFoldASCII(t *testing.T) {
	samples := []string{"", "A", "a", "Z", "z", "AbC", "abc", "abc-dEf", "Élodie", "élodie", "É", "e", "Zed", "adele", "Adele", "album 1", "Album 10", "Album 2", "foo\x80bar", "Foo\x80Bar"}
	for _, a := range samples {
		if got := foldASCII(a); len(got) != len(a) {
			t.Fatalf("foldASCII(%q) changed length", a)
		}
		for _, b := range samples {
			var kb keyBuffer
			sa := kb.add(a)
			sb := kb.add(b)
			got := keyBufferCompare(kb.data, sa, sb)
			want := cmpString(foldASCII(a), foldASCII(b))
			if (got < 0) != (want < 0) || (got > 0) != (want > 0) || (got == 0) != (want == 0) {
				t.Fatalf("compare(%q,%q) = %d, want sign of %d", a, b, got, want)
			}
		}
	}
}

func BenchmarkSortByTitle10K(b *testing.B) {
	base := make([]Track, 10000)
	for i := range base {
		base[i] = Track{
			ID:          fmt.Sprintf("id-%d", i),
			Title:       fmt.Sprintf("Track %d", (i*7919)%10000),
			Artist:      fmt.Sprintf("Artist %d", i%250),
			AlbumArtist: fmt.Sprintf("Artist %d", i%250),
			Album:       fmt.Sprintf("Album %d", i%500),
			Year:        "2000",
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tracks := append([]Track(nil), base...)
		SortTracks(tracks, SortTitle)
	}
}
