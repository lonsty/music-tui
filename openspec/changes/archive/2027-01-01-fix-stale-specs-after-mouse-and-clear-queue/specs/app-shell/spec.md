## RENAMED Requirements
- FROM: `### Requirement: 不捕获鼠标`
- TO: `### Requirement: 鼠标滚轮捕获与原生文本选择`

## MODIFIED Requirements

### Requirement: 鼠标滚轮捕获与原生文本选择

应用 SHALL 启用终端鼠标上报以支持滚轮滚动（详见 `keybinding-system` 的鼠标
滚轮需求）；除滚轮外的鼠标按键与移动事件 MUST 被忽略且不改变任何状态。
用户仍可通过终端自身的 Shift+拖选 等原生方式选择文本。系统 MUST 按上述规则
执行。

#### Scenario: 选择文本

- **WHEN** 用户按住 Shift 在界面中拖选文本
- **THEN** 终端执行原生文本选择，而不是把事件交给应用

#### Scenario: 滚轮事件生效

- **WHEN** 用户在曲目列表或浮层中滚动鼠标滚轮
- **THEN** 当前作用域内光标或滚动位置按滚轮方向移动

#### Scenario: 忽略其他鼠标事件

- **WHEN** 收到左键按下或鼠标移动事件
- **THEN** 应用忽略该事件，光标、滚动与选中状态保持不变
