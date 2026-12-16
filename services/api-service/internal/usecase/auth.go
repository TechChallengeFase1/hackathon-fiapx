package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/internal/domain"
)

// UserRepository guarda os usuários.
type UserRepository interface {
	// Create devolve domain.ErrEmailTaken quando o e-mail já existe.
	Create(ctx context.Context, email, passwordHash string) (domain.User, error)
	// FindByEmail e FindByID devolvem domain.ErrUserNotFound quando não há registro.
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, id string) (domain.User, error)
}

// PasswordHasher transforma e confere senhas.
type PasswordHasher interface {
	Hash(password string) (string, error)
	// Matches com hash vazio sempre falha, mas gasta o mesmo tempo de uma conferência real.
	Matches(hash, password string) bool
}

// TokenIssuer emite o token de acesso de um usuário.
type TokenIssuer interface {
	Issue(userID string) (token string, expiresAt time.Time, err error)
}

// Auth reúne cadastro, login e consulta do próprio usuário.
type Auth struct {
	users  UserRepository
	hasher PasswordHasher
	tokens TokenIssuer
}

// NewAuth monta o caso de uso.
func NewAuth(users UserRepository, hasher PasswordHasher, tokens TokenIssuer) *Auth {
	return &Auth{users: users, hasher: hasher, tokens: tokens}
}

// Register cadastra um usuário guardando só o hash da senha.
func (a *Auth) Register(ctx context.Context, email, password string) (domain.User, error) {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return domain.User{}, err
	}
	if err := domain.ValidatePassword(password); err != nil {
		return domain.User{}, err
	}
	hash, err := a.hasher.Hash(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("gerar hash: %w", err)
	}
	return a.users.Create(ctx, email, hash)
}

// Login confere as credenciais e emite o token. E-mail inexistente e senha errada
// devolvem o mesmo erro, para não revelar quem tem cadastro.
func (a *Auth) Login(ctx context.Context, email, password string) (string, time.Time, error) {
	var user domain.User
	if normalized, err := domain.NormalizeEmail(email); err == nil {
		user, err = a.users.FindByEmail(ctx, normalized)
		if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			return "", time.Time{}, err
		}
	}
	if !a.hasher.Matches(user.PasswordHash, password) {
		return "", time.Time{}, domain.ErrInvalidCredentials
	}
	return a.tokens.Issue(user.ID)
}

// User devolve os dados do usuário autenticado.
func (a *Auth) User(ctx context.Context, id string) (domain.User, error) {
	return a.users.FindByID(ctx, id)
}
