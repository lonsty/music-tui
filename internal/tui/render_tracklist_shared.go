package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/library"
)

// searchFilterChip returns the header chip showing the active search filter
// followed by the clear-filter chip.  For TrueColor and Ascii with the
// common single-%s template it writes the styled pieces into one small
// builder; other cases keep the legacy ansiStyled concatenation.
func (a *App) searchFilterChip(q string) string {
	profile := lipgloss.ColorProfile().Name()
	tmpl := T("search_filter_active")
	idx := strings.Index(tmpl, "%s")
	if (profile != "TrueColor" && profile != "Ascii") || idx < 0 ||
		strings.Count(tmpl, "%") != 1 {
		return ansiStyled("  "+fmt.Sprintf(tmpl, q), yellow, "", true) +
			" " + a.renderChip(actionClearFilter)
	}
	pre := tmpl[:idx]
	suf := tmpl[idx+2:]
	var b strings.Builder
	b.Grow(len(pre) + len(q) + len(suf) + 96)
	if profile == "TrueColor" {
		writeStyledOpen(&b, yellow, "", true)
	}
	b.WriteString("  ")
	b.WriteString(pre)
	b.WriteString(q)
	b.WriteString(suf)
	if profile == "TrueColor" {
		b.WriteString("\x1b[0m")
	}
	b.WriteByte(' ')
	b.WriteString(a.renderChip(actionClearFilter))
	return b.String()
}

// favoritesOnlyChip renders the header chip shown while the Local library
// favorites-only filter is active, naming the F key that turns it off.
func (a *App) favoritesOnlyChip() string {
	if !a.favoritesFilterActive() {
		return ""
	}
	return ansiStyled("  "+T("favorites_only_chip"), yellow, "", true) + " " + a.renderChip(actionFavoritesOnly)
}

// overlayFavoritesOnlyChip renders the header chip shown while an overlay's
// favorites-only filter is active (F turns it off).
func (a *App) overlayFavoritesOnlyChip(on bool) string {
	if !on {
		return ""
	}
	return ansiStyled("  "+T("favorites_only_chip"), yellow, "", true) + " " + a.renderChip(actionFavoritesOnly)
}

// localSortChip returns the Local library track list header sort chip for a
// non-default sort field or descending direction, or "" for the default
// artist/album ascending order.
func (a *App) localSortChip() string {
	if a.sortOrder == library.SortArtistAlbum && !a.sortDesc {
		return ""
	}
	return sortFieldChip(sortOrderLabel(a.sortOrder), a.sortDesc)
}

// playlistSortChip returns the playlist track-level header sort chip for a
// non-default sort field or descending direction, or "" for the default.
func (a *App) playlistSortChip() string {
	if a.plSortOrder == library.SortArtistAlbum && !a.plSortDesc {
		return ""
	}
	return sortFieldChip(sortOrderLabel(a.plSortOrder), a.plSortDesc)
}

// playlistListSortChip returns the playlist list header sort chip for a
// chosen field or descending order, or "" for the default ascending order.
func (a *App) playlistListSortChip() string {
	if a.plListSort == playlistListSortDefault && !a.plListSortDesc {
		return ""
	}
	return sortFieldChip(playlistListSortLabel(a.plListSort), a.plListSortDesc)
}

// playlistOverlaySortChip returns the add-to-playlist overlay title sort chip
// (or the reverse chip while ovlSortRev is active), or "" when the overlay
// uses the default ascending order.
func (a *App) playlistOverlaySortChip() string {
	if a.ovlSortOrder == playlistListSortDefault && !a.ovlSortDesc && !a.ovlSortRev {
		return ""
	}
	if a.ovlSortRev {
		return sortFieldChip(T("hint_reverse"), false)
	}
	return sortFieldChip(playlistListSortLabel(a.ovlSortOrder), a.ovlSortDesc)
}

