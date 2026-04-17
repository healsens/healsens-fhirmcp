// SPDX-License-Identifier: AGPL-3.0-only

package config

import "time"

// Config holds the MCP server runtime configuration.
type Config struct {
	Target      TargetConfig      `yaml:"target"`
	Server      ServerConfig      `yaml:"server,omitempty"`
	HTTP        HTTPConfig        `yaml:"http"`
	Conformance ConformanceConfig `yaml:"conformance"`
	Search      SearchConfig      `yaml:"search"`
	Operations  OperationsConfig  `yaml:"operations"`
	Logging     LoggingConfig     `yaml:"logging"`
	AuthHeaders map[string]string `yaml:"auth_headers,omitempty"`
	Development DevelopmentConfig `yaml:"development,omitempty"`
}

// TargetConfig describes the single upstream FHIR endpoint.
type TargetConfig struct {
	BaseURL        string `yaml:"base_url"`
	BearerTokenEnv string `yaml:"bearer_token_env"`
	Alias          string `yaml:"alias,omitempty"`
}

// ServerConfig controls how the MCP server is exposed to clients.
type ServerConfig struct {
	Transport     string     `yaml:"transport,omitempty"`
	ListenAddress string     `yaml:"listen_address,omitempty"`
	SSEPath       string     `yaml:"sse_path,omitempty"`
	CORS          CORSConfig `yaml:"cors,omitempty"`
}

// CORSConfig controls cross-origin access for HTTP-hosted MCP endpoints.
type CORSConfig struct {
	Enabled          bool     `yaml:"enabled,omitempty"`
	AllowedOrigins   []string `yaml:"allowed_origins,omitempty"`
	AllowedHeaders   []string `yaml:"allowed_headers,omitempty"`
	AllowCredentials bool     `yaml:"allow_credentials,omitempty"`
	MaxAgeSeconds    int      `yaml:"max_age_seconds,omitempty"`
}

// HTTPConfig defines upstream HTTP limits.
type HTTPConfig struct {
	Timeout          time.Duration `yaml:"timeout"`
	SearchTimeout    time.Duration `yaml:"search_timeout,omitempty"`
	OperationTimeout time.Duration `yaml:"operation_timeout,omitempty"`
	MaxResponseBytes int64         `yaml:"max_response_bytes"`
	AllowHTTP        bool          `yaml:"allow_http,omitempty"`
}

// ConformanceConfig controls capability and definition handling.
type ConformanceConfig struct {
	CapabilityTTL    time.Duration `yaml:"capability_ttl"`
	DefinitionTTL    time.Duration `yaml:"definition_ttl"`
	StrictR5         bool          `yaml:"strict_r5"`
	GenerateSnapshot bool          `yaml:"generate_snapshot,omitempty"`
}

// SearchConfig defines paging defaults.
type SearchConfig struct {
	DefaultCount int `yaml:"default_count"`
	MaxCount     int `yaml:"max_count"`
}

// OperationsConfig controls optional operation invocation.
type OperationsConfig struct {
	EnableInvoke                 bool     `yaml:"enable_invoke"`
	AllowlistWithoutAffectsState []string `yaml:"allowlist_without_affects_state"`
}

// LoggingConfig configures PHI-safe logging.
type LoggingConfig struct {
	Level     string `yaml:"level"`
	RedactPHI bool   `yaml:"redact_phi"`
}

// DevelopmentConfig exposes local-only switches.
type DevelopmentConfig struct {
	DebugDiagnostics bool `yaml:"debug_diagnostics,omitempty"`
}
