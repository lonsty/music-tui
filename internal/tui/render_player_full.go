package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Fullscreen player ─────────────────────────────────────────────────────────

func (a *App) renderFullscreen() string {
	left := a.renderFullPlayerBlock()
	body := left.text
	bodyFull := left.ok && left.width == a.W
	if a.fullLyricsVisible() {
		right := a.renderFullLyricsBlock()
		if joined, width, ok := joinPanelBlocks(left, right); ok {
			body = joined
			bodyFull = width == a.W
		} else {
			body = joinHorizontalTop(left.text, right.text)
			bodyFull = false
		}
	}
	status := a.renderStatusBar()
	if topPad == 0 && (bodyFull || blockLinesWidth(body, a.W)) {
		// The body already spans exactly a.W columns; pad the single status
		// row to the same width and concatenate directly, skipping the
		// joinVerticalLeft scan of every body line.
		if sw := strWidth(status); sw <= a.W && !strings.ContainsAny(status, "\n\t\r") {
			a.frameWidthSafe = true
			var sb strings.Builder
			sb.Grow(len(body) + len(status) + (a.W - sw) + 1)
			sb.WriteString(body)
			sb.WriteByte('\n')
			sb.WriteString(status)
			if sw < a.W {
				writeSpaces(&sb, a.W-sw)
			}
			return sb.String()
		}
	}
	return strings.Repeat("\n", topPad) +
		joinVerticalLeft(body, status)
}

func (a *App) renderFullPlayer() string {
	return a.renderFullPlayerBlock().text
}

// renderFullPlayerBlock renders the fullscreen player panel and reports its
// geometry so the fullscreen frame assembly can join and measure it without
// rescanning the rendered rows.
func (a *App) renderFullPlayerBlock() panelBlock {
	innerW := a.fullPlayerInnerW()
	innerH := a.fullBodyH()

	a.resetSeekBar()
	a.resetControlBar()
	var content string
	if a.currentTrack == nil {
		content = centerBlock(centerLines(T("no_track_selected"), innerW, subtext0, false), innerW, innerH)
	} else {
		content = a.buildFullPlayerContent(innerW, innerH)
	}
	block := renderPanelBorderBlock(content, innerW, innerH)
	// The fullscreen player panel occupies the top-left corner of the frame.
	a.commitSeekBar(0, topPad)
	a.commitControlBar(0, topPad)
	return block
}

func (a *App) buildFullPlayerContent(w, h int) string {
	if w >= 6 {
		profile := lipgloss.ColorProfile().Name()
		if profile == "TrueColor" || profile == "Ascii" {
			avail := w - 2
			artistOK := a.mqArtist.text != "" &&
				a.mqArtist.textW <= avail &&
				!strings.ContainsAny(a.mqArtist.text, "\t\r")
			albumOK := a.mqAlbum.text != "" &&
				a.mqAlbum.textW <= avail &&
				!strings.ContainsAny(a.mqAlbum.text, "\t\r")
			parts, nParts := a.controlBarParts()
			textW := 0
			for _, p := range parts[:nParts] {
				textW += strWidth(p)
			}
			if artistOK && albumOK && textW <= w {
				return a.buildFullPlayerContentDirect(w, h, parts[:nParts], textW, profile)
			}
		}
	}
	return a.buildFullPlayerContentLegacy(w, h)
}

