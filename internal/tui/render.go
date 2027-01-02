package tui

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

// ── Catppuccin palette (flavor-selected at runtime, Mocha default) ──────────
//
// The colour-slot variables are rewritten by setTheme; all rendering reads
// them directly.

var (
	surface0 = "#313244"
	surface1 = "#45475A"
	overlay0 = "#6C7086"
	overlay1 = "#7F849C"
	overlay2 = "#9399B2"
	subtext0 = "#A6ADC8"
	subtext1 = "#BAC2DE"
	text     = "#CDD6F4"
	lavender = "#B4BEFE"
	blue     = "#89B4FA"
	yellow   = "#F9E2AF"
	mauve    = "#CBA6F7"
	pink     = "#F5C2E7"
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	// ── Tab bar ──────────────────────────────────────────────────────────────
	// Single-line tabs: active tab is bold + underlined; inactive tabs are dim.
	// No background colour on any tab element — the terminal background shows through.
	// ── Panels ───────────────────────────────────────────────────────────────
	stylePanelBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(surface1))

	// ── Track list ───────────────────────────────────────────────────────────
	// styleTrackRow* are the four row states in the track list.
	// Pre-declared here to avoid per-row allocation in the render loop.
	styleTrackRowDefault = lipgloss.NewStyle().
				Foreground(lipgloss.Color(subtext0))
	styleTrackRowSelected = lipgloss.NewStyle().
				Background(lipgloss.Color(surface0)).
				Foreground(lipgloss.Color(text)).
				Bold(true)
	// ── Mini / fullscreen player ─────────────────────────────────────────────

	// ── Cover art placeholder ─────────────────────────────────────────────────
	styleCoverBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color(blue)).
				Foreground(lipgloss.Color(blue)).
				Align(lipgloss.Center, lipgloss.Center)

	// ── Status bar ───────────────────────────────────────────────────────────
	// No background on the line itself — only chips have backgrounds.
	// ── Overlays ─────────────────────────────────────────────────────────────
	// styleOverlayBox uses only a border and padding — no background fill.
	// Setting a background colour inside a terminal that already has its own
	// background causes a solid colour block that clashes on transparent or
	// image-background terminals.  The rounded mauve border provides sufficient
	// visual separation without a background.
	styleOverlayBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(mauve)).
			Padding(1, 2)
)

// ansiStyled renders a single-line, known-safe string with a foreground
// and/or background hex colour and optional bold using the same 24-bit SGR
// sequence lipgloss.Style.Render emits in TrueColor mode, without lipgloss'
// per-call style parsing, line splitting and wrapping.  When lipgloss would
// not emit colour (Ascii profile) it returns s unchanged.
func ansiStyled(s, fg, bg string, bold bool) string {
	if fg == "" && bg == "" && !bold {
		return s
	}
	name := lipgloss.ColorProfile().Name()
	if name == "Ascii" {
		return s
	}
	if name != "TrueColor" {
		// ANSI256/ANSI profiles need lipgloss' colour quantisation; rare in
		// practice and not worth reimplementing, so defer to lipgloss.
		st := lipgloss.NewStyle()
		if fg != "" {
			st = st.Foreground(lipgloss.Color(fg))
		}
		if bg != "" {
			st = st.Background(lipgloss.Color(bg))
		}
		if bold {
			st = st.Bold(true)
		}
		return st.Render(s)
	}
	var b strings.Builder
	b.Grow(len(s) + 48)
	b.WriteString("\x1b[")
	first := true
	sep := func() {
		if !first {
			b.WriteByte(';')
		}
		first = false
	}
	if bold {
		sep()
		b.WriteByte('1')
	}
	if fg != "" {
		sep()
		writeHexColor(&b, "38;2;", fg)
	}
	if bg != "" {
		sep()
		writeHexColor(&b, "48;2;", bg)
	}
	b.WriteByte('m')
	b.WriteString(s)
	b.WriteString("\x1b[0m")
	return b.String()
}

// writeHexColor writes a 24-bit SGR colour component list for a "#RRGGBB"
// string.  It mirrors the arithmetic lipgloss/termenv use (go-colorful Hex
// stores v*(1/255) and RGBColor.Sequence truncates f*255 back to uint8) so
// the emitted bytes match Style.Render exactly, including the off-by-one
// truncation some channels exhibit.
func writeHexColor(b *strings.Builder, prefix, hex string) {
	var buf [32]byte
	p := appendSGRColor(buf[:0], prefix, hex)
	b.Write(p)
}

func hexPair(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		v <<= 4
		switch {
		case ch >= '0' && ch <= '9':
			v += int(ch - '0')
		case ch >= 'a' && ch <= 'f':
			v += int(ch-'a') + 10
		case ch >= 'A' && ch <= 'F':
			v += int(ch-'A') + 10
		}
	}
	return v
}

// centerLines centres every line of s inside w display columns, matching
// lipgloss.NewStyle().Align(lipgloss.Center).Width(w).Render(s) (with an
// optional Foreground/Bold style wrapping the line content, not padding).
// Odd surplus goes on the right.  Lines wider than w, tabs/CRs, or a
// non-TrueColor colour profile fall back to lipgloss so wrapping and
// colour quantisation stay byte-identical.
func centerLines(s string, w int, fg string, bold bool) string {
	var sb strings.Builder
	writeCenterLines(&sb, s, w, fg, bold)
	return sb.String()
}

