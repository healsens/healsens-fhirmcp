// SPDX-License-Identifier: AGPL-3.0-only

package validate

import "testing"

func TestID(t *testing.T) {
	if !ID("Patient-123") {
		t.Fatalf("expected valid id")
	}
	if ID("invalid/id") {
		t.Fatalf("expected invalid id")
	}
}
