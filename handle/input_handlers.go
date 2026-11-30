package handle

import (
	"context"
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"

	"github.com/mark3labs/mcp-go/mcp"
)

// SendKeyHandler 发送按键。预检 IsVKeyAllowed，经 pipe worker 派发 send_vkey 并返回结构化结果。
func (s *Server) SendKeyHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	mainRef, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	key, err := request.RequireString("key")
	if err != nil {
		return ErrorResponse("%s", err)
	}

	vkey, err := parseKey(key)
	if err != nil {
		return ErrorResponse("Invalid key: %v", err)
	}
	waitTime := max(request.GetInt("wait_time", 1000), 500)
	windowID := request.GetString("window_id", "wnd[0]")
	if vkey == sapgui.VKeyF8 {
		payload := map[string]interface{}{"window_id": windowID, "vkey": int(vkey), "wait_time": waitTime}
		if confirmation, allowed := s.requireActionConfirmation(request, "sap_send_key", "F8", mainRef, windowID, payload); !allowed {
			return confirmation, nil
		}
	}
	return s.sendKeyPipeFastResult(ctx, mainRef, windowID, key, vkey, waitTime)
}

func (s *Server) sendKeyPipeFastResult(ctx context.Context, mainRef, windowID, key string, vkey sapgui.SapVKey, waitTime int) (*mcp.CallToolResult, error) {
	if strings.TrimSpace(windowID) == "" {
		windowID = "wnd[0]"
	}

	// Use pipe worker
	call, err := s.callPipeWorker(ctx, "session", mainRef, pipeWorkerRequest{
		Tool:   "session",
		Action: "send_vkey",
		Payload: map[string]interface{}{
			"window_id": windowID,
			"vkey":      int(vkey),
			"wait_time": waitTime,
		},
	}, pipeWorkerRequestTimeout())

	if err != nil {
		return SendKeyResponse(map[string]interface{}{
			"success":    false,
			"key":        key,
			"vkey":       int(vkey),
			"window_id":  responseElementID(windowID),
			"wait_state": "worker_dispatch_failed",
			"error_code": "pipe_worker_failed",
			"message":    fmt.Sprintf("Failed to send %s through worker: %v", key, err),
		})
	}

	result, err := s.convertPipeWorkerCallToToolResult(call, "session", mainRef)
	if err != nil {
		return SendKeyResponse(map[string]interface{}{
			"success":    false,
			"key":        key,
			"vkey":       int(vkey),
			"window_id":  responseElementID(windowID),
			"wait_state": "worker_dispatch_failed",
			"error_code": "conversion_failed",
			"message":    fmt.Sprintf("Failed to convert worker response for %s: %v", key, err),
		})
	}

	// Extract data from result
	if result == nil {
		return SendKeyResponse(map[string]interface{}{
			"success":    false,
			"key":        key,
			"vkey":       int(vkey),
			"window_id":  responseElementID(windowID),
			"wait_state": "worker_dispatch_failed",
			"error_code": "null_result",
			"message":    "Worker dispatch returned nil result",
		})
	}

	// Check if the operation was successful
	if structured, ok := result.StructuredContent.(map[string]interface{}); ok {
		if success, _ := structured["success"].(bool); !success {
			return SendKeyResponse(structured)
		}

		// Success - adapt the response
		adapted := cloneStringInterfaceMap(structured)
		adapted["sent"] = true
		adapted["key"] = key
		adapted["vkey"] = int(vkey)
		adapted["window_id"] = responseElementID(firstNonEmpty(firstStringField(adapted, "window_id"), windowID))
		if adapted["message"] == nil || adapted["message"] == "" {
			adapted["message"] = "vkey sent"
		}
		return SendKeySuccessResponse(adapted)
	}

	// Fallback: return as-is
	return result, nil
}

