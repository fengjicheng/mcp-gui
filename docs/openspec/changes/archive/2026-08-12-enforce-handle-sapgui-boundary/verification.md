# enforce-handle-sapgui-boundary 验收证据

本文件随实施逐层追加事实。所有扫描均记录实际命令、退出码与命中摘要。
基线阶段的命中是**待迁移清单**，不是失败。

## 0. 实施前基线

- plan base-ref：`fcc090edec88da6498eb84caecd87aba4ed74ec7`
- 基线实测时 HEAD：`5368955`（`docs: add revised handle boundary plan`）
- 工作区隔离：`isolation=current`，绑定分支 `main`
- 执行方式：`executing-plans`；`tdd_mode=direct`（本项目禁止新增或运行测试）

### 0.1 基线构建

```bash
go build ./...
```

退出码 `0`，无输出。改动前基线可构建。

### 0.2 扫描 A：handle 中的 utils 低层 COM helper

```bash
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
```

退出码 `0`，命中 **9 处**（计划文本估计为 10 处，实测 9 处）：

| # | 位置 | 调用 | 归属任务 |
|---|---|---|---|
| 1 | `debugger_worker_context.go:77` | `GetStringProperty(component.Ref(), "Text")` | Task 1 |
| 2 | `debugger_worker_context.go:81` | `GetStringProperty(component.Ref(), "Tooltip")` | Task 1 |
| 3 | `worker_grid_direct.go:442` | `GetComManager()`（`getComponentText` 内） | Task 1 |
| 4 | `worker_grid_direct.go:452` | `GetComManager()`（`getComponentTooltip` 内） | Task 1 |
| 5 | `worker_press_direct.go:232` | `CallVoidMethod(comp.Ref(), "SetFocus")` | Task 1 |
| 6 | `worker_press_direct.go:251` | `PutVoidProperty(comp.Ref(), "CaretPosition", position)` | Task 1 |
| 7 | `worker_press_direct.go:519` | `GetStringProperty(comp.Ref(), "Text")` | Task 1 |
| 8 | `worker_press_direct.go:538` | `GetStringProperty(comp.Ref(), "Text")` | Task 1 |
| 9 | `worker_dispatch.go:531` | `GetComManager().TaskTimeout()` | Task 4 |

### 0.3 扫描 B：locator 拼装、StrictCollection 与 go-ole

```bash
rg -n 'NewComLocatorByIDWithContext|StrictCollectionCount|StrictCollectionElementAt|oleutil|\*ole\.IDispatch' handle
```

退出码 `0`，命中 **10 处**：

| 类别 | 位置 | 归属任务 |
|---|---|---|
| locator 拼装点 1/2 | `login_session.go:493` | Task 4 |
| locator 拼装点 2/2 | `pipe_worker_windows.go:2406` | Task 4 |
| oleutil import | `pipe_worker_windows.go:30` | Task 5 |
| no-reenter 注释 | `pipe_worker_windows.go:2359` | Task 5 |
| `*ole.IDispatch` 断言 | `pipe_worker_windows.go:2371` | Task 5 |
| `oleutil.GetProperty(disp, "Id")` | `pipe_worker_windows.go:2372` | Task 5 |
| `StrictCollectionCount`（connections） | `pipe_worker_windows.go:2515` | Task 3 |
| `StrictCollectionElementAt`（connections） | `pipe_worker_windows.go:2520` | Task 3 |
| `StrictCollectionCount`（sessions） | `pipe_worker_windows.go:2536` | Task 3 |
| `StrictCollectionElementAt`（sessions） | `pipe_worker_windows.go:2545` | Task 3 |

合计：2 个 locator 拼装点、4 个 StrictCollection 调用点、1 个 oleutil 事件 sink。与设计文档描述一致。

### 0.4 基线核对得到的计划偏差

实施前对计划技术前提逐项核对，结论如下。

**已验证成立的前提：**

