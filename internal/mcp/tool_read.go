// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func readSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"resource_type", "id"},
		"properties": map[string]any{
			"resource_type": map[string]any{"type": "string"},
			"id":            map[string]any{"type": "string"},
			"summary":       map[string]any{"type": "string", "enum": []string{"text"}},
		},
	}
}
