# SAP GUI MCP Server

基于 Go 实现的 SAP GUI MCP 服务器，通过 SAP GUI Scripting COM 自动化与 SAP GUI 交互，并以 MCP `stdio` 方式提供给 Claude Desktop、Cursor 等客户端使用。

本项目的 SAP GUI 组件行为和能力边界以 `sap_gui_scripting_api8.00PL08.txt` 为准。

## 特性

- 基于 `github.com/mark3labs/mcp-go` 的标准 MCP `stdio` 服务器
- 基于 SAP GUI Scripting API 8.00 PL08 的组件封装
- 覆盖会话、事务、元素、树、表格、状态栏、GridView、TableControl 等工具
- 统一 COM 管理与释放，降低 SAP GUI 自动化中的线程和对象泄漏风险
- 统一结构化工具返回，兼容 MCP `structuredContent`
- 增加审计日志，完整记录 AI/MCP 请求与返回原文
- 日志仅写入文件，不写入 `stdout`，避免破坏 MCP JSON-RPC 通信

## 最近更新

### 审计日志

新增两类日志文件，默认都写入 `logs/`：

- `logs/sap-gui-mcp.log`
  服务运行日志
- `logs/mcp-audit.log`
  MCP 审计日志，记录请求、原始 payload、响应、错误、会话注册/注销

审计日志默认开启，便于后续分析模型调用偏差、组件识别错误和工具准确性问题。

### 结构化返回

工具响应已统一为：

- 文本回退内容
- `structuredContent`
- 错误场景下的 `IsError=true`

这让 MCP 客户端和上层模型能更稳定地消费工具输出，而不是只解析文本 JSON。

### stdio 安全

这是一个 `stdio` MCP 服务。`stdout` 只能用于 MCP 协议消息，普通日志不能写入 `stdout`，否则会污染 JSON-RPC 数据流。

当前实现已修复这一点，运行日志与审计日志都只写文件，MCP 框架内部错误通过 `stderr` 输出。

## 主要工具

当前仓库注册了 33 个 MCP 工具，核心包括：

- 会话管理
  `get_system_search`、`open_sap_logon_pad`、`sap_gui_get_session_info`、`login_to_sap`
- 事务与命令
  `send_command`、`sap_send_key`
- GUI 探查
  `inspect_sap_gui`、`find_by_id`、`check_gui_busy`
- 元素操作
  `text`、`press_button`、`element_cursor`
- 选择控件
  `combo_box`、`checkbox`、`radio_button`
- 表格与树
  `table_read`、`table_select`、`table_write`、`table_scroll`
  `tree`
- 状态栏
  `inspect_sap_gui views=["statusbar"]`、`wait_for_processing`
- Worker 诊断
  `worker_diagnostics`

完整注册内容见 [tools_register.go](tools_register.go)。

`session_id` 不是所有工具的统一必填项：27 个会话操作工具要求显式 canonical id；`check_gui_busy` 仅在 `scope=session` 时要求；`session_manage action=create` 要求而 `action=list` 无需；`open_sap_logon_pad`、`login_to_sap`、`get_system_search`、`worker_diagnostics` 不声明该参数。canonical 格式为 `con[0]/ses[1]` 或 `0:1`，原始 `GuiSession.Id` 与 `Info.SystemSessionId` 仅用于诊断。

`open_sap_logon_pad` 的 `force` 默认为 `false`；已有同系统会话时默认复用，传 `force=true` 才强制新建连接。

`session_manage` 只提供 `list` 与 `create`。pending 请求由 worker 的最终完成路径收口，unsafe 状态必须取得 `Busy=false` 证据后才能清除；SAP UI 锁定不作为 MCP 会话恢复手段。

### ABAP Debugger

`abap_debugger` 支持以下动作：

- 信息：`info`
- 执行控制：`step_into`、`step_over`、`step_out`、`continue`、`stop`
- 变量：`get_variables`、`get_variable`、`set_variable`、`add_variable_watch`
- 调用栈：`get_call_stack`、`select_stack_frame`
- 断点：`get_breakpoints`、`set_breakpoint`、`delete_breakpoint`

