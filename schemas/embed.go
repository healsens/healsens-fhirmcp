// SPDX-License-Identifier: AGPL-3.0-only

package schemas

import "embed"

// FS exposes the vendored FHIR R4 and R5 core conformance artifacts.
//
//go:embed fhir/r4/core/*.json fhir/r4/core/README.md fhir/r5/core/*.json fhir/r5/core/README.md
var FS embed.FS
