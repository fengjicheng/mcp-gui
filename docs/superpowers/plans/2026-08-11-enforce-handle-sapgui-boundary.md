---
change: enforce-handle-sapgui-boundary
design-doc: docs/superpowers/specs/2026-08-11-enforce-handle-sapgui-boundary-design.md
base-ref: fcc090edec88da6498eb84caecd87aba4ed74ec7
archived-with: 2026-08-12-enforce-handle-sapgui-boundary
---

# handle-sapgui 语义边界实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 保留 `handle -> utils` 的高层运行时依赖，同时清除 handle 对低层 COM 与 go-ole 的直接使用，使组件操作严格经过 SAP GUI Scripting API 8.00 PL08 对应的 `sapgui` 封装。

**Architecture:** `sapgui` 只承载文档化组件、集合、属性、方法和事件；`utils` 继续拥有 STA context、probe、环境、locator、VARIANT 和 borrowed dispatch 生命周期。迁移不创建任何 sapgui 门面，按组件语义、集合错误、session/locator、事件和最终门禁分层提交。

**Tech Stack:** Go 1.25.5、SAP GUI Scripting API 8.00 PL08、`github.com/go-ole/go-ole`（仅 utils/sapgui 内部）、PowerShell、CodeGraph、`rg`。

## Global Constraints

- `sapgui/*` 本 change 新增或修改的成员必须对应 `sap_gui_scripting_api8.00PL08.txt`；禁止执行上下文、probe、环境、timeout、VARIANT、locator 或事件参数门面。
- `handle` 可以直接使用 utils 的高层运行时 API，但禁止 `utils.Get*Property`、`Put*Property`、`Call*Method`、`GetComManager`、go-ole、oleutil 和 `comp.Ref()` 后接低层 COM helper。
- coordinator 不直接初始化或调用 SAP GUI COM；源码修改仅影响 worker 路径和 sapgui/utils 所有者实现。
- 可以调整 handle 私有函数签名；不得保留旧签名兼容层或 fallback。
- MCP tool 名、参数 schema、pipe 请求/响应字段、成功结果和外层错误上下文保持一致。
- `GuiComponentCollection.Count/Length` 收紧为 `(int32, error)`；禁止匿名丢弃其 error。
- 禁止新增或运行测试。每个任务使用 `go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...` 验证。
- 每个任务完成验证后单独提交；最终统一推送。

---

## 文件职责

| 文件 | 职责 | 本 change 的改动 |
|---|---|---|
| `handle/worker_press_direct.go` | 通用组件动作与窗口快照 | SetFocus、CaretPosition、窗口 Text 进入 sapgui |
| `handle/worker_component_observe.go` | 通用 best-effort 组件观察 | 新建并集中 Text/Tooltip 读取 |
| `handle/worker_grid_direct.go` | grid worker | 删除 manager/raw property 读取，保留 Variant 转换 |
| `handle/debugger_worker_context.go` | debugger 组件快照 | Text/Tooltip 进入 sapgui，保持 best-effort |
| `sapgui/GuiComponentCollection.go` | 文档化组件集合 | Count/Length error 与索引传播 |
| `sapgui/GuiApplication.go`、`GuiConnection.go`、`GuiContainer.go`、`GuiMenu.go`、`GuiTabStrip.go` | 集合消费方 | 跟随严格 Count 签名 |
| `handle/` 与 `examples/` 的 GuiComponentCollection 调用方 | 业务消费方 | 显式传播或记录 Count error |
| `handle/pipe_worker_windows.go` | session 枚举与事件 sink | 使用严格集合、集中 locator、utils event helper |
| `handle/login_session.go` | 登录 session 发现 | 使用严格 Count 与集中 locator helper |
| `handle/worker_session_locator.go` | worker 私有 session locator 组装 | 新建，唯一 `/app/` locator 拼装点 |
| `utils/commanager.go` | STA manager 与 task timeout | 增加包级只读 timeout API |
| `utils/session_event_windows.go` | borrowed event dispatch 解码 | 新建 Windows-only no-reenter helper |
| `utils/com_session_probe.go` | session probe | 删除无调用方的 StrictCollection workaround |
| `docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md` | 验收证据 | 新建并随任务追加事实 |

