package tui

import (
	"sync/atomic"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

// theme identifies one of the four Catppuccin flavors used as UI palettes.
type theme int

const (
	themeMocha theme = iota
	themeMacchiato
	themeFrappe
	themeLatte
	themeCount // sentinel — must be last
)

// themePalette holds one hex colour per Catppuccin colour slot.
type themePalette struct {
	crust, mantle, base                                       string
	surface0, surface1, surface2                              string
	overlay0, overlay1, overlay2                              string
	subtext0, subtext1, text                                  string
	lavender, blue, sapphire, sky, teal, green, yellow, peach string
	maroon, red, mauve, pink, flamingo, rosewater             string
}

var themePalettes = [themeCount]themePalette{
	themeMocha: {
		crust: "#11111B", mantle: "#181825", base: "#1E1E2E",
		surface0: "#313244", surface1: "#45475A", surface2: "#585B70",
		overlay0: "#6C7086", overlay1: "#7F849C", overlay2: "#9399B2",
		subtext0: "#A6ADC8", subtext1: "#BAC2DE", text: "#CDD6F4",
		lavender: "#B4BEFE", blue: "#89B4FA", sapphire: "#74C7EC", sky: "#89DCEB",
		teal: "#94E2D5", green: "#A6E3A1", yellow: "#F9E2AF", peach: "#FAB387",
		maroon: "#EBA0AC", red: "#F38BA8", mauve: "#CBA6F7", pink: "#F5C2E7",
		flamingo: "#F2CDCD", rosewater: "#F5E0DC",
	},
	themeMacchiato: {
		crust: "#181926", mantle: "#1E2030", base: "#24273A",
		surface0: "#363A4F", surface1: "#494D64", surface2: "#5B6078",
		overlay0: "#6E738D", overlay1: "#8087A2", overlay2: "#939AB7",
		subtext0: "#A5ADCB", subtext1: "#B8C0E0", text: "#CAD3F5",
		lavender: "#B7BDF8", blue: "#8AADF4", sapphire: "#7DC4E4", sky: "#91D7E3",
		teal: "#8BD5CA", green: "#A6DA95", yellow: "#EED49F", peach: "#F5A97F",
		maroon: "#EE99A0", red: "#ED8796", mauve: "#C6A0F6", pink: "#F5BDE6",
		flamingo: "#F0C6C6", rosewater: "#F4DBD6",
	},
	themeFrappe: {
		crust: "#292C3C", mantle: "#303446", base: "#303446",
		surface0: "#414559", surface1: "#51576D", surface2: "#626880",
		overlay0: "#737994", overlay1: "#838BA7", overlay2: "#949CBB",
		subtext0: "#A5ADCE", subtext1: "#B5BFE2", text: "#C6D0F5",
		lavender: "#BABBF1", blue: "#8CAAEE", sapphire: "#85C1DC", sky: "#99D1DB",
		teal: "#81C8BE", green: "#A6D189", yellow: "#E5C890", peach: "#EF9F76",
		maroon: "#EA999C", red: "#E78284", mauve: "#CA9EE6", pink: "#F4B8E4",
		flamingo: "#EEBEBE", rosewater: "#F2D5CF",
	},
	themeLatte: {
		crust: "#DCE0E8", mantle: "#E6E9EF", base: "#EFF1F5",
		surface0: "#CCD0DA", surface1: "#BCC0CC", surface2: "#ACB0BE",
		overlay0: "#9CA0B0", overlay1: "#8C8FA1", overlay2: "#7C7F93",
		subtext0: "#6C6F85", subtext1: "#5C5F77", text: "#4C4F69",
		lavender: "#7287FD", blue: "#1E66F5", sapphire: "#209FB5", sky: "#04A5E5",
		teal: "#179299", green: "#40A02B", yellow: "#DF8E1D", peach: "#FE640B",
		maroon: "#E64553", red: "#D20F39", mauve: "#8839EF", pink: "#EA76CB",
		flamingo: "#DD7878", rosewater: "#DC8A78",
	},
}

// activeTheme is the process-wide UI colour theme, stored atomically like
// the icon set.
var activeTheme atomic.Int32

// themeKey returns the settings-DB string for a theme value.
func themeKey(t theme) string {
	switch t {
	case themeMacchiato:
		return "macchiato"
	case themeFrappe:
		return "frappe"
	case themeLatte:
		return "latte"
	default:
		return "mocha"
	}
}

// parseTheme converts a DB string back to a theme value.  Unknown or empty
// strings map to themeMocha.
func parseTheme(s string) theme {
	switch s {
	case "macchiato":
		return themeMacchiato
	case "frappe":
		return themeFrappe
	case "latte":
		return themeLatte
	default:
		return themeMocha
	}
}

// themeDisplayLabel returns a short localised label for the given theme, used
// in the Settings overlay value column.
func themeDisplayLabel(t theme) string {
	switch t {
	case themeMacchiato:
		return T("theme_macchiato")
	case themeFrappe:
		return T("theme_frappe")
	case themeLatte:
		return T("theme_latte")
	default:
		return T("theme_mocha")
	}
}

// ActiveTheme returns the currently active UI colour theme.
func ActiveTheme() theme { return theme(activeTheme.Load()) }

// setTheme switches the active palette, refreshes every palette-derived style
// and gradient and invalidates the profile-keyed render caches (profileID
// includes the theme).
func setTheme(t theme) {
	if t < 0 || t >= themeCount {
		t = themeMocha
	}
	activeTheme.Store(int32(t))
	applyThemePalette(themePalettes[t])
	rebuildThemeDerived()
}

// applyThemePalette copies p into the package-level colour-slot variables so
// every renderer picks up the new colours.
func applyThemePalette(p themePalette) {
	// Only the colour slots referenced by render code are kept as variables;
	// the full palette stays in themePalettes for reference and future use.
	surface0, surface1 = p.surface0, p.surface1
	overlay0, overlay1, overlay2 = p.overlay0, p.overlay1, p.overlay2
	subtext0, subtext1, text = p.subtext0, p.subtext1, p.text
	lavender, blue, yellow = p.lavender, p.blue, p.yellow
	mauve, pink = p.mauve, p.pink
}

// rebuildThemeDerived refreshes styles, gradients and progress ramp colours
// that capture palette values.
func rebuildThemeDerived() {
	stylePanelBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(surface1))
	styleTrackRowDefault = lipgloss.NewStyle().
		Foreground(lipgloss.Color(subtext0))
	styleTrackRowSelected = lipgloss.NewStyle().
		Background(lipgloss.Color(surface0)).
		Foreground(lipgloss.Color(text)).
		Bold(true)
	styleCoverBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(blue)).
		Foreground(lipgloss.Color(blue)).
		Align(lipgloss.Center, lipgloss.Center)
	styleOverlayBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(mauve)).
		Padding(1, 2)
	overlayBorderGlyph = lipgloss.NewStyle().Foreground(lipgloss.Color(mauve))
	stylePanelBorderGlyph = lipgloss.NewStyle().Foreground(lipgloss.Color(surface1))

	gradientColors = []string{blue, mauve, pink}
	gradientStops = []rgbStop{parseHexStop(blue), parseHexStop(mauve), parseHexStop(pink)}
	lyricRuleStopsLeft = [4]rgbStop{parseHexStop(overlay0), parseHexStop(overlay1), parseHexStop(overlay2), parseHexStop(subtext0)}
	lyricRuleStopsRight = [4]rgbStop{parseHexStop(subtext0), parseHexStop(overlay2), parseHexStop(overlay1), parseHexStop(overlay0)}
	progressRampA, _ = colorful.Hex(blue)
	progressRampB, _ = colorful.Hex(mauve)
}

func init() { setTheme(themeMocha) }
