# ReplayGain track and album loudness normalisation

## Why

成熟播放器（foobar2000、MusicBee、mpd/cantata、VLC）普遍支持 ReplayGain：读取曲目标签中的增益值，在播放时按轨或按专辑统一响度，避免不同唱片集之间音量忽大忽小。当前播放器只有手动音量旋钮与 Lo-Fi 效果，库内曲目响度差异只能靠手调；标签库 `dhowden/tag` 的 `Raw()` 已能直接取得 Vorbis Comment（FLAC/OGG）与 ID3v2 TXXX（MP3）中的 `REPLAYGAIN_*` 字段，无需新增依赖即可接入。

## What Changes

- 曲目模型新增两个浮点字段：曲目增益 `replay_gain`（dB）与专辑增益 `replay_album_gain`（dB）；扫描时从 FLAC/OGG Vorbis Comment 与 MP3 ID3v2 TXXX 的 `REPLAYGAIN_TRACK_GAIN` / `REPLAYGAIN_ALBUM_GAIN` 解析（大小写不敏感、`+3.2 dB` / `-6.5dB` 均可，非法值视为 0），持久化到 `tracks` 表（迁移 v12）；增量重扫更新这两个列（标签值随文件变化），未打标签的曲目为 0。
- 新增设置 `replay_gain_mode`（`off` 默认 / `track` / `album`），设置面板在「在线歌词」之后新增「ReplayGain」字段，确认动作在 Off / Track / Album 之间循环并立即持久化。播放与 8-bit 淡入淡出切换时，播放器把增益 dB 叠加到当前音量输出（`effectiveVolumeDB = volumeDB(volume) + gain`）；音量旋钮、静音与前端的百分比显示语义不变，声明的增益在 `±15 dB` 内截断；`off` 或曲目无增益时播放增益为 0（`album` 模式仅使用专辑增益，无专辑增益时为 0）。
- `--track-info` 输出 `Replay gain: <track> dB / <album> dB` 行（无标签不显示），`--track-info-json` 增加 `replay_gain_db` 与 `replay_album_gain_db`。
- README、CHANGELOG 与相关规格更新。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `library-ingestion`：曲目新增 ReplayGain 标签读取与持久化。
- `playback-control`：播放输出应用 ReplayGain 增益。
- `settings-session`：新增 ReplayGain 模式设置。
- `cli-launcher`：曲目信息新增 ReplayGain 字段。

## Impact

`internal/library`（Track 字段与标签解析）、`internal/store`（迁移 v12、upsert/读取）、`internal/audio`（播放输出增益）、`internal/tui`（设置字段与播放器增益传递）、`cmd/music-tui`（track-info 文本与 JSON）、README/CHANGELOG。

## Non-Goals

- 不做响度测量（不写标签，只读取已有 ReplayGain 标签）。
- 不处理 ReplayGain 峰值防削波（peak 字段）与 EBU R128 相关字段。
- 不新增 TUI 快捷按键（仅通过设置面板切换模式）。
