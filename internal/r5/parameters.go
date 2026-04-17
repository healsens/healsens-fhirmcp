// SPDX-License-Identifier: AGPL-3.0-only

package r5

import "encoding/json"

// Parameters is used for operation requests and responses.
type Parameters struct {
	ResourceCommon
	Parameter []Parameter `json:"parameter,omitempty"`
}

type Parameter struct {
	Name      string          `json:"name,omitempty"`
	Value     json.RawMessage `json:"value,omitempty"`
	Resource  map[string]any  `json:"resource,omitempty"`
	Part      []Parameter     `json:"part,omitempty"`
}
