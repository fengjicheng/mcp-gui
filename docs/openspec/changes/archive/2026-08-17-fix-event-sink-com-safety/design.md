## Context

见 proposal.md「Why」。此处只补充影响方案选择的当前状态与约束。

**事件 sink 的审查前实现结构**

```
sapgui/GuiEventSink.go
  GuiEventSink{ lpVtbl, ref, handler }   手写 IDispatch vtable
  AdviseOn(engine)  QI IConnectionPointContainer
                    -> discoverEventIID  运行时枚举，取第一个
                    -> FindConnectionPoint(iid) -> Advise -> (cookie, cp)
                        │
                        └─ 所有权移交给 utils，sink 自身不持有

utils/commanager.go  comSTAState{ eventSink interface{}, eventConnCP, eventCookie, sinkAdvised }
                     单份字段，非集合
```

D1 将上述三个平行所有权字段收束为单个 registration；这是替换旧实现，不保留双路径。

**三条硬约束**

1. `sapgui → utils` 是既定单向依赖。sink 对象在 sapgui 包，其连接点与 cookie 的所有权在 `utils.comSTAState`；utils 以 `interface{}` 持有 sink 的 Go 引用防 GC。本设计不改变该归属。
2. 所有 sink 回调在 ComManager 的 STA 线程内同步触发（`Invoke` 内），handler 不得重入 ComManager 任务通道。
3. COM 行为无法在无 SAP GUI 的环境中验证。任何"改了之后 Advise 还能不能成功"的问题都只能靠真机确认。

**下一个 change 的三个已知需求**（决定本次取舍方向）

- 多个 sink 同时存在（per-session advise）
- sink 绑定到 GuiSession 的另一个 outgoing IID
- 新增 handler（会重新面对 IDispatch 生命周期问题）

## Goals / Non-Goals

**Goals**

- 消除两处潜伏的内存安全问题（重复绑定的 use-after-free 与连接点泄漏、裸 IDispatch 越界使用）
- 把「靠对方实现细节侥幸成立」的地方改成「按 COM 契约成立」
- 把隐含假设显式化：go-ole 结构体布局、dispid 来源、引用计数语义
- 保持正常单 sink 流程的可观察行为不变；旧 `Unadvise` 失败从“继续覆盖”改为显式返回错误并保留旧订阅

**Non-Goals**

- 不做 `comSTAState` 的单份 → map 改造（那是下个 change 的功能需求，不是本次的缺陷）
- 不引入 session 级事件的任何 dispid、case 或 advise 逻辑
- 不改动 `handle/` 下的调用点
- 不为 COM 行为补自动化测试（项目约定不以测试为交付门禁）

## Decisions

### D1 — E 的修法：registration 所有权单元 + STA 内事务式替换

用 `staEventSinkRegistration` 聚合 sink 的 Go 引用、连接点和 cookie。`comSTAState` 当前只持有一个 registration，不引入 map。事件注册事务必须绑定到任务入队时捕获的精确 STA state，并按固定顺序执行：

1. 旧 registration 存在时调用 `Unadvise`；失败则保留完整旧 registration 并返回错误。
2. `Unadvise` 成功后 `Release` 旧连接点并清空旧 registration。
3. 调用 sapgui 提供的回调创建并 Advise 新 sink。
4. Advise 成功后把新 registration 写入步骤 1 捕获的同一个 state。

不得在新 sink 已 Advise 后重新读取可被超时解绑或替换的 `m.sta`。若任务超时成为 orphan，局部捕获的 state 仍持有新 registration；旧 worker 返回后由 `releaseAll` 清理，不产生已发布但失去 Go 根的 sink。

worker 退出时若 `Unadvise` 仍失败，先在原 STA 释放本地 connection point 引用，再由 ComManager 只隔离 sink 的 Go 根直到进程退出，并记录 error；不把该异常集合当作正常多 sink 容器，也不在其他 apartment 重试 COM 操作。

| 方案 | 评价 |
|------|------|
| **registration + state-bound transaction**（选中） | 所有权和失败语义只有一份；超时、旧 Unadvise 失败和新 Advise 失败均不丢 Go 根；下个 change 只需把单 registration 存储改成 map |
| 生命周期操作无限等待 | 可避免超时解绑，但 watcher 启动可能永久阻塞，且不能单独解决旧 Unadvise 失败 |
| 失败 registration 正常集合化 | 能保留多个失败项，但把异常路径混入正常多 sink 设计，复杂度和后续清理责任过高 |
| 直接改成 map | 越界。map 是下个 change 的功能需求，本次只稳定 registration 的所有权语义 |

### D2 — A 的修法：只收紧契约，不在 `extractDispatchArgs` 内 AddRef

`extractDispatchArgs` 保持不 `AddRef`；改为在 `EventHandler` 契约中写明：args 中的 `*ole.IDispatch` **不得跨出 handler 生命周期**，需要保留必须在 handler 内自行 `AddRef` 或读出标量。

不做内部 `AddRef` 的理由：一旦 sink 增加引用，就必须定义谁在何时 `Release`，而 handler 是用户提供的闭包，无法保证。当前 handler 经 `SessionIDFromEventArgs` 同步读出字符串，符合 borrowed dispatch 生命周期；其后同步写 pipe 可能阻塞 STA，但不重入 ComManager。该阻塞问题登记为后续债务，不在本 change 修改 `handle/`。

