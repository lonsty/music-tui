## ADDED Requirements

### Requirement: 曲风视图键位

键位注册表 SHALL 把 ActionID `library.view_genres` 绑定到物理键 `0`，作用于本地曲目列表、分组视图与下钻曲目列表（scope 与 `library.view_tracks` 相同），描述文案中英文均需存在；现有 `library.view_tracks` / `library.view_albums` / `library.view_artists` 绑定 `1` / `2` / `3` 保持不变。

#### Scenario: 按 0 进入曲风视图

- **WHEN** 用户在本地曲库曲目列表按 `0`
- **THEN** 解析为 `library.view_genres` 且浏览层级切到 Genres 视图

#### Scenario: 分组视图按 0

- **WHEN** 用户在 Albums 分组视图按 `0`
- **THEN** 浏览层级切到 Genres 视图且分组光标回到首项

#### Scenario: 搜索中按 0 被拒绝

- **WHEN** 本地搜索查询非空时用户按 `0`
- **THEN** 浏览层级不变并提示先清除搜索
