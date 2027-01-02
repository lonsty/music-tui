package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

// writeProgressBar appends the playback progress bar of outer width to b.
// It emits the same bytes as bubbles/progress.Model.ViewAs(pct) with the
// default gradient ramp (#89B4FA → #CBA6F7 filled, #606060 empty, no
// percentage) in TrueColor, writing cells straight into b instead of
// formatting a termenv style per cell.  Other profiles return false so the
// caller falls back to the model renderer and colour quantisation stays
// identical.
func writeProgressBar(b *strings.Builder, width int, pct float64) bool {
	profile := lipgloss.ColorProfile().Name()
	if width <= 0 || (profile != "TrueColor" && profile != "Ascii") {
		return false
	}
	if pct < 0 {
		pct = 0
	} else if pct > 1 {
		pct = 1
	}
	fw := int(math.Round(float64(width) * pct))
	if fw < 0 {
		fw = 0
	} else if fw > width {
		fw = width
	}
	if profile == "Ascii" {
		// No SGR sequences are emitted in Ascii; the bar is plain runs of
		// the full and empty glyphs.
		for i := 0; i < fw; i++ {
			b.WriteString(progressFullGlyph)
		}
		for i := fw; i < width; i++ {
			b.WriteString(progressEmptyGlyph)
		}
		return true
	}
	for i := 0; i < fw; i++ {
		var t float64
		if fw == 1 {
			t = 0.5
		} else {
			t = float64(i) / float64(width-1)
		}
		r, g, bl := progressRampRGB(t)
		writeProgressCell(b, r, g, bl, progressFullGlyph)
	}
	for i := fw; i < width; i++ {
		writeProgressCell(b, 0x60, 0x60, 0x60, progressEmptyGlyph)
	}
	return true
}

// writeProgressCell writes one foreground-coloured bar glyph followed by a
// reset, matching termenv.String(glyph).Foreground(RGB(hex)).String().
func writeProgressCell(b *strings.Builder, r, g, bl uint8, glyph string) {
	b.WriteString("\x1b[38;2;")
	writeUint8(b, r)
	b.WriteByte(';')
	writeUint8(b, g)
	b.WriteByte(';')
	writeUint8(b, bl)
	b.WriteByte('m')
	b.WriteString(glyph)
	b.WriteString("\x1b[0m")
}

// progressFullGlyph and progressEmptyGlyph are the bubbles/progress defaults
// for the filled and empty bar cells.
const (
	progressFullGlyph  = "█"
	progressEmptyGlyph = "░"
)

// progressRampRGB interpolates the progress-bar gradient stops
// (#89B4FA → #CBA6F7) in L*u*v* space at t in [0,1], matching
// colorful.BlendLuv used by bubbles/progress.  Channels are rounded the same
// way colorful.Color.Hex does (uint8(v*255+0.5)) before termenv reads them
// back as uint8(f*255).
func progressRampRGB(t float64) (r, g, bl uint8) {
	c := progressRampA.BlendLuv(progressRampB, t)
	r = hexRoundU8(c.R)
	g = hexRoundU8(c.G)
	bl = hexRoundU8(c.B)
	return r, g, bl
}

func hexRoundU8(v float64) uint8 {
	b := uint8(v*255.0 + 0.5)
	// termenv's RGBColor.Sequence reads the hex back as (b/255)*255; the
	// reciprocal-multiply step truncates some channels by one, exactly as
	// writeHexColor reproduces for lipgloss colours.
	f := float64(b) * (1.0 / 255.0)
	return uint8(f * 255.0)
}

// progressRampA / progressRampB are the parsed gradient endpoints of the
// active palette; rebuildThemeDerived refreshes them.
var progressRampA, progressRampB colorful.Color

// newProgressBarModel builds the bubbles progress model with the active
// palette's blue → mauve gradient.
func newProgressBarModel() progress.Model {
	return progress.New(
		progress.WithGradient(blue, mauve),
		progress.WithoutPercentage(),
	)
}

// writePlaybackProgressBar writes the progress bar for a playback percentage
// into b.  The configured progress.Model uses the default gradient ramp in
// TrueColor, so the fast writer emits the same bytes directly; other profiles
// and any model whose output differs fall back to ViewAs.
func (a *App) writePlaybackProgressBar(b *strings.Builder, width int, pct float64) {
	if width <= 0 {
		return
	}
	if profile := lipgloss.ColorProfile().Name(); profile != "TrueColor" && profile != "Ascii" {
		b.WriteString(a.progressBar.ViewAs(pct))
		return
	}
	if a.progressFast == 0 {
		a.progressFast = -1
		m := a.progressBar
		m.Width = 4
		var probe strings.Builder
		if writeProgressBar(&probe, 4, 0.5) && probe.String() == m.ViewAs(0.5) {
			a.progressFast = 1
		}
	}
	if a.progressFast == 1 {
		writeProgressBar(b, width, pct)
		return
	}
	m := a.progressBar
	m.Width = width
	b.WriteString(m.ViewAs(pct))
}

