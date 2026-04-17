// SPDX-License-Identifier: AGPL-3.0-only

package conformance

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/healsens/healsens-fhirmcp/internal/cache"
	"github.com/healsens/healsens-fhirmcp/internal/fhir"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
	"github.com/healsens/healsens-fhirmcp/internal/schema"
)

// OperationResolver resolves operation definitions from target and core sources.
type OperationResolver struct {
	client   *fhir.Client
	registry *schema.Registry
	ttl      time.Duration
	cache    *cache.TTL[*r5.OperationDefinition]
}

// NewOperationResolver constructs an operation definition resolver.
func NewOperationResolver(client *fhir.Client, registry *schema.Registry, ttl time.Duration) *OperationResolver {
	return &OperationResolver{client: client, registry: registry, ttl: ttl, cache: cache.NewTTL[*r5.OperationDefinition]()}
}

// Resolve returns one operation definition and its source kind.
func (r *OperationResolver) Resolve(ctx context.Context, selector schema.Selector, code string, preference string, refresh bool, timeout time.Duration) (*r5.OperationDefinition, []byte, string, []string, error) {
	if preference != "target" {
		if defs, ok := r.registry.OperationBySelector(selector, code); ok && len(defs) == 1 {
			return defs[0], nil, "core", nil, nil
		}
	}
	cacheKey := selector.CanonicalURL + "|" + selector.ID + "|" + strings.ToLower(code)
	if !refresh {
		if item, ok := r.cache.Get(cacheKey); ok {
			return item, nil, "target-cache", nil, nil
		}
	}
	var def *r5.OperationDefinition
	var raw []byte
	if selector.ID != "" {
		var err error
		def, raw, err = r.client.GetOperationDefinitionByID(ctx, selector.ID, timeout)
		if err != nil {
			return nil, raw, "target", nil, err
		}
	} else if selector.CanonicalURL != "" {
		bundle, body, err := r.client.SearchDefinitionByCanonical(ctx, "OperationDefinition", selector.CanonicalURL, timeout)
		if err != nil {
			return nil, body, "target", nil, err
		}
		resolved, err := decodeSingleOperationDefinition(bundle)
		if err != nil {
			return nil, body, "target", nil, err
		}
		def, raw = resolved, body
	} else if code != "" {
		defs, ok := r.registry.OperationBySelector(schema.Selector{}, code)
		if ok && len(defs) == 1 {
			return defs[0], nil, "core", nil, nil
		}
	}
	if def == nil {
		return nil, raw, "target", nil, fmt.Errorf("operation definition not found")
	}
	r.registry.AddOperationDefinition(def)
	r.cache.Set(cacheKey, def, r.ttl)
	return def, raw, "target", nil, nil
}

func decodeSingleOperationDefinition(bundle map[string]any) (*r5.OperationDefinition, error) {
	entries, ok := bundle["entry"].([]any)
	if !ok || len(entries) == 0 {
		return nil, fmt.Errorf("operation definition not found")
	}
	if len(entries) > 1 {
		return nil, fmt.Errorf("ambiguous operation")
	}
	entry, ok := entries[0].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid operation definition bundle entry")
	}
	resource, ok := entry["resource"]
	if !ok {
		return nil, fmt.Errorf("invalid operation definition bundle entry")
	}
	data, err := json.Marshal(resource)
	if err != nil {
		return nil, err
	}
	var def r5.OperationDefinition
	if err := json.Unmarshal(data, &def); err != nil {
		return nil, err
	}
	return &def, nil
}
