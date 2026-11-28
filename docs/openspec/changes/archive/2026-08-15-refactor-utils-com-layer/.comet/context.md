# Comet Design Handoff

- Change: refactor-utils-com-layer
- Phase: design
- Mode: compact
- Context hash: 8b972882909f37f7c888846118dc7514f78175fa273d6968201f8e6d714f9aa0

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## docs/openspec/changes/refactor-utils-com-layer/proposal.md

- Source: docs/openspec/changes/refactor-utils-com-layer/proposal.md
- Lines: 1-79
- SHA256: f92cfde57c7c79967898a4b9851c743229b96eb6db2426844dcff290637aaa6c

```md
## Why

`utils/` 是 17 个文件、3095 行、66 个导出名，承担 SAP GUI COM 层的全部基础能力（STA 线程、调用脚手架、定位、生命周期、Busy 门控、类型转换），被 `handle/`（66 文件）与 `sapgui/`（88 文件）全量消费。经实测存在结构性冗余和三个已定位缺陷：

- `com_methods.go` 有 **4 份几乎逐行重复的 STA 调用脚手架**（`callMethodConverted`、`getPropertyConverted`、`GetLocatorProperty`、`PutVoidProperty`），每份重复 resolve-target → resolve-params → busy-guard → invoke → retain → clear → convert 七步，且四份的日志、retain 与 mutating 标记策略已出现漂移。
- 13 个 HRESULT 常量（`commanager.go:35-49`）全仓库 **零裸引用**（此前 grep 计数全部来自 `ole.` 前缀同名常量误匹配）。
- 66 个导出名中 **20 个零外部引用**，但无一是真死代码——全部在 utils 内部有调用者，属于该降级为非导出而未降级。
- `sapgui/` 有 **884 处 `mgr.X(...)` 方法形态调用**与 **744 行 `mgr := utils.GetComManager()` 句柄声明**。其中 879 处存在或可补齐包级等价入口，句柄行纯属样板。
- 缺陷 1：`checkSessionBusyOnCOMThread`（`busy_guard.go:251`）把"会话正常忙"当作 error 返回 `(true, error)`。该值传入 `recordProbe`（`:130`）后命中 `err != nil` 分支提前 return，导致 `:134` 的 "session busy" 与 `:137` 的 "session recovered" 日志在忙态下**永远不可达**，忙态被误报为 "probe failed"。
- 缺陷 2：`resolveSessionDispatch`（`com_dispatch.go:45-47`）读取 Parent 失败时返回 `nil, false, nil` **吞掉 COM 错误**，与"未找到 session""递归深度耗尽"三种语义不可区分，Busy 门控静默跳过且日志无真实原因。
- 缺陷 3（影响最大）：`classifyCOMOperation`（`busy_guard.go:151-156`）的匹配表是 `"putproperty"` / `"getproperty"`，而四个调用点传入 `"CallMethodConverted"` / `"GetPropertyConverted"` / `"PutVoidProperty"` / `"GetLocatorProperty"`，仅第四个命中。`GetPropertyConverted` 退化到成员名启发式后，`Text`、`Name`、`Changeable` 等无 `get`/`is` 前缀的属性名被判成 **Mutating**，于是每次普通属性读取都强制一次新鲜 COM `Busy` 探测，`busyGuardReadTTL = 200ms` 读缓存在最热的 GetProperty 路径上完全失效。

现在做的理由：COM 层是全部 36 个 MCP 工具的公共底座，脚手架策略漂移会持续放大；三个缺陷都在诊断与性能路径上，缺陷 3 直接影响 DOM 快照构建的 COM 往返次数。

## What Changes

- **收敛调用脚手架**：4 份脚手架合并为单一参数化 STA 调用管道，四种调用形态各由一份显式策略描述符字面量承载差异。
- **操作分类改为编译期携带**：移除 `classifyCOMOperation` 的操作标签字符串匹配分支，成员名启发式只保留用于方法名判读。**修缺陷 3**。
- **删除死代码**：移除 13 个零裸引用 HRESULT 常量。
- **导出面降级**：约 20 个零外部引用导出降级为非导出，导出面 66 → 约 46（−30%）。`ComTaskPolicy`（常量外部引用 5 次）、`SessionBusyProbe`、`IdleSessionIdentity`（外部使用的导出函数返回类型）必须保持导出。
- **消除调用点句柄样板**：新增 4 个包级包装（`CallMethodValue`、`GetPropertyValue`、`ToBool`、`ToInt32`），把 `sapgui/` 879 处 `mgr.X(...)` 转为 `utils.X(...)`，随之删除约 739 行 `mgr := utils.GetComManager()` 句柄声明。**BREAKING** — 用户已确认允许改调用方。保留 5 处 STA 内部方法（`RunInSTA`、`SetSTAEventSink`、`ScriptingEngineOnSTA`、`ClearSTAEventSink`）的句柄。
- **合并同构实现**：`ToBool` / `ToInt32`（`commanager.go:492-539`，48 行、receiver 未使用、switch 分支同构）收敛为单一数值转换；`readStringPropertyOnSTA`（`com_session_probe.go:302`）归并到 `rawPropertyString`（`com_conversion.go:23`）。
- **探针窄去重**：抽取 `ProbeSessionBusyByID`（`:134-149`）与 `ReadIdleSessionIdentityByID`（`:199-214`）共享的错误尾巴与 `activePhase` 管道；**保留各自的 STA 结构与单 task 原子性**。
- **统一同义导出名**：`GetStringProperty`（外部 101 处）与包级 `GetPropertyString`（外部 1 处）收敛为单一名称。
- **对齐超时默认值**：`defaultCOMTaskTimeout = 2min`（`commanager.go:58`）与 `config` 的 20s 默认值收敛到单一事实源。
- **修缺陷 1**：内部区分"忙"与"错误"，使忙态走正确的状态记录与日志分支。**行为变更（有意）** — 日志级别与文案改变，对调用方返回的错误契约不变。
- **修缺陷 2**：`resolveSessionDispatch` 向上传播 COM 错误。**行为变更（有意）** — 新增诊断日志，门控跳过决策结果不变。

明确不做（非目标）：

- **不归并高频导出符号本身**。经实测：合并 5 个 `Call*` 方法删约 40 行薄包装但需补回约 30 行类型分派，utils 净减约 10 行，而调用点是改写非删除，总行数基本不变。该杠杆不成立，已排除。
- **不把探针并入统一管道**。一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，STA worker 串行取任务，故 `ReadIdleSessionIdentityByID` 的"先读 Busy 再读身份"在单 task 内原子。拆开会让 Busy 在两次读取间翻转，违反 `debugger-lifecycle` 的「禁止并发 Busy probe 和普通 COM action」，并丢失 MCP 可观测的 `probe_phase` 字段。
- 不改变任何 MCP 工具的请求参数、响应结构或错误文案
- 不改变 STA 单线程串行模型、进程隔离模型或 Busy 门控的判定语义（TTL 取值、uncertain 语义、bypass 清单）
- 不改变 COM 引用计数策略（现有 AddRef/Release 配平已确认正确）
- 不合并 `busy_guard.go` 与 `com_busy_guard.go`（纯状态机 vs ComManager 绑定的干净分层）
- 不新增测试文件（项目交付门禁为 build + 静态检查）
- 不重构 `handle/` 或 `sapgui/` 自身业务逻辑，只做导出面收敛与句柄消除所需的机械跟随修改

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

无。现有 4 个 spec（`alv-grid-operations`、`debugger-lifecycle`、`gui-data-export`、`session-state-reporting`）定义的都是 MCP coordinator 的响应契约，均未规定 utils COM 层内部结构、Busy 门控 TTL 或调用脚手架形态。

三个缺陷修复经逐调用点核对，只改变 utils 内部状态记录、日志与 COM 往返次数，不改变任何 MCP 可观测响应：缺陷 1 的 `uncertainUntil` 最终取值不变（忙态本就应保持 uncertain），仅日志分支纠正；缺陷 2 的门控跳过结果不变，仅补充诊断；缺陷 3 使属性读取回归既有 200ms 读 TTL，读取结果不变，mutating 后的 uncertain 机制仍强制新鲜探测作为安全兜底。

句柄消除与导出面降级是调用形态与可见性变更，不改变任何被调用逻辑。

因此本 change 为纯重构，`.openspec.yaml` 设置 `skip_specs: true`，不臆造 spec 增量来满足校验。

## Impact

**直接改动**：`utils/` 17 文件 3095 行，核心集中在 `com_methods.go`（368）、`commanager.go`（539）、`busy_guard.go`（255）、`com_session_probe.go`（326）、`com_dispatch.go`（59）。

**跟随改动**：`sapgui/` 879 处调用形态转换 + 约 739 行句柄删除；`handle/` 少量同义名收敛跟随（`GetStringProperty` 等）。

**净减量分开记账**（避免混淆改动归属）：

```
utils/    −160 ~ −190 行   (3095 行的 5-6%)
sapgui/   −723 行          (739 行句柄 − 16 行新增包级包装)
────────────────────────────────────────────
合计      约 −900 行
```

需要明确：本次要求重构的是 utils，但减量主体（约 80%）落在 `sapgui/` 的句柄样板上；`utils/` 自身只减 5-6%。这是实测后的诚实结论，不是目标缩水。

**导出面**：66 → 约 46 个导出名（−30%）。该项不减行数，收益是公共面收缩、误用路径减少，并让未来的死代码检测变得有意义。

**风险**：`utils/` 是全部 MCP 工具的公共底座，回归会同时影响所有工具；项目禁止测试文件，无自动化回归网。缓解依据：全部改动均为编译器可捕获的机械变换（改名、删句柄、降可见性、形态转换），漏改必然构建失败；配合分层提交与导出面逐符号差异审查。

**验收方式**（用户已确认）：`go build ./...` + `go vet ./...` + `go fmt ./...` 全通过，外加 `go doc -all ./utils | grep -E '^(func|type) '` 的重构前后逐行对比，以及四份策略字面量对照 design 差异表的逐字段核对。不依赖真机 SAP 测试作为门禁。

**已知待验债务**：本次不做真机 SAP 抽验，与项目现有做法一致；COM 层行为的真机确认继续记为待验债务。

```

