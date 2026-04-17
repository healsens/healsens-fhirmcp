// SPDX-License-Identifier: AGPL-3.0-only

package schema

import "strings"

// ExtractResourceSummary provides a compact schema-aware summary for arbitrary resources.
func ExtractResourceSummary(resource map[string]any, allowed map[string]struct{}) map[string]any {
	summary := map[string]any{}
	copyIfPresent(summary, resource, "resourceType")
	copyIfPresent(summary, resource, "id")
	if meta, ok := resource["meta"].(map[string]any); ok {
		copyIfPresent(summary, meta, "lastUpdated")
		if profiles, ok := meta["profile"]; ok {
			summary["profile"] = profiles
		}
	}
	for _, field := range []string{"status", "active", "intent", "priority"} {
		if elementAllowed(field, allowed) {
			copyIfPresent(summary, resource, field)
		}
	}
	for _, refField := range []string{"subject", "patient", "encounter"} {
		if !elementAllowed(refField, allowed) {
			continue
		}
		if ref, ok := resource[refField].(map[string]any); ok {
			if value, ok := ref["reference"]; ok {
				summary[refField] = value
			}
		}
	}
	if identifier, ok := resource["identifier"].([]any); ok && elementAllowed("identifier", allowed) && len(identifier) > 0 {
		items := make([]map[string]any, 0, len(identifier))
		for _, item := range identifier {
			idmap, ok := item.(map[string]any)
			if !ok {
				continue
			}
			entry := map[string]any{}
			copyIfPresent(entry, idmap, "system")
			copyIfPresent(entry, idmap, "value")
			if len(entry) > 0 {
				items = append(items, entry)
			}
		}
		if len(items) > 0 {
			summary["identifier"] = items
		}
	}
	if code, ok := resource["code"].(map[string]any); ok && elementAllowed("code", allowed) {
		if text, ok := code["text"]; ok {
			summary["code"] = text
		} else if coding, ok := code["coding"].([]any); ok && len(coding) > 0 {
			if first, ok := coding[0].(map[string]any); ok {
				if display, ok := first["display"]; ok {
					summary["code"] = display
				} else if codeValue, ok := first["code"]; ok {
					summary["code"] = codeValue
				}
			}
		}
	}
	for key, value := range resource {
		if strings.HasSuffix(key, "DateTime") || strings.HasSuffix(key, "Instant") || strings.HasSuffix(key, "Period") {
			if elementAllowed(key, allowed) {
				summary[key] = value
			}
		}
	}
	return summary
}

func copyIfPresent(dst map[string]any, src map[string]any, key string) {
	if value, ok := src[key]; ok {
		dst[key] = value
	}
}

func elementAllowed(name string, allowed map[string]struct{}) bool {
	if len(allowed) == 0 {
		return true
	}
	_, ok := allowed[name]
	return ok
}
