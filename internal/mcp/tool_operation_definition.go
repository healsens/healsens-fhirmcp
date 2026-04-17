// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func operationDefinitionSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"canonical_url":     map[string]any{"type": "string"},
			"id":                map[string]any{"type": "string"},
			"code":              map[string]any{"type": "string"},
			"scope":             map[string]any{"type": "string", "enum": []string{"system", "type", "instance"}},
			"resource_type":     map[string]any{"type": "string"},
			"source_preference": map[string]any{"type": "string", "enum": []string{"auto", "target", "core"}, "default": "auto"},
			"refresh":           map[string]any{"type": "boolean"},
		},
		"oneOf": []any{
			map[string]any{"required": []string{"canonical_url"}},
			map[string]any{"required": []string{"id"}},
			map[string]any{"required": []string{"code", "scope"}},
		},
	}
}
