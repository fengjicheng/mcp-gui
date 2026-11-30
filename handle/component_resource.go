package handle

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

// ComponentInfo describes a SAP GUI component type and the MCP tools that fit it.
type ComponentInfo struct {
	Prefix         string   `json:"prefix"`
	TypeName       string   `json:"type_name"`
	ClassName      string   `json:"class_name"`
	Description    string   `json:"description"`
	Tools          []string `json:"tools"`
	HasClickMethod bool     `json:"has_click_method"`
	Notes          string   `json:"notes,omitempty"`
}

// ComponentResourceURI is the MCP resource URI for component/tool guidance.
const ComponentResourceURI = "sap-gui-mcp://resources/components"

// GetComponentResourceDescription returns the component guidance resource metadata.
func GetComponentResourceDescription() mcp.Resource {
	return mcp.NewResource(
		ComponentResourceURI,
		"SAP GUI Component Types",
		mcp.WithResourceDescription("SAP GUI 组件类型与 MCP 工具映射。重点区分 GuiGridView、GuiTree、GuiTableControl，以及 GuiCustomControl/GuiContainerShell/GuiShell 包装层。"),
		mcp.WithMIMEType("application/json"),
	)
}

// GetAllComponents returns all supported component guidance entries.
func GetAllComponents() []ComponentInfo {
	return []ComponentInfo{
		{
			Prefix:         "tbl",
			TypeName:       "GuiGridView",
			ClassName:      "GuiGridView",
			Description:    "ALV 网格视图 (SAP List Viewer)",
			HasClickMethod: true,
			Tools: []string{
				"table_read",
				"table_select",
				"table_write",
				"table_scroll",
				"grid_view",
				"context_menu_select",
			},
			Notes: "GuiGridView 继承自 GuiShell。很多界面会先暴露为 GuiShell；先用 find_by_id 查看 effective_type 或 shell_sub_type，确认后按 ALV/GridView 处理。",
		},
		{
			Prefix:         "tbl",
			TypeName:       "GuiTableControl",
			ClassName:      "GuiTableControl",
			Description:    "标准 Dynpro 表格控件",
			HasClickMethod: false,
			Tools: []string{
				"table_read",
				"table_select",
				"table_write",
				"scrollbar",
			},
			Notes: "GuiTableControl 没有 Click 方法。不要对它使用 ALV/GridView 专用动作；读取、选择、写入用 table_* 工具，滚动用 scrollbar。",
		},
		{
			Prefix:      "tree",
			TypeName:    "GuiTree",
			ClassName:   "GuiTree",
			Description: "树控件",
			Tools: []string{
				"tree operation=read action=info|nodes|node_info|children|selected|columns|find_by_path|item_detail",
				"tree operation=node action=expand|collapse|select|double_click|set_top|get_top",
				"tree operation=item action=select|double_click|press_button|click_link|checkbox|ensure_visible",
				"tree operation=context_menu target=default|node|item|header",
			},
			Notes: "GuiTree 也可能先显示为 GuiShell；需要结合 SubType=Tree 或实际子节点解析为 GuiTree。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiCustomControl",
			ClassName:   "GuiCustomControl",
			Description: "自定义容器包装层",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id"},
			Notes:       "GuiCustomControl 通常不是最终可交互控件。真实控件通常在 GuiContainerShell -> GuiShell -> effective_type 这一层。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiContainerShell",
			ClassName:   "GuiContainerShell",
			Description: "Shell 容器包装层",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id"},
			Notes:       "GuiContainerShell 是包装容器，通常继续向下查找其子节点 shell。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiShell",
			ClassName:   "GuiShell",
			Description: "Shell 基类",
			Tools: []string{
				"find_by_id",
				"inspect_sap_gui view=tree",
				"context_menu_select",
				"grid_view",
				"tree",
			},
			Notes: "GuiShell 是基类。先看 find_by_id 返回的 shell_sub_type 或 effective_type；若为 GridView 或 Tree，优先使用对应的 ALV/Tree 专用工具。",
		},
		{
			Prefix:      "wnd",
			TypeName:    "GuiMainWindow",
			ClassName:   "GuiMainWindow",
			Description: "主窗口",
			Tools:       []string{"window", "sap_send_key"},
		},
		{
			Prefix:      "wnd",
			TypeName:    "GuiModalWindow",
			ClassName:   "GuiModalWindow",
			Description: "模态窗口",
			Tools:       []string{"window", "sap_send_key"},
		},
		{
			Prefix:      "btn",
			TypeName:    "GuiButton",
			ClassName:   "GuiButton",
			Description: "按钮",
			Tools:       []string{"press_button", "find_by_id"},
		},
		{
			Prefix:      "txt",
			TypeName:    "GuiTextField",
			ClassName:   "GuiTextField",
			Description: "文本输入框",
			Tools:       []string{"text", "element_cursor"},
		},
		{
			Prefix:      "ctxt",
			TypeName:    "GuiCTextField",
			ClassName:   "GuiCTextField",
			Description: "带搜索帮助的文本输入框",
			Tools:       []string{"text", "element_cursor"},
			Notes:       "可用 text action=press_f4_help 打开 F4 搜索帮助。",
		},
		{
			Prefix:      "pwd",
			TypeName:    "GuiPasswordField",
			ClassName:   "GuiPasswordField",
			Description: "密码输入框",
			Tools:       []string{"element_cursor"},
			Notes:       "只读检查；MCP text.set 拒绝写入密码字段。",
		},
		{
			Prefix:      "lbl",
			TypeName:    "GuiLabel",
			ClassName:   "GuiLabel",
			Description: "标签文本",
			Tools:       []string{"text", "element_cursor", "find_by_id"},
			Notes:       "标签通常只读；text action=get 可读取显示文本。",
		},
		{
			Prefix:      "okcd",
			TypeName:    "GuiOkCodeField",
			ClassName:   "GuiOkCodeField",
			Description: "OKCode 命令输入框",
			Tools:       []string{"send_command", "text", "element_cursor", "find_by_id"},
			Notes:       "执行事务或命令优先使用 send_command，不要直接写入后猜测提交行为。",
		},
		{
			Prefix:      "cbo",
			TypeName:    "GuiComboBox",
			ClassName:   "GuiComboBox",
			Description: "下拉框",
			Tools:       []string{"combo_box"},
		},
		{
			Prefix:      "chk",
			TypeName:    "GuiCheckBox",
			ClassName:   "GuiCheckBox",
			Description: "复选框",
			Tools:       []string{"checkbox"},
		},
		{
			Prefix:      "rad",
			TypeName:    "GuiRadioButton",
			ClassName:   "GuiRadioButton",
			Description: "单选按钮",
			Tools:       []string{"radio_button"},
		},
		{
			Prefix:      "tab",
			TypeName:    "GuiTab",
			ClassName:   "GuiTab",
			Description: "选项卡页",
			Tools:       []string{"tab"},
		},
		{
			Prefix:      "tabs",
			TypeName:    "GuiTabStrip",
			ClassName:   "GuiTabStrip",
			Description: "选项卡容器",
			Tools:       []string{"tab", "find_by_id"},
			Notes:       "GuiTabStrip 是容器；选择具体页签时提供 tab_name，或使用具体 GuiTab 的 element_id。",
		},
		{
			Prefix:      "sbar",
			TypeName:    "GuiStatusbar",
			ClassName:   "GuiStatusbar",
			Description: "状态栏",
			Tools:       []string{"inspect_sap_gui view=statusbar", "wait_for_processing"},
		},
		{
			Prefix:      "pane",
			TypeName:    "GuiStatusPane",
			ClassName:   "GuiStatusPane",
			Description: "状态栏分区",
			Tools:       []string{"inspect_sap_gui view=statusbar mode=pane", "find_by_id"},
		},
		{
			Prefix:      "",
			TypeName:    "GuiStatusBarLink",
			ClassName:   "GuiStatusBarLink",
			Description: "状态栏链接",
			Tools:       []string{"inspect_sap_gui view=statusbar", "find_by_id"},
			Notes:       "当前没有专用点击工具；先用 find_by_id/inspect_sap_gui view=tree 确认真实类型和上下文。",
		},
		{
			Prefix:      "scr",
			TypeName:    "GuiScrollbar",
			ClassName:   "GuiScrollbar",
			Description: "滚动条",
			Tools:       []string{"scrollbar"},
		},
		{
			Prefix:      "usr",
			TypeName:    "GuiUserArea",
			ClassName:   "GuiUserArea",
			Description: "用户区域容器",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "scrollbar"},
			Notes:       "GuiUserArea 是容器。需要滚动时可用 scrollbar，操作具体字段时先定位子控件。",
		},
		{
			Prefix:      "tbar",
			TypeName:    "GuiToolbar",
			ClassName:   "GuiToolbar",
			Description: "工具栏容器",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "press_button"},
			Notes:       "当前没有独立 toolbar 工具；工具栏按钮通常作为 GuiButton 暴露，确认按钮 id 后用 press_button。",
		},
		{
			Prefix:      "mbar",
			TypeName:    "GuiMenubar",
			ClassName:   "GuiMenubar",
			Description: "菜单栏",
			Tools:       []string{"inspect_sap_gui view=menus", "select_menu", "find_by_id"},
		},
		{
			Prefix:      "menu",
			TypeName:    "GuiMenu",
			ClassName:   "GuiMenu",
			Description: "菜单项",
			Tools:       []string{"select_menu", "inspect_sap_gui view=menus", "find_by_id"},
		},
		{
			Prefix:      "shell",
			TypeName:    "GuiTextedit",
			ClassName:   "GuiTextedit",
			Description: "多行文本编辑器",
			Tools:       []string{"textedit", "find_by_id"},
		},
		{
			Prefix:      "shell",
			TypeName:    "GuiCalendar",
			ClassName:   "GuiCalendar",
			Description: "日历控件",
			Tools:       []string{"calendar", "find_by_id"},
		},
		{
			Prefix:      "shell",
			TypeName:    "GuiAbapEditor",
			ClassName:   "GuiAbapEditor",
			Description: "ABAP 源码编辑器",
			Tools:       []string{"abap_editor", "find_by_id"},
			Notes:       "常见于 SE38/SE80/SE24。若树节点解析为 GuiCustomControl 或 GuiShell，先根据 effective_type、shell_sub_type 或 inner_shell_id 确认为 GuiAbapEditor。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiHTMLViewer",
			ClassName:   "GuiHTMLViewer",
			Description: "HTML 查看器",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "已封装但没有专用 MCP 工具。先用 inspect_sap_gui view=tree/find_by_id 发现控件，必要时在上下文菜单打开后使用 context_menu_select。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiPicture",
			ClassName:   "GuiPicture",
			Description: "图片控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "已封装但没有专用 MCP 工具。先用发现工具确认属性和可用动作。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiColorSelector",
			ClassName:   "GuiColorSelector",
			Description: "颜色选择控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id"},
			Notes:       "已封装但没有专用 MCP 工具；后续如需要颜色选择操作再新增专用工具。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiOfficeIntegration",
			ClassName:   "GuiOfficeIntegration",
			Description: "Office 集成控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "已封装但没有专用 MCP 工具。优先用发现工具确认内部可交互对象。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiGOSShell",
			ClassName:   "GuiGOSShell",
			Description: "Generic Object Services Shell",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "已封装但没有专用 MCP 工具。通常先发现内部 shell 或打开上下文菜单后选择菜单项。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiChart",
			ClassName:   "GuiChart",
			Description: "图表控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "GuiChart 及其派生图表已封装但没有专用 MCP 工具。先发现控件，必要时使用上下文菜单。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiBarChart",
			ClassName:   "GuiBarChart",
			Description: "柱状图控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "没有专用 MCP 工具；按图表控件处理。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiNetChart",
			ClassName:   "GuiNetChart",
			Description: "网络图控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "没有专用 MCP 工具；按图表控件处理。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiMap",
			ClassName:   "GuiMap",
			Description: "地图控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "没有专用 MCP 工具；先发现控件和可用上下文菜单。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiSapChart",
			ClassName:   "GuiSapChart",
			Description: "SAP 图表控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id", "context_menu_select"},
			Notes:       "没有专用 MCP 工具；按图表控件处理。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiStage",
			ClassName:   "GuiStage",
			Description: "Stage 容器控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id"},
			Notes:       "已封装但没有专用 MCP 工具。通常需要继续发现子控件。",
		},
		{
			Prefix:      "",
			TypeName:    "GuiSplit",
			ClassName:   "GuiSplit",
			Description: "分隔/拆分控件",
			Tools:       []string{"inspect_sap_gui view=tree", "find_by_id"},
			Notes:       "已封装但没有专用 MCP 工具。通常作为布局控件处理，继续定位具体子控件。",
		},
	}
}