// writeCenterLines appends the centreLines output for s directly to sb.
func writeCenterLines(sb *strings.Builder, s string, w int, fg string, bold bool) {
	styled := fg != "" || bold
	if styled {
		// In TrueColor ansiStyled emits the style directly; in Ascii lipgloss
		// drops colour entirely, leaving plain centred text; other profiles
		// need lipgloss' colour quantisation.
		switch lipgloss.ColorProfile().Name() {
		case "TrueColor":
		case "Ascii":
			styled = false
		default:
			sb.WriteString(lipglossCenterFallback(s, w, fg, bold))
			return
		}
	}
	if strings.ContainsAny(s, "\t\r") {
		sb.WriteString(lipglossCenterFallback(s, w, fg, bold))
		return
	}
	var wbuf [64]int
	nW := 0
	widest := 0
	nLines := 1
	for start := 0; ; {
		end := strings.IndexByte(s[start:], '\n')
		ln := s[start:]
		if end >= 0 {
			ln = s[start : start+end]
			nLines++
		}
		lw := strWidth(ln)
		if nW < len(wbuf) {
			wbuf[nW] = lw
			nW++
		}
		if lw > widest {
			widest = lw
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
	if w > 0 && widest > w {
		sb.WriteString(lipglossCenterFallback(s, w, fg, bold))
		return
	}
	target := widest
	if w > target {
		target = w
	}
	sb.Grow(sb.Len() + len(s) + target*nLines + 20*nLines)
	idx := 0
	for start := 0; ; {
		end := strings.IndexByte(s[start:], '\n')
		ln := s[start:]
		if end >= 0 {
			ln = s[start : start+end]
		}
		if start > 0 {
			sb.WriteByte('\n')
		}
		lw := 0
		if idx < nW {
			lw = wbuf[idx]
		} else {
			lw = strWidth(ln)
		}
		idx++
		left := (target - lw) / 2
		right := target - lw - left
		if left > 0 {
			writeSpaces(sb, left)
		}
		if styled {
			sb.WriteString(ansiStyled(ln, fg, "", bold))
		} else {
			sb.WriteString(ln)
		}
		if right > 0 {
			writeSpaces(sb, right)
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
}

func lipglossCenterFallback(s string, w int, fg string, bold bool) string {
	st := lipgloss.NewStyle().Align(lipgloss.Center)
	if fg != "" {
		st = st.Foreground(lipgloss.Color(fg))
	}
	if bold {
		st = st.Bold(true)
	}
	if w > 0 {
		st = st.Width(w)
	}
	return st.Render(s)
}

// mauveBorderEdges caches the styled top edge, side glyph and bottom edge of
// the overlay box (rounded border, mauve foreground, 2-column side padding).
type mauveBorderEdges struct {
	top    string // ╭─…─╮ for content width w
	side   string // │
	bottom string // ╰─…─╯ for content width w
}

type mauveBorderKey struct {
	profile int
	width   int
}

var (
	mauveBorderMu    sync.RWMutex
	mauveBorderCache = map[mauveBorderKey]mauveBorderEdges{}
)

// profileID maps the active lipgloss colour profile and UI theme to a small
// integer for map keys.  Including the theme invalidates every profile-keyed
// render cache when the palette changes.
func profileID() int {
	base := 4
	switch lipgloss.ColorProfile().Name() {
	case "TrueColor":
		base = 0
	case "Ascii":
		base = 1
	case "ANSI256":
		base = 2
	case "ANSI":
		base = 3
	}
	return base*int(themeCount) + int(ActiveTheme())
}

func mauveBorderEdgesFor(w int) mauveBorderEdges {
	width := w + 4 // border + padding(1,2) on each side
	key := mauveBorderKey{profile: profileID(), width: width}
	mauveBorderMu.RLock()
	if e, ok := mauveBorderCache[key]; ok {
		mauveBorderMu.RUnlock()
		return e
	}
	mauveBorderMu.RUnlock()
	edge := overlayBorderGlyph.Render
	e := mauveBorderEdges{
		top:    edge("╭" + strings.Repeat("─", width) + "╮"),
		side:   edge("│"),
		bottom: edge("╰" + strings.Repeat("─", width) + "╯"),
	}
	mauveBorderMu.Lock()
	mauveBorderCache[key] = e
	mauveBorderMu.Unlock()
	return e
}

var overlayBorderGlyph = lipgloss.NewStyle().Foreground(lipgloss.Color(mauve))

// writeStyled appends the concatenation of parts styled with ansiStyled's
// exact SGR bytes directly to b, avoiding an intermediate joined string and
// styled copy on the per-row render path.
func writeStyled(b *strings.Builder, fg, bg string, bold bool, parts ...string) {
	if fg == "" && bg == "" && !bold {
		for _, p := range parts {
			b.WriteString(p)
		}
		return
	}
	switch lipgloss.ColorProfile().Name() {
	case "Ascii":
		for _, p := range parts {
			b.WriteString(p)
		}
		return
	case "TrueColor":
		writeStyledOpen(b, fg, bg, bold)
		for _, p := range parts {
			b.WriteString(p)
		}
		b.WriteString("\x1b[0m")
		return
	}
	b.WriteString(ansiStyled(strings.Join(parts, ""), fg, bg, bold))
}

// writeStyledOpen writes the SGR prefix for fg/bg/bold in TrueColor directly.
// Callers wrapping a whole line with several inner styled segments emit the
// prefix once at the start and a single reset at the end; writeStyled appends
// the reset itself after the parts.
func writeStyledOpen(b *strings.Builder, fg, bg string, bold bool) {
	var buf [64]byte
	p := append(buf[:0], 0x1b, '[')
	first := true
	if bold {
		p = append(p, '1')
		first = false
	}
	if fg != "" {
		if !first {
			p = append(p, ';')
		}
		p = appendSGRColor(p, "38;2;", fg)
		first = false
	}
	if bg != "" {
		if !first {
			p = append(p, ';')
		}
		p = appendSGRColor(p, "48;2;", bg)
	}
	p = append(p, 'm')
	b.Write(p)
}

// appendSGRColor appends "prefix;R;G;B" (prefix includes its trailing
// semicolon, e.g. "38;2;") to dst, quantising each channel the same way
// writeHexColor does.
func appendSGRColor(dst []byte, prefix, hex string) []byte {
	c := strings.TrimPrefix(hex, "#")
	if len(c) != 6 {
		c = "ffffff"
	}
	dst = append(dst, prefix...)
	for i := 0; i < 3; i++ {
		if i > 0 {
			dst = append(dst, ';')
		}
		v := hexPair(c[i*2 : i*2+2])
		f := float64(v) * (1.0 / 255.0)
		u := uint8(f * 255)
		if u >= 100 {
			dst = append(dst, '0'+u/100, '0'+(u/10)%10, '0'+u%10)
		} else if u >= 10 {
			dst = append(dst, '0'+u/10, '0'+u%10)
		} else {
			dst = append(dst, '0'+u)
		}
	}
	return dst
}

// panelDividerCache caches the styled horizontal divider row of a panel by
// profile, colour and width.
type dividerKey struct {
	profile int
	colour  string
	w       int
}

var (
	panelDividerMu    sync.RWMutex
	panelDividerCache = map[dividerKey]string{}
)

// dividerRow returns the styled "─" run of width w in the given colour,
// cached by profile, colour and width.
func dividerRow(w int, colour string) string {
	if w < 0 {
		w = 0
	}
	key := dividerKey{profile: profileID(), colour: colour, w: w}
	panelDividerMu.RLock()
	if s, ok := panelDividerCache[key]; ok {
		panelDividerMu.RUnlock()
		return s
	}
	panelDividerMu.RUnlock()
	s := ansiStyled(strings.Repeat("─", w), colour, "", false)
	panelDividerMu.Lock()
	panelDividerCache[key] = s
	panelDividerMu.Unlock()
	return s
}

// panelDividerRow returns the surface1-styled "─" run of width w.
func panelDividerRow(w int) string { return dividerRow(w, surface1) }

// renderOverlayBox draws rows inside the overlay box: rounded mauve border,
// one blank row of vertical padding and two columns of side padding, every
// row padded to innerW.  It matches
// styleOverlayBox.Render(joinVerticalLeft(rows...)) byte-for-byte for rows
// that fit innerW and contain no tabs/CRs; anything else falls back to that
// style so wrapping stays identical.
func renderOverlayBox(rows []string, innerW int) string {
	box, _ := renderOverlayBoxSized(rows, innerW)
	return box
}

// overlayBoxRow is one body row of an overlay box together with its display
// width.  width < 0 means the row has not been measured yet; the box renderer
// measures it once up front.
type overlayBoxRow struct {
	text  string
	width int
}

// hasOverlayControl reports whether s contains a newline, tab or carriage
// return, any of which forces the lipgloss fallback path.
func hasOverlayControl(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\n', '\t', '\r':
			return true
		}
	}
	return false
}

// renderOverlayBoxSized returns the rendered overlay box and its display
// width when the box is built on the direct path (width 0 when the lipgloss
// fallback is used, in which case the width is unknown).
func renderOverlayBoxSized(rows []string, innerW int) (string, int) {
	if innerW < 1 || len(rows) == 0 {
		return styleOverlayBox.Render(joinVerticalLeft(rows...)), 0
	}
	var wbuf [64]overlayBoxRow
	measured := wbuf[:0]
	if len(rows) > len(wbuf) {
		measured = make([]overlayBoxRow, len(rows))
	} else {
		measured = measured[:len(rows)]
	}
	for i, r := range rows {
		measured[i] = overlayBoxRow{text: r, width: -1}
	}
	return renderOverlayBoxRows(measured, innerW)
}

// overlayBoxRowTexts returns the plain row texts of an overlayBoxRow slice for
// the lipgloss fallback path.
func overlayBoxRowTexts(rows []overlayBoxRow) []string {
	out := make([]string, len(rows))
	for i := range rows {
		out[i] = rows[i].text
	}
	return out
}

// renderOverlayBoxRows renders the box from pre-built rows whose display
// widths (if >= 0) are known.  Rows that contain control characters, are wider
// than innerW or have an invalid innerW fall back to the lipgloss box so the
// output stays byte-identical.
func renderOverlayBoxRows(rows []overlayBoxRow, innerW int) (string, int) {
	if innerW < 1 || len(rows) == 0 {
		return styleOverlayBox.Render(joinVerticalLeft(overlayBoxRowTexts(rows)...)), 0
	}
	widest := 0
	for i := range rows {
		r := &rows[i]
		// A row with a known width was already verified single-line by the
		// caller (clipRowMeasured), so the control-character scan only runs
		// for rows whose width still has to be measured.
		if r.width < 0 {
			if hasOverlayControl(r.text) {
				return styleOverlayBox.Render(joinVerticalLeft(overlayBoxRowTexts(rows)...)), 0
			}
			r.width = strWidth(r.text)
		}
		if r.width > widest {
			widest = r.width
		}
	}
	if widest > innerW {
		return styleOverlayBox.Render(joinVerticalLeft(overlayBoxRowTexts(rows)...)), 0
	}
	// lipgloss sizes the box to the widest row (not the clip budget).
	w := widest
	edges := mauveBorderEdgesFor(w)
	var sb strings.Builder
	sb.Grow((w + 8) * (len(rows) + 4))
	sb.WriteString(edges.top)
	writeBlank := func() {
		sb.WriteByte('\n')
		sb.WriteString(edges.side)
		sb.WriteString("  ")
		writeSpaces(&sb, w)
		sb.WriteString("  ")
		sb.WriteString(edges.side)
	}
	writeBlank()
	for i := range rows {
		r := &rows[i]
		sb.WriteByte('\n')
		sb.WriteString(edges.side)
		sb.WriteString("  ")
		sb.WriteString(r.text)
		if r.width < w {
			writeSpaces(&sb, w-r.width)
		}
		sb.WriteString("  ")
		sb.WriteString(edges.side)
	}
	writeBlank()
	sb.WriteByte('\n')
	sb.WriteString(edges.bottom)
	return sb.String(), w + 6
}

// centerBoxDirect appends box (whose display width boxW is known and ≤ w)
// centred inside w columns and h rows (excluding prefixTopPad newlines) by
// padding every line with left/right spaces and adding blank rows above and
// below.  It matches centerBlock(box, w, h) exactly when every box line has
// width boxW.
func centerBoxDirect(box string, boxW, w, h, prefixTopPad int) string {
	rows := strings.Count(box, "\n") + 1
	gap := h - rows
	top, bottom := 0, 0
	if gap > 0 {
		top = gap / 2
		bottom = gap - top
	}
	left := (w - boxW) / 2
	right := w - boxW - left
	var sb strings.Builder
	sb.Grow(len(box) + prefixTopPad + top*(w+1) + rows*left + rows*right + bottom*(w+1) + 16)
	for range prefixTopPad {
		sb.WriteByte('\n')
	}
	writeBlankRow := func() {
		writeSpaces(&sb, w)
		sb.WriteByte('\n')
	}
	for range top {
		writeBlankRow()
	}
	for start := 0; ; {
		end := strings.IndexByte(box[start:], '\n')
		line := box[start:]
		if end >= 0 {
			line = box[start : start+end]
		}
		if left > 0 {
			writeSpaces(&sb, left)
		}
		sb.WriteString(line)
		if right > 0 {
			writeSpaces(&sb, right)
		}
		sb.WriteByte('\n')
		if end < 0 {
			break
		}
		start += end + 1
	}
	for i := 0; i < bottom-1; i++ {
		writeBlankRow()
	}
	writeSpaces(&sb, w)
	return sb.String()
}

// ── Top-level render ──────────────────────────────────────────────────────────

// playbackFrame is a read-only snapshot of player timing and state, taken once
// per rendered frame.  Helpers read it instead of locking the player again.
type playbackFrame struct {
	position time.Duration
	duration time.Duration
	state    audio.State
}

// snapshotPlayback captures the current player values.  A nil player (tests)
// yields the zero frame, which renders as a stopped player at 00:00.
func (a *App) snapshotPlayback() playbackFrame {
	if a.player == nil {
		return playbackFrame{}
	}
	return playbackFrame{
		position: a.player.Position(),
		duration: a.player.Duration(),
		state:    a.player.State(),
	}
}

// clipToTerminal truncates every rendered line to at most a.W visible
// columns.  It is the final guard for extremely narrow terminals where even
// the smallest fixed chrome (tab bar, status chips, panel borders) cannot fit;
// wider terminals are unaffected because their lines already fit.
func (a *App) clipToTerminal(s string) string {
	if a.W <= 0 {
		return s
	}
	// Fast scan: most frames already fit, so avoid splitting into lines.
	for i := 0; i < len(s); {
		end := strings.IndexByte(s[i:], '\n')
		var line string
		if end < 0 {
			line = s[i:]
			i = len(s)
		} else {
			line = s[i : i+end]
			i += end + 1
		}
		if len(line) > a.W && strWidth(line) > a.W {
			goto needClip
		}
	}
	return s
needClip:
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if len(line) > a.W && strWidth(line) > a.W {
			lines[i] = ansi.Truncate(line, a.W, "")
		}
	}
	return strings.Join(lines, "\n")
}

func (a *App) render() string {
	frame, widthSafe := a.renderUnclippedWidthSafe()
	if widthSafe {
		return a.clipToTerminalHeight(frame)
	}
	return a.clipToTerminalHeight(a.clipToTerminal(frame))
}

// clipToTerminalHeight truncates a rendered frame to at most a.H lines.  It is
// the final guard for very short terminals where even an overlay's fixed
// chrome (border, padding, title, hints) is taller than the screen; frames
// that already fit are returned unchanged.
func (a *App) clipToTerminalHeight(s string) string {
	if a.H <= 0 {
		return s
	}
	cut := -1
	lines := 1
	for i := 0; ; {
		nl := strings.IndexByte(s[i:], '\n')
		if nl < 0 {
			break
		}
		lines++
		if lines > a.H {
			cut = i + nl
			break
		}
		i += nl + 1
	}
	if cut < 0 {
		return s
	}
	return s[:cut]
}

// renderUnclippedWidthSafe renders the frame and reports whether every line
// is already known to fit within a.W columns (so the terminal-width clip pass
// can be skipped).
func (a *App) renderUnclippedWidthSafe() (string, bool) {
	a.framePlayback = a.snapshotPlayback()
	a.frameHit = hitRegion{}
	a.frameSeek = seekBarHit{}
	a.frameControls = a.frameControls[:0]
	a.frameTabHitCount = 0
	a.frameLyrics = hitRegion{}
	a.footerChipRel = a.footerChipRel[:0]
	a.frameFooterHits = a.frameFooterHits[:0]
	a.frameStatusHits = a.frameStatusHits[:0]
	a.sortChipRel = a.sortChipRel[:0]
	a.frameSortHits = a.frameSortHits[:0]
	a.frameWidthSafe = false
	a.bodyWidthKnown = false
	a.frameLeftPanel = panelBlock{}
	a.frameRightPanel = panelBlock{}

	// Overlays are rendered above every view, including fullscreen. The key
	// dispatcher uses the same order, so an overlay opened in fullscreen can
	// always be closed with the cancel action.
	switch a.activeOvl {
	case overlayHelp, overlayHelpSearch:
		return a.renderHelpOverlay(), a.frameWidthSafe
	case overlayInfo:
		return a.renderInfoOverlay(), a.frameWidthSafe
	case overlaySettings, overlaySettingsSearch:
		return a.renderSettingsOverlay(), a.frameWidthSafe
	case overlayAddToPlaylist, overlayAddToPlaylistSearch:
		return a.renderAddToPlaylistOverlay(), a.frameWidthSafe
	case overlayDeletePlaylist:
		return a.renderDeletePlaylistOverlay(), a.frameWidthSafe
	case overlayQueue, overlayQueueSearch:
		return a.renderQueueOverlay(), a.frameWidthSafe
	case overlayRecent, overlayRecentSearch:
		return a.renderRecentOverlay(), a.frameWidthSafe
	case overlayTopPlayed, overlayTopPlayedSearch:
		return a.renderTopPlayedOverlay(), a.frameWidthSafe
	case overlayDuplicates, overlayDuplicatesSearch:
		return a.renderDuplicatesOverlay(), a.frameWidthSafe
	case overlayListeningStats, overlayListeningStatsSearch:
		return a.renderListeningStatsOverlay(), a.frameWidthSafe
	}

	// Fullscreen player replaces everything except status bar.
	if a.currentView == viewFullscreen {
		return a.renderFullscreen(), a.frameWidthSafe
	}

	tab := a.renderTabBar()
	body := a.renderNormalBody()
	status := a.renderStatusBar()

	bodyFull := (a.bodyWidthKnown && a.bodyWidth == a.W) || blockLinesWidth(body, a.W)
	if topPad == 0 && blockLinesWidth(tab, a.W) && bodyFull {
		// The tab bar and body already span exactly a.W columns.  When the
		// single status row fits, right-pad it with spaces and concatenate
		// directly: the left-aligned vertical join would only rescan every
		// line to add the same padding, and marking the frame width-safe
		// lets the terminal-width clip pass be skipped too.
		if sw := strWidth(status); sw <= a.W && !strings.ContainsAny(status, "\n\t\r") {
			var sb strings.Builder
			sb.Grow(len(tab) + len(body) + len(status) + (a.W - sw) + 2)
			sb.WriteString(tab)
			sb.WriteByte('\n')
			sb.WriteString(body)
			sb.WriteByte('\n')
			sb.WriteString(status)
			if sw < a.W {
				writeSpaces(&sb, a.W-sw)
			}
			return sb.String(), true
		}
		if blockLinesWidth(status, a.W) {
			var sb strings.Builder
			sb.Grow(len(tab) + len(body) + len(status) + 2)
			sb.WriteString(tab)
			sb.WriteByte('\n')
			sb.WriteString(body)
			sb.WriteByte('\n')
			sb.WriteString(status)
			return sb.String(), true
		}
	}
	return strings.Repeat("\n", topPad) +
		joinVerticalLeft(tab, body, status), false
}

// blockLinesWidth reports whether every line in s has display width w.
// Empty strings are rejected so an absent block still takes the generic join.
func blockLinesWidth(s string, w int) bool {
	if s == "" || w <= 0 {
		return false
	}
	for start := 0; ; {
		end := strings.IndexByte(s[start:], '\n')
		line := s[start:]
		if end >= 0 {
			line = s[start : start+end]
		}
		if strWidth(line) != w {
			return false
		}
		if end < 0 {
			return true
		}
		start += end + 1
	}
}

// ── Join helpers ──────────────────────────────────────────────────────────────
//
// These are byte-identical replacements for lipgloss.JoinHorizontal(Top, ...)
// and lipgloss.JoinVertical(Left/Center, ...) that measure line widths with
// strWidth (ASCII fast path) instead of ansi.StringWidth on every line.

// joinHorizontalTop joins blocks side by side, top-aligned, padding each
// block's lines to the block's widest line and shorter blocks with blank
// lines at the bottom (mirrors lipgloss.JoinHorizontal(lipgloss.Top, ...)).
func joinHorizontalTop(blocks ...string) string {
	if len(blocks) == 0 {
		return ""
	}
	if len(blocks) == 1 {
		return blocks[0]
	}
	// Single-line blocks (the common case for bars and chips): no line
	// slicing, one output row.
	multi := false
	for _, b := range blocks {
		if strings.IndexByte(b, '\n') >= 0 {
			multi = true
			break
		}
	}
	if !multi {
		widths := make([]int, len(blocks))
		total := 0
		for i, b := range blocks {
			widths[i] = strWidth(b)
			total += widths[i]
		}
		var sb strings.Builder
		sb.Grow(total)
		for _, b := range blocks {
			sb.WriteString(b)
		}
		return sb.String()
	}
	// Multi-line blocks: measure once with newline scanning, then walk each
	// block's r-th line again in the write pass without slicing every line
	// into a [][]string.
	var widths [8]int
	wSlice := widths[:0]
	var lineCountBuf [8]int
	var nextStartBuf [8]int
	var lineCount, nextStart []int
	if len(blocks) <= len(lineCountBuf) {
		lineCount = lineCountBuf[:len(blocks)]
		nextStart = nextStartBuf[:len(blocks)]
	} else {
		lineCount = make([]int, len(blocks))
		nextStart = make([]int, len(blocks))
	}
	// Reuse the line widths measured for the block width in the write pass.
	// Widths live in a stack buffer; unusually tall inputs re-measure.
	var wbuf [256]int
	nW := 0
	offsets := make([]int, len(blocks))
	height := 0
	for i, b := range blocks {
		offsets[i] = nW
		w := 0
		lines := 0
		for start := 0; ; {
			end := strings.IndexByte(b[start:], '\n')
			ln := b[start:]
			if end >= 0 {
				ln = b[start : start+end]
			}
			lines++
			v := strWidth(ln)
			if nW < len(wbuf) {
				wbuf[nW] = v
				nW++
			}
			if v > w {
				w = v
			}
			if end < 0 {
				break
			}
			start += end + 1
		}
		wSlice = append(wSlice, w)
		lineCount[i] = lines
		if lines > height {
			height = lines
		}
	}
	// Exact output size: every byte of every block's lines, one newline per
	// row boundary, and spaces for the padding needed to reach each block's
	// width on every row (including blank rows for shorter blocks).
	totalBytes := height - 1
	padBytes := 0
	for i, b := range blocks {
		totalBytes += len(b)
		if lineCount[i] > 0 {
			// wSlice[i]*height covers all rows of the block; subtract the
			// visible width already present in its lines.
			used := 0
			for r := 0; r < lineCount[i]; r++ {
				if offsets[i]+r < nW {
					used += wbuf[offsets[i]+r]
				}
			}
			padBytes += wSlice[i]*height - used
		}
	}
	var sb strings.Builder
	sb.Grow(totalBytes + padBytes)
	// nextStart[i] tracks the byte offset of the next line to write for
	// block i, so line r of each block is found with one IndexByte.
	for r := 0; r < height; r++ {
		if r > 0 {
			sb.WriteByte('\n')
		}
		for i, b := range blocks {
			w := wSlice[i]
			if r >= lineCount[i] {
				writeSpaces(&sb, w)
				continue
			}
			start := nextStart[i]
			end := strings.IndexByte(b[start:], '\n')
			var line string
			if end < 0 {
				line = b[start:]
				nextStart[i] = len(b)
			} else {
				line = b[start : start+end]
				nextStart[i] = start + end + 1
			}
			sb.WriteString(line)
			lw := 0
			if offsets[i]+r < nW && offsets[i]+lineCount[i] <= nW {
				lw = wbuf[offsets[i]+r]
			} else {
				lw = strWidth(line)
			}
			if pad := w - lw; pad > 0 {
				writeSpaces(&sb, pad)
			}
		}
	}
	return sb.String()
}

// joinVertical joins blocks top to bottom, padding every line to the widest
// line across all blocks.  center mirrors joinVerticalCenter(...)
// (odd extra columns go to the right); otherwise lines are left-aligned.
func joinVertical(center bool, blocks ...string) string {
	if len(blocks) == 0 {
		return ""
	}
	if len(blocks) == 1 {
		return blocks[0]
	}
	var wbuf [128]int
	nW := 0
	widest := 0
	nLines := 0
	total := 0
	for _, b := range blocks {
		nLines += strings.Count(b, "\n") + 1
		total += len(b)
		for start := 0; ; {
			end := strings.IndexByte(b[start:], '\n')
			line := b[start:]
			if end >= 0 {
				line = b[start : start+end]
			}
			lw := strWidth(line)
			if nW < len(wbuf) {
				wbuf[nW] = lw
				nW++
			}
			if lw > widest {
				widest = lw
			}
			if end < 0 {
				break
			}
			start += end + 1
		}
	}
	var sb strings.Builder
	sb.Grow(total + (widest+1)*nLines)
	first := true
	idx := 0
	for _, b := range blocks {
		for start := 0; ; {
			end := strings.IndexByte(b[start:], '\n')
			line := b[start:]
			if end >= 0 {
				line = b[start : start+end]
			}
			if !first {
				sb.WriteByte('\n')
			}
			first = false
			lw := 0
			if idx < nW {
				lw = wbuf[idx]
			} else {
				lw = strWidth(line)
			}
			idx++
			w := widest - lw
			if w <= 0 {
				sb.WriteString(line)
			} else if center {
				// lipgloss: split = round(w/2) on the left, the rest right.
				left := (w + 1) / 2
				writeSpaces(&sb, left)
				sb.WriteString(line)
				writeSpaces(&sb, w-left)
			} else {
				sb.WriteString(line)
				writeSpaces(&sb, w)
			}
			if end < 0 {
				break
			}
			start += end + 1
		}
	}
	return sb.String()
}

func joinVerticalLeft(blocks ...string) string   { return joinVertical(false, blocks...) }
func joinVerticalCenter(blocks ...string) string { return joinVertical(true, blocks...) }

// ── Helpers ───────────────────────────────────────────────────────────────────

// rgbStop holds a pre-parsed colour stop as normalised [0,1] float64 triples.
// Pre-parsing hex strings once at init time avoids repeated string-to-float
// conversions in the hot render path.
type rgbStop struct{ r, g, b float64 }

// parseHexStop converts a "#RRGGBB" hex string into an rgbStop.
// Malformed input returns white {1,1,1} so gradients degrade gracefully.
func parseHexStop(hex string) rgbStop {
	c := strings.TrimPrefix(hex, "#")
	if len(c) != 6 {
		return rgbStop{1, 1, 1}
	}
	parseComp := func(s string) float64 {
		v := 0
		for _, ch := range s {
			v <<= 4
			switch {
			case ch >= '0' && ch <= '9':
				v += int(ch - '0')
			case ch >= 'a' && ch <= 'f':
				v += int(ch-'a') + 10
			case ch >= 'A' && ch <= 'F':
				v += int(ch-'A') + 10
			}
		}
		return float64(v) / 255.0
	}
	return rgbStop{parseComp(c[0:2]), parseComp(c[2:4]), parseComp(c[4:6])}
}

// interpolateStops linearly interpolates between colour stops at position t ∈ [0,1].
func interpolateStops(stops []rgbStop, t float64) rgbStop {
	scaled := t * float64(len(stops)-1)
	lo := int(scaled)
	if lo >= len(stops)-1 {
		return stops[len(stops)-1]
	}
	frac := scaled - float64(lo)
	a, b := stops[lo], stops[lo+1]
	return rgbStop{
		a.r + (b.r-a.r)*frac,
		a.g + (b.g-a.g)*frac,
		a.b + (b.b-a.b)*frac,
	}
}

// clampU8 clamps a normalised float64 to a uint8 byte value.
func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return uint8(v * 255)
}

