# Track-info overlay shows ReplayGain row and saved resume position

## Why

The track-info overlay (`i`) shows rating and play statistics but not the
two new per-track bits of state: parsed ReplayGain offsets and the saved
resume position. Users debugging loudness or wondering where playback will
resume have to drop to the CLI.

## What Changes

- The track-info overlay adds after the Audio row:
  - a `ReplayGain` row when the track has a non-zero track or album gain,
    formatted `-6.5 dB / -5 dB` (same text helper style as `--track-info`,
    omitting a zero side);
  - a `Resume at` row when a saved resume position exists for the track,
    showing `mm:ss` (or `h:mm:ss`) position.
  Both rows are omitted when absent, keeping existing overlay layout tests
  passing for untagged, unresumed tracks.
- `--track-info` gains a `Resume at: <position>` line after `Recent plays`
  when a saved resume position exists (omitted otherwise); `--track-info-json`
  adds `resume_position_ms` (0 when none).
- README track-info overlay and CLI rows, CHANGELOG, specs and tests updated.