---

### Task 1: 建立基线并迁移组件语义

**Files:**
- Create: `docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md`
- Create: `handle/worker_component_observe.go`
- Modify: `handle/worker_press_direct.go`
- Modify: `handle/worker_grid_direct.go`
- Modify: `handle/debugger_worker_context.go`

**Interfaces:**
- Consumes: `sapgui.NewGuiVComponentFromComponent(*GuiComponent)`、`GuiVComponent.SetFocus/Text/Tooltip`、现有具体类型 `SetCaretPosition(int) error`
- Produces: `componentTextBestEffort(*sapgui.GuiComponent) string`、`componentTooltipBestEffort(*sapgui.GuiComponent) string`、handle 私有 `caretPositionSetter`

- [x] **Step 1: 记录实施前基线**

在 `verification.md` 写入 base ref、当前 10 个低层调用点、2 个 locator 拼装点、4 个 StrictCollection 调用点和 1 个 oleutil sink。使用：

```powershell
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
rg -n 'NewComLocatorByIDWithContext|StrictCollectionCount|StrictCollectionElementAt|oleutil|\*ole\.IDispatch' handle
go build ./...
```

记录命令、退出码和命中摘要，不把基线命中写成失败。

- [x] **Step 2: 收敛 best-effort Text/Tooltip helper**

从 `worker_grid_direct.go` 删除 `getComponentText/getComponentTooltip`，在 `worker_component_observe.go` 集中实现 sapgui 文档属性读取：

```go
package handle

import (
    "log/slog"

    "sap-gui-mcp/sapgui"
)

func componentTextBestEffort(comp *sapgui.GuiComponent) string {
    if comp == nil {
        return ""
    }
    text, err := sapgui.NewGuiVComponentFromComponent(comp).Text()
    if err != nil {
        slog.Debug("read SAP GUI component text failed", "error", err)
        return ""
    }
    return text
}

func componentTooltipBestEffort(comp *sapgui.GuiComponent) string {
    if comp == nil {
        return ""
    }
    tooltip, err := sapgui.NewGuiVComponentFromComponent(comp).Tooltip()
    if err != nil {
        slog.Debug("read SAP GUI component tooltip failed", "error", err)
        return ""
    }
    return tooltip
}
```

同 package 的 debugger/window snapshot 复用这两个 helper；不创建 sapgui 转发函数。

- [x] **Step 3: 迁移 SetFocus**

`setFocusDirect` 保留现有查找、Release、日志和错误前缀，仅替换调用：

```go
visual := sapgui.NewGuiVComponentFromComponent(comp)
if err := visual.SetFocus(); err != nil {
    return fmt.Errorf("SetFocus on %s: %w", elementID, err)
}
```

删除该路径的 `utils.CallVoidMethod(comp.Ref(), "SetFocus")`。

- [x] **Step 4: 迁移 CaretPosition**

在 `worker_press_direct.go` 定义未导出接口：

```go
type caretPositionSetter interface {
    SetCaretPosition(int) error
}
```

`setCaretPositionDirect` 使用：

```go
setter, ok := comp.ToSpecificType().(caretPositionSetter)
if !ok {
    return fmt.Errorf("set caret position for %s: component type %s does not support CaretPosition", elementID, comp.Type())
}
if err := setter.SetCaretPosition(position); err != nil {
    return fmt.Errorf("set caret position for %s: %w", elementID, err)
}
```

不得修改 `sapgui/GuiVComponent.go`，不得保留 PutProperty fallback。

- [x] **Step 5: 迁移窗口和 debugger 快照**

