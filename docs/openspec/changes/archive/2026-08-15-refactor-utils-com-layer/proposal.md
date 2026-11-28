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
