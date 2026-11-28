package sapgui

import (
	"fmt"
	"strings"
	"time"

	"sap-gui-mcp/utils"
)

type GuiComponent struct {
	comObj *utils.ComLocator
}

func (g *GuiComponent) init() error {
	manager := utils.GetComManager()

	if err := manager.Start(); err != nil {
		return fmt.Errorf("无法初始化 COM 管理器: %v", err)
	}

	// 这样 MCP 进程退出时不会导致 SAP GUI 会话断开
	g.comObj = utils.NewComLocatorByID("SAPGUI")
	return nil
}

// ContainerType 返回 GuiComponent 的 ContainerType 属性。
// API 中该属性为 Read-only Byte：TRUE 表示是容器（具有 Children），FALSE 表示非容器。
// 实现将 COM 值转为字符串，故返回 "0"（非容器）或 "1"（容器）；字母码 L/T/G/S/R/B/E/F 见 sapgui.ContainerType 常量，用于列表结构场景。
func (g *GuiComponent) ContainerType() (ContainerType, error) {
	isContainer, err := utils.GetBoolProperty(g.comObj, "ContainerType")
	if err != nil {
		return "", fmt.Errorf("read component ContainerType: %w", err)
	}
	if isContainer {
		return ContainerType("1"), nil
	}
	return ContainerType("0"), nil
}

func (g *GuiComponent) IsContainer() (bool, error) {
	containerType, err := g.ContainerType()
	return containerType == "1", err
}

// 对象 ID 是该对象的唯一文本标识符。它采用类似 URL 的格式化，从 GuiApplication 对象开始向下延伸到相应对象。
func (g *GuiComponent) Id() (string, error) {
	val, err := utils.GetStringProperty(g.comObj, "Id")
	if err != nil {
		return "", fmt.Errorf("read component Id: %w", err)
	}
	return val, nil
}

// 名称属性在处理仅访问 dynpro 字段的简单脚本时尤其有用。在这种情况下，可以通过字段的名称和类型信息找到字段，这比可能非常长的 id 更容易阅读。然而，不能保证在某个 dynpro 中不会有两个同名相同类型的对象。
func (g *GuiComponent) Name() (string, error) {
	val, err := utils.GetStringProperty(g.comObj, "Name")
	if err != nil {
		return "", fmt.Errorf("read component Name: %w", err)
	}
	return val, nil
}

// 对象的父节点在运行时层级中高一级。一个对象总是在其父的子集合中。
func (g *GuiComponent) Parent() *GuiComponent {
	res, err := utils.GetPropertyValue(g.comObj, "Parent")
	if err != nil {
		return nil
	}
	if res == nil {
		return nil
	}
	ref, ok := res.(*utils.ComLocator)
	if !ok {
		return nil
	}
	return &GuiComponent{
		comObj: newComLocatorFromCOMRef(ref),
	}
}

// GuiComponent 的类型信息可用于确定对象支持哪些属性和方法。类型字符串的值是从本文档中提取的类型名称。
func (g *GuiComponent) Type() string {
	val, err := utils.GetStringProperty(g.comObj, "Type")
	if err != nil {
		return ""
	}
	return val
}

// RawType returns the raw SAP GUI component type without subtype inference.
func (g *GuiComponent) RawType() string {
	return g.Type()
}

func (g *GuiComponent) isShellFamilyType(rawType string) bool {
	if rawType == "" {
		return false
	}
	if rawType == "GuiContainerShell" {
		return false
	}
	return strings.Contains(rawType, "Shell")
}

// ShellSubType returns the Shell.SubType property when the component belongs to the
// GuiShell family. This follows the SAP GUI scripting API, where a generic GuiShell
// can represent concrete controls such as GridView or Tree via SubType.
func (g *GuiComponent) ShellSubType() string {
	return g.readShellSubType(g.RawType())
}

// readShellSubType reads the Shell.SubType property given an already-resolved rawType,
// avoiding a redundant COM read of Type. Returns "" for non-shell-family components.
func (g *GuiComponent) readShellSubType(rawType string) string {
	if !g.isShellFamilyType(rawType) {
		return ""
	}

	res, err := utils.GetPropertyValue(g.comObj, "SubType")
	if err != nil || res == nil {
		return ""
	}
	return strings.TrimSpace(utils.VariantValueToString(res))
}

