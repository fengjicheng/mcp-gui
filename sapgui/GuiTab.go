package sapgui

import (
	"sap-gui-mcp/utils"
)

// GuiTab 表示 SAP GUI 选项卡控件中的单个选项卡
// GuiTab extends GuiVContainer Object [page 230]
// 类型前缀: tabp，名称为选项卡按钮 ID（来自 SAP 数据字典）
// 参考 SAP GUI Scripting API 8.00 PL08 第 230 页
type GuiTab struct {
	GuiVContainer
}

// NewGuiTabFromComponent 将 GuiComponent 转换为 GuiTab
func NewGuiTabFromComponent(comp *GuiComponent) *GuiTab {
	return &GuiTab{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *comp,
			},
		},
	}
}

// newGuitabFromCOMRef 从底层的 IDispatch 创建 GuiTab
func newGuitabFromCOMRef(dispatch *utils.ComLocator) *GuiTab {
	return &GuiTab{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: GuiComponent{
					comObj: newComLocatorFromCOMRef(dispatch),
				},
			},
		},
	}
}

// ============================================================
// 方法 - GuiTab 特有
// ============================================================

// ScrollToLeft 将选项卡滚动到左侧显示
// API: ScrollToLeft
func (t *GuiTab) ScrollToLeft() error {
	err := utils.CallVoidMethod(t.comObj, "ScrollToLeft")
	if err != nil {
		return err
	}
	return nil
}

// Select 选择此选项卡
// API: Select
// 注意：更改选项卡选择可能导致服务器通信
func (t *GuiTab) Select() error {
	err := utils.CallVoidMethod(t.comObj, "Select")
	if err != nil {
		return err
	}
	return nil
}

// ============================================================
// 属性 - GuiVComponent 继承的属性
// 这些属性在 GuiVComponent 中已实现，GuiTab 直接继承使用
// ============================================================

// Text 获取选项卡的显示文本
// API: Text (Read-only) As String
func (t *GuiTab) Text() (string, error) {
	return utils.GetStringProperty(t.comObj, "Text")
}

// Tooltip 获取选项卡的工具提示文本
// API: Tooltip (Read-only) As String
func (t *GuiTab) Tooltip() (string, error) {
	return utils.GetStringProperty(t.comObj, "Tooltip")
}

// DefaultTooltip 获取默认工具提示
// API: DefaultTooltip (Read-only) As String
func (t *GuiTab) DefaultTooltip() (string, error) {
	return utils.GetStringProperty(t.comObj, "DefaultTooltip")
}

// IconName 获取图标名称
// API: IconName (Read-only) As String
func (t *GuiTab) IconName() (string, error) {
	return utils.GetStringProperty(t.comObj, "IconName")
}

// Height 获取高度
// API: Height (Read-only) As Long
func (t *GuiTab) Height() (int32, error) {
	return utils.GetInt32Property(t.comObj, "Height")
}

// Width 获取宽度
// API: Width (Read-only) As Long
func (t *GuiTab) Width() (int32, error) {
	return utils.GetInt32Property(t.comObj, "Width")
}

// Left 获取左边位置
// API: Left (Read-only) As Long
func (t *GuiTab) Left() (int32, error) {
	return utils.GetInt32Property(t.comObj, "Left")
}

// Top 获取顶边位置
// API: Top (Read-only) As Long
func (t *GuiTab) Top() (int32, error) {
	return utils.GetInt32Property(t.comObj, "Top")
}

// ScreenLeft 获取屏幕左边位置
// API: ScreenLeft (Read-only) As Long
func (t *GuiTab) ScreenLeft() (int32, error) {
	return utils.GetInt32Property(t.comObj, "ScreenLeft")
}

// ScreenTop 获取屏幕顶边位置
// API: ScreenTop (Read-only) As Long
func (t *GuiTab) ScreenTop() (int32, error) {
	return utils.GetInt32Property(t.comObj, "ScreenTop")
}

// Modified 检查是否已修改
// API: Modified (Read-only) As Byte
func (t *GuiTab) Modified() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "Modified")
}

// Changeable 检查是否可更改
// API: Changeable (Read-only) As Byte
func (t *GuiTab) Changeable() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "Changeable")
}

// IsSymbolFont 检查是否使用符号字体
// API: IsSymbolFont (Read-only) As Byte
func (t *GuiTab) IsSymbolFont() (bool, error) {
	return utils.GetBoolProperty(t.comObj, "IsSymbolFont")
}

// AccText 获取可访问性文本
// API: AccText (Read-only) As String
func (t *GuiTab) AccText() (string, error) {
	return utils.GetStringProperty(t.comObj, "AccText")
}

// AccTextOnRequest 获取按需可访问性文本
// API: AccTextOnRequest (Read-only) As String
func (t *GuiTab) AccTextOnRequest() (string, error) {
	return utils.GetStringProperty(t.comObj, "AccTextOnRequest")
}

// AccTooltip 获取可访问性工具提示
// API: AccTooltip (Read-only) As String
func (t *GuiTab) AccTooltip() (string, error) {
	return utils.GetStringProperty(t.comObj, "AccTooltip")
}

// ParentFrame 获取父框架
// API: ParentFrame (Read-only) As GuiComponent
func (t *GuiTab) ParentFrame() (*GuiComponent, error) {
	res, err := utils.GetPropertyValue(t.comObj, "ParentFrame")
	if err != nil {
		return nil, err
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok || dispatch == nil {
		return nil, nil
	}
	return &GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)}, nil
}

// ContainerType 获取容器类型
// API: ContainerType (Read-only) As String
func (t *GuiTab) ContainerType() (string, error) {
	return utils.GetStringProperty(t.comObj, "ContainerType")
}

// Children 获取子元素集合
// API: Children (Read-only) As GuiComponentCollection
func (t *GuiTab) Children() (*GuiComponentCollection, error) {
	res, err := utils.GetPropertyValue(t.comObj, "Children")
	if err != nil {
		return nil, err
	}
	dispatch, ok := res.(*utils.ComLocator)
	if !ok || dispatch == nil {
		return nil, nil
	}
	return newGuiComponentCollectionFromCOMRef(dispatch), nil
}
