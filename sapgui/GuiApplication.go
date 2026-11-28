package sapgui

import (
	"fmt"
	"time"

	"sap-gui-mcp/utils"
)

// GuiApplication 代表 SAP GUI 进程
// 继承自 GuiContainer
type GuiApplication struct {
	scriptingEngine *utils.ComLocator
	GuiContainer
}

// --- 初始化工厂方法 ---

// NewGuiApplication 创建一个新的 SAP GUI 脚本引擎实例 (CreateObject)
func NewGuiApplication(execution *utils.ComExecutionContext) (*GuiApplication, error) {
	if execution == nil {
		return nil, fmt.Errorf("gui application execution context is required")
	}

	root := utils.NewComLocatorByIDWithContext("SAPGUI", execution)
	component := newGuiComponentFromCOMRef(root)
	if component == nil {
		return nil, fmt.Errorf("create SAPGUI root locator")
	}
	app := &GuiApplication{
		GuiContainer: GuiContainer{GuiComponent: *component},
	}
	if _, err := app.ScriptingEngine(); err != nil {
		app.Release()
		return nil, fmt.Errorf("initialize scripting engine: %w", err)
	}
	return app, nil
}

func (a *GuiApplication) ScriptingEngine() (*GuiApplication, error) {
	result, err := utils.CallMethodValue(a.comObj, "GetScriptingEngine")
	if err != nil {
		return nil, fmt.Errorf("get scripting engine: %w", err)
	}
	locator, ok := result.(*utils.ComLocator)
	if !ok || locator == nil {
		return nil, fmt.Errorf("get scripting engine returned no locator")
	}
	a.scriptingEngine = locator
	return a, nil
}

// --- 核心方法 (Methods) ---

// OpenConnection 打开一个连接
// description: SAP Logon 中的描述
// sync: 是否同步等待连接完成
// raise: 报错时是否抛出异常
func (a *GuiApplication) OpenConnection(description string, sync bool, raise bool) (*GuiConnection, error) {

	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	beforeCount, err := a.connectionCount()
	if err != nil {
		return nil, fmt.Errorf("count SAP GUI connections before OpenConnection: %w", err)
	}
	ref, err := utils.CallLocatorMethod(a.scriptingEngine, "OpenConnection", description, sync, raise)
	if err != nil {
		return nil, err
	}
	if ref != nil {
		return NewGuiConnectionFromRef(ref), nil
	}
	return a.connectionAfterOpen(beforeCount, 3*time.Second)
}

// OpenConnectionByConnectionString 通过连接字符串打开连接
func (a *GuiApplication) OpenConnectionByConnectionString(connStr string, sync bool, raise bool) (*GuiConnection, error) {

	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	beforeCount, err := a.connectionCount()
	if err != nil {
		return nil, fmt.Errorf("count SAP GUI connections before OpenConnectionByConnectionString: %w", err)
	}
	ref, err := utils.CallLocatorMethod(a.scriptingEngine, "OpenConnectionByConnectionString", connStr, sync, raise)
	if err != nil {
		return nil, err
	}
	if ref != nil {
		return NewGuiConnectionFromRef(ref), nil
	}
	return a.connectionAfterOpen(beforeCount, 3*time.Second)
}

// --- 属性 (Properties) ---

// GetConnections 获取连接集合 (Children 的别名)
func (a *GuiApplication) connectionCount() (int32, error) {
	connections := NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(a.scriptingEngine, "Connections"))
	if connections == nil {
		return 0, fmt.Errorf("failed to resolve SAP GUI connections collection")
	}
	defer connections.Release()
	return connections.Count()
}