断点命中后，原 session 可能进入 Busy/独占状态，新出现并通过验证的 session 才是后续调试目标。`sap_send_key key=F8` 的 handoff response 直接返回 `debug_session_id`、`source_session_id`、`debugger_verification_state` 和 `operation_state`；所有 debugger 动作必须显式使用该 `debug_session_id`。不要继续向旧的 pending/unsafe session 下发普通 GUI 操作；需要查看全 session 状态时使用 `check_gui_busy scope=all_sessions` 或 `session_manage action=list`。

变量、调用栈和 Break./Watchpoints 可见行支持 `GuiGridView`、`GuiTableControl`、`GuiTree`。显式提供 `element_id` 时不会静默换用其他控件；`get_breakpoints` 当前要求显式断点 row control `element_id`，`set_breakpoint`、`delete_breakpoint` 必须提供 `GuiAbapEditor` 的 `element_id` 和 1-based `line`。

执行控制不再同步采集完整调试上下文。控制成功响应只返回 `success`、`session_id`、`control_action`、`execution_state` 和可选 `observation_error`，不包含 worker 接收状态、SAP 动作派发状态或派发方式；那些字段只存在于内部 worker/超时诊断中。例如：

```json
{
  "success": true,
  "session_id": "con[0]/ses[1]",
  "control_action": "step_over",
  "execution_state": "debugger_ready"
}
```

需要位置、系统字段、调用栈或变量时，显式调用 `info`、`get_variables`、`get_call_stack` 等读取动作。`info` 默认上下文限制为当前行前后各 `2` 行、`5` 个栈帧、最多 `8` 个非空变量；分页读取动作返回 `pagination`。读取成功响应只保留 AI 判断所需的紧凑字段，例如：

```json
{
  "success": true,
  "session_id": "con[0]/ses[1]",
  "location": {
    "program": "ZDEMO",
    "include": "ZDEMO",
    "event": "START-OF-SELECTION",
    "line": 159,
    "code": "READ TABLE lt_data INDEX 1.",
    "before": [{"line": 158, "code": "..."}],
    "after": [{"line": 160, "code": "..."}]
  },
  "system": {
    "sy_subrc": "0",
    "sy_tabix": "1"
  },
  "stack": [{"index": 0, "program": "ZDEMO", "line": 159}],
  "context_complete": true
}
```

无法安全观察 `SY-SUBRC` 或 `SY-TABIX` 时，对应值返回 `{"observed": false, "reason": "..."}`，不会猜测。`info` 可附带 `source_editor_id`、`variables` 和 `context_incomplete_reason`；`get_variables`、`get_call_stack`、`get_breakpoints` 返回对应数据与 `pagination`。失败响应使用稳定的 `error_code`、`wait_state` 和 `message`，不会附带重复的大型 DOM。

## 项目结构

```text
.
├── main.go
├── mcp_audit.go
├── tools_register.go
├── config/
├── handle/
├── sapgui/
├── utils/
├── examples/
├── logs/
└── sap_gui_scripting_api8.00PL08.txt
```

关键目录说明：

- [config](/D:/sap/myproject/mcp-gui/config)
  配置、日志初始化、配置默认值
- [handle](/D:/sap/myproject/mcp-gui/handle)
  MCP 工具处理器
- [sapgui](/D:/sap/myproject/mcp-gui/sapgui)
  SAP GUI COM 组件封装
- [utils](/D:/sap/myproject/mcp-gui/utils)
  COM 管理与通用工具

## 配置

在程序目录放置 `config.yaml`。

示例：

