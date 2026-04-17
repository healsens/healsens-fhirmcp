// SPDX-License-Identifier: AGPL-3.0-only

package integration

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/logging"
	internalmcp "github.com/healsens/healsens-fhirmcp/internal/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPSmoke(t *testing.T) {
	fixture := newFixtureServer(t)
	defer fixture.Close()

	logger := logging.New("error")
	appServer, err := app.Bootstrap(context.Background(), config.Config{
		Target: config.TargetConfig{BaseURL: fixture.URL, Alias: "default"},
		HTTP: config.HTTPConfig{Timeout: 15_000_000_000, SearchTimeout: 20_000_000_000, OperationTimeout: 30_000_000_000, MaxResponseBytes: 8 << 20, AllowHTTP: true},
		Conformance: config.ConformanceConfig{CapabilityTTL: 15_000_000_000, DefinitionTTL: 60_000_000_000, StrictR5: true},
		Search: config.SearchConfig{DefaultCount: 20, MaxCount: 100},
		Operations: config.OperationsConfig{EnableInvoke: true},
		Logging: config.LoggingConfig{Level: "error", RedactPHI: true},
	}, logger)
	if err != nil {
		t.Fatalf("bootstrap app: %v", err)
	}

	server, err := internalmcp.NewServer(appServer, logger)
	if err != nil {
		t.Fatalf("new mcp server: %v", err)
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	go func() {
		_ = server.Run(context.Background(), serverTransport)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	if _, err := session.ListTools(context.Background(), &mcp.ListToolsParams{}); err != nil {
		t.Fatalf("list tools: %v", err)
	}
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "fhir_read", Arguments: map[string]any{"resource_type": "Patient", "id": "123"}})
	if err != nil {
		t.Fatalf("call fhir_read: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected successful tool result")
	}
}

func TestMCPSmokeReadSummaryTextHTML(t *testing.T) {
	fixture := newFixtureServer(t)
	defer fixture.Close()

	logger := logging.New("error")
	appServer, err := app.Bootstrap(context.Background(), config.Config{
		Target: config.TargetConfig{BaseURL: fixture.URL, Alias: "default"},
		HTTP: config.HTTPConfig{Timeout: 15_000_000_000, SearchTimeout: 20_000_000_000, OperationTimeout: 30_000_000_000, MaxResponseBytes: 8 << 20, AllowHTTP: true},
		Conformance: config.ConformanceConfig{CapabilityTTL: 15_000_000_000, DefinitionTTL: 60_000_000_000, StrictR5: true},
		Search: config.SearchConfig{DefaultCount: 20, MaxCount: 100},
		Operations: config.OperationsConfig{EnableInvoke: true},
		Logging: config.LoggingConfig{Level: "error", RedactPHI: true},
	}, logger)
	if err != nil {
		t.Fatalf("bootstrap app: %v", err)
	}

	result := appServer.Read(context.Background(), app.ReadInput{ResourceType: "Patient", ID: "123", Summary: "text"})
	if !result.OK {
		t.Fatalf("expected successful summary=text read, got error %#v", result.Error)
	}
	summary, _ := result.Result["summary"].(map[string]any)
	if summary["resourceType"] != "Patient" || summary["id"] != "123" {
		t.Fatalf("unexpected summary payload: %#v", summary)
	}
}

func TestMCPListToolsSearchDescriptionMentionsPatientScoping(t *testing.T) {
	fixture := newFixtureServer(t)
	defer fixture.Close()

	logger := logging.New("error")
	appServer, err := app.Bootstrap(context.Background(), config.Config{
		Target: config.TargetConfig{BaseURL: fixture.URL, Alias: "default"},
		HTTP: config.HTTPConfig{Timeout: 15_000_000_000, SearchTimeout: 20_000_000_000, OperationTimeout: 30_000_000_000, MaxResponseBytes: 8 << 20, AllowHTTP: true},
		Conformance: config.ConformanceConfig{CapabilityTTL: 15_000_000_000, DefinitionTTL: 60_000_000_000, StrictR5: true},
		Search: config.SearchConfig{DefaultCount: 20, MaxCount: 100},
		Operations: config.OperationsConfig{EnableInvoke: true},
		Logging: config.LoggingConfig{Level: "error", RedactPHI: true},
	}, logger)
	if err != nil {
		t.Fatalf("bootstrap app: %v", err)
	}

	server, err := internalmcp.NewServer(appServer, logger)
	if err != nil {
		t.Fatalf("new mcp server: %v", err)
	}

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	go func() {
		_ = server.Run(context.Background(), serverTransport)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	tools, err := session.ListTools(context.Background(), &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	for _, tool := range tools.Tools {
		if tool.Name != "fhir_search" {
			continue
		}
		description := strings.ToLower(tool.Description)
		if !strings.Contains(description, "patient") || !strings.Contains(description, "patient_id") {
			t.Fatalf("expected fhir_search description to mention patient scoping and patient_id, got %q", tool.Description)
		}
		return
	}

	t.Fatalf("fhir_search tool not found")
}

func TestSearchPatientIDScopesObservationSearch(t *testing.T) {
	fixture := newFixtureServer(t)
	defer fixture.Close()

	logger := logging.New("error")
	appServer, err := app.Bootstrap(context.Background(), config.Config{
		Target: config.TargetConfig{BaseURL: fixture.URL, Alias: "default"},
		HTTP: config.HTTPConfig{Timeout: 15_000_000_000, SearchTimeout: 20_000_000_000, OperationTimeout: 30_000_000_000, MaxResponseBytes: 8 << 20, AllowHTTP: true},
		Conformance: config.ConformanceConfig{CapabilityTTL: 15_000_000_000, DefinitionTTL: 60_000_000_000, StrictR5: true},
		Search: config.SearchConfig{DefaultCount: 20, MaxCount: 100},
		Operations: config.OperationsConfig{EnableInvoke: true},
		Logging: config.LoggingConfig{Level: "error", RedactPHI: true},
	}, logger)
	if err != nil {
		t.Fatalf("bootstrap app: %v", err)
	}

	result := appServer.Search(context.Background(), app.SearchInput{ResourceType: "Observation", PatientID: "123"})
	if !result.OK {
		t.Fatalf("expected successful scoped search, got error %#v", result.Error)
	}
	request, _ := result.Request["query"].(url.Values)
	if len(request["subject"]) == 0 || request["subject"][0] != "Patient/123" {
		t.Fatalf("expected subject filter Patient/123 in scoped search query, got %#v", result.Request["query"])
	}
}
