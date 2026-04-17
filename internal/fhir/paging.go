// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type pageTokenPayload struct {
	URL string `json:"url"`
}

// TokenCodec signs and verifies opaque paging tokens.
type TokenCodec struct {
	secret []byte
	base   *url.URL
}

// NewTokenCodec creates a codec bound to one base URL.
func NewTokenCodec(base *url.URL) *TokenCodec {
	secretMaterial := fmt.Sprintf("%s|%s|%s", base.Scheme, base.Host, strings.TrimRight(base.Path, "/"))
	secret := sha256.Sum256([]byte(secretMaterial))
	return &TokenCodec{secret: secret[:], base: base}
}

// Encode returns an opaque token for the supplied next-link URL.
func (c *TokenCodec) Encode(nextURL string) (string, error) {
	payload, err := json.Marshal(pageTokenPayload{URL: nextURL})
	if err != nil {
		return "", err
	}
	sig := c.sign(payload)
	buf := append(sig, payload...)
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Decode verifies and returns the upstream paging URL.
func (c *TokenCodec) Decode(token string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", fmt.Errorf("decode page token: %w", err)
	}
	if len(raw) <= sha256.Size {
		return "", fmt.Errorf("invalid page token")
	}
	sig := raw[:sha256.Size]
	payload := raw[sha256.Size:]
	if !hmac.Equal(sig, c.sign(payload)) {
		return "", fmt.Errorf("page token signature mismatch")
	}
	var decoded pageTokenPayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return "", fmt.Errorf("unmarshal page token: %w", err)
	}
	u, err := url.Parse(decoded.URL)
	if err != nil {
		return "", fmt.Errorf("parse page token url: %w", err)
	}
	if u.Scheme != c.base.Scheme || u.Host != c.base.Host || !strings.HasPrefix(u.Path, strings.TrimRight(c.base.Path, "/")) {
		return "", fmt.Errorf("page token points outside configured base URL")
	}
	return decoded.URL, nil
}

func (c *TokenCodec) sign(payload []byte) []byte {
	mac := hmac.New(sha256.New, c.secret)
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
