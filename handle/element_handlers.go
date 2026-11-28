package handle

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// ComboEntry represents a single entry in a ComboBox dropdown.
type ComboEntry struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

const comboEntryPreviewLimit = 20

// TreeNode represents a GUI component entry inside the DOM tree response.
type TreeNode struct {
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Type              string             `json:"type"`
	EffectiveType     string             `json:"effective_type,omitempty"`
	ShellSubType      string             `json:"shell_sub_type,omitempty"`
	TreePreviewHint   string             `json:"tree_preview_hint,omitempty"`
	WrapperHint       string             `json:"wrapper_hint,omitempty"`
	Text              string             `json:"text,omitempty"`
	Selected          *bool              `json:"selected,omitempty"`
	Key               string             `json:"key,omitempty"`
	Entries           []ComboEntry       `json:"entries,omitempty"`
	EntryCount        int                `json:"entry_count,omitempty"`
	Changeable        *bool              `json:"changeable,omitempty"`
	IsInteractive     bool               `json:"is_interactive,omitempty"`
	Required          *bool              `json:"required,omitempty"`
	ReadOnly          *bool              `json:"read_only,omitempty"`
	MaxLength         int                `json:"max_length,omitempty"`
	HasDefaultValue   bool               `json:"has_default_value,omitempty"`
	Children          []*TreeNode        `json:"children,omitempty"`
	ChildrenError     string             `json:"children_error,omitempty"`
	ChildrenCount     int                `json:"children_count,omitempty"`
	TreePreview       []*TreePreviewItem `json:"tree_preview,omitempty"`
	TreePreviewTotal  int                `json:"tree_preview_total,omitempty"`
	TreePreviewError  string             `json:"tree_preview_error,omitempty"`
	InnerShellID      string             `json:"inner_shell_id,omitempty"`
	InnerShellType    string             `json:"inner_shell_type,omitempty"`
	InnerShellSubType string             `json:"inner_shell_sub_type,omitempty"`
}

// TreePreviewItem is a shallow preview of a GuiTree node embedded inside its tree_preview field.
// Children carries the nested parent-child relationship directly — folders contain their loaded
// descendants so the AI reads the hierarchy without joining on node keys.
// Level is the absolute hierarchy depth as reported by SAP.
// IsExpanded is only meaningful when IsFolder is true and is omitted for leaves.
type TreePreviewItem struct {
	NodeKey    string             `json:"node_key"`
	Text       string             `json:"text,omitempty"`
	Level      int32              `json:"level"`
	IsFolder   bool               `json:"is_folder"`
	IsExpanded *bool              `json:"is_expanded,omitempty"`
	Actions    []string           `json:"actions,omitempty"`
	Children   []*TreePreviewItem `json:"children,omitempty"`
}

const treePreviewMaxNodes = 20

func buildGuiTreeScreenSummary(screenInfo map[string]interface{}, windowCtx *windowContext) map[string]interface{} {
	screen := map[string]interface{}{}
	if window := cloneWindowContext(windowCtx); window != nil {
		screen["window"] = window
	}
	if transaction, _ := screenInfo["transaction"].(string); transaction != "" {
		screen["transaction"] = transaction
	}

	statusbar := map[string]interface{}{
		"has_message": false,
	}
	if hasMessage, ok := screenInfo["has_statusbar_message"].(bool); ok {
		statusbar["has_message"] = hasMessage
	}
	if text, _ := screenInfo["statusbar_text"].(string); text != "" {
		statusbar["text"] = text
	}
	screen["statusbar"] = statusbar
	return screen
}

