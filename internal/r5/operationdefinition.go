// SPDX-License-Identifier: AGPL-3.0-only

package r5

// OperationDefinition captures the operation contract subset used by the MCP server.
type OperationDefinition struct {
	ResourceCommon
	URL          string              `json:"url,omitempty"`
	Version      string              `json:"version,omitempty"`
	Name         string              `json:"name,omitempty"`
	Title        string              `json:"title,omitempty"`
	Status       string              `json:"status,omitempty"`
	Code         string              `json:"code,omitempty"`
	Kind         string              `json:"kind,omitempty"`
	AffectsState *bool               `json:"affectsState,omitempty"`
	System       bool                `json:"system,omitempty"`
	Type         bool                `json:"type,omitempty"`
	Instance     bool                `json:"instance,omitempty"`
	Resource     []string            `json:"resource,omitempty"`
	InputProfile string              `json:"inputProfile,omitempty"`
	OutputProfile string             `json:"outputProfile,omitempty"`
	Parameter    []OperationParameter `json:"parameter,omitempty"`
}

type OperationParameter struct {
	Name          string   `json:"name,omitempty"`
	Use           string   `json:"use,omitempty"`
	Min           *int     `json:"min,omitempty"`
	Max           string   `json:"max,omitempty"`
	Type          string   `json:"type,omitempty"`
	SearchType    string   `json:"searchType,omitempty"`
	TargetProfile []string `json:"targetProfile,omitempty"`
}
