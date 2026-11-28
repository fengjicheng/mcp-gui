## Context

动机与问题清单见 `proposal.md — Why`，此处不重复。本节只列约束边界。

**包依赖形态（硬约束）**：`utils` 与 `config` 都是叶子包，互不依赖；接线由 `main.go` / `handle/pipe_worker_windows.go` 经 `sapgui.Init()` 完成（`sapgui → utils` 单向）。当前唯一的运行时参数注入通道是 `sapgui.Init(taskTimeout ...time.Duration)` → `utils.SetTaskTimeout()`。

**STA 亲和性（硬约束）**：`comSTAState` 持有的 `sap` / `engine` / `requestScopes` / `eventSink` 只能在 STA worker goroutine 内访问。`detachStuckSTAWorker`（`commanager.go:433`）依赖"整组 tasks/stop/done/sta 原子替换"来实现超时后的惰性重建——任何把 state 拆散给多个持有者的方案都会破坏该原子性。

**演进约束**：`commanager.go:121-123` 注明单 sink 是有意设计，"多 sink 只需把该字段换为 registration map"。下一个已规划 change 需要多 sink 共存。

**回归网缺口**：项目禁止测试文件，门禁只有 `go build` / `go vet` / `go fmt`。上一轮重构的改动是编译器可捕获的机械变换；本轮涉及状态所有权迁移，编译器捕获不到"所有权划分是否仍满足 STA 亲和性"。

## Goals / Non-Goals

**Goals（设计层面，proposal 范围之外的补充边界）：**

- 拆解后的类型划分要让"下一个多 sink change"变容易，而非变难——事件订阅所有权必须有明确归属，且能从单 registration 平滑扩为 map。
- 消除重复时优先选**零运行时开销**的方案；不接受"为了少写一份代码而引入空转唤醒"。
- 配置注入不得破坏 `utils` 的叶子包属性。

**Non-Goals（设计层面）：**

- 不把 `utils` 拆成多个子包。子包会改变导入路径并引入循环依赖风险，收益（可见性隔离）可用同包内未导出类型达成。
- 不引入依赖注入框架或接口抽象层。当前每个职责只有一个实现，接口化只会重演 `variantToStringSliceWith`（`com_helpers.go:147`）那种"注入点只有一个实现"的空抽象。
- 不改变 `runSTACallWithPolicy` 七步管道的步骤顺序与 defer 注册顺序（上一轮已逐字段对照落地，本轮只改策略的**表达形式**）。

## Decisions

### D1 — 同包内拆为未导出协作类型，`ComManager` 降为门面

**决定**：在 `utils` 包内把职责拆为 4 个未导出类型（STA 执行器、Busy 守卫绑定层、请求作用域缓存、COM 调用管道），`ComManager` 保留为 Facade，仅持有协作者并转发。`GetComManager()` 单例语义、既有方法集、`sapgui.Init()` 调用链均不变。

**为什么不是别的**：

| 方案 | 否决理由 |
|------|---------|
| 仅把不用 receiver 的方法降为包级函数 | 只处理了 `isOleError` / `ToBool` / `ToInt32` 三处表象，10 项职责仍在一个类型上 |
| 拆为独立子包 `utils/com/sta` 等 | 改导入路径；且 Busy 守卫需要调用管道、调用管道需要 STA 执行器、请求作用域需要 STA state，跨包会形成循环依赖，必须再引入接口层来打破——为拆而拆 |
| 拆为独立**导出**类型 | 扩大导出面，与"导出面冻结"目标相悖；调用方无一需要直接持有这些类型 |

**代价**：同包内拆分不提供编译期的可见性隔离，纪律靠约定维持。接受——收益是职责边界清晰，而非物理隔离。

### D2 — `comSTAState` 保持单一所有权，归 STA 执行器

**决定**：`comSTAState` 整体归 STA 执行器所有。其他协作者不持有 state 分片，一律通过执行器提供的"在 STA 内执行"入口（现有 `runInSTAState` / `runInSTAStateContext` 的内部形态）访问。

**理由**：`detachStuckSTAWorker` 的正确性建立在"state 与 tasks/stop/done 同生共死、整组替换"之上（`commanager.go:433-449` 只在 `m.tasks == stuckTasks` 时才解绑，避免误伤重建后的 worker）。若把 `requestScopes` 交给缓存类型、`eventSink` 交给订阅类型各自持有，超时重建时就需要多方协调回滚——把一个当前正确的原子操作变成分布式问题。

