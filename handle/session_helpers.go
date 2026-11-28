package handle

import (
	"fmt"
	"strings"

	"sap-gui-mcp/sapgui"
)

func componentID(component *sapgui.GuiComponent) (string, error) {
	if component == nil {
		return "", fmt.Errorf("component is nil")
	}
	id, err := component.Id()
	if err != nil {
		return "", err
	}
	return responseElementID(id), nil
}

func observableComponentID(component *sapgui.GuiComponent) string {
	id, _ := componentID(component)
	return id
}

func observableComponentName(component *sapgui.GuiComponent) string {
	if component == nil {
		return ""
	}
	name, _ := component.Name()
	return name
}

func responseElementID(id string) string {
	const sessionPrefix = "/app/con["
	if !strings.HasPrefix(id, sessionPrefix) {
		return id
	}
	parts := strings.SplitN(strings.TrimPrefix(id, "/"), "/", 4)
	if len(parts) < 4 {
		return id
	}
	return parts[3]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
