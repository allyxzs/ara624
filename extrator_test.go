package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDemoValoresFixos(t *testing.T) {
	rel := relatorioDemo()
	if rel.TotalMensagens != 4 || rel.TotalAnexos != 7 || rel.TotalBytes != 367 || rel.Duplicados != 1 {
		t.Fatalf("demo: %d msgs, %d anexos, %d bytes, %d dup", rel.TotalMensagens, rel.TotalAnexos, rel.TotalBytes, rel.Duplicados)
	}
	esperado := map[string]int{"Documentos": 3, "Planilhas": 1, "Imagens": 1, "Compactados": 1, "Áudio": 1}
	if len(rel.Categorias) != len(esperado) {
		t.Fatalf("categorias: %+v", rel.Categorias)
	}
	for _, c := range rel.Categorias {
		if esperado[c.Nome] != c.Quantidade {
			t.Errorf("%s: %d, queria %d", c.Nome, c.Quantidade, esperado[c.Nome])
		}
	}
	// duplicado aponta para o destino do primeiro
	var primeiro, copia Anexo
	for _, a := range rel.Anexos {
		if a.NomeSeguro == "relatorio-dezembro.pdf" {
			primeiro = a
		}
		if a.NomeSeguro == "relatorio-copia.pdf" {
			copia = a
		}
	}
	if !copia.Duplicado || copia.Destino != primeiro.Destino || copia.SHA256 != primeiro.SHA256 {
		t.Errorf("cópia não marcada como duplicada: %+v", copia)
	}
	if primeiro.Destino != "documentos/2026-12/relatorio-dezembro.pdf" {
		t.Errorf("destino inesperado: %s", primeiro.Destino)
	}
}

func TestDemoDeterministica(t *testing.T) {
	var a, b bytes.Buffer
	rodarDemo(&a)
	rodarDemo(&b)
	if a.String() != b.String() {
		t.Fatal("demo não é determinística")
	}
	if !strings.Contains(a.String(), "7 (367 bytes") {
		t.Fatalf("saída da demo sem os valores esperados:\n%s", a.String())
	}
}

func TestNomeSeguro(t *testing.T) {
	casos := map[string]string{
		"../../etc/passwd":      "passwd",
		`..\..\windows\evil.exe`: "evil.exe",
		"relatorio: final?.pdf": "relatorio- final-.pdf",
		"":                      "anexo-sem-nome",
		"...":                   "anexo-sem-nome",
		" foto da visita.png ":  "foto da visita.png",
	}
	for entrada, esperado := range casos {
		if got := NomeSeguro(entrada); got != esperado {
			t.Errorf("NomeSeguro(%q) = %q, queria %q", entrada, got, esperado)
		}
	}
}

func TestCategoriaDe(t *testing.T) {
	casos := []struct{ nome, tipo, esperado string }{
		{"a.PDF", "", "Documentos"},
		{"a.xlsx", "", "Planilhas"},
		{"a.semext", "image/png", "Imagens"},
		{"a.bin", "application/zip", "Compactados"},
		{"a.xyz", "application/octet-stream", "Outros"},
	}
	for _, c := range casos {
		if got := CategoriaDe(c.nome, c.tipo); got != c.esperado {
			t.Errorf("CategoriaDe(%q,%q) = %q, queria %q", c.nome, c.tipo, got, c.esperado)
		}
	}
}

func TestMascaraSegredo(t *testing.T) {
	if got := MascaraSegredo("token-ficticio-9876"); got != "••••9876" {
		t.Errorf("máscara: %q", got)
	}
	if got := MascaraSegredo("abc"); got != "••••" {
		t.Errorf("máscara curta: %q", got)
	}
}

const emlQP = "From: ana@exemplo.com\n" +
	"Subject: =?UTF-8?Q?Relat=C3=B3rio?= mensal\n" +
	"Date: Mon, 14 Dec 2026 09:00:00 -0300\n" +
	"X-Api-Key: chave-ficticia-4321\n" +
	"MIME-Version: 1.0\n" +
	"Content-Type: multipart/mixed; boundary=\"b1\"\n\n" +
	"--b1\nContent-Type: text/plain; charset=utf-8\n\nSegue anexo.\n" +
	"--b1\nContent-Type: text/plain; name=\"notas.txt\"\n" +
	"Content-Disposition: attachment; filename=\"notas.txt\"\n" +
	"Content-Transfer-Encoding: quoted-printable\n\n" +
	"linha um=0Alinha dois\n" +
	"--b1--\n"

func TestAnalisarEMLQuotedPrintableESegredo(t *testing.T) {
	rel, err := Analisar([]byte(emlQP))
	if err != nil {
		t.Fatal(err)
	}
	if rel.TotalMensagens != 1 || rel.TotalAnexos != 1 {
		t.Fatalf("totais: %+v", rel)
	}
	a := rel.Anexos[0]
	if string(a.Conteudo) != "linha um\nlinha dois" {
		t.Errorf("conteúdo QP: %q", a.Conteudo)
	}
	if rel.Mensagens[0].Assunto != "Relatório mensal" {
		t.Errorf("assunto decodificado: %q", rel.Mensagens[0].Assunto)
	}
	if len(rel.Mensagens[0].SegredosMascarados) != 1 ||
		rel.Mensagens[0].SegredosMascarados[0] != "X-Api-Key: ••••4321" {
		t.Errorf("segredo não mascarado: %v", rel.Mensagens[0].SegredosMascarados)
	}
}

func TestColisaoDeDestino(t *testing.T) {
	eml := "From: a@exemplo.com\nSubject: dois iguais de nome\nDate: Mon, 14 Dec 2026 09:00:00 -0300\n" +
		"MIME-Version: 1.0\nContent-Type: multipart/mixed; boundary=\"b\"\n\n" +
		"--b\nContent-Type: text/plain; name=\"notas.txt\"\nContent-Disposition: attachment; filename=\"notas.txt\"\nContent-Transfer-Encoding: base64\n\ncHJpbWVpcm8=\n" +
		"--b\nContent-Type: text/plain; name=\"notas.txt\"\nContent-Disposition: attachment; filename=\"notas.txt\"\nContent-Transfer-Encoding: base64\n\nc2VndW5kbw==\n" +
		"--b--\n"
	rel, err := Analisar([]byte(eml))
	if err != nil {
		t.Fatal(err)
	}
	if rel.TotalAnexos != 2 || rel.Duplicados != 0 {
		t.Fatalf("totais: %+v", rel)
	}
	if rel.Anexos[1].Destino != "documentos/2026-12/notas-2.txt" {
		t.Errorf("colisão sem sufixo: %s", rel.Anexos[1].Destino)
	}
}

func TestCaixaVazia(t *testing.T) {
	if _, err := Analisar(nil); err == nil {
		t.Fatal("caixa vazia deveria dar erro")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a := GraficoSVG(relatorioDemo())
	b := GraficoSVG(relatorioDemo())
	if a != b {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"Documentos", "7 anexos", "367 bytes", "<svg"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}
