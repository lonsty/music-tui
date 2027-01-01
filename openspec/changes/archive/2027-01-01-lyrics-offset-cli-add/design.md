# Design

- cli_args: `lyricsOffsetAdd := fs.Int64("lyrics-offset-add", 0, "with --lyrics-offset[-search|-playlist]: adjust the saved offset by this many milliseconds instead of setting --offset-ms")`; track `lyricsOffsetAddSet := flagProvided(fs, "lyrics-offset-add")`.
  Validation: `lyricsOffsetAddSet` requires one of lyricsOffsetSet / lyricsOffsetSearchSet / lyricsOffsetPlaylistSet; conflict with offsetMsSet.
  cliArgs fields `lyricsOffsetAdd int64`, `lyricsOffsetAddSet bool`.
- Implement in `runLyricsOffset`, `applyLyricsOffset`, `runLyricsOffsetSearch`, `runLyricsOffsetPlaylist` by passing delta mode: new helper `lyricsOffsetForTrack(st, id string, cur, baseOffsetMs int64, addMode bool) int64`:
  if addMode: read existing setting (default 0), add delta, clamp ±30000; else baseOffsetMs clamped.
  Update signatures: add `adjust int64` argument? Tests call these functions with old signature (`runLyricsOffset(st, path, offsetMs, dryRun, out, err)`). Keep existing functions and add `...Adjust` variants or an options struct. Simpler: change signature to include `add bool, deltaMs int64` would break tests; instead add package-level `lyricsOffsetAddMs int64; lyricsOffsetAddMode bool` set in main from cli fields (like sortDesc pattern), and functions use it. Hmm global pattern exists in cli (sortDesc). Use that for minimal churn: `lyricsOffsetAdjustMs int64; lyricsOffsetAdjust bool`.
