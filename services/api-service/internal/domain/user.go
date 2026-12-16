package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

// Limites da senha. O máximo é o que o bcrypt consegue considerar, em bytes.
const (
	MinPasswordLength = 8
	MaxPasswordBytes  = 72
	maxEmailBytes     = 254
)

// Erros de regra de negócio do cadastro e da autenticação.
var (
	ErrInvalidEmail       = errors.New("e-mail inválido")
	ErrInvalidPassword    = errors.New("a senha deve ter de 8 a 72 caracteres")
	ErrEmailTaken         = errors.New("e-mail já cadastrado")
	ErrInvalidCredentials = errors.New("e-mail ou senha inválidos")
	ErrUserNotFound       = errors.New("usuário não encontrado")
)

// User é o dono dos vídeos. Só guarda o necessário: o e-mail e o hash da senha.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// NormalizeEmail valida o endereço e o devolve em minúsculas, para que seja único.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > maxEmailBytes {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// ValidatePassword aplica o tamanho mínimo e o máximo.
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength || len(password) > MaxPasswordBytes {
		return ErrInvalidPassword
	}
	return nil
}
