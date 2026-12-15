package main

import (
	"encoding/json"
	"strings"
)

// paginaHTML é a mesa de triagem postal: envelopes à esquerda, abridor de
// cartas no centro e escaninhos à direita. Sem CDN, sem fonte externa.
func paginaHTML() string {
	demo, _ := json.Marshal(relatorioDemo())
	html := `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 624 · Extrator de Anexos</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3d2a18;
background:repeating-linear-gradient(92deg,#8a5a33 0 90px,#7d512c 90px 92px,#96653a 92px 180px)}
.mesa{max-width:1180px;margin:0 auto;padding:26px 22px 40px}
h1{margin:0;color:#fdf3dd;font-size:34px;letter-spacing:.5px;text-shadow:0 2px 0 #5d3c1e}
.slogan{color:#f0dcba;margin:4px 0 20px;font-style:italic}
.tampo{display:grid;grid-template-columns:250px 1fr 430px;gap:22px;align-items:start}
@media(max-width:900px){.tampo{grid-template-columns:1fr}}
.pilha{position:relative;height:300px}
.envelope{position:absolute;width:230px;height:140px;background:#f7ecd2;border:1px solid #c9ab7c;
box-shadow:0 6px 14px rgba(0,0,0,.35);padding:14px;font-size:14px}
.envelope:before{content:"";position:absolute;inset:0;background:
linear-gradient(to bottom right,transparent 49%,#dcc294 50%,transparent 51%),
linear-gradient(to bottom left,transparent 49%,#dcc294 50%,transparent 51%)}
.envelope b{position:relative}.envelope span{position:relative;display:block;color:#7a5c40;margin-top:4px}
.selo{position:absolute;top:10px;right:10px;width:38px;height:46px;background:#b3543f;color:#fdf3dd;
display:grid;place-items:center;font-size:12px;border:2px dashed #fdf3dd}
.abridor{text-align:center;color:#fdf3dd;padding-top:8px}
.abridor svg{filter:drop-shadow(0 8px 8px rgba(0,0,0,.4))}
.placa{background:#5d3c1e;color:#f7ecd2;border:2px solid #c9ab7c;border-radius:6px;
padding:14px 16px;margin-top:14px;text-align:left;font-size:15px;line-height:1.55}
.escaninhos{background:#6e4625;border:6px solid #54331a;border-radius:8px;padding:14px;
display:grid;grid-template-columns:1fr 1fr;gap:10px;box-shadow:inset 0 0 30px rgba(0,0,0,.45)}
.gaveta{background:#3d2612;border:2px solid #8a5a33;border-radius:4px;color:#f7ecd2;
padding:12px;cursor:pointer;text-align:left;font-family:inherit}
.gaveta:hover,.gaveta.ativa{background:#54331a;outline:2px solid #e8c87e}
.gaveta .rotulo{background:#f7ecd2;color:#3d2a18;display:inline-block;padding:2px 10px;
border-radius:2px;font-variant:small-caps;font-weight:bold}
.gaveta .conta{display:block;font-size:26px;margin-top:8px}
.gaveta small{color:#dcc294}
.ficha{background:#fdf6e3;border:1px solid #c9ab7c;border-radius:4px;margin-top:22px;
padding:18px 20px;box-shadow:0 8px 18px rgba(0,0,0,.3)}
.ficha h2{margin:0 0 10px;font-size:20px}
table{width:100%;border-collapse:collapse;font-size:14px}
th,td{border-bottom:1px dotted #c9ab7c;padding:7px 6px;text-align:left;vertical-align:top}
code{font-family:ui-monospace,Menlo,monospace;font-size:12.5px}
.dup{color:#b3543f;font-weight:bold}
textarea{width:100%;min-height:110px;font-family:ui-monospace,Menlo,monospace;font-size:12.5px;
background:#fffdf6;border:1px solid #c9ab7c;border-radius:4px;padding:10px}
button.acao{background:#b3543f;color:#fdf3dd;border:0;border-radius:4px;padding:10px 20px;
font-family:inherit;font-size:15px;cursor:pointer;margin-top:10px}
button.acao:hover{background:#9c4634}
#aviso{color:#7a5c40;font-style:italic}
</style></head><body><div class="mesa">
<h1>✉ ARA 624 · Extrator de Anexos</h1>
<p class="slogan">Mesa de triagem postal: cada anexo no seu escaninho, duplicado não entra duas vezes. Tudo local, nada sai da máquina.</p>
<div class="tampo">
  <div class="pilha" id="pilha"></div>
  <div class="abridor">
    <svg width="210" height="150" viewBox="0 0 210 150" aria-label="Abridor de cartas">
      <path d="M15 118 L150 30 L196 14 L168 52 L55 132 Q28 140 15 118Z" fill="#c8ccd2" stroke="#7d838c" stroke-width="3"/>
      <path d="M15 118 L55 132 L40 144 Q18 140 15 118Z" fill="#8a5a33"/>
      <ellipse cx="52" cy="128" rx="20" ry="10" transform="rotate(-38 52 128)" fill="#6e4625"/>
    </svg>
    <div class="placa" id="placa"></div>
  </div>
  <div class="escaninhos" id="escaninhos"></div>
</div>
<div class="ficha"><h2>Ficha de triagem <span id="filtro"></span></h2>
<table><thead><tr><th>Msg</th><th>Anexo</th><th>Escaninho</th><th>Destino</th><th>Tamanho</th><th>SHA-256</th></tr></thead>
<tbody id="linhas"></tbody></table></div>
<div class="ficha"><h2>Abrir outra carta</h2>
<p>Cole o conteúdo de um <code>.eml</code> (ou mbox) e trie aqui mesmo — a análise roda no seu
computador, em <code>127.0.0.1</code>. Cabeçalhos sensíveis aparecem mascarados (••••1234).</p>
<textarea id="eml" placeholder="From: alguem@exemplo.com&#10;Subject: …"></textarea>
<button class="acao" id="analisar">Triar anexos</button>
<p id="aviso"></p></div>
</div>
<script>
let rel = __DEMO__;
let filtro = null;
const esc = s => String(s).replace(/[&<>"]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function desenhar(){
  document.getElementById('pilha').innerHTML = rel.mensagens.map((m,i)=>
    '<div class="envelope" style="top:'+(i*46)+'px;left:'+(i*8)+'px;transform:rotate('+((i%2?1:-1)*2)+'deg)">'+
    '<div class="selo">624</div><b>'+esc(m.remetente)+'</b><span>'+esc(m.assunto)+'</span>'+
    '<span>'+esc(m.data)+' · '+m.anexos+' anexo(s)</span></div>').join('');
  document.getElementById('placa').innerHTML =
    '<b>'+rel.totalMensagens+' mensagens</b> abertas<br><b>'+rel.totalAnexos+' anexos</b> triados ('+rel.totalBytes+' bytes)<br>'+
    '<b>'+rel.duplicados+' duplicado(s)</b> barrado(s) pelo SHA-256<br>'+
    '<small>Caixa fictícia da demo — simulação local, sem servidor de e-mail.</small>';
  document.getElementById('escaninhos').innerHTML = rel.categorias.map(c=>
    '<button class="gaveta'+(filtro===c.nome?' ativa':'')+'" data-cat="'+esc(c.nome)+'">'+
    '<span class="rotulo">'+esc(c.nome)+'</span><span class="conta">'+c.quantidade+'</span>'+
    '<small>'+c.bytes+' bytes · clique para filtrar</small></button>').join('');
  document.querySelectorAll('.gaveta').forEach(g=>g.onclick=()=>{
    filtro = filtro===g.dataset.cat ? null : g.dataset.cat; desenhar();});
  document.getElementById('filtro').textContent = filtro ? '— só '+filtro : '';
  document.getElementById('linhas').innerHTML = rel.anexos
    .filter(a=>!filtro || a.categoria===filtro)
    .map(a=>'<tr><td>'+a.mensagem+'</td><td>'+esc(a.nomeSeguro)+
      (a.duplicado?' <span class="dup">duplicado</span>':'')+'</td><td>'+esc(a.categoria)+
      '</td><td><code>'+esc(a.destino)+'</code></td><td>'+a.tamanho+' B</td><td><code>'+
      esc(a.sha256.slice(0,12))+'…</code></td></tr>').join('');
}
document.getElementById('analisar').onclick = async () => {
  const texto = document.getElementById('eml').value;
  const aviso = document.getElementById('aviso');
  if(!texto.trim()){ aviso.textContent = 'Cole primeiro o conteúdo da carta.'; return; }
  const r = await fetch('/api/analisar', {method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({conteudo: texto})});
  const dados = await r.json();
  if(!r.ok){ aviso.textContent = 'Não deu para triar: ' + (dados.erro || r.status); return; }
  rel = dados; filtro = null; desenhar();
  aviso.textContent = 'Triagem pronta: ' + rel.totalAnexos + ' anexo(s) em ' + rel.totalMensagens + ' mensagem(ns).';
};
desenhar();
</script></body></html>`
	return strings.Replace(html, "__DEMO__", string(demo), 1)
}
