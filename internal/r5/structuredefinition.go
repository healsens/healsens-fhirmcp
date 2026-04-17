// SPDX-License-Identifier: AGPL-3.0-only

package r5

// StructureDefinition is the subset required for schema-aware behavior.
type StructureDefinition struct {
	ResourceCommon
	URL            string            `json:"url,omitempty"`
	Version        string            `json:"version,omitempty"`
	Name           string            `json:"name,omitempty"`
	Title          string            `json:"title,omitempty"`
	Status         string            `json:"status,omitempty"`
	Kind           string            `json:"kind,omitempty"`
	Abstract       bool              `json:"abstract,omitempty"`
	Type           string            `json:"type,omitempty"`
	BaseDefinition string            `json:"baseDefinition,omitempty"`
	Derivation     string            `json:"derivation,omitempty"`
	Snapshot       *StructureSnapshot `json:"snapshot,omitempty"`
	Differential   *StructureSnapshot `json:"differential,omitempty"`
}

type StructureSnapshot struct {
	Element []ElementDefinition `json:"element,omitempty"`
}

type ElementDefinition struct {
	Path      string        `json:"path,omitempty"`
	Min       *int          `json:"min,omitempty"`
	Max       string        `json:"max,omitempty"`
	Type      []ElementType `json:"type,omitempty"`
	IsSummary bool          `json:"isSummary,omitempty"`
}

type ElementType struct {
	Code          string   `json:"code,omitempty"`
	TargetProfile []string `json:"targetProfile,omitempty"`
	Profile       []string `json:"profile,omitempty"`
}
