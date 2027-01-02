package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/audio"
)

// formatScanProgress renders a localized scan-progress template containing
// two %d placeholders ("… %d/%d") without fmt when the template has exactly
// those two verbs; other templates fall back to fmt.Sprintf.
func formatScanProgress(tmpl string, done, total int) string {
	if strings.Count(tmpl, "%d") != 2 || strings.Count(tmpl, "%") != 2 {
		return fmt.Sprintf(tmpl, done, total)
	}
	first := strings.Index(tmpl, "%d")
	second := strings.Index(tmpl[first+2:], "%d") + first + 2
	var b strings.Builder
	b.Grow(len(tmpl) + 16)
	b.WriteString(tmpl[:first])
	writeIntBytes(&b, done)
	b.WriteString(tmpl[first+2 : second])
	writeIntBytes(&b, total)
	b.WriteString(tmpl[second+2:])
	return b.String()
}

// ── Status bar ────────────────────────────────────────────────────────────────

// stateLabel returns the localised chip-label text for the given playback state,
// including surrounding spaces for visual padding inside the status chip.
func stateLabel(s audio.State) string {
	switch s {
	case audio.StatePlaying:
		return T("state_playing")
	case audio.StatePaused:
		return T("state_paused")
	default:
		return T("state_stopped")
	}
}

// currentHintScope returns the most specific scope with a T1 template.
func (a *App) currentHintScope() Scope {
	scopes := a.activeScopes()
	if len(scopes) > 0 && (isInputScope(scopes[0]) || isOverlayScope(scopes[0])) {
		return ""
	}
	for _, s := range scopes {
		if _, ok := shortSlots[s]; ok {
			return s
		}
	}
	return ""
}

