package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"path"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Anexo é um anexo decodificado de uma mensagem, já triado.
type Anexo struct {
	Mensagem   int    `json:"mensagem"`
	Remetente  string `json:"remetente"`
	Assunto    string `json:"assunto"`
	Data       string `json:"data"`
	Nome       string `json:"nome"`
	NomeSeguro string `json:"nomeSeguro"`
	Tipo       string `json:"tipo"`
	Categoria  string `json:"categoria"`
	Tamanho    int    `json:"tamanho"`
	SHA256     string `json:"sha256"`
	Destino    string `json:"destino"`
	Duplicado  bool   `json:"duplicado"`
	Conteudo   []byte `json:"-"`
}

// MensagemInfo resume uma mensagem da caixa.
type MensagemInfo struct {
	Indice             int      `json:"indice"`
	Remetente          string   `json:"remetente"`
	Assunto            string   `json:"assunto"`
	Data               string   `json:"data"`
	Anexos             int      `json:"anexos"`
	SegredosMascarados []string `json:"segredosMascarados,omitempty"`
}

// CategoriaStat é a contagem de um escaninho.
type CategoriaStat struct {
	Nome       string `json:"nome"`
	Quantidade int    `json:"quantidade"`
	Bytes      int    `json:"bytes"`
}

// Relatorio é o resultado da triagem de uma caixa (EML ou mbox).
type Relatorio struct {
	Mensagens      []MensagemInfo  `json:"mensagens"`
	Anexos         []Anexo         `json:"anexos"`
	TotalMensagens int             `json:"totalMensagens"`
	TotalAnexos    int             `json:"totalAnexos"`
	TotalBytes     int             `json:"totalBytes"`
	Duplicados     int             `json:"duplicados"`
	Categorias     []CategoriaStat `json:"categorias"`
}

var ordemCategorias = []string{"Documentos", "Planilhas", "Imagens", "Compactados", "Áudio", "Vídeo", "Outros"}

var extensoesCategoria = map[string]string{
	".pdf": "Documentos", ".doc": "Documentos", ".docx": "Documentos", ".txt": "Documentos",
	".md": "Documentos", ".odt": "Documentos", ".rtf": "Documentos",
	".csv": "Planilhas", ".xls": "Planilhas", ".xlsx": "Planilhas", ".ods": "Planilhas",
	".png": "Imagens", ".jpg": "Imagens", ".jpeg": "Imagens", ".gif": "Imagens",
	".webp": "Imagens", ".svg": "Imagens",
	".zip": "Compactados", ".tar": "Compactados", ".gz": "Compactados", ".7z": "Compactados", ".rar": "Compactados",
	".mp3": "Áudio", ".wav": "Áudio", ".ogg": "Áudio", ".flac": "Áudio",
	".mp4": "Vídeo", ".mov": "Vídeo", ".mkv": "Vídeo", ".webm": "Vídeo",
}

// CategoriaDe classifica pelo nome e, em último caso, pelo tipo MIME.
func CategoriaDe(nome, tipo string) string {
	if c, ok := extensoesCategoria[strings.ToLower(path.Ext(nome))]; ok {
		return c
	}
	switch {
	case strings.HasPrefix(tipo, "image/"):
		return "Imagens"
	case strings.HasPrefix(tipo, "audio/"):
		return "Áudio"
	case strings.HasPrefix(tipo, "video/"):
		return "Vídeo"
	case tipo == "application/pdf" || strings.HasPrefix(tipo, "text/"):
		return "Documentos"
	case strings.Contains(tipo, "zip") || strings.Contains(tipo, "compressed"):
		return "Compactados"
	}
	return "Outros"
}

// NomeSeguro tira caminho e caracteres perigosos do nome do anexo:
// "../../etc/passwd" vira "passwd", nunca escapa da pasta de destino.
func NomeSeguro(nome string) string {
	nome = strings.ReplaceAll(nome, "\\", "/")
	nome = path.Base(strings.TrimSpace(nome))
	var b strings.Builder
	for _, r := range nome {
		if r < 32 || strings.ContainsRune(`<>:"/|?*`, r) {
			b.WriteRune('-')
		} else {
			b.WriteRune(r)
		}
	}
	seguro := strings.Trim(b.String(), ". ")
	if seguro == "" || seguro == "." {
		return "anexo-sem-nome"
	}
	if runas := []rune(seguro); len(runas) > 120 {
		ext := path.Ext(seguro)
		seguro = string(runas[:120-len([]rune(ext))]) + ext
	}
	return seguro
}

