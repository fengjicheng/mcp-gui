## Context

`sapgui/*` 的职责由 `sap_gui_scripting_api8.00PL08.txt` 定义：封装 SAP GUI 组件、集合、方法、属性和事件；其 COM 操作必须调用 `utils` helper。`utils/*` 同时拥有 STA 执行上下文、session probe、环境检测、locator 和 COM 类型转换等非组件基础设施。

原设计把“禁止 handle 绕过 sapgui 操作组件”误写成“禁止 handle import utils”，继而计划在 `sapgui` 增加大量类型别名和转发函数。修订后的设计按**能力语义**而不是包名划界。

基线仍为：handle 有 11 个文件 import utils、约 44 个 utils 选择子，以及 1 个 go-ole/oleutil 事件读取点。其中多数基础设施调用合法，只有低层 COM 与组件语义绕过需要迁移。

## Goals / Non-Goals

**Goals:**

1. `sapgui` 本 change 新增/修改内容严格对应 SAP GUI Scripting API 8.00 PL08。
2. `handle` 的组件属性和方法调用只通过文档化 `sapgui.Gui*` 类型完成。
3. `handle` 可以直接使用 `utils` 高层基础设施，但不直接执行通用 COM Get/Put/Call，不获取 ComManager，不 import go-ole。
4. 统一集合错误传播，删除 StrictCollection workaround 与重复 locator 拼装。
5. 保持 MCP 功能和对外行为一致。

**Non-Goals:**

- 不清理本 change 未触及的 sapgui 历史便利方法。
- 不新增第三个基础设施包或 handle 门面层。
- 不重写 STA/Busy、session routing 或 debugger FSM。
- 不新增或运行测试，不进行 SAP 真机门禁。

## Decisions

### D1 - 目标依赖与边界

```text
handle coordinator -> worker 调度，不调用 SAP GUI COM

handle worker --+--> sapgui -> utils -> go-ole
               +--> utils  (高层运行时基础设施)
```

| handle 可直接使用 utils | handle 禁止 |
|---|---|
| ComExecutionContext、ComTaskPolicy 与构造函数 | GetPropertyValue、GetStringProperty、GetBoolProperty 等通用属性读取 |
| ProbeSessionBusyByID、ReadIdleSessionIdentityByID 与 phase/result 类型 | PutVoidProperty 等通用属性写入 |
| IsSapGuiRunning、GetSapGuiExe、Landscape、连接串校验 | CallVoidMethod、CallMethodValue、CallLocatorMethod 等通用方法调用 |
| VariantValueToString 等非组件返回值转换 | GetComManager 与内部 STA 单例 |
| 一个集中式 locator 组装 helper 所需的 NewComLocatorByIDWithContext | go-ole、oleutil、*ole.IDispatch |
| SessionIDFromEventArgs、COMTaskTimeout | comp.Ref() 后接任意低层 COM helper |

这不是逐函数兼容白名单。判断标准是：若操作表达 SAP GUI 组件成员语义，则必须进入 sapgui；若表达 worker 运行时、探测、环境或 COM 载体生命周期，则由 utils 所有。

### D2 - sapgui 不新增门面

删除原设计中的以下产物：

- `sapgui/com_execution.go`
- `sapgui/session_probe.go`
- `sapgui/process.go`
- `sapgui/com_runtime.go`
- `sapgui/session_event.go`
- `sapgui.ComExecutionContext`、probe/environment/Variant/timeout 等别名或转发函数

本 change 不把非文档能力伪装成 sapgui API。handle 内部签名继续使用 `*utils.ComExecutionContext` 等真实所有者类型，允许为清晰性直接调整调用链，不保留旧签名兼容层。

### D3 - 控件语义迁移

| 当前路径 | 目标路径 |
|---|---|
| `utils.CallVoidMethod(comp.Ref(), "SetFocus")` | 现有 `GuiVComponent.SetFocus()` |
| `utils.GetStringProperty(comp.Ref(), "Text"/"Tooltip")` | 现有 `GuiVComponent.Text()/Tooltip()` 或具体控件方法 |
| `utils.PutVoidProperty(comp.Ref(), "CaretPosition", n)` | `ToSpecificType()` 后断言窄接口并调用现有具体类型方法 |
| ActiveWindow 裸 Text 读取 | 转成文档化 GuiFrameWindow/GuiMainWindow 后调用 Text() |
| grid/debugger 裸 Text/Tooltip 读取 | 对应 VComponent 或具体组件方法 |

CaretPosition 不属于 GuiVComponent。worker 使用内部接口，不向 sapgui 新增成员：

```go
type caretPositionSetter interface {
    SetCaretPosition(int) error
}

setter, ok := comp.ToSpecificType().(caretPositionSetter)
```

现有 GuiTextField、GuiCTextField、GuiPasswordField、GuiLabel 满足该接口。类型不支持时返回带 element id 与实际 type 的明确错误，并保留外层“set caret position”上下文。

`VariantValueToString` 用于 GuiCollection/Grid 返回的 interface 值时继续直接调用 utils；不为它增加 sapgui 门面。

