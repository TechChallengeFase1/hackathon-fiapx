package config

import "testing"

func TestEnv(t *testing.T) {
	t.Setenv("FIAPX_TESTE", "valor")
	if got := Env("FIAPX_TESTE", "padrao"); got != "valor" {
		t.Errorf("Env = %q, esperado %q", got, "valor")
	}
	t.Setenv("FIAPX_TESTE", "")
	if got := Env("FIAPX_TESTE", "padrao"); got != "padrao" {
		t.Errorf("Env = %q, esperado %q", got, "padrao")
	}
}
