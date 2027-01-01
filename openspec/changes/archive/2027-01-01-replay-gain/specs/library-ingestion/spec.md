## ADDED Requirements

### Requirement: 曲目 ReplayGain 标签读取与持久化

扫描曲目 SHALL 读取标签中的 ReplayGain 增益并持久化：Vorbis Comment（FLAC / OGG）的 `REPLAYGAIN_TRACK_GAIN`、`REPLAYGAIN_ALBUM_GAIN` 与 ID3v2（MP3）TXXX 帧的同名字段（描述大小写不敏感）；值按带符号十进制数解析并允许 `dB` 后缀（如 `+3.20 dB`、`-6.5dB`），截断到 ±100 dB，缺失或非法值为 0。库中新增列 `replay_gain`、`replay_album_gain`（默认 0），全部曲目、歌单曲目、最近播放与最常播放查询 SHALL 返回这两个值；增量重扫 SHALL 用文件当前标签值更新它们；旧库升级保留已有记录且新列默认为 0。

#### Scenario: 读取 Vorbis Comment 增益

- **WHEN** FLAC 或 OGG 文件的 Vorbis Comment 含 `REPLAYGAIN_TRACK_GAIN=-6.5 dB` 与 `REPLAYGAIN_ALBUM_GAIN=+2.1 dB` 时被解析
- **THEN** 曲目的曲目增益为 -6.5、专辑增益为 2.1

#### Scenario: 读取 ID3v2 TXXX 增益

- **WHEN** MP3 文件的 ID3v2 TXXX 帧含描述 `REPLAYGAIN_TRACK_GAIN`、值 `+1.25 dB` 时被解析
- **THEN** 曲目的曲目增益为 1.25

#### Scenario: 缺失或非法值为零

- **WHEN** 曲目没有 ReplayGain 标签或标签值为 `abc`
- **THEN** 两个增益均为 0

#### Scenario: 重扫更新已变更标签

- **WHEN** 曲目文件的 ReplayGain 标签变化后触发增量重扫
- **THEN** 数据库中的曲目与专辑增益更新为新值
