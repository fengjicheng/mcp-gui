# alv-grid-operations Specification

## Purpose
保证 ALV GridView 和 Table 读取动作保留调用方的行列参数，并依据运行时控件子类型选择正确的读取实现，避免静态父类型导致错误分派。
## Requirements
### Requirement: Grid cell reads preserve row and column
`grid_view` 的单元格读取 SHALL 将调用方提供的 `row_index` 与 `column` 原样传递给 worker 和 SAP GUI API，并在响应中回显这两个字段。

#### Scenario: Read a specific GridView cell
- **WHEN** 请求 action 为 `get_cell` 且包含 `row_index` 与 `column`
- **THEN** 系统 SHALL 读取指定单元格，而不是调用无参数的 current-cell 查询

### Requirement: Table reads resolve runtime subtype
当元素静态类型为 `GuiShell` 时，`table_read` SHALL 读取其运行时 `SubType`，并将 GridView、TableControl 与其他类型分派到对应实现；无法识别时 SHALL 返回明确诊断。

#### Scenario: GuiShell advertises GridView subtype
- **WHEN** shell 的 `SubType` 为 `GridView`
- **THEN** 系统 SHALL 使用 GridView 的行列读取语义，而不是把对象当作通用 shell 或 TableControl

#### Scenario: Subtype is unavailable
- **WHEN** `SubType` 读取失败或值不支持
- **THEN** 系统 SHALL 返回包含静态类型、子类型读取阶段和 element id 的错误，不得静默读取错误对象