**被否决的替代**：各协作者各持 state 分片。否决理由如上。

**对多 sink 演进的影响**：`eventSink` 字段仍留在 `comSTAState` 内，升级为 `map[IID]*staEventSinkRegistration` 时只动执行器内部，不触碰其他协作者。演进路径保留 ✓

### D3 — 超时并入 `ComExecutionContext`，用可选值而非零值哨兵

**决定**：`ComExecutionContext` 增加可选超时（指针或等价的"已设置"标记），`nil`/未设置时回退到进程级配置值。`SetTaskTimeout` / `TaskTimeout()` / `COMTaskTimeout()` 三个既有导出保持签名不变，语义变为"进程级默认值"。

**为什么不用 `Timeout time.Duration` 零值哨兵**：`ComExecutionContext` 有 `snapshotComExecutionContext`（`com_execution_context.go:72`）做逐字段复制，还有 `NewComExecutionContext` / `NewScopedComExecutionContext` 两个构造点。零值 `0` 既可能表示"没设置"也可能表示"立即超时"，正是 `staCallPolicy` 已经踩过的坑——它不得不用 `init()` panic 来兜零值陷阱（`com_methods.go:92-103`）。同一个包内不应重复同一个错误。

**与 `ComTaskPolicyWaitForCompletion` 的关系**：该策略走 `context.WithoutCancel`，本就不设 deadline（`commanager.go:474-476`）。超时值对它无意义，二者是**互斥维度**而非叠加维度。设计上须显式表达这一点，不能让"设了 timeout 又选了 WaitForCompletion"变成静默忽略。

**开放点（留给 Design Doc）**：互斥关系的表达形式——是让策略本身携带超时（`ComTaskPolicy` 从枚举升为带载荷的类型），还是保持两字段但在构造器内校验。两种都不改变本文档的其余决策与任务拆分。

### D4 — 配置经新增的单一注入入口，不让 `utils` import `config`

**决定**：新增一个 utils 侧的调优参数聚合类型 + 单个 setter，由 `main.go` / `pipe_worker` 在现有 `sapgui.Init()` 附近调用。`utils` 不 import `config`。

**为什么不扩 `sapgui.Init` 变参**：`Init(taskTimeout ...time.Duration)` 已经是变参，再加参数会退化成位置依赖的 `Init(t1, t2, t3)`——不可读且无法向后扩展。且 `sapgui.Init` 是导出 API。

**为什么不让 `utils` import `config`**：会把叶子包变成依赖节点。当前 `utils` 无项目内依赖，这是它能被 `sapgui`(88 文件) 和 `handle`(66 文件) 双向消费而不产生循环的原因。

**默认值处理**：聚合类型的未设置字段回退到既有常量值（Busy TTL 200ms / 10s）。**配置化 ≠ 改默认值**——不注入时行为与重构前逐字一致。

### D5 — STA 主循环用 nil channel 合并双分支，而非引入无条件轮询

**决定**：把 `commanager.go:220-255` 的 sink / 无 sink 双 `select` 合并为单个 `select`，泵 tick 用**每轮按需置为 nil 的 channel** 表达：

```
每轮循环:
  if 有 sink { 排空消息; pump = time.After(pumpInterval) }
  else       { pump = nil }        // 从 nil channel 接收永久阻塞
  select { case <-stop; case task := <-tasks; case <-pump }
```

**为什么这样**：Go 中从 `nil` channel 接收永久阻塞，因此无 sink 时该 case 等价于不存在——**得到与当前纯阻塞 `select` 逐字等价的行为，零空转唤醒**，同时把派发逻辑从两份收敛为一份。

**为什么不用无条件 tick**：无 sink 时每秒 100 次空唤醒，是为了少写一份代码而付出的持续运行时代价。本 change 的目标是精简设计，不是精简字符数。

**为什么每轮重建而非复用 ticker**：`eventSink` 可在循环运行期间由 `ReplaceSTAEventSink` 任务动态设置/清除，一次性创建的 ticker 无法响应该变化。每轮 `time.After` 的分配与当前实现（`commanager.go:239`）完全相同，非新增开销。

### D6 — `staCallPolicy` 改构造器/选项模式，把零值约束移到编译期

**决定**：保留四种调用形态各一份策略描述符的**结构**（上一轮的正确成果），只改**表达形式**：构造器强制提供 `invoke` 与 `baseKind`，`logVerbosity int` 魔数替换为具名类型，散在管道里的 10 处 `>= 1` / `>= 2` 收敛为语义化判定，`init()` 的 panic 守卫随之删除。

