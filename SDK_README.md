# SAP GUI SDK for Go

基于 SAP GUI 脚本 API 8.00 的 Go 语言 SDK，提供类型安全的 SAP GUI 自动化接口。

## 功能特性

- 完整的 SAP GUI 对象模型封装
- 类型安全的 API 设计
- 自动类型转换（工厂模式）
- 错误处理和资源管理
- 支持常用的 SAP GUI 控件
- 提供使用示例
- MCP 服务器集成

## 安装

需要 Go 1.27.0 或更高版本。

```bash
# 使用当前模块
go get sap-gui-mcp/sapgui
```

## 快速开始

### 1. 初始化 COM 环境

```go
package main

import (
    "context"
    "fmt"
    "log"
    "sap-gui-mcp/sapgui"
    "sap-gui-mcp/utils"
)

func main() {
    // 初始化 SAP GUI COM 环境（必须在任何 COM 操作之前）
    if err := sapgui.Init(); err != nil {
        log.Fatalf("初始化 SAP GUI COM 环境失败：%v", err)
    }
    defer sapgui.Shutdown()

    // 创建 bounded COM 执行上下文与 SAP GUI 应用程序实例
    execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
    app, err := sapgui.NewGuiApplication(execution)
    if err != nil {
        log.Fatalf("创建 SAP GUI 应用程序失败：%v", err)
    }
    defer app.Release()
}
```

### 2. 登录到 SAP 系统

```go
// 登录参数
system := "S4X"      // SAP Logon 连接名称
client := "800"      // 客户端
user := "your_user"  // 用户名
password := "your_password" // 密码
language := "ZH"     // 语言

// 执行登录
session, err := app.Login(system, client, user, password, language)
if err != nil {
    log.Fatalf("登录失败：%v", err)
}
defer session.Release()

fmt.Println("登录成功！")
```

### 3. 执行事务代码

```go
// 执行事务代码
err = session.ExecuteTransaction("SE38")
if err != nil {
    log.Printf("执行事务代码失败：%v", err)
}
```

### 4. 操作界面元素

```go
// 查找元素（使用 FindById）
field, err := session.FindById("wnd[0]/usr/txtRSYST-BNAME")
if err != nil {
    log.Printf("查找元素失败：%v", err)
}

// 类型转换（使用 AsGui* 方法或工厂）
textField := field.AsGuiTextField()
if textField == nil {
    log.Printf("元素不是文本字段")
    return
}

// 获取文本（使用 Text() 方法，不是 GetText()）
value, err := textField.Text()
if err != nil {
    log.Printf("获取文本失败：%v", err)
}

// 设置文本（使用 SetText() 方法）
err = textField.SetText("新值")
if err != nil {
    log.Printf("设置文本失败：%v", err)
}
```

### 5. 操作按钮

```go
// 查找按钮
button, err := session.FindById("wnd[0]/tbar[0]/btn[3]")
if err != nil {
    log.Printf("查找按钮失败：%v", err)
}

// 转换为按钮类型
btn := button.AsGuiButton()
if btn != nil {
    // 获取按钮文本
    text, err := btn.Text()
    if err != nil {
        log.Printf("获取按钮标题失败：%v", err)
    }

    // 按下按钮
    err = btn.Press()
    if err != nil {
        log.Printf("按下按钮失败：%v", err)
    }
}
```

### 6. 发送功能键

```go
// 发送功能键（如回车键）
err = session.SendVKeyToCurrent(int(sapgui.VKeyEnter))
if err != nil {
    log.Printf("发送功能键失败：%v", err)
}

// 或者直接发送虚拟键码
err = session.SendVKeyToCurrent(0) // 0 = Enter
```

### 7. 获取状态栏和窗口信息

```go
// 获取状态栏文本
status, err := session.StatusbarText()
if err != nil {
    log.Printf("获取状态栏失败：%v", err)
}
fmt.Printf("状态栏：%s\n", status)

// 获取窗口标题
title, err := session.Title()
if err != nil {
    log.Printf("获取标题失败：%v", err)
}
fmt.Printf("窗口标题：%s\n", title)

// 等待处理完成
err = session.WaitForProcessing(3) // 等待 3 秒
```

## 核心对象

### SapGui（COM 初始化）

SAP GUI SDK 使用前必须初始化 COM 环境：

