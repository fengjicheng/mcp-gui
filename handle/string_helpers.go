package handle

import (
	"fmt"
	"strings"
)

// stringFromInterface converts an interface{} value to a trimmed string.
// Returns empty string if value is nil.
func stringFromInterface(value interface{}) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

// stringFromInterfaceMap safely converts an interface{} to map[string]interface{}.
// Returns empty map if value is not a map.
func stringFromInterfaceMap(value interface{}) map[string]interface{} {
	if typed, ok := value.(map[string]interface{}); ok {
		return typed
	}
	return map[string]interface{}{}
}

// firstStringField returns the first non-empty trimmed string value found among
// the given keys in data. Returns empty string if none match.
func firstStringField(data map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if value, ok := data[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// cloneStringInterfaceMap returns a shallow copy of the given map.
func cloneStringInterfaceMap(in map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