// progressBarLine returns the progress bar of outer width as a string.
func (a *App) progressBarLine(width int, pct float64) string {
	if width <= 0 {
		return ""
	}
	var sb strings.Builder
	if a.progressFast == 1 {
		sb.Grow(width*24 + 24)
	}
	a.writePlaybackProgressBar(&sb, width, pct)
	return sb.String()
}

// writeCenteredProgressBar writes the playback progress bar of width barW
// centred inside outerW columns, matching
// writeCenterLines(sb, progressBarLine(barW, pct), outerW, "", false)
// byte-for-byte without an intermediate bar string in the common case.
func (a *App) writeCenteredProgressBar(sb *strings.Builder, barW, outerW int, pct float64) {
	if barW <= 0 || outerW <= 0 || barW > outerW {
		writeCenterLines(sb, a.progressBarLine(barW, pct), outerW, "", false)
		return
	}
	profile := lipgloss.ColorProfile().Name()
	if profile == "Ascii" || (profile == "TrueColor" && a.progressFast == 1) {
		left := (outerW - barW) / 2
		right := outerW - barW - left
		writeSpaces(sb, left)
		a.writePlaybackProgressBar(sb, barW, pct)
		writeSpaces(sb, right)
		return
	}
	var tmp strings.Builder
	tmp.Grow(barW*24 + 24)
	a.writePlaybackProgressBar(&tmp, barW, pct)
	bar := tmp.String()
	left := (outerW - strWidth(bar)) / 2
	if left < 0 {
		left = 0
	}
	right := outerW - strWidth(bar) - left
	if right < 0 {
		right = 0
	}
	writeSpaces(sb, left)
	sb.WriteString(bar)
	writeSpaces(sb, right)
}

// seekBarRel is the position of the playback progress bar inside the inner
// content area of the player panel being built.  Builders write panel-relative
// geometry; the panel wrapper commits it to terminal coordinates once the
// panel origin is known.
type seekBarRel struct {
	valid  bool
	relRow int // inner-content row (0-based) of the progress bar
	total  int // total inner-content rows of the panel before vertical centring
	barW   int // width of the bar in columns
	outerW int // inner content width the bar is centred in
	innerH int // inner content height used for vertical centring
}

// resetSeekBar clears the pending progress-bar hit geometry at the start of a
// panel build.
func (a *App) resetSeekBar() { a.seekBarRel = seekBarRel{} }

// setSeekBar records where the progress bar of the panel being built sits,
// relative to the panel inner content.
func (a *App) setSeekBar(relRow, total, barW, outerW, innerH int) {
	if barW <= 0 || outerW <= 0 || barW > outerW || total <= 0 || relRow < 0 || relRow >= total {
		a.seekBarRel = seekBarRel{}
		return
	}
	a.seekBarRel = seekBarRel{valid: true, relRow: relRow, total: total, barW: barW, outerW: outerW, innerH: innerH}
}

// commitSeekBar converts the pending panel-relative progress-bar geometry to
// terminal coordinates given the panel's outer origin (panelLeft, panelTop)
// and publishes it as the frame's click-to-seek rectangle.  No-op when no
// valid geometry is pending or the terminal size is unknown.
func (a *App) commitSeekBar(panelLeft, panelTop int) {
	rel := a.seekBarRel
	if !rel.valid || a.W <= 0 || a.H <= 0 {
		return
	}
	// Vertical centring: the content block (total rows) is centred inside
	// innerH rows when shorter, matching centerBlock's top = gap - (gap+1)/2.
	topOffset := 0
	if gap := rel.innerH - rel.total; gap > 0 {
		topOffset = gap - (gap+1)/2
	}
	row := panelTop + 1 + topOffset + rel.relRow
	// Horizontal centring of the bar inside outerW columns, matching
	// writeCenteredProgressBar (left = (outerW - barW) / 2).
	leftPad := (rel.outerW - rel.barW) / 2
	x0 := panelLeft + 1 + leftPad
	x1 := x0 + rel.barW - 1
	if row < 0 || row >= a.H || x0 < 0 || x1 >= a.W || x1 < x0 {
		return
	}
	a.frameSeek = seekBarHit{valid: true, x0: x0, x1: x1, y: row}
}

