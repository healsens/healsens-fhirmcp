// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func invokeOperationSchema() map[string]any {
	stringOrStringArray := map[string]any{"oneOf": []any{map[string]any{"type": "string"}, map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"code", "scope"},
		"properties": map[string]any{
			"code": map[string]any{"type": "string"},
			"scope": map[string]any{"type": "string", "enum": []string{"system", "type", "instance"}},
			"resource_type": map[string]any{"type": "string"},
			"id": map[string]any{"type": "string"},
			"params": map[string]any{"type": "object", "additionalProperties": stringOrStringArray},
			"parameters_resource": map[string]any{"type": "object"},
		},
	}
}
