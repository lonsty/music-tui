package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// settingsLabel renders a settings field label: bold lavender normally, bold
// mauve on a surface0 background when the field is active.
func settingsLabel(s string, active bool) string {
	if active {
		return ansiStyled(s, mauve, surface0, true)
	}
	return ansiStyled(s, lavender, "", true)
}

// settingsValue renders a settings field value: text colour, with a surface0
// background when the field is active.  Multi-line values fall back to
// lipgloss so per-line styling stays identical.
func settingsValue(s string, active bool) string {
	if strings.ContainsAny(s, "\n\r") {
		st := lipgloss.NewStyle().Foreground(lipgloss.Color(text))
		if active {
			st = st.Background(lipgloss.Color(surface0))
		}
		return st.Render(s)
	}
	if active {
		return ansiStyled(s, text, surface0, false)
	}
	return ansiStyled(s, text, "", false)
}

// settingsRowLine paints an active settings row with the surface0 background
// across the full lineW, matching styleSettingsSelected.Width(lineW).Render(line).
func settingsRowLine(line string, lineW int) string {
	profile := lipgloss.ColorProfile().Name()
	if profile == "Ascii" && lineW >= 1 && !strings.ContainsAny(line, "\n\t\r") {
		// Ascii emits no styling: a row that fits is just padded to lineW.
		if w := strWidth(line); w <= lineW {
			if w == lineW {
				return line
			}
			var b strings.Builder
			b.Grow(len(line) + lineW - w)
			b.WriteString(line)
			writeSpaces(&b, lineW-w)
			return b.String()
		}
	}
	if profile != "TrueColor" || lineW < 1 ||
		strings.ContainsAny(line, "\n\t\r") || strWidth(line) > lineW {
		return lipgloss.NewStyle().
			Background(lipgloss.Color(surface0)).
			Width(lineW).
			Render(line)
	}
	w := strWidth(line)
	var b strings.Builder
	b.Grow(len(line) + lineW + 64)
	writeStyledOpen(&b, "", surface0, false)
	b.WriteString(line)
	b.WriteString("\x1b[0m")
	if w < lineW {
		writeStyledOpen(&b, "", surface0, false)
		writeSpaces(&b, lineW-w)
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// overlayInnerW returns the usable content width (columns) for an overlay box
// given the current terminal width.  It subtracts the box border (2 cols each
// side = 2 total for RoundedBorder) and the horizontal padding defined by
// styleOverlayBox.Padding(1, 2) (2 cols each side = 4 total), plus a small
// outer margin so the box never touches the terminal edges.
//
//	available = a.W - border(2) - padding(4) - outerMargin(4)
//
// The result is clamped to [minW, idealW].
func (a *App) overlayInnerW(idealW, minW int) int {
	const boxBorderW = 2   // left + right border chars
	const boxPadW = 4      // Padding(1,2) → 2 left + 2 right
	const outerMarginW = 4 // keep 2 cols free on each side of the box
	avail := a.W - boxBorderW - boxPadW - outerMarginW
	// The terminal width is a hard limit: never expand past the space that
	// is actually available just to reach minW.
	if avail < 1 {
		avail = 1
	}
	if avail > idealW {
		avail = idealW
	}
	return avail
}

// All three overlays (help, info, settings) share the same ideal and minimum
// content widths so they appear the same size on wide terminals.
//
// idealOverlayW is derived from the widest help action string across both
// languages (Chinese "设置（音乐目录…）" = 58 cols) plus the key-chip column:
//
//	2(indent) + 14(keyColW) + 2(gap) + 58(maxAction) = 76
const (
	idealOverlayW = 72
	minOverlayW   = 28
)

// renderFooterChips builds an overlay footer from the registry. The last chip
// is always the cancel/close action.
func (a *App) renderFooterChips(s Scope) string {
	hints := a.footerHints(s)
	profile := lipgloss.ColorProfile().Name()
	var sb strings.Builder
	sb.Grow(16 + len(hints)*28)
	sb.WriteString("  ")
	col := 2
	var chips []footerChipSpan
	addSpan := func(h keyHint) {
		w := 2 + strWidth(h.key) + 1 + strWidth(h.label)
		chips = append(chips, footerChipSpan{action: h.action, x0: col, x1: col + w - 1})
		col += w + 2
	}
	if profile == "TrueColor" || profile == "Ascii" {
		tc := profile == "TrueColor"
		for _, h := range hints {
			if tc {
				writeStyledOpen(&sb, lavender, "", true)
			}
			sb.WriteString("❮")
			sb.WriteString(h.key)
			sb.WriteString("❯")
			if tc {
				sb.WriteString("\x1b[0m")
				writeStyledOpen(&sb, overlay0, "", false)
			}
			sb.WriteByte(' ')
			sb.WriteString(h.label)
			sb.WriteString("  ")
			if tc {
				sb.WriteString("\x1b[0m")
			}
			addSpan(h)
		}
		out := sb.String()
		if len(chips) > 0 {
			a.footerChipRel = append(a.footerChipRel, footerChipRel{raw: out, plain: ansi.Strip(out), chips: chips})
		}
		return out
	}
	for _, h := range hints {
		writeStyled(&sb, lavender, "", true, "❮", h.key, "❯")
		writeStyled(&sb, overlay0, "", false, " ", h.label, "  ")
		addSpan(h)
	}
	out := sb.String()
	if len(chips) > 0 {
		a.footerChipRel = append(a.footerChipRel, footerChipRel{raw: out, plain: ansi.Strip(out), chips: chips})
	}
	return out
}

// renderChip renders one registry chip for inline hints.
func (a *App) renderChip(action ActionID) string {
	bd, ok := registry.bindingFor(action)
	if !ok {
		return ""
	}
	return ansiStyled("❮"+bd.ShortKey+"❯", lavender, "", true)
}

// writeOverlayTitleRow writes an overlay title row (bold mauve prefix + title)
// into sb for TrueColor and Ascii profiles, matching ansiStyled(prefix+title,
// mauve, "", true).  It returns false for quantised profiles.
func writeOverlayTitleRow(sb *strings.Builder, prefix, title string) bool {
	profile := lipgloss.ColorProfile().Name()
	switch profile {
	case "TrueColor":
		writeStyledOpen(sb, mauve, "", true)
		sb.WriteString(prefix)
		sb.WriteString(title)
		sb.WriteString("\x1b[0m")
		return true
	case "Ascii":
		sb.WriteString(prefix)
		sb.WriteString(title)
		return true
	}
	return false
}

// writeOverlayBodyRow writes "  " + styled text into sb for TrueColor and
// Ascii profiles, matching "  " + ansiStyled(text, fg, "", false).
func writeOverlayBodyRow(sb *strings.Builder, text, fg string) bool {
	profile := lipgloss.ColorProfile().Name()
	switch profile {
	case "TrueColor":
		writeStyled(sb, fg, "", false, "  ", text)
		return true
	case "Ascii":
		sb.WriteString("  ")
		sb.WriteString(text)
		return true
	}
	return false
}

// ── Help overlay ──────────────────────────────────────────────────────────────

func (a *App) renderHelpOverlay() string {
	const keyColW = 14
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	actionW := innerW - 2 - keyColW - 2
	if actionW < 8 {
		actionW = 8
	}

	div := dividerRow(innerW, overlay0)
	profile := lipgloss.ColorProfile().Name()
	fast := profile == "TrueColor" || profile == "Ascii"
	tc := profile == "TrueColor"

	styledRow := func(b *strings.Builder, s, fg string) {
		if tc {
			writeStyled(b, fg, "", false, s)
			return
		}
		if fast {
			b.WriteString(s)
			return
		}
		b.WriteString(ansiStyled(s, fg, "", false))
	}

	var titleRows []string
	if a.activeOvl == overlayHelpSearch {
		// Search mode: the title row becomes the shared search input followed
		// by the input footer and divider, matching the other overlay searches.
		a.syncSearchInputWidth(innerW)
		view := a.searchInput.View()
		if fast {
			var rb strings.Builder
			rb.Grow(innerW + 64)
			if tc {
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
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var helpTitle string
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconHelp()), T("help_title")) {
				helpTitle = b.String()
			} else {
				helpTitle = ansiStyled(iconWithSpace(iconHelp())+T("help_title"), mauve, "", true)
			}
		}
		if a.helpQuery != "" {
			helpTitle += a.searchFilterChip(a.helpQuery)
		}
		titleRows = []string{helpTitle, div}
	}

	renderBinding := func(h keyHint) string {
		action := h.label
		if strWidth(action) > actionW {
			action = truncate(action, actionW)
		}
		chipW := 2 + strWidth(h.key)
		pad := 0
		if chipW < keyColW {
			pad = keyColW - chipW
		}
		var rb strings.Builder
		rb.Grow(2 + chipW + pad + 2 + len(action) + len(h.key) + 64)
		rb.WriteString("  ")
		if tc {
			writeStyledOpen(&rb, lavender, "", true)
			rb.WriteString("❮")
			rb.WriteString(h.key)
			rb.WriteString("❯")
			rb.WriteString("\x1b[0m")
		} else if fast {
			rb.WriteString("❮")
			rb.WriteString(h.key)
			rb.WriteString("❯")
		} else {
			rb.WriteString(ansiStyled("❮"+h.key+"❯", lavender, "", true))
		}
		if pad > 0 {
			writeSpaces(&rb, pad)
		}
		rb.WriteString("  ")
		if tc {
			writeStyledOpen(&rb, text, "", false)
			rb.WriteString(action)
			rb.WriteString("\x1b[0m")
		} else if fast {
			rb.WriteString(action)
		} else {
			rb.WriteString(ansiStyled(action, text, "", false))
		}
		return rb.String()
	}

	q := strings.TrimSpace(a.helpQuery)
	if a.activeOvl == overlayHelpSearch {
		q = strings.TrimSpace(a.searchInput.Value())
	}
	var helpTokens []library.SearchToken
	if q != "" {
		helpTokens = library.TokenizeSearch(q)
	}
	var bodyRows []string
	for _, sec := range a.helpSectionsRendered(a.currentContextScope()) {
		rows := sec.rows
		if len(helpTokens) > 0 {
			rows = nil
			for _, row := range sec.rows {
				if library.SearchTermsMatch([]string{row.key, row.label}, helpTokens) {
					rows = append(rows, row)
				}
			}
			if len(rows) == 0 {
				continue
			}
		}
		if fast {
			var b strings.Builder
			b.Grow(len(sec.title) + 64)
			styledRow(&b, "  "+sec.title, overlay0)
			bodyRows = append(bodyRows, b.String())
		} else {
			bodyRows = append(bodyRows, ansiStyled("  "+sec.title, overlay0, "", false))
		}
		for _, row := range rows {
			bodyRows = append(bodyRows, renderBinding(row))
		}
		bodyRows = append(bodyRows, "")
	}
	if len(helpTokens) > 0 && len(bodyRows) == 0 {
		emptyText := fmt.Sprintf(T("no_search_results"), q) + "\n" + T("search_clear_hint") +
			" " + a.renderChip(actionHelpSearch)
		bodyRows = []string{centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)}
	}

	var closeHint string
	if fast {
		var b strings.Builder
		b.Grow(len(T("help_close_key")) + 64)
		styledRow(&b, "  "+T("help_close_key"), overlay0)
		closeHint = b.String()
	} else {
		closeHint = ansiStyled("  "+T("help_close_key"), overlay0, "", false)
	}
	hintScope := scopeOverlayHelp
	if a.activeOvl == overlayHelpSearch {
		hintScope = scopeInputSearch
	}
	hintRows := []string{"", a.renderFooterChips(hintScope), closeHint}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Info overlay ──────────────────────────────────────────────────────────────

// formatInfoTimestamp renders t in the local timezone as "YYYY-MM-DD HH:MM";
// the zero time renders as "" (the info overlay omits the row).
// formatAudioInfo delegates to library.FormatAudioInfo so the CLI and the
// info overlay share one formatter.
func formatAudioInfo(t *library.Track) string {
	return library.FormatAudioInfo(t)
}

// formatFileSize delegates to library.FormatFileSize so the CLI and the info
// overlay share one formatter.
func formatFileSize(n int64) string {
	return library.FormatFileSize(n)
}

func formatInfoTimestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006-01-02 15:04")
}

