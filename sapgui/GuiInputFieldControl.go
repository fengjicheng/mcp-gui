package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiInputFieldControl 表示 SAP GUI 中的输入字段控件
// GuiInputFieldControl extends the GuiVContainer Object [page 286]
// 类型前缀: ifc
// 参考 SAP GUI Scripting API 8.00 PL08 第 137 页
type GuiInputFieldControl struct {
	GuiShell
}

// ============================================================
// 方法 (Methods)
// ============================================================

// Submit 提交输入到应用程序
// API: Submit()
func (i *GuiInputFieldControl) Submit() error {
	err := utils.CallVoidMethod(i.comObj, "Submit")
	if err != nil {
		return fmt.Errorf("submit failed: %v", err)
	}
	return nil
}

// SetFocus 将焦点设置到输入字段控件。继承自 GuiVComponent。
// API: SetFocus()
func (i *GuiInputFieldControl) SetFocus() error {
	err := utils.CallVoidMethod(i.comObj, "SetFocus")
	if err != nil {
		return fmt.Errorf("set focus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件（用于调试）。继承自 GuiVComponent。
// API: Visualize(On As Boolean, [InnerObject]) As Byte
func (i *GuiInputFieldControl) Visualize(on bool, innerObject ...string) error {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	err := utils.CallVoidMethod(i.comObj, "Visualize", args...)
	if err != nil {
		return fmt.Errorf("visualize failed: %v", err)
	}
	return nil
}

// ============================================================
// 属性 - GuiInputFieldControl 特有 (Properties)
// ============================================================

// Text 获取或设置输入字段的文本内容
// API: Text (Read-write) As String
func (i *GuiInputFieldControl) Text() (string, error) {
	return utils.GetStringProperty(i.comObj, "Text")
}

// SetText 设置输入字段的文本内容
// API: Text (Read-write) As String
func (i *GuiInputFieldControl) SetText(text string) error {
	err := utils.PutVoidProperty(i.comObj, "Text", text)
	if err != nil {
		return fmt.Errorf("set text failed: %v", err)
	}
	return nil
}

// ButtonTooltip 获取提交/查找按钮的工具提示文本
// API: ButtonTooltip (Read-only) As String
func (i *GuiInputFieldControl) ButtonTooltip() (string, error) {
	return utils.GetStringProperty(i.comObj, "ButtonTooltip")
}

// FindButtonActivated 检查当前焦点是否在查找按钮上
// API: FindButtonActivated (Read-only) As Boolean
func (i *GuiInputFieldControl) FindButtonActivated() (bool, error) {
	return utils.GetBoolProperty(i.comObj, "FindButtonActivated")
}

// HistoryCurEntry 获取历史下拉列表框中当前焦点项的文本
// 如果历史列表框关闭，则为空字符串
// API: HistoryCurEntry (Read-only) As String
func (i *GuiInputFieldControl) HistoryCurEntry() (string, error) {
	return utils.GetStringProperty(i.comObj, "HistoryCurEntry")
}

// HistoryCurIndex 获取历史下拉列表框中当前焦点项的索引
// 如果历史列表框关闭，则为 -1
// API: HistoryCurIndex (Read-only) As Long
func (i *GuiInputFieldControl) HistoryCurIndex() (int, error) {
	res, err := utils.GetPropertyValue(i.comObj, "HistoryCurIndex")
	if err != nil {
		return -1, fmt.Errorf("get history cur index failed: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return -1, fmt.Errorf("history cur index type invalid: %T", res)
	}

	return int(val), nil
}

// HistoryIsActive 检查历史列表框是否当前已打开
// API: HistoryIsActive (Read-only) As Byte
func (i *GuiInputFieldControl) HistoryIsActive() (bool, error) {
	return utils.GetBoolProperty(i.comObj, "HistoryIsActive")
}

// HistoryList 获取本地历史列表框中的条目集合
// API: HistoryList (Read-only) As GuiCollection
func (i *GuiInputFieldControl) HistoryList() (*GuiCollection, error) {
	return NewGuiCollectionFromRef(utils.NewComLocatorProperty(i.comObj, "HistoryList")), nil
}

// LabelText 获取属于输入字段的标签文本
// API: LabelText (Read-only) As String
func (i *GuiInputFieldControl) LabelText() (string, error) {
	return utils.GetStringProperty(i.comObj, "LabelText")
}

// PromptText 获取在空输入字段中显示的提示文本
// 如果应用程序分配了提示文本，则返回该文本
// API: PromptText (Read-only) As String
func (i *GuiInputFieldControl) PromptText() (string, error) {
	return utils.GetStringProperty(i.comObj, "PromptText")
}

// ============================================================
// 便捷方法 (Convenience Methods)
// ============================================================

// Clear 清空输入字段
func (i *GuiInputFieldControl) Clear() error {
	return i.SetText("")
}

// IsReadOnly 检查输入字段是否为只读
func (i *GuiInputFieldControl) IsReadOnly() (bool, error) {
	changeable, err := i.Changeable()
	if err != nil {
		return false, err
	}
	return !changeable, nil
}

// IsEnabled 检查是否可更改
func (i *GuiInputFieldControl) IsEnabled() (bool, error) {
	return i.Changeable()
}