// gradientColors, gradientStops and lyricRuleStopsLeft/Right are derived from
// the active palette and refreshed by rebuildThemeDerived.
var (
	gradientColors      []string
	gradientStops       []rgbStop
	lyricRuleStopsLeft  [4]rgbStop
	lyricRuleStopsRight [4]rgbStop
)

// gradientText applies a linear colour gradient across the display columns of s.
// colors must contain at least two "#RRGGBB" hex strings.
// Each rune is coloured by interpolating between the adjacent colour stops at
// its position in the total display-column count.
// bold controls whether the output is rendered in bold ANSI.
//
// bgHex, when non-empty, specifies a background colour ("#RRGGBB") that is
// restored after every per-character reset.  This ensures that a caller who
// wraps the result in an outer lipgloss.Style.Render with a background colour
// does NOT lose that background in the gaps between characters or in any
// trailing padding appended after the call.  Pass "" to disable.
//
// Performance: colours are pre-parsed to []rgbStop before the rune loop.
// The output is built using direct ANSI 24-bit colour escape codes rather than
// creating a lipgloss.Style per rune, which eliminates the per-character heap
// allocation that was the primary hot-path cost.
func gradientText(s string, bold bool, colors ...string) string {
	return gradientTextBg(s, bold, "", colors...)
}

