// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import "github.com/healsens/healsens-fhirmcp/internal/r5"

// CapabilitySummary provides a compact view of server capabilities.
func CapabilitySummary(capability *r5.CapabilityStatement) map[string]any {
	resources := make([]map[string]any, 0)
	operations := make([]map[string]any, 0)
	for _, rest := range capability.Rest {
		for _, op := range rest.Operation {
			operations = append(operations, map[string]any{"scope": "system", "definition": op.Definition, "name": op.Name})
		}
		for _, resource := range rest.Resource {
			interactions := make([]string, 0, len(resource.Interaction))
			searchParams := make([]string, 0, len(resource.SearchParam))
			ops := make([]map[string]any, 0, len(resource.Operation))
			for _, interaction := range resource.Interaction {
				interactions = append(interactions, interaction.Code)
			}
			for _, searchParam := range resource.SearchParam {
				searchParams = append(searchParams, searchParam.Name)
			}
			for _, op := range resource.Operation {
				ops = append(ops, map[string]any{"scope": "type-or-instance", "definition": op.Definition, "name": op.Name})
			}
			resources = append(resources, map[string]any{
				"type":         resource.Type,
				"interactions": interactions,
				"searchParams": searchParams,
				"operations":   ops,
			})
		}
	}
	summary := map[string]any{
		"fhirVersion": capability.FHIRVersion,
		"format":      capability.Format,
		"resources":   resources,
		"operations":  operations,
	}
	if capability.Software != nil {
		summary["software"] = capability.Software
	}
	if capability.Implementation != nil {
		summary["implementation"] = capability.Implementation
	}
	return summary
}
