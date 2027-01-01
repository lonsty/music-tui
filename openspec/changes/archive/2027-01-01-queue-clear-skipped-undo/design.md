# Design

- `internal/tui/queue.go`: `qHideSkipped bool` on `App`; `queueViewLen`,
  `queueIndexOf` consult a derived visible-index slice when `qHideSkipped`
  is on — implemented by keeping `qFiltered` as the single source of visible
  indices: `applyQueueFilter` and `refreshQueueFilter` always build
  `qFiltered` when either `qQuery != ""` or `qHideSkipped` and include the
  hide-skipped predicate.  Toggle recomputes the filter; when nothing is
  hidden the status reports `No skipped entries to hide`.
- `queue.reverse`: after reversing, snapshot taken before; set `a.skipped =
  nil` and persist; status `Reversed N queued tracks` unchanged; undo
  restores cloned skipped via existing snapshot.
- Keymap `actionQueueToggleHideSkipped` `queue.toggle_hide_skipped` bound to
  `M` in `scopeOverlayQueue`; i18n hint/action/status keys.