// EffectiveType resolves the most useful concrete type for callers.
// Example: a generic GuiShell with SubType=GridView should be treated as GuiGridView.
func (g *GuiComponent) EffectiveType() string {
	rawType := g.RawType()
	subType := g.readShellSubType(rawType)
	return effectiveTypeFor(rawType, subType)
}

// TypeInfo carries a component's type identity resolved in a single COM read pass:
// one read of Type plus (only for the shell family) one read of SubType.
type TypeInfo struct {
	RawType       string
	SubType       string
	EffectiveType string
	Err           error
}

// ResolveTypeInfo reads a component's type identity with the minimum number of COM
// round-trips: one Type read, plus one SubType read only for shell-family components.
// The derived EffectiveType reuses the pure helper effectiveTypeFor, so the derivation
// logic is identical to the individual Type()/ShellSubType()/EffectiveType() methods —
// only the number of COM reads changes. Hot paths such as buildGuiTree call this once
// per node instead of triggering 3–4 separate Type reads.
func (g *GuiComponent) ResolveTypeInfo() TypeInfo {
	rawType, err := utils.GetStringProperty(g.comObj, "Type")
	if err != nil {
		return TypeInfo{Err: fmt.Errorf("read component Type: %w", err)}
	}
	subType := g.readShellSubType(rawType)
	return TypeInfo{
		RawType:       rawType,
		SubType:       subType,
		EffectiveType: effectiveTypeFor(rawType, subType),
	}
}

func effectiveTypeFor(rawType, subType string) string {
	subType = strings.TrimSpace(subType)
	if subType == "" {
		return rawType
	}

	switch {
	case rawType == "GuiShell":
		switch {
		case subType == "GridView":
			return "GuiGridView"
		case strings.Contains(subType, "Tree"):
			return "GuiTree"
		case subType == "ApoGrid":
			return "GuiApoGrid"
		case subType == "TextEdit" || subType == "Textedit":
			return "GuiTextedit"
		case subType == "AbapEdit" || subType == "AbapEditor":
			return "GuiAbapEditor"
		}
	case strings.Contains(rawType, "Tree"):
		return "GuiTree"
	}

	return rawType
}

// 虽然Type属性是一个字符串值TypeAsNumber属性是一个长值，可以替代地用于标识对象的类型。它是为
// 在FindByIdEx等方法中性能更好。此属性的可能值取自GuiComponentType[第279页]枚举
func (g *GuiComponent) TypeAsNumber() int32 {
	val, err := utils.GetInt32Property(g.comObj, "TypeAsNumber")
	if err != nil {
		return 0
	}
	return val
}

// NewGuiComponent 直接返回初始化好的单例
func NewGuiComponent() (*GuiComponent, error) {
	component := &GuiComponent{}
	if err := component.init(); err != nil {
		return nil, err
	}
	return component, nil
}

// 设置 GuiComponent 的 COM 对象
func newGuiComponentFromCOMRef(ref *utils.ComLocator) *GuiComponent {
	if ref == nil {
		return nil
	}
	return &GuiComponent{comObj: ref}
}

func newComLocatorFromCOMRef(ref *utils.ComLocator) *utils.ComLocator {
	return ref
}

func (g *GuiComponent) SetRef(ref *utils.ComLocator) {
	g.comObj = ref
}

// GetComponentDispatch 返回底层的 COM dispatch 对象
func (g *GuiComponent) Ref() *utils.ComLocator {
	return g.comObj
}

// isType checks whether the component's Type() matches any of the expected types.
// Uses exact string matching against the full type name.
func (g *GuiComponent) isType(expectedTypes ...string) bool {
	typeInfo := g.ResolveTypeInfo()
	if typeInfo.Err != nil {
		return false
	}
	for _, expected := range expectedTypes {
		if typeInfo.RawType == expected || typeInfo.EffectiveType == expected {
			return true
		}
	}
	return false
}

// isTypeContaining checks whether the component's Type() contains any of the given substrings.
func (g *GuiComponent) isTypeContaining(substrings ...string) bool {
	typeInfo := g.ResolveTypeInfo()
	if typeInfo.Err != nil {
		return false
	}
	for _, sub := range substrings {
		if strings.Contains(typeInfo.RawType, sub) || strings.Contains(typeInfo.EffectiveType, sub) {
			return true
		}
	}
	return false
}