用 `componentTextBestEffort` 替换 `snapshotActiveWindow`、`snapshotActiveWindows`、`observeDebuggerComponent` 的 Text 读取；Tooltip 使用 `componentTooltipBestEffort`。保留 `debuggerShouldReadText/Tooltip` 条件和 TrimSpace 行为。

- [x] **Step 6: 验证低层组件 COM 已清除并提交**

```powershell
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
go fmt ./...
git diff --check
go build ./...
go vet ./...
git add handle/worker_component_observe.go handle/worker_press_direct.go handle/worker_grid_direct.go handle/debugger_worker_context.go docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md
git commit -m "refactor: route component semantics through sapgui"
```

扫描此时只允许 Task 4 尚未替换的 `worker_dispatch.go:GetComManager`；其他命中必须先修复。

---

### Task 2: 收紧 GuiComponentCollection 错误语义

**Files:**
- Modify: `sapgui/GuiComponentCollection.go`
- Modify: `sapgui/GuiApplication.go`
- Modify: `sapgui/GuiConnection.go`
- Modify: `sapgui/GuiContainer.go`
- Modify: `sapgui/GuiMenu.go`
- Modify: `sapgui/GuiTabStrip.go`
- Modify: `handle/action_dispatch.go`
- Modify: `handle/debugger_worker_actions.go`
- Modify: `handle/element_handlers.go`
- Modify: `handle/inspect_handlers.go`
- Modify: `handle/login_session.go`
- Modify: `handle/menu_handlers.go`
- Modify: `handle/pipe_worker_windows.go`
- Modify: `handle/sen_command_handlers.go`
- Modify: `handle/session_routing.go`
- Modify: `handle/worker_abap_editor_direct.go`
- Modify: `handle/worker_grid_direct.go`
- Modify: `examples/basic/login_helper.go`
- Modify: `examples/simple/login_helper.go`

**Interfaces:**
- Produces: `GuiComponentCollection.Count() (int32, error)`、`Length() (int32, error)`；`ElementAt/Item` 传播 Count error
- Does not change: `GuiCollection.Count()`、`GuiTableColumn.Count()`、`GuiTableRow.Count()`

- [x] **Step 1: 实现严格 Count/Length**

`sapgui/GuiComponentCollection.go`：

```go
func (c *GuiComponentCollection) Count() (int32, error) {
    count, err := utils.GetInt32Property(c.comObj, "Count")
    if err != nil {
        return 0, fmt.Errorf("read component collection Count: %w", err)
    }
    if count < 0 {
        return 0, fmt.Errorf("component collection Count is negative: %d", count)
    }
    return count, nil
}

func (c *GuiComponentCollection) Length() (int32, error) {
    length, err := utils.GetInt32Property(c.comObj, "Length")
    if err != nil {
        return 0, fmt.Errorf("read component collection Length: %w", err)
    }
    if length < 0 {
        return 0, fmt.Errorf("component collection Length is negative: %d", length)
    }
    return length, nil
}
```

- [x] **Step 2: 让 ElementAt/Item 传播 Count error**

两个方法在范围检查前读取 `count, err := c.Count()`；失败分别包裹 `ElementAt failed`/`Item failed`。删除 `count > 0` 条件，使 count=0 时 index 0 明确越界。`Item` 仅在 index 为 int 时做范围检查，保持 Variant index 行为。

- [x] **Step 3: 修正 sapgui 内部调用方**

按以下规则处理编译错误：

- `GuiApplication.connectionCount` 改为 `(int32, error)`；`OpenConnection*` 在调用 COM open 前传播 count error。
- `connectionAfterOpen` 每次读取 count error 时保存为 `lastErr` 并继续现有 200ms 轮询。
- `GuiConnection.CreateSession`、`GuiContainer.GetAllChildren`、`GuiMenu` 枚举、`GuiTabStrip` count/选择函数通过现有 error 返回通道传播。
- 不改 GuiCollection、GuiTableColumn、GuiTableRow 的签名。

