package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var dados map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados["ok"] != true || dados["agente"] != "ara992" || dados["porta"] != float64(9920) {
		t.Fatalf("health inesperado: %v", dados)
	}
}

func TestDemoEPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: %d", rec.Code)
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Cenarios) != 4 || r.Dominante != "Fortaleza Veloz" {
		t.Fatalf("demo inesperada: %+v", r)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Observatório") {
		t.Fatalf("página: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "fictícios") {
		t.Fatal("página sem rótulo de simulação")
	}
}

func TestPostAnalisar(t *testing.T) {
	corpo := `{"sinais":[{"nome":"x","forca":3,"incerteza":0.5,"horizonte_anos":10,"eixo_x":1,"eixo_y":-1,"indicador":"y"}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar: %d %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Dominante != "Fortaleza Veloz" {
		t.Fatalf("dominante: %s", r.Dominante)
	}
}

func TestPostInvalidoERota404(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(`{"sinais":[]}`))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("post inválido: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 esperado: %d", rec.Code)
	}
}
