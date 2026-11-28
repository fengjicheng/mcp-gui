---
change: stabilize-debugger-alv-workflows
design-doc: docs/superpowers/specs/2026-08-06-stabilize-debugger-alv-workflows-design.md
base-ref: 830be04f3c5acf0afc4c10397f90c1916cd46ff0
archived-with: 2026-08-07-stabilize-debugger-alv-workflows
---

# Debugger、ALV 与导出工作流稳定化实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复 ALV 指定单元格、运行时类型、导出超时与菜单诊断，并让所有可能改变执行职责、活动窗口或 session 拓扑的动作通过统一 session 状态模型安全收敛。

**Architecture:** coordinator 继续只保存稳定 session 标识和纯数据状态，所有 SAP GUI COM 调用留在 STA pipe worker。`sessionManager` 将 transport、readiness、execution、routing 四层状态与 execution intent、requested/externally-observed expectation、拓扑和 Busy 证据组合起来，并以 request/lifecycle/candidate/verification token 拒绝迟到写回；未知副作用保持 `dispatched_unknown`，不自动重试。

**Tech Stack:** Go 1.25+, SAP GUI Scripting COM via existing pipe workers, `sessionManager`, Comet Classic/OpenSpec artifacts.

## Global Constraints

- coordinator handler 不直接初始化或调用 SAP GUI COM。
- 同一 session 同时最多一个实际 COM action；未知副作用结果不得自动重试。
- SAP GUI API 必须遵从 `sap_gui_scripting_api8.00PL08.txt`；COM 调用继续使用现有 `utils/` helpers。
- 项目规则不新增测试文件，也不以测试作为交付门槛；交付验证使用 `go fmt ./...`、`go vet ./...`、`go build ./...` 与可用的真实 SAP GUI 证据。
- `Busy` 只表示一次 readiness/dispatch 证据；`Busy=false` 不能单独证明 execution transition 已完成。
- `new_session_handoff` 只暂停 source 普通路由，不删除仍存在的 registry 生命周期；`in_session_exclusive` 保留原 session identity。
- 新 debugger session 只有在 candidate readiness 与 debugger signature 均验证通过后才能作为 `debug_session_id` 返回。
- 所有 final callback、Busy successor、candidate verification 和 session destroy 写回都必须校验相应 token；tombstone 保留到异步工作全部收口。

## OpenSpec Task Traceability

| OpenSpec task | Owning plan task |
| --- | --- |
| 1.1 | Task 1 |
| 1.2 | Task 2 |
| 1.3 | Task 3 |
| 2.1 | Task 4 |
| 2.2 | Task 5 |
| 2.3 | Task 1 + Task 4 |
| 3.1 | Task 6 |
| 3.2 | Task 7 |
| 3.3 | Task 7 |
| 3.4 | Task 8 |
| 3.5 | Task 6 |
| 3.6 | Task 10 |
| 3.7 | Task 9 |
| 3.8 | Task 12 |
| 4.1 | Task 11 |
| 4.2 | Task 12 |
| 4.3 | Task 13 |

---

### Task 1: 修正 GridView 指定单元格路由

**OpenSpec Tasks:** 1.1, 2.3

**Files:**
- Modify: `handle/gridview_handlers.go` (`GridViewSelectionHandler` 的 `get_cell` 分支)
- Modify: `handle/worker_grid_direct.go` (`gridViewDispatchDirect` 的指定单元格读取 action)

**Interfaces:**
- Consumes: 请求字段 `row_index int`、`column string`、`element_id string`。
- Produces: worker action `get_cell` 返回 `element_id`、`row_index`、`column`、`value`；`get_current_cell` 保持独立语义。

- [x] 将 `GridViewSelectionHandler` 的 `get_cell` 分支改为必需读取 `row_index` 与 `column`，向 worker 发送 action `get_cell` 及同名 payload；保留 `get_current_cell` 的既有分支。
- [x] 在 `gridViewDispatchDirect` 增加 `get_cell` 分支，调用 `GuiGridView.CellValue(rowIndex, column)`，并回显 `element_id`、`row_index`、`column` 与 `value`。
- [x] 运行 `go fmt ./handle`，再用 `rg -n 'get_cell|get_current_cell|CurrentCell' handle/gridview_handlers.go handle/worker_grid_direct.go` 确认两条路径没有串线。
- [x] 提交 `fix: preserve grid cell coordinates`。

### Task 2: 修正导出 deadline

**OpenSpec Task:** 1.2

**Files:**
- Modify: `handle/export_handlers.go` (`gridViewExportPipeResult`)

