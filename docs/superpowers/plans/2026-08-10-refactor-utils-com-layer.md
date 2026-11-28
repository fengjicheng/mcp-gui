---
change: refactor-utils-com-layer
design-doc: docs/superpowers/specs/2026-08-10-refactor-utils-com-layer-design.md
base-ref: ccf2724516783c5e49a40fd451221bda70969766
archived-with: 2026-08-15-refactor-utils-com-layer
---

# utils COM 层重构 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 收敛 `utils/` COM 层的四份同构 STA 调用脚手架为单一参数化管道，修掉三个由此暴露的缺陷，并把 `sapgui/` 879 处 `mgr.X(...)` 调用改为包级 `utils.X(...)` 以消除 739 行冗余句柄声明。

**Architecture:** 缺陷 3（属性读取被误分类为 Mutating，导致 200ms 读缓存在最热路径失效）是本次重构的技术核心：分类基线从"调用点传字符串、被 switch 匹配"改为"策略描述符在编译期携带 `baseKind`"，使该缺陷在结构上不可能再发生。四份脚手架的六个行为维度（分类标签、retain 结果、mutating 标记、Busy 探测记录、日志详细度、scope 失效）由全字段显式书写的策略字面量承载，配 package init 断言拦截零值。减量主体（`sapgui/` −723 行）依赖工作流 B 先补齐 4 个包级包装，因此排在最后。

**Tech Stack:** Go 1.25.5。改动范围 = `utils/`（17 文件）+ `sapgui/`（88 文件）+ 少量 `handle/` 调用点（仅工作流 B 的同义名收敛）。无测试框架介入（本项目禁新增测试文件），验收全靠编译器与静态检查。

## Global Constraints

- 上游事实源：动机与范围见 `docs/openspec/changes/refactor-utils-com-layer/proposal.md`，高层决策见同目录 `design.md`，任务清单见 `tasks.md`，实现层细化见 `docs/superpowers/specs/2026-08-10-refactor-utils-com-layer-design.md`（下文简称 design doc）。
- **禁止新增任何测试文件。** 交付门槛只有 `go build ./...`、`go fmt ./...`、`go vet ./...`。
- **执行顺序固定 A→B→C→D→F→E，不得调整。** B 必须先于 E（E 的 521 处调用依赖 B 新增的 4 个包级包装）；C 必须先于 F（F 改的 `checkSessionBusyOnCOMThread` 在 C 合并后的管道内被调用）；E 最后（它是纯机械减量，放在行为改动之后可让编译错误只反映句柄问题）。
- **每条工作流独立 `go build ./...` + `go vet ./...` 后单独提交。** 不得累积多条工作流再提交。工作流 E 因体量大可分多次提交，但每次提交前必须构建通过。
- **禁止对 `sapgui/` 879 处做全局正则替换。** 必须逐函数确认该函数内 `mgr` 的全部用途都可包级化后才删句柄行。
- **COM 引用计数纪律不变**：`AddRef` 时序、`res.Clear()` 时序、`releaseTarget` / `releaseParams` 的 defer 注册顺序均与重构前逐字一致。
- **探针只做窄去重，禁止并入统一管道。** 根据见 design doc §8：一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，单 task 内原子；并入管道会破坏该原子性。
- **不合并 `busy_guard.go` 与 `com_busy_guard.go`。** 两者分别是 BusyGuard 状态机与 STA 侧门控入口，职责不同。
- **策略字面量全字段显式书写 + package init 断言防零值陷阱。** 漏写字段在 review 中表现为缺行而非静默零值。
- 行号是改动前锚点，随编辑漂移；定位一律以符号名为准。
- 计数类结论不作完成判据，编译器是零残留的首要判据。
- SAP GUI COM 只能在 pipe worker 进程初始化和调用；本变更不触碰该边界（`utils/` 是被 worker 调用的库层）。
- 不做真机 SAP 抽验，记为已知待验债务（与 `pipe-dispatch 运行时验收待跑`、`pipe 精简真机待验` 两条既有记录同一处理方式）。

**已实测的基线数据（直接引用，不要重新测量）：**

```
utils/ 行数            3095 行（17 个文件）
utils/ 导出面           73 行 raw（go doc -all ./utils | grep -E '^(func|type) '）
                       = 66 个唯一符号名（再经 sed 去 receiver + sort -u 后）
sapgui/ 行数           17999 行
sapgui/ utils.GetComManager()   747 处
sapgui/ 独立句柄声明行           744 行
sapgui/ mgr.X 调用              884 处
门禁基线               go build / go vet / go fmt 全通过
```

**`mgr.X` 按方法分布（实测）：**

| 方法 | 处数 | 处理 |
|---|---|---|
| `mgr.CallVoidMethod` | 265 | 已有包级包装 → 直接转换 |
| `mgr.CallMethodValue` | 227 | 工作流 B 新增包装 |
| `mgr.GetPropertyValue` | 163 | 工作流 B 新增包装 |
| `mgr.PutVoidProperty` | 93 | 已有包级包装 → 直接转换 |
| `mgr.ToInt32` | 73 | 工作流 B 新增包装 |
| `mgr.ToBool` | 58 | 工作流 B 新增包装 |
| `mgr.RunInSTA` | 2 | STA 内部 → **保留句柄** |
| `mgr.SetSTAEventSink` | 1 | STA 内部 → **保留句柄** |
| `mgr.ScriptingEngineOnSTA` | 1 | STA 内部 → **保留句柄** |
| `mgr.ClearSTAEventSink` | 1 | STA 内部 → **保留句柄** |

合计 879 处可转换（884 减去 5 处 STA 内部），随之删约 739 行句柄声明。

**预期净减量：** `utils/` −160~190 行、`sapgui/` −723 行（739 行句柄减去约 16 行新增包级包装）。

---

## 文件结构

