package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiVComponent 是所有可视化对象暴露的接口，如窗口、按钮、文本字段等。
// 与 GuiComponent 一样为抽象接口；支持 GuiVComponent 的对象同时暴露 GuiComponent。
// GuiVComponent extends GuiComponent Object [page 82]。
// 参考 SAP GUI Scripting API 8.00 PL08 第 281 页。
type GuiVComponent struct {
	GuiComponent
}

func NewGuiVComponentFromComponent(component *GuiComponent) *GuiVComponent {
	if component == nil {
		return nil
	}
	return &GuiVComponent{GuiComponent: *component}
}

// --- Methods ---

// DumpState 转储对象的状态
// innerObject 参数可用于指定要为哪个内部对象转储数据
// 返回 GuiCollection 类型的层次结构，深度为三级
func (v *GuiVComponent) DumpState(innerObject string) (*GuiCollection, error) {
	res, err := utils.CallMethodValue(v.comObj, "DumpState", innerObject)
	if err != nil {
		return nil, fmt.Errorf("DumpState failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("DumpState result is not a ComLocator")
	}
	return newGuiCollectionFromCOMRef(locator), nil
}

// SetFocus 将焦点设置到对象上
// 如果用户与 SAP GUI 交互，当与新对象交互时，焦点会移动
// 但通过脚本组件与对象交互不会改变焦点
func (v *GuiVComponent) SetFocus() error {
	err := utils.CallVoidMethod(v.comObj, "SetFocus")
	if err != nil {
		return fmt.Errorf("SetFocus failed: %v", err)
	}
	return nil
}

// Visualize 可视化组件
// 如果 on 为 true，则在指定组件周围显示红色边框；如果为 false，则移除边框
// 某些组件（如 GuiCtrlGridView）支持在内层对象（如单元格）周围显示边框
// innerObject 参数的格式与 dumpState 方法相同
func (v *GuiVComponent) Visualize(on bool, innerObject ...interface{}) (bool, error) {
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

// --- Properties ---

// AccLabelCollection 获取可访问性标签集合
// 集合包含在 ABAP Screen Painter 中分配给此控件的 GuiLabel 对象
func (v *GuiVComponent) AccLabelCollection() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(v.comObj, "AccLabelCollection")
	if err != nil {
		return nil, fmt.Errorf("get AccLabelCollection failed: %v", err)
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("AccLabelCollection result is not a ComLocator")
	}
	return newGuiComponentCollectionFromCOMRef(locator), nil
}

// AccText 获取可访问性附加文本
func (v *GuiVComponent) AccText() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccText")
}

// AccTextOnRequest 获取可访问性请求时的附加文本
func (v *GuiVComponent) AccTextOnRequest() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccTextOnRequest")
}

// AccTooltip 获取可访问性工具提示文本
func (v *GuiVComponent) AccTooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "AccTooltip")
}

// Changeable 获取对象是否可更改
// 如果对象既不禁用也不只读，则可更改
func (v *GuiVComponent) Changeable() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "Changeable")
}

// DefaultTooltip 获取默认工具提示
// 工具提示文本是从数据字典中为给定屏幕元素类型定义的短文本生成的
func (v *GuiVComponent) DefaultTooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "DefaultTooltip")
}

// Height 获取组件高度（像素）
func (v *GuiVComponent) Height() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Height")
}

// IconName 获取图标名称
// 如果对象被分配了图标，则此属性是图标的名称，否则为空字符串
func (v *GuiVComponent) IconName() (string, error) {
	return utils.GetStringProperty(v.comObj, "IconName")
}

// IsSymbolFont 获取组件文本是否使用 SAP 符号字体显示
func (v *GuiVComponent) IsSymbolFont() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "IsSymbolFont")
}

// Left 获取元素的左位置（屏幕坐标）
func (v *GuiVComponent) Left() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Left")
}

// Modified 获取对象是否已修改
// 如果用户更改了对象的状态且此更改尚未发送到 SAP 系统，则对象已修改
func (v *GuiVComponent) Modified() (bool, error) {
	return utils.GetBoolProperty(v.comObj, "Modified")
}

// SetModified 设置对象的修改状态
func (v *GuiVComponent) SetModified(modified bool) error {
	err := utils.PutVoidProperty(v.comObj, "Modified", modified)
	return err
}

// ParentFrame 获取父框架
// 如果控件由 Frame 对象托管，则此属性的值就是该框架，否则为 NULL
func (v *GuiVComponent) ParentFrame() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(v.comObj, "ParentFrame")
	if err != nil {
		return nil, fmt.Errorf("get ParentFrame failed: %v", err)
	}
	if res == nil {
		return nil, nil
	}
	locator, ok := res.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("ParentFrame result is not a ComLocator")
	}
	return &GuiComponent{comObj: locator}, nil
}

// ScreenLeft 获取组件的 X 位置（屏幕坐标）
func (v *GuiVComponent) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(v.comObj, "ScreenLeft")
}

// ScreenTop 获取组件的 Y 位置（屏幕坐标）
func (v *GuiVComponent) ScreenTop() (int32, error) {
	return utils.GetInt32Property(v.comObj, "ScreenTop")
}

// Text 获取/设置文本
// 此属性的值很大程度上取决于调用它的对象类型
// 对于文本字段或菜单项显而易见，但对于工具栏按钮此属性为空，对于 shell 则是类 ID
func (v *GuiVComponent) Text() (string, error) {
	return utils.GetStringProperty(v.comObj, "Text")
}

// SetText 设置文本
// 注意：可以读取标签的 text 属性，但不能更改它；而密码字段只能设置 text 属性，不能读取
func (v *GuiVComponent) SetText(text string) error {
	err := utils.PutVoidProperty(v.comObj, "Text", text)
	return err
}

// Tooltip 获取工具提示
// 工具提示包含旨在帮助用户理解给定文本字段或按钮含义的文本
func (v *GuiVComponent) Tooltip() (string, error) {
	return utils.GetStringProperty(v.comObj, "Tooltip")
}

// Top 获取元素的顶部坐标（屏幕坐标）
func (v *GuiVComponent) Top() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Top")
}

// Width 获取组件宽度（像素）
func (v *GuiVComponent) Width() (int32, error) {
	return utils.GetInt32Property(v.comObj, "Width")
}
