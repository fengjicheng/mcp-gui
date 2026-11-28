# Comet Design Handoff

- Change: stabilize-debugger-alv-workflows
- Phase: design
- Mode: full
- Context hash: 75ea9219934d661a47928ec25f9861ea22d220d611a6100109edb0d85a1f5b61

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/stabilize-debugger-alv-workflows/proposal.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/proposal.md
- Lines: 1-32
- SHA256: d112dfbae744f69e8b19d1c132490a93a8f885f6e2465f44fc9fb07783793ba8

```md
## Why

当前 SAP GUI worker 在 ABAP 调试器、ALV 读取和导出路径上存在多处“请求已发送但状态不可收敛”或“调用参数与实际动作不一致”的问题。日志已经证明 export 的 75 秒注释对应了 75 微秒运行时值，而调试器生命周期、变量大小写和 ALV 参数/类型问题会让后续请求被错误阻塞或读取错误对象；需要在一个 change 中统一修复并保留可诊断状态。

## What Changes

- 为 debugger continue/step/stop 建立可收敛的 source-session 与 debugger-session 生命周期状态；旧 worker/session 退役后仍可查询最终结果。
- 为 `wait_for_processing` 增加 debugger 状态查询路径，继续遵守单 worker、禁止并发 COM 的安全门禁。
- 修正 debugger 变量查找与结果校验的大小写一致性，避免 `gt_item` 与 SAP 返回的 `GT_ITEM` 被误报为失败。
- 修正 `grid_view get_cell` 的 action 映射，使 `row_index` 与 `column` 原样传递到 worker。
- 修正 `table_read` 对 `GuiShell` 的静态类型判断，读取 `SubType` 后动态识别 `GuiGridView`。
- 修正 export 调度超时为 `75*time.Second`，并在菜单操作前确认 `CurrentContextMenu` 与菜单项就绪；不猜测或强制替换 SAP 功能码。
- 统一返回 `dispatch_accepted`、`execution_state`、`wait_state` 和诊断信息，使超时、未派发和结果未知可区分。

## Capabilities

### New Capabilities

- `debugger-lifecycle`: debugger 控制动作、source/debug session handoff、变量诊断和安全状态查询。
- `alv-grid-operations`: ALV GridView/Table 读取动作的参数保真和运行时控件类型解析。
- `gui-data-export`: ALV 导出超时、菜单就绪检查和可诊断结果返回。

### Modified Capabilities

- 无。仓库当前没有可复用的既有 OpenSpec capability；本 change 将上述行为首次固化为规范。

## Impact

- 代码：`handle/worker_dispatch.go`、`handle/session_manager*.go`、`handle/debugger_*.go`、`handle/worker_grid_direct.go`、`handle/worker_table_direct.go`、`handle/export_handlers.go` 及相关 handler 路由。
- 运行时：pipe worker pending/inflight、session registry、debugger handoff 和 COM 调用时序；不改变 SAP GUI 文档定义的 COM API。
- 用户可见行为：错误状态更准确，`get_cell`/`table_read` 参数生效，export 不再立即因微秒级 deadline 返回 `dispatched_unknown`。
- 成本：中等偏高。预计涉及 6-10 个 Go 文件、一次完整 worker 生命周期设计、静态构建与 vet 验证；需要真实 SAP GUI 场景确认 debugger 退出和导出菜单行为。`&PC` 是否有效保持为运行时证据问题，不在本 change 中臆改。

```

## docs/openspec/changes/stabilize-debugger-alv-workflows/design.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/design.md
- Lines: 1-73
- SHA256: bb3c49358ecb139fe950408799369dee4fa7dd847a7a08c2a29e4bed6e5eded2