- `sapgui.NewGuiVComponentFromComponent(*GuiComponent) *GuiVComponent` 存在（`sapgui/GuiVComponent.go:17`）。
- `(*GuiComponent).ToSpecificType() interface{}` 存在（`sapgui/GuiComponent.go:1205`），经 `CreateComponent` 工厂返回。
- 工厂对 `GuiTextField`/`GuiCTextField`/`GuiPasswordField`/`GuiLabel` 均返回**指针**
  （`sapgui/GuiComponentFactory.go:49,53,82,94`），因此 `caretPositionSetter` 类型断言可成立。
- `SetCaretPosition(int) error` 定义于 `GuiLabel`、`GuiPasswordField`、`GuiTextField`；
  `GuiCTextField` 嵌入 `GuiTextField`，经方法提升获得该方法，无需额外定义。
- `rawPropertyString` 位于 `utils/com_conversion.go:23`，该文件带 `//go:build windows`，
  与 Task 5 新建的 Windows-only `utils/session_event_windows.go` 处于同一构建约束下。
- `GuiComponentCollection.Count/Length` 当前为单返回值 `int32`（`sapgui/GuiComponentCollection.go:30,39`），
  符合 Task 2 的收紧前提。

**与计划文本不符、已按实测修正的点：**

1. 计划称扫描 A 有「10 个低层调用点」，实测为 **9 处**（明细见 0.2）。
2. tasks.md 2.4 将 `debugger_row_control.go` 列为待迁移文件，但实测该文件**已合规**：
   `debugger_row_control.go:524,591` 已使用 `visual.SetText(value)` 与 `visual.Text()` 等
   sapgui 文档化方法，不存在 `comp.Ref()` 裸读取。该文件本 change 无需改动。
3. `worker_grid_direct.go` 的两处 `GetComManager()` 位于 `getComponentText`/`getComponentTooltip`
   内部，其调用点仅 `worker_grid_direct.go:368,370`，随 Task 1 Step 2 一并消除。

## 1. Task 1：组件语义回归 sapgui

提交：`4b189fa refactor: route component semantics through sapgui`

- 新增 `handle/worker_component_observe.go`，集中 `componentTextBestEffort` /
  `componentTooltipBestEffort`，读取失败记 Debug 日志并返回空串。
- `setFocusDirect` 改用 `GuiVComponent.SetFocus()`。
- `setCaretPositionDirect` 改用未导出接口 `caretPositionSetter`，经
  `comp.ToSpecificType()` 类型断言派发；不支持的类型返回明确错误，已删除
  `PutVoidProperty` 路径，未向 `GuiVComponent` 添加 `SetCaretPosition`。
- `snapshotActiveWindow`、`snapshotActiveWindows`、`observeDebuggerComponent`
  改用集中 helper，`strings.TrimSpace` 与 best-effort 降级语义保持不变。
- `handle/worker_press_direct.go` 已不再 import `utils`。

任务后扫描：

```bash
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
```

退出码 `0`，仅剩 1 处：`worker_dispatch.go:531` 的 `GetComManager().TaskTimeout()`，
属 Task 4 范围，与计划 Task 1 Step 6 的预期一致。

门禁：`go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...` 退出码均为 `0`。

## 2. Task 2：GuiComponentCollection 严格错误语义

- `Count()`/`Length()` 改为 `(int32, error)`，经 `utils.GetInt32Property` 读取，
  并对读取失败与负数值分别给出上下文。
- `ElementAt`/`Item` 先传播 Count error；已删除 `count > 0` 前置条件，
  空集合的 index 0 现在明确判定为越界。`Item` 仅在 index 为 `int` 时做范围检查，
  Variant index 行为不变。

跟随修改的调用方（编译器定位，共 19 个文件）：

