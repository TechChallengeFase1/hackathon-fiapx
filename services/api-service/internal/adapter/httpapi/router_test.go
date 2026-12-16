package httpapi_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/httpapi"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/security"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/domain"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/usecase"
)

type memoryUsers struct {
	byEmail map[string]domain.User
	failure error
}

func (m *memoryUsers) Create(_ context.Context, email, hash string) (domain.User, error) {
	if m.failure != nil {
		return domain.User{}, m.failure
	}
	if _, taken := m.byEmail[email]; taken {
		return domain.User{}, domain.ErrEmailTaken
	}
	user := domain.User{ID: "id-" + email, Email: email, PasswordHash: hash, CreatedAt: time.Now()}
	m.byEmail[email] = user
	return user, nil
}

func (m *memoryUsers) FindByEmail(_ context.Context, email string) (domain.User, error) {
	if m.failure != nil {
		return domain.User{}, m.failure
	}
	if user, ok := m.byEmail[email]; ok {
		return user, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (m *memoryUsers) FindByID(_ context.Context, id string) (domain.User, error) {
	if m.failure != nil {
		return domain.User{}, m.failure
	}
	for _, user := range m.byEmail {
		if user.ID == id {
			return user, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

type limiter struct {
	allow bool
	err   error
}

func (l *limiter) Allow(context.Context, string) (bool, error) { return l.allow, l.err }

type api struct {
	handler http.Handler
	users   *memoryUsers
	limiter *limiter
	tokens  security.JWT
	logs    *strings.Builder
}

func newAPI(t *testing.T) api {
	t.Helper()
	tokens, err := security.NewJWT(strings.Repeat("k", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	a := api{users: &memoryUsers{byEmail: map[string]domain.User{}}, limiter: &limiter{allow: true}, tokens: tokens, logs: &strings.Builder{}}
	a.handler, err = httpapi.NewRouter(httpapi.Dependencies{
		Auth:    usecase.NewAuth(a.users, security.NewBcrypt(bcrypt.MinCost), tokens),
		Tokens:  tokens,
		Limiter: a.limiter,
		Logger:  slog.New(slog.NewJSONHandler(a.logs, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func (a api) call(method, path, body, authorization string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	recorder := httptest.NewRecorder()
	a.handler.ServeHTTP(recorder, request)
	return recorder
}

func expect(t *testing.T, got *httptest.ResponseRecorder, status int) {
	t.Helper()
	if got.Code != status {
		t.Fatalf("status = %d, esperado %d: %s", got.Code, status, got.Body)
	}
}

var input = strings.Repeat("s", 12)

func credentials(email, password string) string {
	return `{"email":"` + email + `","password":"` + password + `"}`
}

func TestCadastro(t *testing.T) {
	a := newAPI(t)

	created := a.call("POST", "/auth/register", credentials("Ana@Exemplo.com", input), "")
	expect(t, created, http.StatusCreated)
	if strings.Contains(created.Body.String(), "password") || strings.Contains(created.Body.String(), input) {
		t.Error("a resposta expõe a senha ou o hash")
	}
	if a.users.byEmail["ana@exemplo.com"].PasswordHash == input {
		t.Error("senha guardada em texto puro")
	}
	if strings.Contains(a.logs.String(), input) {
		t.Error("senha apareceu no log")
	}

	expect(t, a.call("POST", "/auth/register", credentials("ana@exemplo.com", input), ""), http.StatusConflict)
	expect(t, a.call("POST", "/auth/register", credentials("invalido", input), ""), http.StatusBadRequest)
	expect(t, a.call("POST", "/auth/register", credentials("bia@exemplo.com", "curta"), ""), http.StatusBadRequest)
	expect(t, a.call("POST", "/auth/register", `{`, ""), http.StatusBadRequest)
	expect(t, a.call("POST", "/auth/register", credentials("bia@exemplo.com", strings.Repeat("x", 5000)), ""), http.StatusBadRequest)
}

func TestLoginERotaProtegida(t *testing.T) {
	a := newAPI(t)
	expect(t, a.call("POST", "/auth/register", credentials("ana@exemplo.com", input), ""), http.StatusCreated)
	expect(t, a.call("POST", "/auth/register", credentials("bia@exemplo.com", input), ""), http.StatusCreated)

	login := a.call("POST", "/auth/login", credentials("ana@exemplo.com", input), "")
	expect(t, login, http.StatusOK)
	_, rest, _ := strings.Cut(login.Body.String(), `"access_token":"`)
	token, _, _ := strings.Cut(rest, `"`)

	me := a.call("GET", "/auth/me", "", "Bearer "+token)
	expect(t, me, http.StatusOK)
	if !strings.Contains(me.Body.String(), "ana@exemplo.com") || strings.Contains(me.Body.String(), "bia@") {
		t.Errorf("usuário errado: %s", me.Body)
	}

	wrongPassword := a.call("POST", "/auth/login", credentials("ana@exemplo.com", input+"x"), "")
	unknownEmail := a.call("POST", "/auth/login", credentials("caio@exemplo.com", input), "")
	malformed := a.call("POST", "/auth/login", credentials("caio", input), "")
	for _, got := range []*httptest.ResponseRecorder{wrongPassword, unknownEmail, malformed} {
		expect(t, got, http.StatusUnauthorized)
		if got.Body.String() != wrongPassword.Body.String() {
			t.Error("a resposta revela se o e-mail existe")
		}
	}
	expect(t, a.call("POST", "/auth/login", `{}`, ""), http.StatusBadRequest)

	orphan, _, _ := a.tokens.Issue("removido")
	for _, authorization := range []string{"", "Bearer", "Bearer abc", "Basic " + token, "Bearer " + orphan} {
		expect(t, a.call("GET", "/auth/me", "", authorization), http.StatusUnauthorized)
	}
}

func TestErroInternoSemDetalhe(t *testing.T) {
	a := newAPI(t)
	a.users.failure = errors.New("conexão recusada em 10.0.0.1")
	token, _, _ := a.tokens.Issue("u1")

	for _, got := range []*httptest.ResponseRecorder{
		a.call("POST", "/auth/register", credentials("ana@exemplo.com", input), ""),
		a.call("POST", "/auth/login", credentials("ana@exemplo.com", input), ""),
		a.call("GET", "/auth/me", "", "Bearer "+token),
	} {
		expect(t, got, http.StatusInternalServerError)
		if strings.Contains(got.Body.String(), "10.0.0.1") {
			t.Error("detalhe interno vazou")
		}
	}
}

func TestLimiteDeTentativas(t *testing.T) {
	a := newAPI(t)
	a.limiter.allow = false
	expect(t, a.call("POST", "/auth/login", credentials("ana@exemplo.com", input), ""), http.StatusTooManyRequests)

	// Redis fora do ar não impede o login.
	a.limiter.err = errors.New("redis fora")
	expect(t, a.call("POST", "/auth/register", credentials("ana@exemplo.com", input), ""), http.StatusCreated)
}

func TestHealthEDocumentacao(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/health", "/openapi.yaml", "/docs/", "/docs/swagger-initializer.js", "/docs/swagger-ui-bundle.js"} {
		expect(t, a.call("GET", path, "", ""), http.StatusOK)
	}
}
