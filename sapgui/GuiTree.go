package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiTree 树形控件
// GuiTree extends GuiShell
// 类型前缀: tree (for simple tree), ctree (for column tree)
// 树类型: 0=Simple tree, 1=List tree, 2=Column tree
// 参考 SAP GUI Scripting API 8.00 PL08 文档第 263 页
type GuiTree struct {
	GuiShell
}

// NewGuiTreeFromComponent 将 GuiComponent 转换为 GuiTree
func NewGuiTreeFromComponent(comp *GuiComponent) *GuiTree {
	return &GuiTree{
		GuiShell: GuiShell{
			GuiVContainer: GuiVContainer{
				GuiContainer: GuiContainer{
					GuiComponent: *comp,
				},
			},
		},
	}
}

// ============================================================
// 节点操作方法 (Node Methods)
// ============================================================

// CollapseNode 折叠节点
func (t *GuiTree) CollapseNode(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "CollapseNode", nodeKey)
	return err
}

// Collapse 折叠节点 (别名，保持向后兼容)
func (t *GuiTree) Collapse(nodeKey string) error {
	return t.CollapseNode(nodeKey)
}

// ExpandNode 展开节点
func (t *GuiTree) ExpandNode(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "ExpandNode", nodeKey)
	return err
}

// Expand 展开节点 (别名，保持向后兼容)
func (t *GuiTree) Expand(nodeKey string) error {
	return t.ExpandNode(nodeKey)
}

// DoubleClickNode 双击节点
func (t *GuiTree) DoubleClickNode(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "DoubleClickNode", nodeKey)
	return err
}

// SelectNode 选择节点
func (t *GuiTree) SelectNode(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "SelectNode", nodeKey)
	return err
}

// Select 选择节点 (别名，保持向后兼容)
func (t *GuiTree) Select(nodeKey string) error {
	return t.SelectNode(nodeKey)
}

// UnselectNode 取消选择节点
func (t *GuiTree) UnselectNode(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "UnselectNode", nodeKey)
	return err
}

// GetFocusedNodeKey 获取焦点节点键
func (t *GuiTree) GetFocusedNodeKey() (string, error) {
	return utils.CallMethodString(t.comObj, "GetFocusedNodeKey")
}

// GetNodeKeyByPath 通过路径获取节点键
func (t *GuiTree) GetNodeKeyByPath(path string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodeKeyByPath", path)
}

// GetNodePathByKey 根据节点键获取路径
func (t *GuiTree) GetNodePathByKey(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodePathByKey", nodeKey)
}

// GetNodeTextByKey 根据键获取节点文本
func (t *GuiTree) GetNodeTextByKey(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodeTextByKey", nodeKey)
}

// GetNodeTextByPath 根据路径获取节点文本
func (t *GuiTree) GetNodeTextByPath(path string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodeTextByPath", path)
}

// GetParent 获取父节点键
func (t *GuiTree) GetParent(childKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetParent", childKey)
}

// GetNextNodeKey 获取下一个同级节点键
func (t *GuiTree) GetNextNodeKey(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNextNodeKey", nodeKey)
}

// GetPreviousNodeKey 获取上一个同级节点键
func (t *GuiTree) GetPreviousNodeKey(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetPreviousNodeKey", nodeKey)
}

