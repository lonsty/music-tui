# Fix stale specs and architecture notes after mouse and queue changes

## Why

Three earlier changes left the written contracts out of sync with the code:

- Mouse wheel support (`e327c54`) enabled terminal mouse reporting, but
  `app-shell` still carries the old requirement "不捕获鼠标" (application SHALL
  NOT capture mouse events), and `ARCHITECTURE.md` still lists "不提供鼠标交互"
  as a non-goal.
- `--clear-queue` now also clears `queue_skipped`, but the `cli-launcher`
  spec has no requirement for `--clear-queue` nor for the new
  `--clear-queue-skipped` mode.
- The `keybinding-system` mouse-wheel requirement has a duplicated "SHALL"
  wording and omits the scroll scope list.

## What Changes

- `app-shell`: replace "不捕获鼠标" with a requirement that mouse reporting is
  enabled and that other buttons/motion are ignored; terminal native selection
  is kept via Shift+drag.
- `keybinding-system`: clean up the mouse-wheel requirement wording and list
  the covered scopes.
- `cli-launcher`: add requirements for `--clear-queue` (also clears
  `queue_skipped`) and `--clear-queue-skipped`.
- `ARCHITECTURE.md`: update the non-goal line to match mouse wheel support.
