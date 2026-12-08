package handle

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// ============================================================
// 树控件工具处理器
// ============================================================

// expandedNodeChildPreviewLimit 展开节点后，直接子节点预览的最大条数。
// 超过此数量时响应会被截断，避免大型树在单次响应中淹没展开动作的结果。
const expandedNodeChildPreviewLimit = 50

func getTreeNodeKeys(tree *sapgui.GuiTree) ([]string, error) {
	keys, err := tree.GetNodesCol()
	if err == nil {
		return keys, nil
	}
	return tree.GetAllNodeKeys()
}

// getNodeText retrieves the display text for a tree node.
// Handles all tree types: Simple (0), List (1), Column (2).
// For Column Trees, text lives in column items. For List Trees, items are
// accessed by numeric index ("1", "2", ...) rather than column names.
func getNodeText(tree *sapgui.GuiTree, nodeKey string, columnNames []string) string {
	if text, err := tree.GetNodeTextByKey(nodeKey); err == nil && strings.TrimSpace(text) != "" {
		return text
	} else {
		slog.Debug("getNodeText: GetNodeTextByKey result", "nodeKey", nodeKey, "text", text, "err", err)
	}
	if path, err := tree.GetNodePathByKey(nodeKey); err == nil && path != "" {
		if text, err := tree.GetNodeTextByPath(path); err == nil && strings.TrimSpace(text) != "" {
			return text
		}
	}
	if len(columnNames) > 0 {
		// Try hierarchy column first (item type 0)
		for _, col := range columnNames {
			col = strings.TrimSpace(col)
			if col == "" {
				continue
			}
			itemType, typeErr := tree.GetItemType(nodeKey, col)
			if typeErr != nil {
				slog.Debug("getNodeText: GetItemType failed", "nodeKey", nodeKey, "col", col, "err", typeErr)
				continue
			}
			if itemType == treeItemTypeHierarchy {
				if text, err := tree.GetItemText(nodeKey, col); err == nil && strings.TrimSpace(text) != "" {
					return text
				} else {
					slog.Debug("getNodeText: hierarchy col GetItemText empty", "nodeKey", nodeKey, "col", col, "text", text, "err", err)
				}
			}
		}
		// Fall back to first column with non-empty text
		for _, col := range columnNames {
			col = strings.TrimSpace(col)
			if col == "" {
				continue
			}
			if text, err := tree.GetItemText(nodeKey, col); err == nil && strings.TrimSpace(text) != "" {
				return text
			} else {
				slog.Debug("getNodeText: fallback col GetItemText empty", "nodeKey", nodeKey, "col", col, "text", text, "err", err)
			}
		}
	}
	// For List Trees (type 1): items are accessed by numeric index, not column name.
	// Try numeric item names "1", "2", "3" etc.
	if itemCount, err := tree.GetListTreeNodeItemCount(nodeKey); err == nil && itemCount > 0 {
		for i := int32(1); i <= itemCount; i++ {
			itemName := fmt.Sprintf("%d", i)
			if text, err := tree.GetItemText(nodeKey, itemName); err == nil && strings.TrimSpace(text) != "" {
				return text
			}
		}
	}
	// Try common item names for Simple/List trees
	for _, fallbackCol := range []string{"Column1", "&Hierarchy", "&1"} {
		if text, err := tree.GetItemText(nodeKey, fallbackCol); err == nil && strings.TrimSpace(text) != "" {
			return text
		}
	}
	if tip, err := tree.GetNodeToolTip(nodeKey); err == nil && strings.TrimSpace(tip) != "" {
		return tip
	}
	slog.Debug("getNodeText: all methods returned empty", "nodeKey", nodeKey, "columnNames", columnNames)
	return ""
}

// getTreeColumnNames returns column names for the tree, or nil if unavailable.
func getTreeColumnNames(tree *sapgui.GuiTree) []string {
	cols, err := tree.GetColumnNames()
	if err != nil {
		return nil
	}
	return cols
}