## docs/openspec/changes/refactor-utils-com-layer/design.md

- Source: docs/openspec/changes/refactor-utils-com-layer/design.md
- Lines: 1-163
- SHA256: e88638f3bdd6b595919dd039b8932930d4097c9529a968381bca37ef21f49bcd

[TRUNCATED]

```md
## Context

动机与问题清单见 `proposal.md - Why`。本节只补充影响方案选型的现状约束。

`utils/` 的 COM 调用链当前形态：

```
调用方 (handle/ 66 文件, sapgui/ 88 文件)
        │
        ▼  11 个导出方法 + 10 个包级委托
┌───────────────────────────────────────────────────────────┐
│ com_methods.go — 4 份独立手写脚手架                          │
│                                                            │
│  callMethodConverted    getPropertyConverted                │
│  GetLocatorProperty     PutVoidProperty                     │
│                                                            │
│  每份都重复同样 7 步：                                        │
│  resolve-target → resolve-params → busy-guard → invoke      │
│  → retain → clear → convert                                │
└───────────────────────────────────────────────────────────┘
        │
        ▼  runInSTAWithExecutionContext (泛型，单一入口，形态正确)
┌───────────────────────────────────────────────────────────┐
│ commanager.go — STA 单线程串行队列                            │
└───────────────────────────────────────────────────────────┘
```

四份脚手架并非逐字相同，差异是本次合并必须逐项保留的语义：

| 差异维度 | callMethodConverted | getPropertyConverted | GetLocatorProperty | PutVoidProperty |
|---|---|---|---|---|
| 传给分类器的标签 | `CallMethodConverted` | `GetPropertyConverted` | `GetLocatorProperty` | `PutVoidProperty` |
| retain 结果 | 仅 ReadOnly/ResolverMeta 时 | 无条件 | 不 retain（只取 Id） | 不适用 |
| 标记 mutating | 按分类结果 | 不标记 | 不标记 | 硬编码 Mutating |
| 记录 Busy 探测 | 不记录 | 记录（`Busy` 属性） | 不记录 | 不适用 |
| 分阶段日志 | 仅失败阶段 | 仅失败阶段 | 全阶段（含 success） | 仅失败阶段 |
| scope 失效 | 按 kind | 不失效 | 不失效 | 按属性名白名单 |

关键约束：

- COM 引用计数当前是**正确**的。`cacheRequestDispatchOnSTA`、`retainRequestDispatchOnSTA` 均在存入 scope 前 `AddRef`，因此 retain 之后 `res.Clear()` 不会造成 use-after-free。这条纪律不能在合并过程中被破坏。
- STA 串行模型、`ComTaskPolicy` 双策略、`detachStuckSTAWorker` 的超时解绑逻辑都已针对调试器冻结场景专门设计过，本次不动。
- 项目禁止测试文件，交付门禁为 `go build ./...` + `go vet ./...` + `go fmt ./...`。没有自动化回归网，方案必须偏向"编译器可证明"的改法。

## Goals / Non-Goals

**Goals:**

- 四份脚手架收敛为单一调用管道，且上表六个差异维度全部由**显式策略字段**承载，不靠隐式字符串推导。
- 消除 stringly-typed 的操作分类耦合，使调用形态与分类结果在编译期确定。
- 让导出面收敛后的每一处调用点改动都是编译器可捕获的（改名/删除而非改语义），把无测试网的风险压到静态检查可覆盖的范围内。
- 三个已定位缺陷在同一次改动中修掉，并在产物中标注为有意的行为变更。

**Non-Goals（设计级边界，范围级非目标见 proposal）:**

- 不引入代码生成、反射或泛型元编程来压缩那 10 个包级委托函数。它们是 900+ 处调用的稳定公共入口，可读性优先于行数。
- 不重新设计 Busy 门控的判定策略（TTL 取值、uncertain 语义、bypass 清单）。只修分类入口的错误接线。
- 不改变 `ComExecutionContext` / request scope 的生命周期模型。
- 不合并 `busy_guard.go` 与 `com_busy_guard.go`。二者是"纯状态机 vs ComManager 绑定"的干净分层，文件名相似但职责不重叠，合并会降低可测性。

## Decisions

### 决策 1：单一参数化 STA 调用管道 + 显式策略描述符

把 7 步流程抽为一个内部函数，四种调用形态各自提供一份策略描述符（调用形态、分类方式、retain 策略、mutating 标记策略、日志详细度、scope 失效判定）。

**为什么不是"保留四份、只抽公共前缀"**：前 3 步（resolve-target / resolve-params / busy-guard）确实可以只抽前缀，但差异恰好分布在后 4 步。只抽前缀会留下四份后半段，策略漂移的根因不消除。

**为什么不是"用 interface 做多态调用形态"**：Go 里为 4 个固定形态引入接口 + 4 个实现类型，行数不降反升，且把编译期已知的分派推到运行时。结构体字段 + 显式分支更短也更可读。

**替代方案（已否决）**：代码生成。四种形态数量固定且不会增长，生成器本身的维护成本高于它省下的行数。

### 决策 2：操作分类改为调用点显式传入，不再靠操作标签字符串匹配

现状是 `classifyCOMOperation(operation, member)` 先匹配 `operation` 字符串，未命中再退化到 `member` 名称启发式。四个调用点传入的标签有三个不在匹配表内（详见 proposal 缺陷 3），导致 GetProperty 路径被误分类为 Mutating，200ms 读缓存在最热路径上失效。

改为：调用形态在编译期已知，直接由策略描述符携带该形态的基线分类；`member` 名称启发式只用于它本来该负责的场景（方法名判读）。

**为什么不是"只把匹配表里的字符串改对"**：那能修掉当次 bug，但保留了同一个陷阱——下次有人改动标签文案（例如为日志可读性调整）就会再次静默错分类，且没有测试会发现。把耦合从字符串移到类型上，编译器就能替代缺失的测试。


```

