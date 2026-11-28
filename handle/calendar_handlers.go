package handle

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// CalendarHandler is the unified calendar control tool handler.
// action: "select_date" | "select_range" | "select_month" | "select_week" | "info"
func (s *Server) CalendarHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := requireExplicitSessionID(request); err != nil {
		return ErrorResponse("%s", err)
	}
	elementID, err := request.RequireString("element_id")
	if err != nil {
		return ErrorResponse("element_id is required: %v", err)
	}
	action, err := request.RequireString("action")
	if err != nil {
		return ErrorResponse("action is required: %v", err)
	}

	switch action {
	case "select_date":
		date, err := request.RequireString("date")
		if err != nil {
			return ErrorResponse("date is required for action 'select_date' (format YYYYMMDD): %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "calendar.select_date", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "calendar_select_date", "calendar.select_date", elementID, map[string]interface{}{"date": date})

	case "select_range":
		from, err := request.RequireString("from")
		if err != nil {
			return ErrorResponse("from is required for action 'select_range' (format YYYYMMDD): %v", err)
		}
		to, err := request.RequireString("to")
		if err != nil {
			return ErrorResponse("to is required for action 'select_range' (format YYYYMMDD): %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "calendar.select_range", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "calendar_select_range", "calendar.select_range", elementID, map[string]interface{}{
			"from": from,
			"to":   to,
		})

	case "select_month":
		month, err := request.RequireInt("month")
		if err != nil {
			return ErrorResponse("month is required for action 'select_month': %v", err)
		}
		year, err := request.RequireInt("year")
		if err != nil {
			return ErrorResponse("year is required for action 'select_month': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "calendar.select_month", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "calendar_select_month", "calendar.select_month", elementID, map[string]interface{}{
			"month": month,
			"year":  year,
		})

	case "select_week":
		week, err := request.RequireInt("week")
		if err != nil {
			return ErrorResponse("week is required for action 'select_week': %v", err)
		}
		year, err := request.RequireInt("year")
		if err != nil {
			return ErrorResponse("year is required for action 'select_week': %v", err)
		}
		sessionID, missingSession := s.requirePipeFastSessionID(request, "calendar.select_week", elementID)
		if missingSession != nil {
			return missingSession, nil
		}
		return s.componentPipeFastResult(ctx, sessionID, "calendar_select_week", "calendar.select_week", elementID, map[string]interface{}{
			"week": week,
			"year": year,
		})

	case "info":
		return s.callReadWorker(ctx, request, "calendar-info", "component", "calendar_info", map[string]interface{}{
			"element_id": elementID,
		})

	default:
		return ErrorResponse("Invalid action '%s'. Valid: select_date, select_range, select_month, select_week, info", action)
	}
}
