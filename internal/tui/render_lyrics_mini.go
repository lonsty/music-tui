package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Mini lyrics panel ─────────────────────────────────────────────────────────

// renderMiniLyrics renders the right panel in lyrics mode.
// The cover art is replaced by a scrolling lyrics panel identical to the
// fullscreen lyrics panel (minus the "Lyrics" header), and the track info +
// controls are kept below it.
//
// Layout (inside border):
//
//	""                    ← blank line (top padding)
//	[lyrics scroll area]  ← fills available height
//	""                    ← blank line
//	title (Marquee+gradient)
//	artist · album
//	progress bar
//	time
//	""                    ← blank line
//	controls
//	""                    ← blank line (bottom padding)
func (a *App) renderMiniLyrics() string {
	innerW := a.miniPlayerW()
	innerH := a.panelInnerH()

	a.resetSeekBar()
	a.resetControlBar()
	a.resetLyricsHit()
	content := a.buildMiniLyricsContent(innerW, innerH)
	out := a.renderRightPanel(content, innerW, innerH)
	a.commitSeekBar(a.trackListOuterW(), topPad+tabBarH)
	a.commitControlBar(a.trackListOuterW(), topPad+tabBarH)
	if a.activeOvl == overlayNone {
		a.commitLyricsHit(a.trackListOuterW(), topPad+tabBarH)
	}
	return out
}

// styledRow returns text wrapped in the fg style via writeStyledText, using
// the direct TrueColor/Ascii segment writers.
func styledRow(text, fg string) string {
	var b strings.Builder
	b.Grow(len(text) + 32)
	writeStyledText(&b, fg, false, text)
	return b.String()
}

func (a *App) buildMiniLyricsContent(w, h int) string {
	if a.currentTrack != nil && w >= 4 {
		profile := lipgloss.ColorProfile().Name()
		if profile == "TrueColor" || profile == "Ascii" {
			metaAvail := w - 2
			metaOK := a.mqMeta.text != "" &&
				a.mqMeta.textW <= metaAvail &&
				!strings.ContainsAny(a.mqMeta.text, "\t\r")
			parts, nParts := a.controlBarParts()
			textW := 0
			for _, p := range parts[:nParts] {
				textW += strWidth(p)
			}
			if metaOK && textW <= w {
				return a.buildMiniLyricsContentDirect(w, h, parts[:nParts], textW, profile)
			}
		}
	}
	return a.buildMiniLyricsContentLegacy(w, h)
}

// buildMiniLyricsContentDirect writes every mini lyrics row straight into a
// single pre-sized builder, matching joinVerticalCenter over width-padded
// rows.  Callers have already verified the meta marquee and controls fit.
func (a *App) buildMiniLyricsContentDirect(w, h int, parts []string, textW int, profile string) string {
	const belowRows = 9
	const topPadRows = 1
	lyricsH := h - belowRows - topPadRows
	if lyricsH < 1 {
		lyricsH = 1
	}
	var lyricsContent string
	switch {
	case a.lyricsLoading:
		lyricsContent = centerBlock(styledRow(lyricsLoadingText(), overlay1), w, lyricsH)
	case len(a.lines) == 0:
		lyricsContent = centerBlock(styledRow(T("no_lyrics"), overlay1), w, lyricsH)
	default:
		lyricsContent = a.renderLyricsScroll(w, lyricsH)
		if a.synced && !a.lyricsLoading {
			a.setLyricsHit(1, lyricsH, len(a.lines), w, h, lyricsH+topPadRows+belowRows)
		}
	}

	titleAvail := w - 2
	metaAvail := w - 2
	var content strings.Builder
	content.Grow(len(lyricsContent) + (lyricsH+topPadRows+belowRows)*w + 40*titleAvail + w*24 + 256)

	// Top blank row.
	writeSpaces(&content, w)
	content.WriteByte('\n')

	// Lyrics rows, centred to w columns exactly like joinVerticalCenter.
	for start := 0; ; {
		end := strings.IndexByte(lyricsContent[start:], '\n')
		line := lyricsContent[start:]
		if end >= 0 {
			line = lyricsContent[start : start+end]
		}
		lw := strWidth(line)
		if lw < w {
			left := (w - lw + 1) / 2
			writeSpaces(&content, left)
			content.WriteString(line)
			writeSpaces(&content, w-lw-left)
		} else {
			content.WriteString(line)
		}
		content.WriteByte('\n')
		if end < 0 {
			break
		}
		start += end + 1
	}

	// Blank row + title + meta.
	writeSpaces(&content, w)
	content.WriteByte('\n')
	content.WriteByte(' ')
	writeCenteredGradientText(&content, a.mqTitle.FittedWindow(titleAvail), titleAvail)
	content.WriteByte(' ')
	content.WriteByte('\n')
	content.WriteByte(' ')
	writeMarqueeCenteredProfile(&content, a.mqMeta, metaAvail, 0, subtext0, profile)
	content.WriteByte(' ')

	// Blank row + progress bar + time.
	content.WriteByte('\n')
	writeSpaces(&content, w)
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	a.progressBar.Width = w - 4
	content.WriteByte('\n')
	a.setSeekBar(lyricsH+topPadRows+4, lyricsH+topPadRows+belowRows, a.progressBar.Width, w, h)
	a.writeCenteredProgressBar(&content, w-4, w, pct)
	content.WriteByte('\n')
	writeCenteredTimePair(&content, pos, dur, w, overlay0)

	// Blank row + controls + bottom blank row.
	content.WriteByte('\n')
	writeSpaces(&content, w)
	content.WriteByte('\n')
	writeControlParts(&content, parts, textW, w)
	a.setControlBar(lyricsH+8, lyricsH+10, w, textW, 0, h, parts)
	content.WriteByte('\n')
	writeSpaces(&content, w)
	return content.String()
}