Full source: docs/openspec/changes/refactor-utils-com-layer/design.md

## docs/openspec/changes/refactor-utils-com-layer/tasks.md

- Source: docs/openspec/changes/refactor-utils-com-layer/tasks.md
- Lines: 1-67
- SHA256: 34ac672ec76f453abdb67b6d0ceb90a15a297f0385d03bd2d69d7a41d0a37312

```md
## 1. 基线与准备

- [ ] 1.1 用 `go doc -all ./utils | grep -E '^(func|type) '` 导出重构前 66 行导出符号基线清单并留档，作为验收 8.1 的逐行比对基准
- [ ] 1.2 记录基线门禁状态：`go build ./...`、`go vet ./...`、`go fmt ./...` 均通过（已确认当前干净）
- [ ] 1.3 记录基线行数：`utils/` 17 文件 3095 行、`sapgui/` 全目录行数，按文件留档，供 8.5 分目录统计净减量
- [ ] 1.4 记录基线句柄数：`sapgui/` 中 `utils.GetComManager()` 747 处、独立句柄声明行 744 行、`mgr.X(...)` 884 处，按方法分布留档

## 2. 工作流 A：删死代码 + 导出面降级

- [ ] 2.1 删除 `utils/commanager.go:35-49` 的 13 个零裸引用 HRESULT 常量（`S_OK`、`E_UNEXPECTED`、`E_NOTIMPL`、`E_OUTOFMEMORY`、`E_INVALIDARG`、`E_NOINTERFACE`、`E_POINTER`、`E_HANDLE`、`E_ABORT`、`E_FAIL`、`E_ACCESSDENIED`、`E_PENDING`、`CO_E_CLASSSTRING`）
- [ ] 2.2 将约 20 个零外部引用导出降级为非导出：`BstrFromVariantVal`、`DetachDispatch`、`DetachIDispatch`、`IsVariantNull`、`VariantToBool`、`VariantToInt32`、`VariantToString`、`IsOleError`、`IsComConnectionLostError`、`NewComLocatorMethod`、`GetSapLocalConfigPath`、`GetSapLogonProcessInfo`、`SapProcessInfo`、`SapUILandscape`，以及零外部方法形态引用的 `GetPropertyBool`、`GetPropertyInt32`、`CallMethodString`、`CallMethodStringSlice`、`GetPropertyString`、`GetLocatorProperty` 方法
- [ ] 2.3 确认 3 个必须保持导出的符号未被降级：`ComTaskPolicy`（常量 `ComTaskPolicyBounded` 外部 4 次、`ComTaskPolicyWaitForCompletion` 外部 1 次）、`SessionBusyProbe`、`IdleSessionIdentity`
- [ ] 2.4 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 3. 工作流 B：同构实现合并 + 常量对齐

- [ ] 3.1 合并 `utils/commanager.go:492-539` 的 `ToBool` / `ToInt32`（receiver 未使用、switch 分支同构）为单一数值转换实现，保持对外语义与错误文案不变
- [ ] 3.2 新增包级 `ToBool` / `ToInt32` 包装（供工作流 E 的 131 处调用使用），`ComManager` 上的同名方法转为转发
- [ ] 3.3 新增包级 `CallMethodValue` / `GetPropertyValue` 包装（供工作流 E 的 390 处调用使用）
- [ ] 3.4 把 `readStringPropertyOnSTA`（`com_session_probe.go:302`）归并到 `rawPropertyString`（`com_conversion.go:23`），错误包装由调用处补齐
- [ ] 3.5 收敛同义导出名 `GetStringProperty`（外部 101 处）与包级 `GetPropertyString`（外部 1 处）为单一名称，同步更新 `handle/` 与 `sapgui/` 调用点
- [ ] 3.6 将 `utils/commanager.go:58` 的 `defaultCOMTaskTimeout = 2min` 与 `config` 的 20s 默认值收敛到单一事实源
- [ ] 3.7 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 4. 工作流 C：STA 调用脚手架收敛（含缺陷 3）

- [ ] 4.1 定义策略描述符类型与配套枚举，显式承载 design 差异表 6 个维度：分类基线（`baseKind`/`classifyBy`）、retain 策略、mutating 标记策略、Busy 探测记录、日志详细度、scope 失效判定
- [ ] 4.2 实现单一参数化 STA 调用管道，覆盖 resolve-target → resolve-params → busy-guard → invoke → retain → clear → convert 七步，保持既有 defer 注册顺序
- [ ] 4.3 写出四份**全字段显式**策略字面量（call / get / put / locator），逐字段对照 design 差异表；显式保留 `GetLocatorProperty` 的全阶段日志（含 success）
- [ ] 4.4 添加 package init 断言防零值陷阱：每份字面量 `invoke != nil` 且 `classifyBy` 取值有效
- [ ] 4.5 修缺陷 3：移除 `classifyCOMOperation`（`busy_guard.go:151-156`）的操作标签字符串匹配分支，分类基线改由策略描述符在编译期携带；成员名启发式仅保留用于方法名判读
- [ ] 4.6 删除 `callMethodConverted`、`getPropertyConverted`、`GetLocatorProperty`、`PutVoidProperty` 四份旧脚手架，改为复用统一管道
- [ ] 4.7 核对 COM 引用计数纪律未变：retain 前 `AddRef`、`res.Clear()` 时序、`releaseTarget` / `releaseParams` 的 defer 顺序均与重构前一致
- [ ] 4.8 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 5. 工作流 D：探针窄去重

- [ ] 5.1 抽取 `ProbeSessionBusyByID`（`:134-149`）与 `ReadIdleSessionIdentityByID`（`:199-214`）共享的错误尾巴与 `activePhase` 管道为泛型辅助
- [ ] 5.2 确认两个探针各自的 STA 结构、COM 步骤顺序与**单 task 原子性未变**；确认未并入统一管道
- [ ] 5.3 确认 `probe_phase` 语义与取值未变（`handle/pipe_worker_windows.go:2879`、`:2903` 为 MCP 可观测字段）
- [ ] 5.4 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 6. 工作流 F：缺陷 1、2 修复

- [ ] 6.1 修缺陷 1：`checkSessionBusyOnCOMThread`（`busy_guard.go:251`）改为返回可区分的忙态信号而非 `(true, error)`，使 `recordProbe`（`:130`）的忙态分支与恢复日志分支（`:134`、`:137`）在忙态下可达
- [ ] 6.2 缺陷 1 配套：由调用点承担"忙 → 对外错误"的转换，确认对调用方返回的错误文案与契约完全不变
- [ ] 6.3 修缺陷 2：`resolveSessionDispatch`（`com_dispatch.go:45-47`）Parent 读取失败时向上传播 COM 错误；`parent == nil` 与 depth 耗尽仍返回"未找到"语义，三条路径可区分
- [ ] 6.4 确认缺陷 2 修复后 `checkBusyGuardOnCOMThread` 的门控跳过决策结果不变，仅日志内容增强
- [ ] 6.5 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 7. 工作流 E：调用点句柄消除（减量主体，约 −723 行）

- [ ] 7.1 确认工作流 B 已提供全部 4 个包级包装（`CallMethodValue`、`GetPropertyValue`、`ToBool`、`ToInt32`），否则本层不可开始
- [ ] 7.2 逐函数确认 `mgr` 的全部用途均可包级化；仅含 STA 内部方法（`RunInSTA` 2、`SetSTAEventSink` 1、`ScriptingEngineOnSTA` 1、`ClearSTAEventSink` 1）的函数保留句柄
- [ ] 7.3 按文件分批把 `sapgui/` 879 处 `mgr.X(...)` 转为 `utils.X(...)`，禁止全局正则替换
- [ ] 7.4 删除随之失效的约 739 行 `mgr := utils.GetComManager()` 句柄声明
- [ ] 7.5 每个文件批次结束时 `go build ./...` 通过；本层可分多次提交
- [ ] 7.6 `go vet ./...` 通过后完成本层

## 8. 验收

- [ ] 8.1 用 `go doc -all ./utils | grep -E '^(func|type) '` 导出重构后清单，与 1.1 基线逐行对比，确认差异仅为预期的删除（2.1）、降级（2.2）、改名（3.5）三类
- [ ] 8.2 四份策略字面量逐字段对照 design.md 差异表 6 行，确认无维度丢失
- [ ] 8.3 核对 `sapgui/` 中 `utils.GetComManager()` 残留数量与 1.4 基线的差值符合预期（应仅剩 STA 内部用途）
- [ ] 8.4 全量门禁：`go build ./...`、`go vet ./...`、`go fmt ./...` 全通过
- [ ] 8.5 分目录统计净减量并与 1.3 基线对比留档：`utils/` 预期 −160~190、`sapgui/` 预期 −723
- [ ] 8.6 在验证报告中显式列出三处有意的行为变更（缺陷 1 日志分支、缺陷 2 错误传播、缺陷 3 属性读取探测次数下降），并记录真机 SAP 未抽验为已知待验债务

```
