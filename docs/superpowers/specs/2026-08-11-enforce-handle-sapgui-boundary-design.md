---
comet_change: enforce-handle-sapgui-boundary
role: technical-design
canonical_spec: openspec
revision: 2
archived-with: 2026-08-12-enforce-handle-sapgui-boundary
status: final
---

# enforce-handle-sapgui-boundary 技术设计

本修订废止“handle 零 utils import、基础设施经 sapgui 门面再导出”的旧方案。`sapgui/*` 只封装 SAP GUI Scripting API 8.00 PL08；handle 可直接依赖 utils 高层基础设施，但所有组件成员语义必须进入 sapgui。

## 1. 分层模型

```text
MCP coordinator
  -> 参数校验 / session_id / busy 预检 / pipe worker 调度
  -> 不初始化或调用 SAP GUI COM

pipe worker (package handle)
  -> sapgui: 组件、集合、方法、属性、事件语义
  -> utils: STA context、probe、环境、locator、VARIANT、borrowed dispatch

sapgui
  -> utils COM helpers
  -> 不导出运行时、环境或 probe 门面
```

核心判断问题：该调用是在表达“某个 SAP GUI 对象的文档成员”，还是在表达“worker 如何执行、定位、探测或管理 COM 载体”？前者属于 sapgui，后者属于 utils。

## 2. handle 边界

### 2.1 允许的高层能力

- `utils.ComExecutionContext`、policy 与 scoped context 创建。
- Busy/Identity session probe 及 phase error。
- SAP GUI 进程、可执行路径、Landscape 和连接串校验。
- `VariantValueToString` 等对非组件返回值的转换。
- 集中的 locator 组装、事件参数解码和 task timeout 读取。

### 2.2 禁止的低层能力

- `utils.Get*Property`、`Put*Property`、`Call*Method`。
- `utils.GetComManager()`。
- `comp.Ref()` 后继续调用低层 COM helper。
- handle import `go-ole`/`oleutil` 或出现 `*ole.IDispatch`。

保留 utils import 不是兼容例外，而是基础设施所有权的直接表达；不再通过别名或一行转发隐藏真实依赖。

## 3. 控件调用设计

### 3.1 通用可视组件

SetFocus、Text、Tooltip 使用现有 GuiVComponent 文档成员。worker 可以把已找到的 GuiComponent 包装为现有 GuiVComponent 视图，但不得新增任意属性名入口。

### 3.2 CaretPosition

API 文档只在 GuiTextField（含 GuiCTextField、GuiPasswordField）和 GuiLabel 上定义 CaretPosition。worker 使用未导出的窄接口：

```go
type caretPositionSetter interface {
    SetCaretPosition(int) error
}

specific := comp.ToSpecificType()
setter, ok := specific.(caretPositionSetter)
if !ok {
    return fmt.Errorf("set caret position for %s: component type %s does not support CaretPosition", elementID, comp.Type())
}
```

这保留统一 worker 动作，同时由 Go 类型系统限制文档支持范围。禁止向 GuiVComponent 添加 SetCaretPosition，也不保留 raw PutProperty fallback。

### 3.3 Window/Grid/Debugger

- ActiveWindow 先转成文档化 frame/main window，再读 Text。
- grid 的 Text/Tooltip 读现有 VComponent 方法。
- GuiCollection 或 column order 返回 interface 时直接使用 utils Variant 转换；不把转换函数放进 sapgui。
- debugger component snapshot 的 Text/Tooltip 同样通过 VComponent/具体类型，保留原 best-effort 语义并记录读取 error。

## 4. 集合设计

### 4.1 签名

```go
func (c *GuiComponentCollection) Count() (int32, error)
func (c *GuiComponentCollection) Length() (int32, error)
```

实现调用 utils.GetInt32Property，并为属性名、类型转换、负数值提供明确上下文。

### 4.2 索引行为

ElementAt/Item 必须先成功读取 Count：

