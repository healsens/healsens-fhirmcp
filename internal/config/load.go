// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultConfigPath = "config.yaml"

// Load reads configuration from YAML plus environment overrides.
func Load(path string) (Config, error) {
	cfg := defaultConfig()
	if path == "" {
		if envPath := os.Getenv("FHIRMCP_CONFIG"); envPath != "" {
			path = envPath
		} else if _, err := os.Stat(defaultConfigPath); err == nil {
			path = defaultConfigPath
		}
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("unmarshal config: %w", err)
		}
	}
	applyEnvOverrides(&cfg)
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Target: TargetConfig{Alias: "default"},
		Server: ServerConfig{
			Transport:     "stdio",
			ListenAddress: "127.0.0.1:8081",
			SSEPath:       "/sse",
			CORS: CORSConfig{
				AllowedHeaders: []string{"Accept", "Content-Type", "Authorization", "Last-Event-ID", "Mcp-Protocol-Version", "Mcp-Session-Id"},
				MaxAgeSeconds:  600,
			},
		},
		HTTP: HTTPConfig{
			Timeout:          15 * time.Second,
			SearchTimeout:    20 * time.Second,
			OperationTimeout: 30 * time.Second,
			MaxResponseBytes: 8 << 20,
		},
		Conformance: ConformanceConfig{
			CapabilityTTL: 15 * time.Minute,
			DefinitionTTL: 1 * time.Hour,
			StrictR5:      true,
		},
		Search: SearchConfig{
			DefaultCount: 20,
			MaxCount:     100,
		},
		Operations: OperationsConfig{EnableInvoke: true},
		Logging:    LoggingConfig{Level: "info", RedactPHI: true},
	}
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("FHIRMCP_TARGET_BASE_URL"); v != "" {
		cfg.Target.BaseURL = v
	}
	if v := os.Getenv("FHIRMCP_TARGET_ALIAS"); v != "" {
		cfg.Target.Alias = v
	}
	if v := os.Getenv("FHIRMCP_TARGET_BEARER_TOKEN_ENV"); v != "" {
		cfg.Target.BearerTokenEnv = v
	}
	if v := os.Getenv("FHIRMCP_SERVER_TRANSPORT"); v != "" {
		cfg.Server.Transport = strings.ToLower(v)
	}
	if v := os.Getenv("FHIRMCP_SERVER_LISTEN_ADDRESS"); v != "" {
		cfg.Server.ListenAddress = v
	}
	if v := os.Getenv("FHIRMCP_SERVER_SSE_PATH"); v != "" {
		cfg.Server.SSEPath = v
	}
	if v := os.Getenv("FHIRMCP_SERVER_CORS_ENABLED"); v != "" {
		cfg.Server.CORS.Enabled = strings.EqualFold(v, "true") || v == "1"
	}
	if v := os.Getenv("FHIRMCP_LOG_LEVEL"); v != "" {
		cfg.Logging.Level = strings.ToLower(v)
	}
}
