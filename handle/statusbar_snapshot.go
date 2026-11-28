package handle

import (
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

func (s *Server) collectStatusbarDetails(session *sapgui.GuiSession, windowID string) map[string]interface{} {
	if windowID == "" {
		windowID = "wnd[0]"
	}
	result := map[string]interface{}{
		"window_id": responseElementID(windowID),
	}
	result["busy_known"] = false
	result["busy_check_skipped"] = true

	comp, err := session.FindById(windowID + "/sbar")
	if err != nil {
		result["available"] = false
		result["error"] = err.Error()
		return result
	}
	defer comp.Release()

	result["available"] = true
	if sbar := comp.AsGuiStatusbar(); sbar != nil {
		if text, err := sbar.Text(); err == nil {
			result["text"] = text
			result["has_message"] = text != ""
		}
		if messageType, err := sbar.MessageType(); err == nil {
			result["message_type"] = messageType
		}
		if messageAsPopup, err := sbar.MessageAsPopup(); err == nil {
			result["message_as_popup"] = messageAsPopup
		}
		if messageID, err := sbar.MessageId(); err == nil && messageID != "" {
			result["message_id"] = messageID
		}
		if messageNumber, err := sbar.MessageNumber(); err == nil && messageNumber != "" {
			result["message_number"] = messageNumber
		}
	}

	panes := make([]map[string]interface{}, 0)
	for i := 0; i < 12; i++ {
		paneID := fmt.Sprintf("%s/sbar/pane[%d]", windowID, i)
		paneComp, err := session.FindById(paneID)
		if err != nil {
			if i > 0 {
				break
			}
			continue
		}
		pane := paneComp.AsGuiStatusPane()
		if pane == nil {
			paneComp.Release()
			continue
		}
		item := map[string]interface{}{
			"index": i,
			"id":    responseElementID(paneID),
		}
		if text, err := pane.Text(); err == nil && readableStatusbarText(text) {
			item["text"] = text
		}
		if tooltip, err := pane.Tooltip(); err == nil && tooltip != "" {
			item["tooltip"] = tooltip
		}
		if accText, err := pane.AccText(); err == nil && accText != "" {
			item["acc_text"] = accText
		}
		panes = append(panes, item)
		paneComp.Release()
	}
	if len(panes) > 0 {
		result["panes"] = panes
		result["left_status_pane"] = panes[0]
	}
	return result
}

func readableStatusbarText(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsRune(text, '\uFFFD')
}