| 文件 | 职责 | 本变更中的角色 |
|---|---|---|
| `utils/commanager.go` | STA 管理器、COM 任务队列、策略常量 | 工作流 A 删 13 常量；B 合并 `ToBool`/`ToInt32` 并加包级包装、收敛超时默认值 |
| `utils/com_methods.go` | 四份 STA 调用脚手架 | **工作流 C 主战场**：删四份脚手架，改为复用统一管道 |
| `utils/busy_guard.go` | BusyGuard 状态机、操作分类器 | C 改 `classifyCOMOperation`；F 改 `checkSessionBusyOnCOMThread`。**不与 `com_busy_guard.go` 合并** |
| `utils/com_busy_guard.go` | STA 侧门控入口 | F 改错误转换与 nil 检查顺序。**不与 `busy_guard.go` 合并** |
| `utils/com_dispatch.go` | session dispatch 解析 | F 改 `resolveSessionDispatch` 的错误传播 |
| `utils/com_session_probe.go` | 两个只读探针 | 工作流 D 窄去重（错误尾巴 + `activePhase` 管道） |
| `utils/com_conversion.go` | VARIANT 转换 | B 归并 `readStringPropertyOnSTA` 到 `rawPropertyString` |
| `utils/com_helpers.go` | 包级便捷函数 | B 新增 4 个包级包装；A 降级零外部引用符号 |
| `utils/com_errors.go` | COM 错误判定 | A 降级 `IsOleError`、`IsComConnectionLostError` |
| `utils/com_locator*.go` | COM locator | A 降级 `NewComLocatorMethod`、`GetLocatorProperty` 方法 |
| `utils/sap.go` | SAP 进程/配置探测 | A 降级 `GetSapLocalConfigPath`、`GetSapLogonProcessInfo`、`SapProcessInfo`、`SapUILandscape` |
| `sapgui/*.go`（88 文件） | 控件封装 | **工作流 E 主战场**：879 处调用转换 + 739 行句柄删除 |
| `handle/*.go` | 消费方 | 仅工作流 B 的同义名收敛（`GetStringProperty` 101 处）会触及 |

**不得改动：**

- `detachStuckSTAWorker`（`commanager.go:350-366`）— 针对调试器冻结场景专门设计的超时解绑逻辑，本次不动。
- `ComTaskPolicyWaitForCompletion` 路径不继承前台取消与超时的语义（`commanager.go:391-393`）— 管道不得改变。
- Busy 门控的 TTL 取值（读 200ms、uncertain 10s）、bypass 清单、uncertain 语义。
- `probe_phase` 的取值集合（`handle/pipe_worker_windows.go:2879`、`:2903` 为 MCP 可观测字段）。

---

### Task 0: 基线留档

前置任务，不改源码。基线数据已由主会话实测确认，本任务只负责把它们落成可比对的文件，供 Task 7 逐行 diff。

**Files:**
- Create: `docs/openspec/changes/refactor-utils-com-layer/.comet/baseline-exports.txt`（临时留档，验收后可删）

**Interfaces:**
- Consumes: 无（首个任务）
- Produces: 导出面基线文件，Task 7 Step 1 的 diff 左侧

- [x] **Step 1: 落盘导出面基线**

```bash
go doc -all ./utils | grep -E '^(func|type) ' > docs/openspec/changes/refactor-utils-com-layer/.comet/baseline-exports.txt
wc -l docs/openspec/changes/refactor-utils-com-layer/.comet/baseline-exports.txt
```

预期 **73 行**（raw 行数）。若不是 73，说明工作树已偏离 `base-ref`，先 `git status` 查清再继续——**不要**直接接受新数字，基线不符意味着前置假设已失效。

> 口径说明：73 是本命令的 raw 输出行数；Global Constraints 里的 66 是再经 `sed` 去 receiver + `sort -u` 后的**唯一符号名**数量。两者度量对象不同，都正确。Task 7 Step 1 的 diff 以本文件（73 行）为左侧。

- [x] **Step 2: 确认门禁基线干净**

```bash
go build ./... && go vet ./... && go fmt ./...
```

三者必须全通过且 `go fmt` 无输出。这是后续每条工作流"退化即失败"的参照点。

- [x] **Step 3: 提交基线**

```bash
git add docs/openspec/changes/refactor-utils-com-layer/.comet/baseline-exports.txt
git commit -m "chore: 留档 utils 导出面基线（66 行）用于重构后逐行比对"
```

对应 tasks.md 1.1–1.4。行数与句柄数基线已在计划正文的 Global Constraints 中固化，无需另行落盘。

---

### Task 1: 工作流 A — 删死代码 + 导出面降级

先做纯删除与可见性收窄。此时四份脚手架仍在原位，降级的影响面最小、编译错误最易归因。

**Files:**
- Modify: `utils/commanager.go`（删 13 个 HRESULT 常量）
- Modify: `utils/com_conversion.go`、`utils/com_helpers.go`、`utils/com_errors.go`、`utils/com_locator.go`、`utils/com_locator_target.go`、`utils/sap.go`（降级）

**Interfaces:**
- Consumes: Task 0 的基线
- Produces: 导出面从 73 行 raw 降至约 45–53 行（约 20 个符号降级；降级类型会连带移除其构造函数行，故减幅可能大于 20）。**不预设硬数字**，精确值由 Task 7 Step 1 的 diff 判定

- [x] **Step 1: 删 13 个零裸引用 HRESULT 常量**

`utils/commanager.go:35-49`，删除：

```go
S_OK, E_UNEXPECTED, E_NOTIMPL, E_OUTOFMEMORY, E_INVALIDARG,
E_NOINTERFACE, E_POINTER, E_HANDLE, E_ABORT, E_FAIL,
E_ACCESSDENIED, E_PENDING, CO_E_CLASSSTRING
```

