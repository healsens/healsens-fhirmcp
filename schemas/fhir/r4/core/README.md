# Embedded FHIR R4 Core Artifacts

This directory stores vendored FHIR R4 conformance artifacts embedded into the server binary.

- `structuredefinitions.json` contains extracted `StructureDefinition` resources from the official HL7 R4 definitions archive.
- `operationdefinitions.json` contains extracted `OperationDefinition` resources from the same archive.

Refresh them with:

```bash
./scripts/sync_fhir_core_defs.sh
```