```go
// 初始化
if err := sapgui.Init(); err != nil {
    log.Fatal(err)
}
defer sapgui.Shutdown()

// 创建应用程序
execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
app, _ := sapgui.NewGuiApplication(execution)
```

### GuiApplication
SAP GUI 应用程序根对象，用于创建连接和获取全局信息。

```go
execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
app, _ := sapgui.NewGuiApplication(execution)
major, _ := app.MajorVersion()
minor, _ := app.MinorVersion()
patch, _ := app.Patchlevel()
connections, _ := app.Connections()
```

### GuiSession
SAP 会话对象，提供大部分自动化功能。

```go
// 查找元素
component, err := session.FindById("元素 ID")

// 发送功能键
session.SendVKeyToCurrent(int(sapgui.VKeyEnter))

// 执行事务
session.ExecuteTransaction("SE38")

// 获取状态栏
session.StatusbarText()
```

### GuiComponent
基础组件对象，所有 GUI 元素的基类。

```go
component, _ := session.FindById("元素 ID")
id := component.Id()
name := component.Name()
componentType := component.Type()
```

### 特定控件类型

SDK 提供了多种特定控件类型的封装，使用 `AsGui*()` 方法或工厂模式进行类型转换：

- **GuiButton** - 按钮控件 (`AsGuiButton()`)
- **GuiTextField** - 文本字段 (`AsGuiTextField()`)
- **GuiTableControl** - 表格控件 (`AsGuiTable()`)
- **GuiGridView** - 网格视图 (`AsGuiGridView()`)
- **GuiComboBox** - 组合框 (`AsGuiComboBox()`)
- **GuiCheckBox** - 复选框 (`AsGuiCheckBox()`)
- **GuiRadioButton** - 单选按钮 (`AsGuiRadioButton()`)
- **GuiPasswordField** - 密码字段 (`AsGuiPasswordField()`)
- **GuiTabStrip** - 选项卡控件 (`AsGuiTabStrip()`)
- **GuiShell** - 窗口对象 (`AsGuiShell()`)
- **GuiLabel** - 标签控件 (`AsGuiLabel()`)
- **GuiMainWindow** - 主窗口 (`AsGuiMainWindow()`)
- **GuiModalWindow** - 模态窗口 (`AsGuiModalWindow()`)

## 类型转换

### 工厂模式（推荐，2026-02-26 新增）

```go
import "sap-gui-mcp/sapgui"

component, _ := session.FindById("元素 ID")

// 使用工厂创建对应类型
specificType := sapgui.CreateComponentWithFallback(component, component.Type())

// 或使用泛型方法
button := sapgui.AsComponent[*GuiButton](component)
```

### 显式转换
```go
component, _ := session.FindById("元素 ID")

// 使用 AsGui* 方法转换为特定类型
button := component.AsGuiButton()
textField := component.AsGuiTextField()
table := component.AsGuiTable()
gridView := component.AsGuiGridView()

// 检查转换是否成功
if button != nil {
    err := button.Press()
}
```

### 自动类型转换
```go
component, _ := session.FindById("元素 ID")

// 根据类型自动转换（内部使用工厂）
specificType := component.ToSpecificType()

switch v := specificType.(type) {
case *sapgui.GuiButton:
    v.Press()
case *sapgui.GuiTextField:
    text, _ := v.Text()
    fmt.Println(text)
case *sapgui.GuiTableControl:
    rowCount, _ := v.RowCount()
    fmt.Printf("行数：%d\n", rowCount)
}
```

## 虚拟键码

SDK 预定义了常用功能键：

```go
import "sap-gui-mcp/sapgui"

// 使用方式
session.SendVKeyToCurrent(int(sapgui.VKeyEnter))    // 回车
session.SendVKeyToCurrent(int(sapgui.VKeyF3))       // 返回
session.SendVKeyToCurrent(int(sapgui.VKeyF4))       // 输入帮助
session.SendVKeyToCurrent(int(sapgui.VKeyF12))      // 退出
session.SendVKeyToCurrent(int(sapgui.VKeyShiftF1))  // Shift+F1
```

常用键码：
- `VKeyEnter` - 回车键
- `VKeyF3` - 返回
- `VKeyF4` - 输入帮助
- `VKeyF12` - 退出
- `VKeyCtrlS` - Ctrl+S (保存)

