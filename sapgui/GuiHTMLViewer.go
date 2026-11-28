package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiHTMLViewer 表示 SAP GUI 中的 HTML 查看器控件
// 用于在 SAP GUI 中显示 HTML 文档
// 注意：根据 API 文档，GuiHTMLViewer extends GuiVComponent
// 但在当前实现中继承 GuiShell，以获得 Shell 相关功能
// 类型前缀: html
type GuiHTMLViewer struct {
	GuiShell
}

// --- GuiHTMLViewer 特定方法（根据 SAP GUI Scripting API 文档）---

// ContextMenu 模拟上下文菜单请求
// 注意：此功能仅适用于后端提供的上下文菜单，不适用于本地上下文菜单
func (h *GuiHTMLViewer) ContextMenu() error {
	err := utils.CallVoidMethod(h.comObj, "ContextMenu")
	if err != nil {
		return fmt.Errorf("打开上下文菜单失败: %v", err)
	}
	return nil
}

// GetBrowserControlType 获取用于托管 HTML 内容的浏览器控件类型
// 返回值：0 - Internet Explorer 控件，1 - Edge 控件（基于 Chromium），SAP GUI for Windows 7.70+ 可用
func (h *GuiHTMLViewer) BrowserControlType() (int, error) {
	res, err := utils.CallMethodValue(h.comObj, "GetBrowerControlType")
	if err != nil {
		return 0, fmt.Errorf("获取浏览器控件类型失败: %v", err)
	}

	val, err := utils.ToInt32(res)
	if err != nil {
		return 0, fmt.Errorf("浏览器控件类型返回值无效: %T", res)
	}

	return int(val), nil
}

// SapEvent 提交 HTML 表单到后端
// frameName: 包含要提交的 HTML 表单的框架名称
// postData: 当使用 POST 方法提交时包含表单数据，GET 方法时为空字符串
// url: 提交到后端的 URL，协议名为 "sapevent:"，后跟 HTML 表单 Action 属性中定义的事件名称
func (h *GuiHTMLViewer) SapEvent(frameName, postData, url string) error {
	err := utils.CallVoidMethod(h.comObj, "SapEvent", frameName, postData, url)
	if err != nil {
		return fmt.Errorf("提交 HTML 表单失败 [框架:%s, URL:%s]: %v", frameName, url, err)
	}
	return nil
}

// --- GuiHTMLViewer 属性访问器 ---

// BrowserHandle 获取浏览器控件的句柄（仅当使用 Internet Explorer 控件时支持）
// 注意：在 SAP GUI for Windows 中，此属性仅当使用基于 Internet Explorer 的 HTML 控件时受支持
// 因为 Microsoft WebView2 控件（基于 Microsoft Edge 的 HTML 控件）不支持访问句柄
func (h *GuiHTMLViewer) BrowserHandle() (interface{}, error) {
	res, err := utils.GetPropertyValue(h.comObj, "BrowserHandle")
	if err != nil {
		return nil, fmt.Errorf("获取浏览器句柄失败: %v", err)
	}

	return res, nil
}

// DocumentComplete 获取文档完成状态（只读）
func (h *GuiHTMLViewer) DocumentComplete() (int, error) {
	res, err := utils.GetPropertyValue(h.comObj, "DocumentComplete")
	if err != nil {
		return 0, fmt.Errorf("获取文档完成状态失败: %v", err)
	}

	val, err := utils.ToInt32(res)
	if err != nil {
		return 0, fmt.Errorf("文档完成状态返回值无效: %T", res)
	}

	return int(val), nil
}

// --- 从 GuiShell 继承的方法 ---
// 可以使用 Close(), Maximize(), Minimize(), Restore(), Title(), SetTitle(), 等方法
// --- 从 GuiComponent 继承的方法 ---
// 可以使用 Id(), Name(), Type(), 等方法
