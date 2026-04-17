// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import (
	"github.com/healsens/healsens-fhirmcp/internal/r5"
	"github.com/healsens/healsens-fhirmcp/internal/schema"
)

// StructureDefinitionSummary creates a compact summary for a structure definition.
func StructureDefinitionSummary(def *r5.StructureDefinition) map[string]any {
	return map[string]any{
		"url":                  def.URL,
		"version":              def.Version,
		"name":                 def.Name,
		"title":                def.Title,
		"status":               def.Status,
		"kind":                 def.Kind,
		"type":                 def.Type,
		"abstract":             def.Abstract,
		"baseDefinition":       def.BaseDefinition,
		"derivation":           def.Derivation,
		"snapshotAvailable":    def.Snapshot != nil && len(def.Snapshot.Element) > 0,
		"differentialAvailable": def.Differential != nil && len(def.Differential.Element) > 0,
		"elements":             schema.CompactElementSummary(def),
	}
}
