package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiVContainer 是既是可视化对象又可以有子对象的对象接口。
// 暴露此接口的对象示例包括窗口、子屏幕、工具栏或有子对象的控件（如分割控件）。
// GuiVContainer extends GuiContainer and GuiVComponent。
// 参考 SAP GUI Scripting API 8.00 PL08 第 286 页。
// 注意：由于 Go 不支持多重继承，仅嵌入 GuiContainer，并在本类型上实现 GuiVComponent 的方法与属性。
type GuiVContainer struct {
	GuiContainer
}

// FindAllByName 查找所有匹配名称的对象
// 与 FindByName 不同，此方法返回所有匹配的对象作为一个集合
// 参数: name - 对象名称, typ - 对象类型（如 "GuiButton", "GuiTextField" 等）
func (v *GuiVContainer) FindAllByName(name string, typ string) (*GuiComponentCollection, error) {
	res, err := utils.CallMethodValue(v.GuiContainer.comObj, "FindAllByName", name, typ)
	if err != nil {
		return nil, fmt.Errorf("FindAllByName failed for '%s' type '%s': %v", name, typ, err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindAllByName result is not ComLocator")
	}
	return newGuiComponentCollectionFromCOMRef(dispatch), nil
}

// FindAllByNameEx 使用类型ID查找所有匹配名称的对象
// 此方法与 FindAllByName 类似，但接受来自 GuiComponentType 枚举的长整型类型参数
func (v *GuiVContainer) FindAllByNameEx(name string, typ int32) (*GuiComponentCollection, error) {
	res, err := utils.CallMethodValue(v.GuiContainer.comObj, "FindAllByNameEx", name, typ)
	if err != nil {
		return nil, fmt.Errorf("FindAllByNameEx failed for '%s' type %d: %v", name, typ, err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindAllByNameEx result is not ComLocator")
	}
	return newGuiComponentCollectionFromCOMRef(dispatch), nil
}

// FindByName 通过名称和类型查找对象，返回第一个匹配的组件。
// API 规定 FindByName(Name As String, Type As String) 两个参数均必填；未传 typ 时以空字符串调用 COM。
// 与 FindById 不同，不保证唯一结果。对 dynpro 对象有意义，因多数其他对象无有意义的名称。
func (v *GuiVContainer) FindByName(name string, typ ...interface{}) (*GuiComponent, error) {
	args := []interface{}{name}
	typeStr := ""
	if len(typ) > 0 {
		switch t := typ[0].(type) {
		case string:
			typeStr = t
		default:
			typeStr = fmt.Sprint(t)
		}
	}
	args = append(args, typeStr)
	res, err := utils.CallMethodValue(v.GuiContainer.comObj, "FindByName", args...)
	if err != nil {
		return nil, fmt.Errorf("FindByName failed for '%s': %v", name, err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByName result is not ComLocator")
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// FindByNameEx 使用类型ID通过名称查找对象
// 此方法与 FindByName 类似，但接受来自 GuiComponentType 枚举的长整型类型参数
func (v *GuiVContainer) FindByNameEx(name string, typ int32) (*GuiComponent, error) {
	res, err := utils.CallMethodValue(v.GuiContainer.comObj, "FindByNameEx", name, typ)
	if err != nil {
		return nil, fmt.Errorf("FindByNameEx failed for '%s' type %d: %v", name, typ, err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByNameEx result is not ComLocator")
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// --- GuiVComponent 方法 (GuiVContainer 继承自 GuiVComponent) ---

// DumpState 转储对象的状态
func (v *GuiVContainer) DumpState(innerObject string) (*GuiCollection, error) {
	res, err := utils.CallMethodValue(v.comObj, "DumpState", innerObject)
	if err != nil {
		return nil, fmt.Errorf("DumpState failed: %v", err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("DumpState result is not ComLocator")
	}
	return newGuiCollectionFromCOMRef(dispatch), nil
}

// SetFocus 将焦点设置到对象上
func (v *GuiVContainer) SetFocus() error {
	err := utils.CallVoidMethod(v.comObj, "SetFocus")
	if err != nil {
		return fmt.Errorf("SetFocus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件
func (v *GuiVContainer) Visualize(on bool, innerObject ...interface{}) (bool, error) {
	args := []interface{}{on}
	if len(innerObject) > 0 {
		args = append(args, innerObject[0])
	}
	res, err := utils.CallMethodValue(v.comObj, "Visualize", args...)
	if err != nil {
		return false, fmt.Errorf("Visualize failed: %v", err)
	}
	return utils.ToBool(res)
}

// AccLabelCollection 获取可访问性标签集合
func (v *GuiVContainer) AccLabelCollection() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(v.comObj, "AccLabelCollection")
	if err != nil {
		return nil, fmt.Errorf("get AccLabelCollection failed: %v", err)
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("AccLabelCollection result is not ComLocator")
	}
	return newGuiComponentCollectionFromCOMRef(dispatch), nil
}

// AccText 获取可访问性附加文本
func (v *GuiVContainer) AccText() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccText")
}

// AccTextOnRequest 获取可访问性请求时的附加文本
func (v *GuiVContainer) AccTextOnRequest() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccTextOnRequest")
}

// AccTooltip 获取可访问性工具提示文本
func (v *GuiVContainer) AccTooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccTooltip")
}

// Changeable 获取对象是否可更改
func (v *GuiVContainer) Changeable() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "Changeable")
}

// DefaultTooltip 获取默认工具提示
func (v *GuiVContainer) DefaultTooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "DefaultTooltip")
}

// Height 获取组件高度（像素）
func (v *GuiVContainer) VContainerHeight() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Height")
}

// IconName 获取图标名称
func (v *GuiVContainer) IconName() (string, error) {
	return utils.GetStringProperty(v.comObj, "IconName")
}

// IsSymbolFont 获取组件文本是否使用 SAP 符号字体显示
func (v *GuiVContainer) IsSymbolFont() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "IsSymbolFont")
}

// Left 获取元素的左位置（屏幕坐标）
func (v *GuiVContainer) VContainerLeft() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Left")
}

