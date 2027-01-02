package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/lonsty/music-tui/internal/store"
)

// renderPlaylistTab renders the full body for the Playlist tab.
// It dispatches to the list view or the track view depending on depth.
func (a *App) renderPlaylistTab() string {
	left := a.renderPlaylistList()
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

// renderPlaylistList renders the left panel of the Playlist tab.
// When depth == list it shows all playlists; when depth == tracks it shows
// the tracks inside the selected playlist (with an optional inline add-panel).
func (a *App) renderPlaylistList() string {
	innerW := a.trackListInnerW()
	innerH := a.panelInnerH()

	if a.depth == playlistDepthTracks {
		return a.renderPlaylistTracks(innerW, innerH)
	}
	return a.renderPlaylistListLevel(innerW, innerH)
}

// ── Playlist list level ───────────────────────────────────────────────────────

func (a *App) renderPlaylistListLevel(innerW, innerH int) string {
	var sb strings.Builder

	profile := lipgloss.ColorProfile().Name()
	searchActive := a.activeOvl == overlaySearch && a.activeTab == tabPlaylist && a.depth == playlistDepthList
	if searchActive {
		// Search mode: replace the title line with the search input and the
		// registry-generated input footer, matching renderSharedTrackList.
		a.syncSearchInputWidth(innerW)
		view := a.searchInput.View()
		if profile == "TrueColor" || profile == "Ascii" {
			var rb strings.Builder
			rb.Grow(innerW + 64)
			if profile == "TrueColor" {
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
		// Header — section title, optional active filter chip, play status.
		filterChip := ""
		if a.plListQuery != "" {
			filterChip = a.searchFilterChip(a.plListQuery)
		}
		if a.plListMissingOnly {
			filterChip += ansiStyled("  "+T("playlist_missing_only_chip"), yellow, "", true) + " " + a.renderChip(actionPlaylistListFilterMissing)
		}
		sortChipPrefixW := 0
		sortChipW := 0
		if chip := a.playlistListSortChip(); chip != "" {
			baseW := strWidth(iconWithSpace(iconPlaylist())) + strWidth(T("playlist_header")) + strWidth(filterChip)
			if baseW+strWidth(chip) <= innerW {
				sortChipPrefixW = baseW
				sortChipW = strWidth(chip)
				filterChip += chip
			}
		}
		if sortChipW > 0 && innerW > 0 {
			relX0 := sortChipPrefixW + 2
			relX1 := sortChipPrefixW + sortChipW - 1
			if relX1 >= innerW {
				relX1 = innerW - 1
			}
			if relX1 >= relX0 {
				a.frameSortHits = append(a.frameSortHits, sortChipHit{
					action: actionPlaylistListSort,
					x0:     borderW/2 + relX0,
					x1:     borderW/2 + relX1,
					y:      topPad + tabBarH + borderH/2,
				})
			}
		}
		headerWritten := false
		if profile == "TrueColor" || profile == "Ascii" {
			titleIcon := iconWithSpace(iconPlaylist())
			titleLabel := T("playlist_header")
			titleW := strWidth(titleIcon) + strWidth(titleLabel) + strWidth(filterChip)
			var ps string
			gap := 0
			if !a.showMiniPlayer() && a.currentTrack != nil {
				if ps = a.buildCollapsedPlayStatus(innerW - titleW - 2); ps != "" {
					gap = innerW - titleW - strWidth(ps)
					if gap < 1 {
						gap = 1
					}
				}
			}
			noCtl := !strings.ContainsAny(titleIcon+titleLabel+filterChip, "\n\t\r") &&
				!strings.ContainsAny(ps, "\n\t\r")
			if (titleW+gap+strWidth(ps) <= innerW || innerW <= 0) && noCtl {
				if profile == "TrueColor" {
					writeStyledOpen(&sb, lavender, "", true)
				}
				sb.WriteString(titleIcon)
				sb.WriteString(titleLabel)
				if profile == "TrueColor" {
					sb.WriteString("\x1b[0m")
				}
				sb.WriteString(filterChip)
				if ps != "" {
					writeSpaces(&sb, gap)
					sb.WriteString(ps)
				}
				headerWritten = true
			}
		}
		if !headerWritten {
			title := ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_header"), lavender, "", true) + filterChip
			header := title
			if !a.showMiniPlayer() && a.currentTrack != nil {
				remainW := innerW - strWidth(title) - 2
				if ps := a.buildCollapsedPlayStatus(remainW); ps != "" {
					gap := innerW - strWidth(title) - strWidth(ps)
					if gap < 1 {
						gap = 1
					}
					header = title + strings.Repeat(" ", gap) + ps
				}
			}
			sb.WriteString(clipToWidth(header, innerW))
		}
		sb.WriteByte('\n')
	}
	sb.WriteString(panelDividerRow(innerW))
	sb.WriteByte('\n')

	headerLines := 2
	if searchActive {
		headerLines = 3
	}

	// Inline input (new / rename).
	inputLines := 0
	if a.inputMode != playlistInputNone {
		var prompt string
		switch a.inputMode {
		case playlistInputRename:
			prompt = T("playlist_rename_prompt")
		case playlistInputImport:
			prompt = T("playlist_import_prompt")
		default:
			prompt = T("playlist_new_prompt")
		}
		promptText := ansiStyled(prompt+": ", yellow, "", true)
		a.syncNameInputWidth(innerW)
		sb.WriteString(clipToWidth(promptText+a.nameInput.View(), innerW) + "\n")
		sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputName), innerW) + "\n")
		inputLines = 2
	}

	maxRows := innerH - headerLines - inputLines
	if maxRows < 0 {
		maxRows = 0
	}

	if len(a.playlists) == 0 {
		lines := []string{T("playlist_empty")}
		if bd, ok := registry.bindingFor(actionPlaylistNew); ok {
			lines = append(lines, "❮"+bd.ShortKey+"❯ "+T(bd.LabelKey))
		}
		sb.WriteString(centerEmptyLines(lines, innerW, maxRows))
	} else if a.playlistListViewLen() == 0 {
		emptyMsg := fmt.Sprintf(T("no_search_results"), a.plListQuery)
		if a.plListQuery == "" && a.plListMissingOnly {
			emptyMsg = T("playlist_missing_filter_empty")
		}
		emptyText := emptyMsg + "\n" + T("search_clear_hint") +
			" " + a.renderChip(actionClearFilter)
		sb.WriteString(centerEmptyLines(strings.Split(emptyText, "\n"), innerW, maxRows))
	} else {
		// Use the cached right-column width (computed once when playlists
		// are loaded / modified) to avoid N DB queries per render frame.
		const leftFixW = 2
		midAvail, rightColW := playlistListCols(innerW, leftFixW, a.plListMaxColW)

		start, end := visibleWindow(a.listCursor, a.playlistListViewLen(), maxRows)
		a.setHitRegion(hitPlaylistList, borderW/2, innerW, topPad+tabBarH+borderH/2+headerLines+inputLines, start, end-start, a.playlistListViewLen())
		sb.Grow(innerW*(end-start+2) + 256)
		useFg := profile == "TrueColor"
		plain := profile == "Ascii"
		countPre, countSuf, countSimple := splitCountTemplate(T("playlist_track_count"))
		// TrueColor and Ascii rows are written straight into the panel
		// builder (the pre-rendered row is byte-identical to writing into a
		// temporary builder and appending its string), so no per-row scratch
		// buffer is allocated or copied.  ANSI256/ANSI still build a plain
		// line first and wrap it with ansiStyled.
		direct := useFg || plain
		var rb strings.Builder
		if !direct {
			rb.Grow(innerW + 64)
		}
		for i := start; i < end; i++ {
			pl := a.playlistListAt(i)
			isSelected := i == a.listCursor
			isFav := pl.ID == store.FavoritesPlaylistID

			dst := &sb
			if !direct {
				rb.Reset()
				dst = &rb
			}
			if useFg {
				if isSelected {
					writeStyledOpen(dst, text, surface0, true)
				} else {
					writeStyledOpen(dst, subtext0, "", false)
				}
			}
			// Left icon column (2 cols).
			if isFav {
				if !plain {
					writeOpenFgBoldHex(dst, mauve)
				}
				dst.WriteString(iconHeartFilled())
				dst.WriteByte(' ')
			} else {
				dst.WriteString("  ")
			}

			// Middle: playlist name (elastic, marquee on selected row).
			if isSelected {
				dst.WriteString(a.mqPlRow.Render(midAvail))
			} else {
				name := a.playlistDisplayName(pl)
				if nw := strWidth(name); nw <= midAvail {
					dst.WriteString(name)
					if nw < midAvail {
						writeSpaces(dst, midAvail-nw)
					}
				} else {
					dst.WriteString(fitWidth(name, midAvail))
				}
			}

			// Right: track count.  Truncate to the column so narrow panels
			// never wrap the count onto a second line.
			if !plain {
				writeOpenFgHex(dst, overlay0)
			}
			missSuffix := playlistListMissingSuffix(pl)
			if durSuffix := playlistListDurationSuffix(pl); durSuffix != "" {
				dst.WriteString(fitWidthLeft(fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)+durSuffix+missSuffix, rightColW))
			} else if countSimple && missSuffix == "" {
				writeFitWidthLeftRow(dst, countPre, pl.TrackCount, countSuf, rightColW)
			} else {
				dst.WriteString(fitWidthLeft(fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)+missSuffix, rightColW))
			}
			if direct {
				if useFg {
					dst.WriteString("\x1b[0m")
				}
				// No-colour terminals emit plain text: no SGR means the rows
				// stay colourless and the panel keeps the direct border path.
				dst.WriteByte('\n')
				continue
			}
			line := rb.String()
			if isSelected {
				sb.WriteString(ansiStyled(line, text, surface0, true) + "\n")
			} else {
				sb.WriteString(ansiStyled(line, subtext0, "", false) + "\n")
			}
		}
	}

	content := strings.TrimRight(sb.String(), "\n")
	return a.renderLeftPanel(content, innerW, innerH)
}

