## 1. Worker 边界与低风险修复

- [x] 1.1 修正 `grid_view get_cell` 的 action 映射与 payload 传递，区分指定单元格读取和 `get_current_cell`。
- [x] 1.2 将 export coordinator deadline 改为 `75*time.Second`，确认请求日志中的 `timeout_ms` 为 75000。
- [x] 1.3 为 export worker 增加 `CurrentContextMenu`/菜单项就绪检查和阶段诊断，保留已派发状态，不猜测新的 SAP 功能码。

## 2. ALV 运行时类型与变量诊断

- [x] 2.1 在 `table_read` 中读取 `GuiShell.SubType`，通过组件工厂动态分派 GridView、TableControl 或明确错误。
- [x] 2.2 统一 debugger 变量 watch/read 的 trim + 大小写不敏感匹配，响应保留 SAP 实际显示名称。
- [x] 2.3 复核 ALV 读取响应回显 `row_index`、`column`/`col_index` 以及错误阶段信息。

## 3. Generalized debugger/session lifecycle

- [x] 3.1 定义并实现 transport/readiness/execution/routing 四层状态，避免用单一 `state` 推断 Busy、占用和 transition。
- [x] 3.2 为 `debug/control` 的 step/continue/stop、F5-F8 VKey、Execute/Debug 按钮、ABAP editor execute/debug、菜单/toolbar/OKCode execution 建立统一 execution intent。
- [x] 3.3 统一 requested 与 externally-observed transition expectation；支持 delayed breakpoint 和无 request id 的 watcher/topology 发现。
- [x] 3.4 实现 `new_session_handoff`、`in_session_exclusive`、`execution_exited`、`no_session_transition`、`dispatched_unknown` 五类收敛结果；source Busy 变化不是 handoff 必要条件。
- [x] 3.5 将 Busy 限定为 readiness/dispatch evidence；inflight worker 时禁止并发 Busy probe，Busy=false 不得单独清除 execution transition。
- [x] 3.6 为 `wait_for_processing` 增加纯状态查询分支，返回 `debugger_action_pending` 或 `debugger_exclusive_pending`，不得绕过 gate 发起并发 COM。
- [x] 3.7 为 final callback、Busy successor、candidate verification 和 session destroy 增加 request/lifecycle/candidate/verification token guard。
- [x] 3.8 验证 F5/F6/F7/F8 同 session 独占、新 session handoff、source Busy 不变、延迟断点、timeout、Busy probe 失败、candidate rejection/destruction 和迟到 callback 场景。

## 4. 验证与交付

- [x] 4.1 运行 `go fmt ./...`、`go vet ./...` 和 `go build ./...`，修复本 change 引入的编译或静态检查问题。
- [x] 4.2 在真实 SAP GUI 场景验证变量大小写、指定 GridView 单元格、GuiShell/GridView table read、export 菜单诊断及 debugger continue/wait 生命周期。
- [x] 4.3 记录 `&PC` 实际菜单 id/text 证据；只有证据确认功能码不同才提交后续针对性调整，不在本任务中盲改。

## Build 验证证据（2026-08-07）

- 真实 SAP 主证据位于 `logs/mcp-audit.log` 的 11:26:00-11:27:47 请求，以及 `logs/sapguimcp.log` 的对应 worker/session lifecycle 日志。验证使用 source `con[14]/ses[0]`、debugger `con[14]/ses[1]`、程序 `ZFIZZ01`、断点 159 行。
- `get_variable("gt_item")` 首次在 11:26:00 返回完整业务读失败 `variable_not_visible`，没有污染 session unknown gate；11:26:04 `add_variable_watch("gt_item")` 成功并返回 SAP 实际名称 `GT_ITEM`，11:26:05 再次读取成功。
- F5/F6/F7 均真实成功；异步 F5 期间 `wait_for_processing` 返回 `debugger_action_pending`。F8 前台等待约 25 秒后保持 `dispatched_unknown`，约 65 秒后 source `wait_for_processing` 成功并恢复 ALV 操作，验证未知副作用不重试且 transition 可迟到收敛。
- 真实 ALV 读取成功：`table_read info/rows/cell` 将 `wnd[0]/usr/shell` 识别为 `GridView`，row 1 的 `LIFNR=0000006051`；`grid_view get_cell` 读取 row 1、column `BUKRS` 得到 `8000`。11:27:47 的旧审计将该成功读取误标为 `ordinary_write`；提交 `ba8b8c1` 已把 `get_cell` 加入只读策略，`go vet ./...` 与 `go build ./...` 通过。13:21 后复核因 SAP scripting engine 返回 `0x800401EA` 未能再次到达真实 session，未把该环境失败作为运行时成功证据。
- export 独立请求在 11:26:11 完成派发，`duration_ms=2272`、`dispatch_accepted=true`、`error_code=export_menu_not_ready`、`stage=wait_export_menu`、`menu_items=[]`、`target_menu_item_id=&PC`，诊断为 `CurrentContextMenu has no items`。运行时没有暴露任何菜单 id/text/position，因此 `&PC` 仍未被证实为错误，也没有替换功能码；后续若取得不同实际功能码证据，应另开针对性 change。
- 异常矩阵由 `logs/sapguimcp.log` 覆盖：`session_resolve_failed` Busy probe failure、debugger candidate signature/resolve rejection、2026-08-06 09:42 `session_destroyed`、retired tombstone finalization，以及 11:10、11:12、11:23 的 `stale session callback rejected`。同 connection export 在未收敛 F8 transition lease 后未派发，符合禁止并发 COM action 的规则。
- 静态交付命令：`go fmt ./handle`、`git diff --check`、`go vet ./...`、`go build ./...`，均为退出码 0；未新增或运行测试文件。