// gradientTextBg is the background-aware variant of gradientText.
// bgHex may be "" (no background), in which case behaviour is identical to
// gradientText.
func gradientTextBg(s string, bold bool, bgHex string, colors ...string) string {
	if len(s) == 0 || len(colors) < 2 || lipgloss.ColorProfile().Name() == "Ascii" {
		return s
	}
	totalW := strWidth(s)
	if totalW == 0 {
		return s
	}
	var out strings.Builder
	// Pre-grow: each rune needs at most ~40 bytes of ANSI overhead + 4 bytes UTF-8.
	out.Grow(len(s) * 40)
	writeGradientRunes(&out, s, totalW, bold, bgHex, colors)
	return out.String()
}

// writeGradientRunes appends the gradient-coloured runes of s to out.
// totalW is the display width of s and colors has at least two entries.
func writeGradientRunes(out *strings.Builder, s string, totalW int, bold bool, bgHex string, colors []string) {
	// Pre-parse background colour once.
	var bgR, bgG, bgB uint8
	hasBg := bgHex != ""
	if hasBg {
		bg := parseHexStop(bgHex)
		bgR, bgG, bgB = clampU8(bg.r), clampU8(bg.g), clampU8(bg.b)
	}

	// Use pre-parsed stops when the caller passes the default palette.
	var stops []rgbStop
	if len(colors) == len(gradientColors) &&
		colors[0] == gradientColors[0] &&
		colors[1] == gradientColors[1] &&
		colors[2] == gradientColors[2] {
		stops = gradientStops
	} else if len(colors) == 4 && colors[0] == overlay0 && colors[1] == overlay1 &&
		colors[2] == overlay2 && colors[3] == subtext0 {
		stops = lyricRuleStopsLeft[:]
	} else if len(colors) == 4 && colors[0] == subtext0 && colors[1] == overlay2 &&
		colors[2] == overlay1 && colors[3] == overlay0 {
		stops = lyricRuleStopsRight[:]
	} else {
		stops = make([]rgbStop, len(colors))
		for i, c := range colors {
			stops[i] = parseHexStop(c)
		}
	}

	// ANSI SGR prefix constants.
	const (
		boldOn      = "\x1b[1m"
		reset       = "\x1b[0m"
		fgTrueColor = "\x1b[38;2;"
		bgTrueColor = "\x1b[48;2;"
	)

	// bgSeq is the background-restore sequence written after every reset.
	// Pre-build it once to avoid repeated allocations in the hot loop.
	var bgSeq string
	if hasBg {
		var bb strings.Builder
		bb.WriteString(bgTrueColor)
		writeUint8(&bb, bgR)
		bb.WriteByte(';')
		writeUint8(&bb, bgG)
		bb.WriteByte(';')
		writeUint8(&bb, bgB)
		bb.WriteByte('m')
		bgSeq = bb.String()
	}

	col := 0
	for _, r := range s {
		// Printable ASCII is always one column; skip the string(r) allocation
		// on the hot path.  Non-ASCII keeps the existing width calculation so
		// the rendered bytes stay identical.
		rw := 1
		if r < 0x20 || r >= 0x7f {
			if narrowSingleWidthRune(r) {
				rw = 1
			} else {
				rw = strWidth(string(r))
			}
		}
		var t float64
		if totalW > 1 {
			t = float64(col) / float64(totalW-1)
		}
		c := interpolateStops(stops, t)
		r8, g8, b8 := clampU8(c.r), clampU8(c.g), clampU8(c.b)

		// Write: ESC[38;2;R;G;Bm [ESC[48;2;...m] [ESC[1m] char ESC[0m [ESC[48;2;...m]
		out.WriteString(fgTrueColor)
		writeUint8(out, r8)
		out.WriteByte(';')
		writeUint8(out, g8)
		out.WriteByte(';')
		writeUint8(out, b8)
		out.WriteByte('m')
		if hasBg {
			out.WriteString(bgSeq)
		}
		if bold {
			out.WriteString(boldOn)
		}
		out.WriteRune(r)
		out.WriteString(reset)
		// After reset, restore background so trailing padding / next segment
		// inherit the correct background colour.
		if hasBg {
			out.WriteString(bgSeq)
		}
		col += rw
	}
}

// writeGradientRule writes n copies of the "─" box-drawing rune coloured by
// the gradient defined by stops, matching gradientText(strings.Repeat("─", n),
// false, colors...) where stops are the pre-parsed colours.
func writeGradientRule(out *strings.Builder, n int, stops []rgbStop) {
	if n <= 0 || len(stops) < 2 {
		return
	}
	if lipgloss.ColorProfile().Name() == "Ascii" {
		out.Grow(out.Len() + n*len("─"))
		for range n {
			out.WriteString("─")
		}
		return
	}
	out.Grow(out.Len() + n*32)
	col := 0
	for range n {
		var t float64
		if n > 1 {
			t = float64(col) / float64(n-1)
		}
		c := interpolateStops(stops, t)
		out.WriteString("\x1b[38;2;")
		writeUint8(out, clampU8(c.r))
		out.WriteByte(';')
		writeUint8(out, clampU8(c.g))
		out.WriteByte(';')
		writeUint8(out, clampU8(c.b))
		out.WriteString("m─\x1b[0m")
		col++
	}
}

// writeUint8 writes a uint8 value in decimal to b without any allocation.
func writeUint8(b *strings.Builder, v uint8) {
	if v >= 100 {
		b.WriteByte('0' + v/100)
		b.WriteByte('0' + (v/10)%10)
		b.WriteByte('0' + v%10)
	} else if v >= 10 {
		b.WriteByte('0' + v/10)
		b.WriteByte('0' + v%10)
	} else {
		b.WriteByte('0' + v)
	}
}

// writeCenteredGradientText applies the default gradient to text, strips
// surrounding whitespace, then re-centres the result within avail display
// columns, appending directly to sb.
func writeCenteredGradientText(sb *strings.Builder, text string, avail int) {
	core := strings.TrimSpace(text)
	coreW := strWidth(core)
	pad := avail - coreW
	left, right := 0, 0
	if pad > 0 {
		left = pad / 2
		right = pad - left
	}
	if len(core) > 0 && coreW > 0 {
		sb.Grow(sb.Len() + left + coreW*40 + right)
	} else {
		sb.Grow(sb.Len() + left + right)
	}
	writeSpaces(sb, left)
	if len(core) > 0 && coreW > 0 && lipgloss.ColorProfile().Name() != "Ascii" {
		writeGradientRunes(sb, core, coreW, true, "", gradientColors)
	} else {
		sb.WriteString(core)
	}
	writeSpaces(sb, right)
}

// absInt returns the absolute value of n.
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// strWidth returns the terminal display width of s (handles CJK, Nerd Font, etc.)
// using the same wcwidth table that lipgloss uses internally.
//
// Fast path: printable ASCII bytes count one column; complete SGR sequences
// (ESC [ params m) take no columns; runes in the narrow, non-combining ranges
// the UI commonly renders (Latin-1 punctuation, general punctuation except
// invisible format characters, arrows, box drawing/block elements and the
// Nerd Font private-use area) count one column. Anything else — control
// bytes, non-SGR escapes, combining marks, wide CJK, emoji — falls back to
// ansi.StringWidth so the result is always identical to it.
func strWidth(s string) int {
	w := 0
	for i := 0; i < len(s); {
		b := s[i]
		if b >= 0x20 && b < 0x7f {
			start := i
			i++
			for i < len(s) && s[i] >= 0x20 && s[i] < 0x7f {
				i++
			}
			w += i - start
			continue
		}
		switch {
		case b == 0x1b:
			if i+1 >= len(s) || s[i+1] != '[' {
				return ansi.StringWidth(s)
			}
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j >= len(s) || s[j] != 'm' {
				return ansi.StringWidth(s)
			}
			i = j + 1
		case b >= 0x80:
			if b >= 0xC2 && b <= 0xDF && i+1 < len(s) && s[i+1]&0xC0 == 0x80 {
				r := rune(b&0x1F)<<6 | rune(s[i+1]&0x3F)
				if !narrowSingleWidthRune(r) {
					return ansi.StringWidth(s)
				}
				w++
				i += 2
				continue
			}
			if b >= 0xE0 && b <= 0xEF && i+2 < len(s) &&
				s[i+1]&0xC0 == 0x80 && s[i+2]&0xC0 == 0x80 &&
				(b != 0xE0 || s[i+1] >= 0xA0) && (b != 0xED || s[i+1] < 0xA0) {
				r := rune(b&0x0F)<<12 | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F)
				if !narrowSingleWidthRune(r) {
					return ansi.StringWidth(s)
				}
				w++
				i += 3
				continue
			}
			r, size := utf8.DecodeRuneInString(s[i:])
			if size == 1 || !narrowSingleWidthRune(r) {
				return ansi.StringWidth(s)
			}
			w++
			i += size
		default:
			return ansi.StringWidth(s)
		}
	}
	return w
}

// narrowSingleWidthRune reports whether r is known to occupy exactly one
// terminal column and never combine with adjacent characters. Every range
// below is verified exhaustively against ansi.StringWidth in width_test.go.
func narrowSingleWidthRune(r rune) bool {
	// Hot ranges first: box drawing, block elements and ornaments (panel
	// borders, spinners, separators) are narrow single-width characters and
	// appear on nearly every rendered line, so they must not walk the long
	// range list below.
	switch {
	case r >= 0x2500 && r <= 0x25FC, r == 0x25FF: // Box Drawing, Block Elements, Geometric Shapes (except 25FD/25FE, 26xx)
		return true
	case r >= 0x2010 && r <= 0x2017, r >= 0x201A && r <= 0x2027,
		r >= 0x202F && r <= 0x205F, r == 0x2065:
		return true
	case r >= 0x2190 && r <= 0x21FF: // Arrows
		return true
	}
	switch {
	case r >= 0x00A0 && r <= 0x00FF:
		return r != 0x00AD
	case r >= 0x2000 && r <= 0x200A, r >= 0x2010 && r <= 0x2017,
		r >= 0x201A && r <= 0x2027, r >= 0x202F && r <= 0x205F, r == 0x2065:
		return true
	case r >= 0x2190 && r <= 0x21FF,
		r >= 0x2300 && r <= 0x2319, r >= 0x231C && r <= 0x2328,
		r >= 0x232B && r <= 0x23E8, r >= 0x23ED && r <= 0x23EF,
		r >= 0x23F1 && r <= 0x23F2, r >= 0x23F4 && r <= 0x23FF,
		r >= 0x2500 && r <= 0x25FC, r == 0x25FF,
		r >= 0x2600 && r <= 0x2613, r >= 0x2616 && r <= 0x262F,
		r >= 0x2638 && r <= 0x2647, r >= 0x2654 && r <= 0x267E,
		r >= 0x2680 && r <= 0x2689, r >= 0x2690 && r <= 0x2692,
		r >= 0x2694 && r <= 0x26A0, r >= 0x26A2 && r <= 0x26A9,
		r >= 0x26AC && r <= 0x26BC, r >= 0x26BF && r <= 0x26C3,
		r >= 0x26C6 && r <= 0x26CD, r >= 0x26CF && r <= 0x26D3,
		r >= 0x26D5 && r <= 0x26E9, r >= 0x26EB && r <= 0x26F1,
		r == 0x26F4, r >= 0x26F6 && r <= 0x26F9, r >= 0x26FB && r <= 0x26FC,
		r >= 0x26FE && r <= 0x2704, r >= 0x2706 && r <= 0x2709,
		r >= 0x270C && r <= 0x2727, r >= 0x2729 && r <= 0x274B,
		r == 0x274D, r >= 0x274F && r <= 0x2752, r == 0x2756,
		r >= 0x2758 && r <= 0x2794, r >= 0x2798 && r <= 0x27AF,
		r >= 0x27B1 && r <= 0x27BE, r >= 0x27C0 && r <= 0x27FF,
		r >= 0x2B00 && r <= 0x2B1A, r >= 0x2B1D && r <= 0x2B4F,
		r >= 0x2B51 && r <= 0x2B54, r >= 0x2B56 && r <= 0x2BFF,
		r >= 0xE000 && r <= 0xF8FF,
		r >= 0xF0000 && r <= 0xFFFFD, r >= 0x100000 && r <= 0x10FFFD:
		return true
	}
	return false
}

