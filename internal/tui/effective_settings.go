package tui

import "time"

// Effective playback-setting values parsed from persisted strings with the
// same clamping and fallback rules as the startup restore.  They exist so
// read-only surfaces (such as the CLI session summary) can report what the
// TUI would apply without mutating the process-wide state.

// EffectivePlaybackSpeed parses a persisted playback_speed value.
func EffectivePlaybackSpeed(raw string) float64 { return parsePlaybackSpeed(raw) }

// EffectiveSeekStep parses a persisted seek_step value in whole seconds.
func EffectiveSeekStep(raw string) time.Duration { return parseSeekStep(raw) }

// EffectiveVolumeStep parses a persisted volume_step value.
func EffectiveVolumeStep(raw string) float64 { return parseVolumeStep(raw) }

// EffectiveRecentPlaysLimit parses a persisted recent_plays_limit value.
func EffectiveRecentPlaysLimit(raw string) int { return parseRecentPlaysLimit(raw) }

// EffectiveLyricsOffsetStep parses a persisted lyrics_offset_step value.
func EffectiveLyricsOffsetStep(raw string) time.Duration { return parseLyricsOffsetStep(raw) }
