package handle

import (
	"fmt"
	"strings"
)

type abapEditorBatchRequest struct {
	Edits []abapEditorBatchEdit `json:"edits"`
}

type abapEditorBatchEdit struct {
	Op         string `json:"op"`
	TargetKind string `json:"target_kind"`
	TargetName string `json:"target_name"`
	Line       int    `json:"line"`
	EndLine    int    `json:"end_line"`
	Value      string `json:"value"`
}

type abapEditorResolvedEdit struct {
	Index      int
	Op         string
	TargetKind string
	TargetName string
	StartLine  int
	EndLine    int
	Value      string
}

func resolveAbapEditorBatchEdit(index int, edit abapEditorBatchEdit, lines []string, blocks []map[string]any) (abapEditorResolvedEdit, error) {
	op := strings.ToLower(strings.TrimSpace(edit.Op))
	item := abapEditorResolvedEdit{
		Index:      index,
		Op:         op,
		TargetKind: strings.ToLower(strings.TrimSpace(edit.TargetKind)),
		TargetName: strings.TrimSpace(edit.TargetName),
		Value:      edit.Value,
	}

	switch op {
	case "replace_range", "delete_range", "insert_before_line", "insert_after_line":
		if edit.Line < 1 {
			return item, fmt.Errorf("%s requires line", op)
		}
		item.StartLine = edit.Line
		item.EndLine = edit.EndLine
		if item.EndLine == 0 {
			item.EndLine = item.StartLine
		}
	case "replace_block", "insert_before_block", "insert_after_block":
		block, err := findAbapEditorBlock(blocks, item.TargetKind, item.TargetName)
		if err != nil {
			return item, err
		}
		item.StartLine = intFromMap(block, "start_line")
		item.EndLine = intFromMap(block, "end_line")
	default:
		return item, fmt.Errorf("unsupported op %q", edit.Op)
	}

	lineCount := len(lines)
	switch op {
	case "replace_range", "delete_range", "replace_block":
		if item.StartLine < 1 || item.EndLine < item.StartLine || item.EndLine > lineCount {
			return item, fmt.Errorf("%s target must define an ordered range within 1..%d", op, lineCount)
		}
		if op == "delete_range" {
			item.Value = ""
		}
	case "insert_before_line":
		if item.StartLine < 1 || item.StartLine > lineCount+1 {
			return item, fmt.Errorf("insert_before_line target must be in range 1..%d", lineCount+1)
		}
		item.EndLine = item.StartLine - 1
	case "insert_after_line":
		if item.StartLine < 1 || item.StartLine > lineCount {
			return item, fmt.Errorf("insert_after_line target must be in range 1..%d", lineCount)
		}
		item.StartLine++
		item.EndLine = item.StartLine - 1
	case "insert_before_block":
		item.EndLine = item.StartLine - 1
	case "insert_after_block":
		item.StartLine = item.EndLine + 1
		item.EndLine = item.StartLine - 1
	}
	return item, nil
}

func validateAbapEditorEditConflicts(edits []abapEditorResolvedEdit) error {
	for i := 0; i < len(edits); i++ {
		a := edits[i]
		if a.StartLine > a.EndLine {
			continue
		}
		for j := i + 1; j < len(edits); j++ {
			b := edits[j]
			if b.StartLine > b.EndLine {
				continue
			}
			if a.StartLine <= b.EndLine && b.StartLine <= a.EndLine {
				return fmt.Errorf("edit %d range %d-%d overlaps edit %d range %d-%d", a.Index, a.StartLine, a.EndLine, b.Index, b.StartLine, b.EndLine)
			}
		}
	}
	return nil
}

func sortedAbapEditorEditsForApply(edits []abapEditorResolvedEdit) []abapEditorResolvedEdit {
	sorted := append([]abapEditorResolvedEdit{}, edits...)
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i].StartLine < sorted[j].StartLine || (sorted[i].StartLine == sorted[j].StartLine && sorted[i].Index < sorted[j].Index) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