// stylePanelBorderGlyph renders the border glyphs with the same foreground
// colour as stylePanelBorder; used by renderPanelBorder's fast path.
var stylePanelBorderGlyph = lipgloss.NewStyle().Foreground(lipgloss.Color(surface1))

// renderPanelBorder draws content inside the rounded panel border at the
// given inner dimensions.  content whose lines already fit innerW and that
// contains no tabs, carriage returns or other control bytes is bordered
// directly, skipping lipgloss' per-grapheme Wrap and re-measurement; the
// output is byte-identical to
// stylePanelBorder.Width(innerW).Height(innerH).Render(content).
// Everything else falls back to that style.
// panelBlock is a rendered bordered panel together with the geometry the
// direct border path guarantees: every line has display width width and there
// are exactly rows lines.  ok is false when the lipgloss fallback renderer was
// used and the widths are not known to be uniform.
type panelBlock struct {
	text  string
	width int
	rows  int
	ok    bool
}

func renderPanelBorder(content string, innerW, innerH int) string {
	return renderPanelBorderBlock(content, innerW, innerH).text
}

// renderPanelBorderBlock renders content inside a bordered panel and reports
// the panel geometry when the direct path (every inner row padded to innerW,
// bordered by one column on each side) was used.
func renderPanelBorderBlock(content string, innerW, innerH int) panelBlock {
	if innerW <= 0 || innerH <= 0 {
		return panelBlock{text: stylePanelBorder.Width(innerW).Height(innerH).Render(content)}
	}
	var lb panelLayoutBuf
	layout := layoutPanelLines(content, innerW, &lb)
	if !layout.ok {
		return panelBlock{text: stylePanelBorder.Width(innerW).Height(innerH).Render(content)}
	}
	widths := layout.widths
	rows := len(widths)
	if innerH > rows {
		rows = innerH
	}
	edges := borderEdgesFor(innerW)
	var sb strings.Builder
	// Exact output estimate: line content (kept as-is, ANSI included),
	// per-line padding to innerW, and the left/right edge bytes per row.
	contentRows := len(widths)
	if contentRows > rows {
		contentRows = rows
	}
	padBytes := 0
	for i := 0; i < contentRows; i++ {
		if w := widths[i]; w < innerW {
			padBytes += innerW - w
		}
	}
	if extra := rows - contentRows; extra > 0 {
		padBytes += extra * innerW
	}
	sideBytes := len(edges.left) * rows
	// Only line bytes are written (the newline separators are replaced by
	// "\n" + edge writes), so size the buffer from the measured line spans.
	lineBytes := 0
	for i := 0; i < contentRows; i++ {
		lineBytes += layout.ends[i] - layout.starts[i]
	}
	sb.Grow(len(edges.top) + len(edges.bottom) + lineBytes + padBytes + 2*sideBytes + rows + 8)
	sb.WriteString(edges.top)
	for i := 0; i < rows; i++ {
		sb.WriteByte('\n')
		sb.WriteString(edges.left)
		if i < len(widths) {
			sb.WriteString(content[layout.starts[i]:layout.ends[i]])
			if w := widths[i]; w < innerW {
				writeSpaces(&sb, innerW-w)
			}
		} else {
			writeSpaces(&sb, innerW)
		}
		sb.WriteString(edges.left)
	}
	sb.WriteByte('\n')
	sb.WriteString(edges.bottom)
	return panelBlock{text: sb.String(), width: innerW + 2, rows: rows + 2, ok: true}
}

// renderCenteredPanelBorder is the fused centerBlock + renderPanelBorder path
// used by the right-hand player panels: it measures the content lines once,
// centres them inside innerW x innerH and writes the bordered panel directly.
// Content that does not satisfy the direct-border validity rules (plain SGR
// only, no tabs/CRs, every line fits innerW) returns ok=false so the caller
// falls back to centerBlock + renderPanelBorderBlock for byte-identical output.
func renderCenteredPanelBorder(content string, innerW, innerH int) panelBlock {
	if innerW <= 0 || innerH <= 0 {
		return panelBlock{}
	}
	var lb panelLayoutBuf
	layout := layoutPanelLines(content, innerW, &lb)
	if !layout.ok {
		return panelBlock{}
	}
	widths := layout.widths
	nLines := len(widths)
	widest := layout.widest
	horiz := innerW > widest
	gap, top, bottom := 0, 0, 0
	if innerH > nLines {
		gap = innerH - nLines
		spilt := (gap + 1) / 2
		top = gap - spilt
		bottom = gap - top
	}
	rows := nLines + gap
	if innerH > rows {
		rows = innerH
	}
	edges := borderEdgesFor(innerW)
	lineBytes := 0
	for i := 0; i < nLines; i++ {
		lineBytes += layout.ends[i] - layout.starts[i]
	}
	var sb strings.Builder
	sb.Grow(len(edges.top) + len(edges.bottom) + lineBytes + (rows+1)*(2*len(edges.left)+innerW+1) + 8)
	sb.WriteString(edges.top)
	writeRow := func(line string, lw int) {
		sb.WriteByte('\n')
		sb.WriteString(edges.left)
		if horiz {
			total := innerW - lw
			right := (total + 1) / 2
			left := total - right
			writeSpaces(&sb, left)
			sb.WriteString(line)
			writeSpaces(&sb, right)
		} else {
			sb.WriteString(line)
			if lw < innerW {
				writeSpaces(&sb, innerW-lw)
			}
		}
		sb.WriteString(edges.left)
	}
	blankRow := func() {
		sb.WriteByte('\n')
		sb.WriteString(edges.left)
		writeSpaces(&sb, innerW)
		sb.WriteString(edges.left)
	}
	for i := 0; i < top; i++ {
		blankRow()
	}
	for idx := 0; idx < nLines; idx++ {
		writeRow(content[layout.starts[idx]:layout.ends[idx]], widths[idx])
	}
	for i := 0; i < bottom; i++ {
		blankRow()
	}
	sb.WriteByte('\n')
	sb.WriteString(edges.bottom)
	return panelBlock{text: sb.String(), width: innerW + 2, rows: rows + 2, ok: true}
}

// joinPanelBlocks concatenates two full-width bordered panels side by side
// without re-measuring any line: every row of a panel already has display
// width width, and a shorter panel is padded with blank rows of that width.
// It returns the joined text and its uniform line width.
func joinPanelBlocks(l, r panelBlock) (string, int, bool) {
	if !l.ok || !r.ok || l.rows <= 0 || r.rows <= 0 {
		return "", 0, false
	}
	height := l.rows
	if r.rows > height {
		height = r.rows
	}
	width := l.width + r.width
	var sb strings.Builder
	sb.Grow(height*(width+1) + 8)
	// Walk both panels row by row in one pass: each row is a newline-free slice
	// of its panel text, and a shorter panel contributes padded blank rows.
	ls, rs := l.text, r.text
	for row := 0; row < height; row++ {
		if row > 0 {
			sb.WriteByte('\n')
		}
		if row < l.rows {
			if end := strings.IndexByte(ls, '\n'); end >= 0 {
				sb.WriteString(ls[:end])
				ls = ls[end+1:]
			} else {
				sb.WriteString(ls)
				ls = ""
			}
		} else {
			writeSpaces(&sb, l.width)
		}
		if row < r.rows {
			if end := strings.IndexByte(rs, '\n'); end >= 0 {
				sb.WriteString(rs[:end])
				rs = rs[end+1:]
			} else {
				sb.WriteString(rs)
				rs = ""
			}
		} else {
			writeSpaces(&sb, r.width)
		}
	}
	return sb.String(), width, true
}

// renderLeftPanel renders the left track-list / playlist panel and records its
// geometry for the frame-wide fast path.
func (a *App) renderLeftPanel(content string, innerW, innerH int) string {
	block := renderPanelBorderBlock(content, innerW, innerH)
	a.frameLeftPanel = block
	return block.text
}

// renderRightPanel renders the right player/lyrics panel centred inside
// innerW x innerH and records its geometry for the frame-wide fast path.
func (a *App) renderRightPanel(content string, innerW, innerH int) string {
	block := renderCenteredPanelBorder(content, innerW, innerH)
	if !block.ok {
		block = renderPanelBorderBlock(centerBlock(content, innerW, innerH), innerW, innerH)
	}
	a.frameRightPanel = block
	return block.text
}

// borderEdges caches the styled top edge, side glyph and bottom edge strings
// for one inner width and colour profile.  The glyphs are constant across
// frames, so repeating them per panel would allocate every render.
type borderEdges struct {
	top    string
	left   string
	bottom string
}

type borderEdgeKey struct {
	profile int
	w       int
}

var (
	borderEdgeMu    sync.RWMutex
	borderEdgeCache = map[borderEdgeKey]borderEdges{}
)

func borderEdgesFor(w int) borderEdges {
	key := borderEdgeKey{profile: profileID(), w: w}
	borderEdgeMu.RLock()
	if e, ok := borderEdgeCache[key]; ok {
		borderEdgeMu.RUnlock()
		return e
	}
	borderEdgeMu.RUnlock()
	edge := stylePanelBorderGlyph.Render
	e := borderEdges{
		top:    edge("╭" + strings.Repeat("─", w) + "╮"),
		left:   edge("│"),
		bottom: edge("╰" + strings.Repeat("─", w) + "╯"),
	}
	borderEdgeMu.Lock()
	borderEdgeCache[key] = e
	borderEdgeMu.Unlock()
	return e
}

// spaceBlock is a reusable run of spaces; writeSpaces slices it to avoid a
// strings.Repeat allocation on every padded row.
const spaceBlock = "                                                                " +
	"                                                                " +
	"                                                                " +
	"                                                                " +
	"                                                                " +
	"                                                                " +
	"                                                                " +
	"                                                                "

func writeSpaces(sb *strings.Builder, n int) {
	for n > len(spaceBlock) {
		sb.WriteString(spaceBlock)
		n -= len(spaceBlock)
	}
	if n > 0 {
		sb.WriteString(spaceBlock[:n])
	}
}