## 错误处理

所有方法都返回错误，建议进行适当的错误处理：

```go
session, err := app.Login(system, client, user, password, language)
if err != nil {
    // 检查特定错误类型
    if strings.Contains(err.Error(), "无法创建 SAPGUI 对象") {
        fmt.Println("请确保 SAP GUI 已安装")
    } else if strings.Contains(err.Error(), "登录失败") {
        fmt.Println("请检查登录凭据")
    }
    log.Fatal(err)
}
```

## 资源管理

SAP GUI COM 对象需要正确释放：

```go
// 初始化 COM 环境
if err := sapgui.Init(); err != nil {
    log.Fatal(err)
}
defer sapgui.Shutdown()

// 创建应用程序
execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
app, err := sapgui.NewGuiApplication(execution)
if err != nil {
    log.Fatal(err)
}

// 登录获取会话
session, err := app.Login(...)
if err != nil {
    log.Fatal(err)
}

// 使用 defer 确保释放
defer session.Release()

// 使用会话...
```

## 示例

查看 `examples/` 目录获取完整示例：

- `examples/basic/` - 基本使用示例
- `examples/simple/` - 简单登录示例

运行示例：
```bash
cd examples/basic
go run main.go
```

## MCP 服务器

本项目还提供了 MCP（Model Context Protocol）服务器，可以通过 AI 助手与 SAP GUI 交互。

### 启动 MCP 服务器

```bash
go run main.go
```

### 可用工具

MCP 服务器提供 33 个工具：

| # | 工具名称 | 描述 |
|---|---------|------|
| 1 | `open_sap_logon_pad` | 启动 SAP Logon 并可选自动登录 |
| 2 | `login_to_sap` | 登录到 SAP 系统 |
| 3 | `sap_gui_get_session_info` | 获取当前会话信息 |
| 4 | `get_system_search` | 搜索可用 SAP 系统 |
| 5 | `send_command` | 执行 OKCode 命令/事务 |
| 6 | `sap_send_key` | 发送虚拟按键 |
| 7 | `inspect_sap_gui` | 首选只读探查入口；默认 `view=screen` 小快照，`views` 支持组合读取 |
| 8 | `find_by_id` | 按 ID 查找元素 |
| 9 | `check_gui_busy` | 检查 GUI 是否忙碌 |
| 10 | `text` | 文本读写 |
| 11 | `element_cursor` | 焦点和光标 |
| 12 | `checkbox` | 复选框操作 |
| 13 | `combo_box` | 下拉框操作 |
| 14 | `radio_button` | 单选按钮操作 |
| 15 | `press_button` | 按下按钮 |
| 16 | `select_menu` | 选择菜单项 |
| 17 | `tab` | 选项卡操作 |
| 18 | `wait_for_processing` | 等待 GUI 空闲 |
| 19 | `scrollbar` | 滚动条操作 |
| 20 | `window` | 窗口管理 |
| 21 | `table_read` | 表格读取 |
| 22 | `table_select` | 表格行选择 |
| 23 | `table_write` | 表格单元格写入 |
| 24 | `table_scroll` | 表格滚动 |
| 25 | `grid_view` | ALV GuiGridView 操作 |
| 26 | `tree` | 树控件统一操作 |
| 27 | `context_menu_select` | 选择上下文菜单项 |
| 28 | `textedit` | 多行文本编辑器 |
| 29 | `calendar` | 日历控件 |
| 30 | `abap_editor` | ABAP 编辑器 |
| 31 | `session_manage` | 会话管理 |
| 32 | `abap_debugger` | ABAP 调试器 |
| 33 | `worker_diagnostics` | Pipe worker 健康诊断 |

### `session_id` 调用约定

27 个会话操作工具要求显式 canonical `session_id`。`check_gui_busy` 仅在 `scope=session` 时要求；`session_manage action=create` 要求而 `action=list` 无需；`open_sap_logon_pad`、`login_to_sap`、`get_system_search`、`worker_diagnostics` 不声明该参数。canonical 格式为 `con[0]/ses[1]` 或 `0:1`；原始 `GuiSession.Id` 和 `Info.SystemSessionId` 仅用于诊断。

