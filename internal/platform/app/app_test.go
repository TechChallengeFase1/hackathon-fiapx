package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"
)

func TestRun(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	if err := run(cancelled, "127.0.0.1:0", logger, healthOnly("teste")); err != nil {
		t.Errorf("run devolveu erro: %v", err)
	}
	if err := run(context.Background(), "endereco-invalido", logger, healthOnly("teste")); err == nil {
		t.Error("esperado erro para endereço inválido")
	}

	failure := errors.New("sem banco")
	broken := func(context.Context, *slog.Logger) (http.Handler, func(), error) { return nil, nil, failure }
	if err := run(cancelled, "127.0.0.1:0", logger, broken); !errors.Is(err, failure) {
		t.Errorf("erro = %v, esperado %v", err, failure)
	}
}
