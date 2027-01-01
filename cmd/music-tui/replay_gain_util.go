package main

import (
	"fmt"
	"strconv"
)

// formatReplayGainDB renders a dB gain with up to two decimals and no
// trailing zeros ("-6.5", "2", "1.25").
func formatReplayGainDB(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// replayGainText formats the --track-info Replay gain value: "<track> dB /
// <album> dB", omitting a side that is zero.  Both zero yields "".
func replayGainText(trackDB, albumDB float64) string {
	if trackDB == 0 && albumDB == 0 {
		return ""
	}
	if trackDB != 0 && albumDB != 0 {
		return fmt.Sprintf("%s dB / %s dB", formatReplayGainDB(trackDB), formatReplayGainDB(albumDB))
	}
	if trackDB != 0 {
		return fmt.Sprintf("%s dB", formatReplayGainDB(trackDB))
	}
	return fmt.Sprintf("%s dB", formatReplayGainDB(albumDB))
}

// formatClockMs renders a millisecond offset as m:ss below one hour or
// h:mm:ss otherwise (e.g. "0:42", "1:02:03").
func formatClockMs(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	total := ms / 1000
	h := total / 3600
	m := (total % 3600) / 60
	sec := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%d:%02d", m, sec)
}
