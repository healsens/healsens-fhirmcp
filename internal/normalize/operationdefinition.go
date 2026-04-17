// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import "github.com/healsens/healsens-fhirmcp/internal/r5"

// OperationDefinitionSummary creates a compact summary for an operation definition.
func OperationDefinitionSummary(def *r5.OperationDefinition) map[string]any {
	params := make([]map[string]any, 0, len(def.Parameter))
	for _, parameter := range def.Parameter {
		entry := map[string]any{
			"name":   parameter.Name,
			"use":    parameter.Use,
			"max":    parameter.Max,
			"type":   parameter.Type,
			"searchType": parameter.SearchType,
			"targetProfile": parameter.TargetProfile,
		}
		if parameter.Min != nil {
			entry["min"] = *parameter.Min
		}
		params = append(params, entry)
	}
	return map[string]any{
		"url":          def.URL,
		"name":         def.Name,
		"code":         def.Code,
		"status":       def.Status,
		"affectsState": def.AffectsState,
		"system":       def.System,
		"type":         def.Type,
		"instance":     def.Instance,
		"resource":     def.Resource,
		"inputProfile": def.InputProfile,
		"outputProfile": def.OutputProfile,
		"parameter":    params,
	}
}