`open_sap_logon_pad` 默认复用已有同系统会话；`force=true` 才强制新建连接。`open_sap_logon_pad auto_login=false` 后由用户在 SAP Logon 手动登录时，session 由 `event_watcher` 或 `com_enumeration` 发现，不能标为 `auto_login`；`auto_login` 仅表示使用配置凭据完成登录后立即注册。

### `session_manage` 调用约定

`session_manage` 只支持 `list` 与 `create`。`list` 读取 coordinator 的 session registry；`create` 必须提供明确的 canonical `session_id`。MCP 不提供强制恢复或 UI 锁定操作：pending 请求必须等待 worker 最终完成，unsafe 状态必须通过后续 `Busy=false` 验证恢复。

### `abap_debugger` 调用约定

动作分组：

- `info`
- `step_into`、`step_over`、`step_out`、`continue`、`stop`
- `get_variables`、`get_variable`、`set_variable`、`add_variable_watch`
- `get_call_stack`、`select_stack_frame`
- `get_breakpoints`、`set_breakpoint`、`delete_breakpoint`

所有 debugger 动作都必须提供 `session_id`。断点命中时，`sap_send_key key=F8` 的 handoff response 直接返回已验证的 `debug_session_id`；后续动作必须使用该 canonical session id，不能继续操作原来的 Busy/pending source session。需要查看全 session 状态时使用 `check_gui_busy scope=all_sessions` 或 `session_manage action=list`。

显式上下文读取的可选参数：`context_lines` 默认 `2`（`0..10`）、`max_stack_frames` 默认 `5`（`1..20`）、`max_variables` 默认 `8`（`0..20`）、`max_rows` 默认 `20`、`start_row` 默认 `0`。变量、调用栈和断点可见行支持 `GuiGridView`、`GuiTableControl`、`GuiTree`。

动作专用参数：

- `get_variable`、`set_variable`、`add_variable_watch`：必须提供 `name`
- `set_variable`：必须提供 `value`，空字符串是有效值
- `select_stack_frame`：必须提供 zero-based `frame`
- `get_breakpoints`：必须提供显式断点 row control `element_id`
- `set_breakpoint`、`delete_breakpoint`：必须提供显式 `GuiAbapEditor` `element_id` 和 1-based `line`

控制动作在必要的窗口和控件定位后立即派发，不执行动作前后的完整上下文快照。控制成功响应只包含 `success`、`session_id`、`control_action`、`execution_state` 和可选 `observation_error`；`worker_accepted`、`sap_action_dispatched`、`dispatch_method` 不会穿过 coordinator 的紧凑响应层：

```json
{
  "success": true,
  "session_id": "con[0]/ses[1]",
  "control_action": "step_over",
  "execution_state": "debugger_ready"
}
```

前台超时发生在派发前时返回 `worker_timeout`，发生在派发后且结果未知时才返回 `dispatched_unknown`；这些诊断字段不能作为控制成功响应中的固定字段。

需要完整上下文时显式调用 `info`、`get_variables`、`get_call_stack` 等读取动作。紧凑读取响应以 `success`、`session_id` 和实际可观察的 `location`、`system`、`stack` 为核心；`info` 可增加 `source_editor_id`、`variables`、`context_complete`、`context_incomplete_reason`，分页读取动作返回 `pagination`，单值/单断点动作返回 `variable` 或 `breakpoint`。`location` 包含当前 `line/code` 以及有界 `before/after`；`system` 包含 `sy_subrc`、`sy_tabix`。系统字段无法安全读取时返回 `observed=false` 与原因，不生成猜测值。

```json
{
  "success": true,
  "session_id": "con[0]/ses[1]",
  "location": {
    "program": "ZDEMO",
    "line": 159,
    "code": "READ TABLE lt_data INDEX 1.",
    "before": [{"line": 158, "code": "..."}],
    "after": [{"line": 160, "code": "..."}]
  },
  "system": {"sy_subrc": "0", "sy_tabix": "1"},
  "stack": [{"index": 0, "program": "ZDEMO", "line": 159}],
  "context_complete": true
}
```

失败响应返回稳定的 `error_code`、`wait_state`、`message`。常见状态包括 `unsupported_layout`、`debugger_not_verified`、`session_busy_verification_pending`、`blocked_by_session_manager`、`worker_timeout` 和 `dispatched_unknown`。

## 注意事项

