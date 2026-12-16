package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()

	Health("api-service").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado %d", recorder.Code, http.StatusOK)
	}
	body := strings.TrimSpace(recorder.Body.String())
	if want := `{"service":"api-service","status":"ok"}`; body != want {
		t.Errorf("corpo = %s, esperado %s", body, want)
	}
}

func TestRunEncerraQuandoOContextoECancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, "127.0.0.1:0", http.NotFoundHandler()) }()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run devolveu erro: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run não encerrou")
	}
}

func TestRunDevolveErroComEnderecoInvalido(t *testing.T) {
	if err := Run(context.Background(), "endereco-invalido", http.NotFoundHandler()); err == nil {
		t.Error("esperado erro para endereço inválido")
	}
}
