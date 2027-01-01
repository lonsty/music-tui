// Package library provides types and utilities for managing music tracks.
package library

import (
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Track represents a single music track with metadata.
// MaxRating is the highest valid star rating.  Ratings are stored on Track
// as integers in 0..MaxRating; 0 means unrated.
const MaxRating = 5

// NormalizeRating clamps r into the valid 0..MaxRating range.
func NormalizeRating(r int) int {
	if r < 0 {
		return 0
	}
	if r > MaxRating {
		return MaxRating
	}
	return r
}

type Track struct {
	ID          string
	Title       string
	Artist      string
	AlbumArtist string // TPE2 / ALBUMARTIST tag
	Album       string
	Year        string // TDRC / TYER tag (stored as string, e.g. "2003")
	TrackNumber string // TRCK tag (e.g. "3" or "3/12")
	Genre       string // TCON tag
	Comment     string // COMM tag
	Duration    time.Duration
	// SampleRate is the audio sample rate in Hz (0 when unknown).
	SampleRate int
	// Channels is the number of audio channels (0 when unknown).
	Channels int
	// BitsPerSample is the decoded precision in bits per sample (0 when unknown).
	BitsPerSample int
	// Size is the audio file size in bytes (0 when unknown).
	Size int64
	// Rating is the user-assigned star rating (0..5; 0 = unrated).
	Rating int
	// ReplayGainDB is the REPLAYGAIN_TRACK_GAIN tag in dB (0 when absent).
	ReplayGainDB float64
	// ReplayAlbumGainDB is the REPLAYGAIN_ALBUM_GAIN tag in dB (0 when absent).
	ReplayAlbumGainDB float64
	// FileFormat is the upper-case audio format string (e.g. "MP3", "FLAC").
	// It is stored in the database (migration v4) so queries can filter by
	// format without parsing file extensions.  Use the Format() method to
	// read this field; it falls back to deriving the value from Path when
	// FileFormat is empty (e.g. for tracks loaded from older DB versions).
	FileFormat string
	// Path is the local filesystem path; only set for local provider tracks.
	Path string
	// URL is the remote stream URL; only set for streaming provider tracks.
	URL string
	// ProviderID identifies the TrackProvider that owns this track (e.g. "local",
	// "netease").  It corresponds to the provider_id column in the database
	// Added in migration version 3 for
	// multi-source support; the legacy source INTEGER column is no longer used.
	ProviderID string
	// CoverArt holds the raw image bytes (JPEG or PNG) from the ID3 APIC frame.
	// Populated during in-memory scanning; nil when loaded from the database
	// (use CoverPath to lazy-load the cached file instead).
	CoverArt []byte
	// AddedAt is when the track first entered the local library (tracks.added_at).
	// Zero when unknown (e.g. tests or legacy rows without a timestamp).
	AddedAt time.Time
	// CoverPath is the filesystem path to the cached cover-art file written by
	// the scanner.  Empty when no cover art was found.
	CoverPath string
}

// SanitizeDisplayText normalizes text for single-line UI display: every
// control character (newlines, tabs, carriage returns and other C0/C1
// controls) becomes a space, runs of whitespace collapse to one space, and
// leading/trailing whitespace is trimmed.  Tag values with embedded newlines
// would otherwise wrap or split a list row and break the panel layout.
func SanitizeDisplayText(s string) string {
	// Printable-ASCII fast path: a single byte scan rejects control bytes and
	// non-ASCII runes (which need the Unicode path).  For the overwhelmingly
	// common already-trimmed printable-ASCII value the scan alone proves it is
	// clean, so no second trim pass runs (strings.Trim(s, " ") shares the
	// bound-tracking loop for the untrimmed case).
	for i := 0; i < len(s); i++ {
		if b := s[i]; b < 0x20 || b == 0x7f || b >= 0x80 {
			goto slow
		}
	}
	if len(s) == 0 || (s[0] != ' ' && s[len(s)-1] != ' ') {
		return s
	}
	return strings.Trim(s, " ")
slow:
	needsClean := false
	for _, r := range s {
		if unicode.IsControl(r) {
			needsClean = true
			break
		}
	}
	if !needsClean {
		// Still collapse multiple spaces only when control chars are present:
		// ordinary titles keep their spacing untouched.
		return strings.TrimSpace(s)
	}
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := true
	for _, r := range s {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	return strings.TrimSpace(b.String())
}

// DisplayTitle returns a human-readable title for the track.
// Falls back to the filename (without extension) if no title metadata is set.
func (t *Track) DisplayTitle() string {
	if t.Title != "" {
		return SanitizeDisplayText(t.Title)
	}
	base := filepath.Base(t.Path)
	ext := filepath.Ext(base)
	return SanitizeDisplayText(strings.TrimSuffix(base, ext))
}

// DisplayArtist returns the artist name, or "Unknown Artist" if empty.
func (t *Track) DisplayArtist() string {
	if t.Artist != "" {
		return SanitizeDisplayText(t.Artist)
	}
	return "Unknown Artist"
}

// DisplayAlbumArtist returns the album artist for sorting and display.
// Falls back to Artist, then "Unknown Artist".
func (t *Track) DisplayAlbumArtist() string {
	if t.AlbumArtist != "" {
		return SanitizeDisplayText(t.AlbumArtist)
	}
	if t.Artist != "" {
		return SanitizeDisplayText(t.Artist)
	}
	return "Unknown Artist"
}

// Format returns the upper-case audio format for the track (e.g. "MP3", "FLAC").
// It uses the stored FileFormat field when available, and falls back to
// deriving the value from the file extension in Path.  This ensures correct
// results for tracks loaded from older database versions that predate the
// migration that added the format column.
func (t *Track) Format() string {
	if t.FileFormat != "" {
		return t.FileFormat
	}
	ext := strings.TrimPrefix(filepath.Ext(t.Path), ".")
	return strings.ToUpper(ext)
}
