package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	log.Println("serviço de pontuação iniciado em :8082")
	log.Fatal(http.ListenAndServe(":8082", withCORS(newMux())))
}

// newMux registra as rotas do serviço.
func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "pontuacao",
			"status":  "ok",
		})
	})

	return mux
}

// withCORS libera o acesso pelo navegador (ex.: frontend/index.html).
// Requisições OPTIONS (preflight) são respondidas com 204 sem chegar às rotas.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("erro ao escrever resposta JSON: %v", err)
	}
}