func (a *GuiApplication) connectionAfterOpen(beforeCount int32, timeout time.Duration) (*GuiConnection, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		connections := NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(a.scriptingEngine, "Connections"))
		if connections == nil {
			lastErr = fmt.Errorf("failed to resolve SAP GUI connections collection")
			time.Sleep(200 * time.Millisecond)
			continue
		}

		count, countErr := connections.Count()
		if countErr != nil {
			connections.Release()
			lastErr = fmt.Errorf("count SAP GUI connections after open: %w", countErr)
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if count <= 0 {
			connections.Release()
			lastErr = fmt.Errorf("connection opened but SAP GUI has no connection objects")
			time.Sleep(200 * time.Millisecond)
			continue
		}

		index := count - 1
		if beforeCount >= 0 && beforeCount < count {
			index = beforeCount
		}

		component, err := connections.ElementAt(int(index))
		connections.Release()
		if err != nil {
			lastErr = fmt.Errorf("failed to resolve opened SAP connection: %w", err)
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if component == nil || component.Ref() == nil {
			lastErr = fmt.Errorf("opened SAP connection has no relocatable reference")
			time.Sleep(200 * time.Millisecond)
			continue
		}
		return NewGuiConnectionFromRef(component.Ref()), nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("connection opened but SAP GUI connection was not resolved")
}

func (a *GuiApplication) Connections() (*GuiComponentCollection, error) {
	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(a.scriptingEngine, "Connections")), nil
}

func (a *GuiApplication) Children() (*GuiComponentCollection, error) {
	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(a.scriptingEngine, "Children")), nil
}

// ActiveSession 获取当前活动的会话 (最前端窗口)
func (a *GuiApplication) ActiveSession() (*GuiSession, error) {
	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	res, err := utils.GetPropertyValue(a.scriptingEngine, "ActiveSession")
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, nil
	}
	return newGuisessionFromCOMRef(dispatch), nil
}

// SetAllowSystemMessages 设置是否允许系统消息弹窗
func (a *GuiApplication) AllowSystemMessagesSet(allow bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "AllowSystemMessages", allow)
	return err
}
func (a *GuiApplication) AllowSystemMessages() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "AllowSystemMessages")
}

// GetConnectionErrorText 获取连接失败的错误描述
func (a *GuiApplication) ConnectionErrorText() (string, error) {
	return utils.GetStringProperty(a.scriptingEngine, "ConnectionErrorText")
}

// AddHistoryEntry 向 SAP GUI 的输入历史数据库中添加一条记录。
// fieldname: 字段名称
// value: 要添加的历史建议值
// 返回值: 如果添加成功返回 true (对应 COM 的 Byte 1)
func (a *GuiApplication) AddHistoryEntry(fieldname string, value string) (bool, error) {
	res, err := utils.CallMethodValue(a.scriptingEngine, "AddHistoryEntry", fieldname, value)
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// CreateGuiCollection 创建一个独立于脚本语言的集合对象。
// 某些 SAP 方法接受集合作为参数，你可以使用此方法创建一个空集合并填充它。
func (a *GuiApplication) CreateGuiCollection() (*GuiCollection, error) {
	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	return newReplayGuiCollection(a.scriptingEngine), nil
}

// DropHistory 删除输入历史数据库中的所有条目。
// 注意：此操作不可逆，请谨慎使用。
func (a *GuiApplication) DropHistory() (bool, error) {
	res, err := utils.CallMethodValue(a.scriptingEngine, "DropHistory")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

func (a *GuiApplication) Ignore(windowHandle int32) error {
	err := utils.CallVoidMethod(a.scriptingEngine, "Ignore", windowHandle)
	if err != nil {
		return fmt.Errorf("Ignore failed: %v", err)
	}
	return nil
}

// Inplace 获取或设置 Inplace 属性
func (a *GuiApplication) InplaceSet(inplace bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "Inplace", inplace)
	return err
}
func (a *GuiApplication) Inplace() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "Inplace")
}

