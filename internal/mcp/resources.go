// SPDX-License-Identifier: AGPL-3.0-only

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerResources(server *mcp.Server, appServer *app.Server) {
	server.AddResource(&mcp.Resource{Name: "server-guide", Title: "Server Guide", URI: "fhirmcp://server/guide", MIMEType: "text/markdown", Description: "How to use this read-only FHIR R4/R5 MCP server."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return markdownResource(req.Params.URI, serverGuide()), nil
	})
	server.AddResource(&mcp.Resource{Name: "server-overview", Title: "Server Overview", URI: "fhirmcp://server/overview", MIMEType: "application/json", Description: "Target summary for the configured endpoint."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		overview, err := appServer.Overview(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResource(req.Params.URI, overview)
	})
	server.AddResource(&mcp.Resource{Name: "capability-statement", Title: "Capability Statement", URI: "fhirmcp://server/capability-statement", MIMEType: "application/json", Description: "Raw and summarized CapabilityStatement."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return jsonResource(req.Params.URI, appServer.CapabilityStatement(ctx, app.CapabilityStatementInput{}))
	})
	server.AddResource(&mcp.Resource{Name: "structure-definitions", Title: "Structure Definitions", URI: "fhirmcp://schema/structure-definitions", MIMEType: "application/json", Description: "Index of embedded core and cached target structure definitions."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return jsonResource(req.Params.URI, structureDefinitionIndex(appServer))
	})
	server.AddResource(&mcp.Resource{Name: "operation-definitions", Title: "Operation Definitions", URI: "fhirmcp://schema/operation-definitions", MIMEType: "application/json", Description: "Index of operation definitions and advertised operations."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return jsonResource(req.Params.URI, operationDefinitionIndex(appServer))
	})
	server.AddResource(&mcp.Resource{Name: "search-guide", Title: "Search Guide", URI: "fhirmcp://server/search-guide", MIMEType: "text/markdown", Description: "Compact search conventions for this FHIR facade."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return markdownResource(req.Params.URI, searchGuide()), nil
	})
	server.AddResourceTemplate(&mcp.ResourceTemplate{Name: "structure-definition-template", Title: "Structure Definition", URITemplate: "fhirmcp://schema/structure-definition/{selector}", MIMEType: "application/json", Description: "Read one StructureDefinition by type, canonical URL, or id-derived selector."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		selector, err := selectorFromURI(req.Params.URI, "fhirmcp://schema/structure-definition/")
		if err != nil {
			return nil, mcp.ResourceNotFoundError(req.Params.URI)
		}
		input := app.StructureDefinitionInput{}
		if looksLikeCanonical(selector) {
			input.CanonicalURL = selector
		} else if appServer.HasResourceType(selector) {
			input.ResourceType = selector
		} else {
			input.ID = selector
		}
		return jsonResource(req.Params.URI, appServer.StructureDefinition(ctx, input))
	})
	server.AddResourceTemplate(&mcp.ResourceTemplate{Name: "operation-definition-template", Title: "Operation Definition", URITemplate: "fhirmcp://schema/operation-definition/{selector}", MIMEType: "application/json", Description: "Read one OperationDefinition by canonical URL, id, or code-derived selector."}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		selector, err := selectorFromURI(req.Params.URI, "fhirmcp://schema/operation-definition/")
		if err != nil {
			return nil, mcp.ResourceNotFoundError(req.Params.URI)
		}
		input := app.OperationDefinitionInput{}
		if looksLikeCanonical(selector) {
			input.CanonicalURL = selector
		} else {
			input.ID = selector
		}
		return jsonResource(req.Params.URI, appServer.OperationDefinition(ctx, input))
	})
}

func jsonResource(uri string, payload any) (*mcp.ReadResourceResult, error) {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "application/json", Text: string(data)}}}, nil
}

func markdownResource(uri, text string) *mcp.ReadResourceResult {
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: text}}}
}

func selectorFromURI(rawURI, prefix string) (string, error) {
	if !strings.HasPrefix(rawURI, prefix) {
		return "", fmt.Errorf("unexpected resource uri")
	}
	selector := strings.TrimPrefix(rawURI, prefix)
	decoded, err := url.PathUnescape(selector)
	if err != nil {
		return "", err
	}
	return decoded, nil
}

func looksLikeCanonical(value string) bool {
	return strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")
}

func serverGuide() string {
	return "# Healsens FHIR MCP\n\nThis server fronts one configured FHIR R4 or R5 base URL. It is read-only, schema-driven, and conformance-aware. Use `fhir_read` for direct `ResourceType/id` fetches, `fhir_search` for typed search and named queries via `_query`, `fhir_capability_statement` for live discovery, `fhir_structure_definition` and `fhir_operation_definition` for schema inspection, and `fhir_invoke_operation` only for explicitly advertised read-only operations.\n"
}

func searchGuide() string {
	return "# Search Guide\n\nUse typed search only: `[base]/[type]?params`. `_count`, `_sort`, `_summary`, `_elements`, `_include`, `_revinclude`, and `_total` are exposed as top-level tool fields. Named queries remain search requests and should use `params._query`. Paging is returned as opaque `page_token` values rather than raw next URLs.\n"
}

func structureDefinitionIndex(appServer *app.Server) map[string]any {
	return map[string]any{"target": appServer.TargetInfo(), "definitions": appServer.StructureDefinitionIndex()}
}

func operationDefinitionIndex(appServer *app.Server) map[string]any {
	return map[string]any{"target": appServer.TargetInfo(), "definitions": appServer.OperationDefinitionIndex()}
}
