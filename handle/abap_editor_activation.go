package handle

import (
	"fmt"
	"strconv"
	"strings"
)

func inferDiagnosticType(text string) string {
	lower := strings.ToLower(text)
	if strings.Contains(lower, "error") || strings.Contains(lower, "fehler") {
		return "E"
	}
	if strings.Contains(lower, "warning") || strings.Contains(lower, "warnung") {
		return "W"
	}
	return ""
}

func isErrorDiagnostic(diagnostic map[string]interface{}) bool {
	messageType, _ := diagnostic["message_type"].(string)
	if messageType == "E" || messageType == "A" {
		return true
	}
	text, _ := diagnostic["message_text"].(string)
	return inferDiagnosticType(text) == "E"
}

func toInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case float32:
		return int(v), true
	case string:
		if v == "" {
			return 0, false
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}

func activationCandidateFromCells(tableID string, rowIndex int, cells []string) (map[string]interface{}, bool) {
	typeIndex := -1
	objectType := ""
	for i, value := range cells {
		normalized := strings.ToUpper(strings.TrimSpace(value))
		if isKnownAbapActivationType(normalized) {
			typeIndex = i
			objectType = normalized
			break
		}
	}
	if objectType == "" {
		return nil, false
	}

	nameIndex := -1
	objectName := ""
	for i := typeIndex + 1; i < len(cells); i++ {
		value := strings.TrimSpace(cells[i])
		if isLikelyActivationObjectName(value) {
			nameIndex = i
			objectName = value
			break
		}
	}
	if objectName == "" {
		for i, value := range cells {
			if i == typeIndex {
				continue
			}
			if isLikelyActivationObjectName(value) {
				nameIndex = i
				objectName = value
				break
			}
		}
	}
	if objectName == "" {
		return nil, false
	}

	user := ""
	for i, value := range cells {
		value = strings.TrimSpace(value)
		if i == typeIndex || i == nameIndex || value == "" {
			continue
		}
		if !isKnownAbapActivationType(strings.ToUpper(value)) {
			user = value
			break
		}
	}

	candidate := map[string]interface{}{
		"row_index":   rowIndex,
		"table_id":    tableID,
		"object_type": objectType,
		"object_name": objectName,
		"source":      "gui_table_control",
		"raw_cells":   cells,
	}
	if user != "" {
		candidate["user"] = user
	}
	return candidate, true
}

func isKnownAbapActivationType(value string) bool {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "PROG", "REPS", "CLAS", "FUGR", "FUNC", "METH", "INCL", "INTF", "TABL", "DDLS":
		return true
	default:
		return false
	}
}

func isLikelyActivationObjectName(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || isKnownAbapActivationType(value) {
		return false
	}
	return true
}

func matchingActivationCandidates(candidates []map[string]interface{}, objectType, objectName string) []map[string]interface{} {
	var matches []map[string]interface{}
	expectedType := normalizeActivationType(objectType)
	expectedName := normalizeActivationName(objectName)
	for _, candidate := range candidates {
		candidateType, _ := candidate["object_type"].(string)
		candidateName, _ := candidate["object_name"].(string)
		if normalizeActivationType(candidateType) == expectedType &&
			strings.EqualFold(normalizeActivationName(candidateName), expectedName) {
			matches = append(matches, candidate)
		}
	}
	return matches
}

func normalizeActivationType(value string) string {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	if normalized == "PROG" {
		return "REPS"
	}
	return normalized
}

func normalizeActivationName(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func dedupeActivationCandidates(candidates []map[string]interface{}) []map[string]interface{} {
	seen := map[string]bool{}
	var deduped []map[string]interface{}
	for _, candidate := range candidates {
		objectType, _ := candidate["object_type"].(string)
		objectName, _ := candidate["object_name"].(string)
		rowIndex, hasRowIndex := intFromAny(candidate["row_index"])
		tableID, _ := candidate["table_id"].(string)
		key := normalizeActivationType(objectType) + ":" + strings.ToUpper(normalizeActivationName(objectName))
		if hasRowIndex || strings.TrimSpace(tableID) != "" {
			key = fmt.Sprintf("%s:%s:%d", key, strings.TrimSpace(tableID), rowIndex)
		}
		if key == ":" || seen[key] {
			continue
		}
		seen[key] = true
		deduped = append(deduped, candidate)
	}
	return deduped
}

func intFromAny(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		if v == float64(int(v)) {
			return int(v), true
		}
	}
	return 0, false
}