## Review 修复记录

- `requesting-code-review` 对 `830be04..eb82432` 的初审发现：candidate/source 销毁可能遗留 connection transition lease；worker 明确 `execution_state=exited` 未收敛；旧 connection tombstone 会吞掉新 expectation；ABAP editor execute/debug 未纳入写操作策略；export 菜单部分枚举会过早返回。
- 提交 `ab97c3e` 已逐项修复：retire 同时处理 source/candidate 并释放 lease，handoff 禁止写回 retired source；worker `exited`/`debugger_ready` 直接收敛 terminal transition；新 expectation 优先于旧 tombstone；editor execute/debug 归入 write policy；菜单轮询持续到 `&PC` 出现或 deadline，并保留最后完整菜单诊断。
- 修复后重新运行 `go fmt ./handle`、`git diff --check`、`go vet ./...`、`go build ./...`，均退出码 0。SAP Logon 进程虽存在，但 13:21 的真实复核连续返回 `GetScriptingEngine` HRESULT `0x800401EA`，因此没有伪造修复后的真实 SAP 重跑结果。

## 5. Verify 反馈：ActiveSession + Busy 退出收敛

- [x] 5.1 让 scanner 返回文档化 `GuiApplication.ActiveSession` 的规范 session id 和实际观测时间；coordinator 保存最新有效观测，不直接访问 COM。
- [x] 5.2 对已 dispatch 的统一 `debug/control` expectation，在 dispatch 后 ActiveSession 回到关联 source 且 source `Busy=false`、无 pending、非 unsafe时收敛 `execution_exited`；恢复 source 路由但不清除 debugger worker pending。
- [x] 5.3 让同步 debugger response 与 `wait_for_processing` 返回真实 `source_session_id`，并完成 `go fmt ./...`、`git diff --check`、`go vet ./...`、`go build ./...` 及 standard review。

### Task 15 实施证据（2026-08-07）

- 原始复现日志：debugger `con[1]/ses[1]` 的 control request `20260807T083748.603610000Z-d3a0527230be30f424947efd` 在 16:37:48 dispatch；16:37:50 source `con[1]/ses[0]` 已 `Busy=false` 并成为活动主窗口；16:38:13 debugger worker foreground timeout，target 仍 pending/dispatched_unknown。旧 `debuggerExitObserved` 因要求 target 从拓扑消失而永不收敛。
- `workerDetectSessions` 现在在 worker STA 内读取 `GuiApplication.ActiveSession`/`Id`，返回规范化 id 与 RFC3339Nano 观测时间；读取失败只记录诊断，不伪造观测。`CallScanner` 同时校验 id 结构与时间字段。
- `sessionManager` 仅接受 dispatch 之后的 ActiveSession 观测，并要求关联 source `BusyKnown=true && Busy=false`、无 pending、非 unsafe。收敛只释放 connection transition lease、恢复 source routing/执行状态和返回 source id；debugger target pending 保持不变，迟到 final 继续受 request/lifecycle guard 保护。
- 同步 debugger timeout response 与 `executionWaitSnapshot` 现在返回 `source_session_id`、`result_session_id` 和 `debug_session_id`；step/continue/stop 共用该 control expectation，ActiveSession 仍在 debugger 时不会误判退出。
- 新鲜静态证据：`go fmt ./...`、`git diff --check`、`go vet ./...`、`go build ./...` 均退出码 0；standard review 初审的 1 个 Important（timeout response 分支不可达）和 1 个 Minor（ActiveSession id 严格校验）已修复并复核为无 Critical/Important。
- 本轮未重新启动 SAP GUI；上述日志是问题复现证据，修复后的真实交互仍需在 scripting engine 可用的环境中复跑验证。
