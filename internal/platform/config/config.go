// Package config lê a configuração dos serviços a partir do ambiente.
package config

import "os"

// Env devolve a variável de ambiente ou o valor padrão quando ela está vazia.
func Env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
