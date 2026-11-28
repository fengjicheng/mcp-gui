# `stabilize-debugger-alv-workflows` 验证报告

## 总结

| 维度 | 结果 |
| --- | --- |
| 完整性 | 通过：OpenSpec 任务 20/20，11 项需求和 21 个场景均已核对 |
| 正确性 | 通过但有 1 项 WARNING：实现映射覆盖需求；修复前真实 SAP 日志、修复后静态检查和代码审查证据齐全，尚缺修复后的真实 SAP control/wait 重跑 |
| 一致性 | 通过：coordinator/pipe worker 边界、四层 session 状态和 export 不猜功能码决策与 proposal/design 一致 |

## 检查证据

- `comet classic openspec -- validate stabilize-debugger-alv-workflows --strict` 返回 change valid。
- `instructions apply` 返回任务进度 `20/20`；规模评估为 full（20 个任务、3 个 delta capability、28 个变更文件）。
- 计划 `base-ref=830be04f3c5acf0afc4c10397f90c1916cd46ff0`；`git diff --stat 830be04...HEAD` 为 28 个文件、1799 行新增、392 行删除；`git diff --check` 通过。
- 实际执行 `go fmt ./...`、`go vet ./...`、`go build ./...` 均退出码 0；verify 阶段已用 `comet state record-check` 登记同一证据。
- 按仓库规则没有新增或运行测试文件，交付门槛使用格式化、静态检查、编译和真实 SAP 日志。
- standard review 覆盖最终实现：初审的 Important（handler timeout outcome 分支不可达）已修复；复审无 Critical/Important，随后补齐唯一 Minor 的 ActiveSession id 严格结构校验。

## 需求映射

### ALV 读取

- `handle/gridview_handlers.go:210`、`handle/worker_grid_direct.go:203` 和 `handle/session_manager.go:2801` 保证 `get_cell` 原样传递 `row_index`/`column`，并按只读动作分类。
- `handle/worker_table_direct.go:50` 先读取 `GuiShell.SubType()`，再分派 GridView/TableControl；失败保留 `resolve_subtype` 阶段、静态类型、subtype 和 element id。
- 11:26-11:27 的真实运行读取了 GridView 第 1 行 `LIFNR=0000006051`、`BUKRS=8000`，请求行列参数在审计中保留。

### Debugger 生命周期

- `handle/statusbar_handlers.go:33` 的 `WaitForProcessingHandler` 在 action inflight 时只读取 coordinator 快照，返回 pending/exclusive/handoff/exited 证据，不并发调用 COM。
- `handle/session_manager.go:733` 的 intent 分类和四层 transport/readiness/execution/routing 状态共同决定路由；`Busy=false` 仍只是 readiness 证据。
- request、externally observed expectation、lifecycle epoch、candidate/verification token 和迟到 callback 防护位于 `handle/session_manager.go`、`handle/worker_dispatch.go`。
- `get_variable` 使用 read 路由；`handle/debugger_data_worker.go:281` 的 `debuggerVariableNameEqual` 保留 SAP 实际名称并对 `gt_item`/`GT_ITEM` 做不区分大小写匹配。真实运行中 watch 返回 `GT_ITEM`，随后读取成功。
- `ab97c3e` 修复了 source/candidate 退役时 lease 残留、retired source 被 handoff 写回、worker 明确 `exited`/`debugger_ready` 未收敛、旧 tombstone 吞掉新 expectation，以及 editor execute/debug 未进入写策略的问题。
- `handle/session_manager.go:965`、`:980` 与 `handle/session_manager_polling.go:205` 实现 dispatch 后 ActiveSession + source Busy 双证据；`handle/abap_debugger_handler.go:89` 和 wait snapshot 返回真实 source/result/debug session id，且不清 debugger target pending。

### Export

- `handle/export_handlers.go:50` 使用 `75*time.Second`，worker deadline 为 75000 ms。
- `handle/worker_grid_direct.go:384`、`:460` 持续轮询菜单到 `&PC` 出现或 deadline 到期，保留最后菜单快照，区分 `export_menu_not_ready` 和 `export_menu_item_unavailable`，不猜测替代功能码。
- 11:26:11 的真实请求记录 `dispatch_accepted=true`、`duration_ms=2272`、`stage=wait_export_menu`、`menu_items=[]`、`target_menu_item_id=&PC` 和 `CurrentContextMenu has no items`。没有证据证明其他功能码，因此未替换 `&PC`。

## 环境限制

修复后的真实 SAP 重跑未能进入 session：SAP Logon 进程 `8976` 存在，但 13:21 两次 `open_sap_logon_pad`/session probe 均返回 `GetScriptingEngine` HRESULT `0x800401EA`。这被记录为环境限制，不冒充运行时回归通过。修复前的 11:26-11:27 审计覆盖未改变的 SAP 流程，修复后的生命周期和策略变化由代码审查及 fresh fmt/vet/build 证据覆盖。

## 问题分级

- **CRITICAL:** 0。
- **WARNING:** 1。Task 15 的 ActiveSession + Busy 收敛尚未在修复后的真实 SAP GUI scripting session 中重跑。建议在归档前或下一次可用窗口执行一次 debugger control，然后确认 target 仍 pending 时 source `wait_for_processing` 返回 `source_session_id`/`result_session_id`，且 source 普通路由可用。
- **SUGGESTION:** 0。

## Verify 反馈修复：ActiveSession + Busy

- 16:37:48 debugger `con[1]/ses[1]` 的 control request `20260807T083748.603610000Z-d3a0527230be30f424947efd` 已 dispatch；16:37:50 source `con[1]/ses[0]` 恢复 `Busy=false` 且主窗口活动；16:38:13 debugger worker timeout，但 target session 仍存在并保持 pending。该日志证明旧 `sourceRestored && !targetPresent` 退出条件错误地把“debugger session 消失”当成必要证据。
- 设计与实现已改为 dispatch 后 ActiveSession + source Busy 双证据：scanner worker 返回 `active_session_id`/观测时间，manager 要求活动 session 为关联 source，且 source Busy=false、无 pending、非 unsafe，才收敛 `execution_exited`。
- 收敛不清理 debugger target pending，只释放 connection transition lease并恢复 source routing；同步 handler 和 wait snapshot 返回 `source_session_id`、`result_session_id`、`debug_session_id`。
- standard review 初审发现 handler 仅检查 `callErr` timeout 会导致目标分支不可达；已改为无条件读取 authoritative transition outcome。复审无 Critical/Important，并补齐 ActiveSession id 严格结构校验。
- 修复后重新运行 `go fmt ./...`、`git diff --check`、`go vet ./...`、`go build ./...`，均退出码 0；未新增或运行测试文件。

## 最终结论

Task 15 的设计、实现、静态验证和 standard review 已完成，可进入新的 Comet verify。当前没有修复后的真实 SAP 交互重跑证据；归档前若要确认该实际场景已收敛，需要在可用的 SAP GUI scripting session 中重新执行 control/wait 流程。
