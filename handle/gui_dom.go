package handle

import (
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

// GuiDomStructure represents a structured organization of the SAP GUI DOM.
// It organizes GUI elements into logical areas (toolbar, tables, trees, etc.)
// and highlights important fields that affect query results.
type GuiDomStructure struct {
	Version         string                   `json:"version"`
	Screen          map[string]interface{}   `json:"screen,omitempty"`
	ImportantFields []map[string]interface{} `json:"important_fields"`
	Areas           map[string]interface{}   `json:"areas"`
	Actions         []map[string]interface{} `json:"actions,omitempty"`
	Nodes           map[string]interface{}   `json:"nodes"`
	NodeOrder       []string                 `json:"node_order"`
	Stats           map[string]interface{}   `json:"stats"`
	Hints           []string                 `json:"hints,omitempty"`
}

// GuiDomStructureBuilder constructs a GuiDomStructure from a tree and metadata.
type GuiDomStructureBuilder struct {
	structure GuiDomStructure
}

// BuildGuiDomStructure constructs a complete GUI DOM structure from screen info, tree, and action bar.
func BuildGuiDomStructure(screen map[string]interface{}, tree *TreeNode, actionBar *ActionBar) map[string]interface{} {
	builder := &GuiDomStructureBuilder{
		structure: GuiDomStructure{
			Version:         "4",
			Screen:          screen,
			ImportantFields: []map[string]interface{}{},
			Areas: map[string]interface{}{
				"toolbar":   []string{},
				"user_area": []string{},
				"tabs":      []string{},
				"tables":    []string{},
				"trees":     []string{},
				"dialogs":   []string{},
			},
			Nodes:     map[string]interface{}{},
			NodeOrder: []string{},
			Hints: []string{
				"Read important_fields first. SAP-prefilled defaults, dates, dropdown keys, checkboxes, and required fields can change the result if overwritten or ignored.",
				"Use nodes[<id>] entries as element_id references for tools. Areas contain node ids, not duplicate node objects.",
				"Do not trim tree node_key values returned by tree tools.",
			},
		},
	}

	builder.walkTree(tree, "")

	if actionBar != nil {
		builder.addActionBarButtons(actionBar)
	}

	builder.structure.Stats = map[string]interface{}{
		"node_count":            len(builder.structure.Nodes),
		"action_count":          len(builder.structure.Actions),
		"important_field_count": len(builder.structure.ImportantFields),
	}

	return map[string]interface{}{
		"version":          builder.structure.Version,
		"screen":           builder.structure.Screen,
		"important_fields": builder.structure.ImportantFields,
		"areas":            builder.structure.Areas,
		"actions":          builder.structure.Actions,
		"nodes":            builder.structure.Nodes,
		"node_order":       builder.structure.NodeOrder,
		"stats":            builder.structure.Stats,
		"hints":            builder.structure.Hints,
	}
}

// addActionBarButtons adds toolbar action buttons to the structure.
func (b *GuiDomStructureBuilder) addActionBarButtons(actionBar *ActionBar) {
	for _, item := range actionBar.Items {
		if action := compactActionButton(item); action != nil {
			b.structure.Actions = append(b.structure.Actions, action)
			if id, _ := item["id"].(string); id != "" {
				id = responseElementID(id)
				b.addNodeToArea("toolbar", id)
				if _, exists := b.structure.Nodes[id]; !exists {
					b.structure.Nodes[id] = compactActionButtonAsNode(item)
					b.structure.NodeOrder = append(b.structure.NodeOrder, id)
				}
			}
		}
	}
}

// walkTree recursively walks the tree and populates the structure.
func (b *GuiDomStructureBuilder) walkTree(node *TreeNode, currentArea string) {
	if node == nil {
		return
	}

	area := classifyNodeArea(node, currentArea)

	if node.ID != "" {
		compactNodeData := compactTreeNode(node, area)
		id := responseElementID(node.ID)
		b.structure.Nodes[id] = compactNodeData
		b.structure.NodeOrder = append(b.structure.NodeOrder, id)
		b.addNodeToAppropriateArea(node, area)

		if field := extractImportantField(node, area); field != nil {
			b.structure.ImportantFields = append(b.structure.ImportantFields, field)
		}
	}

	for _, child := range node.Children {
		b.walkTree(child, area)
	}
}

// classifyNodeArea determines which logical area a node belongs to.
func classifyNodeArea(node *TreeNode, currentArea string) string {
	id := node.ID
	switch {
	case strings.Contains(id, "/tbar["):
		return "toolbar"
	case isTableNode(node):
		return "tables"
	case isTreeNode(node):
		return "trees"
	case strings.Contains(id, "/tabs") || node.Type == "GuiTab" || node.Type == "GuiTabStrip":
		return "tabs"
	case strings.Contains(id, "/wnd[1]") || node.Type == "GuiModalWindow":
		return "dialogs"
	case strings.Contains(id, "/usr"):
		return "user_area"
	}

	if currentArea != "" {
		return currentArea
	}
	return "user_area"
}

// addNodeToAppropriateArea adds a node ID to the appropriate area based on its classification.
func (b *GuiDomStructureBuilder) addNodeToAppropriateArea(node *TreeNode, area string) {
	switch area {
	case "toolbar", "tabs", "tables", "trees", "dialogs", "user_area":
	default:
		area = "user_area"
	}

	switch area {
	case "tables", "trees":
		if isTableNode(node) || isTreeNode(node) {
			b.addNodeToArea(area, responseElementID(node.ID))
		}
	default:
		b.addNodeToArea(area, responseElementID(node.ID))
	}
}

// addNodeToArea adds a node ID to a specific area, avoiding duplicates.
func (b *GuiDomStructureBuilder) addNodeToArea(area string, id string) {
	if id == "" {
		return
	}

	nodeIDs, _ := b.structure.Areas[area].([]string)
	for _, existing := range nodeIDs {
		if existing == id {
			return
		}
	}
	b.structure.Areas[area] = append(nodeIDs, id)
}

// compactTreeNode creates a compact representation of a tree node.
func compactTreeNode(node *TreeNode, area string) map[string]interface{} {
	compact := map[string]interface{}{
		"id":   responseElementID(node.ID),
		"type": node.Type,
		"area": area,
	}

	if node.Name != "" {
		compact["name"] = node.Name
	}
	if node.EffectiveType != "" {
		compact["effective_type"] = node.EffectiveType
	}
	if node.ShellSubType != "" {
		compact["shell_sub_type"] = node.ShellSubType
	}
	if node.Text != "" {
		compact["text"] = node.Text
	}
	if value, ok := extractNodeValue(node); ok {
		compact["value"] = value
	}
	if node.Key != "" {
		compact["key"] = node.Key
	}
	if node.Changeable != nil {
		compact["changeable"] = *node.Changeable
	}
	if node.Required != nil {
		compact["required"] = *node.Required
	}
	if node.ReadOnly != nil {
		compact["read_only"] = *node.ReadOnly
	}
	if node.Selected != nil {
		compact["selected"] = *node.Selected
	}
	if node.HasDefaultValue {
		compact["has_default_value"] = true
	}
	if node.MaxLength > 0 {
		compact["max_length"] = node.MaxLength
	}
	if node.EntryCount > 0 {
		compact["entry_count"] = node.EntryCount
	}
	if len(node.Entries) > 0 {
		compact["entries_preview"] = node.Entries
	}
	if node.InnerShellID != "" {
		compact["inner_shell_id"] = responseElementID(node.InnerShellID)
		compact["inner_shell_type"] = node.InnerShellType
		compact["inner_shell_sub_type"] = node.InnerShellSubType
	}

	return compact
}

// extractNodeValue extracts the current value from a node based on its type.
func extractNodeValue(node *TreeNode) (interface{}, bool) {
	switch node.Type {
	case "GuiTextField", "GuiCTextField":
		if node.Text != "" {
			return node.Text, true
		}
	case "GuiComboBox":
		if node.Text != "" {
			return node.Text, true
		}
		if node.Key != "" {
			return node.Key, true
		}
	case "GuiCheckBox", "GuiRadioButton":
		if node.Selected != nil {
			return *node.Selected, true
		}
	}
	return nil, false
}

// extractImportantField creates an important field entry if the node qualifies.
func extractImportantField(node *TreeNode, area string) map[string]interface{} {
	if !isImportantField(node) {
		return nil
	}

	field := map[string]interface{}{
		"id":         responseElementID(node.ID),
		"type":       node.Type,
		"area":       area,
		"importance": determineFieldImportance(node),
	}

	if node.Name != "" {
		field["name"] = node.Name
	}
	if semantic := detectSemanticType(node); semantic != "" {
		field["semantic_type"] = semantic
	}
	if node.Type == "GuiComboBox" {
		field["current_key"] = node.Key
		field["current_text"] = node.Text
	}
	if value, ok := extractNodeValue(node); ok {
		field["value"] = value
	}
	if node.Required != nil {
		field["required"] = *node.Required
	}
	if node.ReadOnly != nil {
		field["read_only"] = *node.ReadOnly
	}
	if node.Changeable != nil {
		field["changeable"] = *node.Changeable
	}
	if node.HasDefaultValue {
		field["has_default_value"] = true
	}
	if node.EntryCount > 0 {
		field["entry_count"] = node.EntryCount
	}

	return field
}

// isImportantField determines if a node should be highlighted as important.
func isImportantField(node *TreeNode) bool {
	switch node.Type {
	case "GuiTextField", "GuiCTextField", "GuiPasswordField", "GuiComboBox", "GuiCheckBox", "GuiRadioButton":
		return true
	}
	if node.Required != nil && *node.Required {
		return true
	}
	if node.HasDefaultValue {
		return true
	}
	if node.Selected != nil {
		return true
	}
	if node.EntryCount > 0 {
		return true
	}
	return false
}

// determineFieldImportance categorizes the importance level of a field.
func determineFieldImportance(node *TreeNode) string {
	if node.Required != nil && *node.Required {
		return "required"
	}
	if node.HasDefaultValue || node.EntryCount > 0 || node.Selected != nil {
		return "current_value"
	}
	return "input"
}

// detectSemanticType attempts to detect the semantic type (date/time) of a field.
func detectSemanticType(node *TreeNode) string {
	haystack := strings.ToLower(node.ID + " " + node.Name + " " + node.Text)

	for _, marker := range []string{"time", "uzeit"} {
		if strings.Contains(haystack, marker) {
			return "time"
		}
	}
	for _, marker := range []string{"date", "datum", "begda", "endda", "period"} {
		if strings.Contains(haystack, marker) {
			return "date"
		}
	}
	return ""
}

// compactActionButton creates a compact representation of an action button.
func compactActionButton(item map[string]interface{}) map[string]interface{} {
	id, _ := item["id"].(string)
	if id == "" {
		return nil
	}

	action := map[string]interface{}{
		"id": responseElementID(id),
	}
	for _, key := range []string{"name", "text", "tooltip", "toolbar"} {
		if value, ok := item[key]; ok {
			action[key] = value
		}
	}
	return action
}

// compactActionButtonAsNode converts an action button to a node representation.
func compactActionButtonAsNode(item map[string]interface{}) map[string]interface{} {
	node := map[string]interface{}{
		"id":   responseElementID(fmt.Sprint(item["id"])),
		"type": "GuiButton",
		"area": "toolbar",
	}
	for _, key := range []string{"name", "text", "tooltip", "toolbar"} {
		if value, ok := item[key]; ok {
			node[key] = value
		}
	}
	return node
}

// isTableNode checks if a node represents a table component.
func isTableNode(node *TreeNode) bool {
	if node == nil {
		return false
	}
	return node.EffectiveType == "GuiGridView" ||
		node.ShellSubType == "GridView" ||
		node.Type == "GuiTableControl"
}

// isTreeNode checks if a node represents a tree component.
func isTreeNode(node *TreeNode) bool {
	if node == nil {
		return false
	}
	return node.EffectiveType == "GuiTree" || node.ShellSubType == "Tree"
}

// extractWindowContext extracts context information from a window component.
func (s *Server) extractWindowContext(component *sapgui.GuiComponent) *windowContext {
	ctx := &windowContext{
		ID:   observableComponentID(component),
		Type: component.Type(),
	}

	if mainWindow := component.AsGuiMainWindow(); mainWindow != nil {
		if title, err := mainWindow.Title(); err == nil {
			ctx.Title = title
		}
		return ctx
	}

	if modalWindow := component.AsGuiModalWindow(); modalWindow != nil {
		if title, err := modalWindow.Title(); err == nil {
			ctx.Title = title
		}
		if isPopupDialog, err := modalWindow.IsPopupDialog(); err == nil {
			ctx.IsPopupDialog = isPopupDialog
			if isPopupDialog {
				if popupDialogText, err := modalWindow.PopupDialogText(); err == nil {
					ctx.PopupDialogText = popupDialogText
				}
			}
		}
		return ctx
	}

	if frameWindow := component.AsGuiFrameWindow(); frameWindow != nil {
		if title, err := frameWindow.VContainerText(); err == nil {
			ctx.Title = title
		}
	}

	return ctx
}

// menuAvailability checks if a menu item is enabled.
func menuAvailability(menu *sapgui.GuiMenu) (enabled bool, known bool) {
	if menu == nil {
		return false, false
	}
	if value, err := menu.Enabled(); err == nil {
		return value, true
	}
	if value, err := menu.Disabled(); err == nil {
		return !value, true
	}
	return false, false
}
