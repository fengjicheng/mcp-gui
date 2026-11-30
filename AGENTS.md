# AI 代理指南 - SAP GUI MCP 服务器

## 先想后写
动手之前：
- 明确说出你的假设，不确定就问。
- 存在多种理解时，列出所有可能，不要擅自选择。
- 若有更简单的方案，主动提出并推进。
- 搞不清楚时停下来，说明哪里不明白，再问。

## 能简则简
- 不加用户未要求的功能。
- 不为一次性逻辑搭建抽象层。
- 不预加“灵活性”或“可配置性”。
- 不为不可能发生的场景写错误处理。
- 如果写了 200 行但 50 行够用，重写。

自检：高级工程师看后会觉得过度设计吗？会则简化。

##  精准修改
修改已有代码时：
- 只动该动的地方，只清理自己制造的烂摊子。
- 应避免failback代码生成，拒绝小修小补。
- 不要“顺手优化”旁边的代码、注释或格式。

## 强制 Git 流程

- 每次修改代码、文档或配置前，必须先提交当前已有改动，确保工作区没有未提交的历史变更。
- 每次任务结束后，必须提交本次改动并推送到 GitHub。
- 本项目必须保留并新增针对安全边界、并发状态机和工具契约的测试；交付前运行 `make check`（build、vet、test、race）。

## 项目概述
基于 SAP GUI Scripting API 文档 (sap_gui_scripting_api8.00PL08.txt) 实现 SAP GUI 组件封装，提供 MCP 服务器通过 COM 自动化与 SAP GUI 交互。

- **模块**: `sap-gui-mcp`
- **Go 版本**: 1.27.0+
- **核心依赖**: `github.com/mark3labs/mcp-go`, `github.com/go-ole/go-ole`, `golang.org/x/sys`, `gopkg.in/natefinch/lumberjack.v2`, `gopkg.in/yaml.v3`
- **API 准则**: SAP GUI 组件、方法、属性和行为必须完全符合 `sap_gui_scripting_api8.00PL08.txt`；不要为了旧版本、非文档接口或历史实现做兼容代码。

### 铁律
- `sapgui/*` 组件封装必须严格遵从 ：严格遵从文档(`sap_gui_scripting_api8.00PL08.txt`)中的继承、方法、属性、事件和行为，禁止引入非文档接口或臆造 API。
- `sapgui/*` 组件实现中com操作必须经过'utils/'下helpers进行COM属性方法时间调用及类型转化。

## 构建

```bash
# 构建
go build -o sap-gui-mcp.exe
go build ./...
go install

# 完整交付门禁
make check

# 代码检查
go fmt ./...
go vet ./...
go mod tidy
```

## Git 规范

### 提交类型
| 类型 | 说明 |
|------|------|
| `feat` | 新功能 |
| `fix` | 修复 bug |
| `docs` | 文档更新 |
| `refactor` | 重构 |
| `chore` | 构建/工具 |



### 提交检查清单
- [ ] `go build ./...` 编译通过
- [ ] `go fmt ./...` 格式化
- [ ] `go vet ./...` 静态检查通过
- [ ] `go test ./...` 测试通过
- [ ] `CGO_ENABLED=1 go test -race ./...` 无数据竞争
- [ ] 提交信息符合规范

### 会话结束流程
```bash
git status
git add . && git commit -m "描述"
git push
```

## 代码风格

### 包结构
- 目录：`config/`, `handle/`, `sapgui/`, `utils/`

### 导入顺序
1. 标准库 → 2. 内部包 → 3. 外部依赖

```go
import (
    "fmt"
    "sap-gui-mcp/config"
    "github.com/go-ole/go-ole"
)
```

### 命名
- 导出：PascalCase
- 非导出：camelCase
- 接口：`er` 后缀

### 错误处理
- 使用 `fmt.Errorf` + `%w`
- 错误小写，无末尾标点
- COM 错误需特殊处理

### 日志
- 使用 `log/slog`
- 级别：debug, info, warn, error
- 示例：`slog.Error("失败", "error", err)`

## SAP GUI 控件继承结构

```
GuiComponent
├── GuiVComponent (可视化组件)
│   ├── GuiButton, GuiMenu, GuiTab, GuiLabel...
│   └── GuiStatusbar
├── GuiContainer
│   └── GuiVContainer
│       ├── GuiShell → GuiGridView, GuiTree, GuiTable...
│       ├── GuiFrameWindow → GuiMainWindow
│       └── GuiTabStrip
```

### As* 方法命名
- 方法返回对应类型：`AsGuiButton()` → `*GuiButton`

