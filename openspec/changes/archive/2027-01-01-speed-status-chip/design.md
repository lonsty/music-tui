# Design

- `internal/tui/speed.go`: `speedChipText() string` returning " 1.5x " (one
  decimal, trailing `.0` dropped? keep one decimal: `1.5x`; for 2.0 show
  `2.0x`? use `speedChipLabel(v)` formatting `%.1fx` trimmed: 1.5 -> "1.5x",
  2.0 -> "2.0x"; prefix/suffix spaces handled by renderer like sleep chip).
  Empty when ActiveSpeed() == 1.
- `render_statusbar.go`: add speedText/speedW alongside sleep in the TrueColor
  path; include in fixedW, append chip after sleep; drop order offset → sleep
  → speed when width is tight. Quantized path: add speedChip and to
  fixedChipsW.
