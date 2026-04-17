// SPDX-License-Identifier: AGPL-3.0-only

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer builds the stdio MCP server and registers all tools and resources.
func NewServer(appServer *app.Server, logger *slog.Logger) (*mcp.Server, error) {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "healsens-fhirmcp",
		Title:   "Healsens FHIR MCP",
		Version: "0.1.0",
	}, &mcp.ServerOptions{
		Logger:       logger,
		Instructions: "Read-only, schema-driven MCP server for a configured FHIR R4 or R5 endpoint. Use fhir_read for direct resource fetches, fhir_search for typed search and named queries via _query, fhir_capability_statement for live discovery, fhir_structure_definition and fhir_operation_definition for conformance inspection, and fhir_invoke_operation only for advertised read-only operations.",
	})
	registerTools(server, appServer)
	registerResources(server, appServer)
	return server, nil
}

func registerTools(server *mcp.Server, appServer *app.Server) {
	server.AddTool(toolDefinition("fhir_read", "Read one resource from the configured FHIR R4 or R5 server by resource type and logical id. Read-only. Use when you already know the resource type and id.", readSchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.ReadInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.Read(ctx, input)), nil
	})
	server.AddTool(toolDefinition("fhir_search", "Search one FHIR R4 or R5 resource type using standard FHIR search parameters. Read-only. Use when the resource id is not known and you need standard FHIR REST search. When the user is asking about a specific patient, pass `patient_id` so the server can apply the right patient-scoping filter such as `patient=<id>` or `subject=Patient/<id>` instead of doing a broad search across all patients.", searchSchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.SearchInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.Search(ctx, input)), nil
	})
	server.AddTool(toolDefinition("fhir_capability_statement", "Fetch and summarize the target server's FHIR R4 or R5 CapabilityStatement. Use when you need to know supported resources, interactions, search params, formats, or advertised operations.", capabilitySchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.CapabilityStatementInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.CapabilityStatement(ctx, input)), nil
	})
	server.AddTool(toolDefinition("fhir_structure_definition", "Fetch a FHIR R4 or R5 StructureDefinition for a base type or profile. Use when you need field names, cardinality, type information, summary elements, or profile details.", structureDefinitionSchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.StructureDefinitionInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.StructureDefinition(ctx, input)), nil
	})
	server.AddTool(toolDefinition("fhir_operation_definition", "Fetch a FHIR R4 or R5 OperationDefinition for an advertised operation. Use before invoking unfamiliar operations, or when you need parameter, scope, or output details.", operationDefinitionSchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.OperationDefinitionInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.OperationDefinition(ctx, input)), nil
	})
	server.AddTool(toolDefinition("fhir_invoke_operation", "Invoke a read-only FHIR operation on the configured FHIR R4 or R5 server. Use only for operations that are explicitly advertised and do not affect server state.", invokeOperationSchema()), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var input app.InvokeOperationInput
		if err := decodeArgs(req, &input); err != nil {
			return toolEnvelopeError(err), nil
		}
		return encodeEnvelope(appServer.InvokeOperation(ctx, input)), nil
	})
}

func toolDefinition(name, description string, inputSchema map[string]any) *mcp.Tool {
	readOnly := true
	openWorld := true
	destructive := false
	return &mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: inputSchema,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly, OpenWorldHint: &openWorld, DestructiveHint: &destructive},
	}
}

func decodeArgs(req *mcp.CallToolRequest, dst any) error {
	if req.Params == nil || len(req.Params.Arguments) == 0 {
		return fmt.Errorf("tool arguments are required")
	}
	return json.Unmarshal(req.Params.Arguments, dst)
}

func encodeEnvelope(envelope any) *mcp.CallToolResult {
	data, _ := json.MarshalIndent(envelope, "", "  ")
	result := &mcp.CallToolResult{StructuredContent: envelope}
	result.Content = []mcp.Content{&mcp.TextContent{Text: string(data)}}
	return result
}

func toolEnvelopeError(err error) *mcp.CallToolResult {
	result := &mcp.CallToolResult{}
	result.SetError(err)
	return result
}
