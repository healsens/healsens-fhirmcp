// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// URLBuilder safely composes upstream FHIR URLs for one configured base path.
type URLBuilder struct {
	base *url.URL
}

// NewURLBuilder creates a URL builder for one normalized base URL.
func NewURLBuilder(baseURL string) (*URLBuilder, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, err
	}
	return &URLBuilder{base: u}, nil
}

// Base returns the configured base URL.
func (b *URLBuilder) Base() *url.URL {
	copy := *b.base
	return &copy
}

// Read builds a read URL.
func (b *URLBuilder) Read(resourceType, id string, query url.Values) string {
	return b.withPath(path.Join(b.base.Path, resourceType, id), query)
}

// Search builds a typed search URL.
func (b *URLBuilder) Search(resourceType string, query url.Values) string {
	return b.withPath(path.Join(b.base.Path, resourceType), query)
}

// Metadata builds the capability statement endpoint.
func (b *URLBuilder) Metadata(query url.Values) string {
	return b.withPath(path.Join(b.base.Path, "metadata"), query)
}

// ResourceByID builds a canonical resource-by-id URL.
func (b *URLBuilder) ResourceByID(resourceType, id string, query url.Values) string {
	return b.withPath(path.Join(b.base.Path, resourceType, id), query)
}

// OperationEndpoint builds a $operation endpoint.
func (b *URLBuilder) OperationEndpoint(scope, resourceType, id, code string, query url.Values) (string, error) {
	if code == "" {
		return "", fmt.Errorf("operation code is required")
	}
	var operationPath string
	switch scope {
	case "system":
		operationPath = path.Join(b.base.Path, "$"+code)
	case "type":
		operationPath = path.Join(b.base.Path, resourceType, "$"+code)
	case "instance":
		operationPath = path.Join(b.base.Path, resourceType, id, "$"+code)
	default:
		return "", fmt.Errorf("unsupported scope %q", scope)
	}
	return b.withPath(operationPath, query), nil
}

func (b *URLBuilder) withPath(p string, query url.Values) string {
	u := *b.base
	u.Path = p
	u.RawQuery = query.Encode()
	return u.String()
}