"零裸引用"= 全仓无 `utils.S_OK` 形态的引用，也无包内裸引用。删除后 `go build` 是唯一判据。

- [x] **Step 2: 降级 14 个零外部引用的函数与类型**

改首字母为小写并更新包内全部引用点：

```
BstrFromVariantVal      DetachDispatch          DetachIDispatch
IsVariantNull           VariantToBool           VariantToInt32
VariantToString         IsOleError              IsComConnectionLostError
NewComLocatorMethod     GetSapLocalConfigPath   GetSapLogonProcessInfo
SapProcessInfo          SapUILandscape
```

`SapProcessInfo` 与 `SapUILandscape` 是类型，降级后其字段若在包外被访问会立刻编译失败——已实测零外部引用，但仍以编译器为准。

- [x] **Step 3: 降级 6 个零外部方法形态引用的 `ComManager` 方法**

```
GetPropertyBool    GetPropertyInt32    CallMethodString
CallMethodStringSlice    GetPropertyString    GetLocatorProperty
```

**注意"方法形态"这个限定词。** 这些名字中有的同时存在包级函数形态（例如包级 `GetPropertyString` 在外部有 1 处引用，由 Task 2 Step 5 的同义名收敛处理）。本步骤**只**降级 `ComManager` 上的方法，不动同名包级函数。误降包级函数会破坏外部调用点。

- [x] **Step 4: 确认 3 个必须保持导出的符号未被降级**

```bash
go doc -all ./utils | grep -E 'ComTaskPolicy|SessionBusyProbe|IdleSessionIdentity'
```

三者必须仍在导出面上：

- `ComTaskPolicy` — 常量 `ComTaskPolicyBounded` 外部 4 次、`ComTaskPolicyWaitForCompletion` 外部 1 次直接引用。
- `SessionBusyProbe`、`IdleSessionIdentity` — 外部使用的导出函数的返回类型。**这两个是最容易误降的**：外部只经 `:=` 推断使用，从不写出类型名，grep 搜类型名会得到"零外部引用"的假信号。降级它们会让外部包无法声明变量或做类型断言。

- [x] **Step 5: 门禁 + 提交**

```bash
go build ./... && go vet ./...
```

```bash
git add utils/
git commit -m "refactor: 删除 13 个死 HRESULT 常量并收窄 utils 导出面

- 删 commanager.go 的零裸引用 HRESULT 常量
- 20 个零外部引用符号降级为非导出（14 函数/类型 + 6 个 ComManager 方法）
- 保持导出：ComTaskPolicy、SessionBusyProbe、IdleSessionIdentity
  （后两者仅经 := 推断被外部使用，grep 会误报零引用）"
```

对应 tasks.md 2.1–2.4。

---

### Task 2: 工作流 B — 同构实现合并 + 常量对齐

必须先于 Task 6（工作流 E）。E 的 521 处调用（`CallMethodValue` 227 + `GetPropertyValue` 163 + `ToInt32` 73 + `ToBool` 58）依赖本任务新增的包级包装。

**Files:**
- Modify: `utils/commanager.go`（`ToBool`/`ToInt32` 合并、超时默认值收敛）
- Modify: `utils/com_helpers.go`（新增 4 个包级包装）
- Modify: `utils/com_conversion.go`、`utils/com_session_probe.go`（归并 `readStringPropertyOnSTA`）
- Modify: `handle/`、`sapgui/` 中 `GetStringProperty` / `GetPropertyString` 的调用点

**Interfaces:**
- Consumes: Task 1 收窄后的导出面
- Produces: 包级 `CallMethodValue`、`GetPropertyValue`、`ToBool`、`ToInt32` 四个包装（工作流 E 的前置）；同义名收敛为单一名称

- [x] **Step 1: 合并 `ToBool` / `ToInt32` 的数值转换实现**

`utils/commanager.go:492-539`。两者 receiver 未使用、switch 分支同构，合并为单一数值转换实现。

**对外语义与错误文案必须逐字不变。** 这两个方法在 `sapgui/` 有 131 处调用，错误文案变化会改变 MCP 响应中的错误串。合并时把差异（目标类型、溢出边界）参数化，不要"顺手统一"错误措辞。

- [x] **Step 2: 新增包级 `ToBool` / `ToInt32` 包装，方法转为转发**

`ComManager` 上的同名方法保留（避免改动 STA 内部调用点），改为转发到包级实现。

- [x] **Step 3: 新增包级 `CallMethodValue` / `GetPropertyValue` 包装**

签名与 `ComManager` 上的同名方法一致，内部自取管理器句柄。这两个是工作流 E 中占比最大的两项（390 处）。

四个包装合计新增约 16 行——这是 `sapgui/` 净减量 723 = 739 − 16 中的减项。

- [x] **Step 4: 归并 `readStringPropertyOnSTA` 到 `rawPropertyString`**

`com_session_probe.go:302` 的 `readStringPropertyOnSTA` 与 `com_conversion.go:23` 的 `rawPropertyString` 是同构实现。归并到后者，**错误包装由调用处补齐**——两者原本的错误上下文不同，归并时不能丢掉探针侧的上下文信息，要在调用点重新包一层。

- [x] **Step 5: 收敛同义导出名 `GetStringProperty` / `GetPropertyString`**

`GetStringProperty` 外部 101 处、包级 `GetPropertyString` 外部 1 处，语义相同。收敛为单一名称并同步更新 `handle/` 与 `sapgui/` 的全部调用点。

选 `GetStringProperty` 作为保留名（101 : 1，改动面小 100 倍）。这一步会在 Task 7 Step 1 的导出面 diff 中表现为"改名"类差异，属预期。

- [x] **Step 6: 收敛 COM 任务超时的双事实源**

`utils/commanager.go:58` 的 `defaultCOMTaskTimeout = 2min` 与 `config` 的 `comTaskTimeoutSeconds` 默认 20s 是两个不一致的默认值。收敛到单一事实源。

