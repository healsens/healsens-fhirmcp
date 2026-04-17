// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func structureDefinitionSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"resource_type":      map[string]any{"type": "string"},
			"canonical_url":      map[string]any{"type": "string"},
			"id":                 map[string]any{"type": "string"},
			"source_preference":  map[string]any{"type": "string", "enum": []string{"auto", "target", "core"}, "default": "auto"},
			"refresh":            map[string]any{"type": "boolean"},
		},
		"oneOf": []any{
			map[string]any{"required": []string{"resource_type"}},
			map[string]any{"required": []string{"canonical_url"}},
			map[string]any{"required": []string{"id"}},
		},
	}
}
