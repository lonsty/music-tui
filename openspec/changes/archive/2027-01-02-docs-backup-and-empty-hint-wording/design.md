# Design

- 文档：`README.md`「数据存储」新增备份与恢复段，全部命令都能从既有命令行表找到
  对应条目；这里只给 2–3 行流程，避免与命令行表重复细节。
- 文案：`no_tracks_hint` 只改值不改键，既有引用点（`render_tracklist_shared.go`
  默认空态、`render_tab_groups.go`、`new_app.go`/`update.go` 状态栏提示）自动
  生效；`TestTranslationValuesHaveNoKeyNames` 禁止文案里出现按键名（`Ctrl+R` 等
  物理键在文案中），因此文案写成「没有曲目 — 按下方提示重新加载曲库或打开设置」
  不在值中写键名？——检查正则 `(?i)press [a-z0-9+\[\]/]{1,12}|按 [a-z0-9+\[\]/]{1,12}`
  只匹配 `press xx` / `按 xx`；`按 Ctrl+R` 会命中「按 Ctrl」吗？`按 ` 后接字母/
  数字/+ 最多 12 字符：`Ctrl+R` 命中。因此文案避免「按 Ctrl+R」，改为
  EN `"No tracks yet — reload the library or open Settings"` / ZH `"没有曲目 — 重新加载曲库或打开设置"`（首版过长在窄面板被裁剪，已缩短），键位由 chip 提供。
- 规格：MODIFIED 保留原 Scenario 名称；需求正文只把旧描述「或直接提示去设置重载」
  的表述与空库说明同步（不改语义）。