// ComponentResourceHandler returns the component/tool mapping resource.
func ComponentResourceHandler(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	components := GetAllComponents()

	byType := make(map[string][]ComponentInfo)
	withClick := make([]ComponentInfo, 0)
	withoutClick := make([]ComponentInfo, 0)
	for _, c := range components {
		byType[c.TypeName] = append(byType[c.TypeName], c)
		if c.HasClickMethod {
			withClick = append(withClick, c)
		} else {
			withoutClick = append(withoutClick, c)
		}
	}

	data := map[string]interface{}{
		"description": "SAP GUI 组件类型参考。用于根据组件真实类型选择正确 MCP 工具。",
		"usage": []string{
			"先调用 inspect_sap_gui view=tree 或 find_by_id 查看 element_id、element_type、effective_type、shell_sub_type。",
			"如果看到 GuiCustomControl 或 GuiContainerShell，不要直接假设它是最终控件；继续检查子节点或使用 find_by_id。",
			"如果 raw type 是 GuiShell，但 sub_type=GridView，请使用 GuiGridView/ALV 工具。",
			"如果 raw type 是 GuiShell，但 sub_type 包含 Tree，请使用 GuiTree 工具。",
			"GuiTableControl 和 GuiGridView 不能混用。前者没有 Click 方法，后者支持 ALV 专用 API。",
			"context_menu_select 只在上下文菜单已经打开后使用；通常应先调用树或 ALV 的 context menu 工具。",
		},
		"important_notice": []string{
			"GuiTableControl 没有 Click 方法。",
			"GuiGridView 与 GuiTree 均继承自 GuiShell，很多系统会先暴露为 GuiShell。",
			"以 sap_gui_scripting_api8.00PL08.txt 为准，优先依据 Shell.SubType 和实际继承结构推断真实控件类型。",
		},
		"total_components":  len(components),
		"by_type":           byType,
		"with_click_method": withClick,
		"without_click":     withoutClick,
		"components":        components,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal components: %w", err)
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      ComponentResourceURI,
			MIMEType: "application/json",
			Text:     string(jsonData),
		},
	}, nil
}
