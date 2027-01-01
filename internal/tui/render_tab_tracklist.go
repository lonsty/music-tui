package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Tab bar ───────────────────────────────────────────────────────────────────

// renderTabBar renders a single-line tab bar (tabBarH = 1).
// The active tab is marked with a ▌ prefix in mauve; inactive tabs are dim.
// Both active and inactive tabs occupy the same total width so the layout
// does not shift when switching tabs.
func (a *App) renderTabBar() string {
	type tabDef struct {
		id    tabID
		icon  string
		label string
	}
	tabs := [2]tabDef{
		{tabPlaylist, iconPlaylist(), T("tab_playlist")},
		{tabLocal, iconLibrary(), T("tab_local")},
	}

	// activeMark is the left marker rendered on the active tab.
	// A plain space of the same display width is used for inactive tabs so
	// that all tabs remain the same total width regardless of active state.
	const activeMark = "▌ "   // 1 col block + 1 space = 2 display cols
	const inactiveMark = "  " // 2 spaces — same width as activeMark

	// Record each tab segment's terminal column range for left-click tab
	// switching.  Active and inactive segments occupy the same display width.
	a.frameTabHitCount = 0
	col := 0
	for _, t := range tabs {
		segW := strWidth(activeMark) + strWidth(t.icon) + strWidth(tabBodySep(t.icon)) + strWidth(t.label) + 1
		if t.id != a.activeTab {
			segW = strWidth(inactiveMark) + strWidth(t.icon) + strWidth(tabBodySep(t.icon)) + strWidth(t.label) + 1
		}
		if a.frameTabHitCount < len(a.frameTabHits) {
			a.frameTabHits[a.frameTabHitCount] = tabBarHit{tab: t.id, x0: col, x1: col + segW - 1}
			a.frameTabHitCount++
		}
		col += segW
	}

	profile := lipgloss.ColorProfile().Name()
	tc := profile == "TrueColor"
	// Non-TrueColor styled profiles quantise colours through lipgloss; build
	// the parts as before and join them.
	if profile != "TrueColor" && profile != "Ascii" {
		parts := make([]string, 0, len(tabs))
		for _, t := range tabs {
			sep := ""
			if t.icon != "" {
				sep = " "
			}
			body := t.icon + sep + t.label
			if t.id == a.activeTab {
				mark := ansiStyled(activeMark, mauve, "", true)
				parts = append(parts, mark+ansiStyled(body, mauve, "", true)+ansiStyled(" ", mauve, "", true))
			} else {
				parts = append(parts, ansiStyled(inactiveMark+body+" ", overlay0, "", false))
			}
		}
		return padRight(joinHorizontalTop(parts...), a.W)
	}

	var sb strings.Builder
	if a.W > 0 {
		sb.Grow(a.W + 64)
	}
	lineW := 0
	for _, t := range tabs {
		if t.id == a.activeTab {
			if tc {
				// Keep the same segment boundaries as the former per-part
				// ansiStyled calls so the emitted bytes are identical.
				writeStyledOpen(&sb, mauve, "", true)
				sb.WriteString(activeMark)
				sb.WriteString("\x1b[0m")
				writeStyledOpen(&sb, mauve, "", true)
				sb.WriteString(t.icon)
				sb.WriteString(tabBodySep(t.icon))
				sb.WriteString(t.label)
				sb.WriteString("\x1b[0m")
				writeStyledOpen(&sb, mauve, "", true)
				sb.WriteByte(' ')
				sb.WriteString("\x1b[0m")
			} else {
				sb.WriteString(activeMark)
				sb.WriteString(t.icon)
				sb.WriteString(tabBodySep(t.icon))
				sb.WriteString(t.label)
				sb.WriteByte(' ')
			}
		} else {
			if tc {
				writeStyledOpen(&sb, overlay0, "", false)
				sb.WriteString(inactiveMark)
				sb.WriteString(t.icon)
				sb.WriteString(tabBodySep(t.icon))
				sb.WriteString(t.label)
				sb.WriteByte(' ')
				sb.WriteString("\x1b[0m")
			} else {
				sb.WriteString(inactiveMark)
				sb.WriteString(t.icon)
				sb.WriteString(tabBodySep(t.icon))
				sb.WriteString(t.label)
				sb.WriteByte(' ')
			}
		}
		lineW += strWidth(activeMark) + strWidth(t.icon) + strWidth(tabBodySep(t.icon)) + strWidth(t.label) + 1
	}
	// Pad remaining width so the tab bar spans the full terminal width.
	if pad := a.W - lineW; pad > 0 {
		writeSpaces(&sb, pad)
	}
	return sb.String()
}

