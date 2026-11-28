---
comet_change: refactor-utils-com-layer
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-15-refactor-utils-com-layer
status: final
---

# utils COM 层重构 — 技术设计

本文是对 `docs/openspec/changes/refactor-utils-com-layer/design.md` 高层框架的深度技术细化。动机与范围见该 change 的 `proposal.md`，不在此重复。

## 1. 现状实测数据

```
utils/                17 文件   3095 行   66 个导出名
handle/               66 文件   （消费方）
sapgui/               88 文件   （消费方，884 处 mgr.X + 744 行句柄声明）
门禁基线              go build / go vet / go fmt 全通过
```

`utils/` 逐文件行数：`commanager.go` 539、`com_methods.go` 368、`com_session_probe.go` 326、`com_helpers.go` 271、`busy_guard.go` 255、`com_locator.go` 230、`com_request_scope.go` 175、`sap.go` 163、`valid.go` 136、`com_errors.go` 121、`com_execution_context.go` 112、`com_busy_guard.go` 111、`com_locator_target.go` 91、`com_dispatch.go` 59、`com_event_sink_windows.go` 58、`com_event_pump_windows.go` 48、`com_conversion.go` 32。

## 2. 四份脚手架的差异矩阵

这是工作流 C 合并的验收清单，六个维度必须逐项保留：

| 维度 | callMethodConverted | getPropertyConverted | GetLocatorProperty | PutVoidProperty |
|---|---|---|---|---|
| 分类器标签 | `CallMethodConverted` | `GetPropertyConverted` | `GetLocatorProperty` | `PutVoidProperty` |
| retain 结果 | 仅 ReadOnly/ResolverMeta | 无条件 | 不 retain（只取 Id） | 不适用 |
| mutating 标记 | 按分类结果 | 不标记 | 不标记 | 硬编码 Mutating |
| Busy 探测记录 | 不记录 | 记录（`Busy` 属性） | 不记录 | 不适用 |
| 分阶段日志 | 仅失败阶段 | 仅失败阶段 | 全阶段（含 success） | 仅失败阶段 |
| scope 失效 | 按 kind | 不失效 | 不失效 | 按属性名白名单 |

`GetLocatorProperty` 的全阶段日志是最容易在合并时被"顺手简化"掉的一项，必须显式保留。

## 3. 三个缺陷的根因

### 缺陷 1 — 忙态被误报为探测失败

`checkSessionBusyOnCOMThread`（`busy_guard.go:238-255`）用 `(true, error)` 同时表达"忙"与"出错"：

```go
if busy {
    return true, fmt.Errorf("sap gui session is busy")
}
```

该返回值传入 `recordProbe(sessionKey, busy, err)`（`com_busy_guard.go:60`）后，在 `busy_guard.go:130` 命中 `err != nil` 分支：

```go
if err != nil {
    slog.Warn("SAP GUI BusyGuard probe failed", ...)
    return          // ← 提前 return
}
if busy && !previousBusy { slog.Info("session busy", ...) }        // :134 不可达
if wasUncertain && !busy { slog.Info("session recovered", ...) }   // :137 不可达
```

后果：忙态下 `:134`/`:137` 两条诊断日志永远不触发，所有忙态统一记为 `probe failed` 的 Warn。`uncertainUntil` 的清除条件（`err == nil && !busy`）取值不变——忙态本就不该清除——因此这是纯诊断缺陷，非状态机缺陷。

### 缺陷 2 — COM 错误被吞掉且三种语义不可区分

`resolveSessionDispatch`（`com_dispatch.go:23-59`）有三条 `return nil, false, nil` 路径：

- `:45-47` Parent 读取失败 → **错误被吞掉**
- `:50` `parent == nil` → 真正的"未找到"
- `:58` depth 16 耗尽 → 真正的"未找到"

调用方 `sessionKeyFromDispatch`（`busy_guard.go:187`）→ `checkBusyGuardOnCOMThread`（`com_busy_guard.go:39-43`）拿到 `err == nil, session == nil` 后静默跳过门控。跳过本身是保守正确的，但日志里看不到真实失败原因。