| 层 | 文件 | 处理方式 |
|---|---|---|
| sapgui | `GuiApplication.go` | `connectionCount()` 改为 `(int32, error)`；两个 `OpenConnection*` 在调用 COM open 前传播；`connectionAfterOpen` 将 count error 记入 `lastErr` 并继续 200ms 轮询 |
| sapgui | `GuiConnection.go` | `CreateSession` 经现有 error 通道传播 |
| sapgui | `GuiContainer.go` | `GetAllChildren` 经现有 error 通道传播 |
| sapgui | `GuiMenu.go` | `GetChildren` 经现有 error 通道传播 |
| sapgui | `GuiTabStrip.go` | `Tabs`/`TabCount`/`GetTabByIndex` 三处均经 error 通道传播 |
| handle | `debugger_worker_actions.go`、`element_handlers.go`(buildGuiTree)、`inspect_handlers.go`、`pipe_worker_windows.go`(3 处)、`worker_grid_direct.go`、`sen_command_handlers.go` | 有 error 返回通道者直接传播，沿用各自既有错误前缀 |
| handle | `action_dispatch.go`、`menu_handlers.go`、`session_routing.go`(2 处)、`worker_abap_editor_direct.go`、`element_handlers.go`(ChildrenCount) | best-effort 路径使用命名 `countErr`，记 Warn/Debug 日志或写入既有 `ChildrenError` 字段，返回该路径原有空结果 |
| handle | `login_session.go` | 轮询循环内记入 `lastErr` 并继续 |
| examples | `basic/login_helper.go`、`simple/login_helper.go` | 在 no-session 判断前传播 |

引用释放核对：`session_routing.go` 与 `pipe_worker_windows.go` 的 count 失败分支
均在 `continue` 前显式释放 `sessionsColl`/`sessions` 与 `connComp`，与循环末尾的
既有释放路径一致，未引入泄漏或重复释放。

未改签名的集合（计划明确不扩大其 API）：`GuiCollection.Count() (int, error)`、
`GuiTableColumn`、`GuiTableRow`。全仓 `.Count()/.Length()` 审计中仅剩三处 `_` 丢弃
error —— `table_handlers.go:24`、`worker_table_direct.go:158`、`worker_grid_direct.go:250` ——
经核实其接收者均为 `*GuiCollection`（`table.Columns()`、`grid.ColumnOrder()` 返回类型），
**本 change 未修改该签名**，属既存行为，不在「受影响调用点」范围内。本 change 新增或
修改的 `GuiComponentCollection.Count/Length` 调用点无一使用 `_` 丢弃 error。

门禁：`go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...` 退出码均为 `0`。

## 3. Task 3：统一 session 枚举并删除 StrictCollection workaround

`workerDetectSessions` 改用文档化集合 API：

- connection 计数改用 `connections.Count()`；失败时把 `connectionCount` 置 0 并记
  `count_connections` issue，保留原有 best-effort topology 语义。
- connection 元素改用 `connections.ElementAt(connIndex)`；失败记 `resolve_connection` 并继续。
  成功后经 `sapgui.NewGuiConnectionFromRef(connectionComponent.Ref())` 包装，随即
  `connectionComponent.Release()`（与 `discoverWorkerSessionID` 既有模式一致）。
- session 计数改用 `sessionCollection.Count()`，元素改用 `sessionCollection.ElementAt`。
  ElementAt 仅用于确认目标存在，返回的 component 立即 Release；`session_id` 仍由
  connection/session index 生成，未新增 COM Id 读取。
- 引用释放核对：connection、sessionCollection、component 在每条 continue/error 分支
  各释放一次，循环内没有累积 defer。

删除 `utils.StrictCollectionCount` 与 `utils.StrictCollectionElementAt`。
后者的原注释已自述其存在理由是「绕开 error-collapsing 的 Count 签名」——该前提被
Task 2 消除，因此两个 workaround 一并删除，相关注释同时移除。

```bash
rg -n 'StrictCollectionCount|StrictCollectionElementAt' --glob '*.go'
```

删除后零命中。`ComManager.getPropertyInt32` 未因此成为孤儿：它仍是
`utils.GetInt32Property`（新的严格 Count 所用入口）的实现。

