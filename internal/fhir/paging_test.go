// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import (
	"net/url"
	"testing"
)

func TestTokenCodec(t *testing.T) {
	base, _ := url.Parse("https://example.org/fhir")
	codec := NewTokenCodec(base)
	token, err := codec.Encode("https://example.org/fhir/Observation?page=2")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := codec.Decode(token)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded != "https://example.org/fhir/Observation?page=2" {
		t.Fatalf("unexpected decoded token: %s", decoded)
	}
}
