// Command processing-worker cuida de extração dos frames e geração do ZIP.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/config"
	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/httpserver"
)

const service = "processing-worker"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.Handle("GET /health", httpserver.Health(service))

	addr := ":" + config.Env("PORT", "8080")
	logger.Info("serviço iniciado", "addr", addr)
	if err := httpserver.Run(ctx, addr, mux); err != nil {
		logger.Error("serviço encerrado com erro", "error", err)
		os.Exit(1)
	}
	logger.Info("serviço encerrado")
}
