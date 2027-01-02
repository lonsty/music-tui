# Design

## 现状

- `renderStatusBar`（TrueColor/Ascii 直接路径）与 `renderStatusBarQuantized`（其余色深）按固定顺序写出前缀徽章：状态、Lo-Fi、芯片、队列、歌词偏移、睡眠、倍速，随后是可选的瞬态消息 chip，最后是 SHORT 提示（T1）芯片。各徽章在窄终端会按既有规则依次丢弃偏移 → 睡眠 → 倍速，再丢弃非固定提示。
- 状态栏始终是屏幕最后一行（`y = a.H-1`）。全屏播放器（`renderFullscreen`）与普通视图（`renderUnclippedWidthSafe`）都调用 `renderStatusBar` 作为最后一行。
- 命中几何沿用 `frameFooterHits` 的帧内矩形列表模式。

## 方案

1. **帧命中列表**：在 `App` 新增 `frameStatusHits []footerChipHit`（复用同结构体），每帧 `renderUnclippedWidthSafe` 入口清空；`render()` 在拼接完整帧后知道状态栏位于最后一行（`a.H-1`），`renderFullscreen` 同理把状态行拼在末尾。为不依赖调用方，状态栏渲染器在写出每个徽章时把当前列偏移与相对宽度记录到 `statusChipRel` 待处理切片，并在状态栏函数末尾立即换算成绝对坐标写入 `frameStatusHits`，行号用 `a.H-1`（`a.H>0` 时）。
2. **宽度与输出字节不变**：直接路径与量化路径都在写出前缀时同步累加列宽（写入前记录 `relX`，写入后 `relX += 已写列宽`）；只在最后追加 `frameStatusHits`，不改动输出字符串。被窄终端丢弃的徽章不记录。
3. **动作映射**：状态 → `actionPause`；Lo-Fi → `actionLofiDown`（与 `r` 相同的下一档预设动作）；芯片 → `actionChip`；队列 → `actionQueueOpen`；偏移 → `actionResetLyricsOffset`；睡眠 → `actionSleepCancel`；倍速 → `actionSpeedReset`。点击分发复用 `handleFooterChipClick` 的 globalAction 路径（新增通用的 `dispatchChipAction` 供页脚与控制栏/状态栏共用）。
4. **优先级**：`handleLeftClick` 依次检查进度条 → 标签栏/歌词（普通视图）→ 控制栏 → 浮层页脚芯片 → **状态栏徽章** → 数据行。
5. **测试**：普通视图与全屏视图点击队列徽章打开队列、睡眠徽章取消定时、倍速徽章重置、Lo-Fi 徽章切换下一档预设、歌词偏移徽章归零、播放状态徽章切换暂停；徽章间空白、消息 chip、窄终端被丢弃徽章点击忽略；Ascii 与量化色路径命中一致。

## 取舍

- 不为 SHORT 提示芯片记录命中（其标签多为列表动作，点击意义与按钮不同），只做徽章。
- 状态栏固定在最后一行，不依赖 render 拼接结果的行数重算；高度不足的帧由既有 `clipToTerminalHeight` 截断，此时 `a.H-1` 之外/之内的命中不会越界（点击坐标只在终端范围内产生）。