- [x] **Step 4: 修正 handle 与 examples 调用方**

先运行 `go build ./...`，只处理 `GuiComponentCollection.Count/Length` 多返回值编译错误。

`waitForLoginSessionFromConn` 在现有轮询中使用：

```go
sessionCount, countErr := sessions.Count()
if countErr != nil {
    sessions.Release()
    lastErr = fmt.Errorf("count login sessions: %w", countErr)
    time.Sleep(300 * time.Millisecond)
    continue
}
```

两个 example 在 no-session 判断前传播错误：

```go
sessionCount, err := sessions.Count()
if err != nil {
    return nil, fmt.Errorf("count connection sessions: %w", err)
}
if sessionCount == 0 {
    return nil, fmt.Errorf("connection opened but no session is available")
}
```

`action_dispatch.go`、`element_handlers.go`、`menu_handlers.go` 等已有 error 返回通道的函数使用各自现有错误前缀包裹 Count error。`inspect_handlers.go` 和 debugger/window snapshot 等 best-effort 路径使用命名 `countErr`、记录 Debug/Warn，并返回该路径原有空结果。禁止 `count, _ :=`。

- [x] **Step 5: 全仓核对静态调用类型**

```powershell
rg -n '\.(Count|Length)\(\)' handle sapgui examples --glob '*.go'
go build ./...
```

逐项区分 GuiComponentCollection 与未改签名的 GuiCollection/GuiTableColumn/GuiTableRow。不得为统一风格扩大后者 API。

- [x] **Step 6: 验证并提交集合签名层**

```powershell
go fmt ./...
git diff --check
go build ./...
go vet ./...
git add sapgui/ handle/ examples/basic/login_helper.go examples/simple/login_helper.go
git commit -m "refactor: propagate component collection errors"
```

---

### Task 3: 统一 session 枚举并删除 StrictCollection workaround

**Files:**
- Modify: `handle/pipe_worker_windows.go`
- Modify: `utils/com_session_probe.go`

**Interfaces:**
- Consumes: Task 2 的 `GuiComponentCollection.Count/ElementAt`
- Removes: `utils.StrictCollectionCount`、`utils.StrictCollectionElementAt`

- [x] **Step 1: 改造 connection 枚举**

`workerDetectSessions` 继续保留 `issues` 和 best-effort topology 语义：

```go
connectionCount32, countErr := connections.Count()
connectionCount := int(connectionCount32)
if countErr != nil {
    connectionCount = 0
    addIssue("count_connections", -1, -1, countErr)
}
```

循环内用 `connections.ElementAt(connIndex)`；失败记录 `resolve_connection` 并继续。成功后用现有 `sapgui.NewGuiConnectionFromRef(connectionComponent.Ref())` 包装，并及时 `connectionComponent.Release()`；保持 wrapper locator 可重放语义。

- [x] **Step 2: 改造 session 枚举**

用 `sessionCollection.Count()` 取得 sessionCount。ElementAt 成功仅用于验证目标存在，立即 Release 返回的 component；保持 session id 由 connection/session index 生成，不新增 COM Id 读取。

确保 connection、sessionCollection、component 在全部 continue/error 分支释放一次；不得 defer 在循环内累积。

- [x] **Step 3: 删除 StrictCollection helper**

确认全仓无调用后，从 `utils/com_session_probe.go` 删除两个函数及描述旧 Count 限制的注释：

```powershell
rg -n 'StrictCollectionCount|StrictCollectionElementAt' --glob '*.go'
```

- [x] **Step 4: 验证 topology 返回契约并提交**

人工对照保持字段：`connection_count`、`connections_scanned_count`、`session_count`、`sessions`、`topology_complete`、`scan_issues`、active session 字段。

```powershell
go fmt ./...
git diff --check
go build ./...
go vet ./...
git add handle/pipe_worker_windows.go utils/com_session_probe.go
git commit -m "refactor: unify worker session enumeration"
```

