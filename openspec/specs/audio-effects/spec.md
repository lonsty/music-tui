# audio-effects Specification

## Purpose

定义实时音频效果：通过外部 p2chip 工具生成 8-bit 芯片音乐并在原曲与转换版本间淡入淡出切换，以及 Lo-Fi 虚拟采样率降档效果。

## Requirements

### Requirement: 8-bit 模式切换

触发 `playback.chip` SHALL 在当前曲目未处于 8-bit 模式时启动转换：调用外部 `p2chip` 工具将当前曲目转换为芯片音乐版本，转换完成后以固定 1.2 秒淡出原曲、淡入转换版本，并从相同播放位置继续；当前曲目已处于 8-bit 模式时 SHALL 淡入淡出切回原曲。

#### Scenario: 切到 8-bit

- **WHEN** 当前曲目正在播放且未处于 8-bit 模式，用户触发 `playback.chip`
- **THEN** 状态栏显示转换中
- **AND** 转换完成后以淡入淡出切到 8-bit 版本
- **AND** 切换后播放位置与原曲一致

#### Scenario: 切回原曲

- **WHEN** 当前曲目处于 8-bit 模式，用户再次触发 `playback.chip`
- **THEN** 淡入淡出切回原曲
- **AND** 退出 8-bit 模式

#### Scenario: 转换中忽略重复触发

- **WHEN** 转换或淡入淡出进行中，用户再次触发 `playback.chip`
- **THEN** 不启动新的转换也不改变当前播放

#### Scenario: 静音状态下切换 8-bit

- **WHEN** 用户将音量调为 0 后触发 `playback.chip` 或切回原曲并完成淡入淡出
- **THEN** 切换后的音频流保持静音，不得以可听音量播放

### Requirement: 8-bit 转换缓存

已转换的 8-bit 文件 SHALL 缓存在临时目录；同一曲目在同一 p2chip 参数下再次触发 `playback.chip` SHALL 直接使用缓存结果而无需重新调用 `p2chip`；不同 p2chip 参数 SHALL 使用不同的缓存文件，不得互相覆盖。

#### Scenario: 命中缓存

- **WHEN** 同一曲目已完成过一次 8-bit 转换并再次触发 `playback.chip`
- **THEN** 不启动新的 `p2chip` 进程
- **AND** 直接开始淡入淡出切换

#### Scenario: 参数变化使用新缓存

- **WHEN** 用户修改 p2chip 选项后再次触发同一曲目的 `playback.chip`
- **THEN** 使用新参数重新转换
- **AND** 输出文件与旧参数产物不同，不覆盖旧文件

#### Scenario: 临时文件清理

- **WHEN** 应用退出
- **THEN** 临时转换目录被删除

### Requirement: 8-bit 转换失败处理

`p2chip` 缺失、超时、返回非零退出码或应用退出取消转换时，系统 SHALL 结束转换状态、终止后台 `p2chip` 进程并清理本次可能残留的半成品输出文件，在状态栏显示本地化错误，且 SHALL NOT 改变当前播放状态（应用退出时无需显示状态栏错误）。

#### Scenario: p2chip 不存在

- **WHEN** 系统未安装 `p2chip` 且用户触发 `playback.chip`
- **THEN** 状态栏显示转换失败错误
- **AND** 原曲继续播放

#### Scenario: 转换超时

- **WHEN** `p2chip` 进程超时
- **THEN** 转换被终止并显示错误
- **AND** 可再次触发转换

#### Scenario: 退出取消在途转换

- **WHEN** 8-bit 转换进行中应用退出
- **THEN** 后台 `p2chip` 进程被取消
- **AND** 本次转换的目标输出文件不残留

#### Scenario: 淡入淡出切换失败

- **WHEN** 8-bit 转换完成或命中缓存后开始淡入淡出切换，但目标文件无法打开
- **THEN** 当前原曲继续播放且播放状态不变
- **AND** 状态栏显示本地化错误，忙碌状态被释放以便再次触发

### Requirement: 8-bit 参数透传