// ── Normal body (track list + mini player) ────────────────────────────────────

func (a *App) renderNormalBody() string {
	a.frameLeftPanel = panelBlock{}
	a.frameRightPanel = panelBlock{}
	a.bodyWidthKnown = false
	switch a.activeTab {
	case tabPlaylist:
		return a.renderPlaylistTab()
	default:
	}
	left := a.renderSharedTrackList(a.localTrackListCtx(), a.trackListInnerW(), a.panelInnerH())
	if a.view != libraryViewTracks {
		left = a.renderGroupList(a.trackListInnerW(), a.panelInnerH())
	}
	if !a.showMiniPlayer() {
		a.bodyWidthKnown = a.frameLeftPanel.ok && a.frameLeftPanel.width == a.W
		a.bodyWidth = a.frameLeftPanel.width
		return left
	}
	var right string
	if a.rightMode == rightPanelLyrics {
		right = a.renderMiniLyrics()
	} else {
		right = a.renderMiniPlayer()
	}
	if joined, width, ok := joinPanelBlocks(a.frameLeftPanel, a.frameRightPanel); ok {
		a.bodyWidthKnown = true
		a.bodyWidth = width
		return joined
	}
	return joinHorizontalTop(left, right)
}

// buildCollapsedPlayStatus builds a compact playback-status string that fits
// within availW columns.  It is shown on the right side of the Library header
// when the right panel is collapsed or the terminal is too narrow.
//
// Layout (left → right): mode-icon  play-icon  title · artist  time
//
// Drop order strictly right-to-left (rightmost element first):
//  1. mode + title[+artist] + time   (full)
//  2. mode + title[+artist]          (drop time)
//  3. mode + title                   (drop artist)
//  4. mode + title (Marquee)         (title scrolls when too wide)
//  5. mode                           (drop title — mode icon survives last)
//  6. ""                             (nothing fits)
func (a *App) buildCollapsedPlayStatus(availW int) string {
	if availW < 1 || a.currentTrack == nil {
		return ""
	}

	// ── Fixed-width pieces ────────────────────────────────────────────────
	pos := a.framePlayback.position
	dur := a.framePlayback.duration

	timeStr := formatDurationSlash(pos, dur)
	const timeGap = 1
	timeW := strWidth(timeStr) + timeGap

	// ── Natural text widths ───────────────────────────────────────────────
	titleNatW := strWidth(a.mqTitle.text)
	artistNatW := strWidth(a.mqArtist.text)
	const sep = " · "
	const sepW = 3

	// ── Play mode icon (lowest priority — dropped first) ──────────────────
	modeRune := iconPlayMode(a.playMode)
	modeStr := ansiStyled(modeRune, mauve, "", true)
	modeCols := strWidth(modeRune)
	const modeGap = 1
	modeW := modeCols + modeGap

	textNatW := titleNatW
	if artistNatW > 0 {
		textNatW += sepW + artistNatW
	}

	// renderBlock renders title[+artist] tightly (no trailing padding).
	// The returned string width equals the actual content width, not textAvail.
	// This lets the caller's gap calculation produce correct right-alignment
	// without the title slot being artificially padded with spaces.
	//
	// Title goes through mqTitle.Render() when it overflows textAvail so the
	// marquee scrolling offset is visible.  When it fits, mq.text is used
	// directly (no padding) — the offset is irrelevant when text fits anyway.
	renderBlock := func(textAvail int) string {
		if textAvail <= 0 {
			return ""
		}
		if titleNatW+sepW+artistNatW <= textAvail {
			// Both title and artist fit — show both, no truncation.
			if artistNatW > 0 {
				return ansiStyled(a.mqTitle.text, blue, "", true) +
					ansiStyled(sep+a.mqArtist.text, overlay0, "", false)
			}
			return ansiStyled(a.mqTitle.text, blue, "", true)
		}
		if titleNatW <= textAvail {
			// Title fits but artist doesn't — show title only, no padding.
			return ansiStyled(a.mqTitle.text, blue, "", true)
		}
		// Title overflows — use marquee window (scrolling, no padding).
		tStr := a.mqTitle.Render(textAvail)
		return ansiStyled(strings.TrimRight(tStr, " "), blue, "", true)
	}

	// Pick the variant first so the common TrueColor/Ascii cases can write the
	// whole status line straight into one pre-sized builder.
	textAvail := 0
	showTime := false
	modeOnly := false
	switch {
	case availW-modeW-timeW >= textNatW:
		textAvail = availW - modeW - timeW
		showTime = true
	case availW-modeW >= textNatW:
		textAvail = availW - modeW
	case availW-modeW >= 1:
		textAvail = availW - modeW
	case availW >= modeCols:
		modeOnly = true
	default:
		return ""
	}
	profile := lipgloss.ColorProfile().Name()
	if (profile == "TrueColor" || profile == "Ascii") &&
		(modeOnly || titleNatW <= textAvail) {
		tc := profile == "TrueColor"
		showArtist := !modeOnly && artistNatW > 0 && titleNatW+sepW+artistNatW <= textAvail
		var sb strings.Builder
		sb.Grow(len(modeRune) + len(a.mqTitle.text) + len(a.mqArtist.text) + len(timeStr) + 96)
		if tc {
			writeStyledOpen(&sb, mauve, "", true)
		}
		sb.WriteString(modeRune)
		if tc {
			sb.WriteString("\x1b[0m")
		}
		if !modeOnly {
			sb.WriteByte(' ')
			if tc {
				writeStyledOpen(&sb, blue, "", true)
			}
			sb.WriteString(a.mqTitle.text)
			if tc {
				sb.WriteString("\x1b[0m")
			}
			if showArtist {
				if tc {
					writeStyledOpen(&sb, overlay0, "", false)
				}
				sb.WriteString(sep)
				sb.WriteString(a.mqArtist.text)
				if tc {
					sb.WriteString("\x1b[0m")
				}
			}
			if showTime {
				sb.WriteByte(' ')
				if tc {
					writeStyledOpen(&sb, overlay0, "", false)
				}
				sb.WriteString(timeStr)
				if tc {
					sb.WriteString("\x1b[0m")
				}
			}
		}
		return sb.String()
	}

	// Variant 1: mode + title[+artist] + time
	if availW-modeW-timeW >= textNatW {
		return modeStr + " " + renderBlock(availW-modeW-timeW) +
			" " + ansiStyled(timeStr, overlay0, "", false)
	}

	// Variant 2: mode + title[+artist]  (drop time)
	if availW-modeW >= textNatW {
		return modeStr + " " + renderBlock(availW-modeW)
	}

	// Variant 3: mode + title (title may overflow → renderBlock handles marquee)
	if availW-modeW >= 1 {
		return modeStr + " " + renderBlock(availW-modeW)
	}

	// Variant 5: mode only
	if availW >= modeCols {
		return modeStr
	}

	return ""
}

// tabBodySep returns the single-column gap between an icon and its label, or
// empty when there is no icon.
func tabBodySep(icon string) string {
	if icon != "" {
		return " "
	}
	return ""
}