// ── Playlist track level ──────────────────────────────────────────────────────

func (a *App) renderPlaylistTracks(innerW, innerH int) string {
	if a.addingTracks {
		return a.renderPlaylistAddPanel(innerW, innerH)
	}
	return a.renderSharedTrackList(a.playlistTrackCtx(), innerW, innerH)
}

// renderPlaylistAddPanel renders the inline "add tracks" search panel that
// appears when a.addingTracks is true.  It is separate from the main track
// list so that the shared engine does not need to know about this mode.
func (a *App) renderPlaylistAddPanel(innerW, innerH int) string {
	var sb strings.Builder

	// Header: breadcrumb navigation — Playlists > playlist name + back hint.
	pl := a.currentPlaylist()
	profile := lipgloss.ColorProfile().Name()
	var header strings.Builder
	if profile == "TrueColor" || profile == "Ascii" {
		header.Grow(innerW + 128)
		if profile == "TrueColor" {
			writeStyledOpen(&header, lavender, "", true)
		}
		header.WriteString(iconWithSpace(iconPlaylist()))
		header.WriteString(T("playlist_header"))
		header.WriteString(breadcrumbSep())
		header.WriteString(a.playlistDisplayName(pl))
		if profile == "TrueColor" {
			header.WriteString("\x1b[0m")
			writeStyledOpen(&header, overlay0, "", false)
		}
		header.WriteString("  ")
		header.WriteString(T("playlist_back_hint"))
		if profile == "TrueColor" {
			header.WriteString("\x1b[0m")
		}
		if strWidth(header.String()) > innerW {
			title := ansiStyled(
				iconWithSpace(iconPlaylist())+T("playlist_header")+
					breadcrumbSep()+a.playlistDisplayName(pl), lavender, "", true)
			backHint := ansiStyled("  "+T("playlist_back_hint"), overlay0, "", false)
			header.Reset()
			header.WriteString(clipToWidth(title+backHint, innerW))
		}
	} else {
		title := ansiStyled(
			iconWithSpace(iconPlaylist())+T("playlist_header")+
				breadcrumbSep()+a.playlistDisplayName(pl), lavender, "", true)
		backHint := ansiStyled("  "+T("playlist_back_hint"), overlay0, "", false)
		header.WriteString(clipToWidth(title+backHint, innerW))
	}
	sb.WriteString(header.String())
	sb.WriteByte('\n')
	sb.WriteString(panelDividerRow(innerW))
	sb.WriteByte('\n')

	// Search input row, registry footer, then divider. The footer sits
	// directly below the input, matching the library search panel. Size the
	// input so long queries scroll horizontally with the cursor visible.
	a.syncAddInputWidth(innerW)
	var inputRow strings.Builder
	if profile == "TrueColor" || profile == "Ascii" {
		inputRow.Grow(innerW + 64)
		if profile == "TrueColor" {
			writeStyledOpen(&inputRow, yellow, "", true)
			inputRow.WriteString(iconSearch())
			inputRow.WriteByte(' ')
			inputRow.WriteString("\x1b[0m")
		} else {
			inputRow.WriteString(iconSearch())
			inputRow.WriteByte(' ')
		}
		inputRow.WriteString(a.addInput.View())
		row := inputRow.String()
		if strWidth(row) > innerW {
			row = clipToWidth(ansiStyled(iconSearch()+" ", yellow, "", true)+a.addInput.View(), innerW)
		}
		sb.WriteString(row)
	} else {
		prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
		sb.WriteString(clipToWidth(prompt+a.addInput.View(), innerW))
	}
	sb.WriteByte('\n')
	sb.WriteString(clipToWidth(a.renderFooterChips(scopeInputAddTracks), innerW))
	sb.WriteByte('\n')
	sb.WriteString(panelDividerRow(innerW))
	sb.WriteByte('\n')

	const fixedRows = 5
	maxRows := innerH - fixedRows
	if maxRows < 0 {
		maxRows = 0
	}

	a.renderAddTrackResults(&sb, innerW, maxRows)

	content := strings.TrimRight(sb.String(), "\n")
	return a.renderLeftPanel(content, innerW, innerH)
}

