// SPDX-License-Identifier: MIT
// Package jsonvalue copies parsed JSON without retaining arbitrary application
// objects, callbacks or private handles through read-only observation records.
package jsonvalue

import "encoding/json"

func Copy(value any) any { return copyAt(value, 0) }
func copyAt(value any, depth int) any {
	if depth > 64 {
		return "[REDACTED]"
	}
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for k, child := range v {
			result[k] = copyAt(child, depth+1)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, child := range v {
			result[i] = copyAt(child, depth+1)
		}
		return result
	case string, json.Number, bool, nil:
		return v
	default:
		return "[REDACTED]"
	}
}
