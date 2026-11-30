# CLAUDE.md

SAP GUI MCP 服务器 - 通过 MCP 协议暴露 SAP GUI Scripting API 自动化能力。

## 快速上手

**构建**：
```bash
go build -o sap-gui-mcp.exe
go build ./...
```

**代码检查**：
```bash
go fmt ./...
go vet ./...
go mod tidy
```

**验证标准**：必须运行 `make check`（build、vet、test、race）；安全边界、并发状态机和工具契约必须有测试覆盖。

## 核心约束

### 1. Pure Coordinator 架构

**MCP coordinator 进程（main.go）职责**：
- MCP 协议处理和参数校验
- session_id 解析和 worker 调度
- 响应组装和日志记录

**Pipe worker 子进程职责**：
- **所有** SAP GUI COM 调用（包括登录）
- COM STA 线程隔离
- 事件监听和状态探测

**铁律**：coordinator 进程绝不直接调用 SAP GUI COM API。获取 SAP 状态的唯一途径是调度 worker。

### 2. Session Routing

所有绑定 SAP session 的 MCP 工具必须携带 `session_id`（格式：`con[0]/ses[1]` 或 `0:1`）。`get_system_search`、`open_sap_logon_pad`、`login_to_sap` 和 `session_manage action=list` 不需要 session_id。

**Coordinator 侧**：
- `session_id` 只是字符串句柄，用于 worker 映射
- 不解析 COM 对象，不维护 COM 状态

**Worker 侧**：
- `locateSessionByID(sessionID)` 惰性解析 COM 对象
- Worker 内才访问 GuiApplication/GuiConnection/GuiSession

### 3. SAP GUI Scripting API 文档

`sap_gui_scripting_api8.00PL08.txt`（14288 行）是项目的唯一权威参考。

**用途**：
- 确认控件方法签名、属性名、参数类型
- 理解组件继承关系（如 GuiShell 继承 GuiVContainer）
- 调试 COM 调用失败

**搜索方法**：使用 `GuiXxx Object` 定位具体控件章节。

## 目录结构

```
.
├── main.go                          # MCP 服务器入口
├── tools_register.go                # 注册 33 个 MCP 工具
├── sap_gui_scripting_api8.00PL08.txt # SAP GUI API 文档（权威参考）
├── config/                          # 配置管理
├── handle/                          # MCP 工具处理器、pipe worker 调度（~80 文件）
│   ├── server.go                    # Server 结构和 sessionManager
│   ├── pipe_worker_windows.go       # Worker 进程入口
│   ├── pipe_worker_protocol.go      # Worker 请求/响应协议
│   ├── session_routing.go           # Worker 侧 session 解析
│   ├── session_manager.go           # Session 状态管理和 busy 轮询
│   ├── session_helpers.go           # Session/component 解析辅助
│   ├── worker_dispatch.go           # Pipe worker 调度辅助
│   └── *_handlers.go                # MCP 工具处理器
├── sapgui/                          # SAP GUI 控件封装（~90 文件）
│   ├── GuiComponent.go              # 基础组件
│   ├── GuiComponentFactory.go       # 组件工厂
│   └── Gui*.go                      # 各类控件封装
├── utils/                           # COM 层协作者（~20 文件）
│   ├── commanager.go                # COM 管理器门面
│   ├── sta_executor.go              # STA 线程管理
│   ├── com_methods.go               # COM 调用管道
│   └── ...                          # COM 辅助函数
└── skills/                          # MCP 技能文档
```

## 进程管理

### Worker 生命周期

- **映射**：一个 SAP session 对应一个 worker 子进程
- **启动**：按需启动，重复调用返回已有 worker
- **监控**：健康检查（30s tick / 5s ping）+ 进程退出监听
- **清理**：worker 自主退出（pipe 关闭、shutdown 请求、COM 失效），coordinator 自动清理映射

### Session 状态管理

**Session 注册表**（`sessionManager.sessionStates`）：
- 三源汇聚：configured_login（即时）、scanner_worker（仅完整拓扑，~10s 轮询）、event_watcher（<2s 事件推送）
- 权威 session 发现来源

