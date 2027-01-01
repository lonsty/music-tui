# Tasks

- [x] 1.1 keymap 新增 `library.shuffle_play` 绑定 `S`（`scopeLocalTracks`）；i18n 中英文 `action_shuffle_play_library`
- [x] 1.2 共享 track-list 引擎实现 `shufflePlayVisible(ctx)`：收集可见曲目、可注入随机源洗牌、重写显示顺序并从首项播放；空列表 no-op
- [x] 2.1 测试：过滤后随机播放（确定性随机源）、下钻/仅收藏筛选、空列表 no-op、随机序列失效、键位解析与 README 生成块、不改变播放模式
- [x] 2.2 README 功能行、`go generate ./...`、golden 更新；全量门禁（gofmt/build/vet/test/race/golangci-lint）
- [x] 3.1 归档规格（library-browsing / keybinding-system）；CHANGELOG；`openspec validate --all --strict`
