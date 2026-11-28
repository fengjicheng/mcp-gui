# Comet Design Handoff

- Change: enforce-handle-sapgui-boundary
- Phase: design
- Mode: compact
- Context hash: 60d1bb2cc96c0fedf4b644d08b4ad5ac08dc6de84edecd8506c103a82cb0ca02

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/enforce-handle-sapgui-boundary/proposal.md

- Source: docs/openspec/changes/enforce-handle-sapgui-boundary/proposal.md
- Lines: 1-62
- SHA256: 98de4cce14b13f086cd658696155af0c567d2503a3115c4776667c581099b5ae

```md
## Why

`handle/` 是 MCP 工具的协调与 pipe-worker 调度层，按架构约定应只通过 `sapgui/*` 操作 SAP GUI 对象；`utils/*` 是 COM 基础设施，仅应由 `sapgui/*` 消费。现状审计显示该边界已被穿透：

- `handle/` 有 **11 个文件** import `sap-gui-mcp/utils`，约 **44 处** `utils.*` 调用点。
- 控件语义路径直接打穿封装：`utils.GetStringProperty` / `CallVoidMethod` / `PutVoidProperty` / `GetComManager().GetPropertyValue` / `VariantValueToString` 用于 Text、Tooltip、SetFocus、CaretPosition、Grid 单元格辅助等——而这些在 `sapgui` 已有或可补齐的类型方法（如 `GuiVComponent.Text/Tooltip/SetFocus`、`SetCaretPosition`、`GuiGridView.CellValue`）。
- 集合与定位也绕过 `sapgui`：`StrictCollectionCount` / `StrictCollectionElementAt`、`NewComLocatorByIDWithContext` 在 worker 枚举 connection/session 与 session 重建路径上直接使用。
- 基础设施同样从 `handle` 直连 `utils`：`ComExecutionContext` / `ComTaskPolicy*`、`ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID` / `SessionProbePhase*`、`IsSapGuiRunning` / `GetSapGuiExe` / `GetSapUILandscapeSystems` / `IsSAPConnectionStringValid`、`GetComManager().TaskTimeout`。
- 另有 **1 处 go-ole 直调**：`pipe_worker_windows.go` 事件 sink 回调内对 `*ole.IDispatch` 使用 `oleutil.GetProperty(..., "Id")`。

刚完成的 `refactor-utils-com-layer` 收敛了 `utils` 内部脚手架与 `sapgui` 调用形态，但**没有**收紧 `handle → utils` 边界；若不立刻硬化分层，后续 handler/worker 仍会继续绕开 `sapgui` 封装，使 COM 语义散落在调度层。

## What Changes

- **建立硬边界**：`handle/` **零** `sap-gui-mcp/utils` import，**零** `go-ole` / `oleutil` 直调。无运行时白名单例外。
- **控件语义上收**：所有 `comp.Ref()` + `utils.Get/Put/Call*` / `GetComManager` 属性读写改为 `sapgui` 类型方法；缺方法时在 `sapgui` 补齐（例如基类上的通用 Text/Tooltip/SetFocus、通用 Caret 写入、必要的 FromRef 工厂）。
- **集合/定位上收**：connection/session 枚举与 locator 重建改为 `GuiApplication` / `GuiConnection` / `GuiComponentCollection` / session 工厂等 `sapgui` API；禁止 `handle` 直接 `NewComLocator*`、`StrictCollection*`。
- **基础设施经 `sapgui` 再导出**：`ComExecutionContext`、`ComTaskPolicy*`、Busy/Identity 探针与 phase 错误类型、进程/Landscape/连接串工具、TaskTimeout 查询等，由 `sapgui` 提供薄转发或类型别名门面；`handle` 只依赖 `sapgui`。`utils` 仍实现细节，**仅** `sapgui`（及 `utils` 自身）可 import。
- **消除 go-ole 直调**：事件 sink 读 Session.Id 改为 `sapgui` 提供的安全读取路径（满足 no-reenter 约束的封装，实现可仍落在 `sapgui`/`utils`，但对 `handle` 不暴露 ole 类型）。
- **审计与验收**：以文件级 import 与符号级调用清单为基线；改完后 `handle` 不得再出现 `utils.` / `go-ole` / `oleutil`；`go build ./...`、`go vet ./...`、`go fmt ./...` 通过。

明确不做（非目标）：

- 不改变任何 MCP 工具的请求参数、响应结构或对外错误文案（可观测行为保持）。
- 不重构 `utils` 内部 STA/Busy 实现（本 change 只搬调用点与门面）。
- 不合并/重写业务 handler 逻辑，只做分层合规所需的机械迁移与必要的 `sapgui` API 补齐。
- 不新增测试文件（项目交付门禁为 build + 静态检查）。
- 不做真机 SAP 抽验门禁（与项目惯例一致；记为已知待验债务）。
- 不在本 change 引入自定义 `go vet`/CI grep 防回潮门禁（可后续单独 change）。

## Capabilities

### New Capabilities

无。本次不引入新 MCP 能力。

### Modified Capabilities

无。现有 4 个 spec（`alv-grid-operations`、`debugger-lifecycle`、`gui-data-export`、`session-state-reporting`）规定的是 MCP 可观测契约，均未要求 `handle` 可直连 `utils` 或 go-ole。本 change 只改变包依赖方向与调用形态，不改变这些契约。

因此本 change 为纯分层重构，`.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量。

## Impact

**直接改动（handle，约 11 文件）**：

| 类别 | 代表位置 | 迁移方向 |
|------|----------|----------|
| 控件属性/方法 | `worker_press_direct.go`、`worker_grid_direct.go`、`debugger_worker_context.go` | → `sapgui` 类型方法 |
| 集合/locator | `pipe_worker_windows.go`、`login_session.go` | → `sapgui` Application/Connection/Collection/Session 工厂 |
| 执行上下文/policy | `pipe_worker_protocol.go`、login/session worker 签名 | → `sapgui` 再导出类型与构造函数 |
| Busy/Identity 探针 | `pipe_worker_windows.go`、`pipe_worker_handlers.go` | → `sapgui` 探针门面 |
| 进程/Landscape | `session_handlers.go`、`get_system_search.go` | → `sapgui` 进程/配置门面 |
| go-ole | `pipe_worker_windows.go` sink | → `sapgui` 安全 Id 读取 |

**跟随改动（sapgui）**：为 `handle` 暴露的门面 API（类型别名/薄函数）+ 控件缺口补齐；`sapgui` 继续 import `utils`，依赖方向保持 `handle → sapgui → utils`。

**依赖约束**：`utils` **不得** import `sapgui`（现状已满足）；`handle` **不得** import `utils` 或 `go-ole`。

**风险**：基础设施类型迁到 `sapgui` 门面后，签名与 import 路径变更面广，漏改会导致编译失败（可接受，作为主要安全网）。事件 sink 的 no-reenter 路径若封装不当可能引入重入；需在 design 中固定“sink 回调只走已批准的只读 Id 封装”策略。

**验收**：`handle` 内 `rg 'sap-gui-mcp/utils|go-ole|oleutil'` 零命中；全量 `go build ./...` + `go vet ./...` + `go fmt ./...`；对照本 proposal 的违规清单逐项清零。

```

## docs/openspec/changes/enforce-handle-sapgui-boundary/design.md

- Source: docs/openspec/changes/enforce-handle-sapgui-boundary/design.md
- Lines: 1-215
- SHA256: 852e66be6787de1e1b091f2b5e0397b084a21c67f7c17d73a39963aa1fdef1ba

[TRUNCATED]

```md
## Context

见 `proposal.md` 的 Why / 违规清单。本 design 只回答 **如何** 把 `handle → utils|go-ole` 依赖清零，形成稳定的 `handle → sapgui → utils` 方向。

当前依赖：

```
handle ──┬──► sapgui ──► utils ──► go-ole
         └──► utils  (违规)
         └──► go-ole (违规，1 处 sink)
```

目标依赖：

```
handle ──► sapgui ──► utils ──► go-ole
```

约束（与仓库惯例一致）：

- 项目交付门禁是 `go build ./...` + `go vet ./...` + `go fmt ./...`，不新增测试文件。
- `utils` 不得 import `sapgui`（避免环）。
- Pure Coordinator：coordinator 侧 COM 白名单路径不因本 change 扩大；本 change 改的是**调用入口包名**，不是进程边界。
- 事件 sink 回调禁止重入复杂 COM 路径（现有注释：no-reenter 合规）。

基线（open 阶段审计，实现前复核）：

- `handle` import `utils`：11 文件；`utils.*` 调用约 44 处。
- `handle` import `go-ole`：仅 `pipe_worker_windows.go`。
- 违规大致分四桶：控件语义、集合/locator、执行上下文与探针、进程/Landscape。

## Goals / Non-Goals

**Goals:**

1. `handle` 编译单元零 `sap-gui-mcp/utils`、零 `go-ole`/`oleutil` 引用。
2. 控件与集合操作只经 `sapgui` 类型方法；基础设施经 `sapgui` 薄门面再导出。
3. 对外 MCP 可观测行为不变（参数/响应/错误文案）。
4. 迁移可分层提交：先门面，再控件，再集合/sink，最后清 import 与静态验收。

**Non-Goals:**

- 不改 `utils` STA/Busy 算法与引用计数策略。
- 不重写 handler 业务分支，不做“顺便重构”。
- 不引入 CI 自定义 linter（防回潮另开 change）。
- 不以真机 SAP 为门禁。

## Decisions

### D1 — 边界规则（硬）

| 允许 | 禁止 |
|------|------|
| `handle` import `sapgui`、`config`、标准库、MCP 相关包 | `handle` import `sap-gui-mcp/utils` |
| `sapgui` import `utils` 并调用 COM helper | `handle` import `go-ole` / `oleutil` |
| `handle` 使用 `*sapgui.Gui*` 与 `sapgui` 门面类型 | `handle` 调用 `comp.Ref()` 后再对 ref 做 `utils.Get/Put/Call*` |
| | `handle` 出现 `utils.` 任意选择子 |

验收探针（实现后必跑）：

```bash
rg -n 'sap-gui-mcp/utils|go-ole|oleutil' handle/
# 期望：无匹配
```

### D2 — 基础设施门面落在 `sapgui`（薄再导出）

用户要求 **无白名单** 且 **经 sapgui 再导出**。选择在 `sapgui` 新增窄门面文件（建议名，实现时可微调）：

| 建议文件 | 职责 | 形态 |
|----------|------|------|
| `sapgui/com_execution.go` | `ComExecutionContext`、`ComTaskPolicy*`、`NewComExecutionContext`、`NewScopedComExecutionContext` | **类型别名 + 函数转发** 到 `utils` |
| `sapgui/session_probe.go` | `ProbeSessionBusyByID`、`ReadIdleSessionIdentityByID`、`SessionProbePhase*`、`SessionProbePhaseError`、`SessionBusyProbe`、`IdleSessionIdentity` | 转发 + 必要类型别名 |
| `sapgui/process.go`（或 `environment.go`） | `IsSapGuiRunning`、`GetSapGuiExe`、`GetSapUILandscapeSystems`、`SapUILandscapeService`、`IsSAPConnectionStringValid` | 转发 + 结构体类型别名/再声明 |
| `sapgui/com_runtime.go` | `COMTaskTimeout()`（替代 `GetComManager().TaskTimeout()`） | 单函数转发，**不**把 `*ComManager` 暴露给 handle |

**为何类型别名而不是重新定义结构体：** `NewGuiApplication(execution *utils.ComExecutionContext)` 等已在 `sapgui` 签名中使用 `utils` 类型。对 handle 侧写成：

```go
type ComExecutionContext = utils.ComExecutionContext

```

Full source: docs/openspec/changes/enforce-handle-sapgui-boundary/design.md

## docs/openspec/changes/enforce-handle-sapgui-boundary/tasks.md

- Source: docs/openspec/changes/enforce-handle-sapgui-boundary/tasks.md
- Lines: 1-45
- SHA256: 5a4e3b8b6b0cf2c2786851f362838ec44af09fbd7bbce3ef692fdaa220b7ec15

```md
## 1. 基线复核

- [ ] 1.1 刷新 `handle/` 对 `utils` / `go-ole` / `oleutil` 的 import 与调用点清单（文件 + 符号），与 proposal 违规表对照，记录行号变更
- [ ] 1.2 确认 `go build ./...` 在改动前为绿，作为回归基线

## 2. sapgui 基础设施门面（D2 / D5）

- [ ] 2.1 新增执行上下文门面：`ComExecutionContext`、`ComTaskPolicy*`、`NewComExecutionContext`、`NewScopedComExecutionContext`（类型别名 + 转发）
- [ ] 2.2 新增 session 探针门面：`ProbeSessionBusyByID`、`ReadIdleSessionIdentityByID`、`SessionProbePhase*`、`SessionProbePhaseError` 及相关结果类型别名
- [ ] 2.3 新增进程/Landscape/连接串门面：`IsSapGuiRunning`、`GetSapGuiExe`、`GetSapUILandscapeSystems`、`SapUILandscapeService`、`IsSAPConnectionStringValid`
- [ ] 2.4 新增 `COMTaskTimeout()`（或等价名），替代 handle 对 `GetComManager().TaskTimeout()` 的依赖；不向 handle 暴露 `*ComManager`
- [ ] 2.5 新增 `VariantToString`（或等价名）转发，供仍需 interface{} 字符串化的路径
- [ ] 2.6 `go build ./...` 通过后单独提交本层

## 3. handle 基础设施引用切换

- [ ] 3.1 替换 `pipe_worker_protocol.go` 中 `utils.ComExecutionContext` / policy / `NewScopedComExecutionContext` 为 `sapgui` 门面
- [ ] 3.2 替换 login/session worker 签名与调用中的 `*utils.ComExecutionContext`（`login_session.go`、`session_handlers.go`、`pipe_worker_windows.go` 等）
- [ ] 3.3 替换 Busy/Identity 探针与 `SessionProbePhaseError` 分支（`pipe_worker_windows.go`、`pipe_worker_handlers.go`）
- [ ] 3.4 替换进程/Landscape/连接串调用（`session_handlers.go`、`get_system_search.go`、`login_session.go`）
- [ ] 3.5 替换 `worker_dispatch.go` 的 TaskTimeout 读取为门面
- [ ] 3.6 `go build ./...` 通过；本层可单独提交

## 4. 控件语义迁移（D3）

- [ ] 4.1 `worker_press_direct.go`：`SetFocus` / `CaretPosition` / ActiveWindow 与窗口 `Text` 改为 `sapgui` 方法；必要时在 `GuiVComponent` 补 `SetCaretPosition`
- [ ] 4.2 `worker_grid_direct.go`：删除 `GetComManager`+`GetPropertyValue` 的 Text/Tooltip 辅助，改 VComponent 或具体类型方法；列名等 variant 走门面 `VariantToString`
- [ ] 4.3 `debugger_worker_context.go` / `debugger_row_control.go`：`GetStringProperty` 与 `VariantValueToString` 改 `sapgui` 方法/门面
- [ ] 4.4 `go build ./...` 通过；本层可单独提交

## 5. 集合、locator 与事件 sink（D4 / D6）

- [ ] 5.1 收紧 `GuiComponentCollection.Count/Length` 为 `(int32, error)`；`ElementAt`/`Item` 传播 Count error；**不**新增 Strict*
- [ ] 5.2 全量跟随 handle / sapgui / examples 的 Count/Length 调用点（禁止 `n, _ :=` 丢弃 error）
- [ ] 5.3 `pipe_worker_windows.go` 连接/会话枚举改为 `Connections`/`Sessions`/`Count`/`ElementAt`，去掉 `StrictCollection*` + `Ref()`
- [ ] 5.4 提供 session 工厂封装，替换 `NewComLocatorByIDWithContext` + `NewGuiSessionFromRef` 在 handle 的直连 locator 构造（`login_session.go`、`pipe_worker_windows.go`）
- [ ] 5.5 实现 `SessionIDFromEventArgs`（或等价），去掉 handle 内 `*ole.IDispatch` / `oleutil.GetProperty`；注释标明 no-reenter 只读 Id 约束
- [ ] 5.6 `go build ./...` 通过；本层可单独提交

## 6. 清零依赖与验收

- [ ] 6.1 删除 `handle` 全部 `sap-gui-mcp/utils` 与 `go-ole`/`oleutil` import；修复残留编译错误
- [ ] 6.2 验收探针：`rg -n 'sap-gui-mcp/utils|go-ole|oleutil' handle/` 零命中
- [ ] 6.3 全量门禁：`go build ./...`、`go vet ./...`、`go fmt ./...` 通过
- [ ] 6.4 对照 1.1 清单逐项勾销，在 change 目录留下简短验收记录（文件列表 + 探针输出摘要）

```