**返回契约人工核对**：`workerDetectSessions` 返回的 8 个字段
（`connection_count`、`connections_scanned_count`、`session_count`、`sessions`、
`topology_complete`、`scan_issues`、`active_session_id`、`active_session_observed_at`）
名称、类型与语义均未改变；issue 的 `phase` 取值集合亦未变更。

门禁：`go fmt ./...`（重排 `utils/com_session_probe.go`）、`git diff --check`、
`go build ./...`、`go vet ./...` 退出码均为 `0`。

## 4. Task 4：收敛 worker runtime helper 与 locator 拼装

- `utils/commanager.go` 增加包级 `COMTaskTimeout() time.Duration`，紧邻 `GetComManager`。
  `ComManager.TaskTimeout/SetTaskTimeout` 与内部锁语义未改动。
- `handle/worker_dispatch.go` 的 `pipeWorkerBusyProbeDeadline` 改为
  `utils.COMTaskTimeout() + busyProbeTransportMargin`，handle 不再取得 manager 单例。
- 新增 `handle/worker_session_locator.go`，其中 `newWorkerGuiSession` 是 worker 侧
  唯一的 `/app/` locator 拼装点。
- `workerServerSession` 在既有 `parseSessionID` / index 验证后调用 helper，
  仍返回 `ref`；`waitForLoginSessionFromConn` 在既有 Id / canonical ref 验证后调用
  helper，失败写入 `lastErr` 并按既有 300ms 节奏继续轮询。

**helper 语义核对（tasks 4.4）**：`newWorkerGuiSession` 不解析也不改写
connection/session index（ref 仍由调用方的 `sessionIDFromIndexes` /
`sessionIDFromID` 生成），不缓存 locator，返回的 `*sapgui.GuiSession` 由调用方
按原有方式 Release，引用所有权未变。新增的三类错误（缺少执行上下文、ref 为空、
wrapper 为 nil）均发生在原先未覆盖或原先直接返回 nil 的路径上，未替换任何既有错误上下文。

**边界扫描**：

```bash
rg -n 'GetComManager\(\)|NewComLocatorByIDWithContext' handle
```

`GetComManager()` 零命中；`NewComLocatorByIDWithContext` 仅命中
`worker_session_locator.go:25` 一处，与计划预期一致。

**tasks 4.1 核对**：handle 仍直接使用 utils 的高层运行时 API
（`ComExecutionContext`、Busy/Identity probe、进程与 Landscape、连接串校验、
`VariantValueToString`），本 change 未在 `sapgui` 中新增任何运行时、环境、probe、
timeout 或 locator 门面。

门禁：`go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...` 退出码均为 `0`。

## 5. Task 5：封装事件 borrowed dispatch，移除 handle go-ole

新增 Windows-only 的 `utils/session_event_windows.go`，提供
`SessionIDFromEventArgs(args []interface{}) string`：只接受 `args[0]` 中的
borrowed dispatch，经 `rawPropertyString` 同步读取 `Id`。

**no-reenter 与所有权核对（tasks 5.2）**：helper 不 Release dispatch（其所有权属
COM callback）；VARIANT 由 `rawPropertyString` 内部 `defer res.Clear()` 清理；
不调度 STA task、不做二次组件查找、不遍历父链、不写属性。

`adviseWorkerEventSink` 的手写 ole 分支替换为单行 `utils.SessionIDFromEventArgs(args)`。
事件日志、registry add/remove、notification 类型与 `normalizeEventSessionID`
行为均未改变；no-reenter 注释更新为「经 utils 同步只读 borrowed Session.Id」。
`handle/pipe_worker_windows.go` 已删除 `go-ole` 与 `oleutil` 两个 import。

**行为差异（改进，非回归）**：原实现用 `fmt.Sprint(v.Value())` 转换。当 `Id` 返回
VT_NULL/VT_EMPTY 时，`fmt.Sprint(nil)` 会产出字面量字符串 `"<nil>"` 并被当作
session_id 使用；新实现在该情形返回空串，符合设计中「读取失败沿用现有空字符串行为，
使事件注册表忽略无法识别的 session」的约定。BSTR 正常路径两者结果一致，
且新路径额外具备 BSTR 兜底解码。