// IsFolder 检查是否为文件夹节点
func (t *GuiTree) IsFolder(nodeKey string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsFolder", nodeKey)
	if err != nil {
		return false, fmt.Errorf("is folder failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsFolderExpandable 检查文件夹是否可展开
func (t *GuiTree) IsFolderExpandable(nodeKey string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsFolderExpandable", nodeKey)
	if err != nil {
		return false, fmt.Errorf("is folder expandable failed: %v", err)
	}
	return utils.ToBool(res)
}

// IsExpandable 检查节点是否可展开 (别名)
func (t *GuiTree) IsExpandable(nodeKey string) (bool, error) {
	return t.IsFolderExpandable(nodeKey)
}

// IsFolderExpanded 检查文件夹是否已展开
func (t *GuiTree) IsFolderExpanded(nodeKey string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "IsFolderExpanded", nodeKey)
	if err != nil {
		return false, fmt.Errorf("is folder expanded failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetNodeChildrenCount 获取节点的子节点数量
func (t *GuiTree) GetNodeChildrenCount(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeChildrenCount", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node children count failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetChildrenCount 获取节点的子节点数量 (别名)
func (t *GuiTree) GetChildrenCount(nodeKey string) (int32, error) {
	return t.GetNodeChildrenCount(nodeKey)
}

// GetNodeChildrenCountByPath 根据路径获取子节点数量
func (t *GuiTree) GetNodeChildrenCountByPath(path string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeChildrenCountByPath", path)
	if err != nil {
		return 0, fmt.Errorf("get node children count by path failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeIndex 获取节点索引
func (t *GuiTree) GetNodeIndex(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeIndex", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node index failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetHierarchyLevel 获取层级级别
func (t *GuiTree) GetHierarchyLevel(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetHierarchyLevel", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get hierarchy level failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeAbapImage 获取节点的 ABAP 图标代码
func (t *GuiTree) GetNodeAbapImage(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodeAbapImage", nodeKey)
}

// GetNodeStyle 获取节点样式索引
func (t *GuiTree) GetNodeStyle(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeStyle", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node style failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeTextColor 获取节点文本颜色
func (t *GuiTree) GetNodeTextColor(nodeKey string) (uint32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeTextColor", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node text color failed: %v", err)
	}
	val, err := utils.ToInt32(res)
	return uint32(val), err
}

// GetNodeToolTip 获取节点提示
func (t *GuiTree) GetNodeToolTip(nodeKey string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetNodeToolTip", nodeKey)
}

// GetNodeHeight 获取节点高度
func (t *GuiTree) GetNodeHeight(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeHeight", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node height failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeLeft 获取节点左边位置
func (t *GuiTree) GetNodeLeft(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeLeft", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node left failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeTop 获取节点顶部位置
func (t *GuiTree) GetNodeTop(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeTop", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node top failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeWidth 获取节点宽度
func (t *GuiTree) GetNodeWidth(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetNodeWidth", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get node width failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetNodeItemHeaders 获取节点项目标题集合
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetNodeItemHeaders(nodeKey string) ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetNodeItemHeaders", nodeKey)
}

// GetSubNodesCol 获取子节点键集合
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetSubNodesCol(nodeKey string) ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetSubNodesCol", nodeKey)
}

// GetSubNodes 获取子节点键列表 (别名)
func (t *GuiTree) GetSubNodes(nodeKey string) ([]string, error) {
	return t.GetSubNodesCol(nodeKey)
}

// GetNodesCol 获取所有节点键集合
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetNodesCol() ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetNodesCol")
}

// GetAllNodeKeys 获取所有节点键
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetAllNodeKeys() ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetAllNodeKeys")
}

// AllNodeKeys 获取所有节点键 (别名)
func (t *GuiTree) AllNodeKeys() ([]string, error) {
	return t.GetAllNodeKeys()
}

// ============================================================
// 项目操作方法 (Item Methods)
// ============================================================

// DoubleClickItem 双击项目
func (t *GuiTree) DoubleClickItem(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "DoubleClickItem", nodeKey, itemName)
	return err
}

// SelectItem 选择项目
func (t *GuiTree) SelectItem(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "SelectItem", nodeKey, itemName)
	return err
}

// GetItemText 获取项目文本
func (t *GuiTree) GetItemText(nodeKey, itemName string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetItemText", nodeKey, itemName)
}

// GetItemType 获取项目类型
// 返回值: 0=Hierarchy, 1=Image, 2=Text, 3=Bool, 4=Button, 5=Link
func (t *GuiTree) GetItemType(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemType", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item type failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetItemToolTip 获取项目提示
func (t *GuiTree) GetItemToolTip(nodeKey, itemName string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetItemToolTip", nodeKey, itemName)
}

// GetItemTextColor 获取项目文本颜色
func (t *GuiTree) GetItemTextColor(nodeKey, itemName string) (uint32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemTextColor", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item text color failed: %v", err)
	}
	val, err := utils.ToInt32(res)
	return uint32(val), err
}

// GetItemHeight 获取项目高度
func (t *GuiTree) GetItemHeight(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemHeight", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item height failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetItemLeft 获取项目左边位置
func (t *GuiTree) GetItemLeft(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemLeft", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item left failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetItemTop 获取项目顶部位置
func (t *GuiTree) GetItemTop(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemTop", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item top failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetItemWidth 获取项目宽度
func (t *GuiTree) GetItemWidth(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemWidth", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item width failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetItemStyle 获取项目样式索引
func (t *GuiTree) GetItemStyle(nodeKey, itemName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetItemStyle", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get item style failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetIsDisabled 获取项目是否禁用
func (t *GuiTree) GetIsDisabled(nodeKey, itemName string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetIsDisabled", nodeKey, itemName)
	if err != nil {
		return false, fmt.Errorf("get is disabled failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetIsEditable 获取项目是否可编辑
func (t *GuiTree) GetIsEditable(nodeKey, itemName string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetIsEditable", nodeKey, itemName)
	if err != nil {
		return false, fmt.Errorf("get is editable failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetIsHighLighted 获取项目是否高亮
func (t *GuiTree) GetIsHighLighted(nodeKey, itemName string) (bool, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetIsHighLighted", nodeKey, itemName)
	if err != nil {
		return false, fmt.Errorf("get is highlighted failed: %v", err)
	}
	return utils.ToBool(res)
}

// GetAbapImage 获取项目的 ABAP 图标代码
func (t *GuiTree) GetAbapImage(nodeKey, itemName string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetAbapImage", nodeKey, itemName)
}

// EnsureVisibleHorizontalItem 水平滚动到项目可见
func (t *GuiTree) EnsureVisibleHorizontalItem(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "EnsureVisibleHorizontalItem", nodeKey, itemName)
	return err
}

// GetListTreeNodeItemCount 获取列表树节点项目数量
func (t *GuiTree) GetListTreeNodeItemCount(nodeKey string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetListTreeNodeItemCount", nodeKey)
	if err != nil {
		return 0, fmt.Errorf("get list tree node item count failed: %v", err)
	}
	return utils.ToInt32(res)
}

// ============================================================
// 复选框操作方法 (Checkbox Methods)
// ============================================================

// ChangeCheckbox 更改节点的复选框状态
func (t *GuiTree) ChangeCheckbox(nodeKey, itemName string, checked bool) error {
	err := utils.CallVoidMethod(t.comObj, "ChangeCheckbox", nodeKey, itemName, checked)
	return err
}

// GetCheckBoxState 获取复选框状态 (1=选中, 0=未选中)
func (t *GuiTree) GetCheckBoxState(nodeKey, itemName string) (byte, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetCheckBoxState", nodeKey, itemName)
	if err != nil {
		return 0, fmt.Errorf("get checkbox state failed: %v", err)
	}
	val, ok := utils.VariantAs[byte](res)
	if !ok {
		return 0, fmt.Errorf("checkbox state type invalid: %T", res)
	}
	return val, nil
}

// SetCheckBoxState 设置复选框状态 (0=未选中, 1=选中)
func (t *GuiTree) SetCheckBoxState(nodeKey, itemName string, state int32) error {
	err := utils.CallVoidMethod(t.comObj, "SetCheckBoxState", nodeKey, itemName, state)
	return err
}

// ============================================================
// 链接操作方法 (Link Methods)
// ============================================================

// ClickLink 点击节点上的链接
func (t *GuiTree) ClickLink(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "ClickLink", nodeKey, itemName)
	return err
}

// ============================================================
// 按钮操作方法 (Button Methods)
// ============================================================

// PressButton 按下按钮
func (t *GuiTree) PressButton(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "PressButton", nodeKey, itemName)
	return err
}

// PressKey 按下键
func (t *GuiTree) PressKey(key string) error {
	err := utils.CallVoidMethod(t.comObj, "PressKey", key)
	return err
}

// ============================================================
// 列操作方法 (Column Methods)
// ============================================================

// GetColumnHeaders 获取列标题集合
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetColumnHeaders() ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetColumnHeaders")
}

// ColumnHeaders 获取列标题集合 (别名)
func (t *GuiTree) ColumnHeaders() ([]string, error) {
	return t.GetColumnHeaders()
}

// GetColumnNames 获取所有列名
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetColumnNames() ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetColumnNames")
}

// GetColumnTitles 获取所有列标题
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetColumnTitles() ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetColumnTitles")
}

// GetColumnTitleFromName 根据列名获取列标题
func (t *GuiTree) GetColumnTitleFromName(columnName string) (string, error) {
	return utils.CallMethodString(t.comObj, "GetColumnTitleFromName", columnName)
}

// GetColumnIndexFromName 根据列名获取列索引 (从1开始)
func (t *GuiTree) GetColumnIndexFromName(columnName string) (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetColumnIndexFromName", columnName)
	if err != nil {
		return 0, fmt.Errorf("get column index from name failed: %v", err)
	}
	return utils.ToInt32(res)
}

// GetColumnCol 获取列中所有项目键
// 返回 GuiCollection 字符串成员，已展平为 []string
func (t *GuiTree) GetColumnCol(columnName string) ([]string, error) {
	return utils.CallMethodStringSlice(t.comObj, "GetColumnCol", columnName)
}

// SelectColumn 选择列
func (t *GuiTree) SelectColumn(columnName string) error {
	err := utils.CallVoidMethod(t.comObj, "SelectColumn", columnName)
	return err
}

// UnselectColumn 取消选择列
func (t *GuiTree) UnselectColumn(columnName string) error {
	err := utils.CallVoidMethod(t.comObj, "UnselectColumn", columnName)
	return err
}

// SetColumnWidth 设置列宽
func (t *GuiTree) SetColumnWidth(columnName string, width int32) error {
	err := utils.CallVoidMethod(t.comObj, "SetColumnWidth", columnName, width)
	return err
}

// PressHeader 点击列头
func (t *GuiTree) PressHeader(headerName string) error {
	err := utils.CallVoidMethod(t.comObj, "PressHeader", headerName)
	return err
}

// ============================================================
// 选择操作方法 (Selection Methods)
// ============================================================

// GetSelectedNodes 获取所有选中节点
func (t *GuiTree) GetSelectedNodes() (string, error) {
	return utils.CallMethodString(t.comObj, "GetSelectedNodes")
}

// SelectedItemNode 获取选中项目的节点键
func (t *GuiTree) SelectedItemNode() (string, error) {
	return utils.CallMethodString(t.comObj, "SelectedItemNode")
}

// SelectedItemColumn 获取选中项目的列名
func (t *GuiTree) SelectedItemColumn() (string, error) {
	return utils.CallMethodString(t.comObj, "SelectedItemColumn")
}

// UnselectAll 取消所有选择
func (t *GuiTree) UnselectAll() error {
	err := utils.CallVoidMethod(t.comObj, "UnselectAll")
	return err
}

// GetSelectionMode 获取选择模式
// 返回值: 0=SingleNode, 1=MultipleNode, 2=SingleItem, 3=MultipleItem
func (t *GuiTree) GetSelectionMode() (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetSelectionMode")
	if err != nil {
		return 0, fmt.Errorf("get selection mode failed: %v", err)
	}
	return utils.ToInt32(res)
}

// ============================================================
// 上下文菜单方法 (Context Menu Methods)
// ============================================================

// DefaultContextMenu 显示默认上下文菜单
func (t *GuiTree) DefaultContextMenu() error {
	err := utils.CallVoidMethod(t.comObj, "DefaultContextMenu")
	return err
}

// HeaderContextMenu 显示列头上下文菜单
func (t *GuiTree) HeaderContextMenu(headerName string) error {
	err := utils.CallVoidMethod(t.comObj, "HeaderContextMenu", headerName)
	return err
}

// ItemContextMenu 显示项目上下文菜单
func (t *GuiTree) ItemContextMenu(nodeKey, itemName string) error {
	err := utils.CallVoidMethod(t.comObj, "ItemContextMenu", nodeKey, itemName)
	return err
}

// NodeContextMenu 显示节点上下文菜单
func (t *GuiTree) NodeContextMenu(nodeKey string) error {
	err := utils.CallVoidMethod(t.comObj, "NodeContextMenu", nodeKey)
	return err
}

// ============================================================
// 样式方法 (Style Methods)
// ============================================================

// GetStyleDescription 获取样式描述
func (t *GuiTree) GetStyleDescription(style int32) (string, error) {
	return utils.CallMethodString(t.comObj, "GetStyleDescription", style)
}

// ============================================================
// 层级方法 (Hierarchy Methods)
// ============================================================

// GetHierarchyTitle 获取层级标题
func (t *GuiTree) GetHierarchyTitle() (string, error) {
	return utils.CallMethodString(t.comObj, "GetHierarchyTitle")
}

// ============================================================
// 属性 (Properties)
// ============================================================

// TreeType 获取树类型
// 返回值: 0=Simple tree, 1=List tree, 2=Column tree
func (t *GuiTree) TreeType() (int32, error) {
	return utils.GetInt32Property(t.comObj, "TreeType")
}

// GetTreeType 获取树类型 (方法形式)
func (t *GuiTree) GetTreeType() (int32, error) {
	res, err := utils.CallMethodValue(t.comObj, "GetTreeType")
	if err != nil {
		return 0, fmt.Errorf("get tree type failed: %v", err)
	}
	return utils.ToInt32(res)
}

// TopNode 获取顶部节点键
func (t *GuiTree) TopNode() (string, error) {
	return utils.GetStringProperty(t.comObj, "TopNode")
}

// SetTopNode 设置顶部节点
func (t *GuiTree) SetTopNode(nodeKey string) error {
	err := utils.PutVoidProperty(t.comObj, "TopNode", nodeKey)
	return err
}

// SelectedNode 获取当前选中节点
func (t *GuiTree) SelectedNode() (string, error) {
	return utils.GetStringProperty(t.comObj, "SelectedNode")
}

// SetSelectedNode 设置当前选中节点
func (t *GuiTree) SetSelectedNode(nodeKey string) error {
	err := utils.PutVoidProperty(t.comObj, "SelectedNode", nodeKey)
	return err
}

// ColumnOrder 获取列顺序
func (t *GuiTree) ColumnOrder() (string, error) {
	return utils.GetStringProperty(t.comObj, "ColumnOrder")
}

// SetColumnOrder 设置列顺序
func (t *GuiTree) SetColumnOrder(order string) error {
	err := utils.PutVoidProperty(t.comObj, "ColumnOrder", order)
	return err
}

// HierarchyHeaderWidth 获取层级标题宽度
func (t *GuiTree) HierarchyHeaderWidth() (int32, error) {
	return utils.GetInt32Property(t.comObj, "HierarchyHeaderWidth")
}

// SetHierarchyHeaderWidth 设置层级标题宽度
func (t *GuiTree) SetHierarchyHeaderWidth(width int32) error {
	err := utils.PutVoidProperty(t.comObj, "HierarchyHeaderWidth", width)
	return err
}

// ColumnCount 获取列数
func (t *GuiTree) ColumnCount() (int32, error) {
	return utils.GetInt32Property(t.comObj, "ColumnCount")
}

// HeaderHeight 获取标题栏高度
func (t *GuiTree) HeaderHeight() (int32, error) {
	return utils.GetInt32Property(t.comObj, "HeaderHeight")
}

// SelectionMode 获取选择模式 (属性形式)
// 返回值: 0=SingleNode, 1=MultipleNode, 2=SingleItem, 3=MultipleItem
func (t *GuiTree) SelectionMode() (int32, error) {
	return utils.GetInt32Property(t.comObj, "SelectionMode")
}
