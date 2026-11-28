package sapgui

import (
	"fmt"
	"time"

	"sap-gui-mcp/utils"
)

// 该类继承自 GuiContainer
type GuiSession struct {
	GuiContainer
}

// 创建一个新的 GuiSession 实例
func NewGuiSession() (*GuiSession, error) {
	// 假设你的 NewGuiComponent 内部已经做了 CreateObject 和 QueryInterface
	comp, err := NewGuiContainer()
	if err != nil {
		return nil, err
	}
	// 直接通过结构体转换包装
	return &GuiSession{
		GuiContainer: *comp,
	}, nil
}

// newGuisessionFromCOMRef 从底层的 IDispatch 创建 GuiSession
func newGuisessionFromCOMRef(dispatch *utils.ComLocator) *GuiSession {
	if dispatch == nil {
		return nil
	}
	container := &GuiContainer{
		GuiComponent: GuiComponent{
			comObj: newComLocatorFromCOMRef(dispatch),
		},
	}
	return &GuiSession{
		GuiContainer: *container,
	}
}

func NewGuiSessionFromRef(ref *utils.ComLocator) *GuiSession {
	if ref == nil {
		return nil
	}
	return &GuiSession{
		GuiContainer: GuiContainer{
			GuiComponent: *newGuiComponentFromCOMRef(ref),
		},
	}
}

// 该方法清除了当屏幕上出现不支持 SAP GUI 脚本的 ActiveX 控件时可能产生的错误列表
func (s *GuiSession) ClearErrorList() error {
	err := utils.CallVoidMethod(s.comObj, "ClearErrorList")
	return err
}

// CreateSession 创建一个新会话
func (s *GuiSession) CreateSession() error {
	err := utils.CallVoidMethod(s.comObj, "CreateSession")
	return err
}

// EnableJawsEvents 启用 Jaws 事件
func (s *GuiSession) EnableJawsEvents() error {
	err := utils.CallVoidMethod(s.comObj, "EnableJawsEvents")
	return err
}

// EndTransaction 结束事务
func (s *GuiSession) EndTransaction() error {
	err := utils.CallVoidMethod(s.comObj, "EndTransaction")
	return err
}

// AsStdNumberFormat 将数字转换为标准格式
func (s *GuiSession) AsStdNumberFormat(number float64) (string, error) {
	res, err := utils.CallMethodValue(s.comObj, "AsStdNumberFormat", number)
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// FindByPosition 通过位置查找元素
func (s *GuiSession) FindByPosition(x, y int) (*GuiComponent, error) {
	args := []interface{}{x, y}
	res, err := utils.CallMethodValue(s.comObj, "FindByPosition", args...)
	if err != nil {
		return nil, err
	}
	ref, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByPosition result is not ComLocator")
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(ref)}, nil
}