// parseKey 解析按键字符串为 VKey
func parseKey(key string) (sapgui.SapVKey, error) {
	key = strings.ToUpper(strings.TrimSpace(key))

	switch key {
	case "ENTER", "RETURN", "CR":
		return sapgui.VKeyEnter, nil
	case "BACK":
		return sapgui.VKeyF3, nil
	case "EXIT":
		return sapgui.VKeyShiftF3, nil
	case "CANCEL":
		return sapgui.VKeyF12, nil
	case "F1":
		return sapgui.VKeyF1, nil
	case "F2":
		return sapgui.VKeyF2, nil
	case "F3":
		return sapgui.VKeyF3, nil
	case "F4":
		return sapgui.VKeyF4, nil
	case "F5":
		return sapgui.VKeyF5, nil
	case "F6":
		return sapgui.VKeyF6, nil
	case "F7":
		return sapgui.VKeyF7, nil
	case "F8":
		return sapgui.VKeyF8, nil
	case "F9":
		return sapgui.VKeyF9, nil
	case "F10":
		return sapgui.VKeyF10, nil
	case "F11":
		return 0, fmt.Errorf("F11 has no standalone VKey in SAP GUI Scripting. Use 'CTRL+F11' for VKeyCtrlF11")
	case "F12":
		return sapgui.VKeyF12, nil
	case "CTRL+S", "CTRLS", "SAVE":
		return sapgui.VKeyCtrlS, nil
	case "SHIFT+F1":
		return sapgui.VKeyShiftF1, nil
	case "SHIFT+F2":
		return sapgui.VKeyShiftF2, nil
	case "SHIFT+F3":
		return sapgui.VKeyShiftF3, nil
	case "SHIFT+F4":
		return sapgui.VKeyShiftF4, nil
	case "SHIFT+F5":
		return sapgui.VKeyShiftF5, nil
	case "SHIFT+F6":
		return sapgui.VKeyShiftF6, nil
	case "SHIFT+F7":
		return sapgui.VKeyShiftF7, nil
	case "SHIFT+F8":
		return sapgui.VKeyShiftF8, nil
	case "SHIFT+F9":
		return sapgui.VKeyShiftF9, nil
	case "SHIFT+CTRL+0":
		return sapgui.VKeyShiftCtrl0, nil
	case "SHIFT+F11":
		return sapgui.VKeyShiftF11, nil
	case "SHIFT+F12":
		return sapgui.VKeyShiftF12, nil
	case "CTRL+F1":
		return sapgui.VKeyCtrlF1, nil
	case "CTRL+F2":
		return sapgui.VKeyCtrlF2, nil
	case "CTRL+F3":
		return sapgui.VKeyCtrlF3, nil
	case "CTRL+F4":
		return sapgui.VKeyCtrlF4, nil
	case "CTRL+F5":
		return sapgui.VKeyCtrlF5, nil
	case "CTRL+F6":
		return sapgui.VKeyCtrlF6, nil
	case "CTRL+F7":
		return sapgui.VKeyCtrlF7, nil
	case "CTRL+F8":
		return sapgui.VKeyCtrlF8, nil
	case "CTRL+F9":
		return sapgui.VKeyCtrlF9, nil
	case "CTRL+F10":
		return sapgui.VKeyCtrlF10, nil
	case "CTRL+F11":
		return sapgui.VKeyCtrlF11, nil
	case "CTRL+F12":
		return sapgui.VKeyCtrlF12, nil
	case "CTRL+E":
		return sapgui.VKeyCtrlE, nil
	case "CTRL+F":
		return sapgui.VKeyCtrlF, nil
	case "CTRL+N":
		return sapgui.VKeyCtrlN, nil
	case "CTRL+O":
		return sapgui.VKeyCtrlO, nil
	case "CTRL+X", "CUT":
		return sapgui.VKeyCtrlX, nil
	case "CTRL+C", "COPY":
		return sapgui.VKeyCtrlC, nil
	case "CTRL+V", "PASTE":
		return sapgui.VKeyCtrlV, nil
	case "CTRL+Z", "UNDO":
		return sapgui.VKeyCtrlZ, nil
	case "TAB":
		return 0, fmt.Errorf("TAB has no VKey mapping in SAP GUI Scripting. Use 'ENTER' or navigate directly to the target field")
	case "ESC":
		return 0, fmt.Errorf("ESC has no VKey mapping in SAP GUI Scripting. Use 'F12' (Cancel) or 'F3' (Back) instead")
	case "PAGEUP", "PAGE_UP", "PGUP":
		return sapgui.VKeyPageUp, nil
	case "PAGEDOWN", "PAGE_DOWN", "PGDN":
		return sapgui.VKeyPageDown, nil
	case "CTRL+PAGEUP":
		return sapgui.VKeyCtrlPageUp, nil
	case "CTRL+PAGEDOWN":
		return sapgui.VKeyCtrlPageDown, nil
	case "CTRL+G":
		return sapgui.VKeyCtrlG, nil
	case "CTRL+R":
		return sapgui.VKeyCtrlR, nil
	case "CTRL+P":
		return sapgui.VKeyCtrlP, nil
	default:
		return 0, fmt.Errorf("unknown key: %s", key)
	}
}