**边界扫描**：

```bash
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle
rg -n 'GetComManager|FindById|PutProperty|CallMethod' utils/session_event_windows.go
```

两条均零命中（退出码 `1`）。注：为使第二条扫描成为可信信号，helper 的注释措辞已避免
字面包含上述标识符，否则注释本身会造成误报。

门禁：`go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...` 退出码均为 `0`。

## 6. 最终边界验收

### 6.1 变更文件清单

相对 base-ref `fcc090e`，共 31 个文件（其中源码 25 个）。

**源码 — handle（16）**：`action_dispatch.go`、`debugger_worker_actions.go`、
`debugger_worker_context.go`、`element_handlers.go`、`inspect_handlers.go`、
`login_session.go`、`menu_handlers.go`、`pipe_worker_windows.go`、
`sen_command_handlers.go`、`session_routing.go`、`worker_abap_editor_direct.go`、
`worker_component_observe.go`(新增)、`worker_dispatch.go`、`worker_grid_direct.go`、
`worker_press_direct.go`、`worker_session_locator.go`(新增)

**源码 — sapgui（6）**：`GuiApplication.go`、`GuiComponentCollection.go`、
`GuiConnection.go`、`GuiContainer.go`、`GuiMenu.go`、`GuiTabStrip.go`

**源码 — utils（3）**：`com_session_probe.go`、`commanager.go`、
`session_event_windows.go`(新增)

**源码 — examples（2）**：`basic/login_helper.go`、`simple/login_helper.go`

**文档与状态（6）**：change 目录的 `tasks.md`、`verification.md`、`.comet.yaml`、
`.comet/run-state.json`、`.comet/trajectory.jsonl`，以及实施计划文件。

`debugger_row_control.go` 经基线核对已合规（见 0.4），本 change 未改动。

### 6.2 最终边界扫描

```bash
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle          # 退出码 1，零命中
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle  # 退出码 1，零命中
rg -n 'NewComLocatorByIDWithContext' handle                                # 退出码 0，仅 worker_session_locator.go:25
rg -n 'StrictCollectionCount|StrictCollectionElementAt' handle utils        # 退出码 1，零命中
```

四条结果与设计文档第 8 节的预期完全一致：零命中、零命中、唯一私有 locator helper、零命中。

### 6.3 sapgui 无新增门面

```bash
git diff --name-only fcc090edec88da6498eb84caecd87aba4ed74ec7 -- sapgui
```

输出仅 6 个文档化组件/集合文件（见 6.1）。**未出现** `com_execution.go`、
`session_probe.go`、`process.go`、`com_runtime.go`、`session_event.go`
或任何对应的别名 / 转发符号。本 change 在 sapgui 中新增或修改的成员
（`GuiComponentCollection.Count/Length` 的错误语义、既有 `GuiVComponent.SetFocus/Text/Tooltip`
与具体类型 `SetCaretPosition` 的使用）均可在
`sap_gui_scripting_api8.00PL08.txt` 中找到对应对象成员。

### 6.4 最终工程门禁

| 命令 | 退出码 |
|---|---|
| `go fmt ./...` | 0（无待格式化文件） |
| `git diff --check` | 0 |
| `go build ./...` | 0 |
| `go vet ./...` | 0 |
| `go build -o sap-gui-mcp.exe` | 0（产出 14,285,312 字节） |
| `git status --short` | 0（工作区干净） |

按项目规则未新增、未运行任何测试：

```bash
git diff --name-only fcc090edec88da6498eb84caecd87aba4ed74ec7 | grep '_test\.go'
```

退出码 `1`，零命中。

### 6.5 功能契约人工核对