// getTreeColumnTitles resolves human-readable titles for each column name.
// It tries GetColumnTitles, GetColumnTitleFromName, and falls back to probing
// icon/tooltip from the first available node key.
func getTreeColumnTitles(tree *sapgui.GuiTree, columnNames []string, sampleNodeKeys []string) map[string]string {
	titles := make(map[string]string, len(columnNames))
	if len(columnNames) == 0 {
		return titles
	}

	if rawTitles, err := tree.GetColumnTitles(); err == nil {
		for i, title := range rawTitles {
			title = strings.TrimSpace(title)
			if i < len(columnNames) && title != "" {
				col := strings.TrimSpace(columnNames[i])
				if col != "" {
					titles[col] = title
				}
			}
		}
	}

	if len(titles) < len(columnNames) {
		for _, col := range columnNames {
			col = strings.TrimSpace(col)
			if col == "" || titles[col] != "" {
				continue
			}
			if title, err := tree.GetColumnTitleFromName(col); err == nil && title != "" {
				titles[col] = title
			}
		}
	}

	// Probe icon/tooltip from a leaf node (non-folder) because folder nodes often
	// have different icons than leaf nodes for the same column (e.g. SPRO tree:
	// folder col "1" = Structure icon, leaf col "1" = Execute icon).
	if len(sampleNodeKeys) > 0 && len(titles) < len(columnNames) {
		probeKey := ""
		for _, k := range sampleNodeKeys {
			if k == "" {
				continue
			}
			if isFolder, err := tree.IsFolder(k); err == nil && !isFolder {
				probeKey = k
				break
			}
		}
		if probeKey == "" {
			probeKey = sampleNodeKeys[0]
		}
		for _, col := range columnNames {
			col = strings.TrimSpace(col)
			if col == "" || titles[col] != "" {
				continue
			}
			itemType, _ := tree.GetItemType(probeKey, col)
			img, _ := tree.GetAbapImage(probeKey, col)
			tip, _ := tree.GetItemToolTip(probeKey, col)

			if itemType == treeItemTypeButton || itemType == treeItemTypeLink {
				if img != "" {
					if desc := sapIconDescription(img); desc != "" {
						titles[col] = desc
						continue
					}
				}
				if tip != "" {
					titles[col] = tip
				}
			} else {
				if tip != "" {
					titles[col] = tip
				} else if img != "" {
					if desc := sapIconDescription(img); desc != "" {
						titles[col] = desc
					}
				}
			}
		}
	}

	return titles
}

// SAP GUI Tree item type constants (from SAP GUI Scripting API documentation):
//
//	trvTreeStructureHierarchy = 0
//	trvTreeStructureImage     = 1
//	trvTreeStructureText      = 2
//	trvTreeStructureBool      = 3
//	trvTreeStructureButton    = 4
//	trvTreeStructureLink      = 5
const (
	treeItemTypeHierarchy = 0
	treeItemTypeImage     = 1
	treeItemTypeText      = 2
	treeItemTypeBool      = 3
	treeItemTypeButton    = 4
	treeItemTypeLink      = 5
)

// interactiveItemInfo describes a single interactive column item with its title.
type interactiveItemInfo struct {
	ItemName string `json:"item_name"`
	Title    string `json:"title,omitempty"`
}

// formatClickableTitles formats clickable items as a readable summary for hints.
func formatClickableTitles(items []interactiveItemInfo) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		if item.Title != "" {
			parts = append(parts, fmt.Sprintf("%s=%s", item.ItemName, item.Title))
		} else {
			parts = append(parts, item.ItemName)
		}
	}
	return strings.Join(parts, ", ")
}

