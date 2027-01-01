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
