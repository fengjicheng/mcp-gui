# Event Sink 运行时验证记录

## 当前日志范围

- MCP 审计时间：2026-08-17 09:36:42 至 09:46:32（Asia/Shanghai）
- MCP transport：`stdio`
- 客户端：Cherry Studio 2.0.2
- 证据文件：`logs/mcp-audit.log`、`logs/sapguimcp.log`、`logs/workers/worker-session-event-watcher-8496.log`、`logs/audit-results/*.json`

## MCP 调用与返回完整性

| 项目 | 结果 |
|---|---:|
| MCP request | 122 |
| MCP response | 122 |
| `tools/call` | 60 |
| 缺失 response | 0 |
| 重复 request_id | 0 |
| 重复 trace_id | 0 |
| 外置结果文件 | 14 |
| 外置文件缺失或 JSON 解析失败 | 0 |

结论：MCP transport、trace 配对与大型结果外置机制工作正常，没有发现请求丢失、响应丢失或损坏的 JSON 文件。

`JSONResponse` 对结构化业务失败返回 `success=false` 且 MCP `isError=false`；参数校验错误经 `ErrorResponse` 返回 `isError=true`。这与当前代码契约一致，调用方必须读取 `structuredContent.success`，不能只依据 MCP `isError` 判断业务成功。

## Event Sink 基线

| 时间 | 证据 |
|---|---|
| 09:39:25.981 | `GuiEventSink discovered outgoing IID`，IID `{53404125-E1FF-45CD-B335-3001C7628E72}` |
| 09:39:25.982 | `GuiEventSink advised`，cookie `1` |
| 09:40:57.230 | `ApplicationCreateSession`，session `/app/con[1]/ses[1]` |
| 09:47:46.316 | `ApplicationDestroySession`，session `/app/con[1]/ses[1]` |
| 09:49:46.368 | `ApplicationDestroySession`，session `/app/con[1]/ses[0]` |

基线说明：当前 `discoverEventIID` 在发现第一个 IID 后立即返回，因此上述日志只能证明 Advise 和 Application 事件触发正常，不能证明 ScriptingEngine 只暴露一个连接点。

## 范围外观察

以下观察来自同一批日志，但不属于本 change 规定的四个 Go 文件；本次只登记，不修改 `handle/`：

1. `abap_debugger continue` 在 25 秒后返回 `dispatched_unknown`，实际 `Press` 约 5 分钟后完成，并由 `session_destroyed` 终结 pending transition。返回的“操作结果未知、不要重试旧请求”语义合理。
2. pending connection transition 期间，两次 `grid_view toolbar press ZBACK` 各等待约 60 秒后以 `connection_transition_cancelled` 失败。第一次失败后调用方只执行了 `wait_for_processing` 就重试，没有按 recovery hint 检查全 session 状态。
3. 同期 `wait_for_processing` 返回目标 session `Busy=false`、`routing_state=normal`，但 connection transition lease 仍阻止新的 activity-changing dispatch。该工具只观察目标 session COM processing，没有暴露 connection 级 pending transition，结果对调用方具有误导性。
4. scanner 对阻塞拓扑出现 17 次 `ElementAt` 20 秒超时，coordinator 记录 16 次 `partial topology` 并保留 registry；保护策略正确，但错误日志量和反复分离 STA worker 值得独立评估。
5. `grid_view list_buttons` 返回的 `ZBACK` 为 `text="???"`，tooltip 含 7 个 U+FFFD replacement character；其他 13 个外置结果没有同类字符。需要单独复现 SAP GUI 文本编码链路。
6. 一次请求传入缺少右方括号的 `session_id="con[1]/ses[0"`，`canonicalSessionIDInput` 按 partial pattern 归一化为 `con[1]/ses[0]` 后执行成功。这是当前宽松输入规则，不是 transport 损坏。
7. 当前 `handle` 事件回调会同步写入并 flush pipe，可能阻塞 ComManager STA。本 change 保持 `handle/` 不变；后续需要单独设计异步队列、满队列策略和 worker 退出排空语义。

## 实现后真机验证

归档前使用新版二进制完成了一轮 MCP 调用，证据来自
`logs/workers/worker-session-event-watcher-28380.log` 与 `logs/mcp-audit.log`：

- [x] watcher 启动后 `Advise` 成功：17:36:35 记录 outgoing IID
  `{53404125-E1FF-45CD-B335-3001C7628E72}` 与 cookie `2`。
- [x] `CreateSession` 事件触发并更新 registry：17:37:33 收到
  `/app/con[2]/ses[1]`，随后成功推送 `session_created`。
