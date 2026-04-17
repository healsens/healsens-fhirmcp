// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import "github.com/healsens/healsens-fhirmcp/internal/schema"

// ResourceSummary normalizes a single FHIR resource payload.
func ResourceSummary(resource map[string]any, allowed map[string]struct{}) map[string]any {
	return schema.ExtractResourceSummary(resource, allowed)
}