**Interfaces:**
- Produces: `callPipeWorker` 使用 `75*time.Second`，请求的 `DeadlineMS` 与日志 `timeout_ms` 为 `75000`。

- [x] 在 `handle/export_handlers.go` 导入 `time`，将裸整数 duration 改为 `75*time.Second`。
- [x] 沿 `callPipeWorker` 的 `timeout.Milliseconds()` 路径检查 `DeadlineMS` 和调度日志，确认本请求不再产生 `timeout_ms=0`。
- [x] 运行 `go fmt ./handle` 并提交 `fix: use seconds for export deadline`。

### Task 3: 增加导出菜单就绪诊断

**OpenSpec Task:** 1.3

**Files:**
- Modify: `handle/worker_grid_direct.go` (`gridViewExportDirect`)
- Modify: `handle/pipe_worker_handlers.go` (`handleGridViewExport` structured error response)
- Modify: `handle/export_handlers.go` (`gridViewExportPipeErrorResponse` 与成功响应组装)
- Reference: `sapgui/GuiContextMenu.go`, `sapgui/GuiGridView.go`

**Interfaces:**
- Consumes: `PressToolbarContextButton("&MB_EXPORT")` 后的 `GuiGridView.CurrentContextMenu()`。
- Produces: 菜单项 `id`/`text`/`position`、`stage`、`export_menu_not_ready` 或 `export_menu_item_unavailable`；仅已枚举的 `&PC` 可被选择。

- [x] 在 `&MB_EXPORT` 后增加有界短轮询，调用 `CurrentContextMenu()` 并通过文档化 collection API 枚举 `id`、`text`、`position`；每次 COM 对象都按现有释放模式释放。
- [x] 仅在枚举结果包含既有目标 `&PC` 时调用 `SelectContextMenuItem(gridExportMenuItemID)`；菜单未就绪返回 `export_menu_not_ready`，项目不存在返回 `export_menu_item_unavailable`，不猜测替代功能码。
- [x] 保持 `DY_PATH`、`DY_FILENAME`、`DY_FILE_ENCODING`、`btn[0]`、`btn[11]` 流程，并为每个失败点填充稳定的 `stage` 和菜单诊断。
- [x] 运行 `go fmt ./handle` 并提交 `fix: diagnose export menu readiness`。

### Task 4: 按 GuiShell SubType 分派 ALV 类型

**OpenSpec Tasks:** 2.1, 2.3

**Files:**
- Modify: `handle/worker_table_direct.go` (`tableDispatchDirect` 的运行时类型解析与 read actions)
- Modify: `handle/pipe_worker_handlers.go` (`handleTableDispatch` structured error response)
- Modify: `handle/table_unified_handlers.go` (`tablePipeErrorResponse` runtime type diagnostics)
- Reference: `sapgui/GuiShell.go` (`SubType`), `sapgui/GuiComponentFactory.go` (`CreateComponent`)

**Interfaces:**
- Consumes: `GuiShell.SubType()` 和静态 `Type`/`element_id`。
- Produces: `GridView` 走 `CreateComponent(component, "GuiGridView")`，`TableControl` 走现有 table 路径；失败返回 `subtype_unavailable` 或 `unsupported_runtime_subtype` 及 `stage`。

- [x] 在 worker 内显式读取 shell `SubType()`，把读取错误包装为带 `stage=resolve_subtype`、`error_code=subtype_unavailable` 的 worker 错误；coordinator 不增加 COM 分支。
- [x] 用已读取的 subtype 分派 GridView/TableControl；未知 subtype 返回静态类型、subtype、element id 与 `unsupported_runtime_subtype`，不增加兼容 fallback。
- [x] 运行 `go fmt ./handle` 并提交 `fix: dispatch ALV reads by shell subtype`。

### Task 5: 统一 debugger 变量名称规范化

**OpenSpec Task:** 2.2

**Files:**
- Modify: `handle/debugger_data_worker.go` (`handleDebuggerAddVariableWatch`, `findDebuggerVariableRow`, 添加后校验)
- Modify: `handle/debugger_snapshot_worker.go` (系统变量与快照变量名称匹配)

**Interfaces:**
- Consumes: 用户变量名与 SAP 返回变量名。
- Produces: 单一 `debuggerVariableNameEqual(actual, requested string) bool`，实现 `TrimSpace + strings.EqualFold`；响应保留 SAP 实际名称和值。

