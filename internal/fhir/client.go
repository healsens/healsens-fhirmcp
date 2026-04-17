// SPDX-License-Identifier: AGPL-3.0-only

package fhir

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/r5"
)

// Client is a narrow FHIR R5 HTTP client for read-only MCP use cases.
type Client struct {
	builder          *URLBuilder
	httpClient       *http.Client
	logger           *slog.Logger
	bearerTokenEnv   string
	staticHeaders    map[string]string
	maxResponseBytes int64
}

// NewClient constructs the upstream FHIR client.
func NewClient(cfg config.Config, logger *slog.Logger) (*Client, error) {
	builder, err := NewURLBuilder(cfg.Target.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("new url builder: %w", err)
	}
	return &Client{
		builder:          builder,
		httpClient:       &http.Client{Timeout: cfg.HTTP.Timeout},
		logger:           logger,
		bearerTokenEnv:   cfg.Target.BearerTokenEnv,
		staticHeaders:    cfg.AuthHeaders,
		maxResponseBytes: cfg.HTTP.MaxResponseBytes,
	}, nil
}

// BaseURL returns the configured upstream base URL.
func (c *Client) BaseURL() *url.URL {
	return c.builder.Base()
}

// CapabilityStatement fetches /metadata.
func (c *Client) CapabilityStatement(ctx context.Context, mode string, timeout time.Duration) (*r5.CapabilityStatement, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	query := url.Values{}
	if mode != "" && mode != "full" {
		query.Set("mode", mode)
	}
	body, _, err := c.getJSON(requestCtx, c.builder.Metadata(query))
	if err != nil {
		return nil, nil, err
	}
	var result r5.CapabilityStatement
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, body, err
	}
	return &result, body, nil
}

// Read fetches one resource by type/id.
func (c *Client) Read(ctx context.Context, resourceType, id, summary string, timeout time.Duration) (map[string]any, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	query := url.Values{}
	if summary == "text" {
		query.Set("_summary", summary)
	}
	body, _, err := c.getJSON(requestCtx, c.builder.Read(resourceType, id, query))
	if err != nil {
		return nil, nil, err
	}
	var resource map[string]any
	if err := json.Unmarshal(body, &resource); err != nil {
		if summary == "text" && looksLikeNarrativeHTML(body) {
			return narrativeOnlyResource(resourceType, id, string(body)), body, nil
		}
		return nil, body, err
	}
	return resource, body, nil
}

// Search runs a typed search or follows a validated page token URL.
func (c *Client) Search(ctx context.Context, req SearchRequest, pageURL string, timeout time.Duration) (*r5.Bundle, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	searchURL := pageURL
	if searchURL == "" {
		searchURL = c.builder.Search(req.ResourceType, req.Query)
	}
	body, _, err := c.getJSON(requestCtx, searchURL)
	if err != nil {
		return nil, nil, err
	}
	var bundle r5.Bundle
	if err := json.Unmarshal(body, &bundle); err != nil {
		return nil, body, err
	}
	return &bundle, body, nil
}

// GetStructureDefinitionByID fetches one StructureDefinition by id.
func (c *Client) GetStructureDefinitionByID(ctx context.Context, id string, timeout time.Duration) (*r5.StructureDefinition, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	body, _, err := c.getJSON(requestCtx, c.builder.ResourceByID("StructureDefinition", id, nil))
	if err != nil {
		return nil, nil, err
	}
	var def r5.StructureDefinition
	if err := json.Unmarshal(body, &def); err != nil {
		return nil, body, err
	}
	return &def, body, nil
}

// GetOperationDefinitionByID fetches one OperationDefinition by id.
func (c *Client) GetOperationDefinitionByID(ctx context.Context, id string, timeout time.Duration) (*r5.OperationDefinition, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	body, _, err := c.getJSON(requestCtx, c.builder.ResourceByID("OperationDefinition", id, nil))
	if err != nil {
		return nil, nil, err
	}
	var def r5.OperationDefinition
	if err := json.Unmarshal(body, &def); err != nil {
		return nil, body, err
	}
	return &def, body, nil
}

