// SPDX-License-Identifier: AGPL-3.0-only

package r5

import "encoding/json"

// Bundle is the subset needed for searches and operation returns.
type Bundle struct {
	ResourceCommon
	Type  string        `json:"type,omitempty"`
	Total *int          `json:"total,omitempty"`
	Link  []BundleLink  `json:"link,omitempty"`
	Entry []BundleEntry `json:"entry,omitempty"`
}

type BundleLink struct {
	Relation string `json:"relation,omitempty"`
	URL      string `json:"url,omitempty"`
}

type BundleEntry struct {
	FullURL  string                 `json:"fullUrl,omitempty"`
	Resource map[string]any         `json:"resource,omitempty"`
	Search   *BundleEntrySearch     `json:"search,omitempty"`
	Response map[string]json.RawMessage `json:"response,omitempty"`
}

type BundleEntrySearch struct {
	Mode string `json:"mode,omitempty"`
}
