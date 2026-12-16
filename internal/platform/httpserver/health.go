package httpserver

import (
	"encoding/json"
	"net/http"
)

// Health responde que o processo está no ar. Não verifica dependências.
func Health(service string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": service})
	})
}