**以 `config` 的 20s 为准。** 根据：项目 CLAUDE.md 明确记载该值"原 120"已改为 20，且注释说明它同时约束"单次 STA COM 任务硬超时 + busy 预检/轮询调用方超时；调试器激活时挂起调用最多阻塞至此再快速失败"。`utils` 侧的 2min 是被遗留下来的旧值。若 `utils` 无法直接依赖 `config`（会形成循环导入），改为由 `config` 在初始化时注入 `utils` 的可配置变量，而非在 `utils` 内硬编码第二份默认值。

- [x] **Step 7: 门禁 + 提交**

```bash
go build ./... && go vet ./...
```

```bash
git add utils/ handle/ sapgui/
git commit -m "refactor: 合并 utils 同构实现并补齐包级包装

- ToBool/ToInt32 合并为单一数值转换实现，错误文案不变
- 新增包级 CallMethodValue/GetPropertyValue/ToBool/ToInt32 包装（工作流 E 前置）
- readStringPropertyOnSTA 归并到 rawPropertyString，错误上下文在调用处补齐
- 同义名 GetPropertyString 收敛到 GetStringProperty（101:1）
- COM 任务超时收敛到 config 的 20s 单一事实源（utils 侧 2min 为遗留旧值）"
```

对应 tasks.md 3.1–3.7。

---

### Task 3: 工作流 C — STA 调用脚手架收敛（含缺陷 3）

本计划技术核心。四份脚手架合并为单一参数化管道，缺陷 3 随之从"改对字符串"升级为"结构上不可能再发生"。

**Files:**
- Modify: `utils/com_methods.go`（策略描述符类型、统一管道、四份字面量、init 断言；删四份旧脚手架）
- Modify: `utils/busy_guard.go`（`classifyCOMOperation` 删字符串匹配分支）

**Interfaces:**
- Consumes: Task 1 收窄的导出面、Task 2 归并后的转换实现
- Produces: 单一 STA 调用管道；`classifyCOMOperation` 不再依赖调用点传入的操作标签字符串;`comInvokeSpec` 供 Task 5（工作流 F）在管道内改 busy 检查

- [x] **Step 1: 定义策略描述符类型与配套枚举**

按 design doc §4.1 定义。三个枚举的零值刻意设计为"最保守"或"无效"：

```go
type comRetainPolicy uint8
const (
    retainNone comRetainPolicy = iota   // 零值 = 最保守
    retainReadOnlyKinds
    retainAlways
)

type comMutatePolicy uint8
const (
    mutateNone comMutatePolicy = iota   // 零值 = 最保守
    mutateByKind
    mutateAlways
)

type comClassifySource uint8
const (
    classifyInvalid comClassifySource = iota  // 零值 = 无效，由 init 断言拦截
    classifyFromBaseKind
    classifyFromMemberName
)

type comInvokeSpec struct {
    opName       string
    baseKind     comOperationKind
    classifyBy   comClassifySource
    invoke       func(*ole.IDispatch, string, ...interface{}) (*ole.VARIANT, error)
    retain       comRetainPolicy
    markMutating comMutatePolicy
    recordBusy   bool
    verboseLog   bool
    invalidate   func(member string, kind comOperationKind) bool
}
```

`retainNone`/`mutateNone` 漏写不会误 retain 或误标记；`classifyInvalid` 漏写会被 Step 4 的 init 断言拦截。

结构体的 9 个字段对应 design doc §2 差异表的 6 个维度（`opName`+`baseKind`+`classifyBy` 共同承载"分类器标签"这一维）。

- [x] **Step 2: 实现单一参数化 STA 调用管道**

七步：resolve-target → resolve-params → busy-guard → invoke → retain → clear → convert。

**defer 注册顺序必须与重构前逐字一致**（design doc §4.4）：`releaseTarget` → `releaseParams` → `res.Clear()`。retain 发生在 `res.Clear()` 之前，且 `retainRequestDispatchOnSTA` 内部先 `AddRef`（`com_request_scope.go:78`），因此引用计数配平不变。

这是本任务最高危的一步：defer 顺序错误不会被 `go build`/`go vet` 检出，表现为运行时引用泄漏或提前释放。

- [x] **Step 3: 写出四份全字段显式策略字面量**

逐字段对照 design doc §2 差异表 6 行。示例（`specGetProperty`，缺陷 3 的修复点）：

```go
var specGetProperty = comInvokeSpec{
    opName:       "GetProperty",
    baseKind:     comOperationReadOnly,     // 修缺陷 3：编译期携带，不再靠字符串
    classifyBy:   classifyFromBaseKind,
    invoke:       oleutil.GetProperty,
    retain:       retainAlways,
    markMutating: mutateNone,
    recordBusy:   true,
    verboseLog:   false,
    invalidate:   nil,
}
```

其余三份同构书写：

| 字面量 | `baseKind` | `classifyBy` | `retain` | `markMutating` | `recordBusy` | `verboseLog` | `invalidate` |
|---|---|---|---|---|---|---|---|
| `specCallMethod` | — | `classifyFromMemberName` | `retainReadOnlyKinds` | `mutateByKind` | `false` | `false` | 按 kind |
| `specGetProperty` | `ReadOnly` | `classifyFromBaseKind` | `retainAlways` | `mutateNone` | `true` | `false` | `nil` |
| `specGetLocator` | `ReadOnly` | `classifyFromBaseKind` | `retainNone` | `mutateNone` | `false` | **`true`** | `nil` |
| `specPutProperty` | `Mutating` | `classifyFromBaseKind` | `retainNone` | `mutateAlways` | — | `false` | `propertyInvalidatesRequestScope` |