### 缺陷 3 — 分类标签不匹配导致读缓存失效（影响最大）

`classifyCOMOperation`（`busy_guard.go:151-156`）的操作标签匹配表：

```go
switch strings.ToLower(strings.TrimSpace(operation)) {
case "putproperty":                                                      return comOperationMutating
case "getproperty", "getpropertystr", "getlocatorproperty", "resolvecomlocatorid": return comOperationReadOnly
}
```

四个调用点实际传入的标签与匹配结果：

```
"CallMethodConverted"  → 无匹配 → 成员名启发式（方法名场景，符合设计意图）
"GetPropertyConverted" → 无匹配 → 成员名启发式 → Mutating    ✗ 缺陷
"PutVoidProperty"      → 无匹配 → 成员名启发式 → Mutating    （恰好正确）
"GetLocatorProperty"   → 命中   → ReadOnly                   ✓
```

SAP GUI 属性名（`Text`、`Name`、`Changeable`、`Tooltip`、`ScreenLeft`…）既无 `get`/`is` 前缀（`isReadOnlyMethodName` 返回 false），也不在解析器方法名表内（`isResolverMethodName` 返回 false），因此落到 `busy_guard.go:164` 的 `return comOperationMutating`。

传入 `decision(sessionKey, kind)`（`:83-87`）后命中：

```go
case comOperationMutating, comOperationUnknown:
    decision.probe = true
    decision.reason = "fresh_check_required"
```

后果：**每次普通属性读取都强制一次新鲜 COM `Busy` 探测**，`busyGuardReadTTL = 200ms` 的读缓存在最热的 GetProperty 路径上完全失效。DOM 快照构建会连续读取数百个属性，COM 往返因此翻倍。

`id`/`type`/`parent`/`info`/`systemsessionid` 与 `busy` 不受影响——它们在 `:147`/`:145` 被提前判为 ResolverMeta/BusyProbe 并在 `checkBusyGuardOnCOMThread:36` 直接返回。

## 4. 统一 STA 调用管道设计

### 4.1 策略描述符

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

枚举零值刻意设计为"最保守"或"无效"：`retainNone`/`mutateNone` 漏写不会误 retain 或误标记；`classifyInvalid` 漏写会被 init 断言拦截。

### 4.2 四份字面量

全字段显式书写——漏写字段在 review 中表现为缺行，而非静默零值：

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

其余三份同构书写：`specCallMethod`（`classifyFromMemberName`、`retainReadOnlyKinds`、`mutateByKind`、`recordBusy:false`、`verboseLog:false`、`invalidate` 按 kind）、`specGetLocator`（`baseKind: comOperationReadOnly`、`retainNone`、`mutateNone`、`verboseLog:true`）、`specPutProperty`（`baseKind: comOperationMutating`、`classifyFromBaseKind`、`retainNone`、`mutateAlways`、`invalidate: propertyInvalidatesRequestScope`）。

`classifyBy` 的取值即体现设计意图：方法调用用成员名启发式（`FindById` → resolver、`GetSubNodesCol` → readonly、`Press` → mutating），属性访问用编译期基线。缺陷 3 从"改对字符串"升级为"结构上不可能再发生"。

### 4.3 init 断言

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

### 4.4 defer 顺序保持

管道内 defer 注册顺序必须与重构前逐字一致：`releaseTarget` → `releaseParams` → `res.Clear()`。retain 发生在 `res.Clear()` 之前，且 `retainRequestDispatchOnSTA` 内部先 `AddRef`（`com_request_scope.go:78`），因此引用计数配平不变。

## 5. 缺陷修复的具体形态

**缺陷 1**：`checkSessionBusyOnCOMThread` 改为 `(busy bool, err error)`，忙态返回 `(true, nil)`。由调用点 `checkBusyGuardOnCOMThread` 承担对外错误转换：

```go
busy, err := checkSessionBusyOnCOMThread(session)
m.busyGuard.recordProbe(sessionKey, busy, err)   // 现在 err 只表示真错误
if err != nil { return err }
if busy { return errSessionBusy }                 // 对外错误文案不变
m.markExecutionScopeBusyCheckedOnSTA(execution, sessionKey)
return nil
```

