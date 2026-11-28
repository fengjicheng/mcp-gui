package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiOfficeIntegration 表示 SAP GUI 中的 Office 集成控件。
// GuiOfficeIntegration extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 169 页。
type GuiOfficeIntegration struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// AppendRow 追加行。
// API: AppendRow(Name As String, Row As String)
func (o *GuiOfficeIntegration) AppendRow(name, row string) error {
	err := utils.CallVoidMethod(o.comObj, "AppendRow", name, row)
	if err != nil {
		return fmt.Errorf("AppendRow failed: %v", err)
	}
	return nil
}

// CloseDocument 关闭文档。
// API: CloseDocument(Cookie As Long, EverChanged As Byte, ChangedAfterSave As Byte)
func (o *GuiOfficeIntegration) CloseDocument(cookie int32, everChanged, changedAfterSave byte) error {
	err := utils.CallVoidMethod(o.comObj, "CloseDocument", cookie, everChanged, changedAfterSave)
	if err != nil {
		return fmt.Errorf("CloseDocument failed: %v", err)
	}
	return nil
}

// CustomEvent 触发自定义事件。
// API: CustomEvent(Cookie As Long, EventName As String, ParamCount As Long, ...)
// 注意：由于 Go 不支持可变参数类型，此方法使用简化版本
func (o *GuiOfficeIntegration) CustomEvent(cookie int32, eventName string, paramCount int32) error {
	err := utils.CallVoidMethod(o.comObj, "CustomEvent", cookie, eventName, paramCount)
	if err != nil {
		return fmt.Errorf("CustomEvent failed: %v", err)
	}
	return nil
}

// RemoveContent 移除内容。
// API: RemoveContent(Name As String)
func (o *GuiOfficeIntegration) RemoveContent(name string) error {
	err := utils.CallVoidMethod(o.comObj, "RemoveContent", name)
	if err != nil {
		return fmt.Errorf("RemoveContent failed: %v", err)
	}
	return nil
}

// SaveDocument 保存文档。
// API: SaveDocument(Cookie As Long, Changed As Byte)
func (o *GuiOfficeIntegration) SaveDocument(cookie int32, changed byte) error {
	err := utils.CallVoidMethod(o.comObj, "SaveDocument", cookie, changed)
	if err != nil {
		return fmt.Errorf("SaveDocument failed: %v", err)
	}
	return nil
}

// SetDocument 设置文档。
// API: SetDocument(Index As Long, Document As String)
func (o *GuiOfficeIntegration) SetDocument(index int32, document string) error {
	err := utils.CallVoidMethod(o.comObj, "SetDocument", index, document)
	if err != nil {
		return fmt.Errorf("SetDocument failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiOfficeIntegration 特有 (Properties - GuiOfficeIntegration Specific)
// ============================================================

// Document 获取文档对象（只读）。
// API: Document (Read-only) As Object
func (o *GuiOfficeIntegration) Document() (*utils.ComLocator, error) {
	res, err := utils.GetPropertyValue(o.comObj, "Document")
	if err != nil {
		return nil, fmt.Errorf("get Document failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("Document is not a COM object")
	}
	return locator, nil
}

// HostedApplication 获取托管应用程序类型（只读）。
// API: HostedApplication (Read-only) As Long
func (o *GuiOfficeIntegration) HostedApplication() (int32, error) {
	return utils.GetInt32Property(o.comObj, "HostedApplication")
}