```md
## Context

参见 `proposal.md` 的问题背景。当前 coordinator 通过 pipe worker 串行执行 COM，`sessionManager` 保存纯数据状态；这是必须保留的安全边界。问题集中在三个交界处：worker COM 调用可能永久不返回、handler 到 worker 的 action/payload 映射不保真、静态 `GuiShell` 类型不足以确定 ALV 实际子类型。

`explore/dbconn.py` 的导出实现与 Go 路径一致，均使用 `&MB_EXPORT → &PC → btn[0] → DY_* → btn[11]`。因此日志中的 `invalid argument` 只能证明当时菜单状态或该系统菜单项不可用，不能单独证明 `&PC` 永久错误。

## Goals / Non-Goals

**Goals:**

- 让 debugger 控制动作即使在 COM `Press()` 不返回时也能安全收口 coordinator 的生命周期状态。
- 提供不发起并发 COM 的 debugger lifecycle 查询。
- 保证 ALV handler 参数和运行时控件类型正确到达 worker。
- 让 export 使用真实 75 秒超时并输出菜单阶段证据。

**Non-Goals:**

- 不允许对同一 session/worker 并发执行 COM。
- 不改变 `sapgui/*` 的文档 API，不引入非 SAP GUI Scripting API 接口。
- 不根据一次日志错误猜测替换 `&PC`，不增加旧版本兼容或 fallback 功能码。
- 不新增测试文件；按项目规则使用格式化、vet、build 和真实 SAP GUI 场景验证。

## Decisions

### 1. 将 debugger 状态查询与 COM 执行分离

控制动作仍由目标 pipe worker 串行执行；`wait_for_processing` 在检测到 debugger pending/inflight 时，读取 `sessionManager` 的纯数据 snapshot 和 transition expectation，而不是向 occupied worker 再发 COM 请求。这样既能查询状态，也不会破坏 STA/单 worker 约束。

替代方案“让 wait 绕过 inflight gate 并调用同一个 worker”会制造并发 COM 或永久排队，因此拒绝。

### 2. 用模式化生命周期证据退役或恢复 debugger worker

F8 超时分为 `new_session_handoff` 和 `in_session_exclusive`。前者在完整拓扑发现并验证新 debugger session 后暂停 source 的普通 GUI 路由，但不要求 source Busy 必须变化，也不删除仍存在的 source registry 生命周期；后者在拓扑未迁移时保留原 session，等待 session Busy/readiness 与 execution state 恢复。窗口级 Busy 仅在 API 可可靠读取时作为附加诊断，不作为默认完成条件。两种模式都由 `sessionManager` 依据 lifecycle epoch 防止旧回调污染新状态。不会简单清空 pending；每次结束必须携带 request id、dispatch 是否已发生和最终证据。

替代方案“看到任一 Busy=false 就清 pending”无法判断动作是否执行或属于哪种 transition，可能导致重复 F8 或错误 handoff，因此拒绝。

### 3. 在 handler-worker 边界保持 action 语义

`get_cell` 保持为“按指定 row/column 读取”的独立 worker action，payload 显式携带 `row_index` 与 `column`；`get_current_cell` 继续只查询当前焦点。二者不再互相映射。

### 4. 在 worker 内解析 shell 的运行时子类型

`table_read` 找到组件后先读取文档定义的 `GuiShell.SubType`，再使用现有组件工厂构造 `GuiGridView` 或 `GuiTableControl`。类型不可识别时返回静态类型、subtype 和 element id，不新增 coordinator COM 分支。

### 5. export 采用时间单位修正与菜单证据

handler 将裸整数 `75000` 改为 `75*time.Second`。worker 在 `PressToolbarContextButton("&MB_EXPORT")` 后轮询 `CurrentContextMenu` 的短暂就绪窗口，枚举菜单项并记录实际 id/text；仅在目标功能码可观察时选择它。保存对话框仍沿用现有 `DY_PATH`、`DY_FILENAME`、`DY_FILE_ENCODING` 和确认按钮流程。

如果目标菜单项不可观察，返回诊断而不是猜测另一个功能码。若真实系统证明功能码不同，后续依据捕获的 id 另行调整规范或实现。

### 6. 变量名称使用统一规范化比较

watch 添加、行查找和事后校验统一使用 trim + `EqualFold`；响应保存 SAP 实际显示名称，并可附带 requested name。值的比较仍保持原语义，不对 ABAP 值做大小写折叠。

## Risks / Trade-offs

- [暂停 source 路由时 COM 动作实际上仍在 SAP 内继续] → 只有在 topology/lifecycle 证据明确时暂停普通路由，并保留 `dispatched_unknown`，禁止自动重试有副作用动作。
- [scanner 证据延迟导致 pending 多保留数秒] → 状态查询返回 request id 和最近证据，优先安全而非激进清理。
- [不同 SAP 系统的 export 菜单 id 不同] → 输出菜单枚举诊断，不实现未经验证的功能码 fallback。
- [修改 session lifecycle 影响范围较大] → 将路由暂停逻辑限定为 debugger control transition，使用 lifecycle epoch 防止迟到回调写回。
- [真实 SAP GUI 验证依赖交互环境] → 静态验证保证构建；交付时明确记录需要手工验证的 continue、wait、ALV 和 export 场景。

## Migration Plan

1. 先修复低风险的 timeout、payload、subtype 和变量校验。
2. 再实现 debugger lifecycle snapshot、source 路由暂停与 worker pending 收口。
3. 运行 `go fmt ./...`、`go vet ./...`、`go build ./...`。
4. 在真实 SAP GUI 中依次验证变量 watch、指定 cell 读取、GuiShell/GridView table read、export 和 debugger continue/查询。
5. 若生命周期修复出现回归，回滚本 change 的实现提交；状态字段均为内存态，无持久数据迁移。

## Open Questions

- 当前 SAP 系统中 `&PC` 的菜单项 id/text 需在超时修复后由 `CurrentContextMenu` 诊断确认；该结果只决定是否另行修改功能码，不改变本次“先检查菜单证据”的方案。

```

## docs/openspec/changes/stabilize-debugger-alv-workflows/tasks.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/tasks.md
- Lines: 1-25
- SHA256: c35ade2c4f597017a632e251f13c30119667dd5623750434d8b44901fddb8561

```md
## 1. Worker 边界与低风险修复

- [ ] 1.1 修正 `grid_view get_cell` 的 action 映射与 payload 传递，区分指定单元格读取和 `get_current_cell`。
- [ ] 1.2 将 export coordinator deadline 改为 `75*time.Second`，确认请求日志中的 `timeout_ms` 为 75000。
- [ ] 1.3 为 export worker 增加 `CurrentContextMenu`/菜单项就绪检查和阶段诊断，保留已派发状态，不猜测新的 SAP 功能码。

## 2. ALV 运行时类型与变量诊断

- [ ] 2.1 在 `table_read` 中读取 `GuiShell.SubType`，通过组件工厂动态分派 GridView、TableControl 或明确错误。
- [ ] 2.2 统一 debugger 变量 watch/read 的 trim + 大小写不敏感匹配，响应保留 SAP 实际显示名称。
- [ ] 2.3 复核 ALV 读取响应回显 `row_index`、`column`/`col_index` 以及错误阶段信息。

## 3. Debugger 生命周期收口

- [ ] 3.1 梳理 continue/step/stop 的 dispatch、pending、handoff、registry 消失和 worker terminal 回调，定义 `new_session_handoff` 与 `in_session_exclusive` 两种 mode 及 lifecycle epoch 边界。
- [ ] 3.2 实现 new-session source 普通路由暂停与最终 pending 收口；source Busy 变化不是 handoff 必要条件，并保留 `request_id`、`dispatch_accepted`、`execution_state`、`wait_state` 和 `debug_session_id` 证据。
- [ ] 3.3 实现 in-session exclusive 的 session Busy/readiness 观察，保留原 session identity；窗口级 Busy 仅作可选诊断，不因 registry 未删除而永久 occupied。
- [ ] 3.4 为 `wait_for_processing` 增加纯状态查询分支：按 transition mode 返回 handoff pending 或 exclusive pending 证据，禁止并发 COM 调用。
- [ ] 3.5 验证新 session handoff（source Busy 可保持 false）与同一调试 session F8 独占恢复两条路径。

## 4. 验证与交付

- [ ] 4.1 运行 `go fmt ./...`、`go vet ./...` 和 `go build ./...`，修复本 change 引入的编译或静态检查问题。
- [ ] 4.2 在真实 SAP GUI 场景验证变量大小写、指定 GridView 单元格、GuiShell/GridView table read、export 菜单诊断及 debugger continue/wait 生命周期。
- [ ] 4.3 记录 `&PC` 实际菜单 id/text 证据；只有证据确认功能码不同才提交后续针对性调整，不在本任务中盲改。

```

## docs/openspec/changes/stabilize-debugger-alv-workflows/specs/alv-grid-operations/spec.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/specs/alv-grid-operations/spec.md
- Lines: 1-23
- SHA256: 94da72963fe9c0c8974d25a56d26d2214bcfcc231aadb466b4aad0c7d8b8554d

```md
## Purpose

保证 ALV GridView 和 Table 读取动作保留调用方的行列参数，并依据运行时控件子类型选择正确的读取实现，避免静态父类型导致错误分派。

## ADDED Requirements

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

```

## docs/openspec/changes/stabilize-debugger-alv-workflows/specs/debugger-lifecycle/spec.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/specs/debugger-lifecycle/spec.md
- Lines: 1-42
- SHA256: 67b717256f2531eb26058d715c907854fb81503a689c901a130248c5a164a09a

```md
## Purpose

为 ABAP 调试器控制、变量诊断和 session handoff 提供可查询、可收敛且不误报的行为契约，避免旧 session 或未完成 worker 阻塞后续安全操作。

## ADDED Requirements

### Requirement: Debugger control lifecycle is observable
调试器控制动作 SHALL 返回明确的 `dispatch_accepted`、`execution_state` 和 `wait_state`，并区分 `debugger_ready`、`exited`、`pending` 与 `dispatched_unknown`。

#### Scenario: Continue exits the source session
- **WHEN** continue 已被 SAP GUI 接受且 source session 不再是可操作目标
- **THEN** 响应 SHALL 返回 source/debug session handoff 或 `execution_state=exited`，并允许通过 session 查询接口获取最终生命周期状态

#### Scenario: Continue remains pending
- **WHEN** SAP GUI 尚未给出退出或新 debugger session 的证据
- **THEN** 系统 SHALL 保留 pending 状态、退役不可安全复用的旧 worker，并禁止把同一 inflight worker 当作可并发目标

#### Scenario: Continue enters a new debugger session
- **WHEN** 完整拓扑发现新的 debugger session，无论 source session Busy 是否发生变化
- **THEN** 系统 SHALL 仅在新 session Busy/readiness 可验证后返回 `debug_session_id`，并暂停 source session 的普通 GUI 路由但保留其 registry 生命周期

#### Scenario: F8 remains in the existing debugger session
- **WHEN** session 拓扑和 identity 未变化，原 session 的 debugger action 仍在执行或等待 readiness 恢复
- **THEN** 系统 SHALL 保留原 `session_id`，依据 session Busy/readiness 与 execution state 收敛，不得伪造 handoff 或等待 registry 删除；窗口级 Busy 只能作为可选诊断证据

### Requirement: Processing wait can observe debugger state
`wait_for_processing` SHALL 能在 debugger session 生命周期查询路径中返回状态证据；它不得通过绕过 inflight gate 来并发执行 COM。

#### Scenario: Wait is requested while debugger action is inflight
- **WHEN** 同一 session 存在未完成 debugger action
- **THEN** 系统 SHALL 返回 `debugger_action_pending`、request 标识与 dispatch/execution 证据，而不是无上下文的 `worker_pending` 拒绝

#### Scenario: Wait observes in-session exclusive state
- **WHEN** debugger F8 正在同一 session 内执行且 session readiness 尚未恢复
- **THEN** 系统 SHALL 返回 `debugger_exclusive_pending` 及 session Busy/readiness 证据，不得发起并发 COM

### Requirement: Variable lookup is case-insensitive end to end
变量 watch/read 的名称匹配和校验 SHALL 对 SAP 返回的大小写变化保持一致，并在返回中保留实际显示名称。

#### Scenario: Requested variable differs only by case
- **WHEN** 请求 `gt_item` 且 SAP 网格显示 `GT_ITEM`
- **THEN** 系统 SHALL 将其视为同一变量，返回实际显示名称和值，不得报告变量不存在

```

## docs/openspec/changes/stabilize-debugger-alv-workflows/specs/gui-data-export/spec.md

- Source: docs/openspec/changes/stabilize-debugger-alv-workflows/specs/gui-data-export/spec.md
- Lines: 1-23
- SHA256: 55d3db23e26b1f6d5c9c1314f69ae3f3df3030fe2bd6c18033024af24f2a881c

```md
## Purpose

使 ALV 导出在真实 SAP GUI 对话框时序下等待足够时间，并通过菜单状态证据诊断失败，不把错误的时间单位或猜测的功能码伪装成成功。

## ADDED Requirements

### Requirement: Export uses a seconds-scale deadline
导出请求 SHALL 使用至少 75 秒的 worker deadline；响应中的 `timeout_ms` SHALL 反映实际毫秒值，而不是微秒转换后的 0。

#### Scenario: Export starts normally
- **WHEN** 导出 worker 进入 SAP GUI 菜单和保存对话框流程
- **THEN** coordinator SHALL 保持请求可用至 75 秒，并返回 `dispatch_accepted=true` 或真实错误

### Requirement: Export validates menu readiness
导出 SHALL 在选择菜单项前确认上下文菜单已打开且目标项可观察；功能码 SHALL 以运行时菜单项证据或既有 `explore/dbconn.py` 流程为依据，不得因单次 invalid argument 自动替换为未经验证的功能码。

#### Scenario: Context menu is not ready
- **WHEN** `CurrentContextMenu` 为空或菜单项列表不可读
- **THEN** 系统 SHALL 返回菜单阶段和可恢复诊断，并保留已派发状态

#### Scenario: Existing menu code is accepted
- **WHEN** 菜单项列表确认包含目标 export 项
- **THEN** 系统 SHALL 选择该项并继续保存流程，返回最终文件路径或保存对话框错误

```