func (a *App) renderInfoOverlay() string {
	t := a.infoTarget()

	// labelW: fixed width for the field-name column.
	// valueW: remaining width for the field value (adaptive).
	const labelW = 14
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	valueW := innerW - 2 - labelW - 2
	if valueW < 10 {
		valueW = 10
	}
	// indent aligns continuation lines with the value column.
	indent := strings.Repeat(" ", 2+labelW+2)

	div := dividerRow(innerW, overlay0)
	profile := lipgloss.ColorProfile().Name()
	fast := profile == "TrueColor" || profile == "Ascii"
	tc := profile == "TrueColor"
	var infoTitle string
	{
		var b strings.Builder
		if writeOverlayTitleRow(&b, iconWithSpace(iconInfo()), T("info_title")) {
			infoTitle = b.String()
		} else {
			infoTitle = ansiStyled(iconWithSpace(iconInfo())+T("info_title"), mauve, "", true)
		}
	}
	titleRows := []string{infoTitle, div}

	row := func(label, value string) []string {
		if value == "" {
			return nil
		}
		segments := wrapText(value, valueW)
		if !fast {
			labelText := ansiStyled(label, lavender, "", true)
			lw := strWidth(label)
			if lw < labelW {
				labelText += strings.Repeat(" ", labelW-lw)
			}
			var result []string
			for i, seg := range segments {
				v := ansiStyled(seg, text, "", false)
				if i == 0 {
					result = append(result, "  "+labelText+"  "+v)
				} else {
					result = append(result, indent+v)
				}
			}
			return result
		}
		lw := strWidth(label)
		var labelText string
		var b strings.Builder
		b.Grow(len(label) + labelW + 64)
		if tc {
			writeStyledOpen(&b, lavender, "", true)
		}
		b.WriteString(label)
		if lw < labelW {
			writeSpaces(&b, labelW-lw)
		}
		if tc {
			b.WriteString("\x1b[0m")
		}
		labelText = b.String()
		result := make([]string, 0, len(segments))
		for i, seg := range segments {
			var rb strings.Builder
			if i == 0 {
				rb.Grow(len(labelText) + len(seg) + 64)
				rb.WriteString("  ")
				rb.WriteString(labelText)
				rb.WriteString("  ")
			} else {
				rb.Grow(len(indent) + len(seg) + 32)
				rb.WriteString(indent)
			}
			if tc {
				writeStyledOpen(&rb, text, "", false)
				rb.WriteString(seg)
				rb.WriteString("\x1b[0m")
			} else {
				rb.WriteString(seg)
			}
			result = append(result, rb.String())
		}
		return result
	}

	var statRows [][]string
	if t != nil && a.infoStatsTrackID == t.ID && a.infoStats.PlayCount > 0 {
		statRows = append(statRows, row(T("label_play_count"), strconv.Itoa(a.infoStats.PlayCount)))
		if !a.infoStats.LastPlayedAt.IsZero() {
			rel := formatRelativePlayedAt(a.infoStats.LastPlayedAt, time.Now(), ActiveLang())
			if abs := formatInfoTimestamp(a.infoStats.LastPlayedAt); abs != "" {
				rel += " (" + abs + ")"
			}
			statRows = append(statRows, row(T("label_last_played"), rel))
		}
		if !a.infoStatsHistory.First.IsZero() {
			rel := formatRelativePlayedAt(a.infoStatsHistory.First, time.Now(), ActiveLang())
			if abs := formatInfoTimestamp(a.infoStatsHistory.First); abs != "" {
				rel += " (" + abs + ")"
			}
			statRows = append(statRows, row(T("label_first_played"), rel))
		}
		if len(a.infoStatsHistory.Recent) > 0 {
			segments := make([]string, 0, len(a.infoStatsHistory.Recent))
			for _, ts := range a.infoStatsHistory.Recent {
				if abs := formatInfoTimestamp(ts); abs != "" {
					segments = append(segments, abs)
				}
			}
			if len(segments) > 0 {
				lines := row(T("label_recent_plays"), segments[0])
				for _, seg := range segments[1:] {
					lines = append(lines, indent+seg)
				}
				statRows = append(statRows, lines)
			}
		}
	}
	if t != nil && a.infoStatsTrackID == t.ID && len(a.infoStatsPlaylists) > 0 {
		statRows = append(statRows, row(T("label_playlists"), strings.Join(a.infoStatsPlaylists, ", ")))
	}
	if t != nil && a.infoStatsTrackID == t.ID && a.infoStatsResumeMs > 0 {
		statRows = append(statRows, row(T("label_resume_at"), formatDuration(time.Duration(a.infoStatsResumeMs)*time.Millisecond)))
	}
	if t != nil && a.infoStatsTrackID == t.ID && a.infoStatsLyricsOffsetMs != 0 {
		statRows = append(statRows, row(T("label_lyrics_offset"), formatLyricsOffsetMs(a.infoStatsLyricsOffsetMs)))
	}

	var bodyRows []string
	bodyRows = append(bodyRows, "")
	if t != nil {
		fields := [][]string{
			row(T("label_title"), t.DisplayTitle()),
			row(T("label_artist"), displayArtist(*t)),
			row(T("label_album_artist"), library.SanitizeDisplayText(t.AlbumArtist)),
			row(T("label_album"), library.SanitizeDisplayText(t.Album)),
			row(T("label_year"), library.SanitizeDisplayText(t.Year)),
			row(T("label_added"), formatInfoTimestamp(t.AddedAt)),
			row(T("label_track"), library.SanitizeDisplayText(t.TrackNumber)),
			row(T("label_genre"), library.SanitizeDisplayText(t.Genre)),
			row(T("label_comment"), library.SanitizeDisplayText(t.Comment)),
			row(T("label_duration"), formatDuration(t.Duration)),
			row(T("label_format"), t.Format()),
			row(T("label_file_size"), formatFileSize(t.Size)),
			row(T("label_audio"), formatAudioInfo(t)),
		}
		if rg := overlayReplayGainText(t.ReplayGainDB, t.ReplayAlbumGainDB); rg != "" {
			fields = append(fields, row(T("label_replay_gain"), rg))
		}
		fields = append(fields, row(T("label_path"), library.SanitizeDisplayText(t.Path)))
		if t.Rating > 0 {
			fields = append(fields, row(T("label_rating"), ratingStars(t.Rating)))
		}
		fields = append(fields, statRows...)
		for _, lines := range fields {
			bodyRows = append(bodyRows, lines...)
		}
	} else {
		bodyRows = append(bodyRows, ansiStyled("  "+T("info_no_track"), overlay0, "", false))
	}

	hintRows := []string{"", a.renderFooterChips(scopeOverlayInfo),
		ansiStyled("  "+T("help_close_key"), overlay0, "", false)}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Settings overlay ──────────────────────────────────────────────────────────

func (a *App) renderSettingsOverlay() string {
	// lineW: total content width (adaptive), shared with the other overlays.
	// labelColW: fixed width for the label chip column (9 visible + 2 padding = 11).
	const labelColW = 11
	lineW := a.overlayInnerW(idealOverlayW, minOverlayW)
	inputW := lineW - labelColW - 4 // 2(indent) + 2(gap)
	if inputW < 8 {
		inputW = 8
	}

	sectionProfile := lipgloss.ColorProfile().Name()
	tc := sectionProfile == "TrueColor"
	fast := tc || sectionProfile == "Ascii"

	// directRow writes text wrapped in fg (and optional bg/bold) straight for
	// TrueColor; Ascii returns the plain text unchanged.
	directRow := func(text, fg, bg string, bold bool) string {
		if !fast {
			return ansiStyled(text, fg, bg, bold)
		}
		if !tc || (fg == "" && bg == "" && !bold) {
			return text
		}
		var b strings.Builder
		b.Grow(len(text) + 48)
		writeStyledOpen(&b, fg, bg, bold)
		b.WriteString(text)
		b.WriteString("\x1b[0m")
		return b.String()
	}

	title := directRow("  "+T("settings_title"), mauve, "", true)
	topDiv := dividerRow(lineW, overlay0)

	sectionLabel := func(label string) string {
		fill := lineW - strWidth(label) - 4
		if fill < 0 {
			fill = 0
		}
		if fast {
			var b strings.Builder
			b.Grow(len(label) + 3 + fill*3 + 32)
			if tc {
				writeStyledOpen(&b, overlay0, "", false)
			}
			b.WriteString("── ")
			b.WriteString(label)
			b.WriteByte(' ')
			for i := 0; i < fill; i++ {
				b.WriteString("─")
			}
			if tc {
				b.WriteString("\x1b[0m")
			}
			return b.String()
		}
		return ansiStyled("── "+label+" "+strings.Repeat("─", fill), overlay0, "", false)
	}

	// settingsField builds the label (padded to labelColW-2 visible columns and
	// styled) and completes a field row with a pre-rendered value.  On the fast
	// path the label styling is written directly, avoiding the repeated
	// strings.Repeat + ansiStyled concatenation per field.
	fieldLabel := func(text string, pad int, active bool) string {
		if !fast {
			return settingsLabel(text+strings.Repeat(" ", pad), active)
		}
		fg, bg := lavender, ""
		if active {
			fg, bg = mauve, surface0
		}
		if !tc {
			// Ascii fast path: plain padded label, no SGR.
			return text + strings.Repeat(" ", pad)
		}
		var b strings.Builder
		b.Grow(len(text) + pad + 48)
		writeStyledOpen(&b, fg, bg, true)
		b.WriteString(text)
		writeSpaces(&b, pad)
		b.WriteString("\x1b[0m")
		return b.String()
	}
	fieldValue := func(text string, active bool) string {
		if !fast {
			return settingsValue(text, active)
		}
		bg := ""
		if active {
			bg = surface0
		}
		return directRow(text, text, bg, false)
	}

	buildFieldLine := func(label, value string, active bool) string {
		if !active {
			var b strings.Builder
			b.Grow(len(label) + len(value) + 6)
			b.WriteString("  ")
			b.WriteString(label)
			b.WriteString("  ")
			b.WriteString(value)
			return b.String()
		}
		if !fast {
			sp := ansiStyled("  ", "", surface0, false)
			return settingsRowLine(sp+label+sp+value, lineW)
		}
		// TrueColor/Ascii active row: build the inner line once in a single
		// builder (surface0-padded "  "+label+"  "+value), then hand it to
		// settingsRowLine for the full-width background fill.  Ascii has no
		// styling, so the inner line is plain.
		if !tc {
			return settingsRowLine("  "+label+"  "+value, lineW)
		}
		var lb strings.Builder
		lb.Grow(len(label) + len(value) + 128)
		writeStyledOpen(&lb, "", surface0, false)
		lb.WriteString("  ")
		lb.WriteString("\x1b[0m")
		lb.WriteString(label)
		writeStyledOpen(&lb, "", surface0, false)
		lb.WriteString("  ")
		lb.WriteString("\x1b[0m")
		lb.WriteString(value)
		return settingsRowLine(lb.String(), lineW)
	}

	// ── Music Library section ─────────────────────────────────────────────
	dirActive := a.settingsActive == settingsFieldMusicDir
	dirPad := labelColW - 2 - strWidth(T("settings_dir_label"))
	if dirPad < 0 {
		dirPad = 0
	}
	dirLabel := fieldLabel(T("settings_dir_label"), dirPad, dirActive)
	var dirView string
	if dirActive && a.settingsEditing {
		a.musicDirInput.Width = inputW
		dirView = a.musicDirInput.View()
	} else {
		val := a.musicDirInput.Value()
		if strWidth(val) > inputW {
			val = ansi.TruncateLeft(val, strWidth(val)-inputW+1, "…")
		}
		dirView = fieldValue(val, dirActive)
	}
	dirLine := buildFieldLine(dirLabel, dirView, dirActive)
	reloadHint := "  " + a.renderChip(actionReload) + directRow(" "+T("settings_reload_hint"), overlay0, "", false)

	// ── 8-bit Conversion section ──────────────────────────────────────────
	optsActive := a.settingsActive == settingsFieldChipOpts
	optsPad := labelColW - 2 - strWidth(T("settings_opts_label"))
	if optsPad < 0 {
		optsPad = 0
	}
	optsLabel := fieldLabel(T("settings_opts_label"), optsPad, optsActive)
	var optsView string
	if optsActive && a.settingsEditing {
		a.settingsInput.Width = inputW
		optsView = a.settingsInput.View()
	} else {
		val := a.settingsInput.Value()
		if strWidth(val) > inputW {
			val = truncate(val, inputW)
		}
		optsView = fieldValue(val, optsActive)
	}
	optsLine := buildFieldLine(optsLabel, optsView, optsActive)
	optsHint := directRow("  "+T("settings_opts_hint"), overlay0, "", false)
	optsEx := directRow("  "+T("settings_opts_example"), overlay0, "", false)

	// ── Language section ──────────────────────────────────────────────────
	langActive := a.settingsActive == settingsFieldLanguage
	langPad := labelColW - 2 - strWidth(T("settings_lang_label"))
	if langPad < 0 {
		langPad = 0
	}
	langLabel := fieldLabel(T("settings_lang_label"), langPad, langActive)
	var langView string
	if ActiveLang() == LangZH {
		langView = fieldValue(T("settings_lang_zh"), langActive)
	} else {
		langView = fieldValue(T("settings_lang_en"), langActive)
	}
	langLine := buildFieldLine(langLabel, langView, langActive)

	// ── Format filter section ─────────────────────────────────────────────
	fmtActive := a.settingsActive == settingsFieldFormat
	fmtPad := labelColW - 2 - strWidth(T("settings_fmt_label"))
	if fmtPad < 0 {
		fmtPad = 0
	}
	fmtLabel := fieldLabel(T("settings_fmt_label"), fmtPad, fmtActive)
	fmtLine := buildFieldLine(fmtLabel, fieldValue(formatPrefLabel(a.formatPref), fmtActive), fmtActive)

	// ── Icon set section ───────────────────────────────────────────────────
	iconSetActive := a.settingsActive == settingsFieldIconSet
	iconSetPad := labelColW - 2 - strWidth(T("settings_icon_set_label"))
	if iconSetPad < 0 {
		iconSetPad = 0
	}
	iconSetLabel := fieldLabel(T("settings_icon_set_label"), iconSetPad, iconSetActive)
	iconSetLine := buildFieldLine(iconSetLabel, fieldValue(iconSetDisplayLabel(ActiveIconSet()), iconSetActive), iconSetActive)

	themeActive := a.settingsActive == settingsFieldTheme
	themePad := labelColW - 2 - strWidth(T("settings_theme_label"))
	if themePad < 0 {
		themePad = 0
	}
	themeLabel := fieldLabel(T("settings_theme_label"), themePad, themeActive)
	themeLine := buildFieldLine(themeLabel, fieldValue(themeDisplayLabel(ActiveTheme()), themeActive), themeActive)

	// ── Interface section ──────────────────────────────────────────────────
	rightModeActive := a.settingsActive == settingsFieldRightMode
	rightModePad := labelColW - 2 - strWidth(T("settings_right_mode_label"))
	if rightModePad < 0 {
		rightModePad = 0
	}
	rightModeLabel := fieldLabel(T("settings_right_mode_label"), rightModePad, rightModeActive)
	rightModeValue := T("settings_right_mode_player")
	if a.rightMode == rightPanelLyrics {
		rightModeValue = T("settings_right_mode_lyrics")
	}
	rightModeLine := buildFieldLine(rightModeLabel, fieldValue(rightModeValue, rightModeActive), rightModeActive)

	collapsedActive := a.settingsActive == settingsFieldCollapsed
	collapsedPad := labelColW - 2 - strWidth(T("settings_collapsed_label"))
	if collapsedPad < 0 {
		collapsedPad = 0
	}
	collapsedLabel := fieldLabel(T("settings_collapsed_label"), collapsedPad, collapsedActive)
	collapsedValue := T("settings_collapsed_off")
	if a.rightCollapsed {
		collapsedValue = T("settings_collapsed_on")
	}
	collapsedLine := buildFieldLine(collapsedLabel, fieldValue(collapsedValue, collapsedActive), collapsedActive)

	sortActive := a.settingsActive == settingsFieldSort
	sortPad := labelColW - 2 - strWidth(T("settings_sort_label"))
	if sortPad < 0 {
		sortPad = 0
	}
	sortLabel := fieldLabel(T("settings_sort_label"), sortPad, sortActive)
	sortLine := buildFieldLine(sortLabel, fieldValue(sortOrderLabel(a.sortOrder), sortActive), sortActive)

	onlineActive := a.settingsActive == settingsFieldOnlineLyrics
	onlinePad := labelColW - 2 - strWidth(T("settings_online_lyrics_label"))
	if onlinePad < 0 {
		onlinePad = 0
	}
	onlineLabel := fieldLabel(T("settings_online_lyrics_label"), onlinePad, onlineActive)
	onlineValue := T("settings_online_lyrics_off")
	if a.lyricsOnline {
		onlineValue = T("settings_online_lyrics_on")
	}
	onlineLine := buildFieldLine(onlineLabel, fieldValue(onlineValue, onlineActive), onlineActive)

	rgActive := a.settingsActive == settingsFieldReplayGain
	rgPad := labelColW - 2 - strWidth(T("settings_replay_gain_label"))
	if rgPad < 0 {
		rgPad = 0
	}
	rgLabel := fieldLabel(T("settings_replay_gain_label"), rgPad, rgActive)
	rgLine := buildFieldLine(rgLabel, fieldValue(replayGainModeDisplayLabel(ActiveReplayGainMode()), rgActive), rgActive)

	rmActive := a.settingsActive == settingsFieldResumeMemory
	rmPad := labelColW - 2 - strWidth(T("settings_resume_memory_label"))
	if rmPad < 0 {
		rmPad = 0
	}
	rmLabel := fieldLabel(T("settings_resume_memory_label"), rmPad, rmActive)
	rmLine := buildFieldLine(rmLabel, fieldValue(resumeMemoryDisplayLabel(ActiveResumeMemory()), rmActive), rmActive)

	eqActive := a.settingsActive == settingsFieldEQ
	eqPad := labelColW - 2 - strWidth(T("settings_eq_label"))
	if eqPad < 0 {
		eqPad = 0
	}
	eqLabel := fieldLabel(T("settings_eq_label"), eqPad, eqActive)
	eqLine := buildFieldLine(eqLabel, fieldValue(eqPresetDisplayLabel(ActiveEQPreset()), eqActive), eqActive)

	ssActive := a.settingsActive == settingsFieldSeekStep
	ssPad := labelColW - 2 - strWidth(T("settings_seek_step_label"))
	if ssPad < 0 {
		ssPad = 0
	}
	ssLabel := fieldLabel(T("settings_seek_step_label"), ssPad, ssActive)
	ssLine := buildFieldLine(ssLabel, fieldValue(seekStepLabel(ActiveSeekStep()), ssActive), ssActive)

	vsActive := a.settingsActive == settingsFieldVolumeStep
	vsPad := labelColW - 2 - strWidth(T("settings_volume_step_label"))
	if vsPad < 0 {
		vsPad = 0
	}
	vsLabel := fieldLabel(T("settings_volume_step_label"), vsPad, vsActive)
	vsLine := buildFieldLine(vsLabel, fieldValue(volumeStepLabel(ActiveVolumeStep()), vsActive), vsActive)

	rpActive := a.settingsActive == settingsFieldRecentPlays
	rpPad := labelColW - 2 - strWidth(T("settings_recent_plays_label"))
	if rpPad < 0 {
		rpPad = 0
	}
	rpLabel := fieldLabel(T("settings_recent_plays_label"), rpPad, rpActive)
	rpLine := buildFieldLine(rpLabel, fieldValue(recentPlaysLimitLabel(ActiveRecentPlaysLimit()), rpActive), rpActive)

	spActive := a.settingsActive == settingsFieldPlaybackSpeed
	spPad := labelColW - 2 - strWidth(T("settings_speed_label"))
	if spPad < 0 {
		spPad = 0
	}
	spLabel := fieldLabel(T("settings_speed_label"), spPad, spActive)
	spLine := buildFieldLine(spLabel, fieldValue(fmt.Sprintf("%.1fx", ActiveSpeed()), spActive), spActive)

	lsTopActive := a.settingsActive == settingsFieldLSTopLimit
	lsTopPad := labelColW - 2 - strWidth(T("settings_ls_top_limit_label"))
	if lsTopPad < 0 {
		lsTopPad = 0
	}
	lsTopLabel := fieldLabel(T("settings_ls_top_limit_label"), lsTopPad, lsTopActive)
	lsTopLine := buildFieldLine(lsTopLabel, fieldValue(strconv.Itoa(a.listeningStatsTopLimit()), lsTopActive), lsTopActive)

	losActive := a.settingsActive == settingsFieldLyricsOffsetStep
	losPad := labelColW - 2 - strWidth(T("settings_lyrics_offset_step_label"))
	if losPad < 0 {
		losPad = 0
	}
	losLabel := fieldLabel(T("settings_lyrics_offset_step_label"), losPad, losActive)
	losLine := buildFieldLine(losLabel, fieldValue(lyricsOffsetStepLabel(ActiveLyricsOffsetStep()), losActive), losActive)

	// ── Footer ────────────────────────────────────────────────────────────
	footerScope := scopeOverlaySettingsBrowse
	if a.settingsEditing {
		footerScope = scopeOverlaySettingsEdit
	}
	footer := a.renderFooterChips(footerScope)

	var titleRows []string
	if a.activeOvl == overlaySettingsSearch {
		a.syncSearchInputWidth(lineW)
		view := a.searchInput.View()
		if fast {
			var rb strings.Builder
			rb.Grow(lineW + 64)
			if tc {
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
			if strWidth(row) > lineW {
				row = clipToWidth(ansiStyled(iconSearch()+" ", yellow, "", true)+view, lineW)
			}
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, lineW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), lineW), topDiv)
	} else {
		if a.settingsQuery != "" {
			title += a.searchFilterChip(a.settingsQuery)
		}
		titleRows = []string{title, topDiv}
	}

	rowText := func(row settingsRow) string {
		switch row {
		case settingsRowSectionLib:
			return sectionLabel(T("settings_section_lib"))
		case settingsRowDir:
			return dirLine
		case settingsRowReload:
			return reloadHint
		case settingsRowSectionChip:
			return sectionLabel(T("settings_section_chip"))
		case settingsRowOpts:
			return optsLine
		case settingsRowOptsHint:
			return optsHint
		case settingsRowOptsEx:
			return optsEx
		case settingsRowSectionLang:
			return sectionLabel(T("settings_section_lang"))
		case settingsRowLang:
			return langLine
		case settingsRowSectionFmt:
			return sectionLabel(T("settings_section_fmt"))
		case settingsRowFmt:
			return fmtLine
		case settingsRowSectionIcon:
			return sectionLabel(T("settings_section_icon"))
		case settingsRowIcon:
			return iconSetLine
		case settingsRowTheme:
			return themeLine
		case settingsRowSectionUI:
			return sectionLabel(T("settings_section_ui"))
		case settingsRowRightMode:
			return rightModeLine
		case settingsRowCollapsed:
			return collapsedLine
		case settingsRowSort:
			return sortLine
		case settingsRowOnlineLyrics:
			return onlineLine
		case settingsRowReplayGain:
			return rgLine
		case settingsRowResumeMemory:
			return rmLine
		case settingsRowEQ:
			return eqLine
		case settingsRowSeekStep:
			return ssLine
		case settingsRowVolumeStep:
			return vsLine
		case settingsRowRecentPlays:
			return rpLine
		case settingsRowPlaybackSpeed:
			return spLine
		case settingsRowLSTopLimit:
			return lsTopLine
		case settingsRowLyricsOffsetStep:
			return losLine
		default:
			return ""
		}
	}
	fieldRow := map[settingsField]settingsRow{
		settingsFieldMusicDir:         settingsRowDir,
		settingsFieldChipOpts:         settingsRowOpts,
		settingsFieldLanguage:         settingsRowLang,
		settingsFieldFormat:           settingsRowFmt,
		settingsFieldIconSet:          settingsRowIcon,
		settingsFieldTheme:            settingsRowTheme,
		settingsFieldRightMode:        settingsRowRightMode,
		settingsFieldCollapsed:        settingsRowCollapsed,
		settingsFieldSort:             settingsRowSort,
		settingsFieldOnlineLyrics:     settingsRowOnlineLyrics,
		settingsFieldReplayGain:       settingsRowReplayGain,
		settingsFieldResumeMemory:     settingsRowResumeMemory,
		settingsFieldEQ:               settingsRowEQ,
		settingsFieldSeekStep:         settingsRowSeekStep,
		settingsFieldVolumeStep:       settingsRowVolumeStep,
		settingsFieldRecentPlays:      settingsRowRecentPlays,
		settingsFieldPlaybackSpeed:    settingsRowPlaybackSpeed,
		settingsFieldLSTopLimit:       settingsRowLSTopLimit,
		settingsFieldLyricsOffsetStep: settingsRowLyricsOffsetStep,
	}
	sectionForRow := func(row settingsRow) settingsRow {
		switch row {
		case settingsRowDir, settingsRowReload:
			return settingsRowSectionLib
		case settingsRowOpts, settingsRowOptsHint, settingsRowOptsEx:
			return settingsRowSectionChip
		case settingsRowLang:
			return settingsRowSectionLang
		case settingsRowFmt:
			return settingsRowSectionFmt
		case settingsRowIcon, settingsRowTheme:
			return settingsRowSectionIcon
		default:
			return settingsRowSectionUI
		}
	}
	var bodyRows []string
	filterActive := strings.TrimSpace(a.settingsQuery) != ""
	if filterActive {
		fields := a.settingsFilteredFields()
		if len(fields) == 0 {
			emptyText := fmt.Sprintf(T("no_search_results"), a.settingsQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionSettingsSearch)
			bodyRows = []string{centerEmptyLines(strings.Split(emptyText, "\n"), lineW, 1)}
		} else {
			lastSection := settingsRow(-1)
			bodyRows = append(bodyRows, "")
			for _, f := range fields {
				row := fieldRow[f]
				if sec := sectionForRow(row); sec != lastSection {
					if lastSection != settingsRow(-1) {
						bodyRows = append(bodyRows, "")
					}
					bodyRows = append(bodyRows, rowText(sec), "")
					lastSection = sec
				}
				bodyRows = append(bodyRows, rowText(row))
			}
			bodyRows = append(bodyRows, "")
		}
	} else {
		bodyRows = make([]string, 0, len(settingsBodyPlan))
		for _, row := range settingsBodyPlan {
			bodyRows = append(bodyRows, rowText(row))
		}
	}

	hintRows := []string{topDiv, footer}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, lineW)
}