// panelLineLayout is the single-pass measurement of panel content used by the
// direct-border renderers: per-line display widths plus the byte offsets of
// every "\n"-separated line inside the source string.
type panelLineLayout struct {
	widths []int
	starts []int
	ends   []int
	widest int
	ok     bool
}

// panelLayoutBuf holds the stack storage for a panelLineLayout so typical
// panels do not allocate; taller content grows through append.
type panelLayoutBuf struct {
	widths [128]int
	starts [128]int
	ends   [128]int
}

// layoutPanelLines validates content for the direct-border fast path and, in
// one pass, records each line's display width and byte range.  The validity
// rules match the legacy renderers exactly: only plain SGR sequences (ESC [
// params m) may carry ESC, tabs/carriage returns/other control bytes are
// rejected, every line must fit innerW and no SGR style may still be active
// at a newline or at the end of the content.  Non-ASCII runs are measured with
// strWidth.
func layoutPanelLines(content string, innerW int, buf *panelLayoutBuf) panelLineLayout {
	layout := panelLineLayout{
		widths: buf.widths[:0],
		starts: buf.starts[:0],
		ends:   buf.ends[:0],
	}
	lineW := 0
	lineStart := 0
	styleActive := false
	for i := 0; i < len(content); {
		b := content[i]
		switch {
		case b == '\n':
			if styleActive || lineW > innerW {
				return panelLineLayout{}
			}
			layout.widths = append(layout.widths, lineW)
			layout.starts = append(layout.starts, lineStart)
			layout.ends = append(layout.ends, i)
			if lineW > layout.widest {
				layout.widest = lineW
			}
			lineW = 0
			styleActive = false
			i++
			lineStart = i
		case b == 0x1b:
			if i+1 >= len(content) || content[i+1] != '[' {
				return panelLineLayout{}
			}
			j := i + 2
			for j < len(content) && (content[j] < 0x40 || content[j] > 0x7e) {
				j++
			}
			if j >= len(content) || content[j] != 'm' {
				return panelLineLayout{}
			}
			styleActive = sgrLeavesStyle(content[i+2 : j])
			i = j + 1
		case b >= 0x20 && b < 0x7f:
			start := i
			for i < len(content) && content[i] >= 0x20 && content[i] < 0x7f {
				i++
			}
			lineW += i - start
		case b >= 0x80:
			start := i
			for i < len(content) && content[i] >= 0x80 {
				i++
			}
			lineW += strWidth(content[start:i])
		default:
			return panelLineLayout{}
		}
	}
	if styleActive || lineW > innerW {
		return panelLineLayout{}
	}
	layout.widths = append(layout.widths, lineW)
	layout.starts = append(layout.starts, lineStart)
	layout.ends = append(layout.ends, len(content))
	if lineW > layout.widest {
		layout.widest = lineW
	}
	layout.ok = true
	return layout
}

// measurePanelLines validates content for renderPanelBorder's direct path
// and returns the display width of each "\n"-separated line in one pass.
// Content must contain no tab, carriage return or control byte other than
// ESC (SGR sequences) and newline, and every line must fit innerW and end
// without an active SGR style.  lipgloss' Wrap re-emits an open style at the
// start of the next line and appends a reset, so lines that leave a style
// open (or any other CSI sequence) fall back to the style renderer and stay
// byte-identical.
func measurePanelLines(content string, innerW int) ([]int, bool) {
	return measurePanelLinesInto(content, innerW, nil)
}

// measurePanelLinesInto is measurePanelLines writing widths into buf (which
// may be a caller stack array; append grows it for very tall content).
func measurePanelLinesInto(content string, innerW int, buf []int) ([]int, bool) {
	var lb panelLayoutBuf
	layout := layoutPanelLines(content, innerW, &lb)
	if !layout.ok {
		return nil, false
	}
	return append(buf[:0], layout.widths...), true
}

// panelBorderFits reports whether content can take the direct border path.
func panelBorderFits(content string, innerW int) bool {
	_, ok := measurePanelLines(content, innerW)
	return ok
}

// sgrLeavesStyle reports whether one SGR parameter list (the bytes between
// ESC[ and the final m) leaves a style active: the last parameter decides —
// a reset ("", "0") clears the style, any other parameter applies one.
func sgrLeavesStyle(params string) bool {
	if params == "" {
		return false
	}
	cur := false
	for start := 0; ; {
		end := strings.IndexByte(params[start:], ';')
		p := params[start:]
		if end >= 0 {
			p = params[start : start+end]
		}
		if p == "" || p == "0" {
			cur = false
		} else {
			cur = true
		}
		if end < 0 {
			return cur
		}
		start += end + 1
	}
}