**`specGetLocator` 的 `verboseLog: true` 必须显式保留。** design doc §2 明确指出：`GetLocatorProperty` 的全阶段日志（含 success，非仅失败阶段）是最容易在合并时被"顺手简化"掉的一项。其余三份只记失败阶段。

`classifyBy` 的取值即体现设计意图：方法调用用成员名启发式（`FindById` → resolver、`GetSubNodesCol` → readonly、`Press` → mutating），属性访问用编译期基线。

- [x] **Step 4: 添加 package init 断言**

```go
func init() {
    for name, spec := range map[string]comInvokeSpec{
        "call": specCallMethod, "get": specGetProperty,
        "put": specPutProperty, "locator": specGetLocator,
    } {
        if spec.invoke == nil || spec.classifyBy == classifyInvalid || spec.opName == "" {
            panic("utils: invalid comInvokeSpec: " + name)
        }
    }
}
```

三项检查对应三类"漏写即静默失效"的字段。`retain`/`markMutating` 不检查——它们的零值是安全的保守值。

- [x] **Step 5: 修缺陷 3 — 移除操作标签字符串匹配分支**

`utils/busy_guard.go:151-156`，删除 `classifyCOMOperation` 的字符串 switch：

```go
switch strings.ToLower(strings.TrimSpace(operation)) {
case "putproperty":                                                      return comOperationMutating
case "getproperty", "getpropertystr", "getlocatorproperty", "resolvecomlocatorid": return comOperationReadOnly
}
```

分类基线改由策略描述符在编译期携带（`baseKind` + `classifyBy`）；**成员名启发式仅保留用于方法名判读**（`classifyFromMemberName` 路径）。

缺陷根因（design doc §3 缺陷 3）：`"GetPropertyConverted"` 这个标签在上表无匹配，落到成员名启发式；而 SAP GUI 属性名（`Text`、`Name`、`Changeable`、`Tooltip`、`ScreenLeft`…）既无 `get`/`is` 前缀也不在解析器方法名表内，于是被判为 `comOperationMutating`，触发 `decision.probe = true` / `reason = "fresh_check_required"`——**每次普通属性读取都强制一次新鲜 COM `Busy` 探测**，`busyGuardReadTTL = 200ms` 读缓存在最热的 GetProperty 路径上完全失效。DOM 快照构建连续读数百属性时 COM 往返翻倍。

修复后属性读取走 `classifyFromBaseKind` → `comOperationReadOnly` → 命中 200ms 读缓存。

**不受影响、不要动的：** `id`/`type`/`parent`/`info`/`systemsessionid` 与 `busy` 在 `:147`/`:145` 被提前判为 ResolverMeta/BusyProbe，并在 `com_busy_guard.go:36` 直接返回，本就不经字符串匹配。

- [x] **Step 6: 删四份旧脚手架，改为复用统一管道**

删除 `callMethodConverted`、`getPropertyConverted`、`getLocatorProperty`、`PutVoidProperty` 四份实现，各自改为以对应字面量调用统一管道。

**可见性现状（Task 1 Step 3 执行后的事实，勿照旧括注操作）：**

| 实现 | 当前可见性 | 说明 |
|---|---|---|
| `callMethodConverted` | 非导出（本就是） | — |
| `getPropertyConverted` | 非导出（本就是） | — |
| `getLocatorProperty` | 方法形态已降级 | 包级 `GetLocatorProperty` 仍导出，转发到它 |
| `PutVoidProperty` | **方法形态仍导出，且必须保持** | `sapgui/` 有 93 处 `mgr.PutVoidProperty` 外部方法形态引用；降级会立刻打断 `sapgui/` 编译。Task 6（工作流 E）把这 93 处转为 `utils.PutVoidProperty` 之后才具备降级条件，但那已超出本 change 范围 |

对外入口名与签名不变——`sapgui/` 和 `handle/` 的调用点在本任务中不应有改动。若出现 `sapgui/` 编译错误，说明签名被意外改动，回退而非顺应。

- [x] **Step 7: 核对 COM 引用计数纪律未变**

逐项对照重构前代码确认：

1. `retain` 发生在 `res.Clear()` 之前。
2. `retainRequestDispatchOnSTA` 内部先 `AddRef`（`com_request_scope.go:78`）。
3. defer 注册顺序 `releaseTarget` → `releaseParams` → `res.Clear()`。
4. `specGetLocator` 不 retain 结果（只取 Id），`specGetProperty` 无条件 retain，`specCallMethod` 仅对 ReadOnly/ResolverMeta retain。

**这四项 `go build`/`go vet` 都检不出。** 用 `git diff` 逐行对读旧脚手架与新管道，不要凭记忆确认。

- [x] **Step 8: 门禁 + 提交**

```bash
go build ./... && go vet ./...
```

```bash
git add utils/
git commit -m "refactor: 四份 STA 调用脚手架收敛为单一参数化管道并修分类缺陷

修复：属性读取被误判为 Mutating 导致 200ms 读缓存在最热 GetProperty 路径失效。
分类基线改由 comInvokeSpec 在编译期携带 baseKind，删除 classifyCOMOperation
的操作标签字符串匹配分支——该缺陷从'改对字符串'变为结构上不可能再发生。

- 新增 comInvokeSpec 策略描述符，三个枚举零值取最保守/无效值
- 四份全字段显式字面量 + package init 断言防零值陷阱
- 显式保留 specGetLocator 的全阶段日志（含 success）
- defer 顺序 releaseTarget→releaseParams→res.Clear() 与重构前逐字一致
- 行为变更：普通属性读取的 COM Busy 探测次数下降"
```

对应 tasks.md 4.1–4.8。

---

### Task 4: 工作流 D — 探针窄去重

**范围刻意收窄。** 只抽取错误尾巴与 `activePhase` 管道两处重复，不动 STA 结构。

**Files:**
- Modify: `utils/com_session_probe.go`

