# Tasks

## 1. 解析、存储与读取

- [x] `library.Track` 新增 `ReplayGainDB` / `ReplayAlbumGainDB`；`parseTrack` 解析 Vorbis Comment 与 ID3v2 TXXX 的 ReplayGain 标签
- [x] 迁移 v12 增加两列；`upsertTrackSQL` 与全部曲目查询读取并扫描

## 2. 播放增益

- [x] `audio.Player.SetReplayGain`（±15 dB 截断，叠加入 `effects.Volume`，`playAt` / `CrossfadeToSource` 生效）
- [x] TUI 全局 `replayGainMode` 设置（启动恢复、会话保存、设置面板字段、状态栏提示），播放与切歌时按曲目应用增益

## 3. CLI、文档与门禁

- [x] `--track-info` / `--track-info-json` 输出 ReplayGain；README 与 CHANGELOG；规格更新
- [x] 测试（标签解析、存储迁移、播放器增益、设置循环持久化与播放应用、track-info 文本/JSON）
- [x] gofmt / go generate / build / vet / test / race / golangci-lint，归档并校验
