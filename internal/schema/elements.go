// SPDX-License-Identifier: AGPL-3.0-only

package schema

import (
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

// AllowedElements returns top-level element names from snapshot or differential.
func AllowedElements(sd *r5.StructureDefinition) map[string]struct{} {
	allowed := make(map[string]struct{})
	if sd == nil {
		return allowed
	}
	elements := structureElements(sd)
	prefix := sd.Type + "."
	for _, el := range elements {
		if !strings.HasPrefix(el.Path, prefix) {
			continue
		}
		rest := strings.TrimPrefix(el.Path, prefix)
		if rest == "" || strings.Contains(rest, ".") {
			continue
		}
		allowed[rest] = struct{}{}
	}
	return allowed
}

// CompactElementSummary returns a model-friendly view of the definition elements.
func CompactElementSummary(sd *r5.StructureDefinition) []map[string]any {
	items := make([]map[string]any, 0)
	if sd == nil {
		return items
	}
	for _, el := range structureElements(sd) {
		types := make([]string, 0, len(el.Type))
		for _, typ := range el.Type {
			types = append(types, typ.Code)
		}
		entry := map[string]any{
			"path":      el.Path,
			"max":       el.Max,
			"types":     types,
			"isSummary": el.IsSummary,
		}
		if el.Min != nil {
			entry["min"] = *el.Min
		}
		items = append(items, entry)
	}
	return items
}

func structureElements(sd *r5.StructureDefinition) []r5.ElementDefinition {
	if sd.Snapshot != nil && len(sd.Snapshot.Element) > 0 {
		return sd.Snapshot.Element
	}
	if sd.Differential != nil && len(sd.Differential.Element) > 0 {
		return sd.Differential.Element
	}
	return nil
}