// GetIconResourceName 获取图标资源名称
func (s *GuiSession) GetIconResourceName(text string) (string, error) {
	res, err := utils.CallMethodValue(s.comObj, "GetIconResourceName", text)
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// GetObjectTree 获取对象树的 JSON 表示（单次 COM 调用，性能优于逐元素遍历）
// id: 限制输出到指定子树（空字符串=整个会话树）
// props: 要导出的属性名列表（如 "Id","Type","Name","Text"），为空则只导出 id
func (s *GuiSession) GetObjectTree(id string, props []string) (string, error) {
	var args []interface{}
	if len(props) > 0 {
		args = []interface{}{id, props}
	} else {
		args = []interface{}{id}
	}
	res, err := utils.CallMethodValue(s.comObj, "GetObjectTree", args...)
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// GetVKeyDescription 获取虚拟键描述
func (s *GuiSession) GetVKeyDescription(vkey int) (string, error) {
	res, err := utils.CallMethodValue(s.comObj, "GetVKeyDescription", vkey)
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// LockSessionUI 锁定会话 UI
func (s *GuiSession) LockSessionUI() error {
	err := utils.CallVoidMethod(s.comObj, "LockSessionUI")
	return err
}

// UnlockSessionUI 解锁会话 UI
func (s *GuiSession) UnlockSessionUI() error {
	err := utils.CallVoidMethod(s.comObj, "UnlockSessionUI")
	return err
}

// --- 核心会话操作方法 ---

// SendCommand 执行命令字符串
func (s *GuiSession) SendCommand(command string) error {
	err := utils.CallVoidMethod(s.comObj, "SendCommand", command)
	if err != nil {
		return fmt.Errorf("SendCommand '%s' failed: %w", command, err)
	}
	return nil
}

// SendCommandAsync 异步执行命令字符串
func (s *GuiSession) SendCommandAsync(command string) error {
	err := utils.CallVoidMethod(s.comObj, "SendCommandAsync", command)
	return err
}

// StartTransaction 启动事务
func (s *GuiSession) StartTransaction(transaction string) error {
	err := utils.CallVoidMethod(s.comObj, "StartTransaction", transaction)
	return err
}

// SendVKey 向指定窗口发送功能键
func (s *GuiSession) SendVKey(windowID string, vkey int) error {
	window, err := s.FindById(windowID)
	if err != nil {
		return fmt.Errorf("无法找到窗口 %s: %v", windowID, err)
	}
	if window == nil || window.Ref() == nil {
		return fmt.Errorf("无法获取窗口 %s 的定位引用", windowID)
	}
	err = utils.CallVoidMethod(window.Ref(), "SendVKey", vkey)
	return err
}

// SendVKeyToCurrent 向当前窗口发送功能键
func (s *GuiSession) SendVKeyToCurrent(vkey int) error {
	return s.SendVKey("wnd[0]", vkey)
}

// SetFieldValue 设置字段值
func (s *GuiSession) SetFieldValue(id string, value string) error {
	field, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到字段 %s: %v", id, err)
	}
	if field == nil || field.Ref() == nil {
		return fmt.Errorf("无法获取字段 %s 的定位引用", id)
	}
	err = utils.PutVoidProperty(field.Ref(), "Text", value)
	return err
}

// GetFieldValue 获取字段值
func (s *GuiSession) GetFieldValue(id string) (string, error) {
	field, err := s.FindById(id)
	if err != nil {
		return "", fmt.Errorf("无法找到字段 %s: %v", id, err)
	}
	if field == nil || field.Ref() == nil {
		return "", fmt.Errorf("无法获取字段 %s 的定位引用", id)
	}
	res, err := utils.GetPropertyValue(field.Ref(), "Text")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// ClickElement 点击元素
func (s *GuiSession) ClickElement(id string) error {
	element, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	err = utils.CallVoidMethod(element.Ref(), "Click")
	return err
}

// DoubleClickElement 双击元素
func (s *GuiSession) DoubleClickElement(id string) error {
	element, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	err = utils.CallVoidMethod(element.Ref(), "DoubleClick")
	return err
}

// SelectElement 选择元素（用于复选框、单选按钮等）
func (s *GuiSession) SelectElement(id string) error {
	element, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	err = utils.PutVoidProperty(element.Ref(), "Selected", true)
	return err
}

// DeselectElement 取消选择元素
func (s *GuiSession) DeselectElement(id string) error {
	element, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	err = utils.PutVoidProperty(element.Ref(), "Selected", false)
	return err
}

// IsElementSelected 检查元素是否被选中
func (s *GuiSession) IsElementSelected(id string) (bool, error) {
	element, err := s.FindById(id)
	if err != nil {
		return false, fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return false, fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	res, err := utils.GetPropertyValue(element.Ref(), "Selected")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// GetElementProperty 获取元素属性
func (s *GuiSession) GetElementProperty(id string, propName string) (interface{}, error) {
	element, err := s.FindById(id)
	if err != nil {
		return nil, fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return nil, fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	res, err := utils.GetPropertyValue(element.Ref(), propName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// SetElementProperty 设置元素属性
func (s *GuiSession) SetElementProperty(id string, propName string, value interface{}) error {
	element, err := s.FindById(id)
	if err != nil {
		return fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	err = utils.PutVoidProperty(element.Ref(), propName, value)
	return err
}

// SelectTableRow 选择表格行
func (s *GuiSession) SelectTableRow(tableID string, rowIndex int) error {
	// 先找到表格
	table, err := s.FindById(tableID)
	if err != nil {
		return fmt.Errorf("无法找到表格 %s: %v", tableID, err)
	}
	if table == nil || table.Ref() == nil {
		return fmt.Errorf("无法获取表格 %s 的定位引用", tableID)
	}

	// 获取行集合
	rowsRef, err := utils.GetLocatorProperty(table.Ref(), "Rows")
	if err != nil {
		return fmt.Errorf("无法获取表格行: %v", err)
	}
	if rowsRef == nil {
		return fmt.Errorf("无法获取行集合的定位引用")
	}

	// 选择指定行
	err = utils.CallVoidMethod(rowsRef, "Select", rowIndex)
	return err
}

// FindById 通过 ID 查找元素
func (s *GuiSession) FindById(id string) (*GuiComponent, error) {
	ref, err := utils.CallLocatorMethod(s.comObj, "FindById", id)
	if err != nil {
		return nil, err
	}
	return &GuiComponent{comObj: ref}, nil
}

// GetChildren 获取子元素集合
func (s *GuiSession) Children() (*GuiComponentCollection, error) {
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(s.comObj, "Children")), nil
}

// Busy 检查会话是否忙
func (s *GuiSession) Busy() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Busy")
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, fmt.Errorf("Busy property returned nil")
	}
	switch v := res.(type) {
	case bool:
		return v, nil
	case int32:
		return v != 0, nil
	case int16:
		return v != 0, nil
	case byte:
		return v != 0, nil
	default:
		if res == nil {
			return false, fmt.Errorf("Busy property value is nil")
		}
		return false, fmt.Errorf("Busy property unexpected type: %T", res)
	}
}

// WaitForProcessing 等待处理完成
func (s *GuiSession) WaitForProcessing(timeout int) error {
	start := time.Now()
	for {
		busy, err := s.Busy()
		if err != nil {
			return err
		}
		if !busy {
			return nil
		}
		if time.Since(start) > time.Duration(timeout)*time.Second {
			return fmt.Errorf("等待处理超时 (%d 秒)", timeout)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Info 获取会话信息
func (s *GuiSession) Info() (*GuiSessionInfo, error) {
	return newGuiSessionInfoFromRef(utils.NewComLocatorProperty(s.comObj, "Info"), s.comObj), nil
}

// --- 属性 getter/setter ---

// GetActiveWindow 获取活动窗口
func (s *GuiSession) ActiveWindow() (*GuiComponent, error) {
	ref, err := utils.GetLocatorProperty(s.comObj, "ActiveWindow")
	if err != nil {
		return nil, err
	}
	return &GuiComponent{comObj: ref}, nil
}

// GetIsActive 获取是否活动
func (s *GuiSession) IsActive() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "IsActive")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetIsActive 设置是否活动
func (s *GuiSession) SetIsActive(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "IsActive", val)
	return err
}

// GetAccEnhancedTabChain 获取增强标签链
func (s *GuiSession) AccEnhancedTabChain() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "AccEnhancedTabChain")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetAccEnhancedTabChain 设置增强标签链
func (s *GuiSession) SetAccEnhancedTabChain(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "AccEnhancedTabChain", val)
	return err
}

// GetAccSymbolReplacement 获取符号替换
func (s *GuiSession) AccSymbolReplacement() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "AccSymbolReplacement")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetAccSymbolReplacement 设置符号替换
func (s *GuiSession) SetAccSymbolReplacement(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "AccSymbolReplacement", val)
	return err
}

// GetErrorList 获取错误列表
func (s *GuiSession) ErrorList() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(s.comObj, "ErrorList")), nil
}

// SetErrorList 设置错误列表
func (s *GuiSession) SetErrorList(collection *GuiCollection) error {
	err := utils.PutVoidProperty(s.comObj, "ErrorList", collection.comObj)
	return err
}

// GetPassportPreSystemId 获取护照预系统 ID
func (s *GuiSession) PassportPreSystemId() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "PassportPreSystemId")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// SetPassportPreSystemId 设置护照预系统 ID
func (s *GuiSession) SetPassportPreSystemId(value string) error {
	err := utils.PutVoidProperty(s.comObj, "PassportPreSystemId", value)
	return err
}