**Interfaces:**
- Consumes: Task 3 的统一管道（**但探针不接入它**）
- Produces: 两个探针共享错误尾巴与 `activePhase` 辅助；STA 结构与单 task 原子性不变

- [x] **Step 1: 抽取共享的错误尾巴与 `activePhase` 管道**

`ProbeSessionBusyByID`（`:134-149`）与 `ReadIdleSessionIdentityByID`（`:199-214`）的这两段是逐字重复，抽为泛型辅助。

- [x] **Step 2: 确认未并入统一管道，单 task 原子性未变**

**这是本任务的核心约束，不是形式检查。** 根据（design doc §8）：一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，STA worker 串行取任务，故单 task 内的多步 COM 操作是原子的。探针需要"读 Busy 然后读身份属性"这类多步原子序列；接入统一管道会把每步拆成独立 task，中间可插入其他 task，原子性丢失。

逐项确认：两个探针各自的 STA 结构未变、COM 步骤顺序未变（**先 `Busy()` 再读属性**——这是防死锁的既有约束）、仍各自持有完整的 `runInSTAWithExecutionContext` 调用。

- [x] **Step 3: 确认 `probe_phase` 语义与取值未变**

```bash
grep -n "probe_phase" handle/pipe_worker_windows.go
```

`:2879`、`:2903` 两处是 MCP 可观测字段。抽取 `activePhase` 管道后取值集合必须逐字不变——这是对外契约，不是内部细节。

- [x] **Step 4: 门禁 + 提交**

```bash
go build ./... && go vet ./...
```

```bash
git add utils/
git commit -m "refactor: 探针共享错误尾巴与 activePhase 管道

- ProbeSessionBusyByID 与 ReadIdleSessionIdentityByID 的重复尾巴抽为泛型辅助
- 刻意不并入统一 STA 管道：单 comTask 原子性是探针多步 COM 序列的正确性前提
- probe_phase 取值集合不变（MCP 可观测字段）"
```

对应 tasks.md 5.1–5.4。

---

### Task 5: 工作流 F — 缺陷 1、2 修复

排在 C 之后：`checkSessionBusyOnCOMThread` 在 C 合并后的管道内被调用，先合并再改语义可避免在两处重复修改。

**Files:**
- Modify: `utils/busy_guard.go`（`checkSessionBusyOnCOMThread` 返回值）
- Modify: `utils/com_busy_guard.go`（错误转换 + nil 检查顺序）
- Modify: `utils/com_dispatch.go`（`resolveSessionDispatch` 错误传播）

**Interfaces:**
- Consumes: Task 3 的统一管道
- Produces: 忙态与错误可区分；三条 dispatch 返回路径可区分。**对外错误文案与门控决策结果均不变**

- [x] **Step 1: 修缺陷 1 — 忙态不再伪装成错误**

`utils/busy_guard.go:251` 附近的 `checkSessionBusyOnCOMThread` 当前用 `(true, error)` 同时表达"忙"与"出错"：

```go
if busy {
    return true, fmt.Errorf("sap gui session is busy")
}
```

改为返回 `(busy bool, err error)`，忙态返回 `(true, nil)`。

缺陷后果（design doc §3 缺陷 1）：该返回值经 `recordProbe(sessionKey, busy, err)`（`com_busy_guard.go:60`）传入后，在 `busy_guard.go:130` 命中 `err != nil` 分支提前 return，使 `:134` 的 "session busy" 与 `:137` 的 "session recovered" 两条诊断日志在忙态下**永远不可达**，所有忙态统一记为 `probe failed` 的 Warn。

**这是纯诊断缺陷，不是状态机缺陷。** `uncertainUntil` 的清除条件是 `err == nil && !busy`，忙态本就不该清除，取值不变。修复后不要"顺手"调整清除条件。

- [x] **Step 2: 缺陷 1 配套 — 调用点承担对外错误转换**

`com_busy_guard.go` 的 `checkBusyGuardOnCOMThread`：

```go
busy, err := checkSessionBusyOnCOMThread(session)
m.busyGuard.recordProbe(sessionKey, busy, err)   // 现在 err 只表示真错误
if err != nil { return err }
if busy { return errSessionBusy }                 // 对外错误文案不变
m.markExecutionScopeBusyCheckedOnSTA(execution, sessionKey)
return nil
```

**`errSessionBusy` 文案必须保持 `sap gui session is busy` 逐字不变。** `handle/` 侧的 `session_busy` 语义依赖该文案；改动会影响 MCP 错误码映射。

- [x] **Step 3: 修缺陷 2 — Parent 读取失败向上传播**

`utils/com_dispatch.go`，`resolveSessionDispatch`（`:23-59`）当前三条 `return nil, false, nil` 路径语义混在一起：

| 位置 | 现状 | 改后 |
|---|---|---|
| `:45-47` Parent 读取失败 | `nil, false, nil`（**错误被吞**） | `nil, false, err` |
| `:50` `parent == nil` | `nil, false, nil` | 不变（真正的"未找到"） |
| `:58` depth 16 耗尽 | `nil, false, nil` | 不变（真正的"未找到"） |

- [x] **Step 4: 确认缺陷 2 修复后门控跳过决策结果不变**

`com_busy_guard.go:39-43` 已有错误分支：记 debug 日志并跳过门控。因此新增的错误传播只增强日志，**跳过决策本身不变**（跳过是保守正确的）。

逐行确认该分支未被改成"错误即拒绝派发"——那会把一个诊断改善变成行为回归。

- [x] **Step 5: 修正 nil 解引用隐患**

`com_busy_guard.go:44-49` 当前先 `defer session.Release()` 再判 `session == nil`。把 nil 检查提到 defer 之前。

