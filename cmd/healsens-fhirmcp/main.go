// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/healsens/healsens-fhirmcp/internal/app"
	"github.com/healsens/healsens-fhirmcp/internal/config"
	"github.com/healsens/healsens-fhirmcp/internal/logging"
	appmcp "github.com/healsens/healsens-fhirmcp/internal/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "config load failed: %v\n", err)
		os.Exit(1)
	}

	logger := logging.New(cfg.Logging.Level)
	serverApp, err := app.Bootstrap(ctx, cfg, logger)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bootstrap failed: %v\n", err)
		os.Exit(1)
	}

	mcpServer, err := appmcp.NewServer(serverApp, logger)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mcp server init failed: %v\n", err)
		os.Exit(1)
	}

	switch cfg.Server.Transport {
	case "sse":
		handler := appmcp.NewSSEHTTPHandler(mcpServer, cfg.Server.SSEPath, cfg.Server.CORS)
		httpServer := &http.Server{Addr: cfg.Server.ListenAddress, Handler: handler}
		errCh := make(chan error, 1)
		go func() {
			logger.Info("starting MCP SSE server", "listen_address", cfg.Server.ListenAddress, "sse_path", cfg.Server.SSEPath)
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
			close(errCh)
		}()

		select {
		case err := <-errCh:
			if err != nil {
				fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
				os.Exit(1)
			}
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.Timeout)
			defer cancel()
			if err := httpServer.Shutdown(shutdownCtx); err != nil {
				fmt.Fprintf(os.Stderr, "server shutdown failed: %v\n", err)
				os.Exit(1)
			}
		}
	default:
		if err := mcpServer.Run(ctx, &mcp.StdioTransport{}); err != nil {
			fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
			os.Exit(1)
		}
	}
}
