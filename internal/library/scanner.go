package library

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dhowden/tag"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
)

// ParseTrackWithCover reads metadata for a single audio file.
// If cover art is found and coverCacheDir is non-empty, the cover is written
// to coverCacheDir/<sha256(path)[:8]>.jpg and Track.CoverPath is set.
// Track.CoverArt is NOT populated (to avoid keeping large blobs in memory).
func ParseTrackWithCover(path, coverCacheDir string) (Track, error) {
	t, err := parseTrack(path)
	if err != nil {
		return t, err
	}

	// Write cover art to the cache directory if available.
	if len(t.CoverArt) > 0 && coverCacheDir != "" {
		h := sha256.Sum256([]byte(path))
		fname := fmt.Sprintf("%x.jpg", h[:8])
		coverPath := filepath.Join(coverCacheDir, fname)
		if werr := os.WriteFile(coverPath, t.CoverArt, 0o644); werr == nil {
			t.CoverPath = coverPath
		}
		t.CoverArt = nil // release memory
	}

	// Stable ID derived from path.
	h := sha256.Sum256([]byte(path))
	t.ID = fmt.Sprintf("%x", h[:8])

	return t, nil
}

// parseTrack reads metadata and audio duration from any supported audio file.
// CoverArt is populated in-memory; the caller decides whether to persist it.
//
// Metadata is read via github.com/dhowden/tag which supports the tag formats
// used by all supported audio containers:
//
//   - MP3:  ID3v1, ID3v2.2, ID3v2.3, ID3v2.4
//   - FLAC: Vorbis Comment (+ native FLAC metadata blocks)
//   - OGG:  Vorbis Comment
//   - WAV:  ID3v2 chunk (when present; WAV has no standard tag format)
func parseTrack(path string) (Track, error) {
	var title, artist, albumArtist, album, year, trackNum, genre, comment string
	var replayGainDB, replayAlbumGainDB float64
	var coverArt []byte

	if m, err := readTags(path); err == nil {
		title = m.Title()
		artist = m.Artist()
		album = m.Album()
		albumArtist = m.AlbumArtist()
		genre = m.Genre()

		if m.Year() != 0 {
			year = fmt.Sprintf("%d", m.Year())
		}

		if tn, _ := m.Track(); tn != 0 {
			trackNum = fmt.Sprintf("%d", tn)
		}

		// Comment — the human-readable comment tag (ID3 COMM / Vorbis
		// COMMENT).  Embedded lyrics (USLT / LYRICS) are a separate tag and
		// are loaded by the lyrics provider, not stored as the comment.
		comment = m.Comment()

		// Cover art — returns nil when no embedded picture is found.
		if pic := m.Picture(); pic != nil && len(pic.Data) > 0 {
			coverArt = make([]byte, len(pic.Data))
			copy(coverArt, pic.Data)
		}

		// ReplayGain (Vorbis Comment on FLAC/OGG, TXXX frames on MP3).
		replayGainDB, replayAlbumGainDB = replayGainFromRaw(m)
	}

	// Fall back to a cover image in the same directory when the file has no
	// embedded picture (cover.jpg / folder.png / front.jpg, case-insensitive).
	if len(coverArt) == 0 {
		coverArt = findSidecarCover(path)
	}

	// Derive the format from the file extension and store it explicitly so
	// the database can filter by format without parsing paths.
	ext := strings.ToLower(filepath.Ext(path))
	fileFormat := strings.ToUpper(strings.TrimPrefix(ext, "."))

	duration, sampleRate, channels, bitsPerSample := readDuration(path)
	var fileSize int64
	if info, err := os.Stat(path); err == nil {
		fileSize = info.Size()
	}

	return Track{
		ID:                path, // overwritten by ParseTrackWithCover
		Title:             title,
		Artist:            artist,
		AlbumArtist:       albumArtist,
		Album:             album,
		Year:              year,
		TrackNumber:       trackNum,
		Genre:             genre,
		Comment:           comment,
		Duration:          duration,
		SampleRate:        sampleRate,
		Channels:          channels,
		BitsPerSample:     bitsPerSample,
		Size:              fileSize,
		ReplayGainDB:      replayGainDB,
		ReplayAlbumGainDB: replayAlbumGainDB,
		FileFormat:        fileFormat,
		Path:              path,
		CoverArt:          coverArt,
	}, nil
}

// sidecarCoverNames lists the accepted directory cover file names in
// priority order; matching is case-insensitive.
var sidecarCoverNames = []string{
	"cover.jpg", "cover.jpeg", "cover.png",
	"folder.jpg", "folder.jpeg", "folder.png",
	"front.jpg", "front.jpeg", "front.png",
}

// findSidecarCover returns the bytes of the highest-priority cover image file
// in the directory containing audioPath, or nil when none exists or cannot be
// read.  Only the audio file's own directory is inspected.
func findSidecarCover(audioPath string) []byte {
	dir := filepath.Dir(audioPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	best := ""
	bestRank := len(sidecarCoverNames)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.ToLower(e.Name())
		for rank, cand := range sidecarCoverNames {
			if name == cand && rank < bestRank {
				best, bestRank = e.Name(), rank
				break
			}
		}
	}
	if best == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, best))
	if err != nil || len(data) == 0 {
		return nil
	}
	return data
}

// readTags opens path and reads audio tags using github.com/dhowden/tag.
// The caller must not close the returned Metadata; its internal file handle
// is closed when the function returns.
func readTags(path string) (tag.Metadata, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	m, err := tag.ReadFrom(f)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// ── Duration readers ──────────────────────────────────────────────────────────

// scannerDecoderFn is the signature for format-specific duration readers.
// It mirrors the decoderFn type in the audio package but is kept separate to
// avoid an import cycle (library → audio would be circular since audio already
// uses library types indirectly via the TUI layer).
type scannerDecoderFn func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error)

// scannerDecoders maps lower-case file extensions to their duration-decoder.
// This map must be kept in sync with audio.decoders in internal/audio/source.go.
var scannerDecoders = map[string]scannerDecoderFn{
	".mp3": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return mp3.Decode(r)
	},
	".flac": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return flac.Decode(r)
	},
	".wav": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return wav.Decode(r)
	},
	".wave": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return wav.Decode(r)
	},
	".ogg": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return vorbis.Decode(r)
	},
	".oga": func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) {
		return vorbis.Decode(r)
	},
}

// readDuration opens path, decodes enough of the stream to determine length
// and the audio properties (sample rate, channels, bits per sample).  All
// values are 0 on any error.
//
// The format is detected from the file extension via scannerDecoders.
// This function is intentionally separate from the tag-reading path so that
// a missing or malformed tag does not prevent the duration from being read.
func readDuration(path string) (time.Duration, int, int, int) {
	ext := strings.ToLower(filepath.Ext(path))
	dec, ok := scannerDecoders[ext]
	if !ok {
		return 0, 0, 0, 0
	}

	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0, 0
	}
	defer func() { _ = f.Close() }()

	streamer, format, err := dec(f)
	if err != nil {
		return 0, 0, 0, 0
	}
	defer func() { _ = streamer.Close() }()

	d := format.SampleRate.D(streamer.Len())
	return d, int(format.SampleRate), format.NumChannels, format.Precision * 8
}