// trackListEmptyText returns the multi-line empty-state text for a track
// list with no visible rows.  A search query shows the no-results text with a
// clear hint; otherwise an active favorites-only or recently-added filter
// explains that the filters hid every track and offers the clear-filter chip;
// a genuinely empty list falls back to the context's own empty message and
// action hints.
func (a *App) trackListEmptyText(ctx TrackListContext, searchQuery string) string {
	if searchQuery != "" && ctx.ShowSearchBar {
		return fmt.Sprintf(T("no_search_results"), searchQuery) + "\n" + T("search_clear_hint") +
			" " + a.renderChip(actionClearFilter)
	}
	var filters []string
	if ctx.ShowFavoritesChip && a.favoritesFilterActive() {
		filters = append(filters, T("favorites_only_chip"))
	}
	if ctx.ShowAddedWindowChip && a.addedWindowDays > 0 {
		filters = append(filters, fmt.Sprintf(T("added_window_chip"), addedWindowLabel(a.addedWindowDays)))
	}
	if len(filters) > 0 {
		return T("filtered_empty_title") + "\n" + strings.Join(filters, " · ") + "\n" +
			T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
	}
	emptyKey := ctx.EmptyMsg
	if emptyKey == "" {
		emptyKey = "no_tracks_hint"
	}
	emptyText := T(emptyKey)
	if chips := a.emptyHintChipsLine(ctx.EmptyHints...); chips != "" {
		emptyText += "\n" + chips
	}
	return emptyText
}

// emptyHintChipsLine joins the registry-generated key chips of the given
// actions with two spaces.  Unknown actions are skipped; an empty list
// of usable bindings yields "" so callers can omit the line.
func (a *App) emptyHintChipsLine(actions ...ActionID) string {
	var chips []string
	for _, action := range actions {
		if bd, ok := registry.bindingFor(action); ok {
			chips = append(chips, "❮"+bd.ShortKey+"❯ "+T(bd.LabelKey))
		}
	}
	return strings.Join(chips, "  ")
}

