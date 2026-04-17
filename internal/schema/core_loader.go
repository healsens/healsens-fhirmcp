// SPDX-License-Identifier: AGPL-3.0-only

package schema

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/r5"
	rootschemas "github.com/healsens/healsens-fhirmcp/schemas"
)

// LoadCore loads embedded FHIR core structure and operation definitions for the detected major version.
func LoadCore(registry *Registry, fhirVersion string) error {
	releaseDir, err := coreReleaseDir(fhirVersion)
	if err != nil {
		return err
	}
	if err := loadStructures(registry, releaseDir); err != nil {
		return err
	}
	if err := loadOperations(registry, releaseDir); err != nil {
		return err
	}
	return nil
}

func loadStructures(registry *Registry, releaseDir string) error {
	data, err := rootschemas.FS.ReadFile("fhir/" + releaseDir + "/core/structuredefinitions.json")
	if err != nil {
		return fmt.Errorf("read embedded structure definitions: %w", err)
	}
	var defs []*r5.StructureDefinition
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("unmarshal embedded structure definitions: %w", err)
	}
	for _, def := range defs {
		registry.AddStructureDefinition(def)
	}
	return nil
}

func loadOperations(registry *Registry, releaseDir string) error {
	data, err := rootschemas.FS.ReadFile("fhir/" + releaseDir + "/core/operationdefinitions.json")
	if err != nil {
		return fmt.Errorf("read embedded operation definitions: %w", err)
	}
	var defs []*r5.OperationDefinition
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("unmarshal embedded operation definitions: %w", err)
	}
	for _, def := range defs {
		registry.AddOperationDefinition(def)
	}
	return nil
}

func coreReleaseDir(fhirVersion string) (string, error) {
	switch {
	case strings.HasPrefix(fhirVersion, "4"):
		return "r4", nil
	case strings.HasPrefix(fhirVersion, "5"):
		return "r5", nil
	default:
		return "", fmt.Errorf("unsupported_fhir_version: expected 4.x or 5.x, got %q", fhirVersion)
	}
}