func (a *App) buildMiniLyricsContentLegacy(w, h int) string {
	if a.currentTrack == nil {
		// Stopped state: no cover placeholder box — just text prompt.
		idle := joinVerticalCenter("",
			centerLines(T("no_track_selected"), w, subtext0, false),
			centerLines(T("press_enter_to_play"), w, overlay0, false))
		return centerBlock(idle, w, h)
	}

	// Fixed rows below the lyrics area:
	//   ""(1) + title(1) + meta(1) + ""(1) + bar(1) + time(1) + ""(1) + controls(1) + ""(1) = 9
	// One blank row above the lyrics area = 1 padding row.
	const belowRows = 9
	const topPadRows = 1
	lyricsH := h - belowRows - topPadRows
	if lyricsH < 1 {
		lyricsH = 1
	}

	// Lyrics area — same rendering as fullscreen, no header line.
	var lyricsContent string
	switch {
	case a.lyricsLoading:
		lyricsContent = centerBlock(styledRow(lyricsLoadingText(), overlay1), w, lyricsH)
	case len(a.lines) == 0:
		lyricsContent = centerBlock(styledRow(T("no_lyrics"), overlay1), w, lyricsH)
	default:
		lyricsContent = a.renderLyricsScroll(w, lyricsH)
		if a.synced && !a.lyricsLoading {
			a.setLyricsHit(1, lyricsH, len(a.lines), w, h, lyricsH+topPadRows+belowRows)
		}
	}

	// Track info
	titleAvail := w - 2
	var tb strings.Builder
	tb.Grow(titleAvail + 64)
	writeCenteredGradientText(&tb, a.mqTitle.FittedWindow(titleAvail), titleAvail)
	title := tb.String()

	metaAvail := w - 2
	var mb strings.Builder
	mb.Grow(metaAvail + 64)
	if !writeMarqueeCentered(&mb, a.mqMeta, metaAvail, 0, subtext0) {
		var lb strings.Builder
		a.mqMeta.WriteCentered(&lb, metaAvail)
		mb.WriteString(centerLines(lb.String(), 0, subtext0, false))
	}
	meta := mb.String()

	// Progress
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	a.progressBar.Width = w - 4
	a.setSeekBar(lyricsH+topPadRows+4, lyricsH+topPadRows+belowRows, a.progressBar.Width, w, h)
	var barBuilder strings.Builder
	barBuilder.Grow(w + 64)
	a.writeCenteredProgressBar(&barBuilder, w-4, w, pct)
	bar := barBuilder.String()
	var timeBuilder strings.Builder
	timeBuilder.Grow(w + 64)
	writeCenteredTimePair(&timeBuilder, pos, dur, w, overlay0)
	timeStr := timeBuilder.String()

	// Controls
	controls := a.buildControls(w)
	{
		parts, nParts := a.controlBarParts()
		textW := 0
		for _, p := range parts[:nParts] {
			textW += strWidth(p)
		}
		a.setControlBar(lyricsH+8, lyricsH+10, w, textW, 0, h, parts[:nParts])
	}

	return joinVerticalCenter("",
		lyricsContent,
		"",
		title,
		meta,
		"",
		bar,
		timeStr,
		"",
		controls,
		"")
}
