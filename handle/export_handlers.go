package handle

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// GridViewExportHandler 导出 ALV GridView 数据到本地文件 (CSV/TXT)
// 流程参考 SAP GUI Scripting: PressToolbarContextButton("&MB_EXPORT") -> SelectContextMenuItem("&PC") -> 保存对话框
func (s *Server) GridViewExportHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sessionID, err := requireExplicitSessionID(request)
	if err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("%s", err)
	}

	directory := request.GetString("directory", os.TempDir())
	filename := request.GetString("filename", fmt.Sprintf("export_%d.txt", time.Now().Unix()))
	encoding := request.GetString("encoding", "4110")

	if err := os.MkdirAll(directory, 0755); err != nil {
		return ErrorResponse("Failed to create directory '%s': %v", directory, err)
	}

	return s.gridViewExportPipeResult(ctx, sessionID, elementID, directory, filename, encoding)
}

func (s *Server) gridViewExportPipeResult(ctx context.Context, sessionID, elementID, directory, filename, encoding string) (*mcp.CallToolResult, error) {
	if sessionID == "" {
		return gridViewExportPipeErrorResponse(elementID, "", "missing_session", "missing_session_id", nil, "Cannot export grid view through pipe worker: session_id is required.")
	}

	call, err := s.callPipeWorker(ctx, "grid-view-export", sessionID, pipeWorkerRequest{
		Tool:   "grid_view",
		Action: "export",
		Payload: map[string]interface{}{
			"element_id": elementID,
			"directory":  directory,
			"filename":   filename,
			"encoding":   encoding,
		},
	}, 75*time.Second) // 匹配 worker 侧的 60s 对话框等待和操作缓冲
	worker := pipeWorkerResultMap(call, "grid-view-export", sessionID)
	if err != nil {
		return gridViewExportPipeErrorResponse(elementID, sessionID, "worker_dispatch_failed", "pipe_worker_failed", worker, fmt.Sprintf("Failed to export grid view %s through pipe worker: %v", responseElementID(elementID), err))
	}
	if !call.Response.Success {
		return gridViewExportPipeErrorResponse(elementID, sessionID, firstNonEmpty(call.Response.WaitState, "worker_dispatch_failed"), firstNonEmpty(call.Response.ErrorCode, "pipe_worker_failed"), worker, firstNonEmpty(call.Response.Message, "Pipe worker failed to export grid view."), call.Response.Data)
	}

	result := map[string]interface{}{
		"success":             true,
		"action":              "grid_view_export",
		"element_id":          elementID,
		"session_id":          sessionID,
		"directory":           directory,
		"filename":            filename,
		"encoding":            encoding,
		"file_path":           filepath.Join(directory, filename),
		"dispatch_method":     "pipe_worker",
		"dispatch_accepted":   true,
		"worker":              worker,
		"worker_response":     call.Response.Data,
		"debug_safe_dispatch": true,
		"message":             "Grid view export dispatched through pipe worker",
		"next_step_hint":      "Check the returned file_path or read inspect_sap_gui view=statusbar/view=tree if SAP GUI state is needed.",
	}
	for key, value := range call.Response.Data {
		result[key] = value
	}
	return SuccessResponse(result)
}

func gridViewExportPipeErrorResponse(elementID, sessionID, waitState, errorCode string, worker map[string]interface{}, message string, workerResponses ...map[string]interface{}) (*mcp.CallToolResult, error) {
	// 根据错误类型提供具体的恢复提示（条件 recovery_hint + troubleshooting 逻辑留在适配器内）
	var recoveryHint string
	var extra map[string]interface{}
	if errorCode == "worker_timeout" || waitState == "background_operation_timeout" {
		recoveryHint = "The export operation timed out, likely due to a security dialog awaiting user approval. Steps to recover: 1) Use inspect_sap_gui views=['windows'] to check for open modal dialogs (wnd[1]), 2) If a dialog exists, manually approve it in SAP GUI, 3) Retry the export, or 4) Contact your SAP administrator to disable security warnings for export operations."
		extra = map[string]interface{}{
			"troubleshooting": []string{
				"Check for SAP GUI modal window: inspect_sap_gui views=['windows']",
				"Manually approve any security dialog in SAP GUI",
				"SAP Basis: Set profile parameter sapgui/user_scripting = TRUE (no warnings)",
				"Retry export after clearing any dialogs",
			},
		}
	} else {
		recoveryHint = "The MCP coordinator stayed healthy. Check SAP GUI for an open export or security dialog, then retry or inspect with inspect_sap_gui view=tree or view=statusbar."
	}
	if extra == nil {
		extra = map[string]interface{}{}
	}
	if len(workerResponses) > 0 {
		for _, key := range []string{"stage", "menu_items", "target_menu_item_id", "diagnostic_error", "export_action_dispatched", "operation_state"} {
			if value, ok := workerResponses[0][key]; ok {
				extra[key] = value
			}
		}
	}

	return buildPipeErrorResponse(pipeErrorOpts{
		action:          "grid_view_export",
		sessionID:       sessionID,
		elementID:       elementID,
		waitState:       waitState,
		errorCode:       errorCode,
		message:         message,
		recoveryHint:    recoveryHint,
		worker:          worker,
		extra:           extra,
		workerResponses: workerResponses,
	})
}
