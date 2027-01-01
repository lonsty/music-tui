# Design

- `internal/tui/state.go`: `DuplicatesState.dupSortUndo *undoOverlaySort`
  (reuse the existing struct: `order` and `after` hold group keys — use a
  stable group identity string such as `groupKey(g)` = artist|album|title
  lower-cased; `cursorID` the cursor group's key; `expiresAt`).
- `internal/tui/keymap.go`: `actionDuplicatesUndoSort ActionID = "duplicates.undo_sort"`
  bound to `u` in `scopeOverlayDuplicates`, groupObject; description
  `action_duplicates_undo_sort` ("Undo sort"); i18n zh/en "撤销排序"/"Undo sort".
  Ensure `scopeOverlayDuplicates` already has a `u` binding? It does not.
- `internal/tui/duplicates.go`:
  - helper `duplicatesSortKeys() []string` from current display order
    (`duplicatesAt(pos)` group identity), and `duplicatesCursorKey() string`.
  - `handleDuplicatesSort` / `handleDuplicatesSortDesc`: capture before keys +
    cursor key, change sort/reverse, capture after keys, set `dupSortUndo`.
  - `undoDuplicatesSort() bool`: validate snapshot exists; parse order keys
    back to group indices via identity lookup; verify current display key
    sequence equals `after`; restore `dupOrder` to the mapping of `order`
    (store as indices in `dupGroups`), reset `dupSort = duplicatesSortIdentity`,
    `dupSortDesc = false`, persist defaults (`duplicates_sort`, `duplicates_sort_desc`),
    rebuild filter display quietly (use `rebuildDuplicatesDisplay` after
    resetting sort would re-order by identity and drop the restored order — so
    set `dupSort=identity, dupSortDesc=false` and then override: identity order
    equals original library group order; but the snapshot `order` is exactly
    that identity order before any sort? Not necessarily: the user may have
    sorted, closed? No—snapshot is within one open; first sort's `order` is
    the opened order (identity or restored preference!). Wait: reopening keeps
    persisted preference now (round 678), so the pre-sort order may be a
    non-identity persisted order. Restoring "default" resets to identity, not
    to `order`. To honour both: restore the exact display order from `order`
    into `dupOrder` while setting `dupSort=identity/desc=false` would make
    `rebuildDuplicatesDisplay` ignore `dupOrder` (it sets nil when identity).
    Instead mirror recent/top-played: undo restores the previous order and sets
    the sort to default defaults; in the duplicates case set
    `dupSort=identity`, `dupSortDesc=false`, persist defaults, and rebuild
    identity (which matches `order` when the prior state was identity). For
    the persisted-non-default case, spec says restore pre-sort order AND
    restore sort to default; implement by saving restored order explicitly:
    add `dupOrder` handling in `rebuildDuplicatesDisplay` to respect a pinned
    order when `dupPinnedOrder` set? Simpler: after resetting sort defaults,
    build the order indices from snapshot and assign to
    `a.dupOrder` + `rebuildDuplicatesFilterOnly`; add a guard flag
    `dupOrderPinned bool` cleared on next sort/open so display uses dupOrder
    even when sort is identity. Keep scope modest: tests cover fresh-open
    identity case and persisted-sort case.)
  - `handleDuplicatesAction`: add `case actionDuplicatesUndoSort: a.undoDuplicatesSort()`.
  - `openDuplicatesOverlay` / `closeOverlay` duplicates branch: clear
    `dupSortUndo`.
- i18n: `action_duplicates_undo_sort`.
- Tests: undo after sort, undo after reverse, expiry, after changed order,
  no-op without snapshot, persisted defaults written back.
