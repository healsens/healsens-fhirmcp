// SPDX-License-Identifier: AGPL-3.0-only

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/fhir"
	"github.com/healsens/healsens-fhirmcp/internal/fhir/conformance"
	"github.com/healsens/healsens-fhirmcp/internal/normalize"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
	"github.com/healsens/healsens-fhirmcp/internal/schema"
	"github.com/healsens/healsens-fhirmcp/internal/validate"
)

// Server is the application service behind the MCP surface.
type Server struct {
	config             config.Config
	logger             *slog.Logger
	client             *fhir.Client
	registry           *schema.Registry
	capabilities       *conformance.CapabilityCache
	structureResolver  *conformance.StructureResolver
	operationResolver  *conformance.OperationResolver
	pager              *fhir.TokenCodec
	fhirVersion        string
}

// CapabilityStatementInput models the capability statement tool input.
type CapabilityStatementInput struct {
	Mode    string `json:"mode,omitempty"`
	Refresh bool   `json:"refresh,omitempty"`
}

// ReadInput models the read tool input.
type ReadInput struct {
	ResourceType string `json:"resource_type"`
	ID           string `json:"id"`
	Summary      string `json:"summary,omitempty"`
}

// SearchInput models the search tool input.
type SearchInput struct {
	ResourceType string              `json:"resource_type,omitempty"`
	PatientID    string              `json:"patient_id,omitempty"`
	Params       map[string]any      `json:"params,omitempty"`
	Count        *int                `json:"count,omitempty"`
	Sort         []string            `json:"sort,omitempty"`
	Summary      string              `json:"summary,omitempty"`
	Elements     []string            `json:"elements,omitempty"`
	Include      []string            `json:"include,omitempty"`
	RevInclude   []string            `json:"revinclude,omitempty"`
	Total        string              `json:"total,omitempty"`
	PageToken    string              `json:"page_token,omitempty"`
}

// StructureDefinitionInput models the structure definition tool input.
type StructureDefinitionInput struct {
	ResourceType     string `json:"resource_type,omitempty"`
	CanonicalURL     string `json:"canonical_url,omitempty"`
	ID               string `json:"id,omitempty"`
	SourcePreference string `json:"source_preference,omitempty"`
	Refresh          bool   `json:"refresh,omitempty"`
}

// OperationDefinitionInput models the operation definition tool input.
type OperationDefinitionInput struct {
	CanonicalURL     string `json:"canonical_url,omitempty"`
	ID               string `json:"id,omitempty"`
	Code             string `json:"code,omitempty"`
	Scope            string `json:"scope,omitempty"`
	ResourceType     string `json:"resource_type,omitempty"`
	SourcePreference string `json:"source_preference,omitempty"`
	Refresh          bool   `json:"refresh,omitempty"`
}

// InvokeOperationInput models the invoke operation tool input.
type InvokeOperationInput struct {
	Code               string         `json:"code"`
	Scope              string         `json:"scope"`
	ResourceType       string         `json:"resource_type,omitempty"`
	ID                 string         `json:"id,omitempty"`
	Params             map[string]any `json:"params,omitempty"`
	ParametersResource map[string]any `json:"parameters_resource,omitempty"`
}

// TargetInfo returns the stable target metadata for envelopes.
func (s *Server) TargetInfo() map[string]any {
	return map[string]any{"alias": s.config.Target.Alias, "fhirVersion": s.fhirVersion}
}

// Overview returns a discovery summary suitable for MCP resources.
func (s *Server) Overview(ctx context.Context) (map[string]any, error) {
	capability, _, _, err := s.capabilities.Get(ctx, "full", false, s.config.HTTP.Timeout)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"description": "Read-only, schema-driven MCP server for a configured FHIR R4 or R5 endpoint.",
		"target":      s.TargetInfo(),
		"capability":  normalize.CapabilitySummary(capability),
		"operationsEnabled": s.config.Operations.EnableInvoke,
	}, nil
}

