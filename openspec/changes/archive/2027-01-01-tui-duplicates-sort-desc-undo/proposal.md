# Undo for duplicates-overlay sort and reverse

## Why

The recently-played (`5`) and most-played (`6`) overlays record a 5-second
undo snapshot whenever `o` (sort cycle) or `O` (reverse) changes their display
order, so `u` restores the previous order without touching data. The
duplicate-report overlay (`7`) has the same `o`/`O` sort cycle and `O`
reverse but no undo: pressing `o` or `O` loses the previous arrangement, and
`u` is unbound there. Bring it to parity with the other two overlay sorts.

## What Changes

- Add action `duplicates.undo_sort` bound to `u` in the duplicate-report
  overlay scope. After `o` (`duplicates.sort`) or `O` (`duplicates.sort_desc`)
  in the duplicate overlay, pressing `u` within 5 seconds restores the
  previous display order and cursor; the sort field and direction restore to
  the defaults (identity / ascending) and those defaults are persisted to the
  `duplicates_sort` / `duplicates_sort_desc` settings, matching how the
  recent/top-played sort undo behaves.
- The snapshot is invalidated by any later sort/reverse or when the display
  order no longer matches the post-sort order (validation on applied
  display group indices), and expires after 5 seconds with the localized
  expired status message. Without a snapshot `u` shows the expired/none
  status without changing state. `L`/`Enter`/`x` etc. keep working; reopening
  the overlay drops the snapshot.
- Spec delta in playback-history (modify 重复曲目报告浮层排序 and 历史与重复浮层
  倒序排序), README key table via `go generate` (help golden refreshed),
  CHANGELOG and tests.
