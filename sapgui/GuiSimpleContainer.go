package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiSimpleContainer 表示非滚动子屏幕容器。
// GuiSimpleContainer extends GuiVContainer.
// API: GuiSimpleContainer Object.
type GuiSimpleContainer struct {
	GuiVContainer
}

// GetListProperty 返回 ABAP 列表可访问性属性。
// API: Public Function GetListProperty(Property As String) As String
func (c *GuiSimpleContainer) GetListProperty(property string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetListProperty", property)
	if err != nil {
		return "", fmt.Errorf("GetListProperty failed: %w", err)
	}
	return utils.VariantValueToString(res), nil
}

// GetListPropertyNonRec 返回当前容器本身设置的 ABAP 列表可访问性属性，不递归继承父级属性。
// API: Public Function GetListPropertyNonRec(Property As String) As String
func (c *GuiSimpleContainer) GetListPropertyNonRec(property string) (string, error) {
	res, err := utils.CallMethodValue(c.comObj, "GetListPropertyNonRec", property)
	if err != nil {
		return "", fmt.Errorf("GetListPropertyNonRec failed: %w", err)
	}
	return utils.VariantValueToString(res), nil
}

// IsListElement 返回该容器是否位于 ABAP List 而不是 dynpro 屏幕上。
// API: Public Property IsListElement As Byte
func (c *GuiSimpleContainer) IsListElement() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsListElement")
}

// IsStepLoop 返回该容器是否为 step loop 容器。
// API: Public Property IsStepLoop As Byte
func (c *GuiSimpleContainer) IsStepLoop() (bool, error) {
	return utils.GetBoolProperty(c.comObj, "IsStepLoop")
}

// IsStepLoopInTableStructure 返回 step loop 是否具有每行相同列数的表格结构。
// API: Public Property IsStepLoopInTableStructure As Long
func (c *GuiSimpleContainer) IsStepLoopInTableStructure() (int32, error) {
	return utils.GetInt32Property(c.comObj, "IsStepLoopInTableStructure")
}

// LoopColCount 返回 step loop 中的列数。
// API: Public Property LoopColCount As Long
func (c *GuiSimpleContainer) LoopColCount() (int32, error) {
	return utils.GetInt32Property(c.comObj, "LoopColCount")
}

// LoopCurrentCol 返回 step loop 的当前列号。
// API: Public Property LoopCurrentCol As Long
func (c *GuiSimpleContainer) LoopCurrentCol() (int32, error) {
	return utils.GetInt32Property(c.comObj, "LoopCurrentCol")
}

// LoopCurrentColCount 返回 step loop 当前行中的列数。
// API: Public Property LoopCurrentColCount As Long
func (c *GuiSimpleContainer) LoopCurrentColCount() (int32, error) {
	return utils.GetInt32Property(c.comObj, "LoopCurrentColCount")
}

// LoopCurrentRow 返回 step loop 的当前行号。
// API: Public Property LoopCurrentRow As Long
func (c *GuiSimpleContainer) LoopCurrentRow() (int32, error) {
	return utils.GetInt32Property(c.comObj, "LoopCurrentRow")
}

// LoopRowCount 返回 step loop 中的行数。
// API: Public Property LoopRowCount As Long
func (c *GuiSimpleContainer) LoopRowCount() (int32, error) {
	return utils.GetInt32Property(c.comObj, "LoopRowCount")
}
