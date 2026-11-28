package handle

import (
	"context"
	"fmt"
	"strings"
)

// requiredFieldEmpty reports whether an important field has neither a value nor a
// displayed_value (both blank after trimming).
func requiredFieldEmpty(field map[string]interface{}) bool {
	value := stringFromInterface(field["value"])
	displayedValue := stringFromInterface(field["displayed_value"])
	return strings.TrimSpace(value) == "" && strings.TrimSpace(displayedValue) == ""
}

// checkRequiredFields inspects the current screen for unfilled required fields.
// It returns a list of missing required fields, or nil if all required fields are filled.
func (s *Server) checkRequiredFields(ctx context.Context, sessionID string) ([]map[string]interface{}, error) {
	sessionID = canonicalSessionIDInput(sessionID)
	if sessionID == "" {
		return nil, fmt.Errorf("cannot check required fields: session_id is required")
	}
	call, err := s.callPipeWorker(ctx, "required-fields-check", sessionID, pipeWorkerRequest{
		Tool:   "session",
		Action: "screen_probe",
	}, pipeWorkerRequestTimeout())
	if err != nil {
		return nil, fmt.Errorf("cannot check required fields through worker: %w", err)
	}
	if !call.Response.Success {
		return nil, fmt.Errorf("cannot check required fields through worker: %s", firstNonEmpty(call.Response.Message, call.Response.ErrorCode, call.Response.WaitState, "worker failed"))
	}
	dom := mapFromAny(call.Response.Data["gui_dom_tree"])
	importantFields := mapsFromAny(dom["important_fields"])
	if len(importantFields) == 0 {
		return nil, nil
	}

	var missingFields []map[string]interface{}
	for _, field := range importantFields {
		required, _ := field["required"].(bool)
		if !required {
			continue
		}

		// Field is missing if both value and displayed_value are empty
		if requiredFieldEmpty(field) {
			missingFields = append(missingFields, map[string]interface{}{
				"id":       field["id"],
				"name":     field["name"],
				"label":    field["label"],
				"type":     field["type"],
				"required": true,
			})
		}
	}

	return missingFields, nil
}

// buildRequiredFieldsSummary creates a summary of required fields status
func buildRequiredFieldsSummary(importantFieldsRaw interface{}) map[string]interface{} {
	importantFields, ok := importantFieldsRaw.([]map[string]interface{})
	if !ok || len(importantFields) == 0 {
		return nil
	}

	totalRequired := 0
	filled := 0
	missing := 0
	var missingList []map[string]interface{}

	for _, field := range importantFields {
		required, _ := field["required"].(bool)
		if !required {
			continue
		}

		totalRequired++

		if requiredFieldEmpty(field) {
			missing++
			missingList = append(missingList, map[string]interface{}{
				"name":  field["name"],
				"label": field["label"],
				"id":    field["id"],
			})
		} else {
			filled++
		}
	}

	if totalRequired == 0 {
		return nil
	}

	return map[string]interface{}{
		"total_required": totalRequired,
		"filled":         filled,
		"missing":        missing,
		"missing_list":   missingList,
		"all_filled":     missing == 0,
	}
}
