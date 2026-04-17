// SPDX-License-Identifier: AGPL-3.0-only

package validate

import "github.com/healsens/healsens-fhirmcp/internal/schema"

// ResourceType reports whether the type is a known non-abstract R4 or R5 resource.
func ResourceType(registry *schema.Registry, value string) bool {
	if registry == nil {
		return false
	}
	_, ok := registry.ResourceType(value)
	return ok
}