// centerBlock centres content horizontally and vertically inside a block of
// width w and height h, matching lipgloss.Place(w, h, lipgloss.Center,
// lipgloss.Center, content) with default (unstyled space) whitespace.  It
// measures each line with strWidth (ASCII fast path) and pads with plain
// spaces directly, skipping lipgloss' per-line ansi.StringWidth pass and
// whitespace style allocations.
func centerBlock(content string, w, h int) string {
	var wbuf [128]int
	nW := 0
	widest := 0
	nLines := 1
	for start := 0; ; {
		end := strings.IndexByte(content[start:], '\n')
		ln := content[start:]
		if end >= 0 {
			ln = content[start : start+end]
			nLines++
		}
		lw := strWidth(ln)
		if nW < len(wbuf) {
			wbuf[nW] = lw
			nW++
		}
		if lw > widest {
			widest = lw
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
	lines := nLines
	placedW := widest
	horiz := false
	if w > widest {
		placedW = w
		horiz = true
	}
	gap := 0
	top, bottom := 0, 0
	if h > lines {
		gap = h - lines
		spilt := (gap + 1) / 2
		top = gap - spilt
		bottom = gap - top
	}
	if !horiz && gap == 0 {
		return content
	}
	var b strings.Builder
	size := len(content) + 16
	if horiz {
		size += w * nLines
	}
	if gap > 0 {
		size += gap * (placedW + 1)
	}
	b.Grow(size)
	for i := 0; i < top; i++ {
		writeSpaces(&b, placedW)
		b.WriteByte('\n')
	}
	idx := 0
	for start := 0; ; {
		end := strings.IndexByte(content[start:], '\n')
		ln := content[start:]
		if end >= 0 {
			ln = content[start : start+end]
		}
		if start > 0 {
			b.WriteByte('\n')
		}
		lw := 0
		if idx < nW {
			lw = wbuf[idx]
		} else {
			lw = strWidth(ln)
		}
		idx++
		if horiz {
			// lipgloss: totalGap = gap + (widest - lineWidth) = w - lineWidth,
			// split = round(totalGap/2) goes right, the rest goes left.
			total := w - lw
			right := (total + 1) / 2
			left := total - right
			if left > 0 {
				writeSpaces(&b, left)
			}
			b.WriteString(ln)
			if right > 0 {
				writeSpaces(&b, right)
			}
		} else {
			b.WriteString(ln)
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
	for i := 0; i < bottom; i++ {
		b.WriteByte('\n')
		writeSpaces(&b, placedW)
	}
	return b.String()
}

// clipToWidth truncates a styled row to w visible columns without
// breaking ANSI sequences, so headers never wrap the panel divider.
// A single-line row that already fits is returned unchanged without going
// through lipgloss; everything else uses the MaxWidth style so the output is
// identical (ANSI-aware truncation, tab expansion, control-character handling).
func clipToWidth(s string, w int) string {
	if w > 0 && !strings.ContainsAny(s, "\n\t\r") && strWidth(s) <= w {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(w).Render(s)
}

// centerEmptyLines centres each line independently, then vertically centres
// the block. lipgloss.Place centres a multi-line block by its widest line,
// which would left-align shorter lines.
func centerEmptyLines(lines []string, innerW, maxRows int) string {
	var sb strings.Builder
	sb.Grow(len(lines) * (innerW + 16))
	for i, ln := range lines {
		if i > 0 {
			sb.WriteByte('\n')
		}
		styled := ansiStyled(ln, overlay0, "", false)
		w := strWidth(styled)
		pad := (innerW - w) / 2
		if pad < 0 {
			pad = 0
		}
		right := innerW - w - pad
		if right < 0 {
			right = 0
		}
		writeSpaces(&sb, pad)
		sb.WriteString(styled)
		writeSpaces(&sb, right)
	}
	return centerBlock(sb.String(), innerW, maxRows)
}

// fgColor returns s wrapped in a 24-bit ANSI foreground colour sequence
// WITHOUT a trailing reset, so the caller's outer lipgloss.Style.Render can
// apply its own background and reset correctly.  In the colourless Ascii
// profile it returns s unchanged (matching ansiStyled's plain output).
// fgHex must be a "#RRGGBB" string.
func fgColor(s, fgHex string) string {
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return s
	}
	c := parseHexStop(fgHex)
	var b strings.Builder
	b.WriteString("\x1b[38;2;")
	writeUint8(&b, clampU8(c.r))
	b.WriteByte(';')
	writeUint8(&b, clampU8(c.g))
	b.WriteByte(';')
	writeUint8(&b, clampU8(c.b))
	b.WriteByte('m')
	b.WriteString(s)
	return b.String()
}

// fgColorBold is like fgColor but also enables bold; Ascii returns s
// unchanged.
func fgColorBold(s, fgHex string) string {
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return s
	}
	c := parseHexStop(fgHex)
	var b strings.Builder
	b.WriteString("\x1b[1;38;2;")
	writeUint8(&b, clampU8(c.r))
	b.WriteByte(';')
	writeUint8(&b, clampU8(c.g))
	b.WriteByte(';')
	writeUint8(&b, clampU8(c.b))
	b.WriteByte('m')
	b.WriteString(s)
	return b.String()
}

// fgColorBoldBg applies foreground colour + bold to s, and also sets a
// background colour.  Neither a leading nor a trailing reset is emitted, so
// the sequence can be placed inside an outer lipgloss.Style.Render without
// disrupting that style's background.  Ascii returns s unchanged.
func fgColorBoldBg(s, fgHex, bgHex string) string {
	if lipgloss.ColorProfile().Name() == "Ascii" {
		return s
	}
	fg := parseHexStop(fgHex)
	bg := parseHexStop(bgHex)
	var b strings.Builder
	b.WriteString("\x1b[1;38;2;")
	writeUint8(&b, clampU8(fg.r))
	b.WriteByte(';')
	writeUint8(&b, clampU8(fg.g))
	b.WriteByte(';')
	writeUint8(&b, clampU8(fg.b))
	b.WriteString(";48;2;")
	writeUint8(&b, clampU8(bg.r))
	b.WriteByte(';')
	writeUint8(&b, clampU8(bg.g))
	b.WriteByte(';')
	writeUint8(&b, clampU8(bg.b))
	b.WriteByte('m')
	b.WriteString(s)
	return b.String()
}

// isPrintableASCII reports whether every byte of s is printable ASCII
// (0x20..0x7e), so each byte is one display column and one grapheme cluster.
// isPrintableASCIIBytes reports whether every byte of p is printable ASCII
// (0x20..0x7e), matching isPrintableASCII on the equivalent string.
func isPrintableASCIIBytes(p []byte) bool {
	for _, c := range p {
		if c < 0x20 || c > 0x7e {
			return false
		}
	}
	return true
}

func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if b := s[i]; b < 0x20 || b >= 0x7f {
			return false
		}
	}
	return true
}

// truncate shortens s so its display width ≤ maxW, appending "…" if cut.
// It delegates to ansi.Truncate, which is grapheme- and ANSI-aware.
func truncate(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if strWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	// Printable-ASCII fast path: every byte is one column, so the truncated
	// result is the first maxW-1 bytes plus the ellipsis.
	if isPrintableASCII(s) {
		return s[:maxW-1] + "…"
	}
	return ansi.Truncate(s, maxW, "…")
}

// padRight pads s with spaces on the right until its display width equals targetW.
func padRight(s string, targetW int) string {
	w := strWidth(s)
	if w >= targetW {
		return s
	}
	return s + strings.Repeat(" ", targetW-w)
}

// padLeft pads s with spaces on the left until its display width equals targetW.
func padLeft(s string, targetW int) string {
	w := strWidth(s)
	if w >= targetW {
		return s
	}
	return strings.Repeat(" ", targetW-w) + s
}

// fitWidth truncates or right-pads s so its display width equals w.  It is
// equivalent to padRight(truncate(s, w), w) but measures the string once in
// the common case where it already fits.
func fitWidth(s string, w int) string {
	if w <= 0 {
		return ""
	}
	sw := strWidth(s)
	if sw > w {
		if w == 1 {
			return "…"
		}
		if isPrintableASCII(s) {
			// Every byte is one column: first w-1 bytes plus the ellipsis
			// has display width exactly w.
			return s[:w-1] + "…"
		}
		cut := ansi.Truncate(s, w, "…")
		if cw := strWidth(cut); cw < w {
			return cut + strings.Repeat(" ", w-cw)
		}
		return cut
	}
	if sw == w {
		return s
	}
	if s == "" {
		return strings.Repeat(" ", w)
	}
	var b strings.Builder
	b.Grow(len(s) + w - sw)
	b.WriteString(s)
	for i := w - sw; i > 0; i-- {
		b.WriteByte(' ')
	}
	return b.String()
}

// fitWidthLeft is the left-padded counterpart of fitWidth, equivalent to
// padLeft(truncate(s, w), w).
func fitWidthLeft(s string, w int) string {
	if w <= 0 {
		return ""
	}
	sw := strWidth(s)
	if sw > w {
		if w == 1 {
			return "…"
		}
		if isPrintableASCII(s) {
			return s[:w-1] + "…"
		}
		cut := ansi.Truncate(s, w, "…")
		if cw := strWidth(cut); cw < w {
			return strings.Repeat(" ", w-cw) + cut
		}
		return cut
	}
	if sw == w {
		return s
	}
	if s == "" {
		return strings.Repeat(" ", w)
	}
	var b strings.Builder
	b.Grow(len(s) + w - sw)
	for i := w - sw; i > 0; i-- {
		b.WriteByte(' ')
	}
	b.WriteString(s)
	return b.String()
}

// wrapText splits s into lines of at most maxW display columns.
// It tries to break at '/' or ' ' boundaries; if no such boundary exists
// within a segment it hard-breaks at maxW.
//
// Iteration is grapheme-cluster-aware (via ansi.FirstGraphemeCluster) so that
// multi-rune sequences — combining diacritics, ZWJ emoji families, flag pairs
// — are treated as a single unit and their display width is measured correctly.
func wrapText(s string, maxW int) []string {
	if maxW <= 0 {
		return []string{s}
	}
	if strWidth(s) <= maxW {
		return []string{s}
	}
	// Pure printable-ASCII input can be wrapped byte-wise: every byte is one
	// display column, so column accounting and grapheme iteration reduce to
	// an index scan.  Non-ASCII or control bytes keep the generic path.
	if isPrintableASCII(s) {
		lines := make([]string, 0, len(s)/maxW+1)
		for len(s) > maxW {
			breakAt := -1
			for i := maxW; i > 0; i-- {
				if s[i-1] == '/' || s[i-1] == ' ' {
					breakAt = i
					break
				}
			}
			if breakAt > 0 {
				lines = append(lines, s[:breakAt])
				s = strings.TrimLeft(s[breakAt:], " ")
			} else {
				lines = append(lines, s[:maxW])
				s = s[maxW:]
			}
		}
		if s != "" {
			lines = append(lines, s)
		}
		return lines
	}

	var lines []string
	for len(s) > 0 {
		// Single-pass scan: track columns, last soft-break, and hard-break.
		col := 0
		consumed := 0 // bytes consumed so far
		breakAt := -1 // byte offset of last '/' or ' ' break (inclusive)
		hardAt := -1  // byte offset at which we first exceed maxW

		rest := s
		for len(rest) > 0 {
			cluster, w := ansi.FirstGraphemeCluster(rest, ansi.GraphemeWidth)
			clusterLen := len(cluster)

			if col+w > maxW {
				hardAt = consumed
				break
			}
			// Soft-break: '/' or ' ' are always single-byte ASCII clusters.
			if cluster == "/" || cluster == " " {
				breakAt = consumed + clusterLen
			}
			col += w
			consumed += clusterLen
			rest = rest[clusterLen:]
		}

		if hardAt < 0 {
			// Remainder fits entirely — done.
			break
		}

		if breakAt > 0 {
			lines = append(lines, s[:breakAt])
			s = strings.TrimLeft(s[breakAt:], " ")
		} else if hardAt > 0 {
			lines = append(lines, s[:hardAt])
			s = s[hardAt:]
		} else {
			// hardAt == 0: the very first cluster is wider than maxW.
			// Emit it as its own line so the loop always makes progress.
			first, _ := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
			lines = append(lines, first)
			s = s[len(first):]
		}
	}
	if s != "" {
		lines = append(lines, s)
	}
	return lines
}

// rowMidText builds the middle-column text for a track list row:
//
//	Album · Artist · Title
//
// Parts that are empty are omitted.  The result is used both for direct
// display (non-selected rows) and as the Marquee source (selected row).
func rowMidText(t library.Track) string {
	album := library.SanitizeDisplayText(t.Album)
	var artist string
	if t.Artist != "" {
		artist = displayArtist(t)
	}
	title := t.DisplayTitle()
	var b strings.Builder
	b.Grow(len(album) + len(artist) + len(title) + 6)
	sep := false
	if album != "" {
		b.WriteString(album)
		sep = true
	}
	if artist != "" {
		if sep {
			b.WriteString(" · ")
		}
		b.WriteString(artist)
		sep = true
	}
	if sep {
		b.WriteString(" · ")
	}
	b.WriteString(title)
	return b.String()
}

// writeRowMid writes the middle-column text (album · artist · title) fitted
// to exactly w columns, matching fitWidth(rowMidText(t), w) with one width
// pass and no joined string unless truncation is needed.
func writeRowMid(b *strings.Builder, t library.Track, w int) {
	if w <= 0 {
		return
	}
	album := library.SanitizeDisplayText(t.Album)
	var artist string
	if t.Artist != "" {
		artist = displayArtist(t)
	}
	title := t.DisplayTitle()
	aw, arw, tw := strWidth(album), strWidth(artist), strWidth(title)
	total := aw + arw + tw
	nParts := 0
	if aw > 0 {
		nParts++
	}
	if arw > 0 {
		nParts++
	}
	if nParts > 0 {
		total += 3 * nParts // one " · " separator before every part except the first
	}
	if total > w {
		var raw strings.Builder
		raw.Grow(len(album) + len(artist) + len(title) + 6)
		sep := false
		if album != "" {
			raw.WriteString(album)
			sep = true
		}
		if artist != "" {
			if sep {
				raw.WriteString(" · ")
			}
			raw.WriteString(artist)
			sep = true
		}
		if sep {
			raw.WriteString(" · ")
		}
		raw.WriteString(title)
		b.WriteString(fitWidth(raw.String(), w))
		return
	}
	sep := false
	if album != "" {
		b.WriteString(album)
		sep = true
	}
	if artist != "" {
		if sep {
			b.WriteString(" · ")
		}
		b.WriteString(artist)
		sep = true
	}
	if sep {
		b.WriteString(" · ")
	}
	b.WriteString(title)
	if total < w {
		writeSpaces(b, w-total)
	}
}

// writeRightColLeft writes "FORMAT mm:ss" right-aligned to exactly w columns,
// matching fitWidthLeft(trackRightColText(t), w) without an intermediate
// string when the text fits.
func writeRightColLeft(b *strings.Builder, t *library.Track, w int) {
	if w <= 0 {
		return
	}
	format := t.Format()
	var buf [64]byte
	n := len(format)
	copy(buf[:], format)
	buf[n] = ' '
	n++
	n = writeDuration(buf[:], n, t.Duration)
	// Format is normally ASCII letters/digits; strWidth handles any glyphs.
	rw := strWidth(format) + 1 + (n - len(format) - 1)
	if rw > w {
		b.WriteString(fitWidthLeft(string(buf[:n]), w))
		return
	}
	if rw < w {
		writeSpaces(b, w-rw)
	}
	b.Write(buf[:n])
}

// displayArtist returns the localised artist name for display.
func displayArtist(t library.Track) string {
	if t.Artist != "" {
		return library.SanitizeDisplayText(t.Artist)
	}
	return T("unknown_artist")
}

// writeCenteredTimePair appends the "mm:ss / mm:ss" time row centred in w
// columns and styled with fg, matching
// writeCenterLines(sb, formatTimePair(pos, dur), w, fg, false). The time
// text is formatted into a stack buffer; quantised profiles fall back.
func writeCenteredTimePair(sb *strings.Builder, pos, dur time.Duration, w int, fg string) {
	var buf [40]byte
	n := writeDuration(buf[:], 0, pos)
	buf[n] = ' '
	buf[n+1] = '/'
	buf[n+2] = ' '
	n += 3
	n = writeDuration(buf[:], n, dur)
	tw := n
	profile := lipgloss.ColorProfile().Name()
	if profile != "TrueColor" && profile != "Ascii" {
		writeCenterLines(sb, string(buf[:n]), w, fg, false)
		return
	}
	if w > 0 && tw > w {
		writeCenterLines(sb, string(buf[:n]), w, fg, false)
		return
	}
	target := tw
	if w > target {
		target = w
	}
	left := (target - tw) / 2
	right := target - tw - left
	if left > 0 {
		writeSpaces(sb, left)
	}
	if profile == "TrueColor" && fg != "" {
		writeStyledOpen(sb, fg, "", false)
		sb.Write(buf[:n])
		sb.WriteString("\x1b[0m")
	} else {
		sb.Write(buf[:n])
	}
	if right > 0 {
		writeSpaces(sb, right)
	}
}

// formatDuration converts a duration to mm:ss without fmt allocations.
func formatDuration(d time.Duration) string {
	var buf [32]byte
	return string(buf[:writeDuration(buf[:], 0, d)])
}

// durationTextWidth returns the display width of writeDuration's mm:ss
// output for a non-negative duration without formatting a string.  Minutes
// are written with at least two digits, then a colon and two seconds digits.
func durationTextWidth(d time.Duration) int {
	if d < 0 {
		d = 0
	}
	w := digitsWidth(int(d / time.Minute))
	if w < 2 {
		w = 2
	}
	return w + 3
}

// writeDuration writes mm:ss for d into buf at off and returns the next
// write offset. Negative durations are clamped to zero.
func writeDuration(buf []byte, off int, d time.Duration) int {
	if d < 0 {
		d = 0
	}
	t := int(d.Seconds())
	n := writeTwoDigits(buf, off, t/60)
	buf[n] = ':'
	n++
	return writeTwoDigits(buf, n, t%60)
}

// formatDurationSlash returns "mm:ss/mm:ss" for position and duration.
func formatDurationSlash(pos, dur time.Duration) string {
	var buf [40]byte
	n := writeDuration(buf[:], 0, pos)
	buf[n] = '/'
	n++
	n = writeDuration(buf[:], n, dur)
	return string(buf[:n])
}

// formatTimePair returns "mm:ss / mm:ss" for position and duration, matching
// fmt.Sprintf("%s / %s", formatDuration(pos), formatDuration(dur)) without
// the intermediate strings.
func formatTimePair(pos, dur time.Duration) string {
	var buf [40]byte
	n := writeDuration(buf[:], 0, pos)
	buf[n] = ' '
	buf[n+1] = '/'
	buf[n+2] = ' '
	n += 3
	n = writeDuration(buf[:], n, dur)
	return string(buf[:n])
}

// writeTwoDigits writes decimal n (at least two digits, wider if needed) to
// buf at off and returns the next write offset.
func writeTwoDigits(buf []byte, off, n int) int {
	if n < 10 {
		buf[off] = '0'
		buf[off+1] = byte('0' + n)
		return off + 2
	}
	var tmp [24]byte
	k := len(tmp)
	for n > 0 {
		k--
		tmp[k] = byte('0' + n%10)
		n /= 10
	}
	return off + copy(buf[off:], tmp[k:])
}

// progressPct returns a value in [0, 1] for the progress bar.
func progressPct(pos, dur time.Duration) float64 {
	if dur <= 0 {
		return 0
	}
	p := float64(pos) / float64(dur)
	if p > 1 {
		return 1
	}
	return p
}

// visibleWindow computes [start, end) for the visible slice of a list.
func visibleWindow(cursor, total, maxRows int) (start, end int) {
	if total == 0 || maxRows <= 0 {
		return 0, 0
	}
	start = cursor - maxRows/2
	if start < 0 {
		start = 0
	}
	end = start + maxRows
	if end > total {
		end = total
		start = end - maxRows
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

// buildCoverPlaceholderSized renders a cover art placeholder box with an
// explicit outer size (outerCols × outerRows in terminal cell units).
// The border occupies 1 cell on each side, so the icon area is
// (outerCols-2) × (outerRows-2).
func buildCoverPlaceholderSized(outerCols, outerRows int) string {
	innerCols := outerCols - 2
	innerRows := outerRows - 2
	if innerCols < 1 {
		innerCols = 1
	}
	if innerRows < 1 {
		innerRows = 1
	}
	icon := lipgloss.NewStyle().
		Foreground(lipgloss.Color(blue)).Bold(true).Render(iconCoverPlaceholder())
	inner := centerBlock(icon, innerCols, innerRows)
	return styleCoverBorder.Width(innerCols).Height(innerRows).Render(inner)
}

// retroLabel returns a short display label for a retro preset index.
// It formats the target sample rate into a concise string, e.g. "11k", "344".
func retroLabel(idx int) string {
	hz := audio.RetroPresetRate(idx)
	if hz <= 0 {
		return "off"
	}
	if hz >= 1000 {
		// e.g. 1378 → "1.4k".
		return fmt.Sprintf("%.1fk", float64(hz)/1000.0)
	}
	return fmt.Sprintf("%d", hz)
}

// writeRowPlain appends one plain (non-decorated) track row to b: the 2-col
// icon or custom prefix, the middle column fitted to midW, and the right
// column fitted to rightW, wrapped in the given row style.  It emits the same
// bytes as writeStyled(prefix+fitWidth(rowMidText(t), midW)+
// fitWidthLeft(trackRightColText(&t), rightW), fg, bg, bold) without the
// intermediate cell strings.
// writeSelectedMarqueeRow writes the selected, non-playing marquee row
// straight into b, matching writeStyled(b, fg, bg, bold, icon,
// m.Render(midW), fitWidthLeft(trackRightColText(&t), rightW)) for the
// TrueColor and Ascii profiles when the marquee text fits.  It returns
// false when the legacy path must be used.
func writeSelectedMarqueeRow(b *strings.Builder, icon string, m *Marquee, t library.Track, midW, rightW int, fg, bg string, bold bool) bool {
	profile := lipgloss.ColorProfile().Name()
	if profile != "TrueColor" && profile != "Ascii" {
		return false
	}
	if m.text == "" || strings.ContainsAny(m.text, "\t\r") || m.textW > midW {
		return false
	}
	styled := profile == "TrueColor" && (fg != "" || bg != "" || bold)
	if styled {
		writeStyledOpen(b, fg, bg, bold)
	}
	b.WriteString(icon)
	b.WriteString(m.text)
	if pad := midW - m.textW; pad > 0 {
		writeSpaces(b, pad)
	}
	writeRightColLeft(b, &t, rightW)
	if styled {
		b.WriteString("\x1b[0m")
	}
	return true
}

func writeRowPlain(b *strings.Builder, prefix string, t library.Track, midW, rightW int, fg, bg string, bold bool) {
	writeRowPlainProfile(b, lipgloss.ColorProfile().Name(), prefix, t, midW, rightW, fg, bg, bold)
}

// writeRowPlainProfile is writeRowPlain with a pre-resolved color profile
// name, so row loops can avoid a profile lookup per row.
func writeRowPlainProfile(b *strings.Builder, profile, prefix string, t library.Track, midW, rightW int, fg, bg string, bold bool) {
	switch profile {
	case "TrueColor":
		if fg != "" || bg != "" || bold {
			writeStyledOpen(b, fg, bg, bold)
			b.WriteString(prefix)
			writeRowMid(b, t, midW)
			writeRightColLeft(b, &t, rightW)
			b.WriteString("\x1b[0m")
		} else {
			b.WriteString(prefix)
			writeRowMid(b, t, midW)
			writeRightColLeft(b, &t, rightW)
		}
	case "Ascii":
		b.WriteString(prefix)
		writeRowMid(b, t, midW)
		writeRightColLeft(b, &t, rightW)
	default:
		var lb strings.Builder
		lb.WriteString(prefix)
		writeRowMid(&lb, t, midW)
		writeRightColLeft(&lb, &t, rightW)
		b.WriteString(ansiStyled(lb.String(), fg, bg, bold))
	}
}

// appendIntBytes appends the decimal representation of n to dst.
func appendIntBytes(dst []byte, n int) []byte {
	if n == 0 {
		return append(dst, '0')
	}
	if n < 0 {
		dst = append(dst, '-')
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return append(dst, buf[i:]...)
}

// writeIntBytes writes the decimal representation of n into b without the
// allocations of strconv or fmt formatting.
func writeIntBytes(b *strings.Builder, n int) {
	if n == 0 {
		b.WriteByte('0')
		return
	}
	if n < 0 {
		b.WriteByte('-')
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	b.Write(buf[i:])
}

// writeFitWidthLeftRow writes pre + decimal(n) + suf right-aligned to exactly
// w columns (fitWidthLeft semantics), without building the formatted string
// when the text fits.
func writeFitWidthLeftRow(b *strings.Builder, pre string, n int, suf string, w int) {
	if w <= 0 {
		return
	}
	rw := strWidth(pre) + digitsWidth(n) + strWidth(suf)
	if rw > w {
		if len(pre)+digitsWidth(n)+len(suf) <= 64 {
			var buf [64]byte
			p := append(buf[:0], pre...)
			p = appendIntBytes(p, n)
			p = append(p, suf...)
			// Fast path for printable-ASCII text: write the truncated prefix
			// and the ellipsis straight into the builder without allocating
			// the intermediate string or running fitWidthLeft.
			if isPrintableASCIIBytes(p) {
				if w == 1 {
					b.WriteString("…")
				} else {
					b.Write(p[:w-1])
					b.WriteString("…")
				}
				return
			}
			b.WriteString(fitWidthLeft(string(p), w))
		} else {
			b.WriteString(fitWidthLeft(fmt.Sprintf("%s%d%s", pre, n, suf), w))
		}
		return
	}
	if rw < w {
		writeSpaces(b, w-rw)
	}
	b.WriteString(pre)
	writeIntBytes(b, n)
	b.WriteString(suf)
}

// centeredCachedBlock returns block centred inside w columns using the same
// rules and byte output as writeCenteredBlock.  The result is cached per
// (block identity, width, colour profile) on the App so consecutive frames
// with the same cover art do not re-measure every line.  Inputs that take
// the writeCenterLines fallback (tabs/CRs or lines wider than w) are not
// cached.
func (a *App) centeredCachedBlock(block string, w int) string {
	if strings.ContainsAny(block, "\t\r") {
		var sb strings.Builder
		writeCenterLines(&sb, block, w, "", false)
		return sb.String()
	}
	prof := profileID()
	if a.coverCentered != "" && a.coverCenteredW == w && a.coverCenteredProfile == prof &&
		len(a.coverCenteredSrc) == len(block) && a.coverCenteredSrc == block {
		return a.coverCentered
	}
	var sb strings.Builder
	writeCenteredBlock(&sb, block, w)
	out := sb.String()
	// Only cache when the block itself was fully measured (no fallback):
	// writeCenteredBlock falls back on tabs/CRs (already excluded) or when a
	// line is wider than w.
	if w <= 0 || !strings.Contains(block, "\n") || blockWidthAtMost(block, w) {
		a.coverCentered = out
		a.coverCenteredSrc = block
		a.coverCenteredW = w
		a.coverCenteredProfile = prof
	}
	return out
}

// blockWidthAtMost reports whether every newline-separated line of block has
// display width at most w.
func blockWidthAtMost(block string, w int) bool {
	for start := 0; start <= len(block); {
		end := strings.IndexByte(block[start:], '\n')
		ln := block[start:]
		if end >= 0 {
			ln = block[start : start+end]
		}
		if strWidth(ln) > w {
			return false
		}
		if end < 0 {
			return true
		}
		start += end + 1
	}
	return true
}

// writeCenteredBlock appends block centred inside w columns, matching
// writeCenterLines(sb, block, w, "", false) for unstyled multi-line blocks
// whose lines fit w. Lines wider than w or containing tabs/CRs fall back to
// writeCenterLines so wrapping stays identical.
func writeCenteredBlock(sb *strings.Builder, block string, w int) {
	if strings.ContainsAny(block, "\t\r") {
		writeCenterLines(sb, block, w, "", false)
		return
	}
	var wbuf [64]int
	nW := 0
	widest := 0
	nLines := 1
	for start := 0; ; {
		end := strings.IndexByte(block[start:], '\n')
		ln := block[start:]
		if end >= 0 {
			ln = block[start : start+end]
			nLines++
		}
		lw := strWidth(ln)
		if nW < len(wbuf) {
			wbuf[nW] = lw
			nW++
		}
		if lw > widest {
			widest = lw
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
	if w > 0 && widest > w {
		writeCenterLines(sb, block, w, "", false)
		return
	}
	target := widest
	if w > target {
		target = w
	}
	sb.Grow(sb.Len() + len(block) + target*nLines + 16)
	idx := 0
	for start := 0; ; {
		end := strings.IndexByte(block[start:], '\n')
		ln := block[start:]
		if end >= 0 {
			ln = block[start : start+end]
		}
		if start > 0 {
			sb.WriteByte('\n')
		}
		lw := 0
		if idx < nW {
			lw = wbuf[idx]
		} else {
			lw = strWidth(ln)
		}
		idx++
		left := (target - lw) / 2
		right := target - lw - left
		if left > 0 {
			writeSpaces(sb, left)
		}
		sb.WriteString(ln)
		if right > 0 {
			writeSpaces(sb, right)
		}
		if end < 0 {
			break
		}
		start += end + 1
	}
}