**这是潜在而非现行缺陷**：当前 `sessionFromCOMTargetOnThread` 在 `releaseSession == true` 时必然返回非 nil session。修的是未来改动的脆弱点，不是在修一个活 bug——commit body 中如实描述，不要写成修复现行崩溃。

- [x] **Step 6: 门禁 + 提交**

```bash
go build ./... && go vet ./...
```

```bash
git add utils/
git commit -m "fix: 区分 BusyGuard 的忙态与探测错误，并传播 dispatch 解析错误

缺陷 1：checkSessionBusyOnCOMThread 用 (true, error) 同时表达忙与出错，
使 recordProbe 提前走 err 分支，'session busy'/'session recovered' 两条诊断
日志在忙态下永远不可达。改为忙态返回 (true, nil)，对外错误转换移到调用点。
errSessionBusy 文案不变，handle/ 侧 session_busy 语义不受影响。

缺陷 2：resolveSessionDispatch 的 Parent 读取失败原本吞掉错误，与'未找到'
不可区分。改为向上传播；parent==nil 与 depth 耗尽仍返回未找到语义。
门控跳过决策结果不变，仅日志增强。

另修正 com_busy_guard.go 的 nil 检查晚于 defer Release 的隐患
（当前调用路径下不可触发，属防御性修正）。"
```

对应 tasks.md 6.1–6.5。

---

### Task 6: 工作流 E — 调用点句柄消除（减量主体）

减量主体，`sapgui/` −723 行。放在最后：此时 `utils/` 的行为改动已全部落地并通过门禁，本任务的编译错误只会反映句柄问题，归因清晰。

**Files:**
- Modify: `sapgui/*.go`（88 文件中含 `mgr` 的部分）

**Interfaces:**
- Consumes: Task 2 提供的 4 个包级包装
- Produces: `sapgui/` 中 `utils.GetComManager()` 从 747 处降至仅剩 STA 内部用途

- [x] **Step 1: 前置确认 — 4 个包级包装已存在**

```bash
go doc ./utils | grep -E 'func (CallMethodValue|GetPropertyValue|ToBool|ToInt32)'
```

四者必须全部出现。**缺任何一个则本任务不可开始**（tasks.md 7.1）——缺包装时开工会产生数百个无法区分"该转换"与"漏加包装"的编译错误。

- [x] **Step 2: 按文件分批逐函数转换**

对每个文件：先定位该文件内所有 `mgr := utils.GetComManager()`，对每个句柄逐函数确认其**全部**用途：

- 全部是可包级化的 6 个方法（`CallVoidMethod`、`CallMethodValue`、`GetPropertyValue`、`PutVoidProperty`、`ToInt32`、`ToBool`）→ 转为 `utils.X(...)` 并删句柄行。
- 含任一 STA 内部方法（`RunInSTA`、`SetSTAEventSink`、`ScriptingEngineOnSTA`、`ClearSTAEventSink`，合计 5 处）→ **保留句柄**。
- 混合用途 → **保留句柄**，可包级化的部分也不必强行改（收益为零，风险非零）。

**禁止全局正则替换。** 这条是硬约束，不是建议。

**编译器是安全网，且双向覆盖**（design doc §6）：删了句柄行却漏改某处 `mgr.X` → Go 报 undefined；留了句柄却全部改完 → Go 报 declared and not used。两个方向都构建失败，不会静默通过。

- [x] **Step 3: 每批次构建验证，可分多次提交**

```bash
go build ./...
```

每个文件批次结束时必须通过。本层允许分多次提交（体量决定），但每次提交前构建必须干净。建议按控件族分批（如 `GuiGridView`/`GuiTableControl`/`GuiTree` 各一批），便于回退定位。

提交信息示例：

```bash
git add sapgui/
git commit -m "refactor: sapgui 表格控件族改用 utils 包级 COM 包装

- mgr.X(...) → utils.X(...)，删除随之失效的句柄声明
- 混合用途与 STA 内部用途的函数保留句柄"
```

- [x] **Step 4: 本层收口**

```bash
go build ./... && go vet ./...
```

对应 tasks.md 7.1–7.6。

---

### Task 7: 验收

前六个任务只保证编译干净。本任务处理"编译干净但仍偏离设计"的风险面——这是本变更唯一无法靠编译器兜底的部分。

**Files:**
- 只读核验，不改源码（除核验发现残留时的修补）

**Interfaces:**
- Consumes: Task 1–6 的全部改动
- Produces: 门禁证据 + 三处行为变更记录 + 真机待验债务记录

- [x] **Step 1: 导出面逐行 diff**

```bash
go doc -all ./utils | grep -E '^(func|type) ' > /tmp/after-exports.txt
diff docs/openspec/changes/refactor-utils-com-layer/.comet/baseline-exports.txt /tmp/after-exports.txt
```

差异必须**仅**为三类：

1. **删除** — Task 1 Step 1 的 13 个 HRESULT 常量（若它们出现在 `go doc` 的 func/type 过滤中）。
2. **降级** — Task 1 Step 2/3 的约 20 个符号。
3. **改名** — Task 2 Step 5 的 `GetPropertyString` → `GetStringProperty` 收敛。

任何第四类差异都是意外，必须查清。特别确认 `ComTaskPolicy`、`SessionBusyProbe`、`IdleSessionIdentity` 三者仍在。

- [x] **Step 2: 四份策略字面量逐字段对表**

打开 design doc §2 的差异矩阵（6 行）与本计划 Task 3 Step 3 的表格，逐字段对照四份字面量的实际代码。

**六个维度一个都不能丢：** 分类器标签、retain 结果、mutating 标记、Busy 探测记录、分阶段日志、scope 失效。

重点复查 `specGetLocator.verboseLog == true`——design doc 明确标注这是最容易被"顺手简化"掉的一项。

- [x] **Step 3: 句柄残留核对**

```bash
grep -c "utils.GetComManager()" sapgui/*.go | grep -v ':0' 
```