- [x] 在 `handle/debugger_data_worker.go` 增加 `debuggerVariableNameEqual`，并替换 watch 已存在检查、visible-row 查找和添加后校验中的名称比较。
- [x] 保持 ABAP 值比较和响应值原语义，不对变量值做 trim 或大小写折叠；响应名称使用 SAP 实际读取值。
- [x] 运行 `go fmt ./handle` 并提交 `fix: normalize debugger variable names`。

### Task 6: 建立四层 session 状态与 Busy 不变量

**OpenSpec Tasks:** 3.1, 3.5

**Files:**
- Modify: `handle/session_manager.go` (`sessionRuntimeState`, snapshot/compat state helpers, Busy verification completion)
- Modify: `handle/session_manager_polling.go` (polling 与拓扑刷新)
- Modify: `handle/worker_diagnostics_handlers.go` (`buildSessionDiagnostics`)

**Interfaces:**
- Produces: 独立的 `TransportState`、`ReadinessState`、`ExecutionState`、`RoutingState` 字段；现有 `State` 仅由兼容快照 helper 派生。
- Invariant: inflight worker 时不并发派发 Busy probe；`Busy=false` 只能更新 readiness/解除安全锁，不能单独清除 execution transition。

- [x] 在 `sessionRuntimeState` 增加四层状态字段和常量，初始化、注册、pending、完成、退役路径分别写入其拥有的维度，不再直接用单一 `State` 推导其它维度。
- [x] 调整 `snapshot`、`stateMap` 和 `compatStateLocked`：结构化响应输出四层状态，旧 `state` 仅从四层状态确定性派生且不参与决策。
- [x] 在 `beginWorkerBusyVerification`、polling 和 completion 路径落实 Busy 不变量：inflight 保持 `busy_unknown`，成功 probe 只更新 readiness，execution 由 transition resolver 收敛。
- [x] 更新 `buildSessionDiagnostics` 输出四层状态，运行 `go fmt ./handle`，提交 `refactor: separate session state dimensions`。

### Task 7: 统一 execution intent 与 transition expectation

**OpenSpec Tasks:** 3.2, 3.3

**Files:**
- Modify: `handle/session_manager.go` (`requestSessionTransitionType`, `registerTransitionExpectationLocked` 及 expectation 数据结构)
- Modify: `handle/session_manager_polling.go` (externally-observed expectation 入口)
- Modify: `handle/worker_dispatch.go` (派发前 intent 注册与响应字段)
- Modify: `handle/pipe_worker_windows.go` (`session_created`/watcher 事件接入)

**Interfaces:**
- Produces: `executionIntent` 值 `may_create_session`、`may_enter_debugger`、`may_change_activity`、`ordinary_write`、`read_only`；`sessionTransitionExpectation` 区分 `requested` 与 `externally_observed`。
- Coverage: debugger step/continue/stop、F5-F8 `session/send_vkey`、Execute/Debug 按钮、ABAP editor execute/debug、菜单/toolbar/OKCode execution。

- [x] 增加 `classifyExecutionIntent(role string, req pipeWorkerRequest) executionIntent`，按 tool/action/payload 覆盖上述入口；未知有副作用 action 归为 `ordinary_write`，读操作归为 `read_only`。
- [x] 让 `registerTransitionExpectationLocked` 保存 intent、expectation kind、request id、source session、baseline lifecycle epoch、dispatch start 与基线拓扑；只有 `requested` expectation 必须持有 request id。
- [x] 在完整 topology/watcher 发现延迟 breakpoint 或外部 session 切换时创建 `externally_observed` expectation，并复用同一 candidate 验证流程，不伪造 request id。
- [x] 把 intent/kind 写入派发诊断和 transition snapshot，运行 `go fmt ./handle`，提交 `feat: classify execution transitions`。

### Task 8: 实现五类 transition 收敛与路由迁移

**OpenSpec Task:** 3.4

**Files:**
- Modify: `handle/session_manager.go` (transition resolver、candidate/result、routing suspend)
- Modify: `handle/session_manager_polling.go` (完整拓扑与 readiness 证据)
- Modify: `handle/worker_dispatch.go` (`applySessionTransitionOutcome`, handoff/unknown response)

**Interfaces:**
- Consumes: Task 6 四层状态、Task 7 expectation、worker final、Busy/readiness、完整 topology 和 debugger signature。
- Produces: `new_session_handoff`、`in_session_exclusive`、`execution_exited`、`no_session_transition`、`dispatched_unknown`；handoff 仅返回已验证 `debug_session_id`。

