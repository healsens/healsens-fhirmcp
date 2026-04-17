// SPDX-License-Identifier: AGPL-3.0-only

package mcp

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/healsens/healsens-fhirmcp/internal/config"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewSSEHTTPHandler(server *sdkmcp.Server, ssePath string, cors config.CORSConfig) http.Handler {
	path := strings.TrimSpace(ssePath)
	if path == "" {
		path = "/sse"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	mux := http.NewServeMux()
	mux.Handle(path, withCORS(sdkmcp.NewSSEHandler(func(*http.Request) *sdkmcp.Server { return server }, nil), cors))
	return mux
}

func withCORS(next http.Handler, cors config.CORSConfig) http.Handler {
	if !cors.Enabled {
		return next
	}
	allowedHeaders := cors.AllowedHeaders
	if len(allowedHeaders) == 0 {
		allowedHeaders = []string{"Accept", "Content-Type", "Authorization", "Last-Event-ID", "Mcp-Protocol-Version", "Mcp-Session-Id"}
	}
	allowMethods := []string{http.MethodGet, http.MethodPost, http.MethodOptions}
	allowedHeadersValue := strings.Join(allowedHeaders, ", ")
	allowedMethodsValue := strings.Join(allowMethods, ", ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if allowedOrigin, ok := matchOrigin(origin, cors.AllowedOrigins); ok {
				setCORSHeaders(w.Header(), allowedOrigin, allowedMethodsValue, allowedHeadersValue, cors)
			}
		}

		if r.Method == http.MethodOptions {
			if origin == "" || r.Header.Get("Access-Control-Request-Method") == "" {
				http.Error(w, "invalid CORS preflight request", http.StatusBadRequest)
				return
			}
			if _, ok := matchOrigin(origin, cors.AllowedOrigins); !ok {
				http.Error(w, fmt.Sprintf("origin %q is not allowed", origin), http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func matchOrigin(origin string, allowedOrigins []string) (string, bool) {
	if len(allowedOrigins) == 0 {
		return "", false
	}
	if slices.Contains(allowedOrigins, "*") {
		return "*", true
	}
	if slices.Contains(allowedOrigins, origin) {
		return origin, true
	}
	return "", false
}

func setCORSHeaders(header http.Header, allowedOrigin, allowedMethods, allowedHeaders string, cors config.CORSConfig) {
	header.Set("Access-Control-Allow-Origin", allowedOrigin)
	header.Set("Access-Control-Allow-Methods", allowedMethods)
	header.Set("Access-Control-Allow-Headers", allowedHeaders)
	header.Set("Vary", "Origin")
	if cors.AllowCredentials {
		header.Set("Access-Control-Allow-Credentials", "true")
	}
	if cors.MaxAgeSeconds > 0 {
		header.Set("Access-Control-Max-Age", strconv.Itoa(cors.MaxAgeSeconds))
	}
}