| 契约 | 结论 |
|---|---|
| MCP tool 注册名与参数 schema | 未改动（`tools_register.go` 不在变更清单内） |
| pipe worker 请求/响应 JSON 字段 | 未改动（`pipe_worker_protocol.go` 不在变更清单内） |
| `workerDetectSessions` topology 返回 | 8 个字段名称、类型、语义均未变（见 §3） |
| coordinator session preflight 与 worker 调度 | 未改动；`worker_dispatch.go` 仅把 timeout 读取换成 `utils.COMTaskTimeout()`，数值来源同一 |
| login/session 选择路径 | `waitForLoginSessionFromConn` 的 Id/canonical ref 验证与 300ms 轮询节奏保持不变 |
| 事件 push notification 协议 | 通知类型与 `normalizeEventSessionID` 未变 |
| coordinator / worker 进程边界 | 未改动；本 change 未让 coordinator 新增任何 SAP GUI COM 调用 |

**有意改变的行为**（与设计第 7 节「允许改变」一致）：

1. 原本被吞掉的 `Count/Length` COM 失败改为显式错误或显式降级，不再伪装成空集合。
2. `CaretPosition` 对不支持的组件类型现在返回明确错误，而非发出无效 COM 写入。
3. 事件 `Id` 为 VT_NULL 时不再产出字面量 `"<nil>"` 作为 session_id（见 §5）。

### 6.6 未执行的验证（待验债务）

静态构建与扫描只能证明结构与编译一致性，**不能**替代运行时验证。本 change
**未执行**以下验证，相关风险按提案约定记录为待验债务，不作为交付门禁：

- **SAP 真机长会话**：未在真实 SAP 系统上进行长时间会话运行，未验证
  `GuiComponentCollection` 严格 Count 在长连接下的稳定性。
- **Busy / debugger handoff**：未验证 debugger 激活期间的组件快照
  （`observeDebuggerComponent` 的 Text/Tooltip 迁移）与 Busy 预检交互。
- **事件压力**：未对 `SessionIDFromEventArgs` 做高频 CreateSession/DestroySession
  事件压力测试，borrowed dispatch 的生命周期仅经代码审查与所有权推理确认，
  未经运行时压测。
- **Count 失败分支**：新增的 count error 降级路径（issue 记录、日志降级、轮询重试）
  均未在真实 COM 故障下触发验证。

因此本文件的结论应表述为「静态边界与编译一致性已验证」，**不得**表述为
「运行时已完全验证」。

### 6.7 代码审查门（review_mode=standard）的实际处置

本 change 的 `review_mode` 为 `standard`，要求在 build → verify 守卫前完成一次
覆盖整个 change 的轻量代码审查。**该自动代码审查未能执行**，如实记录如下：

- 已按 `requesting-code-review` 技能派发 `general-purpose` reviewer subagent，
  连续两次均在启动阶段因同一个 API 网关配置错误终止：
  `API Error: 400 {"error":"1m 上下文已经全量可用，请启用 1m 上下文后重试"}`。
- 该错误发生在 subagent 启动阶段，**不是**审查得出的结论；两次失败均未产生任何
  审查发现。第一次派发指定了 `model: opus`，第二次改为继承会话模型，错误相同，
  可判定为环境/网关侧配置问题，与审查内容无关。
- 已就此暂停并向用户提出三个选项（修复 API 后重试派发 / 改为主会话内联审查 /
  跳过并记录原因）。**用户明确指示继续推进**，因此本 change 在没有自动代码
  审查证据的情况下进入 verify 阶段。

`review_mode` 字段保留为 `standard`（未改写为 `off`），以免掩盖本 change 原本
要求的审查级别。因此本 change 的质量证据**仅由**以下构成，且不含独立审查视角：

- 工程门禁：`go fmt` / `git diff --check` / `go build` / `go vet` 全部退出码 0
- 四条边界扫描结果（见 6.2）
- 实施者自述的引用释放与功能契约人工核对（见 §3、§4、§5、6.5）

**遗留风险**：上述核对均由实施者本人完成，未经第三方视角复核。COM 引用所有权
（尤其是新增 error/continue 分支中的释放路径）与 best-effort 降级语义的等价性，
建议在后续任一时机补做一次独立代码审查。
