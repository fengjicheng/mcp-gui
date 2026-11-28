package handle

import (
	"fmt"
	"log/slog"
	"sap-gui-mcp/sapgui"
	"strings"
)

func treeDispatchDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) error {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		return fmt.Errorf("tree_action is required")
	}

	elementID = strings.TrimSpace(elementID)
	if elementID == "" {
		return fmt.Errorf("element_id is required")
	}

	session, _, err := workerServerSession(req)
	if err != nil {
		return err
	}
	component, err := session.FindById(elementID)
	if err != nil {
		return fmt.Errorf("find SAP GUI tree %s: %w", elementID, err)
	}
	defer component.Release()

	// 转换为 GuiTree
	tree := sapgui.NewGuiTreeFromComponent(component)

	nodeKey := rawStringPayload(payload, "node_key")
	itemName := rawStringPayload(payload, "item_name")

	switch action {
	case "expand":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree expand")
		}
		err = tree.ExpandNode(nodeKey)
	case "collapse":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree collapse")
		}
		err = tree.CollapseNode(nodeKey)
	case "select":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree select")
		}
		err = tree.SelectNode(nodeKey)
		if err != nil {
			if fallbackErr := directTreeSelectFirstItem(tree, nodeKey); fallbackErr == nil {
				err = nil
			} else {
				err = fmt.Errorf("%w (SelectItem fallback also failed: %v)", err, fallbackErr)
			}
		}
	case "double_click":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree double_click")
		}
		err = tree.DoubleClickNode(nodeKey)
		if err != nil {
			if fallbackErr := directTreeDoubleClickFirstItem(tree, nodeKey); fallbackErr == nil {
				err = nil
			} else {
				err = fmt.Errorf("%w (DoubleClickItem fallback also failed: %v)", err, fallbackErr)
			}
		}
	case "set_top":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree set_top")
		}
		err = tree.SetTopNode(nodeKey)
	case "item_select":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_select")
		}
		err = tree.SelectItem(nodeKey, itemName)
		if err != nil {
			if fallbackErr := tree.SelectNode(nodeKey); fallbackErr == nil {
				err = nil
			} else {
				err = fmt.Errorf("%w (SelectNode fallback also failed: %v)", err, fallbackErr)
			}
		}
	case "item_double_click":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_double_click")
		}
		err = tree.DoubleClickItem(nodeKey, itemName)
	case "item_press_button":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_press_button")
		}
		err = tree.PressButton(nodeKey, itemName)
		if err != nil {
			_ = tree.SelectItem(nodeKey, itemName)
			_ = tree.EnsureVisibleHorizontalItem(nodeKey, itemName)
			if fallbackErr := tree.ClickLink(nodeKey, itemName); fallbackErr == nil {
				err = nil
			} else {
				err = fmt.Errorf("%w (ClickLink fallback also failed: %v)", err, fallbackErr)
			}
		}
	case "item_click_link":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_click_link")
		}
		_ = tree.SelectItem(nodeKey, itemName)
		_ = tree.EnsureVisibleHorizontalItem(nodeKey, itemName)
		err = tree.ClickLink(nodeKey, itemName)
	case "item_checkbox":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_checkbox")
		}
		checked, ok := boolPayload(payload, "checked")
		if !ok {
			return fmt.Errorf("checked is required for tree item_checkbox")
		}
		err = tree.ChangeCheckbox(nodeKey, itemName, checked)
	case "item_ensure_visible":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree item_ensure_visible")
		}
		err = tree.EnsureVisibleHorizontalItem(nodeKey, itemName)
	case "context_default":
		err = tree.DefaultContextMenu()
	case "context_node":
		if nodeKey == "" {
			return fmt.Errorf("node_key is required for tree context_node")
		}
		err = tree.NodeContextMenu(nodeKey)
	case "context_item":
		if nodeKey == "" || itemName == "" {
			return fmt.Errorf("node_key and item_name are required for tree context_item")
		}
		err = tree.ItemContextMenu(nodeKey, itemName)
	case "context_header":
		if itemName == "" {
			return fmt.Errorf("item_name is required for tree context_header")
		}
		err = tree.HeaderContextMenu(itemName)
	default:
		return fmt.Errorf("unsupported tree_action %q", action)
	}
	if err != nil {
		return fmt.Errorf("tree %s on %s: %w", action, elementID, err)
	}
	slog.Info("Pipe worker dispatched tree action",
		"element_id", responseElementID(elementID),
		"tree_action", action,
	)
	return nil
}