// GetPassportSystemId 获取护照系统 ID
func (s *GuiSession) PassportSystemId() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "PassportSystemId")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// SetPassportSystemId 设置护照系统 ID
func (s *GuiSession) SetPassportSystemId(value string) error {
	err := utils.PutVoidProperty(s.comObj, "PassportSystemId", value)
	return err
}

// GetPassportTransactionId 获取护照事务 ID
func (s *GuiSession) PassportTransactionId() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "PassportTransactionId")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// SetPassportTransactionId 设置护照事务 ID
func (s *GuiSession) SetPassportTransactionId(value string) error {
	err := utils.PutVoidProperty(s.comObj, "PassportTransactionId", value)
	return err
}

// GetProgressText 获取进度文本
func (s *GuiSession) ProgressText() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "ProgressText")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// GetRecord 获取记录状态
func (s *GuiSession) Record() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "Record")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetRecord 设置记录状态
func (s *GuiSession) SetRecord(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "Record", val)
	return err
}

// GetRecordFile 获取记录文件
func (s *GuiSession) RecordFile() (string, error) {
	res, err := utils.GetPropertyValue(s.comObj, "RecordFile")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// SetRecordFile 设置记录文件
func (s *GuiSession) SetRecordFile(filename string) error {
	err := utils.PutVoidProperty(s.comObj, "RecordFile", filename)
	return err
}

// GetSaveAsUnicode 获取是否保存为 Unicode
func (s *GuiSession) SaveAsUnicode() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "SaveAsUnicode")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetSaveAsUnicode 设置是否保存为 Unicode
func (s *GuiSession) SetSaveAsUnicode(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "SaveAsUnicode", val)
	return err
}

