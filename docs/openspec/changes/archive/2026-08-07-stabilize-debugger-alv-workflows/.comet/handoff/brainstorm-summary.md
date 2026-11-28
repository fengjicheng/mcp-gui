# Brainstorm Summary

- Change: stabilize-debugger-alv-workflows
- Date: 2026-08-06

## 当前事实

- `callPipeWorker` 已有 Busy 预检、pending/inflight 和 session lifecycle 状态；问题是 debugger `Press()` 的长期阻塞与退出证据收口之间缺少明确退役边界。
- `wait_for_processing` 已被列入 gate bypass，但 debugger action 期间仍可能被 worker/inflight 状态拒绝，调用方缺少可查询的 lifecycle 证据。
- `grid_view get_cell` 当前路径容易落到 `get_current_cell` 语义；`table_read` 需要从 `GuiShell.SubType` 动态识别 GridView。
- debugger 变量查找使用 `EqualFold`，但某些后续校验仍按大小写敏感语义解释结果。
- export coordinator 传入裸整数 `75000`；`explore/dbconn.py` 与 Go 路径都使用 `&MB_EXPORT → &PC`，功能码必须由运行时菜单证据确认。
- F8 超时分为两种模式：`new_session_handoff`（完整拓扑出现并验证新的 debugger session，source Busy 可保持 false）和 `in_session_exclusive`（session 拓扑不迁移，依据原 session Busy/readiness 收敛）。

## 已评估方案

### 方案 A：最小局部修补

仅修正 `75*time.Second`、`get_cell` payload、SubType 动态分派、变量大小写和 export 菜单检查；debugger continue 仍依赖现有 pending/registry 轮询。

优点：改动少、上线快。缺点：无法根治 COM Press 阻塞导致的旧 worker 生命周期不收敛。

### 方案 B：生命周期状态机收口（推荐）

保留现有单 worker/STA COM 边界，增加 debugger transition 的明确阶段：dispatch accepted → source pending → source retired/handoff → final observed。source worker 在有 registry/topology 证据时安全退役，迟到回调按 lifecycle epoch 丢弃；`wait_for_processing` 只读取纯状态 snapshot，不并发 COM。同步完成 ALV/export 的局部修补。

优点：覆盖已确认根因，风险边界清晰，保留 `dispatched_unknown` 的诚实语义。缺点：需改 session manager、worker callback 和 debugger 状态输出，实施成本中等偏高。

### 方案 C：新增独立 debugger supervisor worker

把 debugger transition 交给新的 supervisor 进程，普通 worker 只执行单次 COM 调用，supervisor 负责识别新 session 和状态收口。

优点：隔离长期阻塞。缺点：引入新的进程协议、状态复制和故障面，超出当前问题所需范围。

## 确认的技术方案

用户已确认采用方案 B。数据流为：

`handler → callPipeWorker → source worker → sessionManager transition expectation → topology/session readiness evidence → suspended source routing or verified debugger session`

ALV/export 继续走现有 worker handler，不新增 coordinator COM 调用；export 先等待并枚举 `CurrentContextMenu`，不猜测 `&PC` 替代值。变量匹配统一 `TrimSpace + EqualFold`，响应保留 SAP 实际名称。

## 关键取舍与风险

- 以完整 topology、session readiness 和 lifecycle epoch 为证据；新 session handoff 不要求 source Busy 必须变化，也不以单次 Busy=false 激进清 pending。
- `wait_for_processing` 读取 coordinator 纯状态，不向 occupied worker 并发发送 COM。
- export 保留 `&PC` 既有流程，但先枚举菜单；缺少证据时返回诊断而非猜功能码。
- 代价是 session manager 和 final callback 修改范围中等偏高；收益是能够根治旧 worker/session 状态不收敛。
- 不能用“等待 registry 删除”作为所有 F8 的统一完成条件；新 session handoff 只暂停 source 普通路由并保留其 registry 生命周期，in-session exclusive 保留原 session identity。
- 当前日志没有可靠的窗口级 Busy 证据，窗口 Busy 只能作为可选诊断，不能作为状态收敛的默认完成条件。

## 测试策略

- 静态：`go fmt ./...`、`go vet ./...`、`go build ./...`。
- 代码路径：检查 request payload、timeout_ms、SubType 分派、lifecycle epoch 和迟到回调处理。
- 真实 SAP GUI：变量 `gt_item/GT_ITEM`、指定 GridView cell、GuiShell/GridView table read、export 菜单证据、continue 后 source/debug session handoff 及 `wait_for_processing` 查询。
- F8 必须分别验证新 session handoff（source Busy 可保持 false）与同一调试 session 的 session Busy/readiness 独占恢复。

## Spec Patch

已修订 debugger lifecycle 验收场景：取消 source Busy 必变条件；source 改为暂停普通路由而非生命周期退役；in-session exclusive 使用 session Busy/readiness，窗口 Busy 降为可选诊断；pending 查询明确返回 `debugger_action_pending`。
