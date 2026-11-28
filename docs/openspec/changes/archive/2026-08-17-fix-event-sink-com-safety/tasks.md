## 1. sapgui 侧正确性修复

- [x] 1.1 为 `GuiEventSink` 增加 outgoing IID 字段，`AdviseOn` 在调用 `Advise` 之前把 `discoverEventIID` 返回的 IID 写入该字段（design D3 前半）
- [x] 1.2 `guiSinkQueryInterface` 在 `IID_IUnknown` / `IID_IDispatch` 之外增加接受 sink 记录的 outgoing IID；字段为空时行为与现状一致（design D3 后半）
- [x] 1.3 `discoverEventIID` 改为枚举全部连接点、逐个记录候选 IID 到日志，多于一个候选时额外记 warn，返回值仍为第一个候选（design D4）
- [x] 1.4 为 `dispParamsView` 添加编译期尺寸断言校验与 `ole.DISPPARAMS` 一致，并在断言旁注明预期字段顺序与"尺寸相等不证明顺序相同"的局限（design D5）

## 2. utils 侧正确性修复

- [x] 2.1 完成初版 `SetSTAEventSink` 覆盖前清理；该方案经代码审查发现失败路径仍可能丢失 Go 根，最终由 5.1-5.3 的 registration 事务替代
- [x] 2.2 完成初版平行字段所有权注释；最终字段模型由 5.1 的单 registration 替代，仍保持“多 sink 不在本次范围”

## 3. 契约修正

- [x] 3.1 重写 `EventHandler` 契约注释：逐个列出 4 个事件的 args 形状（CreateSession/DestroySession 为 `args[0]=*ole.IDispatch`；Error 为 ErrorId + Desc1..4 共 5 个标量、无 Session；IgnoreSession 为单个窗口句柄、无 Session），并绑定官方文档行号 `sap_gui_scripting_api8.00PL08.txt:2035-2070`
- [x] 3.2 在同一契约中明确 `*ole.IDispatch` 的生命周期边界：不经 `AddRef`，仅在 handler 同步执行期内有效，不得跨出 handler；需保留必须自行 `AddRef` 或先读出标量。删除现有"入队到非阻塞 channel"这一笼统措辞可能造成的误导（design D2）
- [x] 3.3 为 `guiSinkAddRef` / `guiSinkRelease` 增加注释，说明引用计数仅为满足 COM 返回值契约、不参与生命周期管理，实际生命周期由 `utils.comSTAState.eventSink` 的 Go 引用持有
- [x] 3.4 在 `guiSinkInvoke` 的 dispid 分派处增加注释，说明 2002–2005 的取值来源是实测而非官方文档，并指出 `GuiEventType`（文档 §1.4.3）全文零引用、`GuiMagicDispIDs`（§1.4.5）不含事件条目
- [x] 3.5 修正 `UnadviseEvents` 不再声称 sink 内部缓存 cookie，并说明 `cookie` 参数当前被丢弃；5.3 将真实来源从平行字段收束为 registration cookie

## 4. 门禁与债务登记

- [x] 4.1 `go build ./...`、`go fmt ./...`、`go vet ./...` 全部通过，且 `git diff` 确认改动仅落在 `sapgui/GuiEventSink.go`、`sapgui/GuiApplication_events.go`、`utils/com_event_sink_windows.go`、`utils/commanager.go` 四个文件
- [x] 4.2 在 change 目录下创建真机待验清单，登记三项：watcher 启动后 advise 仍成功、CreateSession/DestroySession 事件仍能触发、`discoverEventIID` 枚举日志显示的 ScriptingEngine 连接点实际数量

## 5. 代码审查修复

- [x] 5.1 用 `staEventSinkRegistration` 聚合 sink、连接点和 cookie；`disconnect` 仅在 `Unadvise` 成功后 Release/清空，失败时完整保留 registration
- [x] 5.2 增加绑定到入队时精确 `comSTAState` 的 STA task 路径；事件替换事务不得在阻塞 COM 调用后重新读取 `m.sta`
- [x] 5.3 用事务式事件注册接口替换 `SetSTAEventSink`：先断开旧 registration，再执行新 Advise 回调，最后写入同一个 state；worker 退出清理失败时隔离 sink Go 根到进程生命周期
- [x] 5.4 修正 `EventHandler` 注释为真实硬约束（禁止 ComManager 重入、borrowed dispatch/args 不得逃逸），并把现有 handler 同步写 pipe 的阻塞风险登记为范围外债务
- [x] 5.5 让 `rawEnumNext` 区分 `S_FALSE` 正常结束和真实失败 HRESULT；真实错误记 warn，保持已有候选时仍选第一个的策略
- [x] 5.6 重新运行 `go fmt ./...`、`go build ./...`、`go vet ./...` 和最终代码审查，更新契约/运行验证证据后再进入 build guard