// getScreenInfo returns screen metadata for the resolved window.
func (s *Server) getScreenInfo(session *sapgui.GuiSession, windowCtx *windowContext) map[string]interface{} {
	info := map[string]interface{}{}
	windowID := "wnd[0]"
	if windowCtx != nil && windowCtx.ID != "" {
		windowID = windowCtx.ID
		info["window_id"] = responseElementID(windowCtx.ID)
		info["window_type"] = windowCtx.Type
		if windowCtx.Title != "" {
			info["title"] = windowCtx.Title
		}
		if windowCtx.IsPopupDialog {
			info["is_popup_dialog"] = true
			if windowCtx.PopupDialogText != "" {
				info["popup_dialog_text"] = windowCtx.PopupDialogText
			}
		}
	}

	if sessionInfo, err := session.Info(); err == nil {
		info["transaction"] = sessionInfo.Transaction()
		sessionInfo.Release()
	}

	if _, ok := info["title"]; !ok {
		if comp, err := session.FindById(windowID + "/titl"); err == nil {
			if titl := comp.AsGuiTitlebar(); titl != nil {
				if title, err := titl.Text(); err == nil {
					info["title"] = title
				}
			}
			comp.Release()
		}
	}

	if comp, err := session.FindById(windowID + "/sbar"); err == nil {
		if sbar := comp.AsGuiStatusbar(); sbar != nil {
			if text, err := sbar.Text(); err == nil && text != "" {
				info["has_statusbar_message"] = true
				info["statusbar_text"] = text
			} else {
				info["has_statusbar_message"] = false
			}
		}
		comp.Release()
	}

	return info
}

// screenProbeCanDescend reports whether the lightweight send_command probe may
// recurse into a node. The probe walks ordinary visual containers (splitters,
// subscreen containers) to reach selection-screen fields, but stops at expensive
// data controls — shell family, grid, tree, table, editors — whose subtrees drive
// the bulk of the full DOM walk cost. Derivation is based on the already-resolved
// type strings, so it triggers no extra COM read.
func screenProbeCanDescend(compType, effectiveType string) bool {
	for _, t := range []string{compType, effectiveType} {
		if t == "" {
			continue
		}
		// GuiContainerShell is a plain container that hosts real controls (it is
		// deliberately excluded from the shell family by isShellFamilyType), so the
		// probe must descend into it to reach input fields.
		if t == "GuiContainerShell" {
			continue
		}
		if strings.Contains(t, "Shell") ||
			strings.Contains(t, "Grid") ||
			strings.Contains(t, "Tree") ||
			strings.Contains(t, "Table") ||
			strings.Contains(t, "Textedit") ||
			strings.Contains(t, "AbapEditor") {
			return false
		}
	}
	return true
}