**为什么不推翻重来**：`runSTACallWithPolicy` 是 `2026-08-15-refactor-utils-com-layer` 合并 4 份重复脚手架的成果，方向正确。本轮是打磨落地形态，不是回退——退回四份脚手架会重新引入该 change 修复的策略漂移。

**为什么不改用接口 + 四个实现类型**：四种形态的差异是**数据**（5 个维度取值）而非**行为**，唯一的行为差异 `invoke` 已经是闭包字段。接口化会把一张 5 列对照表拆成 4 个分散的类型，反而更难核对——上一轮之所以写"四份全字段显式策略字面量，逐字段对照 design.md 差异表"正是为了保持可核对性。

### D7 — 导出面策略：既有签名冻结，允许最小新增

**决定**：既有导出符号的签名逐字冻结；D4 需要的配置注入入口是**新增**导出，允许，但必须显式列举并单独审查。

**验收口径修正**：`go doc -all ./utils` 的重构前后对比口径为「既有符号逐行一致 + 新增符号显式列举」，而非 proposal 初稿写的「集合逐行一致」——后者与 D4 冲突。以本决策为准。

## Risks / Trade-offs

| 风险 | 缓解 |
|------|------|
| 状态所有权迁移破坏 STA 亲和性，编译器捕获不到 | D2 把 `comSTAState` 保持为单一所有权，不做分片——从设计上消除该风险类别，而非靠事后核对 |
| 职责拆解使多 sink 演进变难，阻塞下一个已规划 change | D2 显式保留 `eventSink` 在 `comSTAState` 内；Design Doc 须给出升级为 registration map 的具体路径作为验收项 |
| 拆解后 AddRef/Release 配平漂移，无测试网可捕获 | 请求作用域的 5 个入口（`cacheRequestDispatchOnSTA` / `retainRequestDispatchOnSTA` / `invalidateExecutionScopeOnSTA` / `releaseExecutionScope` / `releaseRequestScopes`）在 Design Doc 中逐点列出迁移前后的引用计数流，作为核对清单 |
| 分层提交后中间态可能不可构建 | 每层提交前独立跑 `go build ./...`，不接受"最后一起过"的提交序列 |
| 超时语义在 `execution == nil` 路径上漂移 | D3 明确未设置即回退进程级默认值；该路径覆盖当前 100% 的调用（无调用方设过 per-call 超时），是行为兼容的基线 |
| Busy TTL 配置化被误当作调优机会顺手改默认值 | proposal 与 D4 双处写明「配置化 ≠ 改默认值」；不注入时行为逐字一致 |

**主要 trade-off**：D1 选择同包内拆分，放弃了编译期可见性隔离，换取导入路径不变与零循环依赖风险。在"导出面冻结 + 无回归网"的约束下，把可控的机械变换最大化、把不可控的结构性变更最小化，是正确的取舍方向。

## Migration Plan

分层提交，每层独立可构建、可回退：

1. **死代码与死分支清理** — 纯删减，编译器全覆盖，风险最低，先做以缩小后续手术面
2. **常量收敛** — 内联字面量提升为具名常量，纯提取
3. **配置注入通道**（D4）— 新增聚合类型 + setter + 接线，此时仍不改变任何默认值
4. **超时参数化**（D3）— `ComExecutionContext` 承载超时
5. **STA 主循环合并**（D5）— 独立成层，便于单独回退（唯一触及热路径调度的改动）
6. **`staCallPolicy` 形式化**（D6）— 独立成层
7. **职责拆解**（D1 + D2）— 最后做，此时目标已静止

**回滚策略**：任一层出问题按 commit 粒度回退，不影响已落地的前序层。第 7 层是最大手术，若需回退不牵连 1-6 层的收益。

## Open Questions

- D3 中「超时与 `ComTaskPolicyWaitForCompletion` 互斥关系」的具体表达形式（策略带载荷 vs 构造器校验）。两种选择都不改变本文档其余决策、迁移分层与任务拆分，可在 Design Doc 阶段定夺。
- 消息泵 tick、父链遍历深度、BSTR 长度上限三项是止于具名常量还是继续进配置。三者都不是运行时调优热点（与 Busy TTL 不同），且无论选哪个都落在 D4 已建立的通道内，不改变任务结构。