- Count error 原样包裹并返回。
- index < 0 返回错误。
- index >= count 返回明确范围错误，包括空集合 index 0。
- 只有验证成功后才调用文档中的 ElementAt/Item。

### 4.3 调用方

通过编译器定位所有受影响的 GuiComponentCollection 静态调用方。可返回 error 的函数直接传播；现有 best-effort 诊断路径使用命名 error 分支和既有降级，不允许 `_`。

pipe worker 的 connection/session 枚举改用文档化集合后，StrictCollectionCount/ElementAt 不再有存在理由，直接删除。

## 5. 非组件运行时设计

### 5.1 Timeout

`utils.COMTaskTimeout()` 是状态所有者包的窄读取 API：

```go
func COMTaskTimeout() time.Duration {
    return GetComManager().TaskTimeout()
}
```

handle 只需要 duration，不再取得 manager。原 manager 方法和内部超时算法保持不变。

### 5.2 Session locator

`login_session.go` 和 `pipe_worker_windows.go` 的 app-relative session 重建集中到一个 handle 私有 helper。helper 输入 execution context 与 canonical ref，输出现有 GuiSession wrapper；内部是唯一允许的 `NewComLocatorByIDWithContext("/app/"+ref, execution)` 调用点。

不向 sapgui 添加 app-relative session 工厂，因为它不是 SAP GUI Scripting API 成员。helper 不缓存 locator，不改变 wrapper 的 Release 责任。

### 5.3 Event Session Id

Windows-only utils helper 在事件 callback 栈内同步执行：

```go
func SessionIDFromEventArgs(args []interface{}) string
```

它只接受 args[0] 中的 borrowed dispatch，调用 rawPropertyString 读取 Id，然后返回字符串。dispatch 由 COM callback 所有，helper 不 Release；rawPropertyString 清理自己的 VARIANT。禁止调度 STA task、FindById、父链遍历或写属性。

handle 用该 helper 替换手写 oleutil 分支；读取失败沿用现有空字符串行为，使事件注册表忽略无法识别的 session，而不改变 push notification 协议。

## 6. 健壮性与冗余

- 错误传播：Count/Length 不再把 COM 故障折叠为零。
- 类型约束：CaretPosition 不再发送给不支持的组件。
- 所有权：事件 borrowed dispatch 不被错误 Release。
- STA 安全：事件 Id 读取不进入 manager 队列。
- 单一实现：删除 StrictCollection workaround，不新增 sapgui 门面。
- 单一 locator 拼装：两处重复收敛到一个 handle helper。
- API 透明：handle 内部签名直接使用真实 utils 类型，不保留兼容 alias。

## 7. 功能一致性

不得改变：

- MCP tool 注册名与参数 schema。
- coordinator 的 session preflight 与 worker 调度。
- pipe worker 请求/响应 JSON 字段。
- login/session 选择、Busy probe、grid/debugger 与事件通知的成功结果。
- 现有外层错误上下文。

允许改变：

- handle 私有函数签名和辅助函数位置。
- 低层错误的具体原因文本。
- 原本被吞掉的 Count/Length error 改为显式失败。

## 8. 验收

每个实现层依次运行：

```powershell
go fmt ./...
git diff --check
go build ./...
go vet ./...
```

最终扫描：

```powershell
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle
rg -n 'NewComLocatorByIDWithContext' handle
rg -n 'StrictCollectionCount|StrictCollectionElementAt' handle utils
```

预期依次为：零命中、零命中、仅私有 locator helper 一处、零命中。

项目规则禁止新增或运行测试。验收记录必须声明未执行 SAP 真机长会话、Busy/debugger handoff 和事件压力验证，不能把静态成功写成运行时充分证明。

## 9. 实施门

本设计经用户书面审查批准前：

- 不生成新的实施计划。
- 不修改 handle、sapgui 或 utils 源码。
- 不执行 build 阶段 tasks。

批准后重新使用 writing-plans 生成计划；旧门面版计划已失效并删除。