- [x] 建立单一 transition resolver，以 expectation 与证据快照为输入；没有充分终态证据时只保持 `dispatched_unknown`，不清 pending、不自动重试。
- [x] `new_session_handoff` 要求完整拓扑中的新 candidate、candidate readiness 与 debugger signature；完成后设置 source `RoutingState=suspended`，保留 source registry 生命周期并返回 candidate `debug_session_id`。
- [x] `in_session_exclusive` 以拓扑未迁移和 source readiness/execution 恢复收敛；`execution_exited` 只在完整扫描确认 source 缺失或明确退出证据时产生；普通完成产生 `no_session_transition`。
- [x] 更新 `applySessionTransitionOutcome` 的 session id、wait state 和 error code 映射，运行 `go fmt ./handle`，提交 `fix: resolve execution session transitions`。

### Task 9: 为异步写回增加 token guard 与 tombstone

**OpenSpec Task:** 3.7

**Files:**
- Modify: `handle/session_manager.go` (`completeWorkerDispatch`, `completeWorkerBusyVerification`, `completeDebuggerCandidateVerification`, retire/tombstone)
- Modify: `handle/session_manager_polling.go` (polling Busy successor)
- Modify: `handle/worker_dispatch.go` (final callback 与 verification reservation)
- Modify: `handle/pipe_worker_windows.go` (`session_destroyed` 处理)

**Interfaces:**
- Consumes: request id、lifecycle epoch、candidate session id、candidate/verification generation。
- Produces: 统一 guard；过期 callback 仅记录 diagnostic 并 settle transport，不改变当前 `Pending`、四层状态或新 session 路由。

- [x] 为 worker final 与 Busy successor 校验 request id/lifecycle epoch，为 candidate completion 额外校验 candidate id/verification generation；任一不匹配时拒绝状态写回。
- [x] 让 `session_destroyed` 和 topology retire 生成 tombstone，保留仍关联的 pending、Busy probe 和 candidate verification token，直到所有异步完成均 settle。
- [x] 确认 terminal completion 能关闭 pending channel，但 epoch mismatch、已完成 transition 或已退役 source 都不会复活 `Pending`/`Occupied`，也不会清除新 session 状态。
- [x] 统一 stale-write diagnostic 字段，运行 `go fmt ./handle`，提交 `fix: guard session transition callbacks`。

### Task 10: 增加 wait_for_processing 纯状态分支与证据字段

**OpenSpec Task:** 3.6

**Files:**
- Modify: `handle/statusbar_handlers.go` (`WaitForProcessingHandler`)
- Modify: `handle/session_manager.go` (只读 wait snapshot)
- Modify: `handle/worker_dispatch.go` (统一 dispatch/transition evidence map)

**Interfaces:**
- Consumes: Task 6-9 的 session snapshot 与 pending transition。
- Produces: `debugger_action_pending`、`debugger_exclusive_pending`、`debugger_handoff_verified`、`debugger_exited` 或既有 worker probe；字段包含 request/session/worker/lifecycle/intent/expectation/Busy/topology/execution/routing/stage/error。

- [x] 在 `WaitForProcessingHandler` 调用 worker 前读取 `sessionManager` wait snapshot；debugger/execution transition 存在时直接返回纯数据结果，不调用 `callReadWorker`，也不绕过 dispatch gate。
- [x] pending 返回 request id、dispatch accepted、execution/routing state 与最新 Busy/topology 证据；handoff、exclusive、exited 分别返回稳定 wait state 和正确的 result session id。
- [x] 统一 `newDispatchDiagnosticMap` 与 transition response 字段，明确区分 `action_not_dispatched`、`dispatched_unknown`、pending、verified 和 exited，禁止统一降级为 `worker_dispatch_failed`。
- [x] 无 transition 时保留既有单 worker `wait_processing` probe，运行 `go fmt ./handle`，提交 `fix: expose execution wait snapshots`。

### Task 11: 静态格式与构建验证

**OpenSpec Task:** 4.1

**Files:**
- Modify: 仅修复本 change 引入的编译或静态检查错误，不新增测试文件。

- [x] 运行 `go fmt ./...`。
- [x] 运行 `go vet ./...`。
- [x] 运行 `go build ./...`。
- [x] 仅修复本 change 引入的问题；若格式化或修复产生改动，提交 `chore: validate debugger workflow build`，无改动则记录命令证据而不创建空提交。

### Task 12: 真实 SAP GUI 场景验证

**OpenSpec Tasks:** 3.8, 4.2

**Files:**
- Modify: `docs/openspec/changes/stabilize-debugger-alv-workflows/tasks.md` (勾选并记录证据)

