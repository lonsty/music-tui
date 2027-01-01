# Design

- `resolveSession`: add `QueueSkipped int` counting `queue_skipped` JSON IDs
  that are still in `queue_ids` (reuse parseQueueIDs); `Theme string` from
  `store.KeyTheme` defaulting to `store.ValThemeMocha`; `IconSet string` from
  `store.KeyIconSet` defaulting to `store.ValIconSet...` (check store const).
- `runSessionInfo`: print `Queue skipped: %d`, `Theme: %s`, `Icon set: %s`.
- `sessionJSON`: fields `QueueSkipped int json:"queue_skipped"`, `Theme
  string json:"theme"`, `IconSet string json:"icon_set"`.