// buildGuiTree builds a GUI component tree.
// filter: "all" includes every visible node; "actionable" keeps nodes useful for user actions.
// probe: when true, the walk prunes expensive data-control subtrees (shell/grid/tree/table/editor)
// and skips tree-preview / inner-shell attachment — the lightweight send_command screen probe path.
func (s *Server) buildGuiTree(collection *sapgui.GuiComponentCollection, depth, maxDepth int, filter string, probe bool) (*TreeNode, error) {
	if collection == nil || depth > maxDepth {
		return nil, nil
	}

	count, countErr := collection.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count GUI tree children: %w", countErr)
	}
	children := make([]*TreeNode, 0, count)

	for i := 0; i < int(count); i++ {
		comp, err := collection.ElementAt(i)
		if err != nil {
			slog.Warn("Failed to get element", "index", i, "error", err)
			continue
		}
		id := observableComponentID(comp)
		typeInfo := comp.ResolveTypeInfo()
		compType := typeInfo.RawType
		name := observableComponentName(comp)

		// Drop menubar and statusbar pane children from the DOM tree. Menus are
		// covered by select_menu / get_menu_info; statusbar text is surfaced via
		// screen_info.statusbar_text, so the pane[*] subtree is pure noise.
		if shouldSkipInDomTree(id) {
			comp.Release()
			continue
		}

		// In actionable mode, skip nodes that cannot be operated on directly.
		if filter == "actionable" {
			nonInteractive := false
			switch compType {
			case "GuiLabel", "GuiTitlebar", "GuiMenubar", "GuiBox":
				nonInteractive = true
			case "GuiMenu":
				if menu := comp.AsGuiMenu(); menu != nil {
					enabled, known := menuAvailability(menu)
					nonInteractive = known && !enabled
				}
			}
			if name == "tbar[0]" {
				nonInteractive = true
			}
			if nonInteractive {
				comp.Release()
				continue
			}
		}
		if compType == "GuiButton" {
			if vc := comp.AsGuiVComponent(); vc != nil {
				if changeable, err := vc.Changeable(); err == nil && !changeable {
					comp.Release()
					continue
				}
			}
		}
		if compType == "GuiMenu" {
			if menu := comp.AsGuiMenu(); menu != nil {
				if enabled, known := menuAvailability(menu); known && !enabled {
					comp.Release()
					continue
				}
			}
		}
		effectiveType := typeInfo.EffectiveType
		shellSubType := typeInfo.SubType

		node := &TreeNode{
			ID:   id,
			Name: name,
			Type: compType,
		}
		if effectiveType != "" && effectiveType != compType {
			node.EffectiveType = effectiveType
		}
		if shellSubType != "" {
			node.ShellSubType = shellSubType
		}
		if compType == "GuiCustomControl" {
			node.WrapperHint = "GuiCustomControl is a wrapper. Inspect its children to find the actual interactive control."
		}

		node.IsInteractive = isInteractiveType(compType, effectiveType, shellSubType)
		if vc := comp.AsGuiVComponent(); vc != nil {
			if changeable, err := vc.Changeable(); err == nil {
				node.Changeable = &changeable
			}
		}

		switch compType {
		case "GuiLabel":
			if label := comp.AsGuiLabel(); label != nil {
				if text, err := label.Text(); err == nil && text != "" {
					node.Text = text
				} else if displayed, err := label.DisplayedText(); err == nil && strings.TrimSpace(displayed) != "" {
					node.Text = strings.TrimSpace(displayed)
				}
				if node.Text == "" {
					if vc := comp.AsGuiVComponent(); vc != nil {
						if tooltip, err := vc.Tooltip(); err == nil && tooltip != "" {
							node.Text = tooltip
						}
					}
				}
			}
		case "GuiButton":
			if btn := comp.AsGuiButton(); btn != nil {
				if tooltip, err := btn.Tooltip(); err == nil && tooltip != "" {
					node.Text = tooltip
				}
			}
		case "GuiCheckBox":
			if cb := comp.AsGuiCheckBox(); cb != nil {
				if text, err := cb.Text(); err == nil {
					node.Text = text
				}
				if selected, err := cb.Selected(); err == nil {
					node.Selected = &selected
				}
			}
		case "GuiRadioButton":
			if rb := comp.AsGuiRadioButton(); rb != nil {
				if text, err := rb.Text(); err == nil {
					node.Text = text
				}
				if selected, err := rb.Selected(); err == nil {
					node.Selected = &selected
				}
			}
		case "GuiComboBox":
			if combo := comp.AsGuiComboBox(); combo != nil {
				if text, err := combo.Text(); err == nil {
					node.Text = text
				}
				if key, err := combo.Key(); err == nil && key != "" {
					node.Key = key
				}
				if items, err := combo.AllItems(); err == nil && len(items) > 0 {
					node.EntryCount = len(items)
					limit := comboEntryPreviewLimit
					if len(items) < limit {
						limit = len(items)
					}
					comboEntries := make([]ComboEntry, 0, limit)
					for i := 0; i < limit; i++ {
						comboEntries = append(comboEntries, ComboEntry{Key: items[i].Key, Text: items[i].Text})
					}
					node.Entries = comboEntries
				}
				if required, err := combo.Required(); err == nil {
					node.Required = &required
				}
				if readOnly, err := combo.IsReadOnly(); err == nil {
					node.ReadOnly = &readOnly
				}
				if node.Key != "" || node.Text != "" || node.EntryCount > 0 {
					node.HasDefaultValue = true
				}
			}
		case "GuiTextField":
			if textField := comp.AsGuiTextField(); textField != nil {
				populateTextFieldNode(node, textField, true)
			}
		case "GuiCTextField":
			if textField := comp.AsGuiCTextField(); textField != nil {
				populateTextFieldNode(node, &textField.GuiTextField, true)
			}
		case "GuiPasswordField":
			if textField := comp.AsGuiPasswordField(); textField != nil {
				populateTextFieldNode(node, &textField.GuiTextField, false)
			}
		case "GuiTab":
			if tab := comp.AsGuiTab(); tab != nil {
				if text, err := tab.Text(); err == nil {
					node.Text = text
				}
			}
		case "GuiTitlebar":
			if tb := comp.AsGuiTitlebar(); tb != nil {
				if text, err := tb.Text(); err == nil {
					node.Text = text
				}
			}
		case "GuiBox":
			if box := comp.AsGuiBox(); box != nil {
				if text, err := box.Text(); err == nil {
					node.Text = text
				}
			}
		default:
		}

		// Recurse into containers and controls that can expose children. In probe
		// mode, prune descent into expensive data-control subtrees.
		isContainer, _ := comp.IsContainer()
		if (isContainer || s.canHaveChildrenType(compType)) &&
			(!probe || screenProbeCanDescend(compType, effectiveType)) {
			container := &sapgui.GuiContainer{GuiComponent: *comp}
			childCollection, err := container.Children()
			if err != nil {
				node.ChildrenError = fmt.Sprintf("Failed to get children: %v", err)
			} else if childCollection != nil {
				if childCount, countErr := childCollection.Count(); countErr != nil {
					node.ChildrenError = fmt.Sprintf("Failed to count children: %v", countErr)
				} else {
					node.ChildrenCount = int(childCount)
				}
				if childTree, err := s.buildGuiTree(childCollection, depth+1, maxDepth, filter, probe); err == nil && childTree != nil {
					node.Children = childTree.Children
				}
				childCollection.Release()
			}
		}

		effective := effectiveType
		if effective == "" {
			effective = compType
		}
		// attachTreePreview / attachInnerShellInfo perform deep reads (tree preview
		// up to 20 nodes, custom-control inner FindById). Skip them in probe mode.
		if !probe {
			if effective == "GuiTree" {
				s.attachTreePreview(node, comp)
			}
			if compType == "GuiCustomControl" {
				s.attachInnerShellInfo(node)
			}
		}
		if compType == "GuiShell" {
			switch effective {
			case "GuiTextedit":
				node.WrapperHint = "GuiShell with EffectiveType=GuiTextedit. Use the 'textedit' tool on this element_id."
			case "GuiAbapEditor":
				node.WrapperHint = "GuiShell with EffectiveType=GuiAbapEditor. Use the 'abap_editor' tool on this element_id."
			}
		}

		children = append(children, node)
		comp.Release()
	}

	return &TreeNode{
		Type:     "GuiComponentCollection",
		Children: children,
	}, nil
}

