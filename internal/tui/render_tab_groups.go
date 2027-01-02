package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderGroupList renders the Albums or Artists view for the Library tab.
func (a *App) renderGroupList(innerW, innerH int) string {
	groups := a.activeGroups()
	viewLabel := T("library_view_albums")
	icon := iconAlbum()
	switch a.view {
	case libraryViewArtists:
		viewLabel = T("library_view_artists")
		icon = iconArtist()
	case libraryViewGenres:
		viewLabel = T("library_view_genres")
		icon = iconGenre()
	}

	countTmpl := T("library_count")
	prefix, suffix, countSimple := splitCountTemplate(countTmpl)
	profile := lipgloss.ColorProfile().Name()
	tc := profile == "TrueColor"
	fastHeader := (tc || profile == "Ascii") && countSimple

	var sb strings.Builder
	sb.Grow(innerW*4 + 256)
	favChip := a.favoritesOnlyChip() + a.addedWindowChip()
	favChipW := strWidth(favChip)
	headerWritten := false
	if fastHeader {
		titleIcon := iconWithSpace(icon)
		libTitle := T("library_title")
		headerW := strWidth(titleIcon) + strWidth(libTitle) + 3 + strWidth(viewLabel) +
			2 + strWidth(prefix) + digitsWidth(len(groups)) + strWidth(suffix) + favChipW
		var ps string
		gap := 0
		if !a.showMiniPlayer() && a.currentTrack != nil {
			if ps = a.buildCollapsedPlayStatus(innerW - headerW - 2); ps != "" {
				gap = innerW - headerW - strWidth(ps)
				if gap < 1 {
					gap = 1
				}
			}
		}
		if headerW+gap+strWidth(ps) <= innerW || innerW <= 0 {
			if tc {
				writeStyledOpen(&sb, lavender, "", true)
			}
			sb.WriteString(titleIcon)
			sb.WriteString(libTitle)
			sb.WriteString(" · ")
			sb.WriteString(viewLabel)
			if tc {
				sb.WriteString("\x1b[0m")
				writeStyledOpen(&sb, overlay0, "", false)
			}
			sb.WriteString("  ")
			sb.WriteString(prefix)
			writeIntBytes(&sb, len(groups))
			sb.WriteString(suffix)
			if tc {
				sb.WriteString("\x1b[0m")
			}
			sb.WriteString(favChip)
			if ps != "" {
				writeSpaces(&sb, gap)
				sb.WriteString(ps)
			}
			headerWritten = true
		}
	}
	if !headerWritten {
		title := ansiStyled(iconWithSpace(icon)+T("library_title")+" · "+viewLabel, lavender, "", true)
		var count string
		if countSimple {
			var cb strings.Builder
			cb.Grow(len(prefix) + 12 + len(suffix) + 8)
			cb.WriteString("  ")
			cb.WriteString(prefix)
			writeIntBytes(&cb, len(groups))
			cb.WriteString(suffix)
			count = ansiStyled(cb.String(), overlay0, "", false)
		} else {
			count = ansiStyled(fmt.Sprintf("  "+countTmpl, len(groups)), overlay0, "", false)
		}
		header := title + count + favChip
		if !a.showMiniPlayer() && a.currentTrack != nil {
			remainW := innerW - strWidth(header) - 2
			if ps := a.buildCollapsedPlayStatus(remainW); ps != "" {
				gap := innerW - strWidth(header) - strWidth(ps)
				if gap < 1 {
					gap = 1
				}
				header = header + strings.Repeat(" ", gap) + ps
			}
		}
		sb.WriteString(clipToWidth(header, innerW))
	}
	sb.WriteByte('\n')
	sb.WriteString(panelDividerRow(innerW))
	sb.WriteByte('\n')

	const headerLines = 2
	maxRows := innerH - headerLines
	if maxRows < 0 {
		maxRows = 0
	}

	if len(groups) == 0 {
		if a.favoritesOnly || a.addedWindowDays > 0 {
			var filters []string
			if a.favoritesOnly {
				filters = append(filters, T("favorites_only_chip"))
			}
			if a.addedWindowDays > 0 {
				filters = append(filters, fmt.Sprintf(T("added_window_chip"), addedWindowLabel(a.addedWindowDays)))
			}
			lines := []string{
				T("filtered_empty_title"),
				strings.Join(filters, " · "),
				T("search_clear_hint") + " " + a.renderChip(actionClearFilter),
			}
			sb.WriteString(centerEmptyLines(lines, innerW, maxRows))
		} else {
			lines := []string{T("no_tracks_hint")}
			if chips := a.emptyHintChipsLine(actionReload, actionSettingsOpen); chips != "" {
				lines = append(lines, chips)
			}
			sb.WriteString(centerEmptyLines(lines, innerW, maxRows))
		}
		return a.renderLeftPanel(strings.TrimRight(sb.String(), "\n"), innerW, innerH)
	}

	// Left icon column width follows the actual display width of the active
	// icon set's album/artist glyph (+ one separating space); an empty glyph
	// keeps the 2-column blank placeholder.
	leftIconW := 0
	if ic := groupViewIcon(a.view); ic != "" {
		leftIconW = strWidth(ic) + 1
	}
	leftFixW := leftIconW
	if leftFixW < 2 {
		leftFixW = 2
	}
	// Right count column: wide enough for the widest localized count text in
	// this view (at least 10 cols), shrunk when the panel is narrow so the
	// middle title column keeps at least 4 cols.
	rightColW := 10
	maxN := a.albumGroupMaxN
	switch a.view {
	case libraryViewArtists:
		maxN = a.artistGroupMaxN
	case libraryViewGenres:
		maxN = a.genreGroupMaxN
	}
	if w, ok := countTextWidth(T("library_count"), maxN); ok {
		if w > rightColW {
			rightColW = w
		}
	} else {
		for _, g := range groups {
			text, ok := formatCountTemplate(T("library_count"), len(g.IDs))
			if !ok {
				text = fmt.Sprintf(T("library_count"), len(g.IDs))
			}
			if w := strWidth(text); w > rightColW {
				rightColW = w
			}
		}
	}
	if maxW := innerW - leftFixW - 4; rightColW > maxW {
		rightColW = maxW
	}
	if rightColW < 0 {
		rightColW = 0
	}
	midAvail := innerW - leftFixW - rightColW
	if midAvail < 4 {
		midAvail = 4
		if rest := innerW - leftFixW - midAvail; rest < rightColW {
			rightColW = rest
		}
		if rightColW < 0 {
			rightColW = 0
		}
	}

	ic := groupViewIcon(a.view)
	iconCol := strings.Repeat(" ", leftFixW)
	if ic != "" {
		iconCol = ic + " "
	}

	start, end := visibleWindow(a.groupCursor, len(groups), maxRows)
	a.setHitRegion(hitLocalGroups, borderW/2, innerW, topPad+tabBarH+borderH/2+headerLines, start, end-start, len(groups))
	visible := end - start
	if visible < 0 {
		visible = 0
	}
	sb.Grow(innerW*(visible+2) + 256)
	rowProfile := lipgloss.ColorProfile().Name()
	preW, sufW := strWidth(prefix), strWidth(suffix)
	for i := start; i < end; i++ {
		g := groups[i]
		isSelected := i == a.groupCursor

		title := a.groupTitle(g)
		var sub string
		if a.view == libraryViewAlbums {
			sub = a.groupSubtitle(g)
		}

		if countSimple {
			n := len(g.IDs)
			dw := digitsWidth(n)
			rw := preW + dw + sufW
			fits := rw <= rightColW
			titleW := strWidth(title)
			subW := 0
			if sub != "" {
				subW = strWidth(sub) + 3
			}
			midW := titleW + subW
			if midW <= midAvail {
				// Plain fitting row: write straight into the panel builder.
				row := func(s *strings.Builder) {
					s.WriteString(iconCol)
					s.WriteString(title)
					if sub != "" {
						s.WriteString(" · ")
						s.WriteString(sub)
					}
					if pad := midAvail - midW; pad > 0 {
						writeSpaces(s, pad)
					}
					if fits {
						if pad := rightColW - rw; pad > 0 {
							writeSpaces(s, pad)
						}
						s.WriteString(prefix)
						writeIntBytes(s, n)
						s.WriteString(suffix)
					} else {
						writeFitWidthLeftRow(s, prefix, n, suffix, rightColW)
					}
				}
				switch rowProfile {
				case "TrueColor":
					if isSelected {
						writeStyledOpen(&sb, text, surface0, true)
						row(&sb)
						sb.WriteString("\x1b[0m\n")
					} else {
						writeStyledOpen(&sb, subtext0, "", false)
						row(&sb)
						sb.WriteString("\x1b[0m\n")
					}
				case "Ascii":
					row(&sb)
					sb.WriteByte('\n')
				default:
					var lb strings.Builder
					row(&lb)
					if isSelected {
						sb.WriteString(ansiStyled(lb.String(), text, surface0, true) + "\n")
					} else {
						sb.WriteString(ansiStyled(lb.String(), subtext0, "", false) + "\n")
					}
				}
				continue
			}
		}

		mid := title
		if sub != "" {
			mid += " · " + sub
		}
		mid = fitWidth(mid, midAvail)

		writeRow := func(dst *strings.Builder) {
			dst.WriteString(iconCol)
			dst.WriteString(mid)
			if countSimple {
				writeFitWidthLeftRow(dst, prefix, len(g.IDs), suffix, rightColW)
			} else {
				text, ok := formatCountTemplate(countTmpl, len(g.IDs))
				if !ok {
					text = fmt.Sprintf(countTmpl, len(g.IDs))
				}
				dst.WriteString(fitWidthLeft(text, rightColW))
			}
		}
		switch rowProfile {
		case "TrueColor":
			if isSelected {
				writeStyledOpen(&sb, text, surface0, true)
			} else {
				writeStyledOpen(&sb, subtext0, "", false)
			}
			writeRow(&sb)
			sb.WriteString("\x1b[0m\n")
		case "Ascii":
			writeRow(&sb)
			sb.WriteByte('\n')
		default:
			var lb strings.Builder
			writeRow(&lb)
			if isSelected {
				sb.WriteString(ansiStyled(lb.String(), text, surface0, true))
			} else {
				sb.WriteString(ansiStyled(lb.String(), subtext0, "", false))
			}
			sb.WriteByte('\n')
		}
	}

	return a.renderLeftPanel(strings.TrimRight(sb.String(), "\n"), innerW, innerH)
}