// StructureDefinitionIndex returns a compact index of known structure definitions.
func (s *Server) StructureDefinitionIndex() []map[string]any {
	defs := s.registry.ListStructureDefinitions()
	items := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		items = append(items, map[string]any{
			"type": def.Type,
			"url":  def.URL,
			"id":   def.ID,
			"name": def.Name,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return fmt.Sprint(items[i]["type"], items[i]["url"]) < fmt.Sprint(items[j]["type"], items[j]["url"])
	})
	return items
}

// OperationDefinitionIndex returns a compact index of known operation definitions.
func (s *Server) OperationDefinitionIndex() []map[string]any {
	defs := s.registry.ListOperationDefinitions()
	items := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		items = append(items, map[string]any{
			"code": def.Code,
			"url":  def.URL,
			"id":   def.ID,
			"name": def.Name,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return fmt.Sprint(items[i]["code"], items[i]["url"]) < fmt.Sprint(items[j]["code"], items[j]["url"])
	})
	return items
}

// HasResourceType reports whether the embedded registry knows the given resource type.
func (s *Server) HasResourceType(resourceType string) bool {
	_, ok := s.registry.ResourceType(resourceType)
	return ok
}

// CapabilityStatement executes the capability statement use case.
func (s *Server) CapabilityStatement(ctx context.Context, input CapabilityStatementInput) normalize.Envelope {
	mode := input.Mode
	if mode == "" {
		mode = "full"
	}
	capability, raw, sourceKind, err := s.capabilities.Get(ctx, mode, input.Refresh, s.config.HTTP.Timeout)
	if err != nil {
		if upstream, ok := err.(*fhir.UpstreamError); ok {
			toolErr, rawErr := fhir.NormalizeError(upstream.StatusCode, anyToBytes(upstream.Body), upstream.Err)
			envelope := normalize.Failure("fhir_capability_statement", toolErr)
			envelope.RawError = rawErr
			return envelope
		}
		return normalize.Failure("fhir_capability_statement", &normalize.Error{Category: "upstream_invalid_payload", Code: "capability_statement_unavailable", Message: err.Error(), Retryable: false})
	}
	envelope := normalize.Success("fhir_capability_statement")
	envelope.Request = map[string]any{"interaction": "capability-statement", "method": http.MethodGet, "path": "/metadata"}
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": sourceKind}
	envelope.Result = map[string]any{"kind": "capabilitystatement", "summary": normalize.CapabilitySummary(capability)}
	envelope.Raw = rawJSON(raw, capability)
	return envelope
}

// Read executes the typed FHIR read use case.
func (s *Server) Read(ctx context.Context, input ReadInput) normalize.Envelope {
	if !validate.ResourceType(s.registry, input.ResourceType) {
		return normalize.Failure("fhir_read", &normalize.Error{Category: "validation", Code: "invalid_resource_type", Message: "resource_type must be a non-abstract FHIR R4 or R5 resource", Retryable: false})
	}
	if !validate.ID(input.ID) {
		return normalize.Failure("fhir_read", &normalize.Error{Category: "validation", Code: "invalid_id", Message: "id must satisfy the FHIR id primitive", Retryable: false})
	}
	if input.Summary != "" && input.Summary != "text" {
		return normalize.Failure("fhir_read", &normalize.Error{Category: "validation", Code: "invalid_summary", Message: "summary only supports \"text\" in the MVP", Retryable: false})
	}
	resource, raw, err := s.client.Read(ctx, input.ResourceType, input.ID, input.Summary, s.config.HTTP.Timeout)
	if err != nil {
		if upstream, ok := err.(*fhir.UpstreamError); ok {
			toolErr, rawErr := fhir.NormalizeError(upstream.StatusCode, anyToBytes(upstream.Body), upstream.Err)
			envelope := normalize.Failure("fhir_read", toolErr)
			envelope.RawError = rawErr
			return envelope
		}
		return normalize.Failure("fhir_read", &normalize.Error{Category: "upstream_invalid_payload", Code: "read_failed", Message: err.Error(), Retryable: false})
	}
	sd, _ := s.registry.ResourceType(input.ResourceType)
	envelope := normalize.Success("fhir_read")
	envelope.Request = map[string]any{"interaction": "read", "method": http.MethodGet, "path": "/" + input.ResourceType + "/" + input.ID}
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": "target"}
	envelope.Result = map[string]any{"kind": "resource", "summary": normalize.ResourceSummary(resource, schema.AllowedElements(sd))}
	envelope.Raw = rawJSON(raw, resource)
	return envelope
}

