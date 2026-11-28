# Brainstorm Summary

- Change: fix-event-sink-com-safety
- Date: 2026-08-17
- 状态: 已定稿（用户于本轮确认设计方案）

## 确认的技术方案

### 契约落位：分散到各自约束的代码点（方案乙）

五条契约（A/B/F/H/I）不集中在 `EventHandler` 一处，而是贴着它们约束的代码：

- IDispatch 生命周期约束 → `extractDispatchArgs`
- refcount 语义 → `guiSinkAddRef` / `guiSinkRelease`
- dispid 来源（实测非文档）→ `guiSinkInvoke` 的分派处
- `EventHandler` 保留四个事件的 args 形状表（下游唯一必读入口）
- `UnadviseEvents` 注释修正（cookie 实际来自 `comSTAState`，参数被丢弃）

理由：契约要在**会被违反的地方**可见。改 `extractDispatchArgs` 的人不会去读 `EventHandler`。

### sink 字段模型：三类语义分开注释

```
lpVtbl   不可变                   COM 身份，首字段位置固定
handler  构造时写入，之后只读
ref      可变，依赖 STA marshaling 串行
eventIID write-once-before-publish（新增）
```

`eventIID` 与 `ref` 不得用同一套说辞：前者在 sink 对外可达之前写死，不需要串行假设。

### IID 协商链路

`AdviseOn` 内顺序：QI Container → `discoverEventIID`（枚举全部，上限 16，日志列出候选，返回第一个）→ **写入 `s.eventIID`** → `FindConnectionPoint` → `Advise`。写入点严格早于 `Advise`（第一次把 sink 指针交给 COM 的动作）。

`guiSinkQueryInterface` 在 `IID_IUnknown` / `IID_IDispatch` 之外接受 `*s.eventIID`；`eventIID == nil` 时跳过该分支，回退到与现状完全一致的行为。

### sink 所有权与替换协议

所有权契约（最终版，修正发现 I 写错的描述）：sink 对象由 `utils.comSTAState.eventSink` 持 Go 引用防 GC；连接点与 cookie 由 `eventConnCP` / `eventCookie` 唯一持有；sapgui 侧移交后不持有不 Release；解绑责任唯一在 utils。

`SetSTAEventSink` 替换协议：① 旧 sink 存在则记 warn ② `Unadvise` 旧 cookie，失败仅 warn 不中断 ③ `Release` 旧 cp，失败仅 warn 不中断 ④ **无条件**写入新值。

### 契约核对表

新建 `docs/openspec/changes/fix-event-sink-com-safety/contract-checklist.md`，五行五列：编号 / 契约断言 / 文档依据 / 代码位置 / 核对方式。verify 阶段逐行对照，归档后可被下个 change 复用为前置检查清单。

## 关键取舍与风险

**取舍 1 — D4 保留「取第一个」。** 现有代码从未枚举完，ScriptingEngine 实际连接点数量是未知量。本次只枚举 + 记录，不改选择策略，避免「改成报错后恰好有多个 → 当场破坏功能且无法在无 SAP GUI 环境发现」。缺陷未真正修复，只把未知量转成真机可观测事实。

**取舍 2 — E 的清理失败必须继续覆盖（反直觉）。** `SetSTAEventSink` 在 `AdviseOn` 成功之后被调用，进入时新 sink 已 `Advise`、COM 已持有其裸指针。中途放弃写入会让新 sink 成为已注册但无 Go 引用的孤儿 → GC → use-after-free，比不清理旧的更糟。理由必须写进注释，否则后人会「优化」成 fail-fast。

**风险 1 — 枚举全部引入死循环可能。** 现有代码取第一个就 `return`，天然规避。缓解：枚举上限 16（与现有 `cArgs > 16` 防御风格一致），超限记 warn 停止。引用管理不受影响（现有循环每次都 `cp.Release()`）。

**风险 2 — C 触及 COM 协商路径。** sink 的 QI 新增接受一个 IID 属于放宽而非收紧，理论上不会让原本成功的 QI 失败，但这是本次唯一触及协商的改动，真机必须验证 advise 仍成功。

**风险 3 — E 的清理分支本次真机不可达。** 不存在二次 advise，新增分支走不到，正确性只能靠审查。它是为下个 change 准备的。

**风险 4 — 五条契约无法被自动化门禁证明。** 缓解只有核对表 + 人工审查 + 注释绑定官方文档行号。

## 测试策略

不含单元测试（CLAUDE.md「Verification」：本项目不写测试文件、不以测试为交付门禁）。四类：

1. **静态门禁** — `go build ./...` / `go fmt ./...` / `go vet ./...`；`git diff` 确认只动 4 个文件
2. **编译期断言** — `dispParamsView` 与 `ole.DISPPARAMS` 尺寸一致；注释承认「尺寸相等不证明字段顺序相同」
3. **代码审查** — 契约核对表逐行对照
4. **真机待验（按生命周期分工）**
   - change 目录：完整三项（advise 仍成功 / 事件仍能触发 / 连接点实际数量）
   - 项目 memory：只记第三项，注明是下个 change 的前置输入并链回本 change

## Spec Patch

无。本 change 设置 `skip_specs: true`（无对外可观察行为变化，沿用 `refactor-utils-com-layer`、`enforce-handle-sapgui-boundary` 两个同类 COM 层 change 的先例），不存在 delta spec。