- [x] 验证 `gt_item` 请求与 SAP `GT_ITEM` 显示名称匹配、指定 GridView row/column cell、GuiShell/GridView table read 与 SubType 错误阶段。
- [x] 验证 export 菜单枚举、`&PC` 实际 id/text/position、`timeout_ms=75000` 与文件保存各阶段；本次菜单未就绪且未暴露 item，按范围边界保留 `&PC` 未验证结论和阶段诊断。
- [x] 分别验证 F5/F6/F7/F8 的同 session 独占、新 session handoff、source Busy 不变、Execute 后延迟断点，并在 pending 时确认 `wait_for_processing` 返回对应纯状态。
- [x] 验证 worker timeout、Busy probe 失败、非 debugger candidate、candidate destruction、同 connection 并发 execution action 和 session destroy 后迟到 callback；记录每个场景的 request/lifecycle/candidate token 证据。

### Task 13: 记录 `&PC` 证据与范围边界

**OpenSpec Task:** 4.3

**Files:**
- Modify: `docs/openspec/changes/stabilize-debugger-alv-workflows/tasks.md`
- Modify: `docs/openspec/changes/stabilize-debugger-alv-workflows/specs/gui-data-export/spec.md` (仅当运行时证据需要补充验收条件)

- [x] 在 OpenSpec task 4.3 下记录实际菜单 id/text/position 和对应日志/验证记录位置；本次 `menu_items=[]`，明确记录没有可用 item 证据。
- [x] `&PC` 未被证实存在或不存在，只记录实际的 `export_menu_not_ready`；不在本 change 猜测或实现替代功能码。
- [x] 当前证据不要求功能码变更；若后续取得不同功能码证据，另开针对性 change，本 change 保留可诊断失败语义。

### Task 14: 完成 Comet build 交付门槛

**Workflow-only task:** 不重复映射 OpenSpec implementation task。

**Files:**
- Modify: `docs/openspec/changes/stabilize-debugger-alv-workflows/tasks.md`
- Modify: `docs/openspec/changes/stabilize-debugger-alv-workflows/.comet.yaml` (仅由 Comet CLI 更新)

- [x] 确认 17 个 OpenSpec tasks 全部勾选、对应源码提交完整、静态构建与真实 SAP 证据均已记录。
- [x] 按已确认的 isolation/build mode/TDD/review 配置完成代码审查门槛；初审发现已在 `ab97c3e` 修复并记录于 tasks.md。
- [x] 运行 `comet guard stabilize-debugger-alv-workflows build --apply` 推进到 verify；不手工修改 phase。
- [x] 运行 `comet state next stabilize-debugger-alv-workflows`，按输出进入永久 verify 入口。

### Task 15: 按 verify 日志补齐 ActiveSession 退出收敛

**OpenSpec Tasks:** 5.1, 5.2, 5.3

**Files:**
- Modify: `handle/pipe_worker_windows.go` (`workerDetectSessions`、`scannerTopologyResult`、`CallScanner`)
- Modify: `handle/session_manager.go` (ActiveSession 观测、debugger exit resolver、wait snapshot)
- Modify: `handle/session_manager_polling.go` (scanner observation 接入)
- Modify: `handle/abap_debugger_handler.go` (同步 timeout response 的 source session)

**Interfaces:**
- Consumes: scanner `active_session_id`/`active_session_observed_at`、expectation dispatch 时间、source Busy/pending/unsafe 状态与既有 handoff 关联。
- Produces: `execution_exited` terminal expectation、恢复后的 source routing，以及真实 `source_session_id`/`result_session_id`。

- [x] scanner 在 worker COM 边界读取 `GuiApplication.ActiveSession`，返回规范 id 和观测时间；`CallScanner` 严格解码成纯数据。
- [x] `sessionManager` 保存单调更新的 ActiveSession 观测，并在 scanner refresh 与 source Busy successor 后运行统一 resolver。
- [x] resolver 仅处理已 dispatch 且观测晚于 dispatch 的 `debug/control`，要求 ActiveSession 为关联 source 且 source Busy=false/无 pending/非 unsafe；恢复 source，但保留 debugger target pending。
- [x] 调整 handler 与 `executionWaitSnapshot`，在退出结果中返回真实 source session；运行 `go fmt ./...`、`git diff --check`、`go vet ./...`、`go build ./...`。
- [x] 完成 standard review，修复 CRITICAL 发现并记录其余结论；更新 OpenSpec tasks 与 verify 报告后提交。
