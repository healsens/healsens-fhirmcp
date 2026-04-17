# Architecture

`healsens-fhirmcp` is a single-target, read-only, schema-driven MCP server for FHIR R4 and R5.

- One configured FHIR base URL per process.
- Read-only tools only: read, search, capability statement, structure definition, operation definition, safe read-only operation invocation.
- Discovery and schema context are exposed as MCP resources under the `fhirmcp://` URI space.
- `StructureDefinition` is the primary schema anchor, with `CapabilityStatement` and `OperationDefinition` used for conformance-aware discovery and operation safety.
