## 1. 基线复核

- [x] 1.1 刷新 handle 对 utils/go-ole 的调用清单，按“高层基础设施 / 低层 COM / 组件语义 / locator / event”分类并记录文件与符号
- [x] 1.2 运行 `go build ./...`，确认改动前基线可构建

## 2. 控件语义回归 sapgui

- [x] 2.1 `worker_press_direct.go` 的 SetFocus、窗口 Text 改用现有文档化 sapgui 方法
- [x] 2.2 CaretPosition 改为对具体类型窄接口调用；不得向 GuiVComponent 新增 SetCaretPosition
- [x] 2.3 `worker_grid_direct.go` 的 Text/Tooltip 裸读取改用 VComponent 或具体组件方法；保留必要的 utils Variant 转换
- [x] 2.4 `debugger_worker_context.go`、`debugger_row_control.go` 的组件 Text/Tooltip 裸读取改用 sapgui 方法
- [x] 2.5 扫描并清除 handle 中 `comp.Ref()` 后接 utils Get/Put/Call helper 的路径
- [x] 2.6 运行 fmt/diff-check/build/vet 后单独提交控件层

## 3. 严格集合错误传播

- [x] 3.1 `GuiComponentCollection.Count/Length` 改为 `(int32, error)`，保留属性读取和负数校验上下文
- [x] 3.2 `ElementAt/Item` 传播 Count error，并使空集合索引明确越界
- [x] 3.3 全量跟随 handle/sapgui/examples 的受影响调用点，禁止 `_` 丢弃 Count/Length error
- [x] 3.4 connection/session 枚举改用 Connections/Sessions/Count/ElementAt
- [x] 3.5 删除无调用方的 `utils.StrictCollectionCount/StrictCollectionElementAt`
- [x] 3.6 运行 fmt/diff-check/build/vet 后单独提交集合层

## 4. handle 运行时基础设施收敛

- [x] 4.1 保留 handle 对 utils 执行上下文、Busy/Identity probe、环境、Landscape、连接串和 Variant 高层 API 的直接使用；不创建 sapgui 门面
- [x] 4.2 在 utils 增加 `COMTaskTimeout()`，替换 handle 的 `GetComManager().TaskTimeout()`
- [x] 4.3 在 handle 增加一个私有 session locator helper，集中两处 `/app/` 拼装与 session wrapper 创建
- [x] 4.4 确认 locator helper 不改变引用所有权、session ref 解析和错误上下文
- [x] 4.5 运行 fmt/diff-check/build/vet 后单独提交运行时整理

## 5. 事件 sink no-reenter

- [x] 5.1 在 utils 增加 Windows-only `SessionIDFromEventArgs`，同步读取 borrowed dispatch 的 Id
- [x] 5.2 确认 helper 只清属性 VARIANT、不 Release dispatch、不排队 STA task
- [x] 5.3 pipe worker 直接调用 utils helper，删除 go-ole/oleutil import 和手写清理逻辑
- [x] 5.4 运行 fmt/diff-check/build/vet 后单独提交事件层

## 6. 边界与功能验收

- [x] 6.1 扫描 handle：go-ole/oleutil/*ole.IDispatch 零命中
- [x] 6.2 扫描 handle：utils 通用 Get/Put/Call 与 GetComManager 零命中
- [x] 6.3 扫描 locator：NewComLocatorByIDWithContext 只在一个 handle 私有 helper 中出现
- [x] 6.4 扫描 StrictCollection helper：handle/utils 零命中
- [x] 6.5 运行 `go fmt ./...`、`git diff --check`、`go build ./...`、`go vet ./...`
- [x] 6.6 在 change 目录记录文件清单、扫描输出摘要、构建证据和 SAP 真机待验债务

## 7. 设计审查门

- [x] 7.1 用户审查并明确批准修订后的 proposal/design/技术设计/tasks
- [x] 7.2 批准后重新生成实施计划；批准前不得修改源码