// MascaraSegredo mostra só os 4 últimos caracteres: "••••1234".
func MascaraSegredo(v string) string {
	v = strings.TrimSpace(v)
	r := []rune(v)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}

var cabecalhosSegredo = []string{"Authorization", "X-Api-Key", "X-Auth-Token", "Cookie", "X-Senha"}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã':
			b.WriteRune('a')
		case 'é', 'ê':
			b.WriteRune('e')
		case 'í':
			b.WriteRune('i')
		case 'ó', 'ô', 'õ':
			b.WriteRune('o')
		case 'ú':
			b.WriteRune('u')
		case 'ç':
			b.WriteRune('c')
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			} else {
				b.WriteRune('-')
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func decodificarCabecalho(v string) string {
	dec := &mime.WordDecoder{}
	if s, err := dec.DecodeHeader(v); err == nil {
		return s
	}
	return v
}

func decodificarCorpo(r io.Reader, codificacao string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(codificacao)) {
	case "base64":
		bruto, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		limpo := strings.Map(func(c rune) rune {
			if c == '\n' || c == '\r' || c == ' ' || c == '\t' {
				return -1
			}
			return c
		}, string(bruto))
		if resto := len(limpo) % 4; resto != 0 {
			limpo += strings.Repeat("=", 4-resto)
		}
		return base64.StdEncoding.DecodeString(limpo)
	case "quoted-printable":
		return io.ReadAll(quotedprintable.NewReader(r))
	default: // 7bit, 8bit, binary, vazio
		return io.ReadAll(r)
	}
}

func coletarAnexos(r io.Reader, cabecalho func(string) string, info MensagemInfo, data time.Time, destino *[]Anexo) error {
	tipoBruto := cabecalho("Content-Type")
	tipo, params, err := mime.ParseMediaType(tipoBruto)
	if err != nil {
		tipo = "text/plain"
		params = map[string]string{}
	}
	if strings.HasPrefix(tipo, "multipart/") {
		mr := multipart.NewReader(r, params["boundary"])
		for {
			parte, err := mr.NextPart()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			err = coletarAnexos(parte, parte.Header.Get, info, data, destino)
			parte.Close()
			if err != nil {
				return err
			}
		}
	}
	disposicao, dparams, _ := mime.ParseMediaType(cabecalho("Content-Disposition"))
	nome := dparams["filename"]
	if nome == "" {
		nome = params["name"]
	}
	if disposicao != "attachment" && nome == "" {
		return nil // corpo da mensagem, não é anexo
	}
	if nome == "" {
		nome = "anexo-sem-nome"
	}
	nome = decodificarCabecalho(nome)
	conteudo, err := decodificarCorpo(r, cabecalho("Content-Transfer-Encoding"))
	if err != nil {
		return fmt.Errorf("anexo %s: %w", nome, err)
	}
	soma := sha256.Sum256(conteudo)
	seguro := NomeSeguro(nome)
	categoria := CategoriaDe(seguro, tipo)
	mes := "sem-data"
	if !data.IsZero() {
		mes = data.Format("2006-01")
	}
	*destino = append(*destino, Anexo{
		Mensagem: info.Indice, Remetente: info.Remetente, Assunto: info.Assunto,
		Data: info.Data, Nome: nome, NomeSeguro: seguro, Tipo: tipo,
		Categoria: categoria, Tamanho: len(conteudo),
		SHA256:   hex.EncodeToString(soma[:]),
		Destino:  slug(categoria) + "/" + mes + "/" + seguro,
		Conteudo: conteudo,
	})
	return nil
}

