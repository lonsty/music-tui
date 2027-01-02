# Design

- 帮助浮层与设置浮层的搜索输入关闭后（Enter 保留查询），作用域内的 `Esc`
  分别关闭帮助浮层或返回设置浏览态（并不清除查询），清除查询的路径是再次按 `/`
  进入搜索态后 `Esc`，或打开搜索态按 `Esc`。因此无匹配空态写「清除筛选 Esc」
  会误导。改为 `search_edit_hint`（Edit search / 编辑搜索词）+ `/` 芯片，指向
  真正可执行的 `/` 动作（`actionHelpSearch` / `actionSettingsSearch`，已在注册表
  有短键 `/`）。
- 不改键位语义：帮助/设置搜索态本身 Enter/Esc 行为保持不变（规格已有 Scenario
  名称「无匹配空态」等保持不变，只增补行文案说明与 Scenario）。
- 其他浮层无结果空态在浏览态下 `Esc`/`library.clear_filter` 确实清除过滤，
  保持不变。
