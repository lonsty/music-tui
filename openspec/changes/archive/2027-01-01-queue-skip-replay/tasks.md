# Tasks

- [x] `store.KeyQueueSkipped`; `SessionState.QueueSkipped`; TUI `skipped` map persisted on save, restored on load; encode/parse helpers
- [x] `queue.skip` (`h`) / `queue.unskip` (`H`) bindings and handlers; skipped rows dimmed + `⊘`; auto-advance / failure chain / random / weighted skip flagged entries, fall back when all skipped
- [x] `playback.restart` (`z`) action seeks to start and resumes with status message in list views and fullscreen
- [x] `--queue-json` includes `skipped` for present entries; README / CHANGELOG / i18n
- [x] Tests for store/session persistence, TUI queue skip/unskip/advance/fallback/undo/render, restart, CLI JSON; gates, archive and validate
