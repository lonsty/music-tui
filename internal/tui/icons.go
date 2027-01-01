package tui

import "sync/atomic"

// Package-level icon system.
//
// All Nerd Font glyphs, emoji, and plain-text fallbacks are defined here.
// Call the icon accessor functions (iconPlay, iconPause, …) from render code
// instead of embedding raw glyph literals — this makes it trivial to switch
// icon styles at runtime and keeps the font dependency explicit.
//
// Icon set selection
// ──────────────────
//   iconSetNerdFont (default) — Nerd Font private-use glyphs (U+E000–U+F8FF).
//     Requires a Nerd Font patched terminal font.
//   iconSetEmoji — Strictly single-column Unicode symbols (no wide emoji).
//     Works in any terminal without special fonts.
//   iconSetPlain — ASCII/empty fallbacks.
//     Maximum compatibility; some decorative icons become empty strings.
//
// Width contract
// ──────────────
// All Nerd Font glyphs used here render as exactly 1 terminal cell.
// All emoji alternatives are chosen to be 1 terminal cell wide.
// Plain alternatives are 0–2 ASCII characters; callers that hard-code
// icon width as 1 must switch to strWidth(iconXxx()) when Plain is active.

// iconSet controls which icon style is used for rendering.
type iconSet int

const (
	// iconSetNerdFont uses Nerd Font private-use glyphs.  Requires a patched
	// terminal font; glyphs are exactly 1 terminal cell wide.
	iconSetNerdFont iconSet = iota
	// iconSetEmoji uses strictly single-column Unicode symbols that work
	// without any special font installation.
	iconSetEmoji
	// iconSetPlain uses ASCII characters or empty strings for maximum
	// compatibility.  Decorative icons (library, lyrics, …) become "".
	iconSetPlain
	iconSetCount // sentinel — must be last
)

// activeIconSet is the process-wide icon style.  It is read by View and
// written by Update, so it is stored atomically.
var activeIconSet atomic.Int32

func init() { activeIconSet.Store(int32(iconSetNerdFont)) }

// setIconSet changes the active icon set.  Safe to call at any time; the
// change takes effect on the next render tick.
func setIconSet(s iconSet) { activeIconSet.Store(int32(s)) }

// ActiveIconSet returns the currently active icon set.
func ActiveIconSet() iconSet { return iconSet(activeIconSet.Load()) }

// icon selects between three alternatives based on the active icon set.
// nf is the Nerd Font glyph, emoji is the single-column Unicode symbol, and
// plain is the ASCII fallback (may be empty).
func icon(nf, emoji, plain string) string {
	switch ActiveIconSet() {
	case iconSetEmoji:
		return emoji
	case iconSetPlain:
		return plain
	default: // iconSetNerdFont
		return nf
	}
}

// ── Playback controls ─────────────────────────────────────────────────────────

// iconPlay returns the play glyph.
func iconPlay() string { return icon("󰐊", "▶", ">") }

// iconPause returns the pause glyph.
func iconPause() string { return icon("󰏤", "⏸", "=") }

// iconNext returns the skip-forward (next track) glyph.
func iconNext() string { return icon("󰒭", "⏭", ">>") }

// iconPrev returns the skip-backward (previous track) glyph.
func iconPrev() string { return icon("󰒮", "⏮", "<<") }

// ── Volume ────────────────────────────────────────────────────────────────────

// iconVolumeOn returns the audible-volume glyph.
func iconVolumeOn() string { return icon("󰕾", "♪", "V") }

// iconVolumeMute returns the muted-volume glyph.
func iconVolumeMute() string { return icon("󰖁", "✕", "M") }

// ── Play modes ────────────────────────────────────────────────────────────────

// iconPlayMode returns the glyph for the given playMode value.
func iconPlayMode(m playMode) string {
	switch m {
	case playModeSequential:
		return icon("󰒿", "→", "-")
	case playModeLoop:
		return icon("󰑖", "↺", "o")
	case playModeSingle:
		return icon("󰑘", "1", "1")
	case playModeRandom:
		return icon("󰒝", "⇄", "~")
	case playModeWeighted:
		return icon("󰈊", "⚖", "w")
	}
	return "?"
}

