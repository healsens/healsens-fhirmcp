// SPDX-License-Identifier: AGPL-3.0-only

package r5

// ResourceMeta carries common metadata fields.
type ResourceMeta struct {
	LastUpdated string `json:"lastUpdated,omitempty"`
	Profile     []string `json:"profile,omitempty"`
}

// ResourceCommon contains fields shared by many FHIR resources.
type ResourceCommon struct {
	ResourceType string       `json:"resourceType,omitempty"`
	ID           string       `json:"id,omitempty"`
	Meta         ResourceMeta `json:"meta,omitempty"`
}