// renderAddTrackResults renders search results inside the add-tracks panel.
func (a *App) renderAddTrackResults(sb *strings.Builder, innerW, maxRows int) {
	results := a.addResults
	if len(results) == 0 {
		sb.WriteString(centerEmptyLines([]string{T("playlist_add_no_results")}, innerW, maxRows))
		return
	}

	// Track IDs already in this playlist for ✓ marking, reused across frames
	// from the cached set.  Delta changes from the current add-tracks session
	// are checked directly per visible row so recently toggled tracks show the
	// correct icon immediately.
	inSet := a.playlistTrackSet()
	inPlaylist := func(id string) bool {
		if v := a.addDelta[id]; v != 0 {
			return v > 0
		}
		_, ok := inSet[id]
		return ok
	}

	// Column widths are identical for every row; compute them once.
	const leftFixW = 2
	rightColW := a.trackRightColW(innerW, leftFixW)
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

	start, end := visibleWindow(a.addCursor, len(results), maxRows)
	a.setHitRegion(hitAddTracks, borderW/2, innerW, topPad+tabBarH+borderH/2+5, start, end-start, len(results))
	if end > start {
		sb.Grow((end - start) * (innerW + 64))
	}
	checkIcon := ""
	profile := lipgloss.ColorProfile().Name()
	for i := start; i < end; i++ {
		idx := results[i]
		if idx < 0 || idx >= len(a.tracks) {
			continue
		}
		t := a.tracks[idx]
		isSelected := i == a.addCursor

		leftIcon := "  "
		if inPlaylist(t.ID) {
			if isSelected {
				// fgColorBoldBg has no trailing reset so the selection background
				// fills the entire row; it returns plain text in Ascii, keeping
				// the direct border path eligible.
				leftIcon = fgColorBoldBg(iconCheck(), mauve, surface0) + " "
			} else {
				if checkIcon == "" {
					checkIcon = fgColorBold(iconCheck(), mauve) + " "
				}
				leftIcon = checkIcon
			}
		}
		if isSelected {
			writeRowPlainProfile(sb, profile, leftIcon, t, midAvail, rightColW, text, surface0, true)
		} else {
			writeRowPlainProfile(sb, profile, leftIcon, t, midAvail, rightColW, subtext0, "", false)
		}
		sb.WriteByte('\n')
	}
}

