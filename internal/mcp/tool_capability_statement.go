// SPDX-License-Identifier: AGPL-3.0-only

package mcp

func capabilitySchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"mode":    map[string]any{"type": "string", "enum": []string{"full", "normative"}},
			"refresh": map[string]any{"type": "boolean"},
		},
	}
}