// GetShowDropdownKeys 获取是否显示下拉键
func (s *GuiSession) ShowDropdownKeys() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "ShowDropdownKeys")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetShowDropdownKeys 设置是否显示下拉键
func (s *GuiSession) SetShowDropdownKeys(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "ShowDropdownKeys", val)
	return err
}

// GetSuppressBackendPopups 获取是否抑制后端弹窗
func (s *GuiSession) SuppressBackendPopups() (bool, error) {
	res, err := utils.GetPropertyValue(s.comObj, "SuppressBackendPopups")
	if err != nil {
		return false, err
	}
	return utils.ToBool(res)
}

// SetSuppressBackendPopups 设置是否抑制后端弹窗
func (s *GuiSession) SetSuppressBackendPopups(val bool) error {
	err := utils.PutVoidProperty(s.comObj, "SuppressBackendPopups", val)
	return err
}

// GetTestToolMode 获取测试工具模式
func (s *GuiSession) TestToolMode() (int32, error) {
	res, err := utils.GetPropertyValue(s.comObj, "TestToolMode")
	if err != nil {
		return 0, err
	}
	return utils.ToInt32(res)
}

// SetTestToolMode 设置测试工具模式
func (s *GuiSession) SetTestToolMode(value int32) error {
	err := utils.PutVoidProperty(s.comObj, "TestToolMode", value)
	return err
}

// GetElementType 获取元素类型
func (s *GuiSession) GetElementType(id string) (string, error) {
	element, err := s.FindById(id)
	if err != nil {
		return "", fmt.Errorf("无法找到元素 %s: %v", id, err)
	}
	if element == nil || element.Ref() == nil {
		return "", fmt.Errorf("无法获取元素 %s 的定位引用", id)
	}
	res, err := utils.GetPropertyValue(element.Ref(), "Type")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// IsElementType 检查元素是否为指定类型
func (s *GuiSession) IsElementType(id string, elementType string) (bool, error) {
	actualType, err := s.GetElementType(id)
	if err != nil {
		return false, err
	}
	return actualType == elementType, nil
}

// GetStatusbarText 获取状态栏文本
func (s *GuiSession) StatusbarText() (string, error) {
	// 尝试获取状态栏
	statusBar, err := utils.CallMethodValue(s.comObj, "FindById", "wnd[0]/sbar")
	if err != nil {
		return "", fmt.Errorf("无法找到状态栏: %v", err)
	}
	statusBarDispatch, ok := statusBar.(*utils.ComLocator)
	if !ok || statusBarDispatch == nil {
		return "", fmt.Errorf("无法获取状态栏的 dispatch 接口")
	}
	res, err := utils.GetPropertyValue(statusBarDispatch, "Text")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// GetWindowText 获取窗口文本
func (s *GuiSession) WindowText() (string, error) {
	// 获取主窗口
	mainWindow, err := utils.CallMethodValue(s.comObj, "FindById", "wnd[0]")
	if err != nil {
		return "", fmt.Errorf("无法找到主窗口: %v", err)
	}
	mainWindowDispatch, ok := mainWindow.(*utils.ComLocator)
	if !ok || mainWindowDispatch == nil {
		return "", fmt.Errorf("无法获取主窗口的 dispatch 接口")
	}
	res, err := utils.GetPropertyValue(mainWindowDispatch, "Text")
	if err != nil {
		return "", err
	}
	return utils.VariantValueToString(res), nil
}

// GetTitle 获取窗口标题（兼容旧代码）
func (s *GuiSession) Title() (string, error) {
	return s.WindowText()
}

// ExecuteTransaction 执行事务代码（兼容旧代码）
func (s *GuiSession) ExecuteTransaction(tcode string) error {
	return s.StartTransaction(tcode)
}

// GetStatusBarText 获取状态栏文本（兼容旧代码，大小写不同）
func (s *GuiSession) StatusBarText() (string, error) {
	return s.StatusbarText()
}

// SetField 设置字段值（用于登录等场景）
func (s *GuiSession) SetField(id string, value string) error {
	return s.SetFieldValue(id, value)
}

// CloseSession 关闭当前会话
func (s *GuiSession) CloseSession() error {
	err := utils.CallVoidMethod(s.comObj, "CloseSession")
	return err
}

// --- 缺失的属性 ---

// IsListBoxActive 检查列表框是否当前处于活动状态
func (s *GuiSession) IsListBoxActive() (bool, error) {
	return utils.GetBoolProperty(s.comObj, "IsListBoxActive")
}

// ListBoxCurrEntry 获取列表框当前条目的高度（像素）
func (s *GuiSession) ListBoxCurrEntry() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxCurrEntry")
}

// ListBoxCurrEntryHeight 获取列表框当前条目的高度（像素）
func (s *GuiSession) ListBoxCurrEntryHeight() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxCurrEntryHeight")
}