// ── Navigation / content ──────────────────────────────────────────────────────

// iconLibrary returns the local music library glyph.
func iconLibrary() string { return icon("󰋌", "♫", "") }

// iconAlbum returns the album group glyph.
func iconAlbum() string { return icon("󰀥", "💿", "") }

// iconArtist returns the artist group glyph.
func iconArtist() string { return icon("󰠃", "🎤", "") }

// iconGenre returns the genre group glyph (tag).
func iconGenre() string { return icon("󰓹", "🏷", "#") }

// iconQueue returns the play-queue glyph.
func iconQueue() string { return icon("󰐕", "🎶", "") }

// iconHistory returns the recently-played history glyph.
func iconHistory() string { return icon("󰋚", "🕘", "R") }

// iconSearch returns the search prompt glyph.
func iconSearch() string { return icon("󰍉", "⌕", "/") }

// iconLyrics returns the lyrics / music-box glyph.
func iconLyrics() string { return icon("󰝚", "♩", "") }

// iconPlaying returns the "currently playing" indicator glyph shown in the
// track list next to the active row.
func iconPlaying() string { return icon("󰎆", "▶", ">") }

// iconSpinner returns the loading / spinner glyph.
func iconSpinner() string { return icon("󰔟", "⟳", "~") }

// ── Status / feedback ─────────────────────────────────────────────────────────

// iconHelp returns the help-circle glyph used as the help overlay title icon.
func iconHelp() string { return icon("󰋼", "?", "?") }

// iconInfo returns the information-circle glyph used as the info overlay title
// icon.
func iconInfo() string { return icon("󰋽", "i", "i") }

// iconPlaylist returns the playlist / queue glyph for the Playlists tab.
func iconPlaylist() string { return icon("󰲸", "♫", "") }

// iconHeartFilled returns the filled heart glyph (track is in Favorites).
// NF: nf-fa-heart  Emoji: ❤  Plain: <3
func iconHeartFilled() string { return icon("", "❤", "L") }

// iconHeartEmpty returns the outline heart glyph (track is NOT in Favorites).
// NF: nf-fa-heart-o  Emoji: ♡  Plain: "" (invisible — only filled heart is shown)
func iconHeartEmpty() string { return icon("", "♡", "U") }

// iconBreadcrumb returns the breadcrumb separator glyph.
// NF: »  Emoji: ▸  Plain: >
func iconBreadcrumb() string { return icon("»", "▸", ">") }

// iconCursor returns the cursor-indicator glyph shown on the selected row.
// NF: ▶  Emoji: ▸  Plain: >
func iconCursor() string { return icon("\u25b6", "\u25b8", ">") }

// iconBrowseCursor returns the marker shown to the left of the lyric line
// under the browse cursor in the fullscreen lyrics panel.
// NF: nf-fa-play (U+F144)  Emoji: ▶  Plain: >
func iconBrowseCursor() string { return icon("\uf144", "\u25b6", ">") }

// iconCheck returns the "already in playlist" marker shown in the add-tracks
// panel.
// NF/E: ✓  Plain: +
func iconCheck() string { return icon("\u2713", "\u2713", "+") }

// iconCoverPlaceholder returns the glyph shown inside the cover-art
// placeholder box when a track has no embedded cover.
// NF: nf-md-music (U+F0384)  Emoji: ♪  Plain: #
func iconCoverPlaceholder() string { return icon("\U000f0384", "\u266a", "#") }

// iconWithSpace returns the icon followed by a single space when the icon is
// non-empty, or an empty string when the icon is empty (Plain mode).
// Use this instead of icon() + " " to avoid orphaned spaces in Plain mode.
func iconWithSpace(ic string) string {
	if ic == "" {
		return ""
	}
	return ic + " "
}

// breadcrumbSep returns the breadcrumb separator with surrounding spaces,
// or " > " in Plain mode.
func breadcrumbSep() string {
	sep := iconBreadcrumb()
	if sep == "" {
		return " > "
	}
	return " " + sep + " "
}