func populateTextFieldNode(node *TreeNode, textField *sapgui.GuiTextField, includeText bool) {
	if node == nil || textField == nil {
		return
	}
	if includeText {
		if text, err := textField.Text(); err == nil {
			node.Text = text
			if text != "" {
				if changeable, err := textField.Changeable(); err == nil && changeable {
					node.HasDefaultValue = true
				}
			}
		}
	}
	if required, err := textField.Required(); err == nil {
		node.Required = &required
	}
	if readOnly, err := textField.IsReadOnly(); err == nil {
		node.ReadOnly = &readOnly
	}
	if maxLen, err := textField.MaxLength(); err == nil && maxLen > 0 {
		node.MaxLength = maxLen
	}
}

// attachTreePreview reads up to treePreviewMaxNodes nodes from a GuiTree and
// attaches them to the DOM node as a nested structure so callers see the
// parent-child hierarchy directly — folders carry their loaded descendants
// under `children`, matching how a human reads the tree on screen.
//
// sapIconDescription maps common SAP ABAP icon codes to human-readable descriptions.
func sapIconDescription(icon string) string {
	m := map[string]string{
		"@0L@": "Execute",
		"@5F@": "Documentation",
		"@0P@": "Structure",
		"@0S@": "Release Notes",
		"@3J@": "Status",
		"@0K@": "Note",
		"@01@": "Checked",
		"@02@": "Unchecked",
		"@03@": "Positive",
		"@04@": "Negative",
		"@05@": "Information",
		"@06@": "Warning",
		"@08@": "Create",
		"@09@": "Display",
		"@0A@": "Change",
		"@0B@": "Delete",
		"@0D@": "Transport",
		"@0E@": "Save",
		"@0F@": "Exit",
		"@0G@": "Cancel",
		"@0H@": "Back",
		"@0I@": "Print",
		"@0J@": "Search",
		"@0M@": "Copy",
		"@0N@": "Paste",
		"@0O@": "Cut",
		"@0Q@": "Hierarchy",
		"@0R@": "Detail",
		"@10@": "Expand",
		"@11@": "Collapse",
		"@15@": "Execute",
		"@16@": "Sort Descending",
		"@17@": "Filter",
		"@1B@": "Refresh",
		"@2L@": "LED Green",
		"@2M@": "LED Yellow",
		"@2N@": "LED Red",
		"@3P@": "Folder",
		"@3Q@": "Document",
		"@4A@": "Locked",
		"@4B@": "Unlocked",
		"@5B@": "Complete",
		"@5C@": "Incomplete",
		"@3A@": "Synchronized",
		"@5D@": "Hint",
		"@5E@": "Link",
	}
	if desc, ok := m[icon]; ok {
		return desc
	}
	return ""
}

