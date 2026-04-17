// SPDX-License-Identifier: AGPL-3.0-only

package schema

import (
	"strings"
	"sync"

	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

// Registry indexes FHIR conformance artifacts for schema-aware validation.
type Registry struct {
	mu sync.RWMutex
	structuresByCanonical map[string]*r5.StructureDefinition
	structuresByType      map[string]*r5.StructureDefinition
	structuresByID        map[string]*r5.StructureDefinition
	structuresByName      map[string][]*r5.StructureDefinition
	operationsByCanonical map[string]*r5.OperationDefinition
	operationsByID        map[string]*r5.OperationDefinition
	operationsByCode      map[string][]*r5.OperationDefinition
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		structuresByCanonical: make(map[string]*r5.StructureDefinition),
		structuresByType:      make(map[string]*r5.StructureDefinition),
		structuresByID:        make(map[string]*r5.StructureDefinition),
		structuresByName:      make(map[string][]*r5.StructureDefinition),
		operationsByCanonical: make(map[string]*r5.OperationDefinition),
		operationsByID:        make(map[string]*r5.OperationDefinition),
		operationsByCode:      make(map[string][]*r5.OperationDefinition),
	}
}

// AddStructureDefinition registers a structure definition.
func (r *Registry) AddStructureDefinition(sd *r5.StructureDefinition) {
	if sd == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if sd.URL != "" {
		r.structuresByCanonical[sd.URL] = sd
	}
	if sd.Type != "" && sd.Kind == "resource" && !sd.Abstract {
		r.structuresByType[sd.Type] = sd
	}
	if sd.ID != "" {
		r.structuresByID[sd.ID] = sd
	}
	if sd.Name != "" {
		name := strings.ToLower(sd.Name)
		r.structuresByName[name] = append(r.structuresByName[name], sd)
	}
	if sd.Title != "" {
		title := strings.ToLower(sd.Title)
		r.structuresByName[title] = append(r.structuresByName[title], sd)
	}
}

// AddOperationDefinition registers an operation definition.
func (r *Registry) AddOperationDefinition(od *r5.OperationDefinition) {
	if od == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if od.URL != "" {
		r.operationsByCanonical[od.URL] = od
	}
	if od.ID != "" {
		r.operationsByID[od.ID] = od
	}
	if od.Code != "" {
		key := strings.ToLower(od.Code)
		r.operationsByCode[key] = append(r.operationsByCode[key], od)
	}
}

// ResourceType returns the base resource definition by type.
func (r *Registry) ResourceType(resourceType string) (*r5.StructureDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sd, ok := r.structuresByType[resourceType]
	return sd, ok
}

// StructureBySelector resolves a structure definition from registry indexes.
func (r *Registry) StructureBySelector(selector Selector) ([]*r5.StructureDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if selector.ResourceType != "" {
		sd, ok := r.structuresByType[selector.ResourceType]
		if !ok {
			return nil, false
		}
		return []*r5.StructureDefinition{sd}, true
	}
	if selector.CanonicalURL != "" {
		sd, ok := r.structuresByCanonical[selector.CanonicalURL]
		if !ok {
			return nil, false
		}
		return []*r5.StructureDefinition{sd}, true
	}
	if selector.ID != "" {
		if sd, ok := r.structuresByID[selector.ID]; ok {
			return []*r5.StructureDefinition{sd}, true
		}
		if defs, ok := r.structuresByName[strings.ToLower(selector.ID)]; ok {
			return defs, true
		}
	}
	return nil, false
}

// OperationBySelector resolves operation definitions from registry indexes.
func (r *Registry) OperationBySelector(selector Selector, code string) ([]*r5.OperationDefinition, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if selector.CanonicalURL != "" {
		od, ok := r.operationsByCanonical[selector.CanonicalURL]
		if !ok {
			return nil, false
		}
		return []*r5.OperationDefinition{od}, true
	}
	if selector.ID != "" {
		if od, ok := r.operationsByID[selector.ID]; ok {
			return []*r5.OperationDefinition{od}, true
		}
	}
	if code != "" {
		defs, ok := r.operationsByCode[strings.ToLower(code)]
		return defs, ok
	}
	return nil, false
}

// ListStructureDefinitions returns a stable snapshot of indexed structure definitions.
func (r *Registry) ListStructureDefinitions() []*r5.StructureDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]*r5.StructureDefinition, 0, len(r.structuresByCanonical))
	for _, sd := range r.structuresByCanonical {
		defs = append(defs, sd)
	}
	return defs
}

// ListOperationDefinitions returns a stable snapshot of indexed operation definitions.
func (r *Registry) ListOperationDefinitions() []*r5.OperationDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]*r5.OperationDefinition, 0, len(r.operationsByCanonical))
	for _, od := range r.operationsByCanonical {
		defs = append(defs, od)
	}
	return defs
}
