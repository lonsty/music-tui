# Design

- `internal/tui/recent_plays_setting.go`: presets 5,10,15,20; atomic
  `activeRecentPlaysLimit`; `ActiveRecentPlaysLimit() int` default 5;
  `setRecentPlaysLimit(n)`; `recentPlaysLimitLabel(n)` ("%d");
  `cycleRecentPlaysLimit(now)`; `parseRecentPlaysLimit(s string) int`
  (invalid/<=0 → default 5; clamp to [store.MinRecentPlaysLimit,
  store.MaxRecentPlaysLimit]).
- `render_overlays.go`: row after Volume step; `model.go` settingsField/
  row; `keys_settings.go` case persists store.KeyRecentPlaysLimit;
  `new_app.go`: applyGlobalPrefsMap parses KeyRecentPlaysLimit and add to
  loadSettingMap keys; `recent.go` cmdLoadTrackStats uses
  ActiveRecentPlaysLimit() instead of a.st.RecentPlaysLimit().
