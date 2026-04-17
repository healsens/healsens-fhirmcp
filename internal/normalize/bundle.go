// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import "github.com/healsens/healsens-fhirmcp/internal/r5"

// BundleSummary normalizes bundle-level information for search results.
func BundleSummary(bundle *r5.Bundle) map[string]any {
	matchCount := 0
	includeCount := 0
	outcomeCount := 0
	for _, entry := range bundle.Entry {
		mode := ""
		if entry.Search != nil {
			mode = entry.Search.Mode
		}
		switch mode {
		case "include":
			includeCount++
		case "outcome":
			outcomeCount++
		default:
			matchCount++
		}
	}
	summary := map[string]any{
		"bundleType":  bundle.Type,
		"entryCount":  len(bundle.Entry),
		"matchCount":  matchCount,
		"includeCount": includeCount,
		"outcomeCount": outcomeCount,
	}
	if bundle.Total != nil {
		summary["total"] = *bundle.Total
	}
	return summary
}