// findInteractiveItemsWithTitles returns structured interactive items for a node,
// including resolved titles so AI can distinguish between actions (e.g. Execute vs Documentation).
// It probes icon/tooltip directly from the target node itself, because in trees like SPRO
// different nodes can have different icons in the same column.
func findInteractiveItemsWithTitles(tree *sapgui.GuiTree, nodeKey string, columnNames []string, columnTitles map[string]string) map[string][]interactiveItemInfo {
	result := map[string][]interactiveItemInfo{}
	for _, col := range columnNames {
		col = strings.TrimSpace(col)
		if col == "" {
			continue
		}
		itemType, err := tree.GetItemType(nodeKey, col)
		if err != nil {
			continue
		}
		if itemType != treeItemTypeLink && itemType != treeItemTypeButton {
			continue
		}

		// Resolve title: prefer icon from THIS node (not global columnTitles which may come from a different node)
		title := ""
		if img, err := tree.GetAbapImage(nodeKey, col); err == nil && img != "" {
			slog.Debug("findInteractiveItemsWithTitles: GetAbapImage", "nodeKey", nodeKey, "col", col, "img", img, "desc", sapIconDescription(img))
			title = sapIconDescription(img)
		}
		if title == "" {
			if tip, err := tree.GetItemToolTip(nodeKey, col); err == nil && tip != "" {
				title = tip
			}
		}
		if title == "" {
			title = columnTitles[col]
		}

		info := interactiveItemInfo{ItemName: col, Title: title}
		switch itemType {
		case treeItemTypeLink:
			result["clickable"] = append(result["clickable"], info)
		case treeItemTypeButton:
			result["pressable"] = append(result["pressable"], info)
		}
	}
	return result
}

// ============================================================
// 统一树控件调度器 (Unified Tree Dispatchers)
// ============================================================

// TreeNodeHandler 统一树控件操作调度器。
// 节点级 action: "expand" | "collapse" | "select" | "double_click" | "set_top" | "get_top"
// 项目级 action (需要 item_name): "item_select" | "item_double_click" | "item_press_button" | "item_click_link" | "item_checkbox" | "item_ensure_visible"
// TreeHandler routes all public tree operations through operation + action.
func (s *Server) TreeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	operation := request.GetString("operation", "")
	if operation == "" {
		return ErrorResponse("operation is required (read|node|item|context_menu)")
	}

	switch operation {
	case "read":
		return s.handleTreeRead(ctx, request)
	case "node":
		return s.handleTreeNode(ctx, request)
	case "item":
		return s.handleTreeItem(ctx, request)
	case "context_menu":
		return s.handleTreeContextMenu(ctx, request)
	default:
		return ErrorResponse("Unknown operation '%s'. Supported: read, node, item, context_menu", operation)
	}
}

func (s *Server) handleTreeNode(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (expand|collapse|select|double_click|set_top|get_top|item_select|item_double_click|item_press_button|item_click_link|item_checkbox|item_ensure_visible)")
	}

	nodeKey := request.GetString("node_key", "")
	if action != "get_top" && nodeKey == "" {
		return ErrorResponse("node_key is required for action '%s'", action)
	}
	itemName := request.GetString("item_name", "")
	if strings.HasPrefix(action, "item_") && itemName == "" {
		return ErrorResponse("item_name is required for action '%s'", action)
	}
	if action == "item_checkbox" {
		if _, err := request.RequireBool("checked"); err != nil {
			return ErrorResponse("checked is required for action 'item_checkbox': %v", err)
		}
	}
	if action == "get_top" {
		return s.treePipeReadResult(ctx, request, elementID, "read_get_top", "tree_node_get_top", nil)
	}
	payload := map[string]interface{}{
		"node_key":  nodeKey,
		"item_name": itemName,
		"checked":   request.GetBool("checked", false),
	}
	if action == "item_press_button" {
		sessionID, missingSession := s.requirePipeFastSessionID(request, "tree_item_press_button", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		if confirmation, allowed := s.requireActionConfirmation(request, "tree", "item.press_button", sessionID, elementID+"|"+nodeKey+"|"+itemName, payload); !allowed {
			return confirmation, nil
		}
	}
	return s.treePipeDispatchResult(ctx, request, elementID, action, "tree_node_"+action, nodeKey, itemName, payload)
}

