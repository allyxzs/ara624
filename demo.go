package main

import (
	_ "embed"
	"fmt"
	"io"
)

// Caixa fictícia da demo, a mesma de exemplo/caixa-demo.mbox.
// Offline e determinística: nenhum servidor de e-mail é contatado.
//
//go:embed exemplo/caixa-demo.mbox
var caixaDemo []byte

func relatorioDemo() Relatorio {
	rel, err := Analisar(caixaDemo)
	if err != nil {
		panic(err) // a caixa embutida é fixa e testada
	}
	return rel
}

func imprimirRelatorio(w io.Writer, rel Relatorio) {
	fmt.Fprintf(w, "Mensagens: %d\n", rel.TotalMensagens)
	fmt.Fprintf(w, "Anexos: %d (%d bytes no total)\n", rel.TotalAnexos, rel.TotalBytes)
	fmt.Fprintf(w, "Duplicados (mesmo SHA-256): %d\n", rel.Duplicados)
	fmt.Fprintln(w, "\nEscaninhos:")
	for _, c := range rel.Categorias {
		fmt.Fprintf(w, "  %-14s %d anexo(s), %d bytes\n", c.Nome, c.Quantidade, c.Bytes)
	}
	fmt.Fprintln(w, "\nTriagem:")
	for _, a := range rel.Anexos {
		marca := ""
		if a.Duplicado {
			marca = " [duplicado, não grava de novo]"
		}
		fmt.Fprintf(w, "  msg %d · %s → %s (%d bytes, sha256 %s…)%s\n",
			a.Mensagem, a.NomeSeguro, a.Destino, a.Tamanho, a.SHA256[:12], marca)
	}
	for _, m := range rel.Mensagens {
		for _, s := range m.SegredosMascarados {
			fmt.Fprintf(w, "  msg %d · cabeçalho sensível mascarado: %s\n", m.Indice, s)
		}
	}
}

func rodarDemo(w io.Writer) {
	fmt.Fprintln(w, "ARA 624 · Extrator de Anexos — demo offline (caixa fictícia embutida)")
	fmt.Fprintln(w, "Simulação local: nenhum servidor de e-mail é contatado.")
	fmt.Fprintln(w)
	imprimirRelatorio(w, relatorioDemo())
}
