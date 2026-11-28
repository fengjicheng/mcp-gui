---
comet_change: fix-event-sink-com-safety
role: technical-design
canonical_spec: openspec
archived-with: 2026-08-17-fix-event-sink-com-safety
status: final
---

# 事件 sink COM 安全性修复 — 技术设计

本文是对 `docs/openspec/changes/fix-event-sink-com-safety/design.md`（高层方案框架，决策 D1–D6）的深度技术细化，不替代它。高层决策的动机与备选方案对比见该文；本文只写实现层面的设计。

---

## 1. 改动面与不变量

### 1.1 改动面

```
sapgui/GuiEventSink.go            A(部分) C  D  F  G  H
sapgui/GuiApplication_events.go   A(部分) B  I
utils/com_event_sink_windows.go   E
utils/commanager.go               E(字段注释)
```

不动 `handle/` 下的任何调用点。`adviseWorkerEventSink` 与 `utils.SessionIDFromEventArgs` 的现有用法已经符合收紧后的契约。

### 1.2 必须保持的不变量

| 编号 | 不变量 | 为什么 |
|------|--------|--------|
| INV-1 | `lpVtbl` 保持为 `GuiEventSink` 的首字段 | sink 的 COM 身份就是其首地址；`COMIdentity()` 依赖该布局 |
| INV-2 | 现有单 sink 流程的可观察行为不变 | 本次是缺陷修复，不是功能变更 |
| INV-3 | `sapgui → utils` 单向依赖不变 | 既定架构约束，utils 以 `interface{}` 持有 sink 规避 import cycle |
| INV-4 | 连接点与 cookie 的所有权保持单一归属 utils | 双持有会导致 double-free |
| INV-5 | handler 内不得重入 ComManager 任务通道 | STA 正在 `Invoke` 内，task 通道无人 drain，同线程死锁 |

---

## 2. sink 字段模型

### 2.1 三类语义

```
GuiEventSink
├─ lpVtbl   *guiEventSinkVtbl   不可变。COM 身份，首字段位置固定（INV-1）
├─ handler  EventHandler        构造时写入，之后只读
├─ ref      int32               可变。依赖「COM 回调被 marshal 到 STA 线程」的串行假设
└─ eventIID *ole.GUID           write-once-before-publish（新增）
```

### 2.2 为什么 `eventIID` 与 `ref` 不能用同一套说辞

`ref` 的安全性依赖一个**假设**：所有 COM 回调（含 `AddRef`/`Release`）都被 marshal 到 ComManager 的 STA 线程，因此裸 `s.ref++` 不会并发。该假设在当前架构下成立（`runSTAWorker` 在 sink advised 后切入消息泵模式），但它是假设。

`eventIID` 不需要这个假设。它的写入点严格早于 `Advise` —— 而 `Advise` 是**第一个把 sink 指针交给 COM 的动作**。在此之前 sink 对外不可达，不存在任何并发读者；在此之后该字段永不修改。因此它是事实上的只读字段。

注释必须按这三类分组说明，不得笼统写「sink 字段靠 STA 串行」。把 `eventIID` 归入「靠假设」一类会误导后人，让他们以为可以在 `Advise` 之后修改它。

### 2.3 `ref` 的语义澄清（缺陷 F）

`ref` 不参与生命周期管理：

- `guiSinkRelease` 递减到 0 时**不**释放任何东西
- sink 的实际生命周期由 `utils.comSTAState.eventSink` 持有的 Go 引用决定
- `ref` 存在的唯一目的是给 `AddRef` / `Release` 提供一个符合 COM 约定的返回值

这是**刻意偏离** COM 引用计数规范的设计，并非疏漏。注释必须写明这一点，否则后人会试图"修正"它，反而引入真正的生命周期 bug。

同时说明：`ref` 无下界保护，理论上可变负；因为它不参与任何决策，负值无害。

---

## 3. IID 协商链路（缺陷 C、D）

### 3.1 完整链路

```
AdviseOn(target)
  │
  ├─ QueryInterface(IID_IConnectionPointContainer)
  │
  ├─ discoverEventIID(container)
  │    ├─ rawEnumConnectionPoints
  │    ├─ 循环 rawEnumNext，上限 16 次
  │    │    ├─ rawGetConnectionInterface(cp)
  │    │    ├─ cp.Release()                 ← 每次循环都释放，不早退不影响
  │    │    └─ 记录候选 IID 到列表
  │    ├─ 日志列出全部候选
  │    ├─ 候选数 > 1 → 额外 warn
  │    ├─ 达到上限 16 → warn 并停止枚举
  │    └─ 返回第一个候选
  │
  ├─ s.eventIID = iid          ★ 写入点：sink 此刻尚未对外可达
  │
  ├─ FindConnectionPoint(iid) → cp
  │
  └─ cp.Advise(s.COMIdentity())   ← 第一次把 sink 指针交给 COM
                                     此后 s.eventIID 永不修改
```

