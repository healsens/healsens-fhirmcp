// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func searchSchema() map[string]any {
	stringOrStringArray := map[string]any{"oneOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"resource_type": map[string]any{"type": "string"},
			"patient_id":    map[string]any{"type": "string"},
			"params":        map[string]any{"type": "object", "additionalProperties": stringOrStringArray},
			"count":         map[string]any{"type": "integer", "minimum": 0, "maximum": 100},
			"sort":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"summary":       map[string]any{"type": "string", "enum": []string{"true", "text", "data", "count", "false"}},
			"elements":      map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"include":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"revinclude":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"total":         map[string]any{"type": "string", "enum": []string{"none", "estimate", "accurate"}},
			"page_token":    map[string]any{"type": "string"},
		},
		"oneOf": []any{
			map[string]any{
				"required": []string{"resource_type"},
				"not":      map[string]any{"required": []string{"page_token"}},
			},
			map[string]any{
				"required": []string{"page_token"},
				"not":      map[string]any{"required": []string{"resource_type"}},
			},
		},
	}
}