// TreeItemHandler 统一项目级操作调度器（兼容入口，内部经 pipe worker 派发）。
// 支持 action: "select" | "double_click" | "press_button" | "click_link" | "checkbox" | "ensure_visible"
func (s *Server) handleTreeItem(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	nodeKey, err := request.RequireString("node_key")
	if err != nil {
		return ErrorResponse("node_key is required: %v", err)
	}
	itemName, err := request.RequireString("item_name")
	if err != nil {
		return ErrorResponse("item_name is required: %v", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (select|double_click|press_button|click_link|checkbox|ensure_visible)")
	}
	if action == "checkbox" {
		if _, err := request.RequireBool("checked"); err != nil {
			return ErrorResponse("checked is required for action 'checkbox': %v", err)
		}
	}
	treeAction := "item_" + action
	payload := map[string]interface{}{
		"node_key":  nodeKey,
		"item_name": itemName,
		"checked":   request.GetBool("checked", false),
	}
	if action == "press_button" {
		sessionID, missingSession := s.requirePipeFastSessionID(request, "tree_item_press_button", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		if confirmation, allowed := s.requireActionConfirmation(request, "tree", "item.press_button", sessionID, elementID+"|"+nodeKey+"|"+itemName, payload); !allowed {
			return confirmation, nil
		}
	}
	return s.treePipeDispatchResult(ctx, request, elementID, treeAction, "tree_"+treeAction, nodeKey, itemName, payload)
}

// TreeContextMenuHandler 统一上下文菜单调度器。
// 支持 target: "default" | "node" | "item" | "header"
func (s *Server) handleTreeContextMenu(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	target := request.GetString("target", "")
	if target == "" {
		return ErrorResponse("target is required (default|node|item|header)")
	}

	nodeKey := request.GetString("node_key", "")
	itemName := request.GetString("item_name", "")

	// Validate required params per target
	switch target {
	case "node":
		if nodeKey == "" {
			return ErrorResponse("node_key is required for target 'node'")
		}
	case "item":
		if nodeKey == "" {
			return ErrorResponse("node_key is required for target 'item'")
		}
		if itemName == "" {
			return ErrorResponse("item_name is required for target 'item'")
		}
	case "header":
		if itemName == "" {
			return ErrorResponse("item_name is required for target 'header'")
		}
	case "default":
		// no extra params needed
	default:
		return ErrorResponse("Unknown target '%s'. Supported: default, node, item, header", target)
	}
	treeAction := "context_" + target
	return s.treePipeDispatchResult(ctx, request, elementID, treeAction, "tree_context_menu", nodeKey, itemName, map[string]interface{}{
		"node_key":  nodeKey,
		"item_name": itemName,
		"target":    target,
	})
}

// TreeReadHandler 统一树读取操作调度器。
// 支持 action: "info" | "nodes" | "node_info" | "children" | "selected" | "columns" | "find_by_path"
func (s *Server) treePipeDispatchResult(ctx context.Context, request mcp.CallToolRequest, elementID, treeAction, actionName, nodeKey, itemName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID := requestSessionID(request)
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return treePipeErrorResponse(actionName, elementID, nodeKey, itemName, "", "missing_session", "missing_session_id", nil, "Cannot execute tree action through pipe worker: session_id is required.")
	}

	call, err := s.callTreePipeWorker(ctx, sessionID, elementID, treeAction, payload)
	worker := pipeWorkerResultMap(call, "tree-"+treeAction, sessionID)
	if err != nil {
		return treePipeErrorResponse(actionName, elementID, nodeKey, itemName, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute %s on %s through pipe worker: %v", actionName, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return treePipeErrorResponse(actionName, elementID, nodeKey, itemName, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to execute tree action."), call.Response.Data)
	}

	result := map[string]interface{}{
		"success":             true,
		"action":              actionName,
		"element_id":          elementID,
		"session_id":          sessionID,
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"debug_safe_dispatch": true,
		"message":             fmt.Sprintf("Tree action '%s' dispatched through pipe worker", treeAction),
	}
	if nodeKey != "" {
		result["node_key"] = nodeKey
	}
	if itemName != "" {
		result["item_name"] = itemName
	}
	if strings.HasPrefix(treeAction, "context_") {
		result["next_step_hint"] = "Context menu should be open. Use context_menu_select by func_code or text to choose an item."
	} else if treeAction == "expand" {
		result["next_step_hint"] = "Read tree operation=read action=children or nodes to inspect the expanded branch."
	} else {
		result["next_step_hint"] = "Read inspect_sap_gui view=tree, inspect_sap_gui view=statusbar, or tree read actions if the next SAP GUI state is needed."
	}
	return SuccessResponse(result)
}