// renderStatusBar renders the one-line status bar at the bottom of the screen.
//
// Layout: [state] [mode] [retro] [chip]  hint1 hint2 … hintN
//
// Hints come from the key registry's six-slot template. Slots 0/1/5 are pinned;
// narrow terminals drop slots 4, 3, 2 in that order.
func (a *App) renderStatusBar() string {
	if a.loading {
		text := T("scanning_library")
		if a.scanTotal > 0 {
			text = formatScanProgress(T("scanning_progress"), a.scanDone, a.scanTotal)
		}
		var lb strings.Builder
		lb.Grow(len(text) + len(iconSpinner()) + 64)
		lb.WriteString("  ")
		lb.WriteString(iconSpinner())
		lb.WriteString("  ")
		lb.WriteString(text)
		row := lb.String()
		switch lipgloss.ColorProfile().Name() {
		case "TrueColor":
			var sb strings.Builder
			sb.Grow(len(row) + 40)
			writeStyledOpen(&sb, overlay0, "", false)
			sb.WriteString(row)
			sb.WriteString("\x1b[0m")
			return sb.String()
		case "Ascii":
			return row
		}
		return ansiStyled(row, overlay0, "", false)
	}
	// During a track change the player briefly passes through Stopped; the
	// display state hides that flash and is shared with the hint template.
	displayState := a.playbackDisplayState()

	profile := lipgloss.ColorProfile().Name()
	if profile != "TrueColor" && profile != "Ascii" {
		return a.renderStatusBarQuantized(displayState)
	}
	tc := profile == "TrueColor"

	// chip writes a styled chip segment directly on the known profile:
	// matching writeStyled for TrueColor and Ascii without per-call profile
	// lookup.  The quantised path is handled earlier, so only those two
	// profiles reach here.
	writeChip := func(sb *strings.Builder, fg, bg string, bold bool, parts ...string) {
		if !tc {
			for _, p := range parts {
				sb.WriteString(p)
			}
			return
		}
		writeStyledOpen(sb, fg, bg, bold)
		for _, p := range parts {
			sb.WriteString(p)
		}
		sb.WriteString("\x1b[0m")
	}

	// Labels and widths are computed first so the hint budget is known before
	// any styling work happens.
	stateLabelText := stateLabel(displayState)
	stateW := strWidth(stateLabelText)

	var retroText string
	retroW := 0
	if a.retroIdx > 0 {
		retroText = " " + retroLabel(a.retroIdx) + " "
		retroW = 2 + strWidth(retroText)
	}

	var chipText string
	chipW := 0
	switch {
	case a.chipConverting:
		chipText = T("chip_converting")
	case a.chipBusy && a.chipMode:
		chipText = T("chip_switching")
	case a.chipBusy:
		chipText = T("chip_busy")
	case a.chipMode:
		chipText = T("chip_active")
	}
	if chipText != "" {
		chipW = 2 + strWidth(chipText)
	}

	var queueText string
	queueW := 0
	if len(a.ids) > 0 {
		queueTmpl := T("queue_count")
		if pre, suf, ok := splitCountTemplate(queueTmpl); ok {
			var qb strings.Builder
			qb.Grow(len(pre) + digitsWidth(len(a.ids)) + len(suf) + 2)
			qb.WriteByte(' ')
			qb.WriteString(pre)
			writeIntBytes(&qb, len(a.ids))
			qb.WriteString(suf)
			qb.WriteByte(' ')
			queueText = qb.String()
			queueW = 2 + strWidth(pre) + digitsWidth(len(a.ids)) + strWidth(suf)
		} else {
			queueText = " " + fmt.Sprintf(queueTmpl, len(a.ids)) + " "
			queueW = 2 + strWidth(queueText)
		}
	}

	// Persistent lyrics-offset badge: shown after the queue chip when the
	// current track has synced lyrics and a non-zero offset.
	var offsetText string
	offsetW := 0
	if a.lyricsOffsetBadgeVisible() {
		offsetText = " " + formatLyricsOffsetBadge(a.offset) + " "
		offsetW = 2 + strWidth(offsetText)
	}

	// Persistent sleep-timer countdown chip after the offset badge.
	var sleepText string
	sleepW := 0
	if sleep := a.sleepTimerChip(time.Now()); sleep != "" {
		sleepText = sleep
		sleepW = 2 + strWidth(sleepText)
	}

	// Persistent playback-speed chip after the sleep chip (hidden at 1.0x).
	var speedText string
	speedW := 0
	if sp := speedChipText(); sp != "" {
		speedText = sp
		speedW = 2 + strWidth(speedText)
	}

	// Hints are generated once; pinned chips define the width that must be
	// reserved for the status message.
	hints := a.shortHints(a.currentHintScope())
	pinnedW := 0
	for _, h := range hints {
		if h.pinned {
			pinnedW += hintWidth(h)
		}
	}

	// Dynamic statusMsg width: truncate so the pinned chips always fit.
	var msgText string
	msgW := 0
	fixedW := 1 + stateW + retroW + chipW + queueW + offsetW + sleepW + speedW
	if a.statusMsg != "" {
		msgText = a.statusMsg
		maxMsgW := a.W - fixedW - 1 - pinnedW - 2
		if maxMsgW >= 4 {
			if strWidth(msgText) > maxMsgW {
				msgText = truncate(msgText, maxMsgW)
			}
			msgText = " " + msgText + " "
			msgW = 1 + strWidth(msgText)
		} else {
			msgText = ""
		}
	}

	// Persistent badges must never push the bar past the terminal width on
	// very narrow screens: drop the offset badge first (the fullscreen lyrics
	// header still shows it), then the sleep chip, recomputing the status
	// message budget after each drop.
	recomputeMsg := func(fixed int) {
		if msgText == "" {
			return
		}
		maxMsgW := a.W - fixed - 1 - pinnedW - 2
		if maxMsgW >= 4 {
			msg := a.statusMsg
			if strWidth(msg) > maxMsgW {
				msg = truncate(msg, maxMsgW)
			}
			msgText = " " + msg + " "
			msgW = 1 + strWidth(msgText)
		} else {
			msgText = ""
			msgW = 0
		}
	}
	if offsetText != "" && fixedW+2 > a.W {
		offsetText = ""
		offsetW = 0
		fixedW = 1 + stateW + retroW + chipW + queueW + offsetW + sleepW + speedW
		recomputeMsg(fixedW)
	}
	if sleepText != "" && fixedW+2 > a.W {
		sleepText = ""
		sleepW = 0
		fixedW = 1 + stateW + retroW + chipW + queueW + offsetW + sleepW + speedW
		recomputeMsg(fixedW)
	}
	if speedText != "" && fixedW+2 > a.W {
		speedText = ""
		speedW = 0
		fixedW = 1 + stateW + retroW + chipW + queueW + offsetW + sleepW + speedW
		recomputeMsg(fixedW)
	}

	prefixW := fixedW + msgW + 2
	available := a.W - prefixW
	if available < 0 {
		available = 0
	}
	kept := dropShortHints(hints, hintWidth, available)
	// Final guard: on very narrow terminals even pinned chips cannot fit.
	// Drop from the right rather than letting the line overflow the frame.
	total := 0
	for _, h := range kept {
		total += hintWidth(h)
	}
	for total > available && len(kept) > 0 {
		total -= hintWidth(kept[len(kept)-1])
		kept = kept[:len(kept)-1]
	}

	var sb strings.Builder
	sb.Grow(prefixW + total + 64)
	rec := statusChipRecorder{a: a}
	if tc {
		writeStyledOpen(&sb, overlay0, "", false)
	}
	sb.WriteByte(' ')
	rec.relX = 1
	writeBadge := func(action ActionID, text string) {
		if text == "" {
			return
		}
		if rec.relX > 1 {
			sb.WriteString("  ")
			rec.relX += 2
		}
		start := rec.relX
		if tc {
			writeChip(&sb, blue, surface0, true, text)
		} else {
			sb.WriteString(text)
		}
		w := strWidth(text)
		rec.record(action, start, w)
		rec.relX += w
	}
	writeBadge(actionPause, stateLabelText)
	writeBadge(actionLofiDown, retroText)
	writeBadge(actionChip, chipText)
	writeBadge(actionQueueOpen, queueText)
	writeBadge(actionResetLyricsOffset, offsetText)
	writeBadge(actionSleepCancel, sleepText)
	writeBadge(actionSpeedReset, speedText)
	if msgText != "" {
		if tc {
			sb.WriteString(" ")
			writeChip(&sb, blue, surface0, true, msgText)
		} else {
			sb.WriteString(" ")
			sb.WriteString(msgText)
		}
	}
	sb.WriteString("  ")
	rec.publish()
	for _, h := range kept {
		if tc {
			writeChip(&sb, subtext1, surface0, true, " ", h.key, " ")
			writeChip(&sb, overlay0, "", false, " ", h.label, " ")
		} else {
			sb.WriteString(" ")
			sb.WriteString(h.key)
			sb.WriteString("  ")
			sb.WriteString(h.label)
			sb.WriteString(" ")
		}
	}
	if tc {
		sb.WriteString("\x1b[0m")
	}
	return sb.String()
}

