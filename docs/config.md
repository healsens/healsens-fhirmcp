# Configuration

Example:

```yaml
target:
  base_url: https://example.org/fhir
  bearer_token_env: FHIR_BEARER_TOKEN

server:
  transport: stdio
  listen_address: 127.0.0.1:8081
  sse_path: /sse
  cors:
    enabled: false
    allowed_origins: []
    allowed_headers:
      - Accept
      - Content-Type
      - Authorization
      - Last-Event-ID
      - Mcp-Protocol-Version
      - Mcp-Session-Id
    allow_credentials: false
    max_age_seconds: 600

http:
  timeout: 15s
  max_response_bytes: 8388608

conformance:
  capability_ttl: 15m
  definition_ttl: 1h
  strict_r5: true

search:
  default_count: 20
  max_count: 100

operations:
  enable_invoke: true
  allowlist_without_affects_state: []

logging:
  level: info
  redact_phi: true
```

`strict_r5` is a legacy config key name. When true, startup still accepts supported major versions `4.x` and `5.x` and rejects everything else.

`server.transport` supports `stdio` and `sse`. `stdio` is the default. When using `sse`, the binary starts an HTTP server on `server.listen_address` and mounts the MCP SSE handler at `server.sse_path`.

`server.cors` only applies to HTTP-hosted transport modes. When enabled, the server handles browser preflight requests and sets `Access-Control-Allow-*` headers on the SSE endpoint. `allowed_origins` is required when `server.cors.enabled` is true.
For browser MCP clients, `allowed_headers` should usually include `Mcp-Protocol-Version` and `Mcp-Session-Id` in addition to the standard content headers.

`FHIRMCP_TARGET_BASE_URL`, `FHIRMCP_TARGET_ALIAS`, `FHIRMCP_TARGET_BEARER_TOKEN_ENV`, `FHIRMCP_SERVER_TRANSPORT`, `FHIRMCP_SERVER_LISTEN_ADDRESS`, `FHIRMCP_SERVER_SSE_PATH`, and `FHIRMCP_LOG_LEVEL` are supported as environment overrides.