// renderScrollableOverlay renders a scrollable modal overlay centred on screen.
//
// innerW is the content width (columns) computed by overlayInnerW.  Every row
// is clipped to innerW before being passed to lipgloss so the box never grows
// wider than intended regardless of what the callers put in the rows slices.
// scrollOverlayToCursor adjusts ovlScrollRow so that cursor stays inside the
// visible body of a scrollable overlay.
// overlayBodyAvail returns the approximate number of visible body rows in a
// scrollable overlay: terminal height minus overlay chrome (boxBorderH=2 +
// boxPadV=2 + outerMargin=2 + titleRows=2 + hintRows=2 = 10 fixed rows).
func (a *App) overlayBodyAvail() int {
	return a.overlayBodyAvailFor(2)
}

// overlayBodyAvailFor returns the visible body rows of a scrollable overlay
// whose hint section occupies hintRows rows (title is always 2 rows: title +
// divider; box border, vertical padding and outer margin are 2 rows each).
func (a *App) overlayBodyAvailFor(hintRows int) int {
	const fixedRows = 2 + 2 + 2 + 2 // border + pad + margin + title
	bodyAvail := a.H - fixedRows - hintRows
	if bodyAvail < 1 {
		bodyAvail = 1
	}
	return bodyAvail
}

func (a *App) scrollOverlayToCursor(cursor int) {
	bodyAvail := a.overlayBodyAvail()
	if cursor < a.ovlScrollRow {
		a.ovlScrollRow = cursor
	} else if cursor >= a.ovlScrollRow+bodyAvail {
		a.ovlScrollRow = cursor - bodyAvail + 1
	}
}