func splitAbapEditorText(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func abapEditorOutline(lines []string) []map[string]any {
	blocks := make([]map[string]any, 0)
	openForm := false
	openClassDef := false
	openClassImpl := ""
	openMethod := ""

	for i, line := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(line)
		upper := strings.ToUpper(trimmed)
		if trimmed == "" || strings.HasPrefix(trimmed, "*") {
			continue
		}

		if strings.HasPrefix(upper, "ENDFORM.") {
			openForm = false
			continue
		}
		if strings.HasPrefix(upper, "ENDCLASS.") {
			openClassDef = false
			openClassImpl = ""
			continue
		}
		if strings.HasPrefix(upper, "ENDMETHOD.") {
			openMethod = ""
			continue
		}

		if strings.HasPrefix(upper, "FORM ") {
			name := firstAbapToken(trimmed[len("FORM "):])
			end := findNextLineByPrefix(lines, i+1, "ENDFORM.")
			blocks = append(blocks, abapBlock("form", name, lineNo, end, trimmed))
			openForm = true
			continue
		}
		if strings.HasPrefix(upper, "CLASS ") && strings.Contains(upper, " DEFINITION") {
			name := firstAbapToken(trimmed[len("CLASS "):])
			end := findMatchingClassEnd(lines, i+1)
			blocks = append(blocks, abapBlock("class_definition", name, lineNo, end, trimmed))
			openClassDef = true
			continue
		}
		if strings.HasPrefix(upper, "CLASS ") && strings.Contains(upper, " IMPLEMENTATION") {
			name := firstAbapToken(trimmed[len("CLASS "):])
			openClassImpl = name
			end := findMatchingClassEnd(lines, i+1)
			blocks = append(blocks, abapBlock("class_implementation", name, lineNo, end, trimmed))
			continue
		}
		if strings.HasPrefix(upper, "METHOD ") {
			name := firstAbapToken(trimmed[len("METHOD "):])
			openMethod = name
			end := findNextLineByPrefix(lines, i+1, "ENDMETHOD.")
			methodName := name
			if openClassImpl != "" {
				methodName = openClassImpl + "." + name
			}
			blocks = append(blocks, abapBlock("method", methodName, lineNo, end, trimmed))
			continue
		}
		if openForm || openClassDef || openMethod != "" {
			continue
		}

		if strings.HasPrefix(upper, "SELECTION-SCREEN BEGIN OF BLOCK ") {
			rest := strings.TrimSpace(trimmed[len("SELECTION-SCREEN BEGIN OF BLOCK "):])
			name := firstAbapToken(rest)
			end := findNextSelectionBlockEnd(lines, i+1, name)
			blocks = append(blocks, abapBlock("selection_screen_block", name, lineNo, end, trimmed))
			continue
		}
		if isAbapEventStart(upper) {
			end := findAbapEventEnd(lines, i+1)
			blocks = append(blocks, abapBlock("event", normalizedAbapEventName(upper), lineNo, end, trimmed))
			continue
		}
		if strings.HasPrefix(upper, "DATA:") || strings.HasPrefix(upper, "DATA ") {
			end := findAbapStatementEnd(lines, i)
			blocks = append(blocks, abapBlock("data_block", "", lineNo, end, trimmed))
			continue
		}
	}
	return blocks
}

func abapBlock(kind, name string, start, end int, firstLine string) map[string]any {
	if end < start {
		end = start
	}
	return map[string]any{
		"kind":       kind,
		"name":       name,
		"start_line": start,
		"end_line":   end,
		"first_line": firstLine,
	}
}

func firstAbapToken(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '.' || r == ',' || r == '('
	})
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSpace(fields[0])
}

func findNextLineByPrefix(lines []string, start int, prefix string) int {
	prefix = strings.ToUpper(prefix)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(lines[i])), prefix) {
			return i + 1
		}
	}
	return len(lines)
}

func findMatchingClassEnd(lines []string, start int) int {
	return findNextLineByPrefix(lines, start, "ENDCLASS.")
}

func findNextSelectionBlockEnd(lines []string, start int, name string) int {
	target := "SELECTION-SCREEN END OF BLOCK " + strings.ToUpper(name)
	for i := start; i < len(lines); i++ {
		upper := strings.ToUpper(strings.TrimSpace(lines[i]))
		if strings.HasPrefix(upper, target) || strings.HasPrefix(upper, "SELECTION-SCREEN END OF BLOCK") {
			return i + 1
		}
	}
	return len(lines)
}

func findAbapStatementEnd(lines []string, start int) int {
	for i := start; i < len(lines); i++ {
		if strings.HasSuffix(strings.TrimSpace(lines[i]), ".") {
			return i + 1
		}
	}
	return len(lines)
}

func isAbapEventStart(upper string) bool {
	switch {
	case strings.HasPrefix(upper, "INITIALIZATION."):
		return true
	case strings.HasPrefix(upper, "START-OF-SELECTION."):
		return true
	case strings.HasPrefix(upper, "END-OF-SELECTION."):
		return true
	case strings.HasPrefix(upper, "AT SELECTION-SCREEN"):
		return true
	default:
		return false
	}
}

func normalizedAbapEventName(upper string) string {
	upper = strings.TrimSuffix(strings.TrimSpace(upper), ".")
	if strings.HasPrefix(upper, "AT SELECTION-SCREEN OUTPUT") {
		return "AT SELECTION-SCREEN OUTPUT"
	}
	if strings.HasPrefix(upper, "AT SELECTION-SCREEN") {
		return "AT SELECTION-SCREEN"
	}
	return upper
}

func findAbapEventEnd(lines []string, start int) int {
	for i := start; i < len(lines); i++ {
		upper := strings.ToUpper(strings.TrimSpace(lines[i]))
		if strings.HasPrefix(upper, "FORM ") ||
			strings.HasPrefix(upper, "CLASS ") ||
			strings.HasPrefix(upper, "SELECTION-SCREEN BEGIN OF BLOCK ") ||
			isAbapEventStart(upper) {
			return i
		}
	}
	return len(lines)
}

func findAbapEditorBlock(blocks []map[string]any, kind, name string) (map[string]any, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	name = strings.ToUpper(strings.TrimSpace(name))
	matches := make([]map[string]any, 0, 1)
	for _, block := range blocks {
		blockKind, _ := block["kind"].(string)
		blockName, _ := block["name"].(string)
		if strings.ToLower(blockKind) != kind {
			continue
		}
		if kind != "data_block" && strings.ToUpper(strings.TrimSpace(blockName)) != name {
			continue
		}
		matches = append(matches, block)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("target block not found: kind=%s name=%s", kind, name)
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("target block is ambiguous: kind=%s name=%s matches=%d", kind, name, len(matches))
	}
	return matches[0], nil
}

func intFromMap(value map[string]any, key string) int {
	n, _ := toInt(value[key])
	return n
}

func readLineRange(lines []string, start, end int) string {
	if start < 1 || end < start || start > len(lines) {
		return ""
	}
	if end > len(lines) {
		end = len(lines)
	}
	return strings.Join(lines[start-1:end], "\n")
}