---

### Task 4: 收敛 worker runtime helper 与 locator 拼装

**Files:**
- Modify: `utils/commanager.go`
- Modify: `handle/worker_dispatch.go`
- Create: `handle/worker_session_locator.go`
- Modify: `handle/pipe_worker_windows.go`
- Modify: `handle/login_session.go`

**Interfaces:**
- Produces: `utils.COMTaskTimeout() time.Duration`
- Produces: `newWorkerGuiSession(execution *utils.ComExecutionContext, ref string) (*sapgui.GuiSession, error)`

- [x] **Step 1: 增加 owner-package timeout API**

紧邻 `GetComManager` 增加：

```go
// COMTaskTimeout returns the configured timeout for a single STA COM task.
func COMTaskTimeout() time.Duration {
    return GetComManager().TaskTimeout()
}
```

不改 `ComManager.TaskTimeout/SetTaskTimeout` 和内部锁语义。

- [x] **Step 2: 移除 handle 对 manager 单例的获取**

`pipeWorkerBusyProbeDeadline` 改为：

```go
return utils.COMTaskTimeout() + busyProbeTransportMargin
```

- [x] **Step 3: 新增唯一 locator 拼装 helper**

`handle/worker_session_locator.go`：

```go
package handle

import (
    "errors"
    "strings"

    "sap-gui-mcp/sapgui"
    "sap-gui-mcp/utils"
)

func newWorkerGuiSession(execution *utils.ComExecutionContext, ref string) (*sapgui.GuiSession, error) {
    if execution == nil || execution.Context == nil {
        return nil, errors.New("worker request is missing COM execution context")
    }
    ref = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ref), "/app/"))
    if ref == "" {
        return nil, errors.New("worker session reference is empty")
    }
    locator := utils.NewComLocatorByIDWithContext("/app/"+ref, execution)
    session := sapgui.NewGuiSessionFromRef(locator)
    if session == nil {
        return nil, errors.New("worker session locator could not be wrapped")
    }
    return session, nil
}
```

该 helper 不解析或改写 connection/session index，不缓存 locator。

- [x] **Step 4: 替换两个 locator 拼装点**

- `workerServerSession` 在现有 parse/index 验证后调用 helper，并保留 `ref` 返回值。
- `waitForLoginSessionFromConn` 在已有 Id/canonical ref 验证后调用 helper；失败写入 lastErr 并继续轮询。

删除两个文件内直接 `NewComLocatorByIDWithContext("/app/"+ref, execution)`。

- [x] **Step 5: 验证唯一拼装点并提交**

```powershell
rg -n 'GetComManager\(\)|NewComLocatorByIDWithContext' handle
go fmt ./...
git diff --check
go build ./...
go vet ./...
git add utils/commanager.go handle/worker_dispatch.go handle/worker_session_locator.go handle/pipe_worker_windows.go handle/login_session.go
git commit -m "refactor: centralize worker runtime access"
```

预期 `GetComManager()` 零命中，locator 只命中新 helper 一处。

---

### Task 5: 封装事件 borrowed dispatch 并移除 handle go-ole

**Files:**
- Create: `utils/session_event_windows.go`
- Modify: `handle/pipe_worker_windows.go`

**Interfaces:**
- Produces: `utils.SessionIDFromEventArgs(args []interface{}) string`

- [x] **Step 1: 实现 Windows-only no-reenter helper**

```go
//go:build windows
// +build windows

package utils

import "github.com/go-ole/go-ole"

// SessionIDFromEventArgs synchronously reads Id from the borrowed dispatch
// supplied to an SAP GUI application event callback.
func SessionIDFromEventArgs(args []interface{}) string {
    if len(args) == 0 {
        return ""
    }
    dispatch, ok := args[0].(*ole.IDispatch)
    if !ok || dispatch == nil {
        return ""
    }
    sessionID, err := rawPropertyString(dispatch, "Id")
    if err != nil {
        return ""
    }
    return sessionID
}
```