func (a *App) renderScrollableOverlay(titleRows, bodyRows, hintRows []string, innerW int) string {
	return a.renderScrollableOverlayLazy(titleRows, len(bodyRows), func(i int) string {
		return bodyRows[i]
	}, hintRows, innerW)
}

// renderScrollableOverlayLazy renders a scrollable modal overlay whose body
// rows are produced on demand: rowAt is only called for indices inside the
// visible window, so large lists (e.g. a long play queue) do not pay the cost
// of styling every row on each frame.  total is the number of logical body
// rows; when total is 0, rowAt is called with 0 to render the empty-state line.
// clipOverlayRow clips a pre-rendered overlay row to innerW visible columns.
// A single-line row that already fits is returned unchanged without going
// through lipgloss; everything else uses the MaxWidth style so the output is
// identical (ANSI-aware truncation, wrapping/control-character handling).
func clipOverlayRow(s string, innerW int, style lipgloss.Style) string {
	if !strings.ContainsAny(s, "\n\t\r") && strWidth(s) <= innerW {
		return s
	}
	return style.Render(s)
}

// clipRowMeasured clips a pre-rendered (possibly ANSI-coloured) row to innerW
// visible columns and returns it together with its display width.  A
// single-line row that already fits is returned unchanged with its measured
// width; anything else goes through the lazily built MaxWidth style and has
// width -1 (measured by the box renderer after clipping).
func clipRowMeasured(s string, innerW int, clipStyle *lipgloss.Style, clipStyleReady *bool) overlayBoxRow {
	if !strings.ContainsAny(s, "\n\t\r") {
		if w := strWidth(s); w <= innerW {
			return overlayBoxRow{text: s, width: w}
		}
	}
	if !*clipStyleReady {
		*clipStyle = lipgloss.NewStyle().MaxWidth(innerW)
		*clipStyleReady = true
	}
	return overlayBoxRow{text: clipStyle.Render(s), width: -1}
}

