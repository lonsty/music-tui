# Tasks

## 1. 设置键与恢复

- [x] `internal/store/settings_keys.go` 新增五个 `*_favorites_only` 键常量。
- [x] `internal/tui/new_app.go`：`restoredPrefs` 字段、`loadSettingMap` 键列表、
      `restorePreferencesMap` 解析、`NewApp` 注入各浮层状态。

## 2. 写入与关闭语义

- [x] `queue.go` 新增 `setQueueFavoritesOnly` 并替换所有 `qFavoritesOnly = false`
      级联清理与 toggle/clear 路径写入设置；`clearQueueFilter` 写回 `0`。
- [x] `recent.go`、`top_played.go`、`duplicates.go`、`listening_stats.go` 的 toggle
      与 clear 路径写入设置；清空历史 / 清空统计重置时写回 `0`。
- [x] `keys.go` `closeOverlay()` 保留五个仅收藏标志，更新 `state.go` 字段注释。

## 3. 测试

- [x] 新增 `internal/tui/persist_overlay_favorites_test.go`：五个浮层各自
      toggle 写 `1`、再 toggle 写 `0`、`restorePreferences` 恢复、非法值回退、
      关闭浮层保持并重开重建过滤、`Esc` 清除写 `0`、队列级联清理写 `0`、清空
      历史 / 清空统计写 `0`、互不影响。
- [x] 更新 `overlay_favorites_filter_test.go` 与
      `queue_overlay_favorites_filter_test.go` 中断言「关闭后重置/不持久化」的
      用例为持久化语义。
- [x] 验证：`go test ./internal/tui ./internal/store -count=1`。

## 4. 文档与门禁

- [x] `README.md` 五个浮层特性行更新持久化说明；`CHANGELOG.md` 添加条目。
- [x] 全套门禁（gofmt / build / vet / test / race / golangci-lint）→
      `openspec archive persist-overlay-favorites-filters -y` →
      `openspec validate --all --strict`。
