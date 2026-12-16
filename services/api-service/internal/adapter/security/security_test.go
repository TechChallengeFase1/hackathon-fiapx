package security

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var testKey = strings.Repeat("k", 32)

func TestBcrypt(t *testing.T) {
	hasher := NewBcrypt(bcrypt.MinCost)
	input := strings.Repeat("a", 12)

	hash, err := hasher.Hash(input)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(hash, input) {
		t.Error("o hash contém a senha")
	}
	if !hasher.Matches(hash, input) || hasher.Matches(hash, input+"x") || hasher.Matches("", input) {
		t.Error("conferência de senha incorreta")
	}
}

func TestJWT(t *testing.T) {
	tokens, err := NewJWT(testKey, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	token, expiresAt, err := tokens.Issue("u1")
	if err != nil || time.Until(expiresAt) <= 0 {
		t.Fatalf("Issue: %v, %v", expiresAt, err)
	}
	if id, err := tokens.Verify(token); err != nil || id != "u1" {
		t.Errorf("Verify = %q, %v", id, err)
	}
}

func TestJWTRecusa(t *testing.T) {
	tokens, _ := NewJWT(testKey, time.Hour)
	other, _ := NewJWT(strings.Repeat("z", 32), time.Hour)

	sign := func(method jwt.SigningMethod, key any, claims jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	past := jwt.NewNumericDate(time.Now().Add(-time.Hour))
	forged, _, _ := other.Issue("u1")

	cases := map[string]string{
		"assinado com outra chave": forged,
		"expirado":                 sign(jwt.SigningMethodHS256, []byte(testKey), jwt.RegisteredClaims{Issuer: issuer, Subject: "u1", ExpiresAt: past}),
		"sem expiração":            sign(jwt.SigningMethodHS256, []byte(testKey), jwt.RegisteredClaims{Issuer: issuer, Subject: "u1"}),
		"sem usuário":              sign(jwt.SigningMethodHS256, []byte(testKey), jwt.RegisteredClaims{Issuer: issuer, ExpiresAt: future}),
		"algoritmo none":           sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.RegisteredClaims{Issuer: issuer, Subject: "u1", ExpiresAt: future}),
		"texto qualquer":           "abc",
	}
	for name, token := range cases {
		if _, err := tokens.Verify(token); err == nil {
			t.Errorf("token %s foi aceito", name)
		}
	}
}

func TestNewJWTValida(t *testing.T) {
	if _, err := NewJWT("curto", time.Hour); err == nil {
		t.Error("segredo curto foi aceito")
	}
	if _, err := NewJWT(testKey, 0); err == nil {
		t.Error("validade zero foi aceita")
	}
}