func (a *App) renderScrollableOverlayLazy(titleRows []string, total int, rowAt func(int) string, hintRows []string, innerW int) string {
	const boxBorderH = 2  // top + bottom rounded-border lines
	const boxPadV = 2     // styleOverlayBox.Padding(1, 2) → 1 top + 1 bottom
	const outerMargin = 2 // keep 1 blank line above and below the box

	// Build the MaxWidth clip style lazily: most rows already fit and never
	// need lipgloss style construction.
	var clipStyle lipgloss.Style
	clipStyleReady := false

	if total == 0 {
		total = 1
	}

	// Maximum usable rows inside the box (excluding the box's own border+padding).
	maxInner := a.H - boxBorderH - boxPadV - outerMargin
	if maxInner < len(titleRows)+len(hintRows)+1 {
		maxInner = len(titleRows) + len(hintRows) + 1
	}

	// Rows available for the body after reserving title + divider row + hint.
	bodyAvail := maxInner - len(titleRows) - len(hintRows)
	if bodyAvail < 1 {
		bodyAvail = 1
	}

	// Clamp scroll offset.
	maxOffset := total - bodyAvail
	if maxOffset < 0 {
		maxOffset = 0
	}
	offset := a.ovlScrollRow
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	a.ovlScrollRow = offset // write back clamped value

	// Visible body window: only these rows are rendered.
	end := offset + bodyAvail
	if end > total {
		end = total
	}

	// Build scroll indicator glyphs to embed in the hint row (no extra line).
	var scrollIndicator string
	if total > bodyAvail {
		up, down := " ", " "
		if offset > 0 {
			up = "↑"
		}
		if offset < maxOffset {
			down = "↓"
		}
		scrollIndicator = ansiStyled(" "+up+down, overlay0, "", false)
	}

	// Assemble title + visible body + hint rows in one slice, clipping and
	// measuring each row to innerW as it is written.  Widths are carried into
	// the box renderer so no row is scanned twice.
	nRows := len(titleRows) + (end - offset) + len(hintRows)
	var rbuf [64]overlayBoxRow
	all := rbuf[:0]
	if nRows > len(rbuf) {
		all = make([]overlayBoxRow, 0, nRows)
	}
	for _, r := range titleRows {
		all = append(all, clipRowMeasured(r, innerW, &clipStyle, &clipStyleReady))
	}
	for i := offset; i < end; i++ {
		all = append(all, clipRowMeasured(rowAt(i), innerW, &clipStyle, &clipStyleReady))
	}
	hintStart := len(all)
	for _, r := range hintRows {
		all = append(all, clipRowMeasured(r, innerW, &clipStyle, &clipStyleReady))
	}
	if scrollIndicator != "" && len(all) > hintStart {
		last := &all[len(all)-1]
		last.text += scrollIndicator
		last.width = -1
	}

	box, boxW := renderOverlayBoxRows(all, innerW)

	// Centre the box vertically when it fits; pin to top (with margin) when
	// the terminal is too short.  When the box width is known and the box
	// fits inside a.W, centring is padding each box line with left/right
	// spaces and surrounding it with blank lines — write that directly.
	if boxW > 0 && boxW <= a.W {
		// The centred box geometry shared by hit regions and footer chips.
		boxRows := nRows + 4 // border(2) + vertical padding(2)
		gap := (a.H - topPad) - boxRows
		top := topPad
		if gap > 0 {
			top += gap / 2
		}
		left := (a.W - boxW) / 2
		// Record the visible data-row rectangle for left-click hit testing
		// using the same centred-box geometry centerBoxDirect applies.
		if kind := a.overlayHitKind(); kind != hitNone {
			a.setHitRegion(kind, left+3, left+boxW-4, top+2+len(titleRows), offset, end-offset, total)
		}
		// Record clickable sort-chip rectangles on title rows.  Spans beyond
		// the visible content width are dropped or clipped, like footer chips.
		if len(a.sortChipRel) > 0 {
			contentW := boxW - 6
			for _, rel := range a.sortChipRel {
				if rel.row < 0 || rel.row >= len(titleRows) {
					continue
				}
				x1 := rel.x1
				if rel.x0 >= contentW {
					continue
				}
				if x1 >= contentW {
					x1 = contentW - 1
				}
				a.frameSortHits = append(a.frameSortHits, sortChipHit{
					action: rel.action,
					x0:     left + 3 + rel.x0,
					x1:     left + 3 + x1,
					y:      top + 2 + rel.row,
				})
			}
			a.sortChipRel = a.sortChipRel[:0]
		}
		// Record clickable footer chip rectangles for title/hint rows.
		if len(a.footerChipRel) > 0 {
			for i, r := range titleRows {
				a.attachFooterRowHits(r, innerW, top, left, i)
			}
			for i, r := range hintRows {
				a.attachFooterRowHits(r, innerW, top, left, len(titleRows)+(end-offset)+i)
			}
		}
		// centerBoxDirect pads every line to exactly a.W columns, so the
		// caller can skip the terminal-width clip pass.
		a.frameWidthSafe = true
		return centerBoxDirect(box, boxW, a.W, a.H-topPad, topPad)
	}
	return strings.Repeat("\n", topPad) +
		centerBlock(box, a.W, a.H-topPad)
}

// attachFooterRowHits converts the pending footer chip spans of one rendered
// overlay row to terminal coordinates.  row is the row text passed to the box
// renderer (possibly clipped to innerW); rowIndex is its index among the box
// rows including title rows, so the box's first content row is rowIndex 0 at
// terminal row top+2.
func (a *App) attachFooterRowHits(row string, innerW, top, left, rowIndex int) {
	if len(a.footerChipRel) == 0 || !strings.Contains(row, "❮") {
		return
	}
	plainRow := ansi.Strip(row)
	rowW := strWidth(plainRow)
	if rowW > innerW {
		rowW = innerW
	}
	for i := range a.footerChipRel {
		rel := &a.footerChipRel[i]
		if rel.used {
			continue
		}
		if plainRow != rel.plain {
			continue
		}
		// rowW is the visible row width after clipping to innerW.  Chips that
		// start past the visible width are dropped and chips cut by the clip
		// end at the last visible column.
		for _, c := range rel.chips {
			if c.x0 >= rowW {
				continue
			}
			x1 := c.x1
			if x1 >= rowW {
				x1 = rowW - 1
			}
			a.recordFooterChipHit(c.action, left+3+c.x0, left+3+x1, top+2+rowIndex)
		}
		rel.used = true
		return
	}
}

// ── Queue overlay ─────────────────────────────────────────────────────────────