1. **SAP GUI 安装**：需要安装 SAP GUI for Windows 并启用脚本功能
2. **权限**：确保 SAP 系统允许脚本执行
3. **元素 ID**：元素 ID 可能因 SAP 版本和界面设计而异
4. **错误处理**：始终处理错误，特别是 COM 相关错误
5. **资源释放**：及时释放 COM 对象避免资源泄漏
6. **COM 初始化**：使用前必须调用 `sapgui.Init()`，使用完毕后调用 `sapgui.Shutdown()`

## API 参考

### SapGui（COM 初始化）

| 函数 | 描述 |
|------|------|
| `Init()` | 初始化 SAP GUI COM 环境 |
| `Shutdown()` | 关闭 COM 环境 |

### GuiApplication 主要方法

| 方法 | 描述 |
|------|------|
| `NewGuiApplication(execution)` | 使用显式 COM 执行上下文创建应用程序实例 |
| `ScriptingEngine()` | 获取脚本引擎 |
| `Login()` | 登录到 SAP 系统 |
| `OpenConnection()` | 打开连接 |
| `Connections()` | 获取连接集合 |
| `MajorVersion()` | 获取主版本号 |
| `MinorVersion()` | 获取副版本号 |
| `Patchlevel()` | 获取补丁版本号 |

### GuiSession 主要方法

| 方法 | 描述 |
|------|------|
| `FindById()` | 通过 ID 查找元素 |
| `FindByName()` | 通过名称查找元素 |
| `SendVKeyToCurrent()` | 发送功能键到当前窗口 |
| `ExecuteTransaction()` | 执行事务代码 |
| `StatusbarText()` | 获取状态栏文本 |
| `Title()` | 获取窗口标题 |
| `Busy()` | 检查是否忙碌 |
| `WaitForProcessing()` | 等待处理完成 |
| `Children()` | 获取子元素集合 |
| `ActiveElement()` | 获取活动元素 |
| `Release()` | 释放会话 |

### GuiComponent 主要方法

| 方法 | 描述 |
|------|------|
| `Id()` | 获取元素 ID |
| `Name()` | 获取元素名称 |
| `Type()` | 获取元素类型 |
| `AsGui*()` | 转换为特定类型 |
| `ToSpecificType()` | 自动类型转换（使用工厂） |

### GuiTextField 主要方法

| 方法 | 描述 |
|------|------|
| `Text()` | 获取文本值 |
| `SetText()` | 设置文本值 |
| `CaretPosition()` | 获取光标位置 |
| `MaxLength()` | 获取最大长度 |
| `IsEnabled()` | 检查是否启用 |

### GuiButton 主要方法

| 方法 | 描述 |
|------|------|
| `Text()` | 获取按钮文本 |
| `Press()` | 按下按钮 |

### GuiTableControl 主要方法

| 方法 | 描述 |
|------|------|
| `RowCount()` | 获取行数 |
| `ColumnCount()` | 获取列数 |
| `CurrentRow()` | 获取当前行 |
| `SelectRow()` | 选择行 |
| `Columns()` | 获取列集合 |
| `GetCellValue()` | 获取单元格值 |
| `SetCellValue()` | 设置单元格值 |

### GuiGridView 主要方法

| 方法 | 描述 |
|------|------|
| `RowCount()` | 获取行数 |
| `ColumnCount()` | 获取列数 |
| `CurrentCellRow()` | 获取当前单元格行 |
| `CurrentCellColumn()` | 获取当前单元格列 |
| `SetCurrentCell()` | 设置当前单元格 |
| `CellValue()` | 获取单元格值 |
| `ModifyCell()` | 修改单元格值 |
| `Click()` | 点击单元格 |

## 开发指南

### 添加新控件类型

1. 在 `sapgui/` 目录创建新文件，如 `GuiNewControl.go`
2. 定义结构体嵌入 `GuiComponent` 或 `GuiContainer`
3. 实现控件特定方法
4. 在 `GuiComponentFactory.go` 注册工厂

### Verification

```bash
go build ./...
go fmt ./...
go vet ./...
```

## 许可证

本项目基于现有 SAP GUI MCP 服务器代码开发。

## 支持

如有问题，请参考：
- SAP GUI 脚本 API 文档
- Go-ole 库文档
- 示例代码
