// Package app inicia um serviço do FIAP X com o que todos têm em comum:
// log em JSON, healthcheck e encerramento por sinal do sistema.
package app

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

// Main roda o serviço até receber um sinal e encerra o processo com erro se ele falhar.
func Main(service string) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, service, ":"+config.Env("PORT", "8080"), logger); err != nil {
		logger.Error("serviço encerrado com erro", "error", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, service, addr string, logger *slog.Logger) error {
	mux := http.NewServeMux()
	mux.Handle("GET /health", httpserver.Health(service))

	logger.Info("serviço iniciado", "addr", addr)
	if err := httpserver.Run(ctx, addr, mux); err != nil {
		return err
	}
	logger.Info("serviço encerrado")
	return nil
}