func (a *App) renderQueueOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	// Resolve every queued ID to its library track once per frame: the total
	// duration, the aligned duration column and the visible rows all read the
	// same result instead of repeating N map lookups per pass.
	type queuedTrack struct {
		track *library.Track
		num   int
	}
	var qtBuf [64]queuedTrack
	var queued []queuedTrack
	if len(a.ids) <= len(qtBuf) {
		queued = qtBuf[:len(a.ids)]
	} else {
		queued = make([]queuedTrack, len(a.ids))
	}
	for i, id := range a.ids {
		q := queuedTrack{num: i + 1}
		if pos := a.trackPos(id); pos >= 0 && pos < len(a.tracks) {
			q.track = &a.tracks[pos]
		}
		queued[i] = q
	}

	// Total queue duration counts only tracks still present in the library.
	var totalDur time.Duration
	anyDur := false
	for i := range queued {
		if tr := queued[i].track; tr != nil && tr.Duration > 0 {
			totalDur += tr.Duration
			anyDur = true
		}
	}

	searchActive := a.activeOvl == overlayQueueSearch
	var titleRows []string
	if searchActive {
		// Search mode: the title row becomes the shared search input followed
		// by the input footer, matching the track-list search header.
		titleRows = make([]string, 0, 3)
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
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var queueTitle string
		hiddenChip := ""
		sortChip := ""
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconQueue()), T("queue_title")) {
				queueTitle = b.String()
			} else {
				queueTitle = ansiStyled(iconWithSpace(iconQueue())+T("queue_title"), mauve, "", true)
			}
			prefixW := strWidth(queueTitle)
			if a.qQuery != "" {
				prefixW += strWidth(a.searchFilterChip(a.qQuery))
			}
			if a.qFavoritesOnly {
				prefixW += strWidth(a.overlayFavoritesOnlyChip(true))
			}
			if a.qHideSkipped {
				if c := a.queueHideSkippedChip(); c != "" && prefixW+strWidth(c) <= innerW {
					hiddenChip = c
					prefixW += strWidth(c)
				}
			}
			if skipN := a.queueSkippedVisibleCount(); skipN > 0 {
				label := fmt.Sprintf(T("queue_skip_count"), skipN)
				if prefixW+2+strWidth(label) <= innerW {
					queueTitle += a.renderQueueTotalLabel(label)
					prefixW += 2 + strWidth(label)
				}
			}
			if totalLabel := formatQueueTotalDuration(totalDur); anyDur && totalLabel != "" {
				label := fmt.Sprintf(T("queue_total_duration"), totalLabel)
				if prefixW+2+strWidth(label) <= innerW {
					queueTitle += a.renderQueueTotalLabel(label)
					prefixW += 2 + strWidth(label)
				}
			}
			if a.qQuery == "" {
				if c := a.queueSortChip(); c != "" && prefixW+strWidth(c) <= innerW {
					sortChip = c
					a.recordOverlaySortChip(actionQueueSort, 0, prefixW+2, prefixW+strWidth(c)-1)
				}
			}
		}
		if a.qQuery != "" {
			queueTitle += a.searchFilterChip(a.qQuery)
		}
		queueTitle += a.overlayFavoritesOnlyChip(a.qFavoritesOnly)
		queueTitle += hiddenChip
		queueTitle += sortChip
		titleRows = []string{queueTitle, div}
	}

	viewLen := a.queueViewLen()
	missingText := T("queue_missing_track")
	// Measure the right-aligned duration column across all displayed rows.
	// Only the visible rows actually format their duration (into a stack
	// buffer), so large queues do not allocate one label string per entry.
	// Rows with missing or zero-duration tracks render as empty cells so the
	// column stays aligned; when no row has a duration the column disappears
	// and the overlay renders byte-identically to the plain layout.
	timeColW := 0
	if len(a.ids) > 0 && viewLen > 0 {
		for i := 0; i < viewLen; i++ {
			realIdx := a.queueIndexOf(i)
			if realIdx < 0 || realIdx >= len(queued) {
				continue
			}
			tr := queued[realIdx].track
			if tr == nil || tr.Duration <= 0 {
				continue
			}
			if w := durationTextWidth(tr.Duration); w > timeColW {
				timeColW = w
			}
		}
	}
	rowAt := func(i int) string {
		if len(a.ids) == 0 {
			return centerEmptyLines([]string{T("queue_empty")}, innerW, 1)
		}
		if viewLen == 0 {
			if a.qQuery == "" && a.qHideSkipped {
				emptyText := T("queue_hide_skipped_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			if a.qQuery == "" && a.qFavoritesOnly {
				emptyText := T("overlay_favorites_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			emptyText := fmt.Sprintf(T("no_search_results"), a.qQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		realIdx := a.queueIndexOf(i)
		if realIdx < 0 || realIdx >= len(queued) {
			return ""
		}
		id := a.ids[realIdx]
		q := queued[realIdx]
		title, artist := "", ""
		missing := true
		if q.track != nil {
			title = q.track.DisplayTitle()
			artist = displayArtist(*q.track)
			missing = false
		}
		num := q.num
		numW := digitsWidth(num)
		if numW < 2 {
			numW = 2
		}
		favMark, favOK := a.favoriteMark(id)
		favW := 0
		if favOK {
			favW = 2
		}
		textW := strWidth(missingText)
		if !missing {
			textW = strWidth(title) + 3 + strWidth(artist)
		}
		rowW := favW + numW + 2 + textW
		// Duration cell for this row: written from a stack buffer on the
		// visible-row pass, or empty when the track is missing/unknown.
		var tbuf [16]byte
		timeLen := 0
		if q.track != nil && q.track.Duration > 0 {
			timeLen = writeDuration(tbuf[:], 0, q.track.Duration)
		}
		timeW := 0
		if timeColW > 0 {
			timeW = timeColW + 2
			// Drop the duration cell when the row would no longer fit its
			// title and the aligned time column: the title must stay intact.
			if favW+numW+2+textW+timeW > innerW {
				timeLen = 0
				timeW = 0
			}
		}
		if timeW > 0 {
			rowW += timeW
		}
		selected := i == a.cursor
		skipped := a.isQueueSkipped(id)
		fg, bg := subtext0, ""
		if selected {
			fg, bg = text, surface0
		}
		if skipped && !selected {
			fg = overlay0
		}
		writeRow := func(b *strings.Builder) {
			if favOK {
				b.WriteString(favMark)
			}
			writeQueueNum(b, num)
			if skipped {
				b.WriteString("⊘ ")
			} else {
				b.WriteString("  ")
			}
			if missing {
				b.WriteString(missingText)
			} else {
				b.WriteString(title)
				b.WriteString(" · ")
				b.WriteString(artist)
			}
			if timeW > 0 {
				if pad := innerW - rowW; pad > 0 {
					writeSpaces(b, pad)
				}
				if gap := timeColW - timeLen; gap > 0 {
					writeSpaces(b, gap)
				}
				b.Write(tbuf[:timeLen])
			} else if pad := innerW - rowW; pad > 0 {
				writeSpaces(b, pad)
			}
		}
		if rowW > innerW && innerW > 0 {
			// Overlong rows keep the original styled-row + clipRow path so
			// the MaxWidth truncation matches byte for byte.
			var raw strings.Builder
			writeRow(&raw)
			return ansiStyled(padRight(raw.String(), innerW), fg, bg, selected)
		}
		profile := lipgloss.ColorProfile().Name()
		var row strings.Builder
		row.Grow(innerW + 64)
		if profile == "TrueColor" {
			writeStyledOpen(&row, fg, bg, selected)
		}
		writeRow(&row)
		switch profile {
		case "TrueColor":
			row.WriteString("\x1b[0m")
			return row.String()
		case "Ascii":
			return row.String()
		}
		return ansiStyled(row.String(), fg, bg, selected)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayQueue)}

	return a.renderScrollableOverlayLazy(titleRows, viewLen, rowAt, hintRows, innerW)
}

// formatQueueTotalDuration renders a queue total duration. Totals below one
// minute use "mm:ss", one hour or more adds an hour component ("h:mm:ss").
// Zero or negative durations return "".
func formatQueueTotalDuration(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(16)
	writeQueueTotalDuration(&b, d)
	return b.String()
}

// writeQueueTotalDuration writes d (positive) as mm:ss below one hour or
// H:MM:SS otherwise, matching formatQueueTotalDuration without an
// intermediate string.  It returns false for non-positive durations.
func writeQueueTotalDuration(b *strings.Builder, d time.Duration) bool {
	if d <= 0 {
		return false
	}
	if d < time.Hour {
		var buf [32]byte
		b.Write(buf[:writeDuration(buf[:], 0, d)])
		return true
	}
	hours := int(d / time.Hour)
	rem := d % time.Hour
	mins := int(rem / time.Minute)
	secs := int((rem % time.Minute) / time.Second)
	writeIntBytes(b, hours)
	b.WriteByte(':')
	if mins < 10 {
		b.WriteByte('0')
	}
	writeIntBytes(b, mins)
	b.WriteByte(':')
	if secs < 10 {
		b.WriteByte('0')
	}
	writeIntBytes(b, secs)
	return true
}

// writeTrackListDurationLabel writes the localized total-duration annotation
// (template + " · <duration>") directly into b and returns its display width.
// Single-%s templates are filled without fmt; anything else falls back to
// fmt.Sprintf so custom templates keep working.
func writeTrackListDurationLabel(b *strings.Builder, tmpl string, d time.Duration) int {
	if d <= 0 {
		return 0
	}
	if idx := strings.Index(tmpl, "%s"); idx >= 0 && strings.Count(tmpl, "%") == 1 {
		w := strWidth(tmpl[:idx])
		b.WriteString(tmpl[:idx])
		writeQueueTotalDuration(b, d)
		if w2 := queueTotalDurationWidth(d); w2 > 0 {
			w += w2
		}
		b.WriteString(tmpl[idx+2:])
		w += strWidth(tmpl[idx+2:])
		return w
	}
	label := formatQueueTotalDuration(d)
	if label == "" {
		return 0
	}
	text := fmt.Sprintf(tmpl, label)
	b.WriteString(text)
	return strWidth(text)
}

// renderQueueTotalLabel writes the "  Total h:mm:ss" suffix of the queue
// overlay title row.  On TrueColor the label is dimmed with overlay0; the
// title row's bold style was already reset by writeOverlayTitleRow, so the
// label opens and closes its own style and any filter chip that follows
// opens its own style again.
func (a *App) renderQueueTotalLabel(label string) string {
	profile := lipgloss.ColorProfile().Name()
	switch profile {
	case "TrueColor":
		var b strings.Builder
		b.WriteString("  ")
		writeStyledOpen(&b, overlay0, "", false)
		b.WriteString(label)
		b.WriteString("\x1b[0m")
		return b.String()
	case "Ascii":
		return "  " + label
	}
	return "  " + ansiStyled(label, overlay0, "", false)
}

// renderRecentOverlay renders the recently-played history overlay (5 key).
func (a *App) renderRecentOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	searchActive := a.activeOvl == overlayRecentSearch
	var titleRows []string
	if searchActive {
		// Search mode: the title row becomes the shared search input followed
		// by the input footer, matching the queue overlay search header.
		titleRows = make([]string, 0, 3)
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
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var recentTitle string
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconHistory()), T("recent_title")) {
				recentTitle = b.String()
			} else {
				recentTitle = ansiStyled(iconWithSpace(iconHistory())+T("recent_title"), mauve, "", true)
			}
		}
		if a.rQuery != "" {
			recentTitle += a.searchFilterChip(a.rQuery)
		}
		recentTitle += a.overlayFavoritesOnlyChip(a.rFavoritesOnly)
		if a.recentDays > 0 {
			recentTitle += windowChip(a.recentDays)
		}
		if chip := a.recentOverlaySortChip(); chip != "" && strWidth(recentTitle)+strWidth(chip) <= innerW {
			base := strWidth(recentTitle)
			a.recordOverlaySortChip(actionReplaySort, 0, base+2, base+strWidth(chip)-1)
			recentTitle += chip
		}
		titleRows = []string{recentTitle, div}
	}

	historyLen := len(a.recentTracks)
	viewLen := a.recentViewLen()
	now := time.Now()
	// Relative play times per visible-position row; the widest label sets the
	// right-aligned time column so rows line up.  Zero times render nothing.
	var timeLabels []string
	timeColW := 0
	if historyLen > 0 && viewLen > 0 {
		timeLabels = make([]string, viewLen)
		lang := ActiveLang()
		for i := 0; i < viewLen; i++ {
			realIdx := a.recentIndexOf(i)
			labels := formatRelativePlayedAt(recentPlayedAt(a, realIdx), now, lang)
			timeLabels[i] = labels
			if w := strWidth(labels); w > timeColW {
				timeColW = w
			}
		}
	}
	rowAt := func(i int) string {
		if historyLen == 0 {
			return centerEmptyLines([]string{T("recent_empty")}, innerW, 1)
		}
		if viewLen == 0 {
			if a.rQuery == "" {
				emptyText := T("overlay_favorites_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			emptyText := fmt.Sprintf(T("no_search_results"), a.rQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		realIdx := a.recentIndexOf(i)
		t := a.recentTracks[realIdx]
		title, artist := t.DisplayTitle(), displayArtist(t)
		playing := a.currentTrack != nil && a.currentTrack.ID == t.ID
		num := realIdx + 1
		numW := digitsWidth(num)
		if numW < 2 {
			numW = 2
		}
		if playing {
			if iw := strWidth(iconPlaying()); iw > numW {
				numW = iw
			}
		}
		timeLabel := ""
		if i < len(timeLabels) {
			timeLabel = timeLabels[i]
		}
		favMark, favOK := a.favoriteMark(t.ID)
		favW := 0
		if favOK {
			favW = 2
		}
		timeW := 0
		if timeColW > 0 {
			// Reserve the aligned column plus a two-space gap, but never let
			// it squeeze the title/artist below a minimal readable width.
			timeW = timeColW + 2
			if favW+numW+2+timeW+4 > innerW {
				timeLabel = ""
				timeW = 0
			}
		}
		titleW := strWidth(title)
		artistW := strWidth(artist)
		textW := titleW
		if artistW > 0 {
			textW += 3 + artistW
		}
		rowW := favW + numW + 2 + textW
		if timeW > 0 {
			rowW += timeW
		}
		selected := i == a.recentCursor
		fg, bg := subtext0, ""
		if selected {
			fg, bg = text, surface0
		}
		writeRow := func(b *strings.Builder) {
			if favOK {
				b.WriteString(favMark)
			}
			if playing {
				// Keep the playing icon inside the number column so the
				// title/artist column aligns with numbered rows.
				if pad := numW - strWidth(iconPlaying()); pad > 0 {
					writeSpaces(b, pad)
				}
				b.WriteString(iconPlaying())
			} else {
				writeQueueNum(b, num)
			}
			b.WriteString("  ")
			b.WriteString(title)
			if artistW > 0 {
				b.WriteString(" · ")
				b.WriteString(artist)
			}
			if timeW > 0 {
				if pad := innerW - rowW; pad > 0 {
					writeSpaces(b, pad)
				}
				if gap := timeColW - strWidth(timeLabel); gap > 0 {
					writeSpaces(b, gap)
				}
				b.WriteString(timeLabel)
			} else if pad := innerW - rowW; pad > 0 {
				writeSpaces(b, pad)
			}
		}
		if rowW > innerW && innerW > 0 {
			var raw strings.Builder
			writeRow(&raw)
			return ansiStyled(padRight(raw.String(), innerW), fg, bg, selected)
		}
		profile := lipgloss.ColorProfile().Name()
		var row strings.Builder
		row.Grow(innerW + 64)
		if profile == "TrueColor" {
			writeStyledOpen(&row, fg, bg, selected)
		}
		writeRow(&row)
		switch profile {
		case "TrueColor":
			row.WriteString("\x1b[0m")
			return row.String()
		case "Ascii":
			return row.String()
		}
		return ansiStyled(row.String(), fg, bg, selected)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayRecent)}

	return a.renderScrollableOverlayLazy(titleRows, viewLen, rowAt, hintRows, innerW)
}

// ── Delete-playlist confirm overlay ──────────────────────────────────────────

// renderDeletePlaylistOverlay renders a compact Yes/No confirm overlay for
// the "delete playlist" action.  It is intentionally minimal — just a title,
// the playlist name, and two key chips.
func (a *App) renderDeletePlaylistOverlay() string {
	const idealW = 44
	const minW = 28
	innerW := a.overlayInnerW(idealW, minW)
	div := dividerRow(innerW, overlay0)

	pl := a.currentPlaylist()
	if a.deletePlaylistID != "" {
		if locked, ok := a.playlistByID(a.deletePlaylistID); ok {
			pl = locked
		} else {
			pl = store.Playlist{ID: a.deletePlaylistID}
		}
	}
	plName := a.playlistDisplayName(pl)

	var delTitle string
	{
		var b strings.Builder
		if writeOverlayTitleRow(&b, iconWithSpace(iconPlaylist()), T("playlist_delete_title")) {
			delTitle = b.String()
		} else {
			delTitle = ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_delete_title"), mauve, "", true)
		}
	}
	titleRows := []string{delTitle, div}

	nameRow, confirmRow := "", ""
	{
		var b strings.Builder
		if writeOverlayBodyRow(&b, truncate(plName, innerW-2), text) {
			nameRow = b.String()
		} else {
			nameRow = "  " + ansiStyled(truncate(plName, innerW-2), text, "", false)
		}
	}
	{
		var b strings.Builder
		if writeOverlayBodyRow(&b, T("playlist_delete_confirm"), overlay0) {
			confirmRow = b.String()
		} else {
			confirmRow = "  " + ansiStyled(T("playlist_delete_confirm"), overlay0, "", false)
		}
	}
	bodyRows := []string{"", nameRow, "", confirmRow, ""}

	hintRows := []string{div, a.renderFooterChips(scopeConfirm)}

	return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
}

// ── Add-to-playlist overlay ───────────────────────────────────────────────────

// renderAddToPlaylistOverlay renders the playlist-picker overlay shown when
// the user presses 'a' in the Library tab.
func (a *App) renderAddToPlaylistOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	if a.activeOvl == overlayAddToPlaylistSearch && !a.overlayCreating {
		return a.renderAddToPlaylistSearchOverlay(innerW, div)
	}

	if a.overlayCreating {
		var createTitle string
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconPlaylist()), T("playlist_create_add_title")) {
				createTitle = b.String()
			} else {
				createTitle = ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_create_add_title"), mauve, "", true)
			}
		}
		titleRows := []string{createTitle, div}
		prompt := T("playlist_new_prompt") + ": "
		var promptRow string
		if prof := lipgloss.ColorProfile().Name(); prof == "TrueColor" || prof == "Ascii" {
			var b strings.Builder
			b.Grow(len(prompt) + len(a.nameInput.Value()) + 64)
			b.WriteString("  ")
			writeStyled(&b, yellow, "", true, prompt)
			b.WriteString(a.nameInput.View())
			promptRow = b.String()
		} else {
			promptRow = "  " + ansiStyled(prompt, yellow, "", true) + a.nameInput.View()
		}
		bodyRows := []string{"", promptRow, ""}
		hintRows := []string{div, a.renderFooterChips(scopeOverlayAddCreate)}
		return a.renderScrollableOverlay(titleRows, bodyRows, hintRows, innerW)
	}

	var addTitle string
	{
		var b strings.Builder
		if writeOverlayTitleRow(&b, iconWithSpace(iconPlaylist()), T("playlist_add_title")) {
			addTitle = b.String()
		} else {
			addTitle = ansiStyled(iconWithSpace(iconPlaylist())+T("playlist_add_title"), mauve, "", true)
		}
	}
	if a.ovlPlQuery != "" {
		addTitle += a.searchFilterChip(a.ovlPlQuery)
	}
	if chip := a.playlistOverlaySortChip(); chip != "" {
		base := strWidth(addTitle)
		a.recordOverlaySortChip(actionPlaylistListSort, 0, base+2, base+strWidth(chip)-1)
		addTitle += chip
	}
	titleRows := []string{addTitle, div}

	total := a.ovlPlaylistViewLen()
	if len(a.ovlPlaylists) == 0 {
		total = 0
	}
	profile := lipgloss.ColorProfile().Name()
	cursorPrefix := "  " + iconCursor() + " "
	cursorPrefixW := strWidth(cursorPrefix)
	const blankPrefixW = 4
	emptyRow := ""
	noMatch := len(a.ovlPlaylists) > 0 && a.ovlPlQuery != "" && total == 0
	if len(a.ovlPlaylists) == 0 {
		var eb strings.Builder
		if writeOverlayBodyRow(&eb, T("playlist_empty"), overlay0) {
			emptyRow = eb.String()
		} else {
			emptyRow = "  " + ansiStyled(T("playlist_empty"), overlay0, "", false)
		}
	}
	rowAt := func(i int) string {
		if noMatch {
			emptyText := fmt.Sprintf(T("no_search_results"), a.ovlPlQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		if total == 0 {
			return emptyRow
		}
		pl := a.ovlPlaylistAt(i)
		name := a.playlistDisplayName(pl)
		selected := i == a.ovlPlCursor
		prefix, prefixW := "    ", blankPrefixW
		if selected {
			prefix, prefixW = cursorPrefix, cursorPrefixW
		}
		nameW := strWidth(name)
		rowW := prefixW + nameW
		if rowW > innerW || innerW <= 0 {
			// Overlong rows keep the clipping path so truncation is exact.
			if selected {
				return ansiStyled(padRight(prefix+name, innerW), text, surface0, true)
			}
			return ansiStyled(padRight(prefix+name, innerW), subtext0, "", false)
		}
		var rb strings.Builder
		rb.Grow(max(innerW, 0) + 64)
		pad := innerW - rowW
		switch profile {
		case "TrueColor":
			if selected {
				writeStyledOpen(&rb, text, surface0, true)
				rb.WriteString(prefix)
				rb.WriteString(name)
				rb.WriteString("\x1b[0m")
				if pad > 0 {
					rb.WriteString("\x1b[48;2;")
					writeHexColor(&rb, "", surface0)
					rb.WriteByte('m')
					writeSpaces(&rb, pad)
					rb.WriteString("\x1b[0m")
				}
			} else {
				writeStyledOpen(&rb, subtext0, "", false)
				rb.WriteString(prefix)
				rb.WriteString(name)
				rb.WriteString("\x1b[0m")
				writeSpaces(&rb, pad)
			}
		case "Ascii":
			rb.WriteString(prefix)
			rb.WriteString(name)
			writeSpaces(&rb, pad)
		default:
			if selected {
				rb.WriteString(ansiStyled(padRight(prefix+name, innerW), text, surface0, true))
			} else {
				rb.WriteString(ansiStyled(padRight(prefix+name, innerW), subtext0, "", false))
			}
		}
		return rb.String()
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayAddList)}

	return a.renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)
}

