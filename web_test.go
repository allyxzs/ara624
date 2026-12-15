package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoHandler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara624" {
		t.Fatalf("health: %v", health)
	}

	resp2, err := http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var rel Relatorio
	if err := json.NewDecoder(resp2.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	if rel.TotalAnexos != 7 || rel.TotalBytes != 367 {
		t.Fatalf("demo via API: %d anexos, %d bytes", rel.TotalAnexos, rel.TotalBytes)
	}
}

func TestPaginaEAnalisar(t *testing.T) {
	srv := httptest.NewServer(novoHandler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	pagina := string(corpo[:n])
	for _, trecho := range []string{"mesa de triagem", "escaninhos", "relatorio-dezembro.pdf"} {
		if !strings.Contains(strings.ToLower(pagina), trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}

	pedido, _ := json.Marshal(map[string]string{"conteudo": emlQP})
	resp2, err := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(string(pedido)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var rel Relatorio
	if err := json.NewDecoder(resp2.Body).Decode(&rel); err != nil {
		t.Fatal(err)
	}
	if rel.TotalAnexos != 1 || rel.Anexos[0].Destino != "documentos/2026-12/notas.txt" {
		t.Fatalf("análise via API: %+v", rel.Anexos)
	}

	resp3, err := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusBadRequest {
		t.Fatalf("pedido vazio deveria ser 400, foi %d", resp3.StatusCode)
	}
}
