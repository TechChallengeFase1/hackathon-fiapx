package infra

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"github.com/TechChallengeFase1/hackathon-fiapx/internal/platform/config"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/httpapi"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/postgres"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/ratelimit"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/adapter/security"
	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/usecase"
)

const (
	attemptsPerMinute = 10
	tokenTTL          = time.Hour
)

// Build lê o ambiente, abre as conexões e monta a API.
func Build(ctx context.Context, logger *slog.Logger) (http.Handler, func(), error) {
	tokens, err := security.NewJWT(config.Env("JWT_SECRET", ""), tokenTTL)
	if err != nil {
		return nil, nil, err
	}
	pool, err := Connect(ctx, Database{
		Host:     config.Env("DB_HOST", "localhost"),
		Port:     config.Env("DB_PORT", "5432"),
		User:     config.Env("DB_USER", "fiapx"),
		Password: config.Env("DB_PASSWORD", ""),
		Name:     config.Env("DB_NAME", "fiapx"),
	})
	if err != nil {
		return nil, nil, err
	}
	cache := redis.NewClient(&redis.Options{Addr: config.Env("REDIS_ADDR", "localhost:6379")})
	closeAll := func() {
		_ = cache.Close()
		pool.Close()
	}

	router, err := httpapi.NewRouter(httpapi.Dependencies{
		Auth:    usecase.NewAuth(postgres.NewUsers(pool), security.NewBcrypt(bcrypt.DefaultCost+2), tokens),
		Tokens:  tokens,
		Limiter: ratelimit.New(cache, attemptsPerMinute, time.Minute),
		Logger:  logger,
	})
	if err != nil {
		closeAll()
		return nil, nil, fmt.Errorf("montar rotas: %w", err)
	}
	return router, closeAll, nil
}