// SAP only loads a folder's children after it has been expanded, so the node
// set here reflects the *current expansion state* of the tree, not its full
// logical depth. We expose is_expanded on every folder and emit
// tree_preview_hint when any folder still hides children.
func (s *Server) attachTreePreview(node *TreeNode, comp *sapgui.GuiComponent) {
	tree := comp.AsGuiTree()
	if tree == nil {
		return
	}
	keys, err := getTreeNodeKeys(tree)
	if err != nil {
		node.TreePreviewError = err.Error()
		return
	}
	node.TreePreviewTotal = len(keys)
	truncated := false
	if len(keys) > treePreviewMaxNodes {
		keys = keys[:treePreviewMaxNodes]
		truncated = true
	}

	items := make(map[string]*TreePreviewItem, len(keys))
	order := make([]string, 0, len(keys))
	parents := make(map[string]string, len(keys))
	hasUnexpandedFolder := false

	columnNames := getTreeColumnNames(tree)
	columnTitles := getTreeColumnTitles(tree, columnNames, keys)

	for _, key := range keys {
		if strings.TrimSpace(key) == "" {
			continue
		}
		if _, seen := items[key]; seen {
			continue
		}
		item := &TreePreviewItem{NodeKey: key}
		item.Text = getNodeText(tree, key, columnNames)
		if level, err := tree.GetHierarchyLevel(key); err == nil {
			item.Level = level
		}
		if isFolder, err := tree.IsFolder(key); err == nil {
			item.IsFolder = isFolder
			if isFolder {
				if expanded, err := tree.IsFolderExpanded(key); err == nil {
					expandedCopy := expanded
					item.IsExpanded = &expandedCopy
					if !expanded {
						hasUnexpandedFolder = true
					}
				}
			}
		}
		for _, col := range columnNames {
			col = strings.TrimSpace(col)
			if col == "" {
				continue
			}
			if itemType, err := tree.GetItemType(key, col); err == nil {
				title := columnTitles[col]
				switch itemType {
				case 4: // treeItemTypeButton
					if title != "" {
						item.Actions = append(item.Actions, fmt.Sprintf("tree_press_button(item_name=\"%s\", title=\"%s\")", col, title))
					} else {
						item.Actions = append(item.Actions, "tree_press_button(item_name=\""+col+"\")")
					}
				case 5: // treeItemTypeLink
					if title != "" {
						item.Actions = append(item.Actions, fmt.Sprintf("tree_click_link(item_name=\"%s\", title=\"%s\")", col, title))
					} else {
						item.Actions = append(item.Actions, "tree_click_link(item_name=\""+col+"\")")
					}
				}
			}
		}
		items[key] = item
		order = append(order, key)
		if parent, err := tree.GetParent(key); err == nil {
			parents[key] = parent
		}
	}

	roots := make([]*TreePreviewItem, 0)
	for _, key := range order {
		item := items[key]
		parentKey := parents[key]
		if parentKey == "" {
			roots = append(roots, item)
			continue
		}
		if parent, ok := items[parentKey]; ok {
			parent.Children = append(parent.Children, item)
			continue
		}
		roots = append(roots, item)
	}

	if len(roots) > 0 {
		node.TreePreview = roots
	}
	nodeKeyWarning := " IMPORTANT: node_key values contain leading spaces (e.g. '         24'). You MUST pass them exactly as returned, including all leading spaces. Do NOT trim or strip spaces from node_key."
	if hasUnexpandedFolder {
		node.TreePreviewHint = "Preview reflects only currently-loaded nodes. Folders with is_folder=true and is_expanded=false still hide children — use tool 'tree' with operation='node', action='expand' on the target folder (or a higher ancestor) to reveal them, then re-read the tree to pick the leaf to click." + nodeKeyWarning
	} else if truncated {
		node.TreePreviewHint = fmt.Sprintf("Preview truncated to %d of %d loaded nodes. Use tool 'tree' with operation='read', action='nodes' for the full list, or action='children' with a node_key to drill into a specific branch.", treePreviewMaxNodes, node.TreePreviewTotal) + nodeKeyWarning
	} else {
		node.TreePreviewHint = nodeKeyWarning[1:] // strip leading space
	}
}