// Search executes the typed search use case.
func (s *Server) Search(ctx context.Context, input SearchInput) normalize.Envelope {
	if validate.PageToken(input.PageToken) {
		if input.ResourceType != "" || input.PatientID != "" || len(input.Params) > 0 || input.Count != nil || len(input.Sort) > 0 || input.Summary != "" || len(input.Elements) > 0 || len(input.Include) > 0 || len(input.RevInclude) > 0 || input.Total != "" {
			return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "page_token_combined", Message: "page_token cannot be combined with a fresh search request", Retryable: false})
		}
		pageURL, err := s.pager.Decode(input.PageToken)
		if err != nil {
			return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_page_token", Message: err.Error(), Retryable: false})
		}
		bundle, raw, err := s.client.Search(ctx, fhir.SearchRequest{}, pageURL, s.config.HTTP.SearchTimeout)
		if err != nil {
			if upstream, ok := err.(*fhir.UpstreamError); ok {
				toolErr, rawErr := fhir.NormalizeError(upstream.StatusCode, anyToBytes(upstream.Body), upstream.Err)
				envelope := normalize.Failure("fhir_search", toolErr)
				envelope.RawError = rawErr
				return envelope
			}
			return normalize.Failure("fhir_search", &normalize.Error{Category: "upstream_invalid_payload", Code: "search_failed", Message: err.Error(), Retryable: false})
		}
		return s.bundleEnvelope(input.ResourceType, bundle, raw, url.Values{}, nil)
	}
	if !validate.ResourceType(s.registry, input.ResourceType) {
		return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_resource_type", Message: "resource_type must be a non-abstract FHIR R4 or R5 resource", Retryable: false})
	}
	if input.PatientID != "" && !validate.ID(input.PatientID) {
		return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_patient_id", Message: "patient_id must satisfy the FHIR id primitive", Retryable: false})
	}
	query := url.Values{}
	warnings := make([]string, 0)
	count := s.config.Search.DefaultCount
	if input.Count != nil {
		count = *input.Count
	}
	if count < 0 || count > s.config.Search.MaxCount {
		return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_count", Message: fmt.Sprintf("count must be between 0 and %d", s.config.Search.MaxCount), Retryable: false})
	}
	query.Set("_count", fmt.Sprintf("%d", count))
	if input.Summary != "" {
		query.Set("_summary", input.Summary)
	}
	if input.Total != "" {
		query.Set("_total", input.Total)
	}
	if len(input.Sort) > 0 {
		query.Set("_sort", strings.Join(input.Sort, ","))
	}
	if len(input.Elements) > 0 {
		sd, _ := s.registry.ResourceType(input.ResourceType)
		allowed := schema.AllowedElements(sd)
		for _, element := range input.Elements {
			if len(allowed) > 0 {
				if _, ok := allowed[element]; !ok {
					return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_elements", Message: fmt.Sprintf("%s is not a valid top-level element for %s", element, input.ResourceType), Retryable: false})
				}
			}
		}
		query.Set("_elements", strings.Join(input.Elements, ","))
	}
	for _, include := range input.Include {
		query.Add("_include", include)
	}
	for _, revinclude := range input.RevInclude {
		query.Add("_revinclude", revinclude)
	}
	declaredSearchParams := s.declaredSearchParams(ctx, input.ResourceType)
	if input.PatientID != "" {
		var applied bool
		query, warnings, applied = applyPatientScope(query, warnings, input.ResourceType, input.PatientID, declaredSearchParams, input.Params)
		if !applied {
			return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "patient_scope_unsupported", Message: fmt.Sprintf("patient_id cannot be applied to %s because no patient-like search parameter is declared", input.ResourceType), Retryable: false})
		}
	}
	for key, value := range input.Params {
		if key == "_format" || !validate.SearchParamName(key) {
			return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_param", Message: fmt.Sprintf("invalid search parameter %q", key), Retryable: false})
		}
		if key != "_query" && len(declaredSearchParams) > 0 {
			if _, ok := declaredSearchParams[key]; !ok {
				warnings = append(warnings, fmt.Sprintf("search parameter %q is not declared in CapabilityStatement for %s", key, input.ResourceType))
			}
		}
		switch typed := value.(type) {
		case string:
			query.Add(key, typed)
		case []any:
			for _, item := range typed {
				text, ok := item.(string)
				if !ok {
					return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_param_value", Message: fmt.Sprintf("search parameter %q must contain only strings", key), Retryable: false})
				}
				query.Add(key, text)
			}
		case []string:
			for _, item := range typed {
				query.Add(key, item)
			}
		default:
			return normalize.Failure("fhir_search", &normalize.Error{Category: "validation", Code: "invalid_param_value", Message: fmt.Sprintf("search parameter %q must be a string or array of strings", key), Retryable: false})
		}
	}
	bundle, raw, err := s.client.Search(ctx, fhir.SearchRequest{ResourceType: input.ResourceType, Query: query}, "", s.config.HTTP.SearchTimeout)
	if err != nil {
		if upstream, ok := err.(*fhir.UpstreamError); ok {
			toolErr, rawErr := fhir.NormalizeError(upstream.StatusCode, anyToBytes(upstream.Body), upstream.Err)
			envelope := normalize.Failure("fhir_search", toolErr)
			envelope.RawError = rawErr
			envelope.Warnings = warnings
			return envelope
		}
		return normalize.Failure("fhir_search", &normalize.Error{Category: "upstream_invalid_payload", Code: "search_failed", Message: err.Error(), Retryable: false})
	}
	envelope := s.bundleEnvelope(input.ResourceType, bundle, raw, query, warnings)
	envelope.Request = map[string]any{"interaction": "search", "method": http.MethodGet, "path": "/" + input.ResourceType, "query": query}
	return envelope
}

