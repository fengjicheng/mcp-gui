package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiComboBoxEntry 下拉框条目
// 描述: GuiComboBox Entries 集合的成员类型
// 注意: 这个对象只有三个简单属性：Key、Value 和 Pos
type GuiComboBoxEntry struct {
	GuiComponent
}

// Key 获取下拉框条目的键值
func (e *GuiComboBoxEntry) Key() string {
	key, _ := utils.GetStringProperty(e.comObj, "Key")
	return key
}

// Pos 获取下拉框条目的位置（从1开始）
func (e *GuiComboBoxEntry) Pos() int32 {
	pos, _ := utils.GetInt32Property(e.comObj, "Pos")
	return pos
}

// Value 获取下拉框条目的值
func (e *GuiComboBoxEntry) Value() string {
	val, _ := utils.GetStringProperty(e.comObj, "Value")
	return val
}
