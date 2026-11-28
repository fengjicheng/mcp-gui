## 1. 基线与证据固定

- [x] 1.1 记录重构前基线：`go build ./...`、`go vet ./...`、`gofmt -l .` 三项输出存档，确认起点干净
- [x] 1.2 生成导出面基线快照 `go doc -all ./utils`，落盘为对比基准（`design.md — D7` 的验收口径依据）
- [x] 1.3 记录 `utils/` 各文件行数基线（当前 18 文件 3291 行），供收尾时统计净变化

## 2. 死代码与死分支清理（迁移第 1 层）

- [x] 2.1 删除 `containsAny`（`utils/com_errors.go:31`）——全仓零调用者
- [x] 2.2 删除 `isApplicationTreeMutation`（`utils/com_busy_guard.go:108`）——全仓零调用者
- [x] 2.3 删除 `sapProcessInfo.ParentPID` 字段及其赋值（`utils/sap.go:60,93`）——只写不读；`sapProcessInfo` 与 `getSapLogonProcessInfo` 已整体退化，`IsSapGuiRunning` 直接返回 bool
- [x] 2.4 删除 `busyGuard` 懒初始化的 3 份死分支（`utils/com_busy_guard.go:24-26 / 33-35 / 82-84`）——单例构造 `commanager.go:126` 已保证非 nil
- [x] 2.5 删除 `ToBool` / `ToInt32` 的方法转发外壳（`utils/commanager.go:627-631`），保留包级函数。已核验全仓零方法形态调用点（129 处 `utils.ToBool`/`utils.ToInt32` 均为包级形态）
- [x] 2.6 把 `isOleError` 从 `*ComManager` 方法降为包级纯函数（`utils/com_errors.go:19`，不使用接收者），同步更新 `formatError:49` 调用点；`strings` 导入随 `containsAny` 一并删除
- [x] 2.7 收敛写了 3 遍的反向释放循环（`utils/com_locator_target.go:63-66 / 70-73 / 87-89`）为单一辅助 `releaseAllReverse`
- [x] 2.8 本层验证：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出；导出面声明行 59 → 57，差异恰为 `ToBool`/`ToInt32` 两个方法转发，无第三处

## 3. 常量收敛（迁移第 2 层）

- [x] 3.1 消息泵 tick 从内联字面量提升为具名常量 `staPumpInterval`（`utils/commanager.go`）
- [x] 3.2 父链遍历深度上限提升为具名常量 `maxSessionParentWalkDepth`（`utils/com_dispatch.go`）
- [x] 3.3 BSTR 长度上限与兜底缓冲提升为具名常量 `maxBSTRLength` / `bstrFallbackScanLength`（`utils/com_helpers.go`）
- [x] 3.4 本层验证：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出；diff 核验四组取值（16 / 65536 / 4096 / 10ms）与提升前逐字相同；导出面声明行无变化

## 4. 配置注入通道（迁移第 3 层，`design.md — D4`）

- [x] 4.1 在 `utils` 新增 `ComTuning` 聚合类型 + `ApplyComTuning` setter（`utils/com_tuning.go`）；未设置字段回退到 `defaultBusyGuardReadTTL`/`defaultBusyGuardUncertainTTL`。已核验 `utils` 未 import `config`
- [x] 4.2 `busyGuardReadTTL` / `busyGuardUncertainTTL` 由包级常量改为读取器函数，默认值仍为 200ms / 10s
- [x] 4.3 在 `config/ConfigType.go` 新增 `BusyGuardReadTTLMillis` / `BusyGuardUncertainTTLSecond`，`config/config.go` 新增两个默认值常量与 `<= 0` 回填，风格对齐既有 `comTaskTimeoutSeconds`
- [x] 4.4 在 `main.go`（`sapgui.Init` 之前）与 `handle/pipe_worker_windows.go` 的 `initPipeWorkerSapgui` 接线；未扩 `sapgui.Init` 变参
- [x] 4.5 tick / depth / BSTR 三项**止于具名常量，不进配置**（Design Doc §5 判据：防御性上限 vs 策略参数）。第 3 组 3.1–3.3 即终态，无后续动作
- [x] 4.6 本层验证：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出；四个默认值（utils 侧 200ms/10s、config 侧 200/10）与重构前逐字一致；导出面声明行新增恰为 `ApplyComTuning` 与 `ComTuning` 两项，无第三处