// renderAddToPlaylistSearchOverlay renders the search-input variant of the
// add-to-playlist overlay: the title row becomes the shared search input and
// the footer lists the search-input chips.
func (a *App) renderAddToPlaylistSearchOverlay(innerW int, div string) string {
	a.syncSearchInputWidth(innerW)
	view := a.searchInput.View()
	prof := lipgloss.ColorProfile().Name()
	var inputRow string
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
		inputRow = rb.String()
		if strWidth(inputRow) > innerW {
			inputRow = clipToWidth(ansiStyled(iconSearch()+" ", yellow, "", true)+view, innerW)
		}
	} else {
		prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
		inputRow = clipToWidth(prompt+view, innerW)
	}
	titleRows := []string{
		inputRow,
		clipToWidth(a.renderFooterChips(scopeInputSearch), innerW),
		div,
	}
	total := a.ovlPlaylistViewLen()
	if len(a.ovlPlaylists) == 0 {
		total = 0
	}
	noMatch := len(a.ovlPlaylists) > 0 && a.ovlPlQuery != "" && total == 0
	emptyRow := ""
	if len(a.ovlPlaylists) == 0 {
		var eb strings.Builder
		if writeOverlayBodyRow(&eb, T("playlist_empty"), overlay0) {
			emptyRow = eb.String()
		} else {
			emptyRow = "  " + ansiStyled(T("playlist_empty"), overlay0, "", false)
		}
	}
	cursorPrefix := "  " + iconCursor() + " "
	cursorPrefixW := strWidth(cursorPrefix)
	const blankPrefixW = 4
	rowAt := func(i int) string {
		if noMatch {
			emptyText := fmt.Sprintf(T("no_search_results"), a.ovlPlQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		if total == 0 {
			return emptyRow
		}
		pl := a.ovlPlaylistAt(i)
		name := a.playlistDisplayName(pl)
		selected := i == a.ovlPlCursor
		prefix, prefixW := "    ", blankPrefixW
		if selected {
			prefix, prefixW = cursorPrefix, cursorPrefixW
		}
		nameW := strWidth(name)
		rowW := prefixW + nameW
		if rowW > innerW || innerW <= 0 {
			if selected {
				return ansiStyled(padRight(prefix+name, innerW), text, surface0, true)
			}
			return ansiStyled(padRight(prefix+name, innerW), subtext0, "", false)
		}
		var rb strings.Builder
		rb.Grow(max(innerW, 0) + 64)
		pad := innerW - rowW
		switch prof {
		case "TrueColor":
			if selected {
				writeStyledOpen(&rb, text, surface0, true)
				rb.WriteString(prefix)
				rb.WriteString(name)
				rb.WriteString("\x1b[0m")
				if pad > 0 {
					rb.WriteString("\x1b[48;2;")
					writeHexColor(&rb, "", surface0)
					rb.WriteByte('m')
					writeSpaces(&rb, pad)
					rb.WriteString("\x1b[0m")
				}
			} else {
				writeStyledOpen(&rb, subtext0, "", false)
				rb.WriteString(prefix)
				rb.WriteString(name)
				rb.WriteString("\x1b[0m")
				writeSpaces(&rb, pad)
			}
		case "Ascii":
			rb.WriteString(prefix)
			rb.WriteString(name)
			writeSpaces(&rb, pad)
		default:
			if selected {
				rb.WriteString(ansiStyled(padRight(prefix+name, innerW), text, surface0, true))
			} else {
				rb.WriteString(ansiStyled(padRight(prefix+name, innerW), subtext0, "", false))
			}
		}
		return rb.String()
	}
	hintRows := []string{div, a.renderFooterChips(scopeInputSearch)}
	return a.renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)
}

// writeQueueNum writes the 1-based queue row number right-aligned in two
// columns (matching fmt "%2d"); wider numbers use as many digits as needed.
func writeQueueNum(b *strings.Builder, n int) {
	if n < 10 {
		b.WriteByte(' ')
		b.WriteByte(byte('0' + n))
		return
	}
	writeIntBytes(b, n)
}