### D4 - 严格集合语义与冗余删除

`GuiComponentCollection` 改为：

```go
func (c *GuiComponentCollection) Count() (int32, error)
func (c *GuiComponentCollection) Length() (int32, error)
```

- COM 读取或数值转换失败返回 error，不回退为 0。
- 负数 Count/Length 返回错误。
- ElementAt/Item 先读取 Count；读取失败向上传播，空集合索引 0 明确越界。
- 全量修改 handle、sapgui、examples 调用方；禁止 `_` 丢弃 error。
- 不修改 GuiCollection、GuiTableColumn、GuiTableRow 等其他现有集合 API，除非编译器证明其静态类型受此次签名变化影响。
- pipe worker 改用 Connections/Sessions/Count/ElementAt 后，删除 utils.StrictCollectionCount 和 StrictCollectionElementAt，避免两套严格集合实现。

### D5 - 运行时 helper 留在所有者包

**Task timeout：** 在 utils 增加 `COMTaskTimeout() time.Duration`，内部读取进程级 manager 的 task timeout。handle 不再取得 `*ComManager`；ComManager 的执行算法不变。

**Session locator：** 不向 sapgui 增加 `NewGuiSessionByAppRelativeID` 等非文档工厂。handle 新增一个私有 helper，集中完成：

```text
canonical ref -> "/app/" + ref -> utils locator -> existing NewGuiSessionFromRef
```

两处调用复用该 helper；locator 所有权和现有 Release 规则不变。

### D6 - 事件 sink 与 borrowed dispatch

新增 Windows-only `utils.SessionIDFromEventArgs(args []interface{}) string`：

- 同步断言回调提供的 borrowed `*ole.IDispatch`。
- 调用 utils 内部 `rawPropertyString(dispatch, "Id")`。
- 清理由属性读取产生的 VARIANT，但不 Release borrowed dispatch。
- 不调用 GetComManager、FindById、写属性或任何会排队 STA task 的路径。

handle 回调直接调用 utils helper，并删除 go-ole/oleutil import。sapgui 不增加事件参数门面。

### D7 - 错误与功能一致性

- MCP 工具名称、输入参数、响应结构和成功结果不变。
- handle 内部签名可以直接改变，不添加旧签名转发或 fallback。
- 原有外层错误上下文保留；底层 Count、类型不支持、事件读取错误可以更具体。
- 可返回 error 的路径必须传播 Count error。
- 仅在现有 best-effort 诊断路径无法改变签名时记录具体错误并沿用原降级行为，禁止匿名丢弃。

### D8 - 迁移顺序

1. 刷新基线，运行改动前 build。
2. 迁移控件语义，清除 handle 的通用 COM Get/Put/Call。
3. 收紧 GuiComponentCollection 并全仓传播 error。
4. 迁移 connection/session 枚举，删除 StrictCollection helper。
5. 集中 handle session locator 组装。
6. 增加 utils timeout/event helper，移除 GetComManager 和 go-ole。
7. 静态扫描、fmt、diff check、build、vet，记录验收证据。

每层构建通过后单独提交；不为中间状态保留兼容代码。

## Risks / Trade-offs

| 风险 | 缓解 |
|---|---|
| “允许 handle import utils”再次演变成低层 COM 绕过 | 验收扫描针对禁止的 helper 和 Ref+helper，而不是扫描包名 |
| Count/Length 签名影响面广 | 编译器驱动全量跟随；禁止丢弃 error |
| CaretPosition 类型收紧暴露旧调用错误 | 仅接受文档支持类型，错误包含 element id/type |
| 事件 helper 误 Release borrowed dispatch 或重入 STA | helper 同步、只读 Id、只清 VARIANT；代码审查聚焦所有权 |
| 新增一行 timeout API 看似包装 | 它位于状态所有者 utils，收窄 ComManager 暴露，不是跨包门面 |
| 静态构建不能证明 SAP 运行时稳定 | 验收报告明确真机压力验证债务，不夸大结论 |

## Verification

```powershell
# handle 不得直接持有 ole 类型
rg -n 'github\.com/go-ole/go-ole|oleutil|\*ole\.IDispatch' handle

# handle 不得调用低层 COM 或取得 manager
rg -n 'utils\.(GetComManager|Get[A-Za-z0-9_]*Property|Put[A-Za-z0-9_]*Property|Call[A-Za-z0-9_]*)' handle

# locator 组装只允许集中在一个私有 helper
rg -n 'NewComLocatorByIDWithContext' handle

# workaround 已删除
rg -n 'StrictCollectionCount|StrictCollectionElementAt' handle utils

go fmt ./...
git diff --check
go build ./...
go vet ./...
```

第一、第二、第四个扫描期望零命中；locator 扫描期望只命中私有 helper。项目规则禁止新增或运行测试。

## Open Questions

无。用户已确认：handle 可直接使用 utils 高层基础设施；sapgui 不接受任何非文档门面；先审查本设计，再生成新实施计划和修改源码。
