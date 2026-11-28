package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiStatusbar 状态栏控件
// GuiStatusbar extends GuiVComponent
// 类型前缀: sbar
type GuiStatusbar struct {
	GuiVComponent
}

// --- 属性 (Properties) ---

// Handle 获取控件的窗口句柄 (Read-only)
func (s *GuiStatusbar) Handle() (int32, error) {
	return utils.GetInt32Property(s.comObj, "Handle")
}

// MessageType 获取消息类型 (S=success, E=error, W=warning, I=info, A=abort) (Read-only)
func (s *GuiStatusbar) MessageType() (string, error) {
	return utils.GetStringProperty(s.comObj, "MessageType")
}

// MessageAsPopup 获取消息是否也以弹出框显示 (Read-only)
func (s *GuiStatusbar) MessageAsPopup() (bool, error) {
	return utils.GetBoolProperty(s.comObj, "MessageAsPopup")
}

// MessageHasLongText 获取当前显示的消息是否有长文本 (Read-only)
// 在 Belize 主题或更新主题中，这意味着消息显示了"查看详情"链接
func (s *GuiStatusbar) MessageHasLongText() (bool, error) {
	return utils.GetBoolProperty(s.comObj, "MessageHasLongText")
}

// MessageId 获取消息类名称 (ABAP 消息调用中使用的消息类) (Read-only)
// 返回值 -1 表示当前状态栏没有显示消息
func (s *GuiStatusbar) MessageId() (string, error) {
	return utils.GetStringProperty(s.comObj, "MessageId")
}

// MessageNumber 获取消息编号 (ABAP 消息调用中使用的消息编号) (Read-only)
func (s *GuiStatusbar) MessageNumber() (string, error) {
	return utils.GetStringProperty(s.comObj, "MessageNumber")
}

// MessageParameter 获取消息参数值 (Read-only)
// 这些值用于展开数据字典中消息文本定义里的占位符
// Text 属性已经包含展开后的消息文本
// ABAP 编码中最多可提供 8 个参数值，所以 index 范围是 0-7
//
// 示例:
//
//	ABAP 代码: message e319(01) with 'test1' 'test2' 'test3' 'test4'.
//	结果:
//	  Text = "E: test1 test2 test3 test4"
//	  Type = "E"
//	  Id = "01"
//	  Number = "319"
//	  Parameter(0) = "test1"
//	  Parameter(1) = "test2"
//	  Parameter(2) = "test3"
//	  Parameter(3) = "test4"
//	  Parameter(4-7) = ""
func (s *GuiStatusbar) MessageParameter(index int32) (string, error) {
	res, err := utils.CallMethodValue(s.comObj, "MessageParameter", index)
	if err != nil {
		return "", fmt.Errorf("MessageParameter failed: %w", err)
	}
	return utils.VariantValueToString(res), nil
}

// --- 方法 (Methods) ---

// CreateSupportMessageClick 发送 OKCode ?SMSG 到服务器
// 此方法通常会触发创建支持事件的对话框（具体功能取决于服务器端实现）
// 这与双击 SAP GUI 主窗口中的 SAP Logo 效果相同
func (s *GuiStatusbar) CreateSupportMessageClick() error {
	err := utils.CallVoidMethod(s.comObj, "CreateSupportMessageClick")
	if err != nil {
		return fmt.Errorf("CreateSupportMessageClick failed: %w", err)
	}
	return nil
}

// DoubleClick 双击状态栏中显示的消息
// 这通常会打开 SAP 性能助手
func (s *GuiStatusbar) DoubleClick() error {
	err := utils.CallVoidMethod(s.comObj, "DoubleClick")
	if err != nil {
		return fmt.Errorf("DoubleClick failed: %w", err)
	}
	return nil
}

// ServiceRequestClick 触发服务请求链接的功能
// SAP GUI 主窗口中显示的消息可以有一个"服务请求链接"
// 这是一个将用户带到相关功能的链接
// 此方法会像用户点击服务请求链接一样激活此功能
func (s *GuiStatusbar) ServiceRequestClick() error {
	err := utils.CallVoidMethod(s.comObj, "ServiceRequestClick")
	if err != nil {
		return fmt.Errorf("ServiceRequestClick failed: %w", err)
	}
	return nil
}
