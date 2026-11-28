package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiSplit 表示 SAP GUI 中的分割控件。
// GuiSplit extends GuiShell。
// 参考 SAP GUI Scripting API 8.00 PL08 第 213 页。
type GuiSplit struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// GetColSize 获取列大小。
// API: GetColSize(Id As Long) As Long
func (s *GuiSplit) GetColSize(id int32) (int32, error) {
	res, err := utils.CallMethodValue(s.comObj, "GetColSize", id)
	if err != nil {
		return 0, fmt.Errorf("GetColSize failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetRowSize 获取行大小。
// API: GetRowSize(Id As Long) As Long
func (s *GuiSplit) GetRowSize(id int32) (int32, error) {
	res, err := utils.CallMethodValue(s.comObj, "GetRowSize", id)
	if err != nil {
		return 0, fmt.Errorf("GetRowSize failed: %v", err)
	}
	return utils.ToInt32(res)
}

// SetColSize 设置列大小。
// API: SetColSize(Id As Long, Size As Long)
func (s *GuiSplit) SetColSize(id, size int32) error {
	err := utils.CallVoidMethod(s.comObj, "SetColSize", id, size)
	if err != nil {
		return fmt.Errorf("SetColSize failed: %v", err)
	}
	return nil
}

// SetRowSize 设置行大小。
// API: SetRowSize(Id As Long, Size As Long)
func (s *GuiSplit) SetRowSize(id, size int32) error {
	err := utils.CallVoidMethod(s.comObj, "SetRowSize", id, size)
	if err != nil {
		return fmt.Errorf("SetRowSize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiSplit 特有 (Properties - GuiSplit Specific)
// ============================================================

// FocusedHorizontalSash 获取焦点水平分割框索引（只读）。
// API: FocusedHorizontalSash (Read-only) As Long
func (s *GuiSplit) FocusedHorizontalSash() (int32, error) {
	return utils.GetInt32Property(s.comObj, "FocusedHorizontalSash")
}

// FocusedVerticalSash 获取焦点垂直分割框索引（只读）。
// API: FocusedVerticalSash (Read-only) As Long
func (s *GuiSplit) FocusedVerticalSash() (int32, error) {
	return utils.GetInt32Property(s.comObj, "FocusedVerticalSash")
}

// IsVertical 获取是否垂直分割（只读）。
// API: IsVertical (Read-only) As Long
func (s *GuiSplit) IsVertical() (int32, error) {
	return utils.GetInt32Property(s.comObj, "IsVertical")
}