## 注意事项

### COM 自动化
- 使用 `utils.ComManager` 统一管理
- 必须 `Release()` 释放对象
- COM 操作需 `runtime.LockOSThread()`
- 配置文件含敏感凭据，切勿提交

### 代码修改
1. 新增控件：遵循继承结构，添加中英文注释
2. 新增工具：在 `handle/` 目录，遵循现有模式
3. 修改代码：只遵从 `sap_gui_scripting_api8.00PL08.txt`，不要为了旧版本、历史实现或旧调用方保留兼容逻辑
4. 代码重构：修改代码前要思考我这么写合适么？能重构的，就不要使用打补丁方式为了满足眼前。

## 项目结构
```
main.go
config/      # 配置
handle/      # 工具处理、pipe worker、session routing、debugger FSM (64 个 Go 文件)
sapgui/      # SAP GUI 封装 (88 个 Go 文件)
utils/       # 工具函数
```

## 设计模式 (2026-02-26 新增)

### 进程隔离 + STA COM 模式
MCP coordinator 进程只负责参数校验、`session_id` 解析、session 安全预检、pipe worker 调度、响应组装和日志，不直接初始化或调用 SAP GUI COM。

coordinator 在调度目标 `session_id` 前，必须先探测该 session 的 `Busy` 属性；只有确认当前 session 可安全操作时，才真正下发目标调用。

当 `Busy` 不可用，且对应 worker 心跳/健康状态也异常时，应视为进入调试/独占处理路径：不要继续把旧 session 当作可安全操作对象，而应转向全 session 探测与新窗口识别。

`Server` 只保存稳定 session 标识（`currentRef`、`currentRawSessionID`、`currentSystemSessionID`）和 `sessionManager`。`sessionManager` 负责 ABAP Debugger FSM、session busy/exclusive/cooldown 状态，不保存 COM 对象。

worker 子进程只负责实际 SAP GUI COM 调用与结果返回。是否进入调试相关流程，不由所谓“调试模式 worker”决定，而由 session 状态决定：代码执行命中断点后，原 session 会进入独占/阻塞状态，新弹出的 session 才是调试窗口，后续应停止对旧 session 继续做普通 GUI 操作，改为识别并操作新 session。

需要 SAP GUI COM 的逻辑必须走 `callReadWorker`、`callPipeWorker`、`componentPipeFastResult` 或现有 worker helper；不要在 coordinator handler 路径直接调用 `GetSapApplication()`。

### 断点后的 Session 迁移规则
- 当执行动作可能触发断点时，不能只盯住原 session。
- 原 session 如果表现为 `Busy=true`、进入 `unsafe_until_verified` / exclusive，或 `Busy` 已不可安全读取，则应视为旧 session 已不适合作为后续操作目标。
- 应通过全 session 探测识别新 session：旧 session 通常表现为被阻塞/独占，新 session 通常表现为新出现且可操作的调试窗口。
- F8 handoff response 必须直接返回已验证的 `debug_session_id`；状态复核入口是 `check_gui_busy scope=all_sessions` 或 `session_manage action=list`，后续 debugger 动作使用该 `debug_session_id`。
- 所谓调试态，本质是 session 切换与职责迁移，不是给同一个 session 打上“调试模式”标签后继续硬操作。

### 工厂模式
用于组件类型转换，替代大量重复的 `AsGui*()` 调用：

```go
// worker 或已有 COM helper 内使用工厂创建组件类型
component, _ := session.FindById(elementID)
specificType := CreateComponentWithFallback(component, component.Type())

// 或使用 ToSpecificType() 方法（内部使用工厂）
specificType := component.ToSpecificType()
```

### Handler 辅助模式
新增 handler 默认只做参数校验、`session_id` 解析、session 安全预检、pipe worker 调度和响应组装；读操作优先 `callReadWorker`，有副作用操作优先 `componentPipeFastResult` 或现有 pipe worker helper。不要新增 coordinator 直连 COM 的兼容分支：

```go
func (s *Server) SomeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    elementID, err := request.RequireString("element_id")
    if err != nil {
        return ErrorResponse(err.Error()), nil
    }

    return s.callReadWorker(ctx, request, "component-find-by-id", "component", "find_by_id", map[string]interface{}{
        "element_id": elementID,
    })
}
```

```go
sessionID := canonicalSessionIDInput(requestSessionID(request))
return s.componentPipeFastResult(ctx, sessionID, "set_text", "text.set", elementID, map[string]interface{}{
    "text": text,
})
```

## 模板

