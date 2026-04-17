// SPDX-License-Identifier: AGPL-3.0-only

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/logging"
	internalmcp "github.com/healsens/healsens-fhirmcp/internal/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPSSESmoke(t *testing.T) {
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

	httpServer := httptest.NewServer(internalmcp.NewSSEHTTPHandler(server, "/sse", config.CORSConfig{}))
	defer httpServer.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.SSEClientTransport{Endpoint: httpServer.URL + "/sse"}, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "fhir_read", Arguments: map[string]any{"resource_type": "Patient", "id": "123"}})
	if err != nil {
		t.Fatalf("call fhir_read: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected successful tool result")
	}
}

func TestMCPSSECORSPreflight(t *testing.T) {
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

	httpServer := httptest.NewServer(internalmcp.NewSSEHTTPHandler(server, "/sse", config.CORSConfig{
		Enabled:        true,
		AllowedOrigins: []string{"http://localhost:8788"},
		AllowedHeaders: []string{"Accept", "Content-Type", "Authorization", "Last-Event-ID", "Mcp-Protocol-Version", "Mcp-Session-Id"},
	}))
	defer httpServer.Close()

	preflight, err := http.NewRequest(http.MethodOptions, httpServer.URL+"/sse", nil)
	if err != nil {
		t.Fatalf("new preflight request: %v", err)
	}
	preflight.Header.Set("Origin", "http://localhost:8788")
	preflight.Header.Set("Access-Control-Request-Method", "GET")
	preflight.Header.Set("Access-Control-Request-Headers", "content-type")
	preflightResp, err := http.DefaultClient.Do(preflight)
	if err != nil {
		t.Fatalf("do preflight request: %v", err)
	}
	defer preflightResp.Body.Close()

	if preflightResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 preflight response, got %d", preflightResp.StatusCode)
	}
	if got := preflightResp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:8788" {
		t.Fatalf("unexpected Access-Control-Allow-Origin header: %q", got)
	}
	if got := preflightResp.Header.Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatalf("expected Access-Control-Allow-Methods header")
	}
	if got := preflightResp.Header.Get("Access-Control-Allow-Headers"); got == "" || !containsHeaderToken(got, "Mcp-Protocol-Version") {
		t.Fatalf("expected Access-Control-Allow-Headers to include Mcp-Protocol-Version, got %q", got)
	}

	streamReq, err := http.NewRequest(http.MethodGet, httpServer.URL+"/sse", nil)
	if err != nil {
		t.Fatalf("new SSE request: %v", err)
	}
	streamReq.Header.Set("Origin", "http://localhost:8788")
	streamReq.Header.Set("Accept", "text/event-stream")
	streamResp, err := http.DefaultClient.Do(streamReq)
	if err != nil {
		t.Fatalf("do SSE request: %v", err)
	}
	defer streamResp.Body.Close()

	if got := streamResp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:8788" {
		t.Fatalf("unexpected SSE Access-Control-Allow-Origin header: %q", got)
	}
}

func containsHeaderToken(value, token string) bool {
	for _, part := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}