// currentPlaylist returns the playlist currently open in depth == tracks.
// Returns a zero Playlist if the cursor is out of range.
func (a *App) currentPlaylist() store.Playlist {
	return a.playlistListAt(a.listCursor)
}

// applyAddFilter rebuilds a.addResults from a.tracks using the addInput query.
// It uses the same matcher as the Local tab search.
func (a *App) applyAddFilter() {
	a.ensurePlayCountsForQuery(a.addInput.Value())
	a.addResults = selectTrackIndicesWithStats(a.tracks, a.addInput.Value(), a.formatPref, a.playCounts)
	if a.addCursor >= len(a.addResults) {
		a.addCursor = len(a.addResults) - 1
	}
	if a.addCursor < 0 {
		a.addCursor = 0
	}
}

// playlistListDurationSuffix returns the " · mm:ss" suffix shown after the
// track count in the playlist list, or "" when the playlist has no known
// total duration.
// playlistListMissingSuffix returns the " · N missing" suffix shown after the
// playlist's track count when it has dangling playlist_tracks rows.
func playlistListMissingSuffix(pl store.Playlist) string {
	if pl.MissingCount <= 0 {
		return ""
	}
	return fmt.Sprintf(T("playlist_missing_suffix"), pl.MissingCount)
}

func playlistListDurationSuffix(pl store.Playlist) string {
	if pl.TotalDuration <= 0 {
		return ""
	}
	label := formatQueueTotalDuration(pl.TotalDuration)
	if label == "" {
		return ""
	}
	return " · " + label
}