// controlBarSpan is one clickable control icon of the player control bar,
// recorded in columns relative to the start of the rendered control row.
type controlBarSpan struct {
	action ActionID
	x0, x1 int // inclusive relative display columns
}

// controlBarRel is the position of the player control bar inside the inner
// content area of the player panel being built.  Builders write
// panel-relative geometry; the panel wrapper commits it to terminal
// coordinates once the panel origin is known.  It mirrors seekBarRel and
// uses the same vertical centring.
type controlBarRel struct {
	valid    bool
	relRow   int // inner-content row (0-based) of the control bar
	total    int // total inner-content rows of the panel before vertical centring
	outerW   int // inner content width the control row is centred in
	rowW     int // display width of the rendered control row
	extraPad int // extra left offset beyond (outerW-rowW)/2 (join width diff)
	spans    [6]controlBarSpan
	nSpans   int
	innerH   int // inner content height used for vertical centring
}

// playerControlHit is one clickable player control icon in terminal cell
// coordinates for the most recent frame.
type playerControlHit struct {
	action ActionID
	x0, x1 int // inclusive terminal columns
	y      int // terminal row
}

// resetControlBar clears the pending control-bar hit geometry at the start of
// a panel build.
func (a *App) resetControlBar() { a.controlBarRel = controlBarRel{} }

// controlBarSpans returns the clickable icon spans for the current control
// bar parts.  Only icons that are actually rendered are included: the heart
// span is present only when the heart fragment is non-empty.
func controlBarSpans(parts []string) ([6]controlBarSpan, int) {
	var spans [6]controlBarSpan
	// (fragment index, action) in control-bar order.
	type item struct {
		idx    int
		action ActionID
	}
	items := []item{
		{0, actionPrev},
		{2, actionPause},
		{4, actionNext},
		{6, actionMode},
		{8, actionMute},
		{12, actionLike},
	}
	col := 0
	n := 0
	for i, p := range parts {
		w := strWidth(p)
		for _, it := range items {
			if it.idx != i || w <= 0 {
				continue
			}
			// A styled fragment carries SGR sequences around the icon; its
			// display width is the icon width.
			spans[n] = controlBarSpan{action: it.action, x0: col, x1: col + w - 1}
			n++
		}
		col += w
	}
	return spans, n
}

// setControlBar records where the control bar of the panel being built sits
// and the clickable spans of its icons, relative to the panel inner content.
func (a *App) setControlBar(relRow, total, outerW, rowW, extraPad, innerH int, parts []string) {
	if outerW <= 0 || total <= 0 || relRow < 0 || relRow >= total {
		a.controlBarRel = controlBarRel{}
		return
	}
	spans, n := controlBarSpans(parts)
	if n == 0 || rowW <= 0 || rowW > outerW {
		// The row wraps when wider than the panel; no reliable single-row geometry.
		a.controlBarRel = controlBarRel{}
		return
	}
	a.controlBarRel = controlBarRel{
		valid:    true,
		relRow:   relRow,
		total:    total,
		outerW:   outerW,
		rowW:     rowW,
		extraPad: extraPad,
		spans:    spans,
		nSpans:   n,
		innerH:   innerH,
	}
}

// commitControlBar converts the pending panel-relative control-bar geometry
// to terminal coordinates given the panel's outer origin (panelLeft, panelTop)
// and appends the icon rectangles to frameControls.  No-op when no valid
// geometry is pending, the terminal size is unknown, or the panel is
// horizontally clipped out of the terminal.
func (a *App) commitControlBar(panelLeft, panelTop int) {
	rel := a.controlBarRel
	if !rel.valid || a.W <= 0 || a.H <= 0 {
		return
	}
	topOffset := 0
	if gap := rel.innerH - rel.total; gap > 0 {
		topOffset = gap - (gap+1)/2
	}
	row := panelTop + 1 + topOffset + rel.relRow
	if row < 0 || row >= a.H {
		return
	}
	leftPad := (rel.outerW - rel.rowW) / 2
	if leftPad < 0 {
		leftPad = 0
	}
	leftPad += rel.extraPad
	for i := 0; i < rel.nSpans; i++ {
		sp := rel.spans[i]
		x0 := panelLeft + 1 + leftPad + sp.x0
		x1 := panelLeft + 1 + leftPad + sp.x1
		if x0 < 0 {
			x0 = 0
		}
		if x1 >= a.W {
			x1 = a.W - 1
		}
		if x1 < x0 {
			continue
		}
		a.frameControls = append(a.frameControls, playerControlHit{action: sp.action, x0: x0, x1: x1, y: row})
	}
}