// attachInnerShellInfo walks a GuiCustomControl wrapper's children to surface
// the first inner GuiShell (with resolved sub_type), so callers don't need to
// round-trip through find_by_id to find the real interactive control.
func (s *Server) attachInnerShellInfo(node *TreeNode) {
	inner := findFirstResolvedShell(node)
	if inner == nil {
		return
	}
	node.InnerShellID = inner.ID
	node.InnerShellType = inner.Type
	node.InnerShellSubType = inner.ShellSubType
	node.WrapperHint = fmt.Sprintf("GuiCustomControl wrapper. Real control: %s (%s sub_type=%s). Operate on inner_shell_id directly.", inner.ID, inner.Type, inner.ShellSubType)
}

func findFirstResolvedShell(node *TreeNode) *TreeNode {
	if node == nil {
		return nil
	}
	for _, child := range node.Children {
		if child == nil {
			continue
		}
		if (child.Type == "GuiShell" || strings.Contains(child.Type, "Shell")) && child.ShellSubType != "" {
			return child
		}
		if inner := findFirstResolvedShell(child); inner != nil {
			return inner
		}
	}
	return nil
}

// shouldSkipInDomTree filters noise out of the gui_dom_tree response:
//   - /mbar is the menu bar, fully covered by select_menu / get_menu_info.
//   - /sbar/pane[*] are statusbar panes whose content is already surfaced via
//     screen_info.statusbar_text.
//
// The titlebar, both toolbars (with their okcd child), usr, and shellcont
// subtrees are preserved so the AI still sees every actionable control.
func shouldSkipInDomTree(id string) bool {
	if id == "" {
		return false
	}
	if strings.HasSuffix(id, "/mbar") {
		return true
	}
	if strings.Contains(id, "/sbar/pane[") {
		return true
	}
	return false
}