// groupViewIcon returns the group-row glyph for the active grouped view.
func groupViewIcon(view libraryView) string {
	switch view {
	case libraryViewArtists:
		return iconArtist()
	case libraryViewGenres:
		return iconGenre()
	default:
		return iconAlbum()
	}
}

// splitCountTemplate splits a single-%d count template into its prefix,
// rendered number and suffix; ok is false when the template is not a simple
// single-%d format.
func splitCountTemplate(tmpl string) (pre, suf string, ok bool) {
	if strings.Count(tmpl, "%d") != 1 || strings.Count(tmpl, "%d") != strings.Count(tmpl, "%") {
		return "", "", false
	}
	idx := strings.Index(tmpl, "%d")
	return tmpl[:idx], tmpl[idx+2:], true
}

// formatCountTemplate fills a single-%d count template without fmt; ok is
// false for any other template so callers fall back to fmt.Sprintf.
func formatCountTemplate(tmpl string, n int) (string, bool) {
	pre, suf, ok := splitCountTemplate(tmpl)
	if !ok {
		return "", false
	}
	var b strings.Builder
	b.Grow(len(pre) + digitsWidth(n) + len(suf))
	b.WriteString(pre)
	writeIntBytes(&b, n)
	b.WriteString(suf)
	return b.String(), true
}
