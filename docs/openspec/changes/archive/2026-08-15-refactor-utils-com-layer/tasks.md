## 1. 基线与准备

- [x] 1.1 用 `go doc -all ./utils | grep -E '^(func|type) '` 导出重构前 66 行导出符号基线清单并留档，作为验收 8.1 的逐行比对基准
- [x] 1.2 记录基线门禁状态：`go build ./...`、`go vet ./...`、`go fmt ./...` 均通过（已确认当前干净）
- [x] 1.3 记录基线行数：`utils/` 17 文件 3095 行、`sapgui/` 全目录行数，按文件留档，供 8.5 分目录统计净减量
- [x] 1.4 记录基线句柄数：`sapgui/` 中 `utils.GetComManager()` 747 处、独立句柄声明行 744 行、`mgr.X(...)` 884 处，按方法分布留档

## 2. 工作流 A：删死代码 + 导出面降级

- [x] 2.1 删除 `utils/commanager.go:35-49` 的 13 个零裸引用 HRESULT 常量（`S_OK`、`E_UNEXPECTED`、`E_NOTIMPL`、`E_OUTOFMEMORY`、`E_INVALIDARG`、`E_NOINTERFACE`、`E_POINTER`、`E_HANDLE`、`E_ABORT`、`E_FAIL`、`E_ACCESSDENIED`、`E_PENDING`、`CO_E_CLASSSTRING`）
- [x] 2.2 将约 20 个零外部引用导出降级为非导出：`BstrFromVariantVal`、`DetachDispatch`、`DetachIDispatch`、`IsVariantNull`、`VariantToBool`、`VariantToInt32`、`VariantToString`、`IsOleError`、`IsComConnectionLostError`、`NewComLocatorMethod`、`GetSapLocalConfigPath`、`GetSapLogonProcessInfo`、`SapProcessInfo`、`SapUILandscape`，以及零外部方法形态引用的 `GetPropertyBool`、`GetPropertyInt32`、`CallMethodString`、`CallMethodStringSlice`、`GetPropertyString`、`GetLocatorProperty` 方法
- [x] 2.3 确认 3 个必须保持导出的符号未被降级：`ComTaskPolicy`（常量 `ComTaskPolicyBounded` 外部 4 次、`ComTaskPolicyWaitForCompletion` 外部 1 次）、`SessionBusyProbe`、`IdleSessionIdentity`
- [x] 2.4 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 3. 工作流 B：同构实现合并 + 常量对齐

- [x] 3.1 合并 `utils/commanager.go:492-539` 的 `ToBool` / `ToInt32`（receiver 未使用、switch 分支同构）为单一数值转换实现，保持对外语义与错误文案不变
- [x] 3.2 新增包级 `ToBool` / `ToInt32` 包装（供工作流 E 的 131 处调用使用），`ComManager` 上的同名方法转为转发
- [x] 3.3 新增包级 `CallMethodValue` / `GetPropertyValue` 包装（供工作流 E 的 390 处调用使用）
- [x] 3.4 把 `readStringPropertyOnSTA`（`com_session_probe.go:302`）归并到 `rawPropertyString`（`com_conversion.go:23`），错误包装由调用处补齐
- [x] 3.5 收敛同义导出名 `GetStringProperty`（外部 101 处）与包级 `GetPropertyString`（外部 1 处）为单一名称，同步更新 `handle/` 与 `sapgui/` 调用点
- [x] 3.6 将 `utils/commanager.go:58` 的 `defaultCOMTaskTimeout = 2min` 与 `config` 的 20s 默认值收敛到单一事实源
- [x] 3.7 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 4. 工作流 C：STA 调用脚手架收敛（含缺陷 3）

