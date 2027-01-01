# Selectable equalizer presets

## Why

The player has volume and ReplayGain gain but no tone shaping. A small set of
named equalizer presets (bass/treble/vocal/rock) gives users a quick tonal
option without a full parametric EQ UI.

## What Changes

- New `audio.Player.SetEQ(lowDB, midDB, highDB float64)` that clamps each band
  to ±6 dB and applies them as biquad shelf/peaking filters (low shelf at
  200 Hz, peaking at 1 kHz, high shelf at 4 kHz) inside the effects chain of
  both normal playback (`playAt`) and chip-mode crossfades
  (`CrossfadeToSource`); zero gains are a transparent pass-through.
- New TUI global setting `eq_preset` cycling Flat (default), Bass boost
  (+4/0/-1 dB), Treble boost (0/0/+4 dB), Vocal (-1/+3/+1 dB) and Rock
  (+3/-1/+2 dB); exposed as an `EQ` field in the settings overlay after
  Resume memory, persisted immediately, restored at startup (unknown values
  fall back to Flat), saved on exit, and re-applied to the player when the
  playing track changes or the preset changes (`EQ: <name>` status message).
- README feature/settings rows, CHANGELOG, audio-effects and settings-session
  specs and tests updated.
