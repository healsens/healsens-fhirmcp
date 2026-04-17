// SPDX-License-Identifier: AGPL-3.0-only

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/logging"
)

func TestBootstrapSupportsR4Targets(t *testing.T) {
	fixture := newFixtureServerWithMetadataFixture(t, "r4-server.json")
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

	if got := appServer.TargetInfo()["fhirVersion"]; got != "4.0.1" {
		t.Fatalf("expected R4 target version, got %#v", got)
	}

	envelope := appServer.StructureDefinition(context.Background(), app.StructureDefinitionInput{ResourceType: "Patient"})
	if !envelope.OK {
		t.Fatalf("expected Patient structure definition to resolve for R4 target: %#v", envelope.Error)
	}
	version, _ := envelope.Result["summary"].(map[string]any)["version"].(string)
	if !strings.HasPrefix(version, "4") {
		t.Fatalf("expected R4 core structure definition, got version %q", version)
	}
}