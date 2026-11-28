# 验证报告：fix-event-sink-com-safety

- **验证日期**：2026-08-17
- **验证模式**：full（19 项任务 / 15 个变更文件）
- **验证分支**：`main`
- **验证 HEAD**：`3f83d03a6901592f0b6b3a495d4bf4f807d07f92`（验证开始时）
- **改动基线**：`3c9cd8cb0379d06e0d96afd107520ab0678ad9fb`
- **规格策略**：`skip_specs: true`（纯 COM 正确性与契约修复，无对外能力变更）

## 摘要

| 维度 | 结果 |
|---|---|
| Completeness | 19/19 tasks；delta spec 0，按 D6 跳过 requirement/scenario 覆盖 |
| Correctness | proposal 的 E/C/D/G 与 A/B/F/H/I 全部有实现或契约证据；未发现 CRITICAL/IMPORTANT 问题 |
| Coherence | OpenSpec D1–D6 与技术设计、当前源码一致；源码改动仅落在计划内 4 个 Go 文件 |

**结论：静态验证与设计一致性检查通过，可以进入归档确认。** 归档前新增真机日志确认新版 Advise、CreateSession 与全量 IID 枚举正常；DestroySession 本轮未触发，继续作为明确的待验债务。

## 一、Completeness

### 任务完成度

`docs/openspec/changes/fix-event-sink-com-safety/tasks.md` 中 19 个复选项均为 `[x]`：

- IID 协商、全量连接点枚举与 `DISPPARAMS` 尺寸断言已落地。
- registration 事务、精确 STA state 捕获、worker 退出隔离与旧 channel 任务拒绝已落地。
- EventHandler、refcount、dispid 与 cookie 的契约注释已逐项核对。
- 静态门禁、运行时基线与最终代码审查证据已记录。

### Spec 覆盖

本 change 在 `.openspec.yaml` 中声明 `skip_specs: true`，proposal 明确不新增或修改对外 capability。没有 delta spec，因此 requirement implementation mapping 和 scenario coverage 不适用；该跳过方式与设计决策 D6 一致。

## 二、Correctness

### D1 / 缺陷 E：registration 与事务式替换

- `utils/commanager.go:86` 用 `staEventSinkRegistration` 聚合 sink、connection point 与 cookie。
- `utils/commanager.go:94` 的 `disconnect` 仅在 `Unadvise` 成功后 Release 并清空；失败时完整保留三项所有权。
- `utils/com_event_sink_windows.go:14` 的 `ReplaceSTAEventSink` 在同一个捕获 state 中先断开旧 registration，再执行新 Advise，最后发布新 registration。
- `utils/commanager.go:363` 同时捕获 task channel 与精确 `*comSTAState`；阻塞 COM 返回后不重新读取 `m.sta`。
- `utils/commanager.go:260` 在 worker 真正执行旧 channel 上等待的任务前复核 closed stop，防止 detached worker 接收后续任务。
- `utils/commanager.go:302` 在 worker 退出且 `Unadvise` 失败时，只在原 STA Release 本地 connection point，并把 sink Go 根放入进程期 quarantine。

三条关键失败路径均保持所有权闭合：旧 `Unadvise` 失败不发布新 sink；新 Advise 失败时 state 中无半成品 registration；超时 orphan 始终写回原 state 并由原 worker teardown 清理。

### D2 / 缺陷 A、B：borrowed 参数与 handler 契约

- `sapgui/GuiApplication_events.go:9` 逐项声明四个 Application 事件的参数形状，并绑定 SAP GUI Scripting API 8.00 PL08 行 2035–2070。
- `sapgui/GuiEventSink.go:158` 明确 `VARIANT.ToIDispatch()` 不执行 `AddRef`，返回指针只在同步 handler 生命周期内有效。
- 契约只保留两条可证明的硬约束：handler 不得重入 ComManager；borrowed dispatch 和原始 args 不得逃逸。

现有 `handle/` 同步 pipe 写入可能阻塞 STA，但不违反上述两条硬约束，且按范围约束未在本 change 中修改。

### D3 / 缺陷 C：outgoing IID 协商

- `sapgui/GuiEventSink.go:23` 保存 Advise 对应的 outgoing IID。
- `sapgui/GuiEventSink.go:63` 的 `QueryInterface` 除 `IUnknown` / `IDispatch` 外接受该 outgoing IID。
- `sapgui/GuiEventSink.go:196` 在首次把 sink 发布给 COM 的 `Advise` 之前写入 IID，发布后不再修改。

该实现把原先依赖 SAP 走 `IDispatch` 的偶然行为改为符合连接点协商契约的行为，且没有硬编码 Application 或未来 Session 的 IID。

### D4：连接点枚举错误语义

