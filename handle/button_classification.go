package handle

import (
	"strings"
)

// isExecuteButton checks if this is an Execute/F8 button
func isExecuteButton(id, name, text, tooltip, defaultTooltip string) bool {
	haystack := strings.ToLower(strings.Join([]string{
		id,
		name,
		text,
		tooltip,
		defaultTooltip,
	}, " "))
	normalizedID := strings.ToLower(responseElementID(id))
	return strings.Contains(normalizedID, "wnd[0]/tbar[1]/btn[8]") ||
		strings.Contains(haystack, "execute") ||
		strings.Contains(haystack, "(f8)") ||
		strings.Contains(haystack, "f8") ||
		strings.Contains(haystack, "执行")
}