// AsGuiContainer 将当前组件转换为容器对象
// Returns nil if the component type does not contain "Container", "Window", or "Session".
func (g *GuiComponent) AsGuiContainer() *GuiContainer {
	if !g.isTypeContaining("Container", "Window", "Session") {
		return nil
	}
	return &GuiContainer{
		GuiComponent: *g,
	}
}

// AsGuiVComponent 将当前组件转换为可视化组件对象
// Returns nil if the component type is not a visual component.
// GuiVComponent is the base for most visual elements, so accept any type that isn't
// purely structural (Application, Connection).
func (g *GuiComponent) AsGuiVComponent() *GuiVComponent {
	if g.isType("GuiApplication", "GuiConnection") {
		return nil
	}
	return &GuiVComponent{
		GuiComponent: *g,
	}
}

// AsGuiVContainer 将当前组件转换为可视化容器对象
// Returns nil if the component is not a visual container type.
func (g *GuiComponent) AsGuiVContainer() *GuiVContainer {
	container := g.AsGuiContainer()
	if container == nil {
		return nil
	}
	return &GuiVContainer{
		GuiContainer: *container,
	}
}

// AsGuiSession 将当前组件转换为会话对象
// Returns nil if the component type is not "GuiSession".
func (g *GuiComponent) AsGuiSession() *GuiSession {
	if !g.isType("GuiSession") {
		return nil
	}
	guiContainer := g.AsGuiContainer()
	return &GuiSession{
		GuiContainer: *guiContainer,
	}
}