func applyPatientScope(query url.Values, warnings []string, resourceType, patientID string, declaredSearchParams map[string]struct{}, inputParams map[string]any) (url.Values, []string, bool) {
	if hasPatientScopedParam(inputParams) {
		warnings = append(warnings, "patient_id ignored because explicit patient-scoping search parameters were already provided")
		return query, warnings, true
	}
	key, value, ok := resolvePatientScope(resourceType, patientID, declaredSearchParams)
	if !ok {
		return query, warnings, false
	}
	query.Add(key, value)
	return query, warnings, true
}

func hasPatientScopedParam(params map[string]any) bool {
	for _, key := range []string{"_id", "patient", "subject", "beneficiary", "individual"} {
		if _, ok := params[key]; ok {
			return true
		}
	}
	return false
}

func resolvePatientScope(resourceType, patientID string, declaredSearchParams map[string]struct{}) (string, string, bool) {
	if resourceType == "Patient" {
		return "_id", patientID, true
	}
	for _, key := range []string{"patient", "subject", "beneficiary", "individual"} {
		if _, ok := declaredSearchParams[key]; !ok {
			continue
		}
		if key == "patient" {
			return key, patientID, true
		}
		return key, "Patient/" + patientID, true
	}
	return "", "", false
}

func (s *Server) bundleEnvelope(resourceType string, bundle *r5.Bundle, raw []byte, query url.Values, warnings []string) normalize.Envelope {
	entries := make([]map[string]any, 0, len(bundle.Entry))
	sd, _ := s.registry.ResourceType(resourceType)
	allowed := schema.AllowedElements(sd)
	page := map[string]any{}
	for _, link := range bundle.Link {
		switch link.Relation {
		case "next":
			if token, err := s.pager.Encode(link.URL); err == nil {
				page["next_page_token"] = token
			}
		case "prev":
			if token, err := s.pager.Encode(link.URL); err == nil {
				page["prev_page_token"] = token
			}
		}
	}
	for _, entry := range bundle.Entry {
		mode := "match"
		if entry.Search != nil && entry.Search.Mode != "" {
			mode = entry.Search.Mode
		}
		entries = append(entries, map[string]any{
			"mode":         mode,
			"resourceType": entry.Resource["resourceType"],
			"id":           entry.Resource["id"],
			"summary":      normalize.ResourceSummary(entry.Resource, allowed),
		})
	}
	envelope := normalize.Success("fhir_search")
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": "target"}
	envelope.Warnings = warnings
	envelope.Result = map[string]any{
		"kind":    "bundle",
		"summary": normalize.BundleSummary(bundle),
		"page":    page,
		"entries": entries,
	}
	envelope.Raw = rawJSON(raw, bundle)
	return envelope
}

