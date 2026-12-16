//go:build integration

package infra_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/config"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/infra"
)

// Usa PostgreSQL e Redis reais, apontados pelas mesmas variáveis do serviço.
func TestFluxoDeAutenticacao(t *testing.T) {
	ctx := context.Background()
	t.Setenv("JWT_SECRET", strings.Repeat("i", 32))

	handler, closeAll, err := infra.Build(ctx, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll()

	// Cada execução usa outro IP de origem, para não esbarrar no limite da anterior.
	seed := time.Now().UnixNano()
	origin := fmt.Sprintf("10.%d.%d.%d:1000", seed>>16&255, seed>>8&255, seed&255)

	call := func(method, path, body, token string) (int, map[string]any) {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.RemoteAddr = origin
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		data := map[string]any{}
		_ = json.Unmarshal(recorder.Body.Bytes(), &data)
		return recorder.Code, data
	}

	email := fmt.Sprintf("integracao-%d@exemplo.com", seed)
	body := fmt.Sprintf(`{"email":%q,"password":%q}`, email, strings.Repeat("s", 12))

	if status, data := call("POST", "/auth/register", body, ""); status != http.StatusCreated {
		t.Fatalf("cadastro: %d %v", status, data)
	}
	if status, _ := call("POST", "/auth/register", body, ""); status != http.StatusConflict {
		t.Errorf("e-mail repetido: %d", status)
	}
	status, data := call("POST", "/auth/login", body, "")
	if status != http.StatusOK {
		t.Fatalf("login: %d %v", status, data)
	}
	token, _ := data["access_token"].(string)
	if status, data = call("GET", "/auth/me", "", token); status != http.StatusOK || data["email"] != email {
		t.Errorf("me: %d %v", status, data)
	}
	unknown := strings.Replace(body, "integracao", "ninguem", 1)
	if status, _ := call("POST", "/auth/login", unknown, ""); status != http.StatusUnauthorized {
		t.Errorf("e-mail inexistente: %d", status)
	}

	var last int
	for range 12 {
		last, _ = call("POST", "/auth/login", body, "")
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("sem limite de tentativas: %d", last)
	}

	pool, err := infra.Connect(ctx, infra.Database{
		Host: config.Env("DB_HOST", "localhost"), Port: config.Env("DB_PORT", "5432"),
		User: config.Env("DB_USER", "fiapx"), Password: config.Env("DB_PASSWORD", ""), Name: config.Env("DB_NAME", "fiapx"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var stored string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", email).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, "$2a$") {
		t.Error("o banco não guarda um hash bcrypt")
	}
}
