// SPDX-License-Identifier: AGPL-3.0-only

package conformance

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/healsens/healsens-fhirmcp/internal/cache"
	"github.com/healsens/healsens-fhirmcp/internal/fhir"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
	"github.com/healsens/healsens-fhirmcp/internal/schema"
)

// StructureResolver resolves structure definitions from target and core sources.
type StructureResolver struct {
	client   *fhir.Client
	registry *schema.Registry
	ttl      time.Duration
	cache    *cache.TTL[*r5.StructureDefinition]
	generateSnapshot bool
}

// NewStructureResolver constructs a structure definition resolver.
func NewStructureResolver(client *fhir.Client, registry *schema.Registry, ttl time.Duration, generateSnapshot bool) *StructureResolver {
	return &StructureResolver{client: client, registry: registry, ttl: ttl, cache: cache.NewTTL[*r5.StructureDefinition](), generateSnapshot: generateSnapshot}
}

// Resolve returns one definition and its source kind.
func (r *StructureResolver) Resolve(ctx context.Context, selector schema.Selector, preference string, refresh bool, timeout time.Duration) (*r5.StructureDefinition, []byte, string, []string, error) {
	if preference != "target" {
		if defs, ok := r.registry.StructureBySelector(selector); ok && len(defs) == 1 {
			if selector.ResourceType != "" || preference == "core" {
				return defs[0], nil, "core", nil, nil
			}
		}
	}
	cacheKey := selector.ResourceType + "|" + selector.CanonicalURL + "|" + selector.ID
	if !refresh {
		if item, ok := r.cache.Get(cacheKey); ok {
			return item, nil, "target-cache", nil, nil
		}
	}
	var def *r5.StructureDefinition
	var raw []byte
	var warnings []string
	if selector.ID != "" {
		var err error
		def, raw, err = r.client.GetStructureDefinitionByID(ctx, selector.ID, timeout)
		if err != nil {
			return nil, raw, "target", warnings, err
		}
	} else if selector.CanonicalURL != "" {
		bundle, body, err := r.client.SearchDefinitionByCanonical(ctx, "StructureDefinition", selector.CanonicalURL, timeout)
		if err != nil {
			return nil, body, "target", warnings, err
		}
		resolved, err := decodeSingleStructureDefinition(bundle)
		if err != nil {
			return nil, body, "target", warnings, err
		}
		def, raw = resolved, body
	} else if selector.ResourceType != "" {
		if defs, ok := r.registry.StructureBySelector(selector); ok && len(defs) == 1 {
			return defs[0], nil, "core", nil, nil
		}
	}
	if def == nil {
		return nil, raw, "target", warnings, fmt.Errorf("definition not found")
	}
	if (def.Snapshot == nil || len(def.Snapshot.Element) == 0) && r.generateSnapshot && def.URL != "" {
		if snap, snapshotRaw, err := r.client.Snapshot(ctx, def.URL, timeout); err == nil {
			def = snap
			raw = snapshotRaw
		} else {
			warnings = append(warnings, "snapshot unavailable from target")
		}
	}
	r.registry.AddStructureDefinition(def)
	r.cache.Set(cacheKey, def, r.ttl)
	return def, raw, "target", warnings, nil
}

func decodeSingleStructureDefinition(bundle map[string]any) (*r5.StructureDefinition, error) {
	entries, ok := bundle["entry"].([]any)
	if !ok || len(entries) == 0 {
		return nil, fmt.Errorf("definition not found")
	}
	if len(entries) > 1 {
		return nil, fmt.Errorf("ambiguous definition")
	}
	entry, ok := entries[0].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid definition bundle entry")
	}
	resource, ok := entry["resource"]
	if !ok {
		return nil, fmt.Errorf("invalid definition bundle entry")
	}
	data, err := json.Marshal(resource)
	if err != nil {
		return nil, err
	}
	var def r5.StructureDefinition
	if err := json.Unmarshal(data, &def); err != nil {
		return nil, err
	}
	return &def, nil
}