```yaml
logFile: "logs/sap-gui-mcp.log"
logLevel: "info"
serverMode: "readonly"
exportRootDir: "exports"
auditLogEnabled: true
auditContentEnabled: false
auditLogFile: "logs/mcp-audit.log"
auditLogLevel: "info"
auditResultDir: "logs/audit-results"
auditResultMaxFiles: 100
auditResultMaxAgeDays: 7
logMaxSize: 100
logMaxBackups: 3
logMaxAge: 7

sapGuiPath: "C:\\Program Files\\SAP\\FrontEnd\\SAPgui\\saplogon.exe"
sapShcutPath: "C:\\Program Files\\SAP\\FrontEnd\\SAPgui\\sapshcut.exe"

sapSystem:
  - sid: "S4X"
    description: "S/4HANA Sandbox"
    connName: "S4X"
    mandt: "100"
    user: "your_user"
    passwordEnv: "SAP_S4X_PASSWORD"
    language: "EN"
```

说明：

- `logFile` 是普通服务日志
- `logLevel` 与 `auditLogLevel` 支持 `debug`、`info`、`warn`、`error`；未识别级别按 `info` 处理
- `auditLogFile` 是 MCP 审计日志
- `auditLogEnabled` 默认开启；显式设置为 `false` 时关闭审计日志
- `serverMode` 默认 `readonly`，拒绝写工具和直接 worker 写请求；只有在明确授权的写工作流中才设置为 `full`
- `exportRootDir` 限制导出根目录；拒绝路径穿越、覆盖旧文件和未生成新文件的假成功
- `passwordEnv` 从服务端环境变量读取密码；密码不进入 MCP prompt、tool 参数、聊天或 YAML 明文
- `auditContentEnabled` 默认 `false`，审计只记录结果元数据；显式开启后才把完整结果写入 `auditResultDir`
- `auditResultDir` 仅保存显式开启的内容审计结果，并按 `auditResultMaxFiles`/`auditResultMaxAgeDays` 清理
- `logMaxBackups` 与 `logMaxAge` 省略时分别默认 `3` 和 `7`；显式 `0` 会保留，分别表示保留全部备份、不按天数删除旧日志
- 没有可配置的响应文本格式开关；标准 JSON 成功响应同时提供 JSON 文本和 `structuredContent`
- `sapGuiPath` 和 `sapShcutPath` 为必填
- `sapSystem` 至少需要一项

### GUI DOM v4

`inspect_sap_gui` 是首选只读探查入口。默认 `view=screen` 返回小屏幕快照；需要组合读取时传 `views`，例如 `["screen","statusbar","menus","windows"]`；只有显式请求 `views=["tree"]` 时才返回完整 DOM，并可用 `options.tree.depth/root/filter/max_nodes` 控制大小。

`inspect_sap_gui views=["tree"]` 的 `data.tree.dom` 使用紧凑 DOM 结构。读取顺序建议：

1. 先看 `data.tree.dom.important_fields`，这里集中列出默认值、必填项、下拉框当前 key/text、日期字段、checkbox/radio 当前状态。
2. 再看 `data.tree.dom.actions` 和 `data.tree.dom.areas`，决定下一步可执行按钮、标签页、表格或树操作。
3. 最后用 `data.tree.dom.nodes` 中的 id 作为工具的 `element_id`；`areas` 只保存节点 id，完整节点属性集中在 `nodes[id]`，`stats` 提供节点和动作数量摘要。

`inspect_sap_gui views=["tree"]` 返回 `data.tree.dom`，不再使用 `schema_version` 字段；默认 `view=screen` 不返回完整 DOM。

也可通过环境变量 `SAP_CONFIG_PATH` 指定配置文件路径。该路径是唯一配置源；文件缺失、损坏或校验失败时服务启动失败，不会回退到其他配置。

## 构建

需要 Go 1.27.0 或更高版本。

```bash
go build -o sap-gui-mcp.exe
go build ./...
```

## 检查

提交前必须通过 build、vet、test 和 race 门禁；race 需要可用的 C 编译器（Windows 可设置 `CC` 为 MinGW GCC）。

```bash
go build ./...
go vet ./...
go test ./...
CGO_ENABLED=1 go test -race ./...
# 或一次运行全部门禁
make check
```

## 运行

### 直接运行

```bash
sap-gui-mcp.exe
```

程序会以 MCP `stdio` 模式启动。

### MCP 客户端集成

把可执行文件配置到支持 MCP 的客户端中，以 `stdio` 启动。不要在服务进程外层再包装会向 `stdout` 写额外内容的脚本。