- [ ] `DestroySession` 本轮未触发，保留为待验项；日志中没有失败或异常回调证据。
- [x] 新版 `discoverEventIID` 枚举出 2 个候选：
  `{53404125-E1FF-45CD-B335-3001C7628E72}` 与
  `{9BFBBC02-EFF1-101A-84ED-00AA00341D07}`。多候选 warn 符合 D4 设计，
  当前仍选择第一个候选且 Advise 成功。

候选数量 `N=2` 是下一个 session 级事件 change 的确定输入：应由调用方传入期望 IID，
并校验该 IID 存在于枚举候选集合中，不应收紧为“必须只有一个候选”。

该 watcher 共记录 0 个 ERROR、1 个 WARN（仅多候选提示）、0 个 panic/fatal、
0 个 quarantine。MCP 审计中 request/response 为 108/108，缺失与重复均为 0；
52 次 `tools/call` 中 8 个外置结果文件均存在且 JSON 可解析。9 次结构化业务失败均为
`variable_not_visible`、`unsupported_layout` 或 `dispatched_unknown` 等既定安全返回，
没有 transport 损坏或 event sink 生命周期错误。

## 静态与契约验证

2026-08-17 在 `main` 分支执行：

| 命令 | 退出码 |
|---|---:|
| `go fmt ./...` | 0 |
| `go build ./...` | 0 |
| `go vet ./...` | 0 |
| `git diff --check` | 0 |

上述四项在最终审查修复提交 `1a9dc89` 后重新执行并通过。按项目规则未新增、未运行测试。

以计划 `base-ref` `3c9cd8cb0379d06e0d96afd107520ab0678ad9fb` 核对差异，
源码只修改了计划内的四个文件：

- `sapgui/GuiEventSink.go`
- `sapgui/GuiApplication_events.go`
- `utils/com_event_sink_windows.go`
- `utils/commanager.go`

其余差异是当前 change 目录产物，以及 Comet 在 `base-ref` 后创建并要求提交的
`docs/superpowers/plans/2026-08-17-event-sink-com-safety.md`，没有范围外源码修改。

契约 A/B/F/H/I 与 no-reenter 不变量 INV-5 已逐项对照实现；结果记录在
`contract-checklist.md`，六项均通过。

## Standard 代码审查闭环

独立 reviewer 对 `3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..1cca2e3` 检查后给出以下发现：

| 级别 | 发现 | 处理决定 |
|---|---|---|
| Critical | `AdviseOn` 超时解绑后，`SetSTAEventSink` 重新读取 `m.sta`，可能让已发布 sink 失去 Go 根或误写另一个 STA state | 纳入当前 change：registration + state-bound transaction |
| Important | 旧 `Unadvise` 失败后仍释放连接点并清空旧 sink，可能 use-after-free | 纳入当前 change：失败时完整保留 registration；worker 退出失败时隔离 sink 根 |
| Important | `EventHandler` 的“仅允许非阻塞入队”与现有同步 pipe 写入不一致 | 修正注释为 no-reenter 与 borrowed 参数生命周期硬约束；同步 pipe 阻塞是既有 `handle/` 行为，本 change 不修改 `handle/`，登记为后续债务 |
| Minor | `rawEnumNext` 未区分 `S_FALSE` 正常结束与真实 COM 错误 | 纳入当前 change：区分结束/错误，真实错误记 warn |

同步 pipe 写入未在本 change 修复的理由：非阻塞化需要新增队列容量、满队列丢弃策略和 worker 退出排空语义，会扩大到明确排除的 `handle/` 调用链；该风险不重入 ComManager，也不让 borrowed COM 参数逃逸，不阻塞本次内存安全修复。

最终 reviewer 对 `3c9cd8cb0379d06e0d96afd107520ab0678ad9fb..fd3fa89` 复核时发现：当旧任务超时关闭 stop，而另一个发送者已等待在旧 unbuffered tasks channel 上时，worker 的 select 可能先接收第二个任务并在退休 state 上执行；另有一条“新 Advise 成功前提前记录 replaced”的日志时序问题。

提交 `1a9dc89` 在 worker 两条接收分支中都增加了执行前 stop 复核，拒绝旧 channel 上的等待任务并通过 worker teardown 的 done 通知调用方；同时把日志改为只陈述旧 sink 已断开。reviewer 对 `fd3fa89..1a9dc89` 再审后确认 Critical/Important/Minor 均无剩余，verdict 为 `Ready`。