### 3.2 `guiSinkQueryInterface` 的判定顺序

```
iid == IID_IUnknown   → AddRef, *punk = this, S_OK
iid == IID_IDispatch  → AddRef, *punk = this, S_OK
s.eventIID != nil 且 iid == *s.eventIID
                      → AddRef, *punk = this, S_OK      ★新增
其余                   → *punk = nil, E_NOINTERFACE
```

现有的 `punk == nil || iid == nil → E_POINTER` 防御保持不变，位置在最前。

### 3.3 `eventIID == nil` 的回退保证

`eventIID` 为 nil 时跳过第三个分支，行为与现状完全一致。这保证了任何绕过 `AdviseOn` 构造 sink 的路径（如未来的测试桩或其他 advise 入口）不会因为字段未初始化而行为退化。

### 3.4 为什么这一步是下个 change 的前提

下个 change 要把 sink advise 到 `GuiSession` 上。`GuiSession` 的 outgoing dispinterface 是**另一个 IID** —— 官方文档中 session 级事件（`sap_gui_scripting_api8.00PL08.txt:8660-8870`）与 Application 级事件（同文件 `2035-2070`）分属两个对象、两套事件表。硬编码两个标准 IID 的做法届时无法扩展；让 sink 记住"自己是绑到哪个 IID 上的"是必要的一般化。

### 3.5 D4 的推迟边界与下个 change 的判定条件

本次**不改**选择策略，仍返回第一个候选。理由：现有代码取到第一个就 `return`，从未枚举完，因此 ScriptingEngine 实际暴露几个连接点是未知量。若本次直接改成「多于一个就报错」，而它恰好有多个，会当场破坏功能 —— 且无法在无 SAP GUI 的环境中发现。

真机日志给出候选数量 N 之后，下个 change 按下表接手：

| 真机观测 | 下个 change 的策略 |
|----------|-------------------|
| N == 1 | 改为「枚举后候选数必须为 1，否则返回错误」 |
| N > 1 | 改为「由调用方传入期望的 IID，`discoverEventIID` 只负责校验该 IID 在候选列表中」 |

这两条是互斥的确定性规则，不需要再次设计讨论。

### 3.6 枚举上限

上限取 16，与 `extractDispatchArgs` 中 `cArgs > 16` 的现有防御风格一致。达到上限时记 warn 并停止枚举，用已收集的候选继续。

这是新增的防御：现有代码取第一个就返回，天然规避了「`EnumConnectionPoints` 实现异常导致持续返回」的死循环。改为枚举全部后必须补上这个界。

引用管理不受影响 —— 现有循环体每次都调用 `cp.Release()`，取消早退只是少一次提前 `return`。

`rawEnumNext` 同时返回 connection point、正常结束标志和真实错误。`S_FALSE`/零 fetched 是正常结束；其他失败 HRESULT 必须与结束状态区分。已有候选后遇到真实错误时记 warn 并继续使用第一个候选，保持 D4 的选择策略，同时避免日志把不完整枚举误报为完整结果。

---

## 4. sink registration 与事务协议（缺陷 E、I）

### 4.1 最小稳定所有权单元

```go
type staEventSinkRegistration struct {
	sink   interface{}
	cp     *ole.IConnectionPoint
	cookie uint32
}
```

这三个值共同描述一次不可拆分的 COM 订阅。registration 的 `disconnect` 只有在 `Unadvise` 成功后才 `Release` 连接点并清空字段；`Unadvise` 失败时完整保留三者，保证仍可能回调的 sink 始终有 Go 根。

`comSTAState` 当前只持有一个 `*staEventSinkRegistration`。本次不实现 map、session key 或多 sink 路由；下个 change 只需把单指针替换为 `map[key]*staEventSinkRegistration`，无需重写生命周期语义。

### 4.2 state-bound STA task

普通 `runInSTAContext` 在入队时同时捕获 tasks channel 与对应的 `*comSTAState`，事件生命周期事务使用该精确 state。不得在阻塞 COM 调用之后重新读取 `m.sta`：调用超时会把 `m.sta` 解绑，后续还可能绑定到另一个 worker；重新读取会丢失旧 state，或从旧 apartment 误写新 state。

若事务在 COM 调用中超时成为 orphan，闭包仍持有原 state。新 Advise 最终成功时 registration 写入原 state；旧 worker 随后响应已关闭的 stop，先 `releaseAll` 再退出，因此不会留下已发布但失去 Go 根的 sink。

### 4.3 事务式替换顺序

