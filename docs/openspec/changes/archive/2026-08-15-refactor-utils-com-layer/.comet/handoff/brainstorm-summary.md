# Brainstorm Summary

- Change: refactor-utils-com-layer
- Date: 2026-08-10
- 状态：已定稿（用户已确认技术方案与最终范围）

## 确认的技术方案

六条独立工作流，按 A → B → C → D → F → E 顺序分层提交，每层独立可编译。

**A 死代码 + 导出面降级**：删 13 个零裸引用 HRESULT 常量；约 20 个零外部引用导出降级为非导出；3 个必须保持导出（`ComTaskPolicy` 常量外部 5 次、`SessionBusyProbe` / `IdleSessionIdentity` 是外部使用的导出函数返回类型，仅经 `:=` 推断）。导出面 66 → 约 46（−30%），零行数收益，纯健壮性。

**B 同构合并 + 包级包装**：`ToBool`/`ToInt32`（receiver 未使用的同构 switch）合为单一实现并包级化；新增包级 `CallMethodValue`/`GetPropertyValue`；`readStringPropertyOnSTA` 归并到 `rawPropertyString`；同义名 `GetStringProperty`/`GetPropertyString` 收敛；`defaultCOMTaskTimeout` 2min 与 config 20s 对齐。

**C 脚手架收敛（方案 A：策略描述符）**：四份手写脚手架合为单一参数化 STA 管道，四种形态各一份**全字段显式**策略字面量承载 6 个差异维度。同时修缺陷 3——分类基线改由描述符在编译期携带，删除 `classifyCOMOperation` 的操作标签字符串匹配。

**D 探针窄去重**：抽 `ProbeSessionBusyByID`/`ReadIdleSessionIdentityByID` 共享的错误尾巴与 `activePhase` 管道；保留各自 STA 结构与单 task 原子性。

**F 缺陷 1、2**：忙/错误内部分离（对外错误契约不变）；`resolveSessionDispatch` 传播 COM 错误（门控跳过结果不变）。

**E 句柄消除（减量主体）**：`sapgui/` 879 处 `mgr.X(...)` → `utils.X(...)`，删约 739 行 `mgr := utils.GetComManager()`。保留 5 处 STA 内部方法（`RunInSTA` 2、`SetSTAEventSink` 1、`ScriptingEngineOnSTA` 1、`ClearSTAEventSink` 1）的句柄。

净减量：`utils/` −160~190（5-6%）、`sapgui/` −723，合计约 −900 行。

## 关键取舍与风险

**已否决：归并高频导出符号。** 实测合并 5 个 `Call*` 方法删约 40 行薄包装但需补回约 30 行类型分派，utils 净减约 10 行，751 处调用点是改写非删除，总行数基本不动。750+ 处 churn 换约 10 行，风险收益比不成立。

**已否决：探针并入统一管道。** 一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`（`commanager.go:310` 入队、`:211`/`:222` 单条取出），worker 串行取任务，故 `ReadIdleSessionIdentityByID` 的"先读 Busy 再读身份"在单 task 内原子。拆开会让 Busy 在两次读取间翻转，违反 `debugger-lifecycle` 的「禁止并发 Busy probe 和普通 COM action」「仅在 Busy/readiness 可验证后返回 `debug_session_id`」，并丢失 MCP 可观测的 `probe_phase` 字段（`handle/pipe_worker_windows.go:2879`、`:2903`）。

**为什么 E 的 879 处形态转换安全而归并不安全**：两者都动数百处调用点，但归并改变签名与类型语义（编译器只能证明"能编译"，不能证明"语义没变"），句柄消除是纯形态转换到同签名包级包装（编译器可覆盖全部漏改风险）。

**策略字面量零值陷阱**：漏写字段静默取零值且 `go vet` 抓不到。对策：全字段显式书写 + package init 断言 `invoke != nil`、`classifyBy` 有效。

**COM 引用计数不得破坏**：`cacheRequestDispatchOnSTA`（`com_request_scope.go:48-61`）与 `retainRequestDispatchOnSTA`（`:64-80`）均在存入 scope 前 `AddRef`，故 retain 之后 `res.Clear()` 安全。合并过程逐项核对。

**不合并 `busy_guard.go` 与 `com_busy_guard.go`**：纯状态机 vs ComManager 绑定的干净分层，文件名相似但职责不重叠。

**减量归属易被误读**：主体在 `sapgui/` 而非 `utils/`，验收分目录记账。

## 测试策略

项目禁止测试文件，交付门禁为静态检查。因此策略是"把风险压进编译器可覆盖的范围"：

1. 每条工作流独立 `go build ./...` + `go vet ./...` 后单独提交
2. 导出面基线对比：`go doc -all ./utils | grep -E '^(func|type) '`，重构前后各 1 份逐行 diff，差异必须仅为预期的删除/降级/改名三类
3. 四份策略字面量逐字段对照 design.md 差异表 6 行，确认无维度丢失
4. `sapgui/` 中 `utils.GetComManager()` 残留数与基线 747 的差值核对，应仅剩 STA 内部用途
5. COM 引用计数纪律逐项核对：`AddRef` 时序、`res.Clear()` 时序、defer 顺序
6. 分目录净减量统计
7. 不做真机 SAP 抽验，记为已知待验债务

## Spec Patch

无。本 change `skip_specs: true`。现有 4 个 spec 均只规定 MCP coordinator 响应契约，未规定 utils COM 层内部结构、Busy 门控 TTL 或调用脚手架形态；三个缺陷修复只改变内部状态记录、日志与 COM 往返次数，不改变任何 MCP 可观测响应。