func (s *Server) callTreePipeWorker(ctx context.Context, sessionID, elementID, treeAction string, payload map[string]interface{}) (pipeWorkerCallResult, error) {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["element_id"] = elementID
	payload["tree_action"] = treeAction
	return s.callPipeWorker(ctx, "tree-"+treeAction, sessionID, pipeWorkerRequest{
		Tool:    "tree",
		Action:  "dispatch",
		Payload: payload,
	}, pipeWorkerRequestTimeout())
}

func treePipeErrorResponse(actionName, elementID, nodeKey, itemName, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	var extra map[string]interface{}
	if nodeKey != "" || itemName != "" {
		extra = map[string]interface{}{}
		if nodeKey != "" {
			extra["node_key"] = nodeKey
		}
		if itemName != "" {
			extra["item_name"] = itemName
		}
	}
	return buildPipeErrorResponse(pipeErrorOpts{
		action:          actionName,
		sessionID:       sessionID,
		elementID:       elementID,
		waitState:       waitState,
		errorCode:       errorCode,
		message:         message,
		recoveryHint:    "The MCP coordinator stayed healthy. Retry after checking SAP GUI state with check_gui_busy, inspect_sap_gui view=statusbar, tree read, or inspect_sap_gui view=tree.",
		worker:          worker,
		extra:           extra,
		workerResponses: workerResponses,
	})
}

func (s *Server) handleTreeRead(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	action := request.GetString("action", "")
	if action == "" {
		return ErrorResponse("action is required (info|nodes|node_info|children|selected|columns|find_by_path|item_detail)")
	}

	nodeKey := request.GetString("node_key", "")
	path := request.GetString("path", "")
	switch action {
	case "node_info", "children":
		if nodeKey == "" {
			return ErrorResponse("node_key is required for action '%s'", action)
		}
	case "find_by_path":
		if path == "" {
			return ErrorResponse("path is required for action 'find_by_path'")
		}
	case "item_detail":
		if nodeKey == "" || request.GetString("item_name", "") == "" {
			return ErrorResponse("node_key and item_name are required for action 'item_detail'")
		}
	case "info", "nodes", "selected", "columns":
	default:
		return ErrorResponse("Unknown action '%s'. Supported: info, nodes, node_info, children, selected, columns, find_by_path, item_detail", action)
	}

	payload := map[string]interface{}{
		"node_key":      nodeKey,
		"path":          path,
		"item_name":     request.GetString("item_name", ""),
		"max_nodes":     request.GetInt("max_nodes", 200),
		"include_items": request.GetBool("include_items", false),
	}
	return s.treePipeReadResult(ctx, request, elementID, "read_"+action, "tree_read."+action, payload)
}

func (s *Server) treePipeReadResult(ctx context.Context, request mcp.CallToolRequest, elementID, treeAction, actionName string, payload map[string]interface{}) (*mcp.CallToolResult, error) {
	sessionID := canonicalSessionIDInput(requestSessionID(request))
	if sessionID == "" {
		return treePipeErrorResponse(actionName, elementID, "", "", "", "missing_session", "missing_session_id", nil, "Cannot read tree state through pipe worker: session_id is required.")
	}
	call, err := s.callTreePipeWorker(ctx, sessionID, elementID, treeAction, payload)
	worker := pipeWorkerResultMap(call, "tree-"+treeAction, sessionID)
	if err != nil {
		return treePipeErrorResponse(actionName, elementID, "", "", sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to execute %s on %s through pipe worker: %v", actionName, responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return treePipeErrorResponse(actionName, elementID, "", "", sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to read tree state."), call.Response.Data)
	}
	result := map[string]interface{}{
		"success":         true,
		"action":          actionName,
		"element_id":      elementID,
		"session_id":      sessionID,
		"dispatch_method": "pipe_worker",
		"worker":          worker,
	}
	for key, value := range call.Response.Data {
		result[key] = value
	}
	return SuccessResponse(result)
}
