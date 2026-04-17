// SPDX-License-Identifier: AGPL-3.0-only

package schema

// Selector identifies a conformance artifact.
type Selector struct {
	ResourceType string
	CanonicalURL string
	ID           string
}

// IsZero reports whether the selector is empty.
func (s Selector) IsZero() bool {
	return s.ResourceType == "" && s.CanonicalURL == "" && s.ID == ""
}
