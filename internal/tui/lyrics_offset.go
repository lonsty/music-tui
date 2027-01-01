package tui

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

const (
	lyricsOffsetStep = 500 * time.Millisecond
	maxLyricsOffset  = 30 * time.Second
)

// lyricsOffsetStepPresets lists the selectable lyrics offset steps in order.
var lyricsOffsetStepPresets = [...]time.Duration{
	100 * time.Millisecond,
	250 * time.Millisecond,
	500 * time.Millisecond,
	1 * time.Second,
	2 * time.Second,
}

const (
	minLyricsOffsetStep = 50 * time.Millisecond
	maxLyricsOffsetStep = 5000 * time.Millisecond
)

// activeLyricsOffsetStepMs stores the configured lyrics offset step in
// milliseconds atomically (0 = default 500ms).
var activeLyricsOffsetStepMs atomic.Int64

// ActiveLyricsOffsetStep returns the step applied by lyrics.offset_earlier
// and lyrics.offset_later (default 500ms).
func ActiveLyricsOffsetStep() time.Duration {
	ms := activeLyricsOffsetStepMs.Load()
	if ms <= 0 {
		return lyricsOffsetStep
	}
	return time.Duration(ms) * time.Millisecond
}

// setLyricsOffsetStep stores d clamped to [50ms, 5000ms] as the active step.
func setLyricsOffsetStep(d time.Duration) {
	ms := d.Milliseconds()
	if ms < minLyricsOffsetStep.Milliseconds() {
		ms = lyricsOffsetStep.Milliseconds()
	}
	if ms < minLyricsOffsetStep.Milliseconds() {
		ms = minLyricsOffsetStep.Milliseconds()
	}
	if ms > maxLyricsOffsetStep.Milliseconds() {
		ms = maxLyricsOffsetStep.Milliseconds()
	}
	activeLyricsOffsetStepMs.Store(ms)
}

// parseLyricsOffsetStep converts a persisted milliseconds string back to a
// duration; empty or invalid values fall back to 500ms and out-of-range
// values clamp to [50ms, 5000ms].
func parseLyricsOffsetStep(s string) time.Duration {
	ms, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || ms <= 0 {
		return lyricsOffsetStep
	}
	if ms < minLyricsOffsetStep.Milliseconds() {
		ms = minLyricsOffsetStep.Milliseconds()
	}
	if ms > maxLyricsOffsetStep.Milliseconds() {
		ms = maxLyricsOffsetStep.Milliseconds()
	}
	return time.Duration(ms) * time.Millisecond
}

// lyricsOffsetStepKey renders d as the persisted milliseconds string ("500").
func lyricsOffsetStepKey(d time.Duration) string {
	return strconv.FormatInt(d.Milliseconds(), 10)
}

