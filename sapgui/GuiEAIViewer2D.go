package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiEAIViewer2D 表示 SAP GUI 中的 2D 图形查看器控件。
// GuiEAIViewer2D extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 100 页。
type GuiEAIViewer2D struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// annotationTextRequest 请求注释文本。
// API: annotationTextRequest(strText As String)
func (e *GuiEAIViewer2D) AnnotationTextRequest(strText string) error {
	err := utils.CallVoidMethod(e.comObj, "annotationTextRequest", strText)
	if err != nil {
		return fmt.Errorf("annotationTextRequest failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiEAIViewer2D 特有 (Properties - GuiEAIViewer2D Specific)
// ============================================================

// AnnotationEnabled 获取/设置注释启用状态。
// API: AnnotationEnabled (Read-write) As Long
func (e *GuiEAIViewer2D) AnnotationEnabled() (int32, error) {
	return utils.GetInt32Property(e.comObj, "AnnotationEnabled")
}

// SetAnnotationEnabled 设置注释启用状态。
func (e *GuiEAIViewer2D) SetAnnotationEnabled(enabled int32) error {
	err := utils.PutVoidProperty(e.comObj, "AnnotationEnabled", enabled)
	if err != nil {
		return fmt.Errorf("SetAnnotationEnabled failed: %v", err)
	}
	return nil
}

// AnnotationMode 获取/设置注释模式。
// API: AnnotationMode (Read-write) As Integer
func (e *GuiEAIViewer2D) AnnotationMode() (int32, error) {
	return utils.GetInt32Property(e.comObj, "AnnotationMode")
}

// SetAnnotationMode 设置注释模式。
func (e *GuiEAIViewer2D) SetAnnotationMode(mode int32) error {
	err := utils.PutVoidProperty(e.comObj, "AnnotationMode", mode)
	if err != nil {
		return fmt.Errorf("SetAnnotationMode failed: %v", err)
	}
	return nil
}

// RedliningStream 获取/设置修订流。
// API: RedliningStream (Read-write) As String
func (e *GuiEAIViewer2D) RedliningStream() (string, error) {
	return utils.GetStringProperty(e.comObj, "RedliningStream")
}

// SetRedliningStream 设置修订流。
func (e *GuiEAIViewer2D) SetRedliningStream(stream string) error {
	err := utils.PutVoidProperty(e.comObj, "RedliningStream", stream)
	if err != nil {
		return fmt.Errorf("SetRedliningStream failed: %v", err)
	}
	return nil
}
