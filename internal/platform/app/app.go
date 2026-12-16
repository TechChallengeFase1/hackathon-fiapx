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

// Builder monta o handler HTTP de um serviço e devolve a função que libera seus recursos.
type Builder func(ctx context.Context, logger *slog.Logger) (http.Handler, func(), error)

// Main roda um serviço que só expõe o healthcheck.
func Main(service string) {
	Serve(service, healthOnly(service))
}

// Serve roda o serviço até receber um sinal e encerra o processo com erro se ele falhar.
func Serve(service string, build Builder) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, ":"+config.Env("PORT", "8080"), logger, build); err != nil {
		logger.Error("serviço encerrado com erro", "error", err)
		stop()
		os.Exit(1)
	}
}

func healthOnly(service string) Builder {
	return func(context.Context, *slog.Logger) (http.Handler, func(), error) {
		mux := http.NewServeMux()
		mux.Handle("GET /health", httpserver.Health(service))
		return mux, func() {}, nil
	}
}

func run(ctx context.Context, addr string, logger *slog.Logger, build Builder) error {
	handler, closeResources, err := build(ctx, logger)
	if err != nil {
		return err
	}
	defer closeResources()

	logger.Info("serviço iniciado", "addr", addr)
	if err := httpserver.Run(ctx, addr, handler); err != nil {
		return err
	}
	logger.Info("serviço encerrado")
	return nil
}