func analisarMensagem(bruto []byte, indice int) (MensagemInfo, []Anexo, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(bruto))
	if err != nil {
		return MensagemInfo{}, nil, err
	}
	data, _ := msg.Header.Date()
	info := MensagemInfo{
		Indice:    indice,
		Remetente: decodificarCabecalho(msg.Header.Get("From")),
		Assunto:   decodificarCabecalho(msg.Header.Get("Subject")),
	}
	if !data.IsZero() {
		info.Data = data.Format("2006-01-02")
	}
	for _, h := range cabecalhosSegredo {
		if v := msg.Header.Get(h); v != "" {
			info.SegredosMascarados = append(info.SegredosMascarados, h+": "+MascaraSegredo(v))
		}
	}
	var anexos []Anexo
	if err := coletarAnexos(msg.Body, msg.Header.Get, info, data, &anexos); err != nil {
		return info, nil, err
	}
	info.Anexos = len(anexos)
	return info, anexos, nil
}

// dividirMbox separa mensagens pelas linhas "From " do mbox.
// Sem nenhuma linha dessas, trata a entrada como um único .eml.
func dividirMbox(bruto []byte) [][]byte {
	var mensagens [][]byte
	var atual bytes.Buffer
	temFrom := false
	sc := bufio.NewScanner(bytes.NewReader(bruto))
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		linha := sc.Text()
		if strings.HasPrefix(linha, "From ") && strings.Contains(linha, "@") {
			if temFrom && atual.Len() > 0 {
				mensagens = append(mensagens, append([]byte(nil), atual.Bytes()...))
			} else if !temFrom && atual.Len() > 0 {
				// texto antes da primeira linha From_: ignora (preâmbulo do mbox)
			}
			temFrom = true
			atual.Reset()
			continue
		}
		atual.WriteString(linha)
		atual.WriteByte('\n')
	}
	if atual.Len() > 0 {
		mensagens = append(mensagens, atual.Bytes())
	}
	return mensagens
}

// Analisar tria uma caixa .eml ou .mbox: decodifica anexos, marca
// duplicados pelo SHA-256 e resolve colisão de destino com sufixo -2, -3…
func Analisar(bruto []byte) (Relatorio, error) {
	partes := dividirMbox(bruto)
	if len(partes) == 0 {
		return Relatorio{}, fmt.Errorf("caixa vazia: nenhuma mensagem encontrada")
	}
	var rel Relatorio
	porHash := map[string]string{}   // hash -> primeiro destino
	usados := map[string]string{}    // destino -> hash
	for i, parte := range partes {
		info, anexos, err := analisarMensagem(parte, i+1)
		if err != nil {
			return Relatorio{}, fmt.Errorf("mensagem %d: %w", i+1, err)
		}
		rel.Mensagens = append(rel.Mensagens, info)
		for _, a := range anexos {
			if destino, ok := porHash[a.SHA256]; ok {
				a.Duplicado = true
				a.Destino = destino
				rel.Duplicados++
			} else {
				porHash[a.SHA256] = a.Destino
				if _, colide := usados[a.Destino]; colide {
					ext := path.Ext(a.Destino)
					base := strings.TrimSuffix(a.Destino, ext)
					for n := 2; ; n++ {
						candidato := fmt.Sprintf("%s-%d%s", base, n, ext)
						if _, ok := usados[candidato]; !ok {
							a.Destino = candidato
							porHash[a.SHA256] = candidato
							break
						}
					}
				}
				usados[a.Destino] = a.SHA256
			}
			rel.TotalBytes += a.Tamanho
			rel.Anexos = append(rel.Anexos, a)
		}
	}
	rel.TotalMensagens = len(rel.Mensagens)
	rel.TotalAnexos = len(rel.Anexos)
	contagem := map[string]*CategoriaStat{}
	for _, a := range rel.Anexos {
		c, ok := contagem[a.Categoria]
		if !ok {
			c = &CategoriaStat{Nome: a.Categoria}
			contagem[a.Categoria] = c
		}
		c.Quantidade++
		c.Bytes += a.Tamanho
	}
	for _, nome := range ordemCategorias {
		if c, ok := contagem[nome]; ok {
			rel.Categorias = append(rel.Categorias, *c)
		}
	}
	sort.SliceStable(rel.Anexos, func(i, j int) bool {
		return rel.Anexos[i].Mensagem < rel.Anexos[j].Mensagem
	})
	return rel, nil
}