// buildFullPlayerContentDirect writes every fullscreen player row straight
// into one pre-sized builder, padded to w columns and vertically centred in
// one pass.  Callers have already verified the marquees and controls fit.
func (a *App) buildFullPlayerContentDirect(w, h int, parts []string, textW int, profile string) string {
	belowRows := 9
	rating := a.currentTrackRating()
	if rating > 0 {
		belowRows++
	}
	const coverPad = 2
	coverAvailRows := h - belowRows - coverPad
	coverOuterRows := coverAvailRows
	if maxCols := (w - 4); coverOuterRows*2 > maxCols {
		coverOuterRows = maxCols / 2
	}
	if coverOuterRows < coverMinSize {
		coverOuterRows = coverMinSize
	}
	coverOuterCols := coverOuterRows * 2
	cover := a.getCoverArt(coverOuterCols, coverOuterRows)
	rows := strings.Count(cover, "\n") + 1

	avail := w - 2
	ratingExtra := 0
	if rating > 0 {
		ratingExtra = 1
	}
	var content strings.Builder
	content.Grow(len(cover) + (rows+belowRows)*w + 40*avail + w*24 + 256)

	content.WriteString(a.centeredCachedBlock(cover, w))

	// Blank row + title gradient + artist + album.
	content.WriteByte('\n')
	writeSpaces(&content, w)
	content.WriteByte('\n')
	content.WriteByte(' ')
	writeCenteredGradientText(&content, a.mqTitle.FittedWindow(avail), avail)
	content.WriteByte(' ')
	content.WriteByte('\n')
	writeMarqueeCenteredProfile(&content, a.mqArtist, avail, w, subtext0, profile)
	content.WriteByte('\n')
	writeMarqueeCenteredProfile(&content, a.mqAlbum, avail, w, overlay1, profile)
	if rating > 0 {
		content.WriteByte('\n')
		writeCenterLines(&content, ratingStars(rating), w, yellow, false)
	}

	// Blank row + progress bar + time.
	content.WriteByte('\n')
	writeSpaces(&content, w)
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	a.progressBar.Width = w - 6
	if a.progressBar.Width < 0 {
		a.progressBar.Width = 0
	}
	content.WriteByte('\n')
	a.setSeekBar(rows+5+ratingExtra, rows+belowRows, a.progressBar.Width, w, h)
	a.writeCenteredProgressBar(&content, a.progressBar.Width, w, pct)
	content.WriteByte('\n')
	writeCenteredTimePair(&content, pos, dur, w, overlay0)

	// Blank row + controls.
	content.WriteByte('\n')
	writeSpaces(&content, w)
	content.WriteByte('\n')
	writeControlParts(&content, parts, textW, w)
	a.setControlBar(rows+8+ratingExtra, rows+belowRows, w, textW, 0, h, parts)
	return centerBlock(content.String(), w, h)
}

func (a *App) buildFullPlayerContentLegacy(w, h int) string {
	// Fixed rows consumed by everything below the cover art:
	//   ""(1) + title(1) + artist(1) + album(1) + [rating(1)] + ""(1) +
	//   barLine(1) + timeLine(1) + ""(1) + controls(1) = 9 (+1 when rated)
	// One blank row above and below the cover box → +2 padding rows.
	rating := a.currentTrackRating()
	belowRows := 9
	if rating > 0 {
		belowRows++
	}
	const coverPad = 2
	coverAvailRows := h - belowRows - coverPad
	// Largest visual square: outerCols = outerRows*2, both dimensions constrained.
	coverOuterRows := coverAvailRows
	if maxCols := (w - 4); coverOuterRows*2 > maxCols {
		coverOuterRows = maxCols / 2
	}
	if coverOuterRows < coverMinSize {
		coverOuterRows = coverMinSize
	}
	coverOuterCols := coverOuterRows * 2

	cover := a.getCoverArt(coverOuterCols, coverOuterRows)
	var coverBuilder strings.Builder
	coverBuilder.WriteString(a.centeredCachedBlock(cover, w))
	coverLine := coverBuilder.String()

	// Track info lines — Marquee scrolling for overflow.
	avail := w - 2
	if avail < 0 {
		avail = 0
	}
	// Title with gradient.
	var tb strings.Builder
	tb.Grow(avail + 64)
	writeCenteredGradientText(&tb, a.mqTitle.FittedWindow(avail), avail)
	title := tb.String()
	var lb strings.Builder
	lb.Grow(w + 64)
	if !writeMarqueeCentered(&lb, a.mqArtist, avail, w, subtext0) {
		var rb strings.Builder
		a.mqArtist.WriteCentered(&rb, avail)
		lb.WriteString(centerLines(rb.String(), w, subtext0, false))
	}
	artist := lb.String()
	lb.Reset()
	if !writeMarqueeCentered(&lb, a.mqAlbum, avail, w, overlay1) {
		var rb strings.Builder
		a.mqAlbum.WriteCentered(&rb, avail)
		lb.WriteString(centerLines(rb.String(), w, overlay1, false))
	}
	album := lb.String()

	// Progress bar + time (single line each)
	pos := a.framePlayback.position
	dur := a.framePlayback.duration
	pct := progressPct(pos, dur)
	// -6 = same as mini player (-4) plus the fullscreen player panel has 1 extra col
	//      of interior padding on each side compared to the mini panel (-2 more).
	a.progressBar.Width = w - 6
	if a.progressBar.Width < 0 {
		a.progressBar.Width = 0
	}
	var barBuilder strings.Builder
	barBuilder.Grow(w + 64)
	a.writeCenteredProgressBar(&barBuilder, a.progressBar.Width, w, pct)
	barLine := barBuilder.String()
	var timeBuilder strings.Builder
	timeBuilder.Grow(w + 64)
	writeCenteredTimePair(&timeBuilder, pos, dur, w, overlay0)
	timeLine := timeBuilder.String()

	// Controls
	controls := a.buildControls(w)

	// Stack without any hardcoded blank lines — Place will centre the block.
	parts := []string{coverLine, "", title, artist, album}
	ratingExtra := 0
	if rating > 0 {
		parts = append(parts, centerLines(ratingStars(rating), w, yellow, false))
		ratingExtra = 1
	}
	parts = append(parts, "", barLine, timeLine, "", controls)
	coverLines := strings.Count(coverLine, "\n") + 1
	a.setSeekBar(coverLines+5+ratingExtra, coverLines+belowRows, a.progressBar.Width, w, h)
	{
		cparts, nParts := a.controlBarParts()
		textW := 0
		for _, p := range cparts[:nParts] {
			textW += strWidth(p)
		}
		a.setControlBar(coverLines+8+ratingExtra, coverLines+belowRows, w, textW, 0, h, cparts[:nParts])
	}
	block := joinVerticalCenter(parts...)

	return centerBlock(block, w, h)
}