// renderTopPlayedOverlay renders the most-played statistics overlay (6 key).
func (a *App) renderTopPlayedOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	searchActive := a.activeOvl == overlayTopPlayedSearch
	var titleRows []string
	if searchActive {
		titleRows = make([]string, 0, 3)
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
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var title string
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconHistory()), T("top_played_title")) {
				title = b.String()
			} else {
				title = ansiStyled(iconWithSpace(iconHistory())+T("top_played_title"), mauve, "", true)
			}
		}
		if a.tpQuery != "" {
			title += a.searchFilterChip(a.tpQuery)
		}
		title += a.overlayFavoritesOnlyChip(a.tpFavoritesOnly)
		if a.tpDays > 0 {
			title += windowChip(a.tpDays)
		}
		if chip := a.topPlayedOverlaySortChip(); chip != "" && strWidth(title)+strWidth(chip) <= innerW {
			base := strWidth(title)
			a.recordOverlaySortChip(actionTopPlayedSort, 0, base+2, base+strWidth(chip)-1)
			title += chip
		}
		titleRows = []string{title, div}
	}

	entryLen := len(a.tpEntries)
	viewLen := a.topPlayedViewLen()
	now := time.Now()
	lang := ActiveLang()
	var countLabels, timeLabels []string
	countColW, timeColW := 0, 0
	if entryLen > 0 && viewLen > 0 {
		countLabels = make([]string, viewLen)
		timeLabels = make([]string, viewLen)
		for i := 0; i < viewLen; i++ {
			realIdx := a.topPlayedIndexOf(i)
			e := a.tpEntries[realIdx]
			cl, tl := formatTopPlayedCount(e.PlayCount, e.LastPlayedAt, now, lang)
			countLabels[i] = cl
			timeLabels[i] = tl
			if w := strWidth(cl); w > countColW {
				countColW = w
			}
			if w := strWidth(tl); w > timeColW {
				timeColW = w
			}
		}
	}
	rowAt := func(i int) string {
		if entryLen == 0 {
			return centerEmptyLines([]string{T("top_played_empty")}, innerW, 1)
		}
		if viewLen == 0 {
			if a.tpQuery == "" {
				emptyText := T("overlay_favorites_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			emptyText := fmt.Sprintf(T("no_search_results"), a.tpQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		realIdx := a.topPlayedIndexOf(i)
		t := a.tpEntries[realIdx].Track
		title, artist := t.DisplayTitle(), displayArtist(t)
		playing := a.currentTrack != nil && a.currentTrack.ID == t.ID
		num := realIdx + 1
		numW := digitsWidth(num)
		if numW < 2 {
			numW = 2
		}
		if playing {
			if iw := strWidth(iconPlaying()); iw > numW {
				numW = iw
			}
		}
		countLabel, timeLabel := "", ""
		if i < len(countLabels) {
			countLabel = countLabels[i]
			timeLabel = timeLabels[i]
		}
		// Right-aligned stats columns: count always, time when it fits.  Drop
		// the time column first, then the count column, on narrow widths.
		countW := 0
		if countColW > 0 {
			countW = countColW + 2
		}
		timeW := 0
		if timeColW > 0 {
			timeW = timeColW + 2
		}
		favMark, favOK := a.favoriteMark(a.tpEntries[realIdx].Track.ID)
		favW := 0
		if favOK {
			favW = 2
		}
		if favW+numW+2+countW+timeW+4 > innerW {
			timeLabel = ""
			timeW = 0
		}
		if countW > 0 && favW+numW+2+countW+4 > innerW {
			countLabel = ""
			countW = 0
		}
		statsW := countW + timeW
		titleW := strWidth(title)
		artistW := strWidth(artist)
		textW := titleW
		if artistW > 0 {
			textW += 3 + artistW
		}
		rowW := favW + numW + 2 + textW
		if statsW > 0 {
			rowW += statsW
		}
		selected := i == a.tpCursor
		fg, bg := subtext0, ""
		if selected {
			fg, bg = text, surface0
		}
		writeRow := func(b *strings.Builder) {
			if favOK {
				b.WriteString(favMark)
			}
			if playing {
				if pad := numW - strWidth(iconPlaying()); pad > 0 {
					writeSpaces(b, pad)
				}
				b.WriteString(iconPlaying())
			} else {
				writeQueueNum(b, num)
			}
			b.WriteString("  ")
			b.WriteString(title)
			if artistW > 0 {
				b.WriteString(" · ")
				b.WriteString(artist)
			}
			if countW > 0 {
				if pad := innerW - rowW; pad > 0 {
					writeSpaces(b, pad)
				}
				if gap := countColW - strWidth(countLabel); gap > 0 {
					writeSpaces(b, gap)
				}
				b.WriteString(countLabel)
				if timeW > 0 {
					writeSpaces(b, 2)
					if gap := timeColW - strWidth(timeLabel); gap > 0 {
						writeSpaces(b, gap)
					}
					b.WriteString(timeLabel)
				}
			} else if pad := innerW - rowW; pad > 0 {
				writeSpaces(b, pad)
			}
		}
		if rowW > innerW && innerW > 0 {
			var raw strings.Builder
			writeRow(&raw)
			return ansiStyled(padRight(raw.String(), innerW), fg, bg, selected)
		}
		profile := lipgloss.ColorProfile().Name()
		var row strings.Builder
		row.Grow(innerW + 64)
		if profile == "TrueColor" {
			writeStyledOpen(&row, fg, bg, selected)
		}
		writeRow(&row)
		switch profile {
		case "TrueColor":
			row.WriteString("\x1b[0m")
			return row.String()
		case "Ascii":
			return row.String()
		}
		return ansiStyled(row.String(), fg, bg, selected)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayTopPlayed)}

	return a.renderScrollableOverlayLazy(titleRows, viewLen, rowAt, hintRows, innerW)
}

// renderDuplicatesOverlay renders the duplicate report overlay (7 key):
// one row per duplicate group with its best format and member count.
func (a *App) renderDuplicatesOverlay() string {
	innerW := a.overlayInnerW(idealOverlayW, minOverlayW)
	div := dividerRow(innerW, overlay0)

	searchActive := a.activeOvl == overlayDuplicatesSearch
	var titleRows []string
	if searchActive {
		titleRows = make([]string, 0, 3)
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
			titleRows = append(titleRows, row)
		} else {
			prompt := ansiStyled(iconSearch()+" ", yellow, "", true)
			titleRows = append(titleRows, clipToWidth(prompt+view, innerW))
		}
		titleRows = append(titleRows, clipToWidth(a.renderFooterChips(scopeInputSearch), innerW), div)
	} else {
		var title string
		{
			var b strings.Builder
			if writeOverlayTitleRow(&b, iconWithSpace(iconLibrary()), T("duplicates_title")) {
				title = b.String()
			} else {
				title = ansiStyled(iconWithSpace(iconLibrary())+T("duplicates_title"), mauve, "", true)
			}
		}
		if a.dupQuery != "" {
			title += a.searchFilterChip(a.dupQuery)
		}
		title += a.overlayFavoritesOnlyChip(a.dupFavoritesOnly)
		if a.dupSort != duplicatesSortIdentity || a.dupSortDesc {
			chip := duplicatesSortLabel(a.dupSort)
			if a.dupSortDesc {
				chip += " " + T("sort_desc_suffix")
			}
			base := strWidth(title)
			a.recordOverlaySortChip(actionDuplicatesSort, 0, base+2, base+2+strWidth(chip)-1)
			title += ansiStyled("  "+chip, subtext0, "", true)
		}
		titleRows = []string{title, div}
	}

	groupLen := len(a.dupGroups)
	viewLen := a.duplicatesViewLen()
	rowAt := func(i int) string {
		if groupLen == 0 {
			return centerEmptyLines([]string{T("duplicates_empty")}, innerW, 1)
		}
		if viewLen == 0 {
			if a.dupQuery == "" {
				emptyText := T("overlay_favorites_empty") + "\n" + T("search_clear_hint") + " " + a.renderChip(actionClearFilter)
				return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
			}
			emptyText := fmt.Sprintf(T("no_search_results"), a.dupQuery) + "\n" + T("search_clear_hint") +
				" " + a.renderChip(actionClearFilter)
			return centerEmptyLines(strings.Split(emptyText, "\n"), innerW, 1)
		}
		realIdx := a.duplicatesIndexOf(i)
		g := a.dupGroups[realIdx]
		first := g.Tracks[0]
		best := g.Tracks[g.BestIndex]
		label := library.SanitizeDisplayText(first.DisplayArtist()) + " · " +
			library.SanitizeDisplayText(first.Album) + " · " + first.DisplayTitle()
		stats := fmt.Sprintf("%dx %s", len(g.Tracks), best.Format())
		num := i + 1
		numW := digitsWidth(num)
		if numW < 2 {
			numW = 2
		}
		// Favorite heart column (best member's state) when the favorites set
		// is loaded, matching the recent / top-played overlays.
		favMark, favOK := a.favoriteMark(best.ID)
		favW := 0
		if favOK {
			favW = 2
		}
		statsW := strWidth(stats)
		labelW := strWidth(label)
		textW := favW + numW + 2 + labelW
		rowW := textW + 2 + statsW
		selected := i == a.dupCursor
		fg, bg := subtext0, ""
		if selected {
			fg, bg = text, surface0
		}
		writeRow := func(b *strings.Builder) {
			if favOK {
				b.WriteString(favMark)
			}
			writeQueueNum(b, num)
			b.WriteString("  ")
			b.WriteString(label)
			if pad := innerW - rowW; pad > 0 {
				writeSpaces(b, pad)
			} else {
				b.WriteString("  ")
			}
			b.WriteString(stats)
		}
		profile := lipgloss.ColorProfile().Name()
		var row strings.Builder
		row.Grow(innerW + 64)
		if profile == "TrueColor" {
			writeStyledOpen(&row, fg, bg, selected)
		}
		writeRow(&row)
		switch profile {
		case "TrueColor":
			row.WriteString("\x1b[0m")
			return row.String()
		case "Ascii":
			return clipOverlayRow(row.String(), innerW, lipgloss.NewStyle().MaxWidth(innerW))
		}
		return ansiStyled(row.String(), fg, bg, selected)
	}

	hintRows := []string{div, a.renderFooterChips(scopeOverlayDuplicates)}
	return a.renderScrollableOverlayLazy(titleRows, viewLen, rowAt, hintRows, innerW)
}

// queueTotalDurationWidth returns the display width writeQueueTotalDuration
// would produce for d without formatting it (0 for non-positive durations).
func queueTotalDurationWidth(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	if d < time.Hour {
		return durationTextWidth(d)
	}
	hours := int(d / time.Hour)
	mins := int((d % time.Hour) / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	return digitsWidth(hours) + 1 + twoDigitsWidth(mins) + 1 + twoDigitsWidth(secs)
}

// twoDigitsWidth returns the width of a zero-padded at-least-two-digit value.
func twoDigitsWidth(n int) int {
	if n < 10 {
		return 2
	}
	return digitsWidth(n)
}
