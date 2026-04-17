# Embedded FHIR R5 Core Artifacts

This directory stores vendored FHIR R5 conformance artifacts embedded into the server binary.

- `structuredefinitions.json` contains extracted `StructureDefinition` resources from the official HL7 R5 definitions archive.
- `operationdefinitions.json` contains extracted `OperationDefinition` resources from the same archive.

Refresh them with:

```bash
./scripts/sync_fhir_core_defs.sh
```
