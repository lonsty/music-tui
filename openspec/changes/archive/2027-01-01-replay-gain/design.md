# Design: replay-gain

## 解析与存储

`library.Track` 增加 `ReplayGainDB` 与 `ReplayAlbumGainDB`（float64，dB）。扫描在 `parseTrack` 读取 `tag.Metadata.Raw()`：

- Vorbis Comment（FLAC / OGG）：`Raw()` 的关键字已小写（`replaygain_track_gain`、`replaygain_album_gain`）。
- ID3v2（MP3）：`Raw()` 帧键为 `TXXX`、`TXXX_0` 等，值为 `*tag.Comm`，`Description` 大小写不敏感匹配 `REPLAYGAIN_TRACK_GAIN` / `REPLAYGAIN_ALBUM_GAIN`，取 `Text`。

`parseReplayGainDB(s)` 取出带符号的十进制数（允许前后空格、`dB`/`DB` 后缀，`+3.20 dB`、`-6.5dB`、`0` 均可），截断到 ±100 dB，空或非法返回 0。存储为 `REAL NOT NULL DEFAULT 0`（迁移 v12：`replay_gain`、`replay_album_gain`）。`upsertTrackSQL` 在冲突更新中同时写入两列（标签变化即生效），`allTracksQuery` / `GetPlaylistTracks` / `RecentTrackEntries` / `TopPlayedTracks` 读取并扫描。旧库升级默认 0。

## 播放增益

`audio.Player` 增加 `SetReplayGain(dB float64)`（截断 ±15 dB）：保存 `replayGainDB`，对当前活跃的 `effects.Volume` 重新计算 `vol.Volume = volumeDB(volume) + gain`（播放中切换模式立即生效），新流在 `playAt` 与 `CrossfadeToSource` 初始化时同样叠加。`SetVolume` 改用同一公式；`volume == 0` 保持 `Silent`。

TUI 新增全局偏好 `replayGainMode`（`off`/`track`/`album`）与 `ActiveReplayGainMode()` / `setReplayGainMode()`（进程级原子变量，与主题/图标集一致，启动由 `applyGlobalPrefsMap` 恢复）。播放命令在调用 `PlaySource` / `PlaySourceAt` 之前按当前曲目的 `ReplayGainDB` 与 `ReplayAlbumGainDB` 调用 `player.SetReplayGain`；8-bit 淡入淡出切换沿用原曲目增益。设置面板新增 `settingsFieldReplayGain` 字段（`settingsRowReplayGain`，位于在线歌词之后），确认动作循环三档并持久化 `replay_gain_mode`，状态栏显示 `ReplayGain: <mode>`；切换后立即应用到正在播放曲目。

## CLI

`--track-info` 在 `Audio` 之后按非零显示 `Replay gain: <track> dB / <album> dB`（仅一个有值时省略另一侧），`--track-info-json` 增加 `replay_gain_db` / `replay_album_gain_db`。