- [x] 4.1 定义策略描述符类型与配套枚举，显式承载 design 差异表 6 个维度：分类基线（`baseKind`/`classifyBy`）、retain 策略、mutating 标记策略、Busy 探测记录、日志详细度、scope 失效判定
- [x] 4.2 实现单一参数化 STA 调用管道，覆盖 resolve-target → resolve-params → busy-guard → invoke → retain → clear → convert 七步，保持既有 defer 注册顺序
- [x] 4.3 写出四份**全字段显式**策略字面量（call / get / put / locator），逐字段对照 design 差异表；显式保留 `GetLocatorProperty` 的全阶段日志（含 success）
- [x] 4.4 添加 package init 断言防零值陷阱：每份字面量 `invoke != nil` 且 `classifyBy` 取值有效
- [x] 4.5 修缺陷 3：移除 `classifyCOMOperation`（`busy_guard.go:151-156`）的操作标签字符串匹配分支，分类基线改由策略描述符在编译期携带；成员名启发式仅保留用于方法名判读
- [x] 4.6 删除 `callMethodConverted`、`getPropertyConverted`、`GetLocatorProperty`、`PutVoidProperty` 四份旧脚手架，改为复用统一管道
- [x] 4.7 核对 COM 引用计数纪律未变：retain 前 `AddRef`、`res.Clear()` 时序、`releaseTarget` / `releaseParams` 的 defer 顺序均与重构前一致
- [x] 4.8 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 5. 工作流 D：探针窄去重

- [x] 5.1 抽取 `ProbeSessionBusyByID`（`:134-149`）与 `ReadIdleSessionIdentityByID`（`:199-214`）共享的错误尾巴与 `activePhase` 管道为泛型辅助
- [x] 5.2 确认两个探针各自的 STA 结构、COM 步骤顺序与**单 task 原子性未变**；确认未并入统一管道
- [x] 5.3 确认 `probe_phase` 语义与取值未变（`handle/pipe_worker_windows.go:2879`、`:2903` 为 MCP 可观测字段）
- [x] 5.4 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 6. 工作流 F：缺陷 1、2 修复

- [x] 6.1 修缺陷 1：`checkSessionBusyOnCOMThread`（`busy_guard.go:251`）改为返回可区分的忙态信号而非 `(true, error)`，使 `recordProbe`（`:130`）的忙态分支与恢复日志分支（`:134`、`:137`）在忙态下可达
- [x] 6.2 缺陷 1 配套：由调用点承担"忙 → 对外错误"的转换，确认对调用方返回的错误文案与契约完全不变
- [x] 6.3 修缺陷 2：`resolveSessionDispatch`（`com_dispatch.go:45-47`）Parent 读取失败时向上传播 COM 错误；`parent == nil` 与 depth 耗尽仍返回"未找到"语义，三条路径可区分
- [x] 6.4 确认缺陷 2 修复后 `checkBusyGuardOnCOMThread` 的门控跳过决策结果不变，仅日志内容增强
- [x] 6.5 `go build ./...` + `go vet ./...` 通过后单独提交本层

## 7. 工作流 E：调用点句柄消除（减量主体，约 −723 行）

- [x] 7.1 确认工作流 B 已提供全部 4 个包级包装（`CallMethodValue`、`GetPropertyValue`、`ToBool`、`ToInt32`），否则本层不可开始
- [x] 7.2 逐函数确认 `mgr` 的全部用途均可包级化；仅含 STA 内部方法（`RunInSTA` 2、`SetSTAEventSink` 1、`ScriptingEngineOnSTA` 1、`ClearSTAEventSink` 1）的函数保留句柄
- [x] 7.3 按文件分批把 `sapgui/` 879 处 `mgr.X(...)` 转为 `utils.X(...)`，禁止全局正则替换
- [x] 7.4 删除随之失效的约 739 行 `mgr := utils.GetComManager()` 句柄声明
- [x] 7.5 每个文件批次结束时 `go build ./...` 通过；本层可分多次提交
- [x] 7.6 `go vet ./...` 通过后完成本层

## 8. 验收

- [x] 8.1 用 `go doc -all ./utils | grep -E '^(func|type) '` 导出重构后清单，与 1.1 基线逐行对比，确认差异仅为预期的删除（2.1）、降级（2.2）、改名（3.5）、新增（3.2/3.3 四个包级包装）四类
- [x] 8.2 四份策略字面量逐字段对照 design.md 差异表 6 行，确认无维度丢失
- [x] 8.3 核对 `sapgui/` 中 `utils.GetComManager()` 残留数量与 1.4 基线的差值符合预期（应仅剩 STA 内部用途）
- [x] 8.4 全量门禁：`go build ./...`、`go vet ./...`、`go fmt ./...` 全通过
- [x] 8.5 分目录统计净减量并与 1.3 基线对比留档：`utils/` 预期 −160~190、`sapgui/` 预期 −723
- [x] 8.6 在验证报告中显式列出三处有意的行为变更（缺陷 1 日志分支、缺陷 2 错误传播、缺陷 3 属性读取探测次数下降），并记录真机 SAP 未抽验为已知待验债务
