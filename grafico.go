package main

import (
	"fmt"
	"strings"
)

var coresCategoria = map[string]string{
	"Documentos": "#b3543f", "Planilhas": "#3f7d4e", "Imagens": "#3f6391",
	"Compactados": "#7a5c2e", "Áudio": "#6b4e8e", "Vídeo": "#8e4e6b", "Outros": "#666666",
}

// GraficoSVG desenha os escaninhos da demo. Determinístico byte a byte.
func GraficoSVG(rel Relatorio) string {
	const largura, altura = 820, 460
	maior := 1
	for _, c := range rel.Categorias {
		if c.Quantidade > maior {
			maior = c.Quantidade
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f3e7d3"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="Georgia,serif" font-size="28" fill="#4a3220">ARA 624 · Anexos por escaninho</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="80" font-family="Georgia,serif" font-size="15" fill="#7a5c40">%d mensagens · %d anexos · %d bytes · %d duplicado(s)</text>`+"\n",
		rel.TotalMensagens, rel.TotalAnexos, rel.TotalBytes, rel.Duplicados)
	y := 120
	for _, c := range rel.Categorias {
		larguraBarra := 460 * c.Quantidade / maior
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="16" fill="#4a3220">%s</text>`+"\n", y+20, c.Nome)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="460" height="28" fill="#e2d2b4"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="28" fill="%s"/>`+"\n", y, larguraBarra, coresCategoria[c.Nome])
		fmt.Fprintf(&b, `<text x="665" y="%d" font-family="Georgia,serif" font-size="16" fill="#4a3220">%d · %d B</text>`+"\n", y+20, c.Quantidade, c.Bytes)
		y += 52
	}
	b.WriteString(`<text x="40" y="430" font-family="Georgia,serif" font-size="13" fill="#7a5c40">Gerado pelo próprio ara624 (comando grafico), a partir da caixa fictícia da demo.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