// StructureDefinition executes the structure definition use case.
func (s *Server) StructureDefinition(ctx context.Context, input StructureDefinitionInput) normalize.Envelope {
	selector, err := structureSelector(input.ResourceType, input.CanonicalURL, input.ID)
	if err != nil {
		return normalize.Failure("fhir_structure_definition", &normalize.Error{Category: "validation", Code: "invalid_selector", Message: err.Error(), Retryable: false})
	}
	preference := input.SourcePreference
	if preference == "" {
		preference = "auto"
	}
	def, raw, sourceKind, warnings, err := s.structureResolver.Resolve(ctx, selector, preference, input.Refresh, s.config.HTTP.Timeout)
	if err != nil {
		message := err.Error()
		code := "not_found"
		if strings.Contains(message, "ambiguous") {
			code = "ambiguous_definition"
		}
		return normalize.Failure("fhir_structure_definition", &normalize.Error{Category: "validation", Code: code, Message: message, Retryable: false})
	}
	envelope := normalize.Success("fhir_structure_definition")
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": sourceKind}
	envelope.Warnings = warnings
	envelope.Result = map[string]any{"kind": "structuredefinition", "summary": normalize.StructureDefinitionSummary(def)}
	envelope.Raw = rawJSON(raw, def)
	return envelope
}

// OperationDefinition executes the operation definition use case.
func (s *Server) OperationDefinition(ctx context.Context, input OperationDefinitionInput) normalize.Envelope {
	selector, err := operationSelector(input.CanonicalURL, input.ID, input.Code, input.Scope, input.ResourceType)
	if err != nil {
		return normalize.Failure("fhir_operation_definition", &normalize.Error{Category: "validation", Code: "invalid_selector", Message: err.Error(), Retryable: false})
	}
	preference := input.SourcePreference
	if preference == "" {
		preference = "auto"
	}
	definitionCanonical := ""
	if input.Code != "" {
		if canonical, ok := s.resolveAdvertisedOperationCanonical(ctx, input.Scope, input.ResourceType, input.Code); ok {
			selector.CanonicalURL = canonical
			definitionCanonical = canonical
		}
	}
	def, raw, sourceKind, warnings, err := s.operationResolver.Resolve(ctx, selector, input.Code, preference, input.Refresh, s.config.HTTP.Timeout)
	if err != nil {
		code := "not_found"
		if strings.Contains(err.Error(), "ambiguous") {
			code = "ambiguous_operation"
		}
		return normalize.Failure("fhir_operation_definition", &normalize.Error{Category: "validation", Code: code, Message: err.Error(), Retryable: false})
	}
	if sourceKind == "core" && definitionCanonical == "" && input.Code != "" {
		warnings = append(warnings, "definition resolved from core fallback; target support is not implied")
	}
	envelope := normalize.Success("fhir_operation_definition")
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": sourceKind}
	envelope.Warnings = warnings
	envelope.Result = map[string]any{"kind": "operationdefinition", "summary": normalize.OperationDefinitionSummary(def)}
	envelope.Raw = rawJSON(raw, def)
	return envelope
}

