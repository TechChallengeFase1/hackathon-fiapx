// Package security implementa o hash de senha com bcrypt e o token JWT.
package security

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	issuer          = "fiapx-api"
	minSecretLength = 32
)

// Bcrypt gera e confere hashes de senha.
type Bcrypt struct {
	cost  int
	dummy func() []byte
}

// NewBcrypt usa o custo informado.
func NewBcrypt(cost int) Bcrypt {
	return Bcrypt{cost: cost, dummy: sync.OnceValue(func() []byte {
		hash, _ := bcrypt.GenerateFromPassword([]byte(rand.Text()), cost)
		return hash
	})}
}

// Hash devolve o hash com sal embutido.
func (b Bcrypt) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), b.cost)
	return string(hash), err
}

// Matches compara a senha com o hash. Sem hash, compara com um falso para manter o tempo.
func (b Bcrypt) Matches(hash, password string) bool {
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(b.dummy(), []byte(password))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// JWT emite e valida tokens assinados com HS256.
type JWT struct {
	secret []byte
	ttl    time.Duration
}

// NewJWT recusa segredos curtos.
func NewJWT(secret string, ttl time.Duration) (JWT, error) {
	if len(secret) < minSecretLength {
		return JWT{}, errors.New("JWT_SECRET deve ter ao menos 32 caracteres")
	}
	if ttl <= 0 {
		return JWT{}, errors.New("a validade do token deve ser positiva")
	}
	return JWT{secret: []byte(secret), ttl: ttl}, nil
}

// Issue cria um token para o usuário.
func (j JWT) Issue(userID string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(j.ttl)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}).SignedString(j.secret)
	return token, expiresAt, err
}

// Verify devolve o ID do usuário de um token válido e dentro do prazo.
func (j JWT) Verify(token string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired())
	if err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("token sem usuário")
	}
	return claims.Subject, nil
}