// renderStatusBarQuantized is the lipgloss-quantised status bar used for
// ANSI256/ANSI profiles, where ansiStyled defers colour mapping to lipgloss.
func (a *App) renderStatusBarQuantized(displayState audio.State) string {
	stateChipStr := ansiStyled(stateLabel(displayState), blue, surface0, true)

	var retroChip string
	if a.retroIdx > 0 {
		retroChip = "  " + ansiStyled(" "+retroLabel(a.retroIdx)+" ", blue, surface0, true)
	}

	var chipChip string
	switch {
	case a.chipConverting:
		chipChip = "  " + ansiStyled(T("chip_converting"), blue, surface0, true)
	case a.chipBusy && a.chipMode:
		chipChip = "  " + ansiStyled(T("chip_switching"), blue, surface0, true)
	case a.chipBusy:
		chipChip = "  " + ansiStyled(T("chip_busy"), blue, surface0, true)
	case a.chipMode:
		chipChip = "  " + ansiStyled(T("chip_active"), blue, surface0, true)
	}

	var queueChip string
	if len(a.ids) > 0 {
		text, ok := formatCountTemplate(T("queue_count"), len(a.ids))
		if !ok {
			text = fmt.Sprintf(T("queue_count"), len(a.ids))
		}
		queueChip = "  " + ansiStyled(" "+text+" ", blue, surface0, true)
	}

	var offsetChip string
	if a.lyricsOffsetBadgeVisible() {
		offsetChip = "  " + ansiStyled(" "+formatLyricsOffsetBadge(a.offset)+" ", blue, surface0, true)
	}
	var sleepChip string
	if sleep := a.sleepTimerChip(time.Now()); sleep != "" {
		sleepChip = "  " + ansiStyled(sleep, blue, surface0, true)
	}
	var speedChip string
	if sp := speedChipText(); sp != "" {
		speedChip = "  " + ansiStyled(sp, blue, surface0, true)
	}
	fixedChipsW := func() int {
		return 1 + strWidth(stateChipStr) + strWidth(retroChip) + strWidth(chipChip) +
			strWidth(queueChip) + strWidth(offsetChip) + strWidth(sleepChip) + strWidth(speedChip)
	}
	if offsetChip != "" && fixedChipsW()+2 > a.W {
		offsetChip = ""
	}
	if sleepChip != "" && fixedChipsW()+2 > a.W {
		sleepChip = ""
	}
	if speedChip != "" && fixedChipsW()+2 > a.W {
		speedChip = ""
	}

	hints := a.shortHints(a.currentHintScope())
	pinnedW := 0
	for _, h := range hints {
		if h.pinned {
			pinnedW += hintWidth(h)
		}
	}

	var msgChip string
	if a.statusMsg != "" {
		msgText := a.statusMsg
		basePrefix := " " + stateChipStr + retroChip + chipChip + queueChip + offsetChip + sleepChip + speedChip + " "
		maxMsgW := a.W - strWidth(basePrefix) - pinnedW - 2
		if maxMsgW >= 4 {
			if strWidth(msgText) > maxMsgW {
				msgText = truncate(msgText, maxMsgW)
			}
			msgChip = " " + ansiStyled(" "+msgText+" ", blue, surface0, true)
		}
	}
	prefix := " " + stateChipStr + retroChip + chipChip + queueChip + offsetChip + sleepChip + speedChip + msgChip + "  "
	prefixW := strWidth(prefix)

	available := a.W - prefixW
	if available < 0 {
		available = 0
	}
	kept := dropShortHints(hints, hintWidth, available)
	total := 0
	for _, h := range kept {
		total += hintWidth(h)
	}
	for total > available && len(kept) > 0 {
		total -= hintWidth(kept[len(kept)-1])
		kept = kept[:len(kept)-1]
	}

	// Record the clickable badge rectangles on the quantised path too: the
	// prefix is written chip-by-chip below so the relative columns match
	// the final line exactly.
	rec := statusChipRecorder{a: a}
	relX := 1
	writeQuantChip := func(action ActionID, chip string) {
		if chip == "" {
			return
		}
		text := chip[2:]
		w := strWidth(text)
		rec.record(action, relX, w)
		relX += 2 + w
	}
	writeQuantChip(actionPause, stateChipStr)
	writeQuantChip(actionLofiDown, retroChip)
	writeQuantChip(actionChip, chipChip)
	writeQuantChip(actionQueueOpen, queueChip)
	writeQuantChip(actionResetLyricsOffset, offsetChip)
	writeQuantChip(actionSleepCancel, sleepChip)
	writeQuantChip(actionSpeedReset, speedChip)
	rec.publish()

	var sb strings.Builder
	for _, h := range kept {
		sb.WriteString(ansiStyled(" "+h.key+" ", subtext1, surface0, true) +
			ansiStyled(" "+h.label+" ", overlay0, "", false))
	}

	line := prefix + sb.String()
	return ansiStyled(line, overlay0, "", false)
}