## 5. 超时参数化（迁移第 4 层，`design.md — D3`）

- [x] 5.1 `ComExecutionContext` 增加未导出 `timeout time.Duration`，构造时快照进程级超时。未用零值哨兵：`taskTimeout()` 对 `<= 0` 回退进程默认值，语义为"未设置"而非"立即超时"
- [x] 5.2 `snapshotComExecutionContext` 已逐字段复制 `timeout`；注释标注 locator 派生链每跳都经此函数，遗漏会让派生目标超时静默归零
- [x] 5.3 `NewComExecutionContext` 快照超时；`NewScopedComExecutionContext` 内部调用前者自动继承。外部 4 处构造点签名不变，无需改动
- [x] 5.4 `runInSTAWithExecutionContext` 的 Bounded 分支改读 `execution.taskTimeout()`；`execution == nil` 经 nil 接收者安全回退 `COMTaskTimeout()`
- [x] 5.5 互斥已核验：`WaitForCompletion` 分支仅 `context.WithoutCancel`，`taskTimeout()` 只出现在 `else`（Bounded）分支，不存在"设了却被静默忽略"
- [x] 5.6 `SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 三个导出签名不变（导出面声明行 diff 为空）
- [x] 5.7 本层验证：三条门禁均无输出；导出面零变化；已核验全部 execution 构造点（`pipe_worker_windows.go:161/2359`、`pipe_worker_protocol.go:63`）均在 `ensurePipeWorkerSapgui()`（`:110`）之后，快照取到配置值。`examples/` 两处不经 `sapgui.Init`，快照默认 20s，与重构前读全局默认值行为一致

## 6. STA 主循环合并（迁移第 5 层，`design.md — D5`）

- [x] 6.1 已用 nil channel 技巧把双 `select` 合并为单个 `select`：有 sink 时排空消息并 `pump = time.After(staPumpInterval)`，无 sink 时 `pump` 保持零值 `nil`
- [x] 6.2 零空转唤醒已核验三要点：`var pump <-chan time.Time` 声明为 nil（`:235`）、仅在 `state.eventSink != nil` 分支内赋值（`:241`）、`case <-pump` 分支体为空（`:253`）。从 nil channel 接收永久阻塞，无 sink 时不产生任何定时器，与合并前纯阻塞 `select` 逐字等价
- [x] 6.3 `pump` 每轮循环重建，可响应 `ReplaceSTAEventSink` / `ClearSTAEventSink` 在运行期间对 `eventSink` 的设置与清除；未使用一次性 Ticker（理由已写入代码注释）
- [x] 6.4 合并后 `case <-stop` / `case task := <-tasks` / `rejectStoppedSTATask` / `runSTATask` 各出现 1 次（合并前各 2 次），调用顺序与守卫语义不变
- [x] 6.5 本层验证：三条门禁均无输出；导出面零变化；独立成 commit

## 7. `staCallPolicy` 形式化（迁移第 6 层，`design.md — D6`）

- [x] 7.1 已引入 `newSTACallPolicy(baseKind, invoke, staCallOptions)`：`baseKind` 与 `invoke` 为必填形参，遗漏是**编译错误**（取代运行时 panic 守卫）
- [x] 7.2 `logVerbosity int`（0/1/2 魔数）替换为 `comLogVerbosity uint8`，取值 `logErrorOnly`（零值，安全默认）/ `logAllPhases`。**死取值 `logSilent=0` 删除后 `>= 1` 恒真**，5 处条件包裹直接消除；剩余 5 处 `>= 2` 收敛为 `policy.logsAllPhases()`。`logVerbosity >=` 零残留
- [x] 7.3 已删除 `init()` panic 零值守卫（`grep -c "^func init()"` 返回 0）
- [x] 7.4 四份策略描述符结构保持不变，未退回四份脚手架
- [x] 7.5 七步管道顺序（Step 1–8）与三个 defer 注册顺序（`releaseTarget` → `releaseParams` → `res.Clear`）逐字未变
- [x] 7.6 本层验证：四份策略 24 个字段值逐一核对与重构前一致（显式传入 8 项 + 依赖零值 16 项，取值相同）；三条门禁均无输出；导出面零变化

## 8. 职责拆解（迁移第 7 层，`design.md — D1 + D2`）

- [x] 8.1 已创建 `utils/sta_executor.go` 定义 `staExecutor`（持 `mu`/`tasks`/`stop`/`done`/`running`/`sta`/`nextTaskID`/`taskTimeout`/`eventSinkQuarantine`）；`comTask`/`comResult`/`staEventSinkRegistration`/`comSTAState` 类型定义一并迁入
- [x] 8.2 `comSTAState` 归 `staExecutor` 单一所有：`tasks`/`stop`/`done`/`sta` 四字段经 grep 核验**完全封装在 `sta_executor.go` 内**，包内其他文件零访问；其他协作者一律经 `runInSTAState` / `runInSTAStateContext` 的任务闭包获得令牌
- [x] 8.3 `ComManager` 已收口为纯 Facade：结构体只持 `executor`/`busy`/`pipeline` 三个协作者指针、**零 COM 状态**，12 个方法全部为转发。`GetComManager()` 仍返回进程级单例 `manager`
- [x] 8.4 4 个 Busy 绑定方法已迁到新类型 `busyBinding`（持 `*busyGuard`）。`busy_guard.go` 保持为不依赖 ComManager 的纯状态机，两文件**仍分立**（既有分层决策已遵守）
- [x] 8.5 请求作用域缓存全部迁移为 `comSTAState` 方法（`cacheDispatch` / `retainDispatch` / `invalidateScope` / `scopeBusyChecked` / `markScopeBusyChecked`；`releaseRequestScopes` 本就是其方法）。引用计数核验：8 条可执行语句（`AddRef` ×3、`Release` ×1、`delete` ×3、`clear` ×1）重构前后**逐条对应、顺序一致、内容逐字相同**；红旗 grep 显示 diff 中出现 `AddRef`/`Release` 的行全为新增注释，无任何引用计数代码变更。`retainDispatch` 的 AddRef 必要性已写入注释
- [x] 8.6 调用管道已迁到新类型 `callPipeline`（持 `*staExecutor` + `*busyBinding`，自身无状态）：`runSTACallWithPolicy`、`callMethodConverted`、`getPropertyConverted`、5 个导出调用方法与 6 个内部转换方法全部改为 `p *callPipeline` 接收者。附带：`formatError` / `logCOMPhase` 不使用接收者，降为包级函数（与 Task 1 的 `isOleError` 同类）
- [x] 8.7 `detachStuckWorker` 的"整组 tasks/stop/done/sta 原子替换"语义与幂等守卫（`if e.tasks != stuckTasks`）逐字保留；令牌化后孤儿任务只能操作派发时快照的原 state，与 `runInSTAStateContext` 声明的意图恢复一致（原先二者矛盾）
- [x] 8.8 多 sink 演进路径已保留并经 grep 证明：`eventSink` 仅被 `sta_executor.go`（7 处）与 `com_event_sink_windows.go`（9 处）触碰，**`busyBinding` 与 `callPipeline` 零命中**。升级为 `map[ole.GUID]*staEventSinkRegistration` 只需动这两个文件：字段声明、泵门控（`!= nil` → `len(...) > 0`）、`releaseAll` 外层加 range、`ReplaceSTAEventSink`/`ClearSTAEventSink` 加 IID 键。`staEventSinkRegistration` 聚合语义未改动
- [x] 8.9 `sapgui.Init()` 调用链未变：`utils.GetComManager()` → `manager.SetTaskTimeout(...)` → `manager.Start()` 三步逐字保留；`var manager` 仍是进程级单例
- [x] 8.10 本层验证：三条门禁均无输出；导出面声明行与令牌化后逐行一致（零变化）

**第 7 层附加成果**：
- `stateOnSTA()` 与 `scriptingEngineOnSTA()` 已删除，全仓零残留 ⟹ 「在任务内重读执行器 state 字段」在代码中**不可表达**，Design Doc §1.3 的数据竞争与语义矛盾同时消除
- A 类 27 个签名接收 `*comSTAState` 令牌；B 类 9 个函数签名**逐字未变**（已 grep 核验）
- 顺带清理：`(m *ComManager) runInSTA` 与 `runInSTAContext` 令牌化后失去调用者，一并删除
- `commanager.go` 由 631 行降至约 170 行

## 9. 收尾验证

- [x] 9.1 完整门禁：`go build ./...` + `go vet ./...` + `gofmt -l .` 三条均无输出
- [x] 9.2 导出面终检：声明行 59 → 59，差异**恰为计划预期的三类，无第四类**——删除 `ComManager.ToBool` / `ComManager.ToInt32` 两个方法转发（Task 1）、新增 `type ComTuning`（Task 3）、新增 `func ApplyComTuning`（Task 3）
- [x] 9.3 非目标核查全部守住：两个探针函数仍独立（`ProbeSessionBusyByID` / `ReadIdleSessionIdentityByID`）；`busy_guard.go` 与 `com_busy_guard.go` 仍分立；`staEventSinkRegistration` 三字段聚合语义未改动；Busy TTL 默认值仍为 `200 * time.Millisecond` / `10 * time.Second`；`utils` 不 import `config`
- [x] 9.4 调用点范围核查：**`sapgui/` 零改动**（88 文件、1500+ 调用点全部未动）；`handle/` 仅 `pipe_worker_windows.go` 增 6 行配置注入接线；其余改动全部落在 `utils/`、`config/`、`main.go`、`docs/`
- [x] 9.5 统计：`utils/` 3291 行 / 18 文件 → 3454 行 / 20 文件，净 **+163 行**（verify 阶段实测更正：先前的 +152 统计于最终审查修复 `onTaskTimeout` 之前，已过时）。本 change 目标非减行数，增量来自新增配置注入能力（`com_tuning.go` 72 行）与把隐含约束写成显式设计注释；死代码删除净减 61 行。职责拆解后的类型清单：`staExecutor`（线程/队列/消息泵/detach）、`comSTAState`（STA 资源 + 请求作用域 + 能力令牌）、`busyBinding`（Busy 门控绑定）、`callPipeline`（七步管道 + 四份策略）、`ComManager`（纯 Facade，零 COM 状态，12 个转发方法）
- [x] 9.6 待验债务与局限（Design Doc §10.2）：
  - COM 层行为的真机 SAP 确认未纳入门禁，与 `2026-08-15-refactor-utils-com-layer`、`2026-08-17-fix-event-sink-com-safety` 两个归档 change 做法一致
  - 能力令牌证明"持有 state"，**不证明"位于该 goroutine"**——真正的 OS 线程亲和性无法由 Go 类型系统表达；缓解是收窄产出点（`state := e.sta` 全仓仅 1 处，在 `runtime.LockOSThread()` 的 goroutine 创建的 state 上）
  - 数据竞争的消除是**结构性论证**（无锁读取点已不存在），非 `-race` 实测——项目无法运行测试二进制
