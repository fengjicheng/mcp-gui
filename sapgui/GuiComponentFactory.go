package sapgui

import "strings"

// ComponentFactory 组件工厂接口
type ComponentFactory interface {
	Create(component *GuiComponent) interface{}
}

// ============================================================
// 简单工厂 - 直接函数类型
// ============================================================

// SimpleFactory 简单工厂函数类型
type SimpleFactory func(*GuiComponent) interface{}

// Create 实现 ComponentFactory 接口
func (f SimpleFactory) Create(component *GuiComponent) interface{} {
	return f(component)
}

// ============================================================
// 工厂注册表
// ============================================================

// factoryRegistry 组件工厂注册表
var factoryRegistry = map[string]ComponentFactory{
	// GuiContainer 类型
	"GuiContainer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiContainer{GuiComponent: *g}
	}),

	// GuiVContainer 类型
	"GuiVContainer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}
	}),

	// GuiSession 类型
	"GuiSession": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiSession{GuiContainer: GuiContainer{GuiComponent: *g}}
	}),

	// GuiButton 类型
	"GuiButton": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiButton{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiTextField 类型
	"GuiTextField": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTextField{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	"GuiCTextField": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiCTextField{GuiTextField: GuiTextField{GuiVComponent: GuiVComponent{GuiComponent: *g}}}
	}),

	// GuiTableControl 类型
	"GuiTableControl": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTableControl{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiCheckBox 类型
	"GuiCheckBox": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiCheckBox{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiComboBox 类型
	"GuiComboBox": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiComboBox{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiRadioButton 类型
	"GuiRadioButton": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiRadioButton{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiPasswordField 类型
	"GuiPasswordField": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiPasswordField{
			GuiTextField: GuiTextField{GuiVComponent: GuiVComponent{GuiComponent: *g}},
		}
	}),

	// GuiOkCodeField 类型
	"GuiOkCodeField": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiOkCodeField{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiLabel 类型
	"GuiLabel": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiLabel{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiMainWindow 类型
	"GuiMainWindow": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiMainWindow{
			GuiFrameWindow: GuiFrameWindow{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiModalWindow 类型
	"GuiModalWindow": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiModalWindow{
			GuiFrameWindow: GuiFrameWindow{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiTabStrip 类型
	"GuiTabStrip": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTabStrip{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiTab 类型
	"GuiTab": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTab{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiShell 类型
	"GuiShell": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiGridView 类型
	"GuiGridView": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiGridView{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiColorSelector 类型
	"GuiColorSelector": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiColorSelector{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiPicture 类型
	"GuiPicture": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiPicture{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiHTMLViewer 类型
	"GuiHTMLViewer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiHTMLViewer{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiInputFieldControl 类型
	"GuiInputFieldControl": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiInputFieldControl{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiTextedit 类型
	"GuiTextedit": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTextedit{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiTree 类型
	"GuiTree": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTree{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiToolbar 类型
	"GuiToolbar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiToolbar{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiMenubar 类型
	"GuiMenubar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiMenubar{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiMenu 类型
	"GuiMenu": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiMenu{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiStatusbar 类型
	"GuiStatusbar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiStatusbar{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiFrameWindow 类型
	"GuiFrameWindow": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiFrameWindow{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiCalendar 类型
	"GuiCalendar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiCalendar{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiTableColumn 类型
	"GuiTableColumn": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTableColumn{
			GuiComponentCollection: GuiComponentCollection{GuiComponent: *g},
		}
	}),

	// GuiComboBoxControl 类型
	"GuiComboBoxControl": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiComboBoxControl{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiComboBoxEntry 类型
	"GuiComboBoxEntry": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiComboBoxEntry{GuiComponent: *g}
	}),

	// GuiContainerShell 类型
	"GuiContainerShell": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiContainerShell{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiCustomControl 类型
	"GuiCustomControl": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiCustomControl{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiDialogShell 类型
	"GuiDialogShell": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiDialogShell{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiSplitterContainer 类型
	"GuiSplitterContainer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiSplitterContainer{GuiContainer: GuiContainer{GuiComponent: *g}}
	}),

	// GuiTableRow 类型
	"GuiTableRow": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTableRow{
			GuiComponentCollection: GuiComponentCollection{GuiComponent: *g},
		}
	}),

	// GuiTitlebar 类型
	"GuiTitlebar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiTitlebar{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	// GuiToolbarControl 类型
	"GuiToolbarControl": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiToolbarControl{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// 新增组件类型
	"GuiBarChart": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiBarChart{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiBox": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiBox{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	"GuiChart": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiChart{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiDockShell": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiDockShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	"GuiEAIViewer2D": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiEAIViewer2D{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiEAIViewer3D": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiEAIViewer3D{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiGOSShell": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiGOSShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{GuiComponent: *g},
			},
		}
	}),

	"GuiGraphAdapt": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiGraphAdapt{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiMap": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiMap{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiNetChart": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiNetChart{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiSapChart": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiSapChart{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiMessageWindow": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiMessageWindow{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	"GuiOfficeIntegration": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiOfficeIntegration{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiSplit": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiSplit{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiStage": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiStage{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	"GuiStatusBarLink": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiStatusBarLink{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	"GuiStatusPane": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiStatusPane{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	"GuiVHViewSwitch": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiVHViewSwitch{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiScrollbar 类型
	"GuiScrollbar": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiScrollbar{GuiVComponent: GuiVComponent{GuiComponent: *g}}
	}),

	// GuiSimpleContainer 类型
	"GuiSimpleContainer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiSimpleContainer{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiScrollContainer 类型
	"GuiScrollContainer": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiScrollContainer{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiUserArea 类型
	"GuiUserArea": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiUserArea{GuiVContainer: GuiVContainer{GuiContainer: GuiContainer{GuiComponent: *g}}}
	}),

	// GuiAbapEditor 类型
	"GuiAbapEditor": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiAbapEditor{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),

	// GuiApoGrid 类型
	"GuiApoGrid": SimpleFactory(func(g *GuiComponent) interface{} {
		return &GuiApoGrid{
			GuiShell: GuiShell{
				GuiVContainer: GuiVContainer{
					GuiContainer: GuiContainer{GuiComponent: *g},
				},
			},
		}
	}),
}

// ============================================================
// 工厂方法 - 统一的类型转换
// ============================================================

// CreateComponent 根据类型字符串创建对应的组件类型
func CreateComponent(component *GuiComponent, typeName string) interface{} {
	if factory, ok := factoryRegistry[typeName]; ok {
		return factory.Create(component)
	}
	return component
}

// ============================================================
// 类型前缀常量
// ============================================================

// 组件类型前缀常量
const (
	PrefixApp         = "app"  // GuiApplication
	PrefixCon         = "con"  // GuiConnection
	PrefixSes         = "ses"  // GuiSession
	PrefixWnd         = "wnd"  // GuiMainWindow / GuiModalWindow
	PrefixBtn         = "btn"  // GuiButton
	PrefixTxt         = "txt"  // GuiTextField
	PrefixCtxt        = "ctxt" // GuiCTextField
	PrefixTbl         = "tbl"  // GuiTableControl
	PrefixTree        = "tree" // GuiTree
	PrefixTbar        = "tbar" // GuiToolbar
	PrefixMbar        = "mbar" // GuiMenubar
	PrefixSbar        = "sbar" // GuiStatusbar
	PrefixTab         = "tabp" // GuiTab
	PrefixTabs        = "tabs" // GuiTabStrip
	PrefixCheckBox    = "chk"  // GuiCheckBox
	PrefixComboBox    = "cmb"  // GuiComboBox
	PrefixRadioButton = "rad"  // GuiRadioButton
)

type componentIDPrefixFactory struct {
	prefix     string
	typeName   string
	allowsName bool
}

var componentFactoryByIDPrefix = []componentIDPrefixFactory{
	{PrefixSes, "GuiSession", false},
	{PrefixBtn, "GuiButton", true},
	{PrefixTxt, "GuiTextField", true},
	{PrefixCtxt, "GuiCTextField", true},
	{"pwd", "GuiPasswordField", true},
	{"lbl", "GuiLabel", true},
	{PrefixCheckBox, "GuiCheckBox", true},
	{PrefixComboBox, "GuiComboBox", true},
	{PrefixRadioButton, "GuiRadioButton", true},
	{"okcd", "GuiOkCodeField", true},
	{"box", "GuiBox", true},
	{PrefixTbl, "GuiTableControl", true},
	{PrefixTree, "GuiTree", true},
	{"shell", "GuiShell", false},
	{PrefixTbar, "GuiToolbar", false},
	{PrefixMbar, "GuiMenubar", false},
	{"menu", "GuiMenu", false},
	{PrefixSbar, "GuiStatusbar", false},
	{PrefixTab, "GuiTab", true},
	{PrefixTabs, "GuiTabStrip", true},
	{"cntl", "GuiCustomControl", true},
}

// GetFactoryByPrefix 根据 ID 前缀获取工厂
func GetFactoryByPrefix(id string) ComponentFactory {
	typeName, ok := ComponentTypeFromID(id)
	if !ok {
		return nil
	}
	return factoryRegistry[typeName]
}

// ComponentTypeFromID returns the SAP GUI type defined by a documented ID prefix.
func ComponentTypeFromID(id string) (string, bool) {
	segment := lastComponentIDSegment(id)
	for _, entry := range componentFactoryByIDPrefix {
		if matchesComponentIDPrefix(segment, entry.prefix, entry.allowsName) {
			return entry.typeName, true
		}
	}
	return "", false
}

func lastComponentIDSegment(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	if idx := strings.LastIndex(id, "/"); idx >= 0 && idx+1 < len(id) {
		return id[idx+1:]
	}
	return id
}

func matchesComponentIDPrefix(segment, prefix string, allowsName bool) bool {
	if segment == "" || prefix == "" {
		return false
	}
	if segment == prefix || strings.HasPrefix(segment, prefix+"[") {
		return true
	}
	return allowsName && strings.HasPrefix(segment, prefix)
}

// CreateComponentFromID 根据元素 ID 自动创建组件类型
func CreateComponentFromID(component *GuiComponent, id string) interface{} {
	// 先尝试从 ID 前缀推断
	if factory := GetFactoryByPrefix(id); factory != nil {
		return factory.Create(component)
	}
	// 回退到类型名方式
	return component
}