**Busy 轮询**：
- 后台 goroutine 自适应频率（有 busy/unsafe 时 2s，全 idle 时 10s）
- 经 worker 的 `callIdleSessionBusyProbe` 检查状态
- 写超时后自动探测恢复

**独占模式**：
- 写操作超时后触发（结果未知，需验证）
- 自动恢复：调用 `check_gui_busy` 返回 `busy=false` 后清除
- Bypass 机制：`check_gui_busy`、`session_manage` 等工具永不被独占模式阻止

### 登录流程

**自动登录**（`auto_login=true`）：
1. Coordinator 派发 `session/login` 给 bootstrap worker
2. Worker 执行 `OpenConnection` 并等待登录窗口
3. Worker 填充 mandt/user/password/language 并提交
4. Worker 返回稳定 `session_id`
5. Coordinator 注册 session 并预热 worker

**手动登录**（`auto_login=false`）：
- 用户在 SAP Logon 中手动登录

## 组件继承

```
GuiComponent
├── GuiContainer
│   └── GuiVContainer
│       ├── GuiShell (ALV/Table/Tree 等)
│       └── GuiFrameWindow (MainWindow/ModalWindow)
├── GuiVComponent (Button/TextField/CheckBox/ComboBox 等)
├── GuiApplication
├── GuiConnection
└── GuiSession
```

## MCP 工具设计

**设计原则**：按控件类型聚合，通过 `action` 参数分发操作，减少 AI 上下文消耗。

**工具分类**（33 个）：
- **会话管理**：`open_sap_logon_pad`、`login_to_sap`、`sap_gui_get_session_info`、`get_system_search`、`session_manage`
- **命令与按键**：`send_command`、`sap_send_key`、`press_button`、`select_menu`
- **探查与诊断**：`inspect_sap_gui`（首选）、`find_by_id`、`check_gui_busy`、`worker_diagnostics`
- **表单控件**：`text`、`checkbox`、`combo_box`、`radio_button`、`element_cursor`
- **表格**：`table_read`、`table_select`、`table_write`、`table_scroll`、`grid_view`
- **复杂控件**：`tree`、`context_menu_select`、`textedit`、`calendar`、`abap_editor`、`abap_debugger`
- **辅助**：`tab`、`scrollbar`、`window`、`wait_for_processing`

**查询工具详情**：使用 codegraph 查询 `tools_register.go` 中的完整描述和参数。

## MCP 响应与 GUI DOM

**响应格式**：JSON（`StructuredContent` + `Content` text）

**GUI DOM v4 结构**：
- `screen`：小快照（默认）
- `important_fields`：**必读**，包含 SAP 默认值、必填字段、日期、下拉框、复选框状态
- `required_fields_summary`：统计必填字段完成度
- `tree`：完整 DOM（仅显式请求 `views=["tree"]` 时返回）
- `areas`、`actions`、`nodes`：区域、操作、节点

**探查入口**：`inspect_sap_gui` 是首选只读工具，默认 `view=screen` 返回小快照。

## 开发指南

### 新增控件封装

1. 查阅 `sap_gui_scripting_api8.00PL08.txt` 确认方法签名
2. 在 `sapgui/` 创建 `GuiXxx.go` 遵循继承结构
3. 在 `GuiComponentFactory.go` 注册工厂条目
4. 在 `handle/` 添加处理器
5. 在 `tools_register.go` 注册工具（如需）

### 新增 MCP 工具

1. 优先在现有统一工具中添加新 `action`
2. 如需新工具，在 `handle/` 创建处理函数
3. 使用 `callReadWorker` / `callPipeWorker` 调度 worker
4. 在 `tools_register.go` 注册

### 处理器辅助函数

**Worker 调度**：
```go
return s.callReadWorker(ctx, request, "component-find-by-id", "component", "find_by_id", map[string]interface{}{
    "element_id": elementID,
})
```

