# Design

## 现状

- `controlBarParts` 生成 13 段控制栏片段（上一曲、间距、播放/暂停、间距、下一曲、4 空格、模式、2 空格、音量、空格、百分比、可选 4 空格与心形）。
- 迷你播放器、迷你歌词面板与全屏播放器都以同一方式居中写出控制栏：`writeControlParts` 直接路径（TrueColor/Ascii，`left=(w-textW)/2`）与 `buildControls` 的 `centerLines` 回退路径。进度条命中走 `seekBarRel` → `commitSeekBar` 的面板相对几何模式。
- 面板原点：迷你/迷你歌词为 `(trackListOuterW(), topPad+tabBarH)`，全屏为 `(0, topPad)`；面板内容垂直居中偏移与 `commitSeekBar` 相同。

## 方案

1. **控制栏跨度表**：在 `controlBarParts` 旁新增控制图标跨度表（片段索引 → 动作）：0 上一曲、2 播放/暂停、4 下一曲、6 播放模式、8 音量、12 收藏；由 `buildControls` 与 `controlBarParts` 调用方共用。以 `strWidth` 逐段累加得到每个图标相对控制栏起点的列区间。
2. **面板相对记录**：新增 `controlBarRel`（有效标志、相对行、内容总行数、内容宽、左右居中额外偏移、各动作相对列区间、内高）。三个 builder 在写完控制栏行时调用 `setControlBar(...)`，与 `setSeekBar` 平行。
3. **绝对坐标提交**：`commitControlBar(panelLeft, panelTop)` 用与 `commitSeekBar` 相同的垂直居中公式与水平 `left` 偏移换算为终端矩形，写入 `frameControls []playerControlHit`；每帧入口清空。
4. **点击分发**：`handleLeftClick` 在进度条检查之前匹配控制栏命中，映射为动作后复用 `globalAction`（上一曲/下一曲/暂停/模式/静音/收藏均在那里处理）；未命中时继续既有路径。浮层打开时播放器面板被遮挡，`frameControls` 不会记录（面板不渲染）。
5. **测试**：三个播放器分别验证点击播放/暂停、上一曲、下一曲、模式、音量、收藏命中执行对应动作；图标间空白与面板外点击忽略；Ascii 终端与窄面板下矩形不越界。

## 取舍

- 不把控制栏改为独立可聚焦控件，保持“聚焦列表 + 鼠标点选”的既有交互模型。
- 图标矩形不含两侧居中偏移与面板边框，避免空白区域误触；心形仅在图标可用（非 Plain）时记录。
- 回退渲染路径（量化色/换行）同样记录命中，因为居中公式由 `centerLines` 的 `left=(target-lw)/2` 推导一致。