基线 747 处。残留应仅为 STA 内部用途及混合用途函数。逐个核对残留点确实含 `RunInSTA` / `SetSTAEventSink` / `ScriptingEngineOnSTA` / `ClearSTAEventSink` 之一，或属混合用途。**残留数字本身不是判据，残留的理由才是。**

- [x] **Step 4: 引用计数纪律终检**

```bash
git diff ccf2724516783c5e49a40fd451221bda70969766 -- utils/com_methods.go
```

逐行确认：`AddRef` 时序、`res.Clear()` 时序、`releaseTarget` / `releaseParams` 的 defer 注册顺序均与重构前一致。这项在 Task 3 Step 7 已查过一次，此处是合并全部工作流后的复查——Task 4/5 都动过 `utils/`。

- [x] **Step 5: 分目录净减量统计**

对比基线（`utils/` 3095 行、`sapgui/` 17999 行）：

```bash
find utils -name '*.go' | xargs wc -l | tail -1
find sapgui -name '*.go' | xargs wc -l | tail -1
```

预期 `utils/` −160~190、`sapgui/` −723。**偏差超出区间时不要调整预期去迁就结果**，先定位差异来源：`sapgui/` 偏少通常意味着有批次未完成，偏多意味着删了不该删的句柄（但那会构建失败，故更可能是统计口径问题）。

- [x] **Step 6: 全量门禁**

```bash
go build ./... && go fmt ./... && go vet ./...
```

三者全通过，`go fmt` 若产生改动一并提交。本项目禁新增测试文件，无测试环节。

- [x] **Step 7: 显式记录三处有意的行为变更**

在验证报告中列出（design doc §8 结尾已定性，此处落成交付物）：

1. **缺陷 1 日志分支** — 忙态下 "session busy" / "session recovered" 两条诊断日志从不可达变为可达；忙态不再记为 `probe failed` 的 Warn。
2. **缺陷 2 错误传播** — Parent 读取失败的 COM 错误进入日志；**门控跳过决策结果不变**。
3. **缺陷 3 属性读取探测次数下降** — 普通属性读取命中 200ms 读缓存，不再每次强制新鲜 COM `Busy` 探测。DOM 快照构建的 COM 往返减半。

三者**均不改变 MCP 响应结构与错误文案**。这一句必须在报告中明写，它是本次重构"对外无感"的核心声明。

- [x] **Step 8: 记录真机待验债务**

真实 SAP 环境下的行为未验证。门禁只覆盖编译与静态检查，覆盖不到：统一管道的引用计数在长会话下的实际配平、缺陷 3 修复后读缓存的实测命中率、879 处调用转换后的运行时等价性。

按本仓库既有同类债务方式记录（参见 `pipe-dispatch 运行时验收待跑`、`pipe 精简真机待验` 两条既有记录）。

- [x] **Step 9: 记录构建证据并提交**

```bash
comet state record-check refactor-utils-com-layer build --command "go build ./... && go fmt ./... && go vet ./..." --exit-code 0
git add utils/ sapgui/ handle/ docs/
git commit -m "chore: 完成 utils COM 层重构的导出面、策略字面量与句柄残留核验"
```

对应 tasks.md 8.1–8.6。

---

## Self-Review

**1. Spec coverage.** tasks.md 的 8 组 44 项全部落入 Task 0–7：组 1→Task 0、组 2→Task 1、组 3→Task 2、组 4→Task 3、组 5→Task 4、组 6→Task 5、组 7→Task 6、组 8→Task 7。任务编号与工作流字母的映射刻意保持一对一，避免执行时对不上号。

**2. 顺序约束覆盖。** 硬约束 A→B→C→D→F→E 已固化为 Task 1→2→3→4→5→6，且每个依赖都写进了对应任务的 Interfaces 段与前置 Step：B→E 的依赖由 Task 6 Step 1 的可执行前置检查兜住（缺包装则不可开始），C→F 的依赖在 Task 5 开头说明理由。

**3. 三个"编译器检不出"的风险点已各自配显式核验步骤。** defer 顺序（Task 3 Step 7 + Task 7 Step 4 两次）、`specGetLocator.verboseLog`（Task 3 Step 3 加粗 + Task 7 Step 2 复查）、`errSessionBusy` 文案（Task 5 Step 2 加粗"逐字不变"）。这三项是本计划最可能静默失败的地方，因此都做了双重覆盖。

**4. 两个易误降的导出符号已单列。** `SessionBusyProbe` 与 `IdleSessionIdentity` 只经 `:=` 推断被外部使用，grep 搜类型名会返回"零外部引用"的假信号。Task 1 Step 4 显式写出这一陷阱机制，而非只列名字。同理 Task 1 Step 3 强调"方法形态"这个限定词，防止把包级 `GetPropertyString`（外部 1 处引用）连带降级。

**5. 一处需要判断而 tasks.md 未指定方向的决策已明确取值。** tasks.md 3.6 只说"收敛到单一事实源"，未说以哪个为准。本计划 Task 2 Step 6 定为以 `config` 的 20s 为准，理由是项目 CLAUDE.md 记载该值已从 120 改为 20 且带完整语义说明，`utils` 侧的 2min 是遗留旧值；并预置了循环导入时的注入方案。

**6. 一处措辞校准。** design doc §5 把 `com_busy_guard.go:44-49` 的 nil 检查顺序称为"潜在而非现行缺陷"。Task 5 Step 5 保留了这个限定，并要求 commit body 如实描述为防御性修正——避免在提交历史里留下"修复了一个不存在的崩溃"的错误记录。

**7. 计数类结论一律不作完成判据。** 所有转换与删除步骤均以编译器报错为准。Task 7 Step 3 进一步明确"残留数字本身不是判据，残留的理由才是"；Task 7 Step 5 要求偏差时定位来源而非迁就结果。
