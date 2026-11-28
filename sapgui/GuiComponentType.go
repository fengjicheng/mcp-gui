package sapgui

// GuiComponentType 定义了 GUI 组件的类型标识符
type GuiComponentType int

const (
	GuiUnknownType             GuiComponentType = -1
	TypeGuiComponent           GuiComponentType = 0
	GuiVComponentType          GuiComponentType = 1
	GuiVContainerType          GuiComponentType = 2
	GuiConnectionType          GuiComponentType = 11
	GuiSessionType             GuiComponentType = 12
	GuiApplicationType         GuiComponentType = 10
	GuiFrameWindowType         GuiComponentType = 20
	GuiMainWindowType          GuiComponentType = 21
	GuiModalWindowType         GuiComponentType = 22
	GuiMessageWindowType       GuiComponentType = 23
	GuiLabelType               GuiComponentType = 30
	GuiTextFieldType           GuiComponentType = 31
	GuiCTextFieldType          GuiComponentType = 32
	GuiPasswordFieldType       GuiComponentType = 33
	GuiComboBoxType            GuiComponentType = 34
	GuiOkCodeFieldType         GuiComponentType = 35
	GuiButtonType              GuiComponentType = 40
	GuiRadioButtonType         GuiComponentType = 41
	GuiCheckBoxType            GuiComponentType = 42
	GuiStatusPaneType          GuiComponentType = 43
	GuiCustomControlType       GuiComponentType = 50
	GuiContainerShellType      GuiComponentType = 51
	GuiBoxType                 GuiComponentType = 62
	GuiContainerType           GuiComponentType = 70
	GuiSimpleContainerType     GuiComponentType = 71
	GuiScrollContainerType     GuiComponentType = 72
	GuiListContainerType       GuiComponentType = 73
	GuiUserAreaType            GuiComponentType = 74
	GuiSplitterContainerType   GuiComponentType = 75
	GuiTableControlType        GuiComponentType = 80
	GuiTableColumnType         GuiComponentType = 81
	GuiTableRowType            GuiComponentType = 82
	GuiTabStripType            GuiComponentType = 90
	GuiTabType                 GuiComponentType = 91
	TypeGuiScrollbar           GuiComponentType = 100
	GuiToolbarType             GuiComponentType = 101
	GuiTitlebarType            GuiComponentType = 102
	GuiStatusbarType           GuiComponentType = 103
	GuiMenuType                GuiComponentType = 110
	GuiMenubarType             GuiComponentType = 111
	GuiCollectionType          GuiComponentType = 120
	GuiSessionInfoType         GuiComponentType = 121
	GuiShellType               GuiComponentType = 122
	GuiGOSShellType            GuiComponentType = 123
	GuiSplitterShellType       GuiComponentType = 124
	GuiDialogShellType         GuiComponentType = 125
	GuiDockShellType           GuiComponentType = 126
	GuiComponentCollectionType GuiComponentType = 128
	GuiVHViewSwitchType        GuiComponentType = 129
	GuiStatusBarLinkType       GuiComponentType = 130
)

func (g GuiComponentType) String() string {
	switch g {
	case GuiUnknownType:
		return "GuiUnknown"
	case TypeGuiComponent:
		return "GuiComponent"
	case GuiVComponentType:
		return "GuiVComponent"
	case GuiVContainerType:
		return "GuiVContainer"
	case GuiConnectionType:
		return "GuiConnection"
	case GuiSessionType:
		return "GuiSession"
	case GuiApplicationType:
		return "GuiApplication"
	case GuiFrameWindowType:
		return "GuiFrameWindow"
	case GuiMainWindowType:
		return "GuiMainWindow"
	case GuiModalWindowType:
		return "GuiModalWindow"
	case GuiMessageWindowType:
		return "GuiMessageWindow"
	case GuiLabelType:
		return "GuiLabel"
	case GuiTextFieldType:
		return "GuiTextField"
	case GuiCTextFieldType:
		return "GuiCTextField"
	case GuiPasswordFieldType:
		return "GuiPasswordField"
	case GuiComboBoxType:
		return "GuiComboBox"
	case GuiOkCodeFieldType:
		return "GuiOkCodeField"
	case GuiButtonType:
		return "GuiButton"
	case GuiRadioButtonType:
		return "GuiRadioButton"
	case GuiCheckBoxType:
		return "GuiCheckBox"
	case GuiStatusPaneType:
		return "GuiStatusPane"
	case GuiCustomControlType:
		return "GuiCustomControl"
	case GuiContainerShellType:
		return "GuiContainerShell"
	case GuiBoxType:
		return "GuiBox"
	case GuiContainerType:
		return "GuiContainer"
	case GuiSimpleContainerType:
		return "GuiSimpleContainer"
	case GuiScrollContainerType:
		return "GuiScrollContainer"
	case GuiListContainerType:
		return "GuiListContainer"
	case GuiUserAreaType:
		return "GuiUserArea"
	case GuiSplitterContainerType:
		return "GuiSplitterContainer"
	case GuiTableControlType:
		return "GuiTableControl"
	case GuiTableColumnType:
		return "GuiTableColumn"
	case GuiTableRowType:
		return "GuiTableRow"
	case GuiTabStripType:
		return "GuiTabStrip"
	case GuiTabType:
		return "GuiTab"
	case TypeGuiScrollbar:
		return "GuiScrollbar"
	case GuiToolbarType:
		return "GuiToolbar"
	case GuiTitlebarType:
		return "GuiTitlebar"
	case GuiStatusbarType:
		return "GuiStatusbar"
	case GuiMenuType:
		return "GuiMenu"
	case GuiMenubarType:
		return "GuiMenubar"
	case GuiCollectionType:
		return "GuiCollection"
	case GuiSessionInfoType:
		return "GuiSessionInfo"
	case GuiShellType:
		return "GuiShell"
	case GuiGOSShellType:
		return "GuiGOSShell"
	case GuiSplitterShellType:
		return "GuiSplitterShell"
	case GuiDialogShellType:
		return "GuiDialogShell"
	case GuiDockShellType:
		return "GuiDockShell"
	case GuiComponentCollectionType:
		return "GuiComponentCollection"
	case GuiVHViewSwitchType:
		return "GuiVHViewSwitch"
	case GuiStatusBarLinkType:
		return "GuiStatusBarLink"
	default:
		return "UnknownGuiComponentType"
	}
}
