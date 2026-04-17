// SPDX-License-Identifier: AGPL-3.0-only

package conformance

import (
	"context"
	"fmt"
	"time"

	"github.com/healsens/healsens-fhirmcp/internal/cache"
	"github.com/healsens/healsens-fhirmcp/internal/fhir"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

// CapabilityCache caches the upstream capability statement.
type CapabilityCache struct {
	client *fhir.Client
	ttl    time.Duration
	cache  *cache.TTL[*r5.CapabilityStatement]
}

// NewCapabilityCache constructs a capability statement cache.
func NewCapabilityCache(client *fhir.Client, ttl time.Duration) *CapabilityCache {
	return &CapabilityCache{client: client, ttl: ttl, cache: cache.NewTTL[*r5.CapabilityStatement]()}
}

// Get returns the capability statement, optionally bypassing cache.
func (c *CapabilityCache) Get(ctx context.Context, mode string, refresh bool, timeout time.Duration) (*r5.CapabilityStatement, []byte, string, error) {
	key := "capability:" + mode
	if !refresh {
		if item, ok := c.cache.Get(key); ok {
			return item, nil, "target-cache", nil
		}
	}
	capability, raw, err := c.client.CapabilityStatement(ctx, mode, timeout)
	if err != nil {
		return nil, raw, "target", fmt.Errorf("fetch capability statement: %w", err)
	}
	c.cache.Set(key, capability, c.ttl)
	return capability, raw, "target", nil
}
