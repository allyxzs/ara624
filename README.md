# ARA 624 · Extrator de Anexos

![Demo do ARA 624](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 624: envelope com abridor de cartas">

**Mesa de triagem postal: cada anexo no seu escaninho, duplicado não entra duas vezes.**

O Extrator de Anexos abre arquivos `.eml` e caixas `.mbox` **na sua máquina**,
decodifica os anexos (base64 e quoted-printable, multipart aninhado inclusive),
classifica cada um num escaninho por categoria e mês, barra duplicados pelo
SHA-256 e só grava em disco quando você indicar a pasta de saída. Nenhum
servidor de e-mail é contatado, nenhuma credencial é pedida: a integração é
com o arquivo local que você apontar.

## O que ele faz

- **Triagem por escaninho**: Documentos, Planilhas, Imagens, Compactados,
  Áudio, Vídeo e Outros — destino `categoria/aaaa-mm/nome` (mês da mensagem).
- **Duplicado barrado**: mesmo conteúdo (SHA-256 igual) com outro nome é
  marcado como duplicado e não é gravado de novo.
- **Colisão sem sobrescrever**: dois anexos diferentes com o mesmo destino
  ganham sufixo `-2`, `-3`…
- **Nome seguro**: `../../etc/passwd` vira `passwd`; caracteres perigosos são
  trocados e o nome nunca escapa da pasta de saída.
- **Segredo mascarado**: cabeçalhos `Authorization`, `X-Api-Key`,
  `X-Auth-Token`, `Cookie` e `X-Senha` aparecem só como `••••1234` na saída,
  na UI e nos logs.
- **Assunto e remetente decodificados** (encoded-word UTF-8) e data da
  mensagem no relatório.

## Demo (offline, determinística)

A demo tria a caixa fictícia embutida — a mesma de
[`exemplo/caixa-demo.mbox`](exemplo/caixa-demo.mbox). Simulação local
rotulada como tal; nenhum servidor é contatado:

```console
$ ./bin/ara624 demo
ARA 624 · Extrator de Anexos — demo offline (caixa fictícia embutida)
Simulação local: nenhum servidor de e-mail é contatado.

Mensagens: 4
Anexos: 7 (367 bytes no total)
Duplicados (mesmo SHA-256): 1

Escaninhos:
  Documentos     3 anexo(s), 235 bytes
  Planilhas      1 anexo(s), 54 bytes
  Imagens        1 anexo(s), 28 bytes
  Compactados    1 anexo(s), 26 bytes
  Áudio          1 anexo(s), 24 bytes

Triagem:
  msg 1 · relatorio-dezembro.pdf → documentos/2026-12/relatorio-dezembro.pdf (88 bytes, sha256 e58d52cf5771…)
  msg 1 · planilha-dezembro.csv → planilhas/2026-12/planilha-dezembro.csv (54 bytes, sha256 cc92d49cd2a3…)
  msg 2 · foto-visita.png → imagens/2026-12/foto-visita.png (28 bytes, sha256 33fee6936766…)
  msg 2 · relatorio-copia.pdf → documentos/2026-12/relatorio-dezembro.pdf (88 bytes, sha256 e58d52cf5771…) [duplicado, não grava de novo]
  msg 3 · backup-semana.zip → compactados/2026-12/backup-semana.zip (26 bytes, sha256 1fbaa155ab0a…)
  msg 3 · recado.mp3 → audio/2026-12/recado.mp3 (24 bytes, sha256 f5879c740ffd…)
  msg 3 · notas-reuniao.txt → documentos/2026-12/notas-reuniao.txt (59 bytes, sha256 14b1c5ff5f96…)
```

![Mesa de triagem postal do ARA 624](assets/print.png)

![Gráfico de anexos por escaninho](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador compila
na primeira chamada:

```console
./bin/ara624 demo                                  # triagem da caixa fictícia
./bin/ara624 analisar minha-caixa.mbox             # plano, sem gravar nada
./bin/ara624 analisar carta.eml --json             # relatório em JSON
./bin/ara624 extrair minha-caixa.mbox --saida ~/anexos
./bin/ara624 grafico assets/grafico.svg            # gráfico da demo
./bin/ara624 serve                                 # http://127.0.0.1:6240
./bin/ara624 --help
```

Sem `--saida`, o `extrair` só mostra o plano. Com `--saida`, grava os anexos
não duplicados em `<pasta>/<categoria>/<aaaa-mm>/`, sem sobrescrever arquivo
existente de conteúdo diferente.

## Interface web

`./bin/ara624 serve` sobe a mesa de triagem em
[http://127.0.0.1:6240](http://127.0.0.1:6240) — só localhost. À esquerda, a
pilha de envelopes da caixa; no centro, o abridor de cartas e a placa com os
totais; à direita, o móvel de escaninhos (clique num escaninho para filtrar a
ficha de triagem). Dá para colar o conteúdo de um `.eml`/mbox e triar na hora.

### API JSON (local)

| Rota | O que devolve |
| --- | --- |
| `GET /api/health` | `{"ok": true, "agente": "ara624", …}` |
| `GET /api/demo` | relatório completo da caixa fictícia |
| `POST /api/analisar` | corpo `{"conteudo": "<eml ou mbox>"}` → relatório da triagem |

## Testes

```console
make test    # go vet + go test (11 testes)
make check   # testes + gráfico byte a byte + demo
```

Os testes cobrem os valores fixos da demo (4 mensagens, 7 anexos, 367 bytes,
1 duplicado), nome seguro, categorias, máscara de segredo, quoted-printable,
colisão de destino, gráfico determinístico e o servidor (health, demo,
análise e erro 400).

## Privacidade

Local e privado por construção: sem nuvem, sem CDN, sem telemetria, sem
conexão com servidor de e-mail. Suas cartas só são lidas do arquivo que você
indicar e os anexos só são gravados na pasta que você mandar. Segredos de
cabeçalho nunca aparecem inteiros.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