- `sapgui/GuiEventSink.go:227` 最多枚举 16 个连接点，记录每个候选；多候选和枚举上限均有独立 warn。
- `sapgui/GuiEventSink.go:298` 区分 `S_FALSE` 正常结束、`S_OK` 但零 fetched、nil connection point 与真实失败 HRESULT，并在错误路径 Release 已返回的 cp。
- 已有候选后遇到真实枚举错误时记录 warn 并仍选第一个候选，保持 D4 明确规定的当前选择策略。

“仍选择第一个候选”是已记录的阶段性限制，不是实现偏离；实际候选数量由新版真机日志为下一个 session 事件 change 提供输入。

### D5 / 缺陷 F、G、H、I：布局与契约显式化

- `sapgui/GuiEventSink.go:81` 明确 refcount 只用于 COM 返回值，不参与 Go 对象生命周期决策。
- `sapgui/GuiEventSink.go:125` 明确 2002–2005 来自真机实测而非官方事件 dispid 文档。
- `sapgui/GuiEventSink.go:144` 的本地 `dispParamsView` 保持预期字段顺序，并以编译期尺寸断言监测 go-ole 布局变化；注释明确尺寸相等不能证明字段顺序一致。
- `sapgui/GuiApplication_events.go:46` 明确真实 cookie 来自 registration，公开形参当前仅为兼容现有 API 形状而被丢弃。
- `contract-checklist.md` 中 A、B、F、H、I、INV-5 六项人工核对均为 `[x]`。

## 三、Coherence

| 设计决策 | 当前实现 | 结果 |
|---|---|---|
| D1：registration + state-bound transaction | `staEventSinkRegistration`、`runInSTAStateContext`、`ReplaceSTAEventSink`、quarantine | 一致 |
| D2：不在提取层 AddRef，只收紧 borrowed 契约 | `extractDispatchArgs` 与 `EventHandler` 注释 | 一致 |
| D3：sink 记录运行时 outgoing IID | `eventIID` 在 Advise 前写入，QI 接受 | 一致 |
| D4：枚举全部、记录候选、暂选首个 | `discoverEventIID` + `rawEnumNext` | 一致 |
| D5：编译期尺寸断言并声明局限 | `dispParamsView` 断言与字段顺序注释 | 一致 |
| D6：跳过 capability specs | `skip_specs: true`，无 delta spec | 一致 |

从计划基线到验证开始 HEAD 共变更 15 个文件。源码改动只涉及：

- `sapgui/GuiEventSink.go`
- `sapgui/GuiApplication_events.go`
- `utils/com_event_sink_windows.go`
- `utils/commanager.go`

其余均为当前 OpenSpec/Comet change 与 Superpowers 计划、设计产物，没有范围外源码修改。

## 四、新鲜门禁证据

2026-08-17 在 `main` 分支重新执行：

| 命令 | 退出码 | 结果 |
|---|---:|---|
| `go fmt ./...` | 0 | 未产生工作区改动 |
| `go build ./...` | 0 | 通过 |
| `go vet ./...` | 0 | 通过 |
| `git diff --check` | 0 | 通过 |

按项目规则未新增、未运行测试。`go build ./...` 已通过 `comet state record-check ... verify` 单独记录为 verify evidence。

## 五、代码审查

最终审查闭环已覆盖 ownership、超时竞态、HRESULT 语义和 callback 契约。最终 reviewer 结果：

| 级别 | 未解决数量 |
|---|---:|
| Critical | 0 |
| Important | 0 |
| Minor | 0 |

Verdict：`Ready`。

## 六、问题与待验边界

### CRITICAL

无。

### WARNING

无实现或设计偏离。

### SUGGESTION

无。

### SAP 真机验证

- [x] watcher 使用新版二进制成功 `Advise`：IID
  `{53404125-E1FF-45CD-B335-3001C7628E72}`，cookie `2`。
- [x] 新版收到 `CreateSession(/app/con[2]/ses[1])` 并成功推送 `session_created`。
- [ ] `DestroySession` 本轮未触发，继续保留为待验项。
- [x] 新版完整枚举出 2 个 outgoing IID 候选；唯一 WARN 是 D4 预期的多候选提示，
  没有 ERROR、panic/fatal 或 quarantine。

MCP 审计 request/response 为 108/108，52 次 `tools/call` 中 8 个外置结果均存在且 JSON 可解析。结构化业务失败均使用既定安全错误码返回，没有 transport 损坏或 event sink 生命周期错误。

实际候选数量 `N=2` 已确定：下一个 session 级事件 change 应采用“调用方指定期望 IID，并校验候选集合”的策略。registration 失败隔离路径目前无法稳定真机制造；本报告只确认其静态所有权闭合，不声称已运行触发。

## 最终评估

19/19 tasks 完成；实现符合 proposal、OpenSpec D1–D6 和技术设计；静态门禁与最终代码审查均无阻塞项。delta spec/scenario 检查按 D6 不适用。

**验证结果：PASS，可进入 archive。** 新版 Advise、CreateSession 与 IID 全量枚举已有真机证据；DestroySession 保留为显式待验债务。