func directTreeSelectFirstItem(tree *sapgui.GuiTree, nodeKey string) error {
	return tree.SelectItem(nodeKey, directTreeFirstItemName(tree, nodeKey))
}

func directTreeDoubleClickFirstItem(tree *sapgui.GuiTree, nodeKey string) error {
	return tree.DoubleClickItem(nodeKey, directTreeFirstItemName(tree, nodeKey))
}

func directTreeFirstItemName(tree *sapgui.GuiTree, nodeKey string) string {
	if count, err := directTreeListItemCount(tree, nodeKey); err == nil && count > 0 {
		return "1"
	}
	if columns, err := directTreeColumnNames(tree); err == nil && len(columns) > 0 {
		return columns[0]
	}
	return "TEXT"
}

func directTreeListItemCount(tree *sapgui.GuiTree, nodeKey string) (int, error) {
	count, err := tree.GetListTreeNodeItemCount(nodeKey)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func directTreeColumnNames(tree *sapgui.GuiTree) ([]string, error) {
	return tree.GetColumnNames()
}

func treeReadDirect(req pipeWorkerRequest, elementID, action string, payload map[string]interface{}) (map[string]interface{}, error) {
	session, _, err := workerServerSession(req)
	if err != nil {
		return nil, err
	}
	defer session.Release()
	component, err := session.FindById(elementID)
	if err != nil {
		return nil, fmt.Errorf("find SAP GUI tree %s: %w", elementID, err)
	}
	defer component.Release()
	tree := sapgui.NewGuiTreeFromComponent(component)
	readAction := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(action)), "read_")
	nodeKey := rawStringPayload(payload, "node_key")
	path := rawStringPayload(payload, "path")

	switch readAction {
	case "get_top":
		value, readErr := tree.TopNode()
		if readErr != nil {
			return nil, readErr
		}
		return map[string]interface{}{"top_node": value}, nil
	case "info":
		data := map[string]interface{}{}
		if value, readErr := tree.TreeType(); readErr == nil {
			data["tree_type"] = value
			data["tree_type_name"] = map[int32]string{0: "Simple tree", 1: "List tree", 2: "Column tree"}[value]
		}
		if value, readErr := tree.TopNode(); readErr == nil {
			data["top_node"] = value
		}
		if value, readErr := tree.SelectedNode(); readErr == nil {
			data["selected_node"] = value
		}
		if value, readErr := tree.SelectionMode(); readErr == nil {
			data["selection_mode"] = value
			data["selection_mode_name"] = map[int32]string{0: "SingleNode", 1: "MultipleNode", 2: "SingleItem", 3: "MultipleItem"}[value]
		}
		if value, readErr := tree.ColumnCount(); readErr == nil {
			data["column_count"] = value
		}
		if keys, readErr := getTreeNodeKeys(tree); readErr == nil {
			columns := getTreeColumnNames(tree)
			nodes := make([]map[string]interface{}, 0, len(keys))
			for _, key := range keys {
				if key != "" {
					nodes = append(nodes, map[string]interface{}{"node_key": key, "node_title": getNodeText(tree, key, columns)})
				}
			}
			data["all_nodes"] = nodes
			data["all_nodes_count"] = len(nodes)
		}
		return data, nil
	case "nodes":
		maxNodes, _ := intPayload(payload, "max_nodes")
		if maxNodes <= 0 {
			maxNodes = 200
		}
		includeItems := boolPayloadDefault(payload, "include_items", false)
		keys, readErr := getTreeNodeKeys(tree)
		if readErr != nil {
			return nil, fmt.Errorf("get tree node keys: %w", readErr)
		}
		limited := keys
		truncated := false
		if len(limited) > maxNodes {
			limited = limited[:maxNodes]
			truncated = true
		}
		columns := getTreeColumnNames(tree)
		if columns == nil {
			columns = []string{}
		}
		headers := []string{}
		titles := map[string]string{}
		if len(columns) > 0 {
			headers, _ = tree.GetColumnHeaders()
			titles = getTreeColumnTitles(tree, columns, limited)
		}
		nodes := make([]map[string]interface{}, 0, len(limited))
		for _, key := range limited {
			if key == "" {
				continue
			}
			node := map[string]interface{}{"node_key": key, "text": getNodeText(tree, key, columns)}
			if value, readErr := tree.GetParent(key); readErr == nil {
				node["parent_key"] = value
			}
			if value, readErr := tree.GetHierarchyLevel(key); readErr == nil {
				node["level"] = value
			}
			if value, readErr := tree.IsFolder(key); readErr == nil {
				node["is_folder"] = value
			}
			if value, readErr := tree.IsFolderExpandable(key); readErr == nil {
				node["is_expandable"] = value
			}
			if value, readErr := tree.IsFolderExpanded(key); readErr == nil {
				node["is_expanded"] = value
			}
			if value, readErr := tree.GetNodeChildrenCount(key); readErr == nil {
				node["children_count"] = value
			}
			if includeItems && len(columns) > 0 {
				items := map[string]interface{}{}
				for _, column := range columns {
					column = strings.TrimSpace(column)
					if column == "" {
						continue
					}
					item := map[string]interface{}{}
					if value, readErr := tree.GetItemText(key, column); readErr == nil {
						item["text"] = value
					}
					if value, readErr := tree.GetItemType(key, column); readErr == nil {
						item["type"] = value
						item["type_name"] = map[int32]string{
							treeItemTypeHierarchy: "Hierarchy", treeItemTypeImage: "Image", treeItemTypeText: "Text",
							treeItemTypeBool: "Bool", treeItemTypeButton: "Button", treeItemTypeLink: "Link",
						}[value]
					}
					if len(item) > 0 {
						items[column] = item
					}
				}
				if len(items) > 0 {
					node["items"] = items
				}
			}
			nodes = append(nodes, node)
		}
		data := map[string]interface{}{
			"element_id": elementID, "node_count": len(nodes), "total_nodes": len(keys), "max_nodes": maxNodes,
			"truncated": truncated, "include_items": includeItems, "column_names": columns, "nodes": nodes,
			"IMPORTANT": "node_key values contain leading spaces (e.g. '         24'). You MUST pass them exactly as returned, including all leading spaces. Do NOT trim or strip spaces from node_key.",
		}
		if len(headers) > 0 {
			data["column_headers"] = headers
		}
		if len(titles) > 0 {
			data["column_titles"] = titles
		}
		return data, nil
	case "node_info":
		if _, readErr := tree.GetNodeTextByKey(nodeKey); readErr != nil {
			return nil, fmt.Errorf("node %q not found or cannot be read: %w", nodeKey, readErr)
		}
		data := map[string]interface{}{"text": getNodeText(tree, nodeKey, getTreeColumnNames(tree))}
		if value, readErr := tree.IsFolder(nodeKey); readErr == nil {
			data["is_folder"] = value
		}
		if value, readErr := tree.IsFolderExpanded(nodeKey); readErr == nil {
			data["is_expanded"] = value
		}
		if value, readErr := tree.IsFolderExpandable(nodeKey); readErr == nil {
			data["is_expandable"] = value
		}
		if value, readErr := tree.GetHierarchyLevel(nodeKey); readErr == nil {
			data["hierarchy_level"] = value
		}
		if value, readErr := tree.GetNodeIndex(nodeKey); readErr == nil {
			data["index"] = value
		}
		if value, readErr := tree.GetNodeAbapImage(nodeKey); readErr == nil && value != "" {
			data["icon"] = value
		}
		if value, readErr := tree.GetNodeToolTip(nodeKey); readErr == nil && value != "" {
			data["tooltip"] = value
		}
		return data, nil
	case "children":
		count, readErr := tree.GetNodeChildrenCount(nodeKey)
		if readErr != nil {
			return nil, readErr
		}
		keys, readErr := tree.GetSubNodesCol(nodeKey)
		if readErr != nil {
			return nil, readErr
		}
		columns := getTreeColumnNames(tree)
		children := make([]map[string]interface{}, 0, len(keys))
		for _, key := range keys {
			if key == "" {
				continue
			}
			child := map[string]interface{}{"node_key": key, "text": getNodeText(tree, key, columns)}
			if value, folderErr := tree.IsFolder(key); folderErr == nil {
				child["is_folder"] = value
			}
			children = append(children, child)
		}
		return map[string]interface{}{"children_count": count, "children_keys": keys, "children": children, "IMPORTANT": "node_key values contain leading spaces. Pass them exactly as returned."}, nil
	case "selected":
		value, readErr := tree.GetSelectedNodes()
		if readErr != nil {
			return nil, readErr
		}
		return map[string]interface{}{"selected_nodes": value}, nil
	case "columns":
		columns, readErr := tree.GetColumnNames()
		if readErr != nil {
			return nil, readErr
		}
		data := map[string]interface{}{"column_names": columns}
		keys, _ := getTreeNodeKeys(tree)
		if titles := getTreeColumnTitles(tree, columns, keys); len(titles) > 0 {
			data["column_titles"] = titles
		}
		return data, nil
	case "find_by_path":
		value, readErr := tree.GetNodeKeyByPath(path)
		if readErr != nil {
			return nil, readErr
		}
		return map[string]interface{}{"path": path, "node_key": value, "message": fmt.Sprintf("Resolved path '%s' to node '%s'", path, value)}, nil
	case "item_detail":
		itemName := rawStringPayload(payload, "item_name")
		if nodeKey == "" || itemName == "" {
			return nil, fmt.Errorf("node_key and item_name are required for tree item_detail")
		}
		data := map[string]interface{}{"node_key": nodeKey, "item_name": itemName}
		if value, readErr := tree.GetItemText(nodeKey, itemName); readErr == nil {
			data["text"] = value
		}
		if value, readErr := tree.GetItemType(nodeKey, itemName); readErr == nil {
			data["item_type"] = value
			data["item_type_name"] = map[int32]string{
				treeItemTypeHierarchy: "Hierarchy", treeItemTypeImage: "Image", treeItemTypeText: "Text",
				treeItemTypeBool: "Bool", treeItemTypeButton: "Button", treeItemTypeLink: "Link",
			}[value]
		}
		if value, readErr := tree.GetItemToolTip(nodeKey, itemName); readErr == nil && value != "" {
			data["tooltip"] = value
		}
		if value, readErr := tree.GetItemTextColor(nodeKey, itemName); readErr == nil {
			data["text_color"] = value
		}
		if value, readErr := tree.GetItemStyle(nodeKey, itemName); readErr == nil {
			data["style"] = value
		}
		if value, readErr := tree.GetIsDisabled(nodeKey, itemName); readErr == nil {
			data["is_disabled"] = value
		}
		if value, readErr := tree.GetIsEditable(nodeKey, itemName); readErr == nil {
			data["is_editable"] = value
		}
		if value, readErr := tree.GetIsHighLighted(nodeKey, itemName); readErr == nil {
			data["is_highlighted"] = value
		}
		return data, nil
	default:
		return nil, fmt.Errorf("unsupported tree read action %q", readAction)
	}
}