// isInteractiveType returns true when the component type has a corresponding MCP tool.
func isInteractiveType(compType, effectiveType, shellSubType string) bool {
	t := effectiveType
	if t == "" {
		t = compType
	}
	if shellSubType != "" {
		t = shellSubType
	}
	switch t {
	case "GuiButton", "GuiTextField", "GuiCTextField", "GuiPasswordField",
		"GuiCheckBox", "GuiRadioButton", "GuiComboBox", "GuiComboBoxControl",
		"GuiTab", "GuiTabStrip", "GuiMenu", "GuiMenubar",
		"GuiGridView", "GuiTableControl", "GuiTree",
		"GuiScrollbar", "GuiOkCodeField", "GuiToolbarControl",
		"GuiTextedit", "GuiAbapEditor", "GuiCalendar",
		"GuiMainWindow", "GuiModalWindow", "GuiFrameWindow":
		return true
	}
	return false
}

// canHaveChildren returns true when a component is likely to expose children.
// This includes Container, Shell, Window, Tab, and similar SAP GUI types.
func (s *Server) canHaveChildren(comp *sapgui.GuiComponent) bool {
	return s.canHaveChildrenType(comp.Type())
}

// canHaveChildrenType decides whether a component type can expose children, using an
// already-resolved type string so hot paths avoid a redundant COM read of Type.
func (s *Server) canHaveChildrenType(compType string) bool {
	if strings.Contains(compType, "Container") ||
		strings.Contains(compType, "Window") ||
		strings.Contains(compType, "Session") {
		return true
	}
	if strings.Contains(compType, "Shell") ||
		strings.Contains(compType, "Grid") ||
		strings.Contains(compType, "Tree") ||
		strings.Contains(compType, "Tab") ||
		strings.Contains(compType, "UserArea") ||
		strings.Contains(compType, "Toolbar") ||
		strings.Contains(compType, "Menubar") ||
		strings.Contains(compType, "Menu") ||
		strings.Contains(compType, "Statusbar") ||
		strings.Contains(compType, "Splitter") ||
		strings.Contains(compType, "Stage") ||
		strings.Contains(compType, "Frame") {
		return true
	}
	return false
}

// CheckGuiBusyHandler checks whether SAP GUI is busy processing.
// Busy probes always run in an isolated worker so a blocked SAP GUI scripting
// session cannot hang the MCP coordinator.
func (s *Server) CheckGuiBusyHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	scope := strings.ToLower(strings.TrimSpace(request.GetString("scope", "")))
	if scope == "" {
		scope = "all_sessions"
	}
	if scope == "all_sessions" {
		return s.checkGuiBusyAllSessions(ctx)
	}
	if scope != "session" {
		return ErrorResponse("Invalid scope '%s'. Valid: all_sessions, session", scope)
	}
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("session_id is required for scope=session")
	}
	result, err := s.callReadWorker(ctx, request, "session-busy", "session", "busy", nil)
	// Clear exclusive state if not busy
	if err == nil && result != nil {
		s.clearExclusiveStateIfNotBusy(request, result)
	}
	return result, err
}

