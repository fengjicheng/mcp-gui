package handle

import (
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

func JSONResponse(result map[string]interface{}) (*mcp.CallToolResult, error) {
	promotePipeWorkerStableResultFields(result, result["worker_response"])
	applyPipeWorkerStableResultSemantics(result)
	normalizeResponseIDs(result)
	jsonData, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal result: %v", err)), nil
	}

	toolResult := mcp.NewToolResultStructured(result, string(jsonData))
	toolResult.IsError = responseBusinessFailure(result)
	return toolResult, nil
}

func responseBusinessFailure(result map[string]interface{}) bool {
	for _, key := range []string{"success", "business_success", "overall_business_success"} {
		if value, ok := result[key].(bool); ok && !value {
			return true
		}
	}
	return false
}

func SuccessResponse(data map[string]interface{}) (*mcp.CallToolResult, error) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["success"] = true
	return JSONResponse(data)
}

func ErrorResponse(format string, args ...interface{}) (*mcp.CallToolResult, error) {
	message := fmt.Sprintf(format, args...)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent(message),
		},
		StructuredContent: map[string]interface{}{
			"success": false,
			"error":   message,
		},
		IsError: true,
	}, nil
}

func TextResponse(text string) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultStructured(map[string]interface{}{
		"success": true,
		"text":    text,
	}, text), nil
}

func refreshResultText(result *mcp.CallToolResult) {
	if result == nil {
		return
	}
	structured, ok := result.StructuredContent.(map[string]interface{})
	if !ok {
		return
	}
	jsonData, err := json.Marshal(structured)
	if err != nil {
		return
	}
	text := string(jsonData)
	if len(result.Content) == 0 {
		result.Content = []mcp.Content{mcp.NewTextContent(text)}
		return
	}
	if _, ok := result.Content[0].(mcp.TextContent); ok {
		result.Content[0] = mcp.NewTextContent(text)
	}
}

func normalizeResponseIDs(value interface{}) {
	switch v := value.(type) {
	case map[string]interface{}:
		for key, item := range v {
			switch key {
			case "id", "element_id", "requested_element_id", "resolved_element_id", "window_id", "inner_shell_id", "root":
				if s, ok := item.(string); ok {
					v[key] = responseElementID(s)
					continue
				}
			}
			normalizeResponseIDs(item)
		}
	case []interface{}:
		for i := range v {
			normalizeResponseIDs(v[i])
		}
	case []map[string]interface{}:
		for i := range v {
			normalizeResponseIDs(v[i])
		}
	}
}
