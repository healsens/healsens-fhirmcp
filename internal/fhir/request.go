// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import "net/url"

// SearchRequest is the normalized search request used by the app service.
type SearchRequest struct {
	ResourceType string
	Query        url.Values
	PageToken    string
}