**响应构建**：
- `SuccessResponse(data)` - 成功响应
- `ErrorResponse(format, args...)` - 错误响应
- `JSONResponse(result)` - JSON 序列化
- `TextResponse(text)` - 纯文本

### 错误处理

```go
if err != nil {
    return ErrorResponse("操作失败: %v", err)
}
```

### 资源释放

```go
defer component.Release()
```

## 配置文件

`config.yaml` 示例：
```yaml
logFile: "logs/sapguimcp.log"
logLevel: "debug"
serverMode: "readonly"
exportRootDir: "exports"
auditLogEnabled: true
auditContentEnabled: false
auditLogFile: "logs/mcp-audit.log"
comTaskTimeoutSeconds: 20  # COM 任务硬超时（调试器激活时挂起最多阻塞至此）
sapGuiPath: "C:\\Program Files\\sap\\FrontEnd\\SAPGUI\\saplogon.exe"
sapSystem:
    - sid: "S4X"
      connName: "S4X"
      mandt: "800"
      user: "basis"
      passwordEnv: "SAP_S4X_PASSWORD"
      language: "EN"
```

**注意**：密码通过 `passwordEnv` 指向服务端环境变量，不写入 MCP 请求、聊天或 YAML 明文；`config.yaml` 本身仍在 `.gitignore` 中。

## Git 提交规范

| 类型 | 说明 |
|------|------|
| `feat` | 新功能 |
| `fix` | 修复 bug |
| `docs` | 文档更新 |
| `refactor` | 重构 |
| `chore` | 构建/工具 |

**常用命令**：
```bash
git status
git add <specific-files>
git commit -m "type: 描述"
git push -u origin main
```

## 常见场景

### GuiGridView vs GuiTableControl 区分

| 特性 | GuiGridView (ALV) | GuiTableControl |
|------|-------------------|-----------------|
| ID 前缀 | `tbl` | `tbl` |
| 列访问 | 按列名（如 `MATNR`） | 按列索引（从 0 开始） |
| 专用工具 | `grid_view` | `table_*` 统一工具 |

**自动调度**：`table_read`/`table_select`/`table_write` 会自动识别并调度到正确的控件类型。

### 设计模式

- **工厂模式**：`GuiComponentFactory.go` 组件创建
- **Handler 辅助模式**：`session_helpers.go`、`worker_dispatch.go`、`response.go`
- **进程隔离模式**：COM 只在 worker 子进程执行
- **STA COM 协作者模式**：`sta_executor.go` 管理 STA 线程，`com_methods.go` 实现调用管道
- **统一调度模式**：通过 `action` 参数分发操作

<comet-ambient-resume>
<!-- Managed by Comet. Edits inside this block may be replaced by comet init/update. -->
<!-- Contract: comet.resume_probe.v2 -->

## Comet Ambient Resume

在这个仓库中,开始处理需要改动或调查的任务前，如果可能存在活跃 Comet workflow，把当前用户请求传入只读探针：`comet resume-probe . --stdin --json`。

- 如果用户通过宿主明确调用任意 Comet Skill（例如 `@comet`、`/comet`、`@comet-native` 或 `/comet-hotfix`），显式调用优先于本恢复协议；不要运行 resume probe，直接进入被调用的 Skill。
- 只信任返回的 `workflow`、`skill` 和 `entrySource`；它们只由项目配置或无配置兼容回退决定。不得扫描或切换另一套 workflow。
- 如果 probe 返回 `auto_resume`，简短说明选中的 active change，并进入 `nextCommand` 指向的永久入口。不要把状态命令当作恢复入口直接推进。
- 如果 probe 返回 `ask_user`，只问一个简短问题并等待用户回复。
- 如果当前请求未明确调用 Comet Skill，且 probe 返回 `out_of_scope` 或 `none`，不要进入 Comet workflow。
- 如果配置或状态无效且没有 `nextCommand`，停止并报告原因；不要猜测另一个 workflow。
- 不能只因为存在 active change 就把无关任务挂到该 change。Native 的未提交改动由 Native 入口检查，不由探针自动归因。
</comet-ambient-resume>