### D3 — C 的修法：sink 记住 advise 用的 IID

`AdviseOn` 把 `discoverEventIID` 返回的 IID 存入 sink 字段，`guiSinkQueryInterface` 在原有 `IID_IUnknown` / `IID_IDispatch` 之外也接受该 IID。

按 COM 连接点契约，`IConnectionPoint::Advise` 会对传入的 IUnknown 查询该连接点的 IID。当前实现能工作，是因为 SAP 走了 dispinterface 的 IDispatch 路径 —— 这是对方的实现细节，不是契约保证。此外，下个 change 要 advise 到 GuiSession，那是**另一个 IID**，硬编码两个标准 IID 的做法届时无法扩展。

字段写入发生在 `AdviseOn` 内、`Advise` 调用之前，且全程在 STA 线程内，不引入并发问题。

### D4 — D 的修法：枚举全部并记录，但仍选第一个（本次不改选择策略）

`discoverEventIID` 改为枚举**全部**连接点、日志列出每个候选 IID，然后**仍然返回第一个**。多于一个候选时额外记 warn。

`IEnumConnectionPoints.Next` 必须区分 `S_FALSE` 正常结束与其他失败 HRESULT。真实枚举错误至少记 warn，不能静默伪装为完整枚举；已有候选时仍保持返回第一个候选的选择策略。

这是本设计里唯一一处"明知不够好但故意不改到位"的决定，理由是：

- 当前实现取到第一个就 `return`，**从未枚举完**，所以我们并不知道 ScriptingEngine 到底暴露几个连接点
- 若本次直接改成"多于一个就报错"，而 ScriptingEngine 恰好有多个，会当场破坏现有功能 —— 且无法在无 SAP GUI 的环境中发现
- 先枚举 + 记录，把这个未知量变成真机日志里的事实；确认之后，由下个 change（它本来就要引入"按调用方指定 IID 选择"）一并改成严格策略

替代方案「多候选时报错」被推迟而非否决。

### D5 — G 的断言形式：编译期而非运行期

用 `const _ = unsafe.Sizeof(...)` 形式的编译期断言校验 `dispParamsView` 与 `ole.DISPPARAMS` 尺寸一致，而非运行期 panic 检查。布局不匹配是构建期就能确定的事实，没有理由推迟到运行期；且运行期检查会出现在 STA 回调路径上。

尺寸相等不能证明字段顺序相同 —— 这一点在注释中说明，断言的作用是在 go-ole 升级导致布局变化时**提供一个大概率的早期信号**，不是完备证明。

### D6 — 跳过 specs

设置 `.openspec.yaml` 的 `skip_specs: true`。本次不改变任何已规约的对外行为；D1/D4 涉及的行为差异都在当前不可达的路径上（二次 advise、多连接点），不构成能力级需求变更。与同类归档 change `2026-08-15-refactor-utils-com-layer`、`2026-08-12-enforce-handle-sapgui-boundary` 的处理一致。

## Risks / Trade-offs

**[C 的改动可能影响 Advise 成功率]** → sink 的 `QueryInterface` 新增接受一个 IID 属于放宽而非收紧，理论上不会让原本成功的 QI 失败。但这是本次唯一触及 COM 协商路径的改动，真机验证必须覆盖「watcher 启动后 advise 成功」这一条。

**[D 保留"取第一个"意味着缺陷未真正修复]** → 本次只把未知量转成可观测事实（日志）。需在验收中明确记为待办，并在下个 change 的前置条件里引用，避免被遗忘。

**[编译期断言只校验尺寸，不校验字段顺序]** → 已在 D5 中承认。若 go-ole 未来交换同宽度字段的顺序，断言不会报警。缓解：注释写明该局限，并在断言旁标注字段顺序的预期。

**[registration 替换和异常隔离路径难以真机触发]** → 当前 watcher 正常只注册一次，旧 Unadvise 失败与 worker 退出隔离路径无法稳定制造。通过单一所有权对象、失败时不清空状态、state-bound task 审查和静态门禁降低风险；不伪造运行通过。

**[handler 同步 pipe 写入可能阻塞 STA]** → 这是现有 `handle/` 行为，不重入 ComManager，也不让 borrowed dispatch 逃逸。本 change 只修正 EventHandler 注释为真实硬约束并登记债务；非阻塞投递需要独立评估队列容量、丢弃策略和 worker 退出顺序。

**[契约修正无法被机器验证]** → A/B/F/H/I 五项是注释改动，任何自动化门禁都无法证明"契约写对了"。缓解手段只有代码审查，以及把契约与已核实的官方文档行号（`sap_gui_scripting_api8.00PL08.txt` 行 2035-2070）绑定，让后续读者可自行复核。

## Migration Plan

无数据迁移、无配置变更、无 wire 协议变更。

部署即替换二进制。回滚策略为 git revert —— 本次全部改动集中在 4 个文件，且不改变任何持久化状态或进程间协议，回滚无残留。

## Open Questions

- ScriptingEngine 的 outgoing 连接点实际有几个？由 D4 的枚举日志在真机上回答。该答案不影响本次的实现方式与任务拆分，只决定下个 change 采用哪种选择策略。
