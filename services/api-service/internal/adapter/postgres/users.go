// Package postgres implementa o repositório de usuários.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/domain"
)

const uniqueViolation = "23505"

// Users acessa a tabela users. Todas as consultas usam parâmetros.
type Users struct {
	pool *pgxpool.Pool
}

// NewUsers usa o pool informado.
func NewUsers(pool *pgxpool.Pool) Users {
	return Users{pool: pool}
}

// Create insere o usuário.
func (u Users) Create(ctx context.Context, email, passwordHash string) (domain.User, error) {
	user, err := u.one(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2)
		 RETURNING id::text, email, password_hash, created_at`, email, passwordHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		return domain.User{}, domain.ErrEmailTaken
	}
	return user, err
}

// FindByEmail busca pelo e-mail já normalizado.
func (u Users) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return u.one(ctx, `SELECT id::text, email, password_hash, created_at FROM users WHERE email = $1`, email)
}

// FindByID busca pelo identificador.
func (u Users) FindByID(ctx context.Context, id string) (domain.User, error) {
	return u.one(ctx, `SELECT id::text, email, password_hash, created_at FROM users WHERE id::text = $1`, id)
}

func (u Users) one(ctx context.Context, query string, args ...any) (domain.User, error) {
	var user domain.User
	err := u.pool.QueryRow(ctx, query, args...).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("consultar usuário: %w", err)
	}
	return user, nil
}
