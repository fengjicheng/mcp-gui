# gui-data-export Specification

## Purpose
使 ALV 导出在真实 SAP GUI 对话框时序下等待足够时间，并通过菜单状态证据诊断失败，不把错误的时间单位或猜测的功能码伪装成成功。
## Requirements
### Requirement: Export uses a seconds-scale deadline
导出请求 SHALL 使用至少 75 秒的 worker deadline；响应中的 `timeout_ms` SHALL 反映实际毫秒值，而不是微秒转换后的 0。

#### Scenario: Export starts normally
- **WHEN** 导出 worker 进入 SAP GUI 菜单和保存对话框流程
- **THEN** coordinator SHALL 保持请求可用至 75 秒，并返回 `dispatch_accepted=true` 或真实错误

### Requirement: Export validates menu readiness
导出 SHALL 在选择菜单项前确认上下文菜单已打开且目标项可观察；功能码 SHALL 以运行时菜单项证据或既有 `explore/dbconn.py` 流程为依据，不得因单次 invalid argument 自动替换为未经验证的功能码。

#### Scenario: Context menu is not ready
- **WHEN** `CurrentContextMenu` 为空或菜单项列表不可读
- **THEN** 系统 SHALL 返回菜单阶段和可恢复诊断，并保留已派发状态

#### Scenario: Existing menu code is accepted
- **WHEN** 菜单项列表确认包含目标 export 项
- **THEN** 系统 SHALL 选择该项并继续保存流程，返回最终文件路径或保存对话框错误

