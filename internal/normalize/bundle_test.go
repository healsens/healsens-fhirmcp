// SPDX-License-Identifier: AGPL-3.0-only

package normalize

import (
	"testing"

	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

func TestBundleSummary(t *testing.T) {
	total := 3
	bundle := &r5.Bundle{
		Type: "searchset",
		Total: &total,
		Entry: []r5.BundleEntry{
			{Search: &r5.BundleEntrySearch{Mode: "match"}},
			{Search: &r5.BundleEntrySearch{Mode: "include"}},
			{Search: &r5.BundleEntrySearch{Mode: "outcome"}},
		},
	}
	summary := BundleSummary(bundle)
	if summary["matchCount"] != 1 || summary["includeCount"] != 1 || summary["outcomeCount"] != 1 {
		t.Fatalf("unexpected summary counts: %#v", summary)
	}
}
