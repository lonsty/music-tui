# Tasks

- [x] `internal/store`：新增 `DeleteTracksByID` 与测试（删除曲目行与孤儿引用，保留其它曲目）。
- [x] `internal/tui`：注册 `duplicates.remove_duplicates`（`X`）与双语文案；实现确认态与 `cmdRemoveDuplicateTracks`，Update 消息处理删除后刷新曲库/队列/重复报告并保持光标有效。
- [x] 新增 TUI 测试：确认流程、按显示组删除、队列剔除、过滤/排序/仅收藏、无副本提示、取消与超时、帮助与 README、golden 快照更新。
- [x] 更新 README 重复曲目说明与 CHANGELOG；全套门禁 + `openspec validate`，归档。