### 新增控件
```go
type GuiNewControl struct {
    GuiComponent
}

func NewGuiNewControl() (*GuiNewControl, error) {
    gc := &GuiNewControl{}
    if err := gc.init(); err != nil {
        return nil, fmt.Errorf("init error: %w", err)
    }
    return gc, nil
}
```

### 新增工具（推荐使用 pipe worker）
```go
func (s *Server) NewToolHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    elementID, err := request.RequireString("element_id")
    if err != nil {
        return ErrorResponse(err.Error()), nil
    }

    return s.callReadWorker(ctx, request, "text-get", "component", "get_text", map[string]interface{}{
        "element_id": elementID,
    })
}
```

### 新增工具（传统方式）
```go
func (s *Server) NewToolHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    params := request.Params
    if _, ok := params["required"]; !ok {
        return mcp.NewErrorResult(mcp.InvalidParams, "missing required"), nil
    }
    return &mcp.CallToolResult{Content: []mcp.Content{{Type: "text", Text: "ok"}}}, nil
}
```

## 辅助函数

### 参数提取
```go
// 必需参数
elementID, err := request.RequireString("element_id")
value, err := request.RequireBool("value")
index, err := request.RequireInt("index")

// 可选参数
valueType := request.GetString("value_type", "key")
timeout := request.GetInt("timeout", 30)
enabled := request.GetBool("enabled", true)
```

### 响应构建
```go
// 成功响应
return SuccessResponse(map[string]interface{}{
    "key": value,
})

// 错误响应
return ErrorResponse("操作失败：%v", err)

// JSON 响应
return JSONResponse(result)

// 文本响应
return TextResponse("操作成功")
```

### 响应与 GUI DOM v3

- MCP 响应使用 `structuredContent` 作为权威数据；`Content` 保留兼容文本。
- 审计默认只记录结果元数据；只有显式设置 `auditContentEnabled: true` 才把完整结果写入 `auditResultDir`（默认 `logs/audit-results`）。
- `gui_dom_tree` 使用 v4 结构：`screen`、`important_fields`、`areas`、`actions`、`nodes`、`node_order`、`stats`；`areas` 只保存节点 id，完整节点属性集中在 `nodes[id]`。
- `get_sap_gui_tree` 顶层只返回 `request`、`screen`、`modals`、`gui_dom_tree` 和 `guidance`；按钮列表只在 `gui_dom_tree.actions`，窗口/弹窗摘要只在 `screen.window` 和 `modals`。
- 进入事务或主动获取 GUI DOM 后，必须先检查 `important_fields`。默认日期、输入框默认值、下拉框当前 key/text、checkbox/radio 状态和必填字段会影响执行结果，不能忽略。

### 组件转换
```go
// 仅在 worker 或已有 COM helper 内使用转换器；coordinator handler 不直接执行 COM。
return s.withComponentRequest(request, "tool", elementID, func(session *sapgui.GuiSession, component *sapgui.GuiComponent) (*mcp.CallToolResult, error) {
    specific := component.ToSpecificType()
    // ...
})
```

## 相关文档

- [README.md](README.md) - 项目主文档
- [SDK_README.md](SDK_README.md) - SDK 使用指南

<comet-ambient-resume>
<!-- Managed by Comet. Edits inside this block may be replaced by comet init/update. -->
<!-- Contract: comet.resume_probe.v2 -->

## Comet Ambient Resume

在这个仓库中，开始处理需要改动或调查的任务前，如果可能存在活跃 Comet workflow，把当前用户请求传入只读探针：`comet resume-probe . --stdin --json`。

- 如果用户通过宿主明确调用任意 Comet Skill（例如 `@comet`、`/comet`、`@comet-native` 或 `/comet-hotfix`），显式调用优先于本恢复协议；不要运行 resume probe，直接进入被调用的 Skill。
- 只信任返回的 `workflow`、`skill` 和 `entrySource`；它们只由项目配置或无配置兼容回退决定。不得扫描或切换另一套 workflow。
- 如果 probe 返回 `auto_resume`，简短说明选中的 active change，并进入 `nextCommand` 指向的永久入口。不要把状态命令当作恢复入口直接推进。
- 如果 probe 返回 `ask_user`，只问一个简短问题并等待用户回复。
- 如果当前请求未明确调用 Comet Skill，且 probe 返回 `out_of_scope` 或 `none`，不要进入 Comet workflow。
- 如果配置或状态无效且没有 `nextCommand`，停止并报告原因；不要猜测另一个 workflow。
- 不能只因为存在 active change 就把无关任务挂到该 change。Native 的未提交改动由 Native 入口检查，不由探针自动归因。
</comet-ambient-resume>
