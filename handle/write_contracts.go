package handle

import (
	"errors"
	"fmt"
	"strings"
)

// writeStageError carries whether a failed write may still have reached SAP.
// ResultUnknown=true means the caller must not retry blindly.
type writeStageError struct {
	Stage         string
	ResultUnknown bool
	Err           error
}

func (e *writeStageError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *writeStageError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type buttonPressTargeter interface {
	Changeable() (bool, error)
	Press() error
}

// pressVerifiedButtonTarget refuses to call Press unless the button is a
// changeable GuiButton. A Press COM error is reported as an unknown result.
func pressVerifiedButtonTarget(target buttonPressTargeter) error {
	changeable, err := target.Changeable()
	if err != nil {
		return &writeStageError{Stage: "changeable_read", Err: fmt.Errorf("read button Changeable: %w", err)}
	}
	if !changeable {
		return &writeStageError{Stage: "not_changeable", Err: fmt.Errorf("button is disabled or read-only")}
	}
	if err := target.Press(); err != nil {
		return &writeStageError{Stage: "press", ResultUnknown: true, Err: fmt.Errorf("press button: %w", err)}
	}
	return nil
}

type textWriteTargeter interface {
	Changeable() (bool, error)
	SetText(string) error
	Text() (string, error)
}

func isTextSetType(rawType, effectiveType string) bool {
	switch strings.ToLower(strings.TrimSpace(firstNonEmpty(effectiveType, rawType))) {
	case "guitextfield", "guictextfield", "guiokcodefield":
		return true
	default:
		return false
	}
}

func isPasswordTextType(rawType, effectiveType string) bool {
	for _, typ := range []string{rawType, effectiveType} {
		if strings.EqualFold(strings.TrimSpace(typ), "GuiPasswordField") {
			return true
		}
	}
	return false
}

func setTextVerifiedTarget(target textWriteTargeter, value string, verificationSupported bool) (string, error) {
	changeable, err := target.Changeable()
	if err != nil {
		return "", &writeStageError{Stage: "changeable_read", Err: fmt.Errorf("read text Changeable: %w", err)}
	}
	if !changeable {
		return "", &writeStageError{Stage: "not_changeable", Err: fmt.Errorf("text element is disabled or read-only")}
	}
	if err := target.SetText(value); err != nil {
		return "", &writeStageError{Stage: "set_text", ResultUnknown: true, Err: fmt.Errorf("set text: %w", err)}
	}
	if !verificationSupported {
		return "", &writeStageError{
			Stage:         "verification_unsupported",
			ResultUnknown: true,
			Err:           fmt.Errorf("text was written but this component type cannot be read back for verification"),
		}
	}
	actual, err := target.Text()
	if err != nil {
		return "", &writeStageError{Stage: "readback", ResultUnknown: true, Err: fmt.Errorf("read back text: %w", err)}
	}
	if actual != value {
		return actual, &writeStageError{
			Stage: "verification_mismatch",
			Err:   fmt.Errorf("text readback mismatch: expected %q, got %q", value, actual),
		}
	}
	return actual, nil
}

func validateActionSnapshot(snapshot map[string]interface{}) error {
	if snapshot == nil {
		return fmt.Errorf("action snapshot is unavailable")
	}
	if text := strings.TrimSpace(stringFromInterface(snapshot["busy_error"])); text != "" {
		return fmt.Errorf("read session Busy: %s", text)
	}
	busy, known := snapshot["busy"].(bool)
	if !known {
		return fmt.Errorf("session Busy state is unavailable")
	}
	if busy {
		return fmt.Errorf("session is still busy")
	}
	if window := mapFromAny(snapshot["window"]); window == nil {
		return fmt.Errorf("active window is unavailable")
	}
	if text := strings.TrimSpace(stringFromInterface(snapshot["window_error"])); text != "" {
		return fmt.Errorf("read active window: %s", text)
	}
	if _, ok := snapshot["statusbar"].(map[string]interface{}); !ok {
		return fmt.Errorf("statusbar state is unavailable")
	}
	if text := strings.TrimSpace(stringFromInterface(snapshot["statusbar_error"])); text != "" {
		return fmt.Errorf("read statusbar: %s", text)
	}
	if text := strings.TrimSpace(stringFromInterface(snapshot["windows_error"])); text != "" {
		return fmt.Errorf("read active windows: %s", text)
	}
	return nil
}

// finalizePressButtonPostState distinguishes a mechanically pressed button
// from a verified business outcome. An unreadable or still-busy screen is
// reported as pending and is never promoted to success.
func finalizePressButtonPostState(result, after map[string]interface{}) error {
	if result == nil {
		return nil
	}
	if _, ok := result["pressed"].(bool); !ok {
		result["pressed"] = false
	}
	result["dispatch_accepted"] = true
	result["business_success"] = false
	result["pending"] = false
	result["retry_safe"] = false
	result["verified"] = false
	result["verification_state"] = "unavailable"

	if err := validateActionSnapshot(after); err != nil {
		result["success"] = false
		result["pending"] = true
		result["retry_safe"] = false
		result["action_result_unknown"] = true
		result["operation_state"] = "pending"
		result["error_code"] = "post_state_unavailable"
		result["message"] = "button pressed; post-press state is unavailable"
		return &writeStageError{Stage: "post_state", ResultUnknown: true, Err: err}
	}

	result["verified"] = true
	result["verification_state"] = "post_state_verified"
	result["window_after"] = after["window"]
	result["transaction_after"] = stringFromInterface(after["transaction"])
	result["statusbar_after"] = stringFromInterfaceMap(after["statusbar"])
	result["active_windows"] = after["active_windows"]
	result["processing"] = false
	result["screen_changed"] = directSnapshotScreenChanged(map[string]interface{}{
		"window":      result["window_before"],
		"transaction": result["transaction_before"],
	}, after)
	result["window_changed"] = directSnapshotWindowChanged(map[string]interface{}{
		"window": result["window_before"],
	}, after)
	result["statusbar_changed"] = directSnapshotStatusbarChanged(map[string]interface{}{
		"statusbar": result["statusbar_before"],
	}, after)

	windows := mapsFromAny(after["active_windows"])
	modals := buildModalSummary(windows)
	if boolFromInterface(modals["has_modal_window"]) {
		result["modals"] = modals
		result["requires_modal_dismissal"] = true
	} else {
		result["requires_modal_dismissal"] = false
	}

	failure := detectSendCommandFailure(map[string]interface{}{
		"screen": map[string]interface{}{"statusbar": after["statusbar"]},
		"modals": modals,
	}, nil)
	if failure != nil {
		result["success"] = false
		result["failure"] = failure
		result["message"] = sendCommandFailureMessage(failure)
		if failure["type"] == "modal_popup" {
			result["pending"] = true
			result["operation_state"] = "blocked"
		} else {
			result["pending"] = false
			result["operation_state"] = "failed"
		}
		result["error_code"] = firstNonEmpty(stringFromInterface(failure["reason"]), "sap_blocked")
		return &writeStageError{Stage: "sap_blocked", Err: fmt.Errorf("%s", firstNonEmpty(stringFromInterface(failure["text"]), "SAP rejected the button action"))}
	}

	result["success"] = true
	result["pending"] = false
	result["operation_state"] = "post_state_verified"
	result["message"] = "button pressed; business outcome is not inferred"
	return nil
}

// contractActionHandler is the write-action variant that keeps structured
// failure data produced by a direct worker. It prevents a failed verification
// from being flattened into a success=false response with no evidence.
func contractActionHandler(payloadKeys []string, fn func(pipeWorkerRequest) (map[string]interface{}, string, error)) HandlerFunc {
	return func(req pipeWorkerRequest, info pipeWorkerInfo) pipeWorkerResponse {
		resp := pipeWorkerResponse{Version: pipeWorkerVersion, RequestID: req.RequestID, Worker: info, Data: map[string]interface{}{}}
		if err := validateRequest(req).RequireSessionID().RequirePayload(payloadKeys...).Check(); err != nil {
			return errorResponse(resp, "invalid_request", "missing_required", err.Error())
		}
		data, message, err := fn(req)
		if err != nil {
			var dataErr *pipeWorkerDataError
			if errors.As(err, &dataErr) && dataErr.Data != nil {
				resp.Data = dataErr.Data
			}
			waitState := firstNonEmpty(stringFromMap(resp.Data, "wait_state"), "sap_com_error")
			errorCode := firstNonEmpty(stringFromMap(resp.Data, "error_code"), "sap_com_error")
			return errorResponse(resp, waitState, errorCode, err.Error())
		}
		resp.Success = true
		resp.WaitState = "ok"
		resp.Message = message
		for key, value := range data {
			resp.Data[key] = value
		}
		return resp
	}
}
