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
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || corpo["ok"] != true || corpo["agente"] != "ara188" || corpo["porta"] != float64(1880) {
		t.Errorf("health inesperado: %d %v", rec.Code, corpo)
	}
}
func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Termômetro-herói") {
		t.Error("página deveria trazer o termômetro-herói")
	}
	rec = httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Vale do Sol") {
		t.Error("demo da API inesperada")
	}
}
func TestPostAnalisar(t *testing.T) {
	corpo := `{"cidade":"Teste","dias":[{"data":"2026-07-01","temp_min":4,"temp_max":15,"chuva_mm":0,"vento_kmh":10,"umidade":70,"condicao":"sol"}]}`
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "inverno") {
		t.Errorf("POST analisar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Error("JSON quebrado deveria dar 400")
	}
}
