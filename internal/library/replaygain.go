package library

import (
	"math"
	"strconv"
	"strings"

	"github.com/dhowden/tag"
)

// MaxReplayGainDB bounds parsed ReplayGain tags (values beyond it are clamped).
const MaxReplayGainDB = 100.0

// parseReplayGainDB parses a ReplayGain tag value such as "+3.20 dB", "-6.5dB"
// or "0" into decibels.  Surrounding whitespace and an optional case-insensitive
// "dB" suffix are accepted; empty or malformed values return 0.  The result is
// clamped to ±MaxReplayGainDB.
func parseReplayGainDB(s string) float64 {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && strings.EqualFold(s[len(s)-2:], "db") {
		s = strings.TrimSpace(s[:len(s)-2])
	}
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v > MaxReplayGainDB {
		v = MaxReplayGainDB
	} else if v < -MaxReplayGainDB {
		v = -MaxReplayGainDB
	}
	return v
}

// replayGainFromRaw extracts the track and album ReplayGain gains (dB) from a
// tag.Metadata Raw map.  Vorbis Comment keys are lower-cased
// ("replaygain_track_gain"); ID3v2 TXXX frames appear as "*tag.Comm" values
// keyed "TXXX", "TXXX_0", ... with the description naming the field.
func replayGainFromRaw(m tag.Metadata) (trackDB, albumDB float64) {
	if m == nil {
		return 0, 0
	}
	raw := m.Raw()
	for k, v := range raw {
		lk := strings.ToLower(k)
		if lk == "replaygain_track_gain" || lk == "replaygain_album_gain" {
			s, ok := v.(string)
			if !ok {
				continue
			}
			g := parseReplayGainDB(s)
			if lk == "replaygain_track_gain" {
				trackDB = g
			} else {
				albumDB = g
			}
			continue
		}
		if strings.HasPrefix(lk, "txxx") {
			comm, ok := v.(*tag.Comm)
			if !ok || comm == nil {
				continue
			}
			switch strings.ToUpper(strings.TrimSpace(comm.Description)) {
			case "REPLAYGAIN_TRACK_GAIN":
				trackDB = parseReplayGainDB(comm.Text)
			case "REPLAYGAIN_ALBUM_GAIN":
				albumDB = parseReplayGainDB(comm.Text)
			}
		}
	}
	return trackDB, albumDB
}
