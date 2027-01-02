# Design

## 现状

- `renderFooterChips(s Scope)` 根据 `footerHints(s)` 生成 `"  "` 前缀的芯片串，各浮层把它放进 `titleRows`（搜索输入提示）或 `hintRows`（底部提示），再交给 `renderScrollableOverlayLazy` 测量宽度、居中盒子并输出。
- 命中测试目前只记录数据行矩形 `frameHit`、歌词矩形 `frameLyrics`、进度条矩形 `frameSeek` 与标签栏 `frameTabHits`；页脚行点击无命中区域而被忽略。
- `renderScrollableOverlayLazy` 的直接路径已知盒子的终端原点（`top`、`left`）与每行在 `all` 中的索引，数据行矩形即由同一几何公式算出。

## 方案

1. **相对跨度记录**：`renderFooterChips` 在拼接的同时计算每个芯片从 `❮` 起点到标签末尾（不含尾部两空格间距）的显示列跨度，把 `{rawText, chips[{action,x0,x1}]}` 追加到 `App.footerChipRel` 待处理列表；每帧入口 `renderUnclippedWidthSafe` 清空该列表与 `App.frameFooterHits`。
2. **绝对坐标换算**：`renderScrollableOverlayLazy` 在直接居中路径里，对 `titleRows` 与 `hintRows` 的每个原始行文本匹配待处理页脚（原始相等或按 `innerW` 裁剪后相等），按 `y = top + 2 + rowIndex`、`x = left + 3 + span` 换算为终端矩形写入 `frameFooterHits`；跨度超过可见宽度时裁剪或丢弃被裁掉的芯片。lipgloss 回退路径不记录命中（与命中区域原有处理一致）。
3. **点击分发**：`handleLeftClick` 在进度条与标签栏检查之后、数据行命中之前匹配 `frameFooterHits`；命中后先归一化仅显示芯片（帮助/信息关闭 → 关闭浮层；滚动 → 向下滚一行），其余与键盘一致地先走 `globalAction` 再走 `dispatchAction`。动作参数使用一个合成的 `tea.KeyMsg`（不依赖物理键字符串），确保同一动作在任意浮层状态下复用既有状态机。
4. **测试兼容**：既有「点击页脚不改变光标」测试改为点击分隔线与芯片外空白区域；新增测试覆盖队列、最近播放、设置、帮助、搜索输入页脚的芯片点击。

## 取舍

- 不把页脚芯片改成注册表的新键位类型，也不改变 `footerSlots` 内容，避免帮助/README 生成表与 golden 快照变化。
- 点击只触发现有动作，不做二次确认；与键盘按键语义完全一致。
- 主视图状态栏 T1 提示保持不可点击，范围限定在浮层页脚（与当前鼠标契约的浮层交互一致）。