```text
replaceSTAEventSink(state, advise)
  ├─ state.registration != nil
  │    ├─ Unadvise(old cookie) 失败 → 保留旧 registration，返回错误
  │    └─ 成功 → Release(old cp)，清空旧 registration
  ├─ advise() 创建并 Advise 新 sink
  │    └─ 失败 → 返回错误，state 保持无 registration
  └─ 保存 new registration，sinkAdvised = true
```

关键点是旧订阅清理发生在新 sink 发布之前，因此不再需要“新 sink 已 Advise 后即使旧清理失败也必须覆盖”的危险分支。sapgui 只提供创建/Advise 回调，registration 的构造、保存和释放唯一归属 utils。

### 4.4 worker 退出时的失败隔离

正常 Clear 或替换时，`Unadvise` 失败会保留 state 与完整 registration，调用方得到错误。worker 退出时无法保留即将销毁的 apartment；若 `releaseAll` 的 `Unadvise` 仍失败，先在原 STA `Release` 本地 connection point 引用，再由 ComManager 把 sink 的 Go 根隔离到进程生命周期并记录 error，不在其他 apartment 重试旧连接点。

隔离集合只接收 worker 退出清理失败的 sink 根，不保存正常 registration，不提供查询、重试或路由能力。它是 UAF 防线，不是提前实现多 sink。

### 4.5 cookie 与 handler 边界

`UnadviseEvents(cookie)` 的形参仍被丢弃，不做一致性校验；真实 cookie 来自 registration。EventHandler 的硬约束是：不得重入 ComManager，borrowed dispatch 与原始 args 不得逃逸。现有 handler 同步写 pipe 可能阻塞 STA，但不违反这两条硬约束；非阻塞事件投递作为范围外债务独立设计。

---

## 5. 契约落位与核对表（缺陷 A、B、F、H、I）

### 5.1 落位原则

契约要写在**会被违反的地方**。改 `extractDispatchArgs` 的人不会去读 `EventHandler` 的 doc comment。

| 契约 | 落位 |
|------|------|
| A — IDispatch 生命周期边界 | `extractDispatchArgs`（产生该指针的地方） |
| B — 四个事件的 args 形状 | `EventHandler`（下游唯一必读入口） |
| F — refcount 语义 | `guiSinkAddRef` / `guiSinkRelease` |
| H — dispid 来源是实测 | `guiSinkInvoke` 的 dispid 分派处 |
| I — cookie 来源与参数语义 | `UnadviseEvents` |

否决的两个替代方案：全部集中在 `EventHandler`（F 和 H 不属于它的职责，会让注释变成杂物间）；文件头统一声明块（会随文件增长被推离视线，且违反 Go 的 doc comment 惯例）。

### 5.2 A 的契约措辞要点

`extractDispatchArgs` 返回的 `*ole.IDispatch` 来自 `VARIANT.ToIDispatch()`，**不经 `AddRef`**。source 在 `Invoke` 返回后释放 DISPPARAMS，因此该指针仅在 handler 同步执行期内有效。

必须明确：**不得跨出 handler 生命周期**。需要保留时，handler 自行 `AddRef` 并负责 `Release`，或先读出标量（如 `Id` 字符串）再传递。

现有 `EventHandler` 注释把操作写成「仅允许」日志、直接读取和非阻塞入队，但唯一 handler 在同步读出 `Id` 后还会同步写 pipe。硬约束应只陈述可证明的安全边界：不得重入 ComManager，且不得让裸 dispatch 或原始 args 逃逸。同步 pipe 写入可能阻塞 STA，作为独立债务记录，不在本 change 修改 `handle/`。

### 5.3 B 的契约措辞要点

四个事件的 args 形状各不相同，必须逐个列出（依据 `sap_gui_scripting_api8.00PL08.txt:2035-2070`）：

```
CreateSession (Session)                          args[0] = *ole.IDispatch
DestroySession(Session)                          args[0] = *ole.IDispatch
Error         (ErrorId, Desc1..Desc4)            5 个标量，无 Session
IgnoreSession (SessionMainWindowHandle)          1 个整数，无 Session
```

现有注释只写「args[0] 通常是新建/销毁 Session 的裸 `*ole.IDispatch`」。下游若按 args[0] 是 session 处理 `Error` 事件，拿到的是 ErrorId —— 当前 `SessionIDFromEventArgs` 的类型断言会失败并返回空串，属于安全失败，但这是巧合而非设计。

### 5.4 H 的契约措辞要点

必须说明 dispid 取值来源是**实测**而非官方文档：

- `GuiEventType`（文档 §1.4.3，行 13065）在全文中只定义、零引用
- 文档的 dispid 表 `GuiMagicDispIDs`（§1.4.5）只收录属性与方法，无任何事件条目
- 2002–2005 能工作是运行时验证的结论

