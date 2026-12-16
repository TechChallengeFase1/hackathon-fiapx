// Package httpapi expõe a API HTTP da api-service.
package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/httpserver"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/domain"
)

const (
	maxAuthBodyBytes = 4 << 10
	userIDKey        = "userID"
)

// Auth é o caso de uso de autenticação.
type Auth interface {
	Register(ctx context.Context, email, password string) (domain.User, error)
	Login(ctx context.Context, email, password string) (string, time.Time, error)
	User(ctx context.Context, id string) (domain.User, error)
}

// TokenVerifier valida o token e devolve o ID do usuário.
type TokenVerifier interface {
	Verify(token string) (string, error)
}

// Limiter decide se uma chave ainda pode tentar.
type Limiter interface {
	Allow(ctx context.Context, key string) (bool, error)
}

// Dependencies é o que o roteador precisa.
type Dependencies struct {
	Auth    Auth
	Tokens  TokenVerifier
	Limiter Limiter
	Logger  *slog.Logger
}

type handler struct{ Dependencies }

// NewRouter monta as rotas. Toda rota de usuário ou de vídeo entra no grupo protegido.
func NewRouter(deps Dependencies) (http.Handler, error) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	// Sem proxy confiável, o IP do cliente não pode ser forjado por cabeçalho.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}
	h := handler{deps}
	router.Use(h.logRequests, gin.CustomRecovery(h.recovered), securityHeaders)

	router.GET("/health", gin.WrapH(httpserver.Health("api-service")))
	registerDocs(router)

	public := router.Group("/auth", h.rateLimit)
	public.POST("/register", h.register)
	public.POST("/login", h.login)

	protected := router.Group("/", h.authenticate)
	protected.GET("/auth/me", h.me)

	return router, nil
}

func (h handler) logRequests(c *gin.Context) {
	start := time.Now()
	c.Next()
	// Só método, rota, status e duração: corpo e cabeçalhos levam senha e token.
	h.Logger.Info("requisição", "method", c.Request.Method, "route", c.FullPath(),
		"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
}

func (h handler) recovered(c *gin.Context, cause any) {
	h.Logger.Error("pânico", "cause", cause)
	abort(c, http.StatusInternalServerError, "erro interno")
}

func securityHeaders(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Cache-Control", "no-store")
}

// rateLimit limita por IP e rota. Se o Redis cair, o login continua e o erro vai para o log.
func (h handler) rateLimit(c *gin.Context) {
	allowed, err := h.Limiter.Allow(c.Request.Context(), c.FullPath()+":"+c.ClientIP())
	if err != nil {
		h.Logger.Error("limite de tentativas indisponível", "error", err)
		return
	}
	if !allowed {
		abort(c, http.StatusTooManyRequests, "muitas tentativas, aguarde um minuto")
	}
}

func (h handler) authenticate(c *gin.Context) {
	scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
	if found && strings.EqualFold(scheme, "Bearer") {
		if userID, err := h.Tokens.Verify(token); err == nil {
			c.Set(userIDKey, userID)
			return
		}
	}
	c.Header("WWW-Authenticate", "Bearer")
	abort(c, http.StatusUnauthorized, "não autenticado")
}

type credentials struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func readCredentials(c *gin.Context) (credentials, bool) {
	var body credentials
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAuthBodyBytes)
	if err := c.ShouldBindJSON(&body); err != nil {
		abort(c, http.StatusBadRequest, "informe e-mail e senha em JSON")
		return body, false
	}
	return body, true
}

func userJSON(user domain.User) gin.H {
	return gin.H{"id": user.ID, "email": user.Email, "created_at": user.CreatedAt}
}

func (h handler) register(c *gin.Context) {
	body, ok := readCredentials(c)
	if !ok {
		return
	}
	user, err := h.Auth.Register(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, userJSON(user))
}

func (h handler) login(c *gin.Context) {
	body, ok := readCredentials(c)
	if !ok {
		return
	}
	token, expiresAt, err := h.Auth.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "Bearer", "expires_at": expiresAt.UTC()})
}

func (h handler) me(c *gin.Context) {
	user, err := h.Auth.User(c.Request.Context(), c.GetString(userIDKey))
	if errors.Is(err, domain.ErrUserNotFound) {
		abort(c, http.StatusUnauthorized, "não autenticado")
		return
	}
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, userJSON(user))
}

// fail traduz erros de negócio. Qualquer outro vira 500 sem detalhe.
func (h handler) fail(c *gin.Context, err error) {
	for target, status := range map[error]int{
		domain.ErrInvalidEmail:       http.StatusBadRequest,
		domain.ErrInvalidPassword:    http.StatusBadRequest,
		domain.ErrEmailTaken:         http.StatusConflict,
		domain.ErrInvalidCredentials: http.StatusUnauthorized,
	} {
		if errors.Is(err, target) {
			abort(c, status, target.Error())
			return
		}
	}
	h.Logger.Error("falha na requisição", "route", c.FullPath(), "error", err)
	abort(c, http.StatusInternalServerError, "erro interno")
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}