不得 Release dispatch；`rawPropertyString` 负责 Clear 自己创建的 VARIANT。不得调用 GetComManager、FindById 或写属性。

- [x] **Step 2: 简化 worker event handler**

将手写 ole 分支替换为：

```go
sessionID := utils.SessionIDFromEventArgs(args)
```

保留事件日志、registry add/remove、notification 类型和 normalize 行为。更新 no-reenter 注释为“经 utils 同步只读 borrowed Session.Id”。

- [x] **Step 3: 删除 handle go-ole import 并验证**

```powershell
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle
rg -n 'GetComManager|FindById|PutProperty|CallMethod' utils/session_event_windows.go
go fmt ./...
git diff --check
go build ./...
go vet ./...
git add utils/session_event_windows.go handle/pipe_worker_windows.go
git commit -m "refactor: isolate SAP event dispatch decoding"
```

两条扫描均期望零命中。

---

### Task 6: 完成边界验收与证据

**Files:**
- Modify: `docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md`
- Modify: `docs/openspec/changes/enforce-handle-sapgui-boundary/tasks.md`

**Interfaces:**
- Produces: 可审计的 build、vet、格式、依赖边界与待验债务记录

- [x] **Step 1: 执行最终边界扫描**

```powershell
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
rg -n 'NewComLocatorByIDWithContext' handle
rg -n 'StrictCollectionCount|StrictCollectionElementAt' handle utils
```

预期：第一、第二、第四条退出码 1 且无输出；第三条只命中 `worker_session_locator.go` 一处。

- [x] **Step 2: 核对 sapgui 没有新增门面**

```powershell
git diff --name-only fcc090edec88da6498eb84caecd87aba4ed74ec7 -- sapgui
```

只允许文档化组件/集合文件；不得出现 `com_execution.go`、`session_probe.go`、`process.go`、`com_runtime.go`、`session_event.go` 或对应别名/转发符号。

- [x] **Step 3: 运行最终工程门禁**

```powershell
go fmt ./...
git diff --check
go build ./...
go vet ./...
git status --short
```

不运行测试，不新增 `*_test.go`。

- [x] **Step 4: 完成 verification.md**

记录：变更文件、各扫描完整命令与结果摘要、fmt/diff/build/vet 退出码、功能契约人工核对。明确列出未执行 SAP 长会话、Busy/debugger handoff 和事件压力验证，禁止写成“运行时已完全验证”。

- [x] **Step 5: 勾选 tasks 并最终提交**

逐项对照实际 diff 和证据勾选 `tasks.md`；任何没有证据的任务保持未勾选。

```powershell
git add docs/openspec/changes/enforce-handle-sapgui-boundary/verification.md docs/openspec/changes/enforce-handle-sapgui-boundary/tasks.md
git commit -m "docs: record handle sapgui boundary verification"
git push
```

---

## Self-Review

1. **Spec coverage:** tasks 1-6 覆盖组件语义、严格集合、session 枚举、locator、timeout、事件 sink、静态门禁和证据；设计中的 handle 高层 utils 调用保持不动。
2. **No facade regression:** 计划不创建任何 sapgui 门面，不把 Variant、probe、execution、environment、timeout 或 event helper 放入 sapgui。
3. **Type consistency:** Count/Length 均为 `(int32, error)`；caret interface 与现有具体方法均为 `SetCaretPosition(int) error`；locator helper 和 event helper 签名在所有任务中一致。
4. **Redundancy:** StrictCollection 两个 workaround 被删除；两个 locator 拼装点合并；best-effort Text/Tooltip helper 在 handle package 内复用。
5. **Verification:** 没有测试任务；每层固定 fmt -> diff-check -> build -> vet，最终扫描区分“零命中退出码 1”和真正命令失败。