// Utils 返回全局的 GuiUtils 对象。
// GuiUtils 提供了诸如窗口位置转换等辅助工具。
func (a *GuiApplication) Utils() (*GuiUtils, error) {
	if a.scriptingEngine == nil {
		return nil, fmt.Errorf("COM object is nil")
	}
	res, err := utils.GetPropertyValue(a.scriptingEngine, "Utils")
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, nil
	}
	return newGuiUtilsFromCOMRef(dispatch)
}

// RegisterROT 注册 SAP GUI 脚本引擎到 Running Object Table (ROT)
// 返回成功状态 (Byte 类型, 非零表示成功)
func (a *GuiApplication) RegisterROT() (bool, error) {
	res, err := utils.CallMethodValue(a.scriptingEngine, "RegisterROT")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// RevokeROT 从 Running Object Table (ROT) 中注销 SAP GUI 脚本引擎
func (a *GuiApplication) RevokeROT() error {
	err := utils.CallVoidMethod(a.scriptingEngine, "RevokeROT")
	return err
}

// Release 释放 GuiApplication 的 COM 资源
func (a *GuiApplication) Release() {
	a.scriptingEngine = nil
	a.GuiContainer.Release()
}

// --- 版本信息属性 (Version Properties) ---

// GetMajorVersion 获取 SAP GUI 主版本号 (例如 760)
func (a *GuiApplication) MajorVersion() (int32, error) {
	return utils.GetInt32Property(a.scriptingEngine, "MajorVersion")
}

// GetMinorVersion 获取脚本组件的编译版本号
func (a *GuiApplication) MinorVersion() (int32, error) {
	return utils.GetInt32Property(a.scriptingEngine, "MinorVersion")
}

// GetPatchlevel 获取 SAP GUI 的补丁级别
func (a *GuiApplication) Patchlevel() (int32, error) {
	return utils.GetInt32Property(a.scriptingEngine, "Patchlevel")
}

// GetHistoryEnabled 检查本地历史记录功能是否开启
func (a *GuiApplication) HistoryEnabled() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "HistoryEnabled")
}

// HistoryEnabled 开启或关闭本地历史记录功能
// 关闭此功能可显著提高 SAP GUI 在负载测试期间的性能
func (a *GuiApplication) HistoryEnabledSet(enabled bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "HistoryEnabled", enabled)
	return err
}

// --- UI 显示控制 (Read-write Properties) ---

// ButtonbarVisible 设置主窗口应用工具栏是否可见
func (a *GuiApplication) ButtonbarVisibleSet(visible bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "ButtonbarVisible", visible)
	return err
}
func (a *GuiApplication) ButtonbarVisible() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "ButtonbarVisible")
}

// StatusbarVisible 设置主窗口状态栏是否可见
func (a *GuiApplication) StatusbarVisibleSet(visible bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "StatusbarVisible", visible)
	return err
}
func (a *GuiApplication) StatusbarVisible() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "StatusbarVisible")
}

// TitlebarVisible 设置主窗口标题栏是否可见
func (a *GuiApplication) TitlebarVisibleSet(visible bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "TitlebarVisible", visible)
	return err
}
func (a *GuiApplication) TitlebarVisible() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "TitlebarVisible")
}

// ToolbarVisible 设置主窗口系统工具栏是否可见
func (a *GuiApplication) ToolbarVisibleSet(visible bool) error {
	err := utils.PutVoidProperty(a.scriptingEngine, "ToolbarVisible", visible)
	return err
}
func (a *GuiApplication) ToolbarVisible() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "ToolbarVisible")
}

// --- 只读属性 (Read-only Properties) ---

// GetNewVisualDesign 返回是否使用了新视觉设计（如 Belize 或 Quartz 主题）
func (a *GuiApplication) NewVisualDesign() (bool, error) {
	return utils.GetBoolProperty(a.scriptingEngine, "NewVisualDesign")
}

// GetRevision 获取 SAP GUI 版本的修订号（编译编号）
func (a *GuiApplication) Revision() (int32, error) {
	return utils.GetInt32Property(a.scriptingEngine, "Revision")
}