// InvokeOperation executes the read-only operation use case.
func (s *Server) InvokeOperation(ctx context.Context, input InvokeOperationInput) normalize.Envelope {
	if !s.config.Operations.EnableInvoke {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "not_supported", Code: "operation_invocation_disabled", Message: "operation invocation is disabled by configuration", Retryable: false})
	}
	if !validate.OperationScope(input.Scope, input.ResourceType, input.ID) {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "validation", Code: "invalid_scope", Message: "scope, resource_type, and id are not a valid combination", Retryable: false})
	}
	if input.ResourceType != "" && !validate.ResourceType(s.registry, input.ResourceType) {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "validation", Code: "invalid_resource_type", Message: "resource_type must be a non-abstract FHIR R4 or R5 resource", Retryable: false})
	}
	if input.ID != "" && !validate.ID(input.ID) {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "validation", Code: "invalid_id", Message: "id must satisfy the FHIR id primitive", Retryable: false})
	}
	canonical, advertised := s.resolveAdvertisedOperationCanonical(ctx, input.Scope, input.ResourceType, input.Code)
	if !advertised {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "not_supported", Code: "operation_not_supported", Message: "operation is not advertised in CapabilityStatement for this scope", Retryable: false})
	}
	def, _, sourceKind, warnings, err := s.operationResolver.Resolve(ctx, schema.Selector{CanonicalURL: canonical}, input.Code, "auto", false, s.config.HTTP.Timeout)
	if err != nil {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "not_supported", Code: "definition_unavailable", Message: err.Error(), Retryable: false})
	}
	if def.Kind == "query" {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "validation", Code: "named_query_not_operation", Message: "OperationDefinition.kind=query must be invoked through fhir_search using _query", Retryable: false})
	}
	if !readOnlyOperationAllowed(def, s.config.Operations.AllowlistWithoutAffectsState) {
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "not_supported", Code: "operation_not_read_only", Message: "operation is not confirmed as read-only", Retryable: false})
	}
	query := url.Values{}
	parameters := any(nil)
	if input.ParametersResource != nil {
		if rt, _ := input.ParametersResource["resourceType"].(string); rt != "Parameters" {
			return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "validation", Code: "invalid_parameters_resource", Message: "parameters_resource must be a FHIR Parameters resource", Retryable: false})
		}
		parameters = input.ParametersResource
	}
	if parameters == nil {
		primitiveOnly := true
		for key, value := range input.Params {
			switch typed := value.(type) {
			case string:
				query.Add(key, typed)
			case []any:
				for _, item := range typed {
					text, ok := item.(string)
					if !ok {
						primitiveOnly = false
						break
					}
					query.Add(key, text)
				}
			case []string:
				for _, item := range typed {
					query.Add(key, item)
				}
			default:
				primitiveOnly = false
			}
		}
		if !primitiveOnly {
			parameters = buildParameters(input.Params)
			query = url.Values{}
		}
	}
	payload, raw, err := s.client.InvokeOperation(ctx, input.Scope, input.ResourceType, input.ID, input.Code, query, parameters, s.config.HTTP.OperationTimeout)
	if err != nil {
		if upstream, ok := err.(*fhir.UpstreamError); ok {
			toolErr, rawErr := fhir.NormalizeError(upstream.StatusCode, anyToBytes(upstream.Body), upstream.Err)
			envelope := normalize.Failure("fhir_invoke_operation", toolErr)
			envelope.RawError = rawErr
			return envelope
		}
		return normalize.Failure("fhir_invoke_operation", &normalize.Error{Category: "upstream_invalid_payload", Code: "operation_failed", Message: err.Error(), Retryable: false})
	}
	resultKind := "resource"
	if resourceType, _ := payload["resourceType"].(string); resourceType == "Bundle" {
		resultKind = "bundle"
	} else if resourceType == "Parameters" {
		resultKind = "parameters"
	}
	envelope := normalize.Success("fhir_invoke_operation")
	envelope.Target = s.TargetInfo()
	envelope.Source = map[string]any{"kind": sourceKind}
	envelope.Warnings = warnings
	envelope.Request = map[string]any{"interaction": "operation", "scope": input.Scope, "code": input.Code}
	envelope.Result = map[string]any{"kind": resultKind, "summary": map[string]any{"resourceType": payload["resourceType"], "code": input.Code, "scope": input.Scope}}
	envelope.Raw = rawJSON(raw, payload)
	return envelope
}