// playlistListCols returns the middle-column and right-count-column widths
// for the playlist list level.  maxColW is the cached widest count text width
// (at least 4).  When the panel is too narrow for the minimum middle column
// plus the right column, the right column shrinks (possibly to 0) so rows
// stay within innerW without wrapping.
func playlistListCols(innerW, leftFixW, maxColW int) (midAvail, rightColW int) {
	rightColW = maxColW
	if rightColW < 4 {
		rightColW = 4
	}
	midAvail = innerW - leftFixW - rightColW
	if midAvail < 4 {
		midAvail = 4
		if rest := innerW - leftFixW - midAvail; rest < rightColW {
			rightColW = rest
		}
		if rightColW < 0 {
			rightColW = 0
		}
	}
	return midAvail, rightColW
}

// writeOpenFgHex writes a foreground-only 24-bit SGR prefix matching
// fgColor's TrueColor byte output without wrapping a string.  Callers skip it
// in the colourless Ascii profile, where rows stay plain text.
func writeOpenFgHex(b *strings.Builder, fgHex string) {
	var buf [32]byte
	p := append(buf[:0], 0x1b, '[')
	p = appendSGRColor(p, "38;2;", fgHex)
	p = append(p, 'm')
	b.Write(p)
}

// writeOpenFgBoldHex writes a bold foreground 24-bit SGR prefix matching
// fgColorBold's TrueColor prefix byte output.  Callers skip it in Ascii.
func writeOpenFgBoldHex(b *strings.Builder, fgHex string) {
	var buf [32]byte
	p := append(buf[:0], 0x1b, '[', '1', ';')
	p = appendSGRColor(p, "38;2;", fgHex)
	p = append(p, 'm')
	b.Write(p)
}
