package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 624 · Extrator de Anexos — mesa de triagem postal local
Anexos de e-mail organizados em escaninhos, sem mandar nada para a nuvem.

Uso:
  ara624 demo                          tria a caixa fictícia embutida (offline)
  ara624 analisar <arquivo.eml|.mbox> [--json]
                                       lista os anexos e para onde iriam
  ara624 extrair <arquivo> --saida <pasta>
                                       grava os anexos em <pasta>/<categoria>/<aaaa-mm>/
                                       (sem --saida, só mostra o plano; duplicado não grava)
  ara624 grafico [arquivo.svg]         gera o gráfico dos escaninhos da demo
  ara624 serve [--porta 6240]          interface web em http://127.0.0.1:6240
  ara624 --version | --help

Integração externa: nenhuma por padrão. O agente lê arquivos locais que
você indicar; não conecta em servidor de e-mail nem pede credencial.
Cabeçalhos sensíveis (Authorization, X-Api-Key…) saem sempre mascarados.
`

func falhar(formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "ara624: "+formato+"\n", args...)
	os.Exit(1)
}

func lerCaixa(caminho string) Relatorio {
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		falhar("não li %s: %v", caminho, err)
	}
	rel, err := Analisar(bruto)
	if err != nil {
		falhar("%s: %v", caminho, err)
	}
	return rel
}

func extrair(rel Relatorio, saida string) {
	gravados, pulados := 0, 0
	for _, a := range rel.Anexos {
		if a.Duplicado {
			pulados++
			continue
		}
		destino := filepath.Join(saida, filepath.FromSlash(a.Destino))
		if existente, err := os.ReadFile(destino); err == nil {
			if string(existente) == string(a.Conteudo) {
				pulados++
				continue
			}
			ext := filepath.Ext(destino)
			base := strings.TrimSuffix(destino, ext)
			for n := 2; ; n++ {
				candidato := fmt.Sprintf("%s-%d%s", base, n, ext)
				if _, err := os.Stat(candidato); os.IsNotExist(err) {
					destino = candidato
					break
				}
			}
		}
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			falhar("criar pasta de %s: %v", destino, err)
		}
		if err := os.WriteFile(destino, a.Conteudo, 0o644); err != nil {
			falhar("gravar %s: %v", destino, err)
		}
		fmt.Printf("  gravado %s (%d bytes)\n", destino, a.Tamanho)
		gravados++
	}
	fmt.Printf("Extração pronta: %d gravado(s), %d pulado(s) (duplicado ou já existente).\n", gravados, pulados)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara624 " + versao)
	case "--help", "-h", "help":
		fmt.Print(ajuda)
	case "demo":
		rodarDemo(os.Stdout)
	case "grafico":
		svg := GraficoSVG(relatorioDemo())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				falhar("gravar gráfico: %v", err)
			}
			fmt.Println("gráfico gravado em " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "analisar", "extrair":
		if len(args) < 2 {
			falhar("informe o arquivo .eml ou .mbox")
		}
		rel := lerCaixa(args[1])
		saida, jsonSaida := "", false
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--json":
				jsonSaida = true
			case "--saida":
				if i+1 >= len(args) {
					falhar("--saida pede uma pasta")
				}
				saida = args[i+1]
				i++
			default:
				falhar("opção desconhecida: %s", args[i])
			}
		}
		if jsonSaida {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
			return
		}
		imprimirRelatorio(os.Stdout, rel)
		if args[0] == "extrair" {
			if saida == "" {
				fmt.Println("\nSem --saida <pasta>, nada foi gravado (só o plano acima).")
			} else {
				fmt.Println()
				extrair(rel, saida)
			}
		}
	case "serve":
		porta := "6240"
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				porta = args[i+1]
				i++
			} else {
				falhar("opção desconhecida: %s", args[i])
			}
		}
		endereco := "127.0.0.1:" + porta
		fmt.Printf("ARA 624 · Extrator de Anexos em http://%s (só localhost, Ctrl+C para sair)\n", endereco)
		if err := http.ListenAndServe(endereco, novoHandler()); err != nil {
			falhar("servidor: %v", err)
		}
	default:
		falhar("comando desconhecido: %s (veja --help)", args[0])
	}
}