// Modified 获取对象是否已修改
func (v *GuiVContainer) Modified() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "Modified")
}

// SetModified 设置对象的修改状态
func (v *GuiVContainer) SetModified(modified bool) error {
	err := utils.PutVoidProperty(v.comObj, "Modified", modified)
	return err
}

// ParentFrame 获取父框架
func (v *GuiVContainer) ParentFrame() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(v.comObj, "ParentFrame")
	if err != nil {
		return nil, fmt.Errorf("get ParentFrame failed: %v", err)
	}
	if res == nil {
		return nil, nil
	}
	ref, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(ref)}, nil
}

// ScreenLeft 获取组件的 X 位置（屏幕坐标）
func (v *GuiVContainer) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(v.comObj, "ScreenLeft")
}

// ScreenTop 获取组件的 Y 位置（屏幕坐标）
func (v *GuiVContainer) ScreenTop() (int32, error) {
	return utils.GetInt32Property(v.comObj, "ScreenTop")
}

// Text 获取/设置文本
func (v *GuiVContainer) VContainerText() (string, error) {
	return utils.GetStringProperty(v.comObj, "Text")
}

// SetText 设置文本
func (v *GuiVContainer) SetVContainerText(text string) error {
	err := utils.PutVoidProperty(v.comObj, "Text", text)
	return err
}

// Tooltip 获取工具提示
func (v *GuiVContainer) Tooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "Tooltip")
}

// Top 获取元素的顶部坐标（屏幕坐标）
func (v *GuiVContainer) VContainerTop() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Top")
}

// Width 获取组件宽度（像素）
func (v *GuiVContainer) VContainerWidth() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Width")
}