func (s *Server) checkGuiBusyAllSessions(ctx context.Context) (*mcp.CallToolResult, error) {
	// Registry-backed all-sessions view (Task 16): read directly from sessionStates
	// instead of dispatching a worker round-trip via detectSapSessionsFromWorker. The
	// registry's Busy field is updated by the busy-polling goroutine (com_enumeration
	// source), so this returns the last observed busy state per session without a fresh
	// synchronous COM call. Sessions discovered only by the event_watcher (no COM
	// polling yet) carry BusyKnown=false.
	known := s.sessionManager.listKnownSessions()

	sessions := make([]map[string]interface{}, 0, len(known))
	anyBusy := false
	allBusyKnown := len(known) > 0
	for _, sess := range known {
		entry := map[string]interface{}{
			"session_id":            sess.SessionID,
			"busy_known":            sess.BusyKnown,
			"transport_state":       sess.TransportState,
			"execution_state":       sess.ExecutionState,
			"routing_state":         sess.RoutingState,
			"source":                sess.Source,
			"system":                sess.System,
			"user":                  sess.User,
			"client":                sess.Client,
			"unsafe_until_verified": sess.UnsafeUntilVerified,
			"debugger_candidate":    sess.DebuggerCandidate,
			"debugger_verified":     sess.DebuggerVerified,
		}
		if sess.BusyKnown && sess.Busy != nil {
			entry["busy"] = *sess.Busy
		} else {
			allBusyKnown = false
		}
		if sess.Pending != nil {
			entry["pending"] = cloneMap(sess.Pending)
		}
		if sess.DebuggerCandidateSource != "" {
			entry["debugger_candidate_source"] = sess.DebuggerCandidateSource
		}
		if sess.DebuggerCandidateCreatedAt != "" {
			entry["debugger_candidate_created_at"] = sess.DebuggerCandidateCreatedAt
		}
		if sess.DebuggerVerificationState != "" {
			entry["debugger_verification_state"] = sess.DebuggerVerificationState
		}
		if len(sess.DebuggerVerificationEvidence) > 0 {
			entry["debugger_verification_evidence"] = cloneMap(sess.DebuggerVerificationEvidence)
		}
		if sess.BusyKnown && sess.Busy != nil && *sess.Busy {
			anyBusy = true
		}
		sessions = append(sessions, entry)

		// Clear exclusive state for sessions reported not busy by the registry.
		if sess.BusyKnown && sess.Busy != nil && !*sess.Busy && s.sessionManager.IsUnsafeUntilVerified(sess.SessionID) {
			slog.Info("clearing exclusive state for non-busy session",
				"session_id", sess.SessionID)
			s.sessionManager.ClearUnsafeUntilVerified(sess.SessionID)
		}
	}

	result := map[string]interface{}{
		"busy_known":          allBusyKnown,
		"scope":               "all_sessions",
		"com_thread_occupied": false,
		"session_count":       len(sessions),
		"sessions":            slimSessionResponses(cloneMaps(sessions)),
		"source":              "session_registry",
	}
	if allBusyKnown {
		result["busy"] = anyBusy
	}
	s.enrichAllSessionsSafetyResult(result)
	return SuccessResponse(result)
}

// FindByIdHandler finds a GUI component by element ID.
func (s *Server) FindByIdHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	return s.callReadWorker(ctx, request, "component-find-by-id", "component", "find_by_id", map[string]interface{}{
		"element_id":  elementID,
		"raise_error": request.GetBool("raise_error", true),
	})
}

// clearExclusiveStateIfNotBusy checks the result of a busy check and clears
// exclusive state if the session is not busy.
func (s *Server) clearExclusiveStateIfNotBusy(request mcp.CallToolRequest, result *mcp.CallToolResult) {
	if result.StructuredContent == nil {
		return
	}

	data, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		return
	}

	// Check if busy is false
	busy, ok := data["busy"].(bool)
	if !ok || busy {
		return
	}

	// Get session_id from request or result
	sessionID := requestSessionID(request)
	if sessionID == "" {
		if sid, ok := data["session_id"].(string); ok {
			sessionID = sid
		}
	}

	if sessionID == "" {
		return
	}

	state := s.sessionManager.sessionStateSnapshot(sessionID)
	stateBusy, stateBusyKnown := boolFromMap(state, "busy")
	if !stateBusyKnown || !stateFieldBool(state, "busy_known", "true") || stateBusy {
		return
	}

	if s.sessionManager.IsUnsafeUntilVerified(sessionID) {
		slog.Info("clearing exclusive state after check_gui_busy returned not busy",
			"session_id", sessionID)
		s.sessionManager.ClearUnsafeUntilVerified(sessionID)
	}
}