`errSessionBusy` 文案保持 `sap gui session is busy`，`handle/` 的 `session_busy` 语义不受影响。

**缺陷 2**：`:45-47` 改为 `return nil, false, err`；`:50` 与 `:58` 保持 `nil, false, nil`。`checkBusyGuardOnCOMThread:40-43` 已有错误分支记 debug 日志并跳过门控，跳过决策结果不变。

同时修正一处潜在 nil 解引用：`com_busy_guard.go:44-49` 当前先 `defer session.Release()` 再判 `session == nil`。当前 `sessionFromCOMTargetOnThread` 在 `releaseSession == true` 时必然返回非 nil session，所以是潜在而非现行缺陷；合并时把 nil 检查提到 defer 之前。

## 6. 句柄消除的执行约束

`sapgui/` 的 884 处 `mgr.X(...)` 分布与处理：

```
mgr.CallVoidMethod        265   已有包级包装 → 直接转换
mgr.CallMethodValue       227   工作流 B 新增包装
mgr.GetPropertyValue      163   工作流 B 新增包装
mgr.PutVoidProperty        93   已有包级包装 → 直接转换
mgr.ToInt32                73   工作流 B 新增包装
mgr.ToBool                 58   工作流 B 新增包装
mgr.RunInSTA                2   STA 内部 → 保留句柄
mgr.SetSTAEventSink         1   STA 内部 → 保留句柄
mgr.ScriptingEngineOnSTA    1   STA 内部 → 保留句柄
mgr.ClearSTAEventSink       1   STA 内部 → 保留句柄
```

879 处可转换，随之删除约 739 行句柄声明（744 行减去仅含 STA 内部用途的函数）。

**硬约束**：禁止全局正则替换。必须逐函数确认该函数内 `mgr` 的**全部**用途都可包级化后才删句柄行；混合用途的函数保留句柄。漏改的安全网是编译器——删了句柄行却漏改某处 `mgr.X`，Go 会报 undefined；留了句柄却全部改完，Go 会报 declared and not used。两个方向都构建失败。

## 7. 静态验证机制

无自动化回归网，验证完全依赖以下机制：

1. **导出面逐行 diff**：`go doc -all ./utils | grep -E '^(func|type) '` 产出 66 行基线，重构后再产一份。差异必须仅为预期的删除（13 常量）、降级（约 20 符号）、改名（同义名收敛）三类。
2. **策略字面量对表**：四份字面量逐字段对照 §2 差异矩阵 6 行。
3. **句柄残留核对**：`sapgui/` 中 `utils.GetComManager()` 应从 747 降到仅剩 STA 内部用途。
4. **引用计数纪律核对**：`AddRef` 时序、`res.Clear()` 时序、defer 顺序。
5. **分目录净减量**：`utils/` 预期 −160~190、`sapgui/` 预期 −723。
6. **每工作流独立门禁**：`go build ./...` + `go vet ./...`。

不做真机 SAP 抽验，记为已知待验债务（与项目现有做法一致）。

## 8. 边界条件与不变量

- 一次 `runInSTAWithExecutionContext` = 一个排队 `comTask`，STA worker 串行取任务 → 单 task 内原子。这是探针不得并入统一管道的根据。
- `ComTaskPolicyWaitForCompletion` 路径不继承前台取消与超时（`commanager.go:391-393`），管道不得改变该语义。
- `detachStuckSTAWorker` 的超时解绑逻辑（`commanager.go:350-366`）针对调试器冻结场景专门设计，本次不动。
- Busy 门控的 TTL 取值（读 200ms、uncertain 10s）、bypass 清单、uncertain 语义均不变。
- `probe_phase` 是 MCP 可观测字段，取值集合不变。
- 三处有意行为变更：缺陷 1 日志分支、缺陷 2 错误传播、缺陷 3 属性读取探测次数下降。均不改变 MCP 响应结构与错误文案。