// renderSharedTrackList renders a track-list panel using the supplied
// TrackListContext.  It produces the full bordered panel (header + divider +
// rows) at the given dimensions and is the single source of truth for track-
// list rendering shared between the Local and Playlist tabs.
func (a *App) renderSharedTrackList(ctx TrackListContext, innerW, innerH int) string {
	if innerW < 1 {
		innerW = 1
	}
	if innerH < 1 {
		innerH = 1
	}
	var sb strings.Builder
	rows := innerH
	if rows < 1 {
		rows = 1
	}
	sb.Grow(innerW*rows + 512)

	// ── Header ───────────────────────────────────────────────────────────────
	searchActive := ctx.ShowSearchBar && a.activeOvl == overlaySearch
	// Read the input value once per frame: textinput.Value allocates a copy
	// of its rune buffer, and the header and empty-state checks both need it.
	searchQuery := strings.TrimSpace(a.searchInput.Value())
	if searchActive {
		// Search mode: replace the title line with the search input and the
		// registry-generated input footer. Size the input so long queries
		// scroll horizontally with the cursor visible instead of being
		// clipped from the right.
		a.syncSearchInputWidth(innerW)
		view := a.searchInput.View()
		prof := lipgloss.ColorProfile().Name()
		if prof == "TrueColor" || prof == "Ascii" {
			var rb strings.Builder
			rb.Grow(innerW + 64)
			if prof == "TrueColor" {
				writeStyledOpen(&rb, yellow, "", true)
				rb.WriteString(iconSearch())
				rb.WriteByte(' ')
				rb.WriteString("\x1b[0m")
			} else {
				rb.WriteString(iconSearch())
				rb.WriteByte(' ')
			}
			rb.WriteString(view)
			row := rb.String()
			if strWidth(row) > innerW {
				row = clipToWidth(ansiStyled(iconSearch()+" ", yellow, "", true)+view, innerW)
			}
			sb.WriteString(row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			sb.WriteString(clipToWidth(prompt+view, innerW))
		}
		sb.WriteByte('\n')
		sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputSearch), innerW))
		sb.WriteByte('\n')
	} else {
		title := ctx.HeaderTitle()

		// Track count annotation.
		total := ctx.Count()
		playPos := -1
		if a.currentTrack != nil {
			playPos = ctx.PlayingPos(a.currentTrack.ID)
		}
		countW := trackListCountWidth(playPos, total)
		var durText string
		durW := 0
		if ctx.TotalDuration != nil {
			// Build the " · <total>" annotation into a stack-free builder once
			// per frame instead of fmt.Sprintf + strWidth over a fresh string.
			var db strings.Builder
			db.Grow(24)
			if w := writeTrackListDurationLabel(&db, T("track_list_total_duration"), ctx.TotalDuration()); w > 0 {
				durText = db.String()
				durW = w
			}
		}

		// Active search filter: keep it visible after the input closes so the
		// shortened list is never unexplained.
		var filterChip string
		if ctx.ShowSearchBar && a.activeOvl != overlaySearch {
			if searchQuery != "" {
				filterChip = a.searchFilterChip(searchQuery)
			}
			if ctx.ShowFavoritesChip && a.favoritesFilterActive() {
				filterChip += a.favoritesOnlyChip()
			}
			if ctx.ShowAddedWindowChip {
				filterChip += a.addedWindowChip()
			}
		}
		// Sort chip: shown only when the active sort is non-default or
		// descending and the header has width budget for it; a narrow header
		// drops the chip instead of overflowing or wrapping.
		sortChipPrefixW := 0
		sortChipW := 0
		if ctx.SortChip != nil && !searchActive {
			if chip := ctx.SortChip(); chip != "" {
				baseW := strWidth(title) + countW + durW + strWidth(filterChip) + strWidth(ctx.HeaderRight())
				if baseW+strWidth(chip) <= innerW {
					sortChipPrefixW = strWidth(title) + countW + durW + strWidth(filterChip)
					sortChipW = strWidth(chip)
					filterChip += chip
				}
			}
		}
		if ctx.SortAction != "" && sortChipW > 0 && !searchActive && innerW > 0 {
			// Sort chips render as two leading spaces + label; the clickable
			// span covers the label only (after the leading spaces) and is
			// clipped to the visible content width.
			relX0 := sortChipPrefixW + 2
			relX1 := sortChipPrefixW + sortChipW - 1
			if relX1 >= innerW {
				relX1 = innerW - 1
			}
			if relX1 >= relX0 {
				a.frameSortHits = append(a.frameSortHits, sortChipHit{
					action: ctx.SortAction,
					x0:     borderW/2 + relX0,
					x1:     borderW/2 + relX1,
					y:      topPad + tabBarH + borderH/2,
				})
			}
		}

		// Right annotation (e.g. "← Playlists" for the playlist track level).
		rightAnnotation := ctx.HeaderRight()

		// When collapsed, replace annotation with compact play status.
		var playStatus string
		if !a.showMiniPlayer() && a.currentTrack != nil {
			titleW := strWidth(title)
			filterW := strWidth(filterChip)
			rightAnnotationW := strWidth(rightAnnotation)
			remainW := innerW - titleW - countW - durW - filterW - rightAnnotationW - 2
			playStatus = a.buildCollapsedPlayStatus(remainW)
		}

		if playStatus != "" {
			usedW := strWidth(title) + countW + durW + strWidth(filterChip) + strWidth(rightAnnotation)
			gap := innerW - usedW - strWidth(playStatus)
			if gap < 1 {
				gap = 1
			}
			lineW := usedW + gap + strWidth(playStatus)
			if lineW <= innerW && !strings.ContainsAny(title, "\n\t\r") &&
				!countHasControl(playPos) &&
				!strings.ContainsAny(filterChip, "\n\t\r") &&
				!strings.ContainsAny(rightAnnotation, "\n\t\r") &&
				!strings.ContainsAny(playStatus, "\n\t\r") {
				sb.WriteString(title)
				writeTrackListCount(&sb, playPos, total, overlay0)
				writeTrackListDuration(&sb, durText)
				sb.WriteString(filterChip)
				sb.WriteString(rightAnnotation)
				writeSpaces(&sb, gap)
				sb.WriteString(playStatus)
			} else {
				var hb strings.Builder
				hb.Grow(len(title) + countW + len(durText) + len(filterChip) + len(rightAnnotation) + gap + len(playStatus) + 128)
				hb.WriteString(title)
				writeTrackListCount(&hb, playPos, total, overlay0)
				writeTrackListDuration(&hb, durText)
				hb.WriteString(filterChip)
				hb.WriteString(rightAnnotation)
				writeSpaces(&hb, gap)
				hb.WriteString(playStatus)
				sb.WriteString(clipToWidth(hb.String(), innerW))
			}
			sb.WriteByte('\n')
		} else {
			if innerW > 0 && strWidth(title)+countW+durW+strWidth(filterChip)+strWidth(rightAnnotation) <= innerW &&
				!strings.ContainsAny(title, "\n\t\r") &&
				!countHasControl(playPos) &&
				!strings.ContainsAny(filterChip, "\n\t\r") &&
				!strings.ContainsAny(rightAnnotation, "\n\t\r") {
				sb.WriteString(title)
				writeTrackListCount(&sb, playPos, total, overlay0)
				writeTrackListDuration(&sb, durText)
				sb.WriteString(filterChip)
				sb.WriteString(rightAnnotation)
			} else {
				var hb strings.Builder
				hb.Grow(len(title) + countW + len(durText) + len(filterChip) + len(rightAnnotation) + 128)
				hb.WriteString(title)
				writeTrackListCount(&hb, playPos, total, overlay0)
				writeTrackListDuration(&hb, durText)
				hb.WriteString(filterChip)
				hb.WriteString(rightAnnotation)
				sb.WriteString(clipToWidth(hb.String(), innerW))
			}
			sb.WriteByte('\n')
		}
	}
	sb.WriteString(panelDividerRow(innerW))
	sb.WriteByte('\n')

	headerLines := 2
	if searchActive {
		headerLines = 3
	}
	maxRows := innerH - headerLines
	if maxRows < 0 {
		maxRows = 0
	}

	// ── Row rendering ────────────────────────────────────────────────────────
	total := ctx.Count()
	cursor := *ctx.CursorPos

	if total == 0 {
		emptyText := a.trackListEmptyText(ctx, searchQuery)
		sb.WriteString(centerEmptyLines(strings.Split(emptyText, "\n"), innerW, maxRows))
		content := strings.TrimRight(sb.String(), "\n")
		return a.renderLeftPanel(content, innerW, innerH)
	}

	start, end := visibleWindow(cursor, total, maxRows)
	if ctx.HitKind != hitNone {
		a.setHitRegion(ctx.HitKind, borderW/2, innerW, topPad+tabBarH+borderH/2+headerLines, start, end-start, total)
	}

	// Column widths are identical for every row; compute them once.
	const leftFixW = 2
	favColW := 0
	if a.favoriteSetReady {
		favColW = 2
	}
	rightColW := a.trackRightColW(innerW, leftFixW+favColW)
	midAvail := innerW - leftFixW - favColW - rightColW
	if midAvail < 4 {
		midAvail = 4
		// The panel is too narrow for the minimum middle column plus the
		// right column: shrink the right column so the row never wraps.
		if rest := innerW - leftFixW - favColW - midAvail; rest < rightColW {
			rightColW = rest
		}
		if rightColW < 0 {
			rightColW = 0
		}
	}

	rowProfile := lipgloss.ColorProfile().Name()
	for i := start; i < end; i++ {
		t := ctx.TrackAt(i)
		isSelected := i == cursor
		isPlaying := a.currentTrack != nil && a.currentTrack.ID == t.ID

		// ── Left: favorite marker (when loaded) + playing icon (2 cols) ────
		icon := "  "
		if isPlaying {
			icon = iconPlaying() + " "
		}
		if mark, ok := a.favoriteMark(t.ID); ok {
			icon = mark + icon
		}

		// ── Cells: icon (2 cols) | middle | right (fit to column) ─────────
		// Most rows are plain (not playing, not scrolling): write them
		// straight into the panel builder in one styled segment.
		var plainMid bool
		if ctx.UseMarquee {
			plainMid = !isSelected && !isPlaying
		} else {
			plainMid = !isPlaying
		}
		if plainMid {
			if isSelected {
				writeRowPlainProfile(&sb, rowProfile, icon, t, midAvail, rightColW, text, surface0, true)
			} else {
				writeRowPlainProfile(&sb, rowProfile, icon, t, midAvail, rightColW, subtext0, "", false)
			}
			sb.WriteByte('\n')
			continue
		}

		if ctx.UseMarquee && !isPlaying {
			if writeSelectedMarqueeRow(&sb, icon, a.mqRow, t, midAvail, rightColW, text, surface0, true) {
				sb.WriteByte('\n')
				continue
			}
		}

		rightText := trackRightColText(&t)
		rightPadded := fitWidthLeft(rightText, rightColW)
		midText := rowMidText(t)
		var midPadded string

		if ctx.UseMarquee {
			// Local tab: use marquee for the selected row.
			switch {
			case isPlaying && isSelected:
				core := strings.TrimRight(a.mqRow.Render(midAvail), " ")
				coreW := strWidth(core)
				midPadded = gradientTextBg(core, true, surface0, gradientColors...) +
					padRight("", midAvail-coreW)
			case isSelected:
				midPadded = a.mqRow.Render(midAvail)
			case isPlaying:
				cut := truncate(midText, midAvail)
				midPadded = gradientText(cut, true, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			default:
				midPadded = fitWidth(midText, midAvail)
			}
		} else {
			// Playlist / Online tab: static truncation.
			cut := truncate(midText, midAvail)
			switch {
			case isPlaying && isSelected:
				midPadded = gradientTextBg(cut, true, surface0, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			case isPlaying:
				midPadded = gradientText(cut, true, gradientColors...) +
					padRight("", midAvail-strWidth(cut))
			default:
				midPadded = fitWidth(cut, midAvail)
			}
		}

		// ── Assemble and write the row ────────────────────────────────────
		switch {
		case isPlaying && isSelected:
			writeStyled(&sb, "", surface0, true,
				fgColorBoldBg(icon, blue, surface0),
				midPadded,
				fgColorBoldBg(rightPadded, blue, surface0))
		case isPlaying:
			writeStyled(&sb, "", "", true,
				fgColorBold(icon, blue),
				midPadded,
				fgColorBold(rightPadded, blue))
		case isSelected:
			writeStyled(&sb, text, surface0, true, icon, midPadded, rightPadded)
		default:
			writeStyled(&sb, subtext0, "", false, icon, midPadded, rightPadded)
		}
		sb.WriteByte('\n')
	}

	content := strings.TrimRight(sb.String(), "\n")
	return a.renderLeftPanel(content, innerW, innerH)
}

// splitTwoCountTemplate splits a template with exactly two %d placeholders
// and no other % verbs into its pre, middle and suffix parts.
func splitTwoCountTemplate(tmpl string) (pre, mid, suf string, ok bool) {
	if strings.Count(tmpl, "%d") != 2 || strings.Count(tmpl, "%") != 2 {
		return "", "", "", false
	}
	first := strings.Index(tmpl, "%d")
	pre = tmpl[:first]
	rest := tmpl[first+2:]
	second := strings.Index(rest, "%d")
	if second < 0 {
		return "", "", "", false
	}
	return pre, rest[:second], rest[second+2:], true
}

// trackListCountText formats the header track-count annotation:
// "  N/M tracks" while a playing track is visible, otherwise "  N tracks".
// The localized templates are split and the numbers written with
// writeIntBytes; unexpected templates fall back to fmt.Sprintf.
func trackListCountText(playPos, total int) string {
	var sb strings.Builder
	sb.Grow(32)
	sb.WriteString("  ")
	if playPos >= 0 {
		if pre, mid, suf, ok := splitTwoCountTemplate(T("library_count_playing")); ok {
			sb.WriteString(pre)
			writeIntBytes(&sb, playPos+1)
			sb.WriteString(mid)
			writeIntBytes(&sb, total)
			sb.WriteString(suf)
			return sb.String()
		}
		return fmt.Sprintf("  "+T("library_count_playing"), playPos+1, total)
	}
	if pre, suf, ok := splitCountTemplate(T("library_count")); ok {
		sb.WriteString(pre)
		writeIntBytes(&sb, total)
		sb.WriteString(suf)
		return sb.String()
	}
	return fmt.Sprintf("  "+T("library_count"), total)
}

// trackListCountParts returns the split parts of the localized track-count
// template for the given playing position (-1 when no playing track is
// visible in the list).
func trackListCountParts(playPos int) (pre, mid, suf string, two, ok bool) {
	if playPos >= 0 {
		pre, mid, suf, ok = splitTwoCountTemplate(T("library_count_playing"))
		return pre, mid, suf, true, ok
	}
	pre, suf, ok = splitCountTemplate(T("library_count"))
	return pre, "", suf, false, ok
}

// trackListCountWidth returns the display width of trackListCountText without
// formatting it, falling back to strWidth for unexpected templates.
func trackListCountWidth(playPos, total int) int {
	if pre, mid, suf, two, ok := trackListCountParts(playPos); ok {
		w := 2 + strWidth(pre) + digitsWidth(total) + strWidth(suf)
		if two {
			w += digitsWidth(playPos+1) + strWidth(mid)
		}
		return w
	}
	return strWidth(trackListCountText(playPos, total))
}

// writeTrackListCount writes the styled track-count annotation directly into
// sb, matching writeStyled(sb, fg, "", false, trackListCountText(playPos, total)).
func writeTrackListCount(sb *strings.Builder, playPos, total int, fg string) {
	pre, mid, suf, two, ok := trackListCountParts(playPos)
	profile := lipgloss.ColorProfile().Name()
	if ok && (profile == "TrueColor" || profile == "Ascii") {
		styled := profile == "TrueColor" && fg != ""
		if styled {
			writeStyledOpen(sb, fg, "", false)
		}
		sb.WriteString("  ")
		sb.WriteString(pre)
		if two {
			writeIntBytes(sb, playPos+1)
			sb.WriteString(mid)
		}
		writeIntBytes(sb, total)
		sb.WriteString(suf)
		if styled {
			sb.WriteString("\x1b[0m")
		}
		return
	}
	sb.WriteString(ansiStyled(trackListCountText(playPos, total), fg, "", false))
}

// writeTrackListDuration writes the header total-duration suffix, styled like
// the track-count annotation.  An empty text writes nothing.
func writeTrackListDuration(sb *strings.Builder, text string) {
	if text == "" {
		return
	}
	profile := lipgloss.ColorProfile().Name()
	if profile == "TrueColor" || profile == "Ascii" {
		if profile == "TrueColor" {
			writeStyledOpen(sb, overlay0, "", false)
		}
		sb.WriteString(text)
		if profile == "TrueColor" {
			sb.WriteString("\x1b[0m")
		}
		return
	}
	sb.WriteString(ansiStyled(text, overlay0, "", false))
}

// countHasControl reports whether any part of the localized track-count
// template contains a newline, tab or carriage return.
func countHasControl(playPos int) bool {
	pre, mid, suf, _, ok := trackListCountParts(playPos)
	if !ok {
		return strings.ContainsAny(trackListCountText(playPos, 0), "\n\t\r")
	}
	return strings.ContainsAny(pre, "\n\t\r") || strings.ContainsAny(mid, "\n\t\r") || strings.ContainsAny(suf, "\n\t\r")
}
