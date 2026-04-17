// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"net/url"
	"strings"
)

// Validate checks configuration invariants.
func Validate(cfg Config) error {
	if cfg.Server.Transport == "" {
		return fmt.Errorf("server.transport is required")
	}
	if cfg.Server.Transport != "stdio" && cfg.Server.Transport != "sse" {
		return fmt.Errorf("server.transport must be either stdio or sse")
	}
	if cfg.Server.Transport == "sse" {
		if strings.TrimSpace(cfg.Server.ListenAddress) == "" {
			return fmt.Errorf("server.listen_address is required when server.transport is sse")
		}
		if !strings.HasPrefix(cfg.Server.SSEPath, "/") {
			return fmt.Errorf("server.sse_path must start with /")
		}
		if cfg.Server.CORS.Enabled {
			if len(cfg.Server.CORS.AllowedOrigins) == 0 {
				return fmt.Errorf("server.cors.allowed_origins is required when server.cors.enabled is true")
			}
			if cfg.Server.CORS.AllowCredentials {
				for _, origin := range cfg.Server.CORS.AllowedOrigins {
					if origin == "*" {
						return fmt.Errorf("server.cors.allowed_origins cannot include * when server.cors.allow_credentials is true")
					}
				}
			}
		}
	}
	if strings.TrimSpace(cfg.Target.BaseURL) == "" {
		return fmt.Errorf("target.base_url is required")
	}
	u, err := url.Parse(cfg.Target.BaseURL)
	if err != nil {
		return fmt.Errorf("target.base_url: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("target.base_url must be an absolute URL")
	}
	if u.Scheme != "https" && !cfg.HTTP.AllowHTTP {
		return fmt.Errorf("target.base_url must use https unless http.allow_http is true")
	}
	if cfg.Search.DefaultCount <= 0 {
		return fmt.Errorf("search.default_count must be positive")
	}
	if cfg.Search.MaxCount < cfg.Search.DefaultCount {
		return fmt.Errorf("search.max_count must be >= search.default_count")
	}
	if cfg.HTTP.Timeout <= 0 || cfg.HTTP.SearchTimeout <= 0 || cfg.HTTP.OperationTimeout <= 0 {
		return fmt.Errorf("http timeouts must be positive")
	}
	if cfg.HTTP.MaxResponseBytes <= 0 {
		return fmt.Errorf("http.max_response_bytes must be positive")
	}
	return nil
}
