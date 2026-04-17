// SPDX-License-Identifier: AGPL-3.0-only

package r5

// CapabilityStatement is the subset needed by the server.
type CapabilityStatement struct {
	ResourceCommon
	FHIRVersion    string                 `json:"fhirVersion,omitempty"`
	Format         []string               `json:"format,omitempty"`
	Software       *CapabilitySoftware    `json:"software,omitempty"`
	Implementation *CapabilityImplementation `json:"implementation,omitempty"`
	Rest           []CapabilityRest       `json:"rest,omitempty"`
}

type CapabilitySoftware struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type CapabilityImplementation struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
}

type CapabilityRest struct {
	Mode      string                    `json:"mode,omitempty"`
	Resource  []CapabilityRestResource  `json:"resource,omitempty"`
	Operation []CapabilityOperationRef  `json:"operation,omitempty"`
}

type CapabilityRestResource struct {
	Type       string                   `json:"type,omitempty"`
	Interaction []CapabilityInteraction `json:"interaction,omitempty"`
	SearchParam []CapabilitySearchParam `json:"searchParam,omitempty"`
	Operation   []CapabilityOperationRef `json:"operation,omitempty"`
}

type CapabilityInteraction struct {
	Code string `json:"code,omitempty"`
}

type CapabilitySearchParam struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type CapabilityOperationRef struct {
	Name       string `json:"name,omitempty"`
	Definition string `json:"definition,omitempty"`
}