func structureSelector(resourceType, canonical, id string) (schema.Selector, error) {
	provided := 0
	if resourceType != "" {
		provided++
	}
	if canonical != "" {
		provided++
	}
	if id != "" {
		provided++
	}
	if provided != 1 {
		return schema.Selector{}, fmt.Errorf("exactly one selector is required")
	}
	if id != "" && !validate.ID(id) {
		return schema.Selector{}, fmt.Errorf("id must satisfy the FHIR id primitive")
	}
	return schema.Selector{ResourceType: resourceType, CanonicalURL: canonical, ID: id}, nil
}

func operationSelector(canonical, id, code, scope, resourceType string) (schema.Selector, error) {
	provided := 0
	if canonical != "" {
		provided++
	}
	if id != "" {
		provided++
	}
	if code != "" {
		provided++
	}
	if provided != 1 {
		return schema.Selector{}, fmt.Errorf("exactly one selector path is required")
	}
	if id != "" && !validate.ID(id) {
		return schema.Selector{}, fmt.Errorf("id must satisfy the FHIR id primitive")
	}
	if code != "" && scope == "" {
		return schema.Selector{}, fmt.Errorf("scope is required when selecting by code")
	}
	if (scope == "type" || scope == "instance") && resourceType == "" {
		return schema.Selector{}, fmt.Errorf("resource_type is required for type and instance scopes")
	}
	return schema.Selector{CanonicalURL: canonical, ID: id}, nil
}

func readOnlyOperationAllowed(def *r5.OperationDefinition, allowlist []string) bool {
	if def.AffectsState != nil {
		return !*def.AffectsState
	}
	for _, allowed := range allowlist {
		if strings.EqualFold(allowed, def.Code) {
			return true
		}
	}
	return false
}

func buildParameters(params map[string]any) map[string]any {
	parameter := make([]map[string]any, 0)
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := params[key]
		switch typed := value.(type) {
		case string:
			parameter = append(parameter, map[string]any{"name": key, "valueString": typed})
		case []string:
			for _, item := range typed {
				parameter = append(parameter, map[string]any{"name": key, "valueString": item})
			}
		case []any:
			for _, item := range typed {
				parameter = append(parameter, map[string]any{"name": key, "valueString": fmt.Sprint(item)})
			}
		default:
			parameter = append(parameter, map[string]any{"name": key, "valueString": fmt.Sprint(value)})
		}
	}
	return map[string]any{"resourceType": "Parameters", "parameter": parameter}
}

func (s *Server) declaredSearchParams(ctx context.Context, resourceType string) map[string]struct{} {
	capability, _, _, err := s.capabilities.Get(ctx, "full", false, s.config.HTTP.Timeout)
	if err != nil {
		return nil
	}
	params := make(map[string]struct{})
	for _, rest := range capability.Rest {
		for _, resource := range rest.Resource {
			if resource.Type != resourceType {
				continue
			}
			for _, searchParam := range resource.SearchParam {
				params[searchParam.Name] = struct{}{}
			}
		}
	}
	return params
}

func (s *Server) resolveAdvertisedOperationCanonical(ctx context.Context, scope, resourceType, code string) (string, bool) {
	capability, _, _, err := s.capabilities.Get(ctx, "full", false, s.config.HTTP.Timeout)
	if err != nil {
		return "", false
	}
	for _, rest := range capability.Rest {
		if scope == "system" {
			for _, operation := range rest.Operation {
				if operation.Name == code || strings.HasSuffix(operation.Definition, "/"+code) {
					return operation.Definition, true
				}
			}
		}
		for _, resource := range rest.Resource {
			if resource.Type != resourceType {
				continue
			}
			for _, operation := range resource.Operation {
				if operation.Name == code || strings.HasSuffix(operation.Definition, "/"+code) {
					return operation.Definition, true
				}
			}
		}
	}
	return "", false
}

func rawJSON(raw []byte, fallback any) any {
	if len(raw) == 0 {
		return fallback
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return fallback
	}
	return decoded
}

func anyToBytes(value any) []byte {
	switch typed := value.(type) {
	case nil:
		return nil
	case []byte:
		return typed
	default:
		encoded, _ := json.Marshal(typed)
		return encoded
	}
}
