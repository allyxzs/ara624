package main

import (
	"encoding/json"
	"io"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// novoHandler monta as rotas locais: UI, health, demo e análise.
func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara624", "nome": "Extrator de Anexos", "porta": 6240,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, relatorioDemo())
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Conteudo string `json:"conteudo"`
		}
		corpo := http.MaxBytesReader(w, r.Body, 20<<20)
		if err := json.NewDecoder(corpo).Decode(&pedido); err != nil || pedido.Conteudo == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "envie JSON {\"conteudo\": \"<eml ou mbox>\"}"})
			return
		}
		rel, err := Analisar([]byte(pedido.Conteudo))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, rel)
	})
	return mux
}