// AsGuiButton 将当前组件转换为按钮对象
// Returns nil if the component type is not "GuiButton".
func (g *GuiComponent) AsGuiButton() *GuiButton {
	if !g.isType("GuiButton") {
		return nil
	}
	return &GuiButton{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiTextField 将当前组件转换为文本字段对象
// Returns nil if the component type is not "GuiTextField".
func (g *GuiComponent) AsGuiTextField() *GuiTextField {
	if !g.isType("GuiTextField") {
		return nil
	}
	return &GuiTextField{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiCTextField 将当前组件转换为带 F4 帮助的文本字段对象
// Returns nil if the component type is not "GuiCTextField".
func (g *GuiComponent) AsGuiCTextField() *GuiCTextField {
	if !g.isType("GuiCTextField") {
		return nil
	}
	return &GuiCTextField{
		GuiTextField: GuiTextField{
			GuiVComponent: GuiVComponent{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiTableControl 将当前组件转换为表格控件对象
// Returns nil if the component type is not "GuiTableControl".
func (g *GuiComponent) AsGuiTableControl() *GuiTableControl {
	if !g.isType("GuiTableControl") {
		return nil
	}
	return &GuiTableControl{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiCheckBox 将当前组件转换为复选框对象
// Returns nil if the component type is not "GuiCheckBox".
func (g *GuiComponent) AsGuiCheckBox() *GuiCheckBox {
	if !g.isType("GuiCheckBox") {
		return nil
	}
	return &GuiCheckBox{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiComboBox 将当前组件转换为组合框对象
// Returns nil if the component type is not "GuiComboBox".
func (g *GuiComponent) AsGuiComboBox() *GuiComboBox {
	if !g.isType("GuiComboBox") {
		return nil
	}
	return &GuiComboBox{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiRadioButton 将当前组件转换为单选按钮对象
// Returns nil if the component type is not "GuiRadioButton".
func (g *GuiComponent) AsGuiRadioButton() *GuiRadioButton {
	if !g.isType("GuiRadioButton") {
		return nil
	}
	return &GuiRadioButton{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiPasswordField 将当前组件转换为密码字段对象
// Returns nil if the component type is not "GuiPasswordField".
func (g *GuiComponent) AsGuiPasswordField() *GuiPasswordField {
	if !g.isType("GuiPasswordField") {
		return nil
	}
	return &GuiPasswordField{
		GuiTextField: GuiTextField{
			GuiVComponent: GuiVComponent{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiOkCodeField 将当前组件转换为事务代码字段对象
// Returns nil if the component type is not "GuiOkCodeField".
func (g *GuiComponent) AsGuiOkCodeField() *GuiOkCodeField {
	if !g.isType("GuiOkCodeField") {
		return nil
	}
	return &GuiOkCodeField{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiLabel 将当前组件转换为标签对象
// Returns nil if the component type is not "GuiLabel".
func (g *GuiComponent) AsGuiLabel() *GuiLabel {
	if !g.isType("GuiLabel") {
		return nil
	}
	return &GuiLabel{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiMainWindow 将当前组件转换为主窗口对象
// Returns nil if the component type is not "GuiMainWindow".
func (g *GuiComponent) AsGuiMainWindow() *GuiMainWindow {
	if !g.isType("GuiMainWindow") {
		return nil
	}
	return &GuiMainWindow{
		GuiFrameWindow: GuiFrameWindow{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiModalWindow 将当前组件转换为模态窗口对象
// Returns nil if the component type is not "GuiModalWindow".
func (g *GuiComponent) AsGuiModalWindow() *GuiModalWindow {
	if !g.isType("GuiModalWindow") {
		return nil
	}
	return &GuiModalWindow{
		GuiFrameWindow: GuiFrameWindow{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiScrollbar 将当前组件转换为滚动条对象
// Returns nil if the component type is not "GuiScrollbar".
func (g *GuiComponent) AsGuiScrollbar() *GuiScrollbar {
	if !g.isType("GuiScrollbar") {
		return nil
	}
	return &GuiScrollbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiTabStrip 将当前组件转换为选项卡控件对象
// Returns nil if the component type is not "GuiTabStrip".
func (g *GuiComponent) AsGuiTabStrip() *GuiTabStrip {
	if !g.isType("GuiTabStrip") {
		return nil
	}
	return &GuiTabStrip{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiTab 将当前组件转换为选项卡对象
// Returns nil if the component type is not "GuiTab".
func (g *GuiComponent) AsGuiTab() *GuiTab {
	if !g.isType("GuiTab") {
		return nil
	}
	return &GuiTab{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiShell 将当前组件转换为 shell 对象
// Returns nil if the component type is not in the documented GuiShell family.
func (g *GuiComponent) AsGuiShell() *GuiShell {
	rawType := g.RawType()
	if !(g.isType("GuiShell") || g.isShellFamilyType(rawType)) {
		return nil
	}
	return &GuiShell{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiGridView 将当前组件转换为网格视图对象
// Returns nil if the component type is not "GuiGridView".
func (g *GuiComponent) AsGuiGridView() *GuiGridView {
	if !g.isType("GuiGridView") {
		return nil
	}
	return &GuiGridView{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiColorSelector 将当前组件转换为颜色选择器对象
// Returns nil if the component type is not "GuiColorSelector".
func (g *GuiComponent) AsGuiColorSelector() *GuiColorSelector {
	if !g.isType("GuiColorSelector") {
		return nil
	}
	return &GuiColorSelector{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiPicture 将当前组件转换为图片控件对象
// Returns nil if the component type is not "GuiPicture".
func (g *GuiComponent) AsGuiPicture() *GuiPicture {
	if !g.isType("GuiPicture") {
		return nil
	}
	return &GuiPicture{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiHTMLViewer 将当前组件转换为 HTML 查看器对象
// Returns nil if the component type is not "GuiHTMLViewer".
func (g *GuiComponent) AsGuiHTMLViewer() *GuiHTMLViewer {
	if !g.isType("GuiHTMLViewer") {
		return nil
	}
	return &GuiHTMLViewer{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiInputFieldControl 将当前组件转换为输入字段控件对象
// Returns nil if the component type is not "GuiInputFieldControl".
func (g *GuiComponent) AsGuiInputFieldControl() *GuiInputFieldControl {
	if !g.isType("GuiInputFieldControl") {
		return nil
	}
	return &GuiInputFieldControl{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiTextedit 将当前组件转换为多行文本编辑对象
// Returns nil if the component type is not "GuiTextedit".
func (g *GuiComponent) AsGuiTextedit() *GuiTextedit {
	if !g.isType("GuiTextedit") {
		return nil
	}
	return &GuiTextedit{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiUserArea 将当前组件转换为用户区域对象
// Returns nil if the component type is not "GuiUserArea".
func (g *GuiComponent) AsGuiUserArea() *GuiUserArea {
	if !g.isType("GuiUserArea") {
		return nil
	}
	return &GuiUserArea{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiTree 将当前组件转换为树形控件对象
// Returns nil if the component type is not "GuiTree".
func (g *GuiComponent) AsGuiTree() *GuiTree {
	if !g.isType("GuiTree") {
		return nil
	}
	return &GuiTree{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiToolbar 将当前组件转换为工具栏对象
// Returns nil if the component type is not "GuiToolbar".
func (g *GuiComponent) AsGuiToolbar() *GuiToolbar {
	if !g.isType("GuiToolbar") {
		return nil
	}
	return &GuiToolbar{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiMenubar 将当前组件转换为菜单栏对象
// Returns nil if the component type is not "GuiMenubar".
func (g *GuiComponent) AsGuiMenubar() *GuiMenubar {
	if !g.isType("GuiMenubar") {
		return nil
	}
	return &GuiMenubar{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiMenu 将当前组件转换为菜单项对象
// Returns nil if the component type is not "GuiMenu".
func (g *GuiComponent) AsGuiMenu() *GuiMenu {
	if !g.isType("GuiMenu") {
		return nil
	}
	return &GuiMenu{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiStatusbar 将当前组件转换为状态栏对象
// Returns nil if the component type is not "GuiStatusbar".
func (g *GuiComponent) AsGuiStatusbar() *GuiStatusbar {
	if !g.isType("GuiStatusbar") {
		return nil
	}
	return &GuiStatusbar{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiFrameWindow 将当前组件转换为框架窗口对象
func (g *GuiComponent) AsGuiFrameWindow() *GuiFrameWindow {
	if !g.isType("GuiFrameWindow", "GuiMainWindow", "GuiModalWindow") {
		return nil
	}
	return &GuiFrameWindow{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiCalendar 将当前组件转换为日历控件对象
// Returns nil if the component type is not "GuiCalendar".
func (g *GuiComponent) AsGuiCalendar() *GuiCalendar {
	if !g.isType("GuiCalendar") {
		return nil
	}
	return &GuiCalendar{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiAbapEditor 将当前组件转换为 ABAP 编辑器对象
// Returns nil if the component type is not "GuiAbapEditor".
func (g *GuiComponent) AsGuiAbapEditor() *GuiAbapEditor {
	if !g.isType("GuiAbapEditor") {
		return nil
	}
	return &GuiAbapEditor{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiTableColumn 将当前组件转换为表格列对象
// Returns nil if the component type is not "GuiTableColumn".
func (g *GuiComponent) AsGuiTableColumn() *GuiTableColumn {
	if !g.isType("GuiTableColumn") {
		return nil
	}
	return &GuiTableColumn{
		GuiComponentCollection: GuiComponentCollection{
			GuiComponent: *g,
		},
	}
}

// AsGuiComboBoxControl 将当前组件转换为组合框控件对象
// Returns nil if the component type is not "GuiComboBoxControl".
func (g *GuiComponent) AsGuiComboBoxControl() *GuiComboBoxControl {
	if !g.isType("GuiComboBoxControl") {
		return nil
	}
	return &GuiComboBoxControl{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiComboBoxEntry 将当前组件转换为组合框条目对象
// Returns nil if the component type is not "GuiComboBoxEntry".
func (g *GuiComponent) AsGuiComboBoxEntry() *GuiComboBoxEntry {
	if !g.isType("GuiComboBoxEntry") {
		return nil
	}
	return &GuiComboBoxEntry{
		GuiComponent: *g,
	}
}

// AsGuiContainerShell 将当前组件转换为容器Shell对象
// Returns nil if the component type is not "GuiContainerShell".
func (g *GuiComponent) AsGuiContainerShell() *GuiContainerShell {
	if !g.isType("GuiContainerShell") {
		return nil
	}
	return &GuiContainerShell{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiCustomControl 将当前组件转换为自定义控件对象
// Returns nil if the component type is not "GuiCustomControl".
func (g *GuiComponent) AsGuiCustomControl() *GuiCustomControl {
	if !g.isType("GuiCustomControl") {
		return nil
	}
	return &GuiCustomControl{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiDialogShell 将当前组件转换为对话框Shell对象
// Returns nil if the component type is not "GuiDialogShell".
func (g *GuiComponent) AsGuiDialogShell() *GuiDialogShell {
	if !g.isType("GuiDialogShell") {
		return nil
	}
	return &GuiDialogShell{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiSplitterContainer 将当前组件转换为分割容器对象
// Returns nil if the component type is not "GuiSplitterContainer".
func (g *GuiComponent) AsGuiSplitterContainer() *GuiSplitterContainer {
	if !g.isType("GuiSplitterContainer") {
		return nil
	}
	return &GuiSplitterContainer{
		GuiContainer: GuiContainer{
			GuiComponent: *g,
		},
	}
}

// AsGuiTableRow 将当前组件转换为表格行对象
// Returns nil if the component type is not "GuiTableRow".
func (g *GuiComponent) AsGuiTableRow() *GuiTableRow {
	if !g.isType("GuiTableRow") {
		return nil
	}
	return &GuiTableRow{
		GuiComponentCollection: GuiComponentCollection{
			GuiComponent: *g,
		},
	}
}

// AsGuiTitlebar 将当前组件转换为标题栏对象
// Returns nil if the component type is not "GuiTitlebar".
func (g *GuiComponent) AsGuiTitlebar() *GuiTitlebar {
	if !g.isType("GuiTitlebar") {
		return nil
	}
	return &GuiTitlebar{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiToolbarControl 将当前组件转换为工具栏控件对象
// Returns nil if the component type is not "GuiToolbarControl".
func (g *GuiComponent) AsGuiToolbarControl() *GuiToolbarControl {
	if !g.isType("GuiToolbarControl") {
		return nil
	}
	return &GuiToolbarControl{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiBarChart 将当前组件转换为条形图对象
// Returns nil if the component type is not "GuiBarChart".
func (g *GuiComponent) AsGuiBarChart() *GuiBarChart {
	if !g.isType("GuiBarChart") {
		return nil
	}
	return &GuiBarChart{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiBox 将当前组件转换为盒子/分组框对象
// Returns nil if the component type is not "GuiBox".
func (g *GuiComponent) AsGuiBox() *GuiBox {
	if !g.isType("GuiBox") {
		return nil
	}
	return &GuiBox{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiChart 将当前组件转换为图表对象
// Returns nil if the component type is not "GuiChart".
func (g *GuiComponent) AsGuiChart() *GuiChart {
	if !g.isType("GuiChart") {
		return nil
	}
	return &GuiChart{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiDockShell 将当前组件转换为停靠 Shell 对象
// Returns nil if the component type is not "GuiDockShell".
func (g *GuiComponent) AsGuiDockShell() *GuiDockShell {
	if !g.isType("GuiDockShell") {
		return nil
	}
	return &GuiDockShell{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiEAIViewer2D 将当前组件转换为 2D 图形查看器对象
// Returns nil if the component type is not "GuiEAIViewer2D".
func (g *GuiComponent) AsGuiEAIViewer2D() *GuiEAIViewer2D {
	if !g.isType("GuiEAIViewer2D") {
		return nil
	}
	return &GuiEAIViewer2D{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiEAIViewer3D 将当前组件转换为 3D 图形查看器对象
// Returns nil if the component type is not "GuiEAIViewer3D".
func (g *GuiComponent) AsGuiEAIViewer3D() *GuiEAIViewer3D {
	if !g.isType("GuiEAIViewer3D") {
		return nil
	}
	return &GuiEAIViewer3D{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiGOSShell 将当前组件转换为 GOS Shell 对象
// Returns nil if the component type is not "GuiGOSShell".
func (g *GuiComponent) AsGuiGOSShell() *GuiGOSShell {
	if !g.isType("GuiGOSShell") {
		return nil
	}
	return &GuiGOSShell{
		GuiVContainer: GuiVContainer{
			GuiContainer: GuiContainer{
				GuiComponent: *g,
			},
		},
	}
}

// AsGuiGraphAdapt 将当前组件转换为图形适配器对象
// Returns nil if the component type is not "GuiGraphAdapt".
func (g *GuiComponent) AsGuiGraphAdapt() *GuiGraphAdapt {
	if !g.isType("GuiGraphAdapt") {
		return nil
	}
	return &GuiGraphAdapt{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiMap 将当前组件转换为地图对象
// Returns nil if the component type is not "GuiMap".
func (g *GuiComponent) AsGuiMap() *GuiMap {
	if !g.isType("GuiMap") {
		return nil
	}
	return &GuiMap{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiNetChart 将当前组件转换为网络图表对象
// Returns nil if the component type is not "GuiNetChart".
func (g *GuiComponent) AsGuiNetChart() *GuiNetChart {
	if !g.isType("GuiNetChart") {
		return nil
	}
	return &GuiNetChart{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiSapChart 将当前组件转换为 SAP 图表对象
// Returns nil if the component type is not "GuiSapChart".
func (g *GuiComponent) AsGuiSapChart() *GuiSapChart {
	if !g.isType("GuiSapChart") {
		return nil
	}
	return &GuiSapChart{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiMessageWindow 将当前组件转换为消息窗口对象
// Returns nil if the component type is not "GuiMessageWindow".
func (g *GuiComponent) AsGuiMessageWindow() *GuiMessageWindow {
	if !g.isType("GuiMessageWindow") {
		return nil
	}
	return &GuiMessageWindow{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiOfficeIntegration 将当前组件转换为 Office 集成对象
// Returns nil if the component type is not "GuiOfficeIntegration".
func (g *GuiComponent) AsGuiOfficeIntegration() *GuiOfficeIntegration {
	if !g.isType("GuiOfficeIntegration") {
		return nil
	}
	return &GuiOfficeIntegration{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiSplit 将当前组件转换为分割控件对象
// Returns nil if the component type is not "GuiSplit".
func (g *GuiComponent) AsGuiSplit() *GuiSplit {
	if !g.isType("GuiSplit") {
		return nil
	}
	return &GuiSplit{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiStage 将当前组件转换为舞台控件对象
// Returns nil if the component type is not "GuiStage".
func (g *GuiComponent) AsGuiStage() *GuiStage {
	if !g.isType("GuiStage") {
		return nil
	}
	return &GuiStage{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *g,
				},
			},
		},
	}
}

// AsGuiStatusBarLink 将当前组件转换为状态栏链接对象
// Returns nil if the component type is not "GuiStatusBarLink".
func (g *GuiComponent) AsGuiStatusBarLink() *GuiStatusBarLink {
	if !g.isType("GuiStatusBarLink") {
		return nil
	}
	return &GuiStatusBarLink{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiStatusPane 将当前组件转换为状态栏面板对象
// Returns nil if the component type is not "GuiStatusPane".
func (g *GuiComponent) AsGuiStatusPane() *GuiStatusPane {
	if !g.isType("GuiStatusPane") {
		return nil
	}
	return &GuiStatusPane{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// AsGuiVHViewSwitch 将当前组件转换为视图切换对象
// Returns nil if the component type is not "GuiVHViewSwitch".
func (g *GuiComponent) AsGuiVHViewSwitch() *GuiVHViewSwitch {
	if !g.isType("GuiVHViewSwitch") {
		return nil
	}
	return &GuiVHViewSwitch{
		GuiVComponent: GuiVComponent{
			GuiComponent: *g,
		},
	}
}

// ToSpecificType 根据组件类型自动转换为相应的具体类型
// 返回 interface{}，调用者需要根据类型断言
// 使用工厂模式注册表实现，避免大型 switch-case 语句
func (g *GuiComponent) ToSpecificType() interface{} {
	componentType := g.Type()
	return CreateComponent(g, componentType)
}

// Release 释放 COM 对象引用
func (g *GuiComponent) Release() {
	g.comObj = nil
}

// ============ 全局初始化和清理函数 =============

// Init 初始化 SAP GUI COM 环境
// 这是推荐的初始化方式，会启动 COM 管理器并准备好所有 COM 操作
func Init(taskTimeout ...time.Duration) error {
	manager := utils.GetComManager()
	if len(taskTimeout) > 0 {
		manager.SetTaskTimeout(taskTimeout[0])
	}
	return manager.Start()
}