## 开发说明

### 组件与 API 准则

- 新增或修改 SAP GUI 组件时，必须以 `sap_gui_scripting_api8.00PL08.txt` 为铁律
- 不要虚构 SAP GUI 不存在的方法、属性或事件
- `GuiGridView`、`GuiTableControl`、`GuiTree` 等类型要严格按实际 API 区分

### 日志准则

- 使用 `log/slog`
- 不要把业务日志输出到 `stdout`
- 需要排查模型误调用或工具精度问题时，优先看 `logs/mcp-audit.log`
- Pipe worker 模式会把隔离进程日志写到 `logs/workers/worker-*.log`；主日志会记录 `request_id`、`worker_pid`、`worker_role` 和 `pipe_name_hash`

### Pipe Worker

Operational notes:

- The MCP coordinator process must not initialize or call SAP GUI COM directly. COM is initialized only inside pipe/debug worker processes.
- Named Pipes use random pipe names, current-user plus `SYSTEM` pipe ACLs, and an auth-token handshake. A token mismatch, protocol mismatch, connect timeout, decode timeout, worker exit, or heartbeat miss is treated as worker failure.
- The pipe protocol uses `version`, `request_id`, `kind`, `tool`, `action`, `session_id`, `deadline_ms`, and `payload` in requests; responses include `success`, `wait_state`, `error_code`, `message`, `data`, `worker`, and `elapsed_ms`.
- Worker logs under `logs/workers/`, audit payloads under `logs/audit-results/`, and local config can contain screen data or credentials. Do not commit them.

Pipe worker 是唯一运行模式。普通命令、按键、按钮、菜单选择、读类工具和调试检测会通过 Windows Named Pipe worker 执行，避免卡死主 MCP stdio 进程。Pipe worker 按 `role + session_id` 长驻复用，主进程只负责 MCP 参数校验、session_id 解析、worker 调度、响应组装和日志；worker 请求超时、心跳失败或 Pipe 断开时，只杀掉对应 worker，下一次调用按重启限流重新拉起。

调试启动按钮/FKey 仍使用 `oneshot` worker：请求派发后允许 worker 独立完成或被超时杀掉，避免占用主 session 的 COM 通道。项目不再提供 `legacy` 主进程 COM fallback。

### 响应准则

工具优先返回结构化内容，建议复用 [handle/response.go](/D:/sap/myproject/mcp-gui/handle/response.go)、[handle/session_helpers.go](/D:/sap/myproject/mcp-gui/handle/session_helpers.go) 和 [handle/worker_dispatch.go](/D:/sap/myproject/mcp-gui/handle/worker_dispatch.go) 中的辅助函数：

- `SuccessResponse`
- `ErrorResponse`
- `JSONResponse`
- `TextResponse`

### 探针脚本

`explore/` 存放开发期 SAP GUI/ABAP Debugger 探针脚本，用于人工比对 Python COM 枚举结果和 Go worker 行为。它不是运行时依赖，脚本输出日志和 `__pycache__` 保持忽略状态，不应作为交付产物提交。

## 相关文件

- [AGENTS.md](/D:/sap/myproject/mcp-gui/AGENTS.md)
- [CLAUDE.md](/D:/sap/myproject/mcp-gui/CLAUDE.md)
- [SDK_README.md](/D:/sap/myproject/mcp-gui/SDK_README.md)
- [sap_gui_scripting_api8.00PL08.txt](/D:/sap/myproject/mcp-gui/sap_gui_scripting_api8.00PL08.txt)

## 依赖

- `github.com/mark3labs/mcp-go`
- `github.com/go-ole/go-ole`
- `golang.org/x/sys`
- `gopkg.in/natefinch/lumberjack.v2`
- `gopkg.in/yaml.v3`

## Star History

<a href="https://www.star-history.com/?repos=Awuqing%2FBackupX&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=fengjicheng/mcp-gui&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=fengjicheng/mcp-gui&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=fengjicheng/mcp-gui&type=date&legend=top-left" />
 </picture>
</a>
