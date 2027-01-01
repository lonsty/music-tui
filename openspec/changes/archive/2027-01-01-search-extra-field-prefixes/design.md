# Design: search-extra-field-prefixes

## 决策

- **前缀选择**：`p:`（path）与 `n:`（track number）均为单字母，与既有 `s/t/a/f/g/y` 不冲突，也不与用户常见的裸查询冲突（未知前缀按字面处理，`p:foo` 以前不命中任何字段，新增后语义自然扩展）。
- **`p:` 匹配语义**：对 `SanitizeDisplayText(t.Path)` 做 `ContainsFoldPre` 子串匹配，与其它文本字段一致，不解析目录层级、不做 glob。空路径的曲目仅匹配空词干。
- **`n:` 匹配语义**：词干去空白后，若为纯数字（例如 `3`），对 `trackNum(t.TrackNumber)` 的十进制字符串做相等或子串匹配；否则对原始 `TrackNumber` 做大小写不敏感子串匹配以支持 `3/12` 形式。实现复用 `trackNum` 解析，无需新字段。
- **归一化**：不改路径分隔符；`p:` 与既有路径过滤面（歌词偏移列表）行为一致。

## 备选方案

- 用 `al:` 表示专辑艺术家 —— 与 `a:` 太近且用户已有 `s:` 双重命中，收益低；放弃。
- 支持 `d:` 时长范围 —— 需要范围解析器，改动面更大，留待后续。

## 文档职责

用户可见搜索语法说明在 `README.md` 与 `--help` 的搜索描述（i18n 占位符）；行为契约在 `openspec/specs/library-browsing/spec.md`。