设置中的 p2chip 选项 SHALL 作为附加命令行参数传给 `p2chip`；未设置选项时 SHALL 使用默认 soundfont `nes` 与输出格式 `mp3`。

#### Scenario: 使用自定义选项

- **WHEN** 用户设置 `--sf2 gameboy` 并触发 `playback.chip`
- **THEN** `p2chip` 收到该附加参数
- **AND** 不额外追加默认 `--sf2 nes`

#### Scenario: 使用默认选项

- **WHEN** 选项为空
- **THEN** `p2chip` 以 `--format mp3 --sf2 nes` 运行

### Requirement: 切歌时延续 8-bit 模式

处于 8-bit 模式时切换曲目，新曲目 SHALL 自动触发 8-bit 转换。

#### Scenario: 下一首自动转换

- **WHEN** 当前曲目处于 8-bit 模式且播放切换到下一首
- **THEN** 新曲目自动开始 8-bit 转换

#### Scenario: 忽略旧曲目的在途转换结果

- **WHEN** 8-bit 转换或淡入淡出进行中用户切换曲目，随后旧曲目的转换/淡入淡出完成消息到达
- **THEN** 旧结果被忽略，不改变新曲目的 8-bit 状态与缓存路径
- **AND** 旧曲目的失败消息不覆盖状态栏

### Requirement: Lo-Fi 档位

触发 `playback.lofi_down` SHALL 降低一档虚拟采样率（效果更重），触发 `playback.lofi_up` SHALL 提高一档；SHALL 提供 7 档（含关闭），范围限制在 0 到 6 档；档位 SHALL 持久化并在状态栏显示当前档位标记。每次档位切换后 SHALL 在状态栏显示当前档位标签的瞬态提示（2 秒自动清除，使用本地化文案）。

#### Scenario: 降低档位

- **WHEN** 当前为第 1 档时触发 `playback.lofi_down`
- **THEN** 切换到第 2 档且状态栏显示对应样率标记

#### Scenario: 边界

- **WHEN** 当前为最高档时继续触发 `playback.lofi_down`
- **THEN** 档位保持不变

#### Scenario: 关闭效果

- **WHEN** 当前为第 1 档时触发 `playback.lofi_up`
- **THEN** 回到关闭档且状态栏不再显示 Lo-Fi 标记

#### Scenario: 档位持久化

- **WHEN** 用户设置 Lo-Fi 档位后重启应用
- **THEN** 恢复为上次选择的档位

#### Scenario: 切换档位显示状态栏提示

- **WHEN** 用户触发 `playback.lofi_down` 或 `playback.lofi_up` 切换档位
- **THEN** 状态栏显示当前档位标签的本地化瞬态提示

### Requirement: 三段均衡器预设

播放输出链在 Lo-Fi 处理器与音量控制之间加入三段均衡器（低频搁架 200 Hz、
中频峰值 1 kHz、高频搁架 4 kHz），各段增益截断到 ±6 dB，全 0 时透明直通；
普通播放与芯片模式淡入淡出两条链路都应用当前预设。设置面板在续播记忆之后
提供 `EQ` 字段循环 平坦 / 低音增强 / 高音增强 / 人声 / 摇滚，立即持久化到
`eq_preset`，启动恢复（缺失或非法值回退平坦），退出保存，切换时立即作用于
当前播放与后续切歌。系统 MUST 按上述规则执行。

#### Scenario: 切换均衡器预设立即生效
- **WHEN** 播放中在设置面板对 EQ 字段按 Enter 切到「低音增强」
- **THEN** 写入 `eq_preset`，播放器低频增益提升，状态栏显示预设名

#### Scenario: 平坦预设透明直通
- **WHEN** 均衡器预设为平坦
- **THEN** 三段增益均为 0，输出样本与未启用均衡器一致

#### Scenario: 启动恢复与回退
- **WHEN** 启动时 `eq_preset` 为 `rock`
- **THEN** 均衡器恢复摇滚预设；缺失或非法值回退为平坦
