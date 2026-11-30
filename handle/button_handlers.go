package handle

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) PressButtonHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	mainRef, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}
	elementID = strings.TrimSpace(elementID)
	if elementID == "" {
		return ErrorResponse("element_id must not be empty")
	}
	if confirmation, allowed := s.requireActionConfirmation(request, "press_button", "press_button", mainRef, elementID, nil); !allowed {
		return confirmation, nil
	}
	waitTime := request.GetInt("wait_time", 1500)
	if waitTime < 500 {
		waitTime = 500
	}

	// Validate Execute/F8 button press: block if required fields are missing.
	if isExecuteButton(elementID, "", "", "", "") {
		skipCheck := request.GetBool("skip_required_check", false)
		if !skipCheck {
			missingFields, err := s.checkRequiredFields(ctx, mainRef)
			if err != nil {
				result := map[string]interface{}{
					"success":           false,
					"pressed":           false,
					"valid":             false,
					"dispatch_accepted": false,
					"business_success":  false,
					"pending":           false,
					"retry_safe":        true,
					"operation_state":   "failed",
					"error_code":        "required_fields_check_failed",
					"message":           fmt.Sprintf("Cannot execute: required field validation failed: %v", err),
					"element_id":        elementID,
				}
				return PressButtonResponse(result)
			} else if len(missingFields) > 0 {
				result := map[string]interface{}{
					"success":           false,
					"pressed":           false,
					"valid":             false,
					"dispatch_accepted": false,
					"business_success":  false,
					"pending":           false,
					"retry_safe":        true,
					"operation_state":   "failed",
					"message":           fmt.Sprintf("Cannot execute: %d required field(s) are not filled", len(missingFields)),
					"can_bypass":        true,
					"error_code":        "required_fields_missing",
					"missing_fields":    missingFields,
					"bypass":            "Required field validation can be bypassed by setting skip_required_check: true in the request",
				}
				result["element_id"] = elementID
				return PressButtonResponse(result)
			}
		}
	}

	return s.pressButtonPipeFastResult(ctx, mainRef, elementID, waitTime)
}

func (s *Server) pressButtonPipeFastResult(ctx context.Context, mainRef, elementID string, waitTime int) (*mcp.CallToolResult, error) {
	// Use pipe worker
	call, err := s.callPipeWorker(ctx, "session", mainRef, pipeWorkerRequest{
		Tool:   "session",
		Action: "press_button",
		Payload: map[string]interface{}{
			"button_id": elementID,
			"wait_time": waitTime,
		},
	}, pipeWorkerRequestTimeout())

	if err != nil {
		return PressButtonResponse(map[string]interface{}{
			"success":    false,
			"element_id": elementID,
			"wait_state": "worker_dispatch_failed",
			"error_code": "pipe_worker_failed",
			"message":    fmt.Sprintf("Failed to press button %s through worker: %v", responseElementID(elementID), err),
		})
	}

	result, err := s.convertPipeWorkerCallToToolResult(call, "session", mainRef)
	if err != nil {
		return PressButtonResponse(map[string]interface{}{
			"success":    false,
			"element_id": elementID,
			"wait_state": "worker_dispatch_failed",
			"error_code": "conversion_failed",
			"message":    fmt.Sprintf("Failed to convert worker response for button %s: %v", responseElementID(elementID), err),
		})
	}

	// Extract data from result
	if result == nil {
		return PressButtonResponse(map[string]interface{}{
			"success":    false,
			"element_id": elementID,
			"wait_state": "worker_dispatch_failed",
			"error_code": "null_result",
			"message":    "Smart dispatch returned nil result",
		})
	}

	// Result is already formatted, but we need to adapt it for button response
	if structured, ok := result.StructuredContent.(map[string]interface{}); ok {
		// If it's a success response from worker
		if success, _ := structured["success"].(bool); success {
			adapted := cloneStringInterfaceMap(structured)
			adapted["element_id"] = elementID
			if adapted["message"] == nil || adapted["message"] == "" {
				adapted["message"] = "button pressed"
			}
			return PressButtonSuccessResponse(adapted)
		}

		// If it's an error response (busy, exclusive, etc.)
		return PressButtonResponse(structured)
	}

	// Fallback: return as-is
	return result, nil
}