func (a *App) renderFullLyrics() string {
	return a.renderFullLyricsBlock().text
}

// renderFullLyricsBlock renders the fullscreen lyrics panel and reports its
// geometry for the panel-block frame join.
func (a *App) renderFullLyricsBlock() panelBlock {
	innerW := a.fullLyricsW()
	innerH := a.fullBodyH()

	const headerLines = 2
	lyricsH := innerH - headerLines
	if lyricsH < 1 {
		lyricsH = 1
	}

	var lyricsContent string
	switch {
	case a.lyricsLoading:
		lyricsContent = centerBlock(styledRow(lyricsLoadingText(), overlay1), innerW, lyricsH)
	case len(a.lines) == 0:
		placeholder := joinVerticalCenter( // lyricsNoneText() includes the icon prefix; strip it for the fullscreen
			// placeholder since the panel header already shows the lyrics icon.
			styledRow(T("no_lyrics"), overlay1),
			"",
			styledRow(T("lyrics_hint_lrc"), overlay0))
		lyricsContent = centerBlock(placeholder, innerW, lyricsH)
	default:
		lyricsContent = a.renderLyricsScroll(innerW, lyricsH)
		if x0, x1, rowTop, visible, ok := a.lyricsHitRegion(); ok {
			centerIdx := a.activeIdx
			if a.browseCenterIdx >= 0 {
				centerIdx = a.browseCenterIdx
			}
			if centerIdx < 0 {
				centerIdx = -1
			}
			firstLine := centerIdx - lyricsH/2
			a.frameHit = hitRegion{
				valid:  true,
				kind:   hitFullscreenLyrics,
				x0:     x0,
				x1:     x1,
				rowTop: rowTop,
				rowEnd: rowTop + visible,
				start:  firstLine,
				total:  len(a.lines),
			}
		}
	}

	var content strings.Builder
	content.Grow(len(lyricsContent) + innerW + 128)
	writeStyled(&content, lavender, "", true, iconWithSpace(iconLyrics()), T("lyrics_panel_title"))
	if a.lyricsOffsetBadgeVisible() {
		badge := formatLyricsOffsetBadge(a.offset)
		titleW := strWidth(iconWithSpace(iconLyrics())) + strWidth(T("lyrics_panel_title"))
		// Right-align the badge when it fits beside the title; otherwise omit
		// it so narrow panels keep the title intact.
		if gap := innerW - titleW - strWidth(badge) - 2; gap >= 1 {
			writeSpaces(&content, gap)
			writeStyled(&content, overlay0, "", false, badge, " ")
		}
	}
	content.WriteByte('\n')
	content.WriteString(panelDividerRow(innerW))
	content.WriteByte('\n')
	content.WriteString(lyricsContent)
	return renderPanelBorderBlock(content.String(), innerW, innerH)
}

// renderLyricsScroll renders the lyric lines with the active line fixed at the
// vertical centre of the panel.  Lines above and below fade out as they move
// away from the centre, creating a "spotlight" effect.
//
// Layout (h rows, centerRow = h/2 integer division):
// For odd h, there is one more row below centre than above.
//
//	row 0          → lines[active - centerRow]   (dimmed)
//	…
//	row centerRow  → lines[active]               (highlighted, mauve+bold)
//	…
//	row h-1        → lines[active + (h-1-centerRow)] (dimmed)
//
// Rows that map to out-of-range indices are rendered as blank lines in the
// most dimmed colour so the panel always fills its allocated height.
//
// When active < 0 (plain-text / unsynchronised lyrics) the function delegates
// to renderLyricsPlain which shows lines top-to-bottom without any highlight.
// maxLineWidth returns the widest line in display columns.