// ListBoxCurrEntryLeft 获取打开的列表框的左侧位置（像素）
func (s *GuiSession) ListBoxCurrEntryLeft() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxCurrEntryLeft")
}

// ListBoxCurrEntryTop 获取打开的列表框的顶部位置（像素）
func (s *GuiSession) ListBoxCurrEntryTop() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxCurrEntryTop")
}

// ListBoxCurrEntryWidth 获取打开的列表框的宽度（像素）
func (s *GuiSession) ListBoxCurrEntryWidth() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxCurrEntryWidth")
}

// ListBoxLeft 获取列表框的左侧位置（像素）
func (s *GuiSession) ListBoxLeft() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxLeft")
}

// ListBoxTop 获取列表框的顶部位置（像素）
func (s *GuiSession) ListBoxTop() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxTop")
}

// ListBoxWidth 获取列表框的宽度（像素）
func (s *GuiSession) ListBoxWidth() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ListBoxWidth")
}

// Lang 获取/设置会话的语言代码
func (s *GuiSession) Lang() (string, error) {
	return utils.GetStringProperty(s.comObj, "Lang")
}

// SetLang 设置会话的语言代码
func (s *GuiSession) SetLang(lang string) error {
	err := utils.PutVoidProperty(s.comObj, "Lang", lang)
	return err
}

// MDSystem 获取 MD-system 标志
func (s *GuiSession) MDSystem() (string, error) {
	return utils.GetStringProperty(s.comObj, "MDSystem")
}

// Mtype 获取消息类型
func (s *GuiSession) Mtype() (string, error) {
	return utils.GetStringProperty(s.comObj, "Mtype")
}

// TraceLevel 获取/设置跟踪级别
func (s *GuiSession) TraceLevel() (int32, error) {
	return utils.GetInt32Property(s.comObj, "TraceLevel")
}

// SetTraceLevel 设置跟踪级别
func (s *GuiSession) SetTraceLevel(level int32) error {
	err := utils.PutVoidProperty(s.comObj, "TraceLevel", level)
	return err
}

// User 获取用户名
func (s *GuiSession) User() (string, error) {
	return utils.GetStringProperty(s.comObj, "User")
}

// VKeyFocus 获取/设置虚拟键焦点
func (s *GuiSession) VKeyFocus() (int32, error) {
	return utils.GetInt32Property(s.comObj, "VKeyFocus")
}

// SetVKeyFocus 设置虚拟键焦点
func (s *GuiSession) SetVKeyFocus(vkey int32) error {
	err := utils.PutVoidProperty(s.comObj, "VKeyFocus", vkey)
	return err
}

// ProgressPercent 获取当前操作的进度百分比
func (s *GuiSession) ProgressPercent() (int32, error) {
	return utils.GetInt32Property(s.comObj, "ProgressPercent")
}