// lyricsOffsetStepLabel returns the short display label ("0.25s", "1.0s").
func lyricsOffsetStepLabel(d time.Duration) string {
	sec := d.Seconds()
	if sec == float64(int64(sec)) {
		return fmt.Sprintf("%.1fs", sec)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", sec), "0"), ".") + "s"
}

// cycleLyricsOffsetStep advances to the next preset (wrapping back to 0.1s),
// shows a status message and returns the new step.
func (a *App) cycleLyricsOffsetStep(now time.Time) time.Duration {
	cur := ActiveLyricsOffsetStep()
	next := lyricsOffsetStepPresets[0]
	for i, p := range lyricsOffsetStepPresets {
		if p == cur {
			next = lyricsOffsetStepPresets[(i+1)%len(lyricsOffsetStepPresets)]
			break
		}
	}
	setLyricsOffsetStep(next)
	a.statusMsg = fmt.Sprintf(T("lyrics_offset_step_status"), lyricsOffsetStepLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}

func lyricsOffsetKey(trackID string) string {
	return store.KeyLyricsOffsetPrefix + trackID
}

// formatLyricsOffsetMs renders a stored lyrics offset in milliseconds with
// one decimal and an explicit sign (e.g. "+0.5s", "-1.0s").
func formatLyricsOffsetMs(ms int64) string {
	return fmt.Sprintf("%+.1fs", float64(ms)/1000)
}

// loadLyricsOffset reads the persisted offset for a track.
func loadLyricsOffset(st *store.Store, trackID string) time.Duration {
	if st == nil || trackID == "" {
		return 0
	}
	raw, err := st.GetSetting(lyricsOffsetKey(trackID))
	if err != nil || raw == "" {
		return 0
	}
	ms, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	maxMs := maxLyricsOffset.Milliseconds()
	if ms > maxMs {
		ms = maxMs
	} else if ms < -maxMs {
		ms = -maxMs
	}
	return time.Duration(ms) * time.Millisecond
}

// saveLyricsOffset persists the current track's offset.
func (a *App) saveLyricsOffset() {
	if a.st == nil || a.currentTrack == nil {
		return
	}
	a.saveSetting(
		lyricsOffsetKey(a.currentTrack.ID),
		strconv.FormatInt(a.offset.Milliseconds(), 10),
	)
}

// adjustLyricsOffset shifts the timing offset and updates the highlight.
func (a *App) adjustLyricsOffset(delta time.Duration) {
	if a.currentTrack == nil {
		return
	}
	if !a.synced || len(a.lines) == 0 {
		a.statusMsg = T("lyrics_offset_synced_only")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	next := a.offset + delta
	if next > maxLyricsOffset {
		next = maxLyricsOffset
	}
	if next < -maxLyricsOffset {
		next = -maxLyricsOffset
	}
	if next == a.offset {
		return
	}
	a.offset = next
	a.syncLyricsActive()
	a.saveLyricsOffset()
	a.statusMsg = fmt.Sprintf(T("lyrics_offset_status"), a.offset.Seconds())
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// resetLyricsOffset clears the current track's timing offset, refreshes the
// lyric highlight and removes the persisted offset setting.
func (a *App) resetLyricsOffset() {
	if a.currentTrack == nil {
		return
	}
	if !a.synced || len(a.lines) == 0 {
		a.statusMsg = T("lyrics_offset_synced_only")
		a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
		return
	}
	a.offset = 0
	a.syncLyricsActive()
	if a.st != nil {
		_, _ = a.st.DeleteSettings(lyricsOffsetKey(a.currentTrack.ID))
	}
	a.statusMsg = T("lyrics_offset_reset")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// formatLyricsOffsetBadge renders the compact persistent offset badge shown
// in the status bar and fullscreen lyrics header.  A zero offset yields "".
func formatLyricsOffsetBadge(d time.Duration) string {
	if d == 0 {
		return ""
	}
	return fmt.Sprintf("%+.1fs", d.Seconds())
}

// lyricsOffsetBadgeVisible reports whether the persistent offset badge should
// be shown for the current playback state: a non-zero offset on a track with
// synced lyrics.  Plain-text lyrics ignore offsets, so no badge appears.
func (a *App) lyricsOffsetBadgeVisible() bool {
	return a.offset != 0 && a.currentTrack != nil && a.synced && len(a.lines) > 0
}

// lyricIndexAt returns the index of the last line whose timestamp is at or
// before pos, after applying the offset.  Returns -1 when no line has started.
func lyricIndexAt(lines []lyrics.Line, pos, offset time.Duration) int {
	adjusted := pos - offset
	idx := -1
	for i, l := range lines {
		if l.Time <= adjusted {
			idx = i
		} else {
			break
		}
	}
	return idx
}

// lyricSeekTarget converts a lyric line timestamp to a playback position.
func lyricSeekTarget(l lyrics.Line, offset time.Duration) time.Duration {
	target := l.Time + offset
	if target < 0 {
		return 0
	}
	return target
}
