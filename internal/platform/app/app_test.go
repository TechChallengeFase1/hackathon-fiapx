package app

import (
	"context"
	"log/slog"
	"testing"
)

func TestRun(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := run(ctx, "teste", "127.0.0.1:0", logger); err != nil {
		t.Errorf("run devolveu erro: %v", err)
	}
	if err := run(context.Background(), "teste", "endereco-invalido", logger); err == nil {
		t.Error("esperado erro para endereço inválido")
	}
}
