package tui

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lonsty/music-tui/internal/store"
)

// recentPlaysPresets lists the selectable recent-plays limits in order.
var recentPlaysPresets = [...]int{5, 10, 15, 20}

// activeRecentPlaysLimit stores the configured recent-plays limit atomically
// (0 = default 5).
var activeRecentPlaysLimit atomic.Int64

// ActiveRecentPlaysLimit returns how many recent plays the track-info views
// load (default 5).
func ActiveRecentPlaysLimit() int {
	n := activeRecentPlaysLimit.Load()
	if n <= 0 {
		return store.DefaultPlayHistoryRecent
	}
	return int(n)
}

// setRecentPlaysLimit stores n clamped to the store bounds.
func setRecentPlaysLimit(n int) {
	if n <= 0 {
		n = store.DefaultPlayHistoryRecent
	}
	if n < store.MinRecentPlaysLimit {
		n = store.MinRecentPlaysLimit
	}
	if n > store.MaxRecentPlaysLimit {
		n = store.MaxRecentPlaysLimit
	}
	activeRecentPlaysLimit.Store(int64(n))
}

// parseRecentPlaysLimit converts a persisted string back to a limit; empty,
// invalid or non-positive values fall back to the default and out-of-range
// values clamp to the bounds.
func parseRecentPlaysLimit(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n <= 0 {
		return store.DefaultPlayHistoryRecent
	}
	if n < store.MinRecentPlaysLimit {
		n = store.MinRecentPlaysLimit
	}
	if n > store.MaxRecentPlaysLimit {
		n = store.MaxRecentPlaysLimit
	}
	return n
}

// recentPlaysLimitKey renders n as the persisted decimal string.
func recentPlaysLimitKey(n int) string {
	return strconv.Itoa(n)
}

// recentPlaysLimitLabel returns the short display label ("10").
func recentPlaysLimitLabel(n int) string {
	return strconv.Itoa(n)
}

// cycleRecentPlaysLimit advances to the next preset (wrapping back to 5),
// shows a status message and returns the new limit.
func (a *App) cycleRecentPlaysLimit(now time.Time) int {
	cur := ActiveRecentPlaysLimit()
	next := recentPlaysPresets[0]
	for i, p := range recentPlaysPresets {
		if p == cur {
			next = recentPlaysPresets[(i+1)%len(recentPlaysPresets)]
			break
		}
	}
	setRecentPlaysLimit(next)
	a.statusMsg = fmt.Sprintf(T("recent_plays_status"), recentPlaysLimitLabel(next))
	a.statusMsgExpiry = now.Add(statusMsgDuration)
	return next
}
