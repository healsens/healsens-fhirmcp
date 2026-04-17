# Security

- Only one configured upstream base URL is allowed per process.
- No arbitrary URL fetch tool is exposed.
- Page tokens are HMAC-signed and base-URL bound before the server follows them.
- Upstream authorization is configured out-of-band through static headers or a bearer token environment variable.
- Logs go to stderr and intentionally avoid raw FHIR bodies, Authorization headers, search values, and resource ids by default.
