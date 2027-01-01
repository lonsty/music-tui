package library

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/bogem/id3v2/v2"
	"github.com/dhowden/tag"
)

func TestParseReplayGainDB(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"+3.2 dB", 3.2},
		{"-6.5dB", -6.5},
		{"-7.10 DB", -7.1},
		{"  +1.25 dB  ", 1.25},
		{"0", 0},
		{"", 0},
		{"dB", 0},
		{"abc", 0},
		{"NaN", 0},
		{"+Inf dB", 0},
		{"150 dB", MaxReplayGainDB},
		{"-150 dB", -MaxReplayGainDB},
	}
	for _, c := range cases {
		got := parseReplayGainDB(c.in)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("parseReplayGainDB(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// rawMeta is a fake tag.Metadata returning a fixed Raw map.
type rawMeta struct {
	raw map[string]interface{}
}

func (r rawMeta) Format() tag.Format          { return tag.VORBIS }
func (r rawMeta) FileType() tag.FileType      { return tag.FLAC }
func (r rawMeta) Title() string               { return "" }
func (r rawMeta) Album() string               { return "" }
func (r rawMeta) Artist() string              { return "" }
func (r rawMeta) AlbumArtist() string         { return "" }
func (r rawMeta) Composer() string            { return "" }
func (r rawMeta) Year() int                   { return 0 }
func (r rawMeta) Genre() string               { return "" }
func (r rawMeta) Track() (int, int)           { return 0, 0 }
func (r rawMeta) Disc() (int, int)            { return 0, 0 }
func (r rawMeta) Comment() string             { return "" }
func (r rawMeta) Lyrics() string              { return "" }
func (r rawMeta) Picture() *tag.Picture       { return nil }
func (r rawMeta) Raw() map[string]interface{} { return r.raw }

func TestReplayGainFromRawVorbis(t *testing.T) {
	track, album := replayGainFromRaw(rawMeta{raw: map[string]interface{}{
		"REPLAYGAIN_TRACK_GAIN": "+2.10 dB",
		"REPLAYGAIN_ALBUM_GAIN": "-1.25 dB",
		"title":                 "x",
	}})
	if math.Abs(track-2.1) > 1e-9 || math.Abs(album-(-1.25)) > 1e-9 {
		t.Fatalf("track/album = %v/%v, want 2.1/-1.25", track, album)
	}
	// Only track gain present; malformed album gain degrades to 0.
	track, album = replayGainFromRaw(rawMeta{raw: map[string]interface{}{
		"replaygain_track_gain": "-3.5 dB",
		"replaygain_album_gain": "bogus",
	}})
	if math.Abs(track-(-3.5)) > 1e-9 || album != 0 {
		t.Fatalf("track/album = %v/%v, want -3.5/0", track, album)
	}
	// Non-string values are ignored.
	track, album = replayGainFromRaw(rawMeta{raw: map[string]interface{}{
		"replaygain_track_gain": 42,
	}})
	if track != 0 || album != 0 {
		t.Fatalf("track/album = %v/%v, want 0/0", track, album)
	}
}

func TestReplayGainFromRawTXXX(t *testing.T) {
	track, album := replayGainFromRaw(rawMeta{raw: map[string]interface{}{
		"TXXX":   &tag.Comm{Description: "REPLAYGAIN_TRACK_GAIN", Text: "-6.50 dB"},
		"TXXX_0": &tag.Comm{Description: "replaygain_album_gain", Text: "+1 dB"},
		"TXXX_1": &tag.Comm{Description: "OTHER", Text: "9 dB"},
		"TXXX_2": "not a comm",
	}})
	if math.Abs(track-(-6.5)) > 1e-9 || math.Abs(album-1) > 1e-9 {
		t.Fatalf("track/album = %v/%v, want -6.5/1", track, album)
	}
	if tr, al := replayGainFromRaw(nil); tr != 0 || al != 0 {
		t.Fatalf("nil metadata = %v/%v, want 0/0", tr, al)
	}
}

func TestParseTrackReadsReplayGainMP3(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rg.mp3")
	tg := id3v2.NewEmptyTag()
	tg.SetTitle("Rated")
	tg.SetArtist("Tester")
	tg.AddUserDefinedTextFrame(id3v2.UserDefinedTextFrame{
		Encoding:    id3v2.EncodingUTF8,
		Description: "REPLAYGAIN_TRACK_GAIN",
		Value:       "-4.25 dB",
	})
	tg.AddUserDefinedTextFrame(id3v2.UserDefinedTextFrame{
		Encoding:    id3v2.EncodingUTF8,
		Description: "REPLAYGAIN_ALBUM_GAIN",
		Value:       "-2.5 dB",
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
	tr, err := ParseTrackWithCover(path, filepath.Join(dir, "covers"))
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if math.Abs(tr.ReplayGainDB-(-4.25)) > 1e-9 {
		t.Errorf("ReplayGainDB = %v, want -4.25", tr.ReplayGainDB)
	}
	if math.Abs(tr.ReplayAlbumGainDB-(-2.5)) > 1e-9 {
		t.Errorf("ReplayAlbumGainDB = %v, want -2.5", tr.ReplayAlbumGainDB)
	}
}

func TestParseTrackReplayGainAbsentIsZero(t *testing.T) {
	dir := t.TempDir()
	mp3 := writeTaggedMP3(t, dir, "plain.mp3", false)
	tr, err := ParseTrackWithCover(mp3, filepath.Join(dir, "covers"))
	if err != nil {
		t.Fatalf("ParseTrackWithCover: %v", err)
	}
	if tr.ReplayGainDB != 0 || tr.ReplayAlbumGainDB != 0 {
		t.Errorf("gains = %v/%v, want 0/0", tr.ReplayGainDB, tr.ReplayAlbumGainDB)
	}
}