// SearchDefinitionByCanonical fetches one conformance resource by canonical URL.
func (c *Client) SearchDefinitionByCanonical(ctx context.Context, resourceType, canonical string, timeout time.Duration) (map[string]any, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	query := url.Values{}
	query.Set("url", canonical)
	body, _, err := c.getJSON(requestCtx, c.builder.Search(resourceType, query))
	if err != nil {
		return nil, nil, err
	}
	var bundle map[string]any
	if err := json.Unmarshal(body, &bundle); err != nil {
		return nil, body, err
	}
	return bundle, body, nil
}

// Snapshot attempts to invoke StructureDefinition/$snapshot.
func (c *Client) Snapshot(ctx context.Context, canonical string, timeout time.Duration) (*r5.StructureDefinition, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	query := url.Values{}
	query.Set("url", canonical)
	endpoint, err := c.builder.OperationEndpoint("type", "StructureDefinition", "", "snapshot", query)
	if err != nil {
		return nil, nil, err
	}
	body, _, err := c.getJSON(requestCtx, endpoint)
	if err != nil {
		return nil, nil, err
	}
	var def r5.StructureDefinition
	if err := json.Unmarshal(body, &def); err != nil {
		return nil, body, err
	}
	return &def, body, nil
}

// InvokeOperation executes a read-only FHIR operation.
func (c *Client) InvokeOperation(ctx context.Context, scope, resourceType, id, code string, query url.Values, parameters any, timeout time.Duration) (map[string]any, []byte, error) {
	requestCtx, cancel := withTimeout(ctx, timeout)
	defer cancel()
	method := http.MethodGet
	var bodyReader io.Reader
	if parameters != nil {
		method = http.MethodPost
		data, err := json.Marshal(parameters)
		if err != nil {
			return nil, nil, err
		}
		bodyReader = bytes.NewReader(data)
	}
	endpoint, err := c.builder.OperationEndpoint(scope, resourceType, id, code, query)
	if err != nil {
		return nil, nil, err
	}
	body, _, err := c.doJSON(requestCtx, method, endpoint, bodyReader)
	if err != nil {
		return nil, nil, err
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, body, err
	}
	return payload, body, nil
}

func (c *Client) getJSON(ctx context.Context, rawURL string) ([]byte, int, error) {
	return c.doJSON(ctx, http.MethodGet, rawURL, nil)
}

func (c *Client) doJSON(ctx context.Context, method, rawURL string, body io.Reader) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, 0, err
	}
	request.Header.Set("Accept", "application/fhir+json, application/json")
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/fhir+json")
	}
	for key, value := range c.staticHeaders {
		request.Header.Set(key, value)
	}
	if c.bearerTokenEnv != "" {
		if token := strings.TrimSpace(os.Getenv(c.bearerTokenEnv)); token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
	}
	start := time.Now()
	response, err := c.httpClient.Do(request)
	if err != nil {
		c.logger.Error("upstream request failed", "method", method, "url", request.URL.Redacted(), "duration_ms", time.Since(start).Milliseconds(), "error", err)
		return nil, 0, &UpstreamError{Err: err}
	}
	defer response.Body.Close()
	limited := io.LimitReader(response.Body, c.maxResponseBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, response.StatusCode, &UpstreamError{StatusCode: response.StatusCode, Err: err}
	}
	if int64(len(raw)) > c.maxResponseBytes {
		return nil, response.StatusCode, &UpstreamError{StatusCode: response.StatusCode, Err: fmt.Errorf("payload exceeds max_response_bytes")}
	}
	c.logger.Info("upstream request complete", "method", method, "path", request.URL.Path, "status", response.StatusCode, "duration_ms", time.Since(start).Milliseconds())
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, response.StatusCode, &UpstreamError{StatusCode: response.StatusCode, Body: raw}
	}
	return raw, response.StatusCode, nil
}

func withTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, timeout)
}

func looksLikeNarrativeHTML(body []byte) bool {
	trimmed := strings.TrimSpace(string(body))
	return strings.HasPrefix(trimmed, "<")
}

func narrativeOnlyResource(resourceType, id, div string) map[string]any {
	return map[string]any{
		"resourceType": resourceType,
		"id":           id,
		"text": map[string]any{
			"status": "generated",
			"div":    div,
		},
	}
}
