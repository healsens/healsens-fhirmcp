// SPDX-License-Identifier: AGPL-3.0-only

package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/fhir"
	"github.com/healsens/healsens-fhirmcp/internal/fhir/conformance"
	"github.com/healsens/healsens-fhirmcp/internal/schema"
)

// Bootstrap constructs the runtime application graph and performs the R5 preflight.
func Bootstrap(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Server, error) {
	client, err := fhir.NewClient(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("create fhir client: %w", err)
	}
	capabilities := conformance.NewCapabilityCache(client, cfg.Conformance.CapabilityTTL)
	capability, _, _, err := capabilities.Get(ctx, "full", true, cfg.HTTP.Timeout)
	if err != nil {
		return nil, fmt.Errorf("startup capability statement preflight: %w", err)
	}
	if cfg.Conformance.StrictR5 && !supportedFHIRVersion(capability.FHIRVersion) {
		return nil, fmt.Errorf("unsupported_fhir_version: expected 4.x or 5.x, got %q", capability.FHIRVersion)
	}
	registry := schema.NewRegistry()
	if err := schema.LoadCore(registry, capability.FHIRVersion); err != nil {
		return nil, fmt.Errorf("load core registry: %w", err)
	}
	server := &Server{
		config:            cfg,
		logger:            logger,
		client:            client,
		registry:          registry,
		capabilities:      capabilities,
		structureResolver: conformance.NewStructureResolver(client, registry, cfg.Conformance.DefinitionTTL, cfg.Conformance.GenerateSnapshot),
		operationResolver: conformance.NewOperationResolver(client, registry, cfg.Conformance.DefinitionTTL),
		pager:             fhir.NewTokenCodec(client.BaseURL()),
		fhirVersion:       capability.FHIRVersion,
	}
	return server, nil
}

func supportedFHIRVersion(version string) bool {
	return strings.HasPrefix(version, "4") || strings.HasPrefix(version, "5")
}
