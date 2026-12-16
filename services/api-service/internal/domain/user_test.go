package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Ana@Exemplo.com ")
	if err != nil || got != "ana@exemplo.com" {
		t.Errorf("NormalizeEmail = %q, %v", got, err)
	}
	for _, invalid := range []string{"", "ana", "ana@", "Ana <ana@exemplo.com>", strings.Repeat("a", 250) + "@exemplo.com"} {
		if _, err := NormalizeEmail(invalid); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) devia falhar", invalid)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	cases := map[int]bool{7: false, 8: true, 72: true, 73: false}
	for length, valid := range cases {
		err := ValidatePassword(strings.Repeat("x", length))
		if (err == nil) != valid {
			t.Errorf("senha de %d caracteres: erro = %v", length, err)
		}
	}
}
