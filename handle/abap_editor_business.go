package handle

import (
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

func applyAbapEditorBusinessSemantics(result *mcp.CallToolResult, action string) {
	if result == nil {
		return
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		return
	}

	messageType, _ := structured["statusbar_message_type"].(string)
	statusText, _ := structured["statusbar_after"].(string)
	hasModal, _ := structured["has_modal_window"].(bool)
	activationConfirmed, _ := structured["activation_confirmed"].(bool)
	diagnostics, _ := structured["diagnostics"].([]map[string]interface{})
	if diagnostics == nil {
		if rawDiagnostics, ok := structured["diagnostics"].([]interface{}); ok {
			for _, raw := range rawDiagnostics {
				if diagnostic, ok := raw.(map[string]interface{}); ok {
					diagnostics = append(diagnostics, diagnostic)
				}
			}
		}
	}

	businessSuccess := messageType != "E" && messageType != "A" && !hasModal
	status := "completed"
	if action == "activate" && activationConfirmed && !hasModal {
		businessSuccess = true
		status = "activation_confirmed"
	} else if messageType == "E" || messageType == "A" {
		status = "statusbar_error"
	} else if hasModal {
		status = "modal_pending"
	} else if (action == "check" || action == "check_and_diagnose" || action == "activate") && statusText == "" && len(diagnostics) == 0 {
		businessSuccess = false
		status = "unknown_after_dispatch"
	}
	for _, diagnostic := range diagnostics {
		if isErrorDiagnostic(diagnostic) {
			businessSuccess = false
			status = "diagnostic_error"
			break
		}
	}

	structured["success"] = businessSuccess
	structured["business_success"] = businessSuccess
	structured["sap_result"] = map[string]interface{}{
		"action":                 action,
		"status":                 status,
		"statusbar_message_type": messageType,
		"statusbar_text":         statusText,
		"has_modal_window":       hasModal,
	}
	if hasModal {
		structured["requires_confirmation"] = true
	}
	structured["final_diagnostics"] = buildAbapFinalDiagnostics(structured, businessSuccess, status)
	result.IsError = !businessSuccess
}

func buildAbapFinalDiagnostics(structured map[string]interface{}, businessSuccess bool, status string) map[string]interface{} {
	diagnostics := normalizedDiagnostics(structured["diagnostics"])
	items := make([]map[string]interface{}, 0, len(diagnostics))
	errorCount := 0
	warningCount := 0
	var primary map[string]interface{}

	for _, diagnostic := range diagnostics {
		item := map[string]interface{}{}
		for key, value := range diagnostic {
			item[key] = value
		}
		messageType := strings.ToUpper(strings.TrimSpace(fmt.Sprint(item["message_type"])))
		if isErrorDiagnostic(item) {
			errorCount++
			if primary == nil {
				primary = item
			}
		} else if messageType == "W" || inferDiagnosticType(fmt.Sprint(item["message_text"])) == "W" {
			warningCount++
			if primary == nil {
				primary = item
			}
		} else if primary == nil {
			if text := strings.TrimSpace(fmt.Sprint(item["message_text"])); text != "" {
				primary = item
			}
		}
		items = append(items, item)
	}

	if primary == nil {
		statusText, _ := structured["statusbar_after"].(string)
		messageType, _ := structured["statusbar_message_type"].(string)
		if statusText != "" || messageType != "" {
			primary = map[string]interface{}{
				"line":         nil,
				"message_type": messageType,
				"message_text": statusText,
				"source":       "statusbar",
			}
		}
	}

	return map[string]interface{}{
		"business_success": businessSuccess,
		"status":           status,
		"primary":          primary,
		"items":            items,
		"error_count":      errorCount,
		"warning_count":    warningCount,
	}
}

func normalizedDiagnostics(value interface{}) []map[string]interface{} {
	switch diagnostics := value.(type) {
	case []map[string]interface{}:
		return diagnostics
	case []interface{}:
		items := make([]map[string]interface{}, 0, len(diagnostics))
		for _, raw := range diagnostics {
			if diagnostic, ok := raw.(map[string]interface{}); ok {
				items = append(items, diagnostic)
			}
		}
		return items
	default:
		return nil
	}
}
