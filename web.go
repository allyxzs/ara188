package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func escreveJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NovoMux monta as rotas (testável sem abrir porta).
func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, PaginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreveJSON(w, 200, map[string]any{"ok": true, "agente": "ara188", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resumo, _ := Analisa(DadosDemo())
		escreveJSON(w, 200, map[string]any{"entrada": DadosDemo(), "resumo": resumo, "fenomenos": NomesFenomenos()})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreveJSON(w, 405, map[string]any{"erro": "use POST"})
			return
		}
		var e Entrada
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&e); err != nil {
			escreveJSON(w, 400, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		resumo, err := Analisa(e)
		if err != nil {
			escreveJSON(w, 400, map[string]any{"erro": err.Error()})
			return
		}
		escreveJSON(w, 200, resumo)
	})
	mux.HandleFunc("/api/fenomeno", func(w http.ResponseWriter, r *http.Request) {
		nome := r.URL.Query().Get("nome")
		exp, ok := ExplicaFenomeno(nome)
		if !ok {
			escreveJSON(w, 404, map[string]any{"erro": "fenômeno não encontrado", "conhecidos": NomesFenomenos()})
			return
		}
		escreveJSON(w, 200, map[string]any{"nome": nome, "explicacao": exp})
	})
	return mux
}

func Servir() error {
	fmt.Printf("ARA 188 · Clima & Tempo em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), NovoMux())
}
