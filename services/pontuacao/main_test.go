package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// nomeServico é o valor esperado no campo "service" do /health.
const nomeServico = "pontuacao"

// fazerRequisicao envia uma requisição ao handler completo do serviço
// (rotas + middleware de CORS), exatamente como main() o monta.
func fazerRequisicao(t *testing.T, metodo, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, caminho, nil)
	rec := httptest.NewRecorder()
	withCORS(newMux()).ServeHTTP(rec, req)
	return rec
}

// verificarCORS confere se os headers de CORS estão presentes na resposta.
func verificarCORS(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	esperados := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}
	for header, valor := range esperados {
		if got := rec.Header().Get(header); got != valor {
			t.Errorf("header %s = %q, esperado %q", header, got, valor)
		}
	}
}

func TestHealthRetornaOK(t *testing.T) {
	rec := fazerRequisicao(t, http.MethodGet, "/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, esperado %q", ct, "application/json")
	}

	var corpo map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&corpo); err != nil {
		t.Fatalf("resposta não é um JSON válido: %v", err)
	}

	if corpo["service"] != nomeServico {
		t.Errorf("service = %q, esperado %q", corpo["service"], nomeServico)
	}
	if corpo["status"] != "ok" {
		t.Errorf("status = %q, esperado %q", corpo["status"], "ok")
	}
}

func TestCodigosDeStatus(t *testing.T) {
	casos := []struct {
		nome     string
		metodo   string
		caminho  string
		esperado int
	}{
		{"GET /health funciona", http.MethodGet, "/health", http.StatusOK},
		{"POST /health não é permitido", http.MethodPost, "/health", http.StatusMethodNotAllowed},
		{"DELETE /health não é permitido", http.MethodDelete, "/health", http.StatusMethodNotAllowed},
		{"rota inexistente", http.MethodGet, "/nao-existe", http.StatusNotFound},
		{"raiz não tem rota", http.MethodGet, "/", http.StatusNotFound},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			rec := fazerRequisicao(t, c.metodo, c.caminho)
			if rec.Code != c.esperado {
				t.Errorf("%s %s: status = %d, esperado %d", c.metodo, c.caminho, rec.Code, c.esperado)
			}
		})
	}
}

func TestHeadersCORS(t *testing.T) {
	// Os headers de CORS devem aparecer em qualquer resposta,
	// inclusive em erros (404/405), para o navegador conseguir ler o resultado.
	casos := []struct {
		nome    string
		metodo  string
		caminho string
	}{
		{"GET /health", http.MethodGet, "/health"},
		{"POST /health (405)", http.MethodPost, "/health"},
		{"rota inexistente (404)", http.MethodGet, "/nao-existe"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			rec := fazerRequisicao(t, c.metodo, c.caminho)
			verificarCORS(t, rec)
		})
	}
}

func TestPreflightOPTIONS(t *testing.T) {
	rec := fazerRequisicao(t, http.MethodOptions, "/health")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, esperado %d", rec.Code, http.StatusNoContent)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("corpo deveria estar vazio, veio %q", rec.Body.String())
	}
	verificarCORS(t, rec)
}