不写这一点的后果很具体：后人会以为 `GuiEventType` 的全部取值都有文档背书，进而放心地把 514 / 515 / 1288 / 1289 直接填进 `guiSinkInvoke` 的 switch —— 而那些值是否为真实 dispid 尚未验证。

### 5.5 契约核对表

新建 `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`：

| 列 | 内容 |
|----|------|
| 编号 | A / B / F / H / I |
| 契约断言 | 一句话，可独立判真假 |
| 文档依据 | `sap_gui_scripting_api8.00PL08.txt:<行号>`；无文档依据的标「实测」 |
| 代码位置 | `文件:符号` |
| 核对方式 | 读代码确认注释与实现一致 |

存在理由：五条契约无法被 `go build` / `go vet` 验证 —— 编译器不检查注释是否正确。核对表把它们变成可勾选项。归档后可被下个 change 直接复用为前置检查清单（新 handler 要遵守 A、per-session sink 要遵守 4.1 的所有权契约）。

---

## 6. 验证策略

本项目不写测试文件、不以测试为交付门禁（`CLAUDE.md` 的 Verification 章节）。四类：

### 6.1 静态门禁

```
go build ./...
go fmt ./...
go vet ./...
git diff --name-only     # 必须只有 4 个文件 + change 目录产物
```

### 6.2 编译期断言（缺陷 G）

用 `unsafe.Sizeof` 校验 `dispParamsView` 与 `ole.DISPPARAMS` 尺寸一致，形式为编译期常量断言而非运行期检查 —— 布局不匹配是构建期即可确定的事实，且运行期检查会落在 STA 回调热路径上。

注释必须承认局限：**尺寸相等不证明字段顺序相同**。若 go-ole 未来交换两个同宽度字段的顺序，断言不会报警。断言的作用是在布局尺寸变化时提供早期信号，不是完备证明。注释中同时记录当前预期的字段顺序（`rgvarg` / `rgdispidNamedArgs` / `cArgs` / `cNamedArgs`）供人工比对。

### 6.3 代码审查

按 5.5 的契约核对表逐行对照。这是 A/B/F/H/I 五项唯一的验收手段。

### 6.4 真机待验清单（按生命周期分工）

| 位置 | 内容 | 理由 |
|------|------|------|
| change 目录 | 三项全部：advise 仍成功 / 事件仍能触发 / `discoverEventIID` 日志显示的候选数量 | verify 阶段的检查清单，随 change 归档 |
| 项目 memory | 只记「候选数量」，注明是下个 change 的前置输入并链回本 change | 前两项作用域随 change 结束；第三项是下个 change 的**输入**（决定 3.5 表格走哪一行），仅留在 change 目录会随归档沉底 |

---

## 7. 已知局限

| 局限 | 说明 |
|------|------|
| D4 缺陷未真正修复 | 仍返回第一个候选，只把未知量转成真机可观测事实。修复条件见 3.5 |
| registration 替换与失败隔离难以触发 | 正常 watcher 只注册一次；通过 state-bound task、失败时保留 registration 和进程级根隔离保证所有权，真机未触发时不伪造通过 |
| 契约无法自动验证 | A/B/F/H/I 五项，缓解手段只有核对表 + 人工审查 + 注释绑定文档行号 |
| 断言不校验字段顺序 | 见 6.2 |
| C 触及 COM 协商路径 | QI 新增接受一个 IID 属于放宽而非收紧，理论上不会让原本成功的 QI 失败，但真机必须验证 advise 仍成功 |

---

## 8. 对下个 change 的交接

本 change 完成后，session 级事件接线的三个前置条件状态：

| 前置 | 状态 |
|------|------|
| sink 能绑到非 ScriptingEngine 的 outgoing IID | **已就绪**（3.4） |
| 多 sink 并存 | **未就绪** —— `comSTAState` 仍只持有一个 registration；其所有权与失败语义已稳定，下个 change 只需把存储改为 map（4.1） |
| 新 handler 有明确的 IDispatch 生命周期契约 | **已就绪**（5.2），并可经核对表复用 |

另外两条需要在下个 change 设计时纳入、本次不实现的约束：

- `ProgressIndicator(percentage, Text)` 与 `AbapScriptingEvent(param)` **不带 Session 参数**（`sap_gui_scripting_api8.00PL08.txt:8830-8870`）。因此不能用单个共享 sink 收所有 session 的事件 —— 收到进度回调时无从判断归属。这是 per-session sink 的根本原因，也是 map 化的真实驱动力。
- 官方文档明确警告：事件 handler 内不得触发会导致同类事件的动作，否则无限循环。因此若用 `EndRequest` 驱动任务出队，handler 只能投递信号，出队动作必须异步解耦。
