# Tools

Registered MCP tools:

- `fhir_read`
- `fhir_search`
- `fhir_capability_statement`
- `fhir_structure_definition`
- `fhir_operation_definition`
- `fhir_invoke_operation`

All tools return a normalized envelope with raw FHIR payload preserved in `raw` unless the upstream payload exceeds the configured size limit.
