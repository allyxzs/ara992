package main

// Página do observatório: cúpula com luneta apontada para as estrelas
// (sinais fracos) e as quatro cartas de cenários sobre a mesa.
// Inline, sem CDN, sem rede externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 992 — Observatório de Futuros</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#33304d;
    background:#232038;background-image:radial-gradient(circle at 50% -10%,#37315c 0,transparent 60%)}
  .observatorio{max-width:1040px;margin:24px auto;padding:24px 28px 36px}
  .cabeca{text-align:center;color:#f4ecd9}
  .cabeca h1{margin:0;font-size:30px;letter-spacing:3px;text-transform:uppercase}
  .cabeca p{margin:6px 0 0;font-style:italic;color:#b9b3d9}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;background:#fff3cf;color:#5b4a1e;
    border:1px dashed #c98a2d;border-radius:4px;padding:8px 12px;margin:16px 0;text-align:center}
  .palco{display:grid;grid-template-columns:400px 1fr;gap:28px;align-items:start}
  @media(max-width:860px){.palco{grid-template-columns:1fr}}
  .mesa{background:#f4ecd9;border-radius:10px;padding:20px 22px;box-shadow:0 14px 30px rgba(0,0,0,.45)}
  .mesa h2{margin:0 0 12px;font-size:15px;letter-spacing:2px;text-transform:uppercase;color:#6d6890}
  .cartas{display:grid;grid-template-columns:1fr 1fr;gap:14px}
  .carta{border:2px solid #8a84ad;border-radius:8px;padding:14px;background:#fffaf0;min-height:118px}
  .carta:nth-child(1){transform:rotate(-1deg)} .carta:nth-child(2){transform:rotate(1deg)}
  .carta:nth-child(3){transform:rotate(1deg)} .carta:nth-child(4){transform:rotate(-1deg)}
  .carta.dominante{border-color:#c98a2d;box-shadow:0 0 0 2px #c98a2d inset}
  .carta h3{margin:0 0 4px;font-size:16px}
  .carta .fatia{font-family:ui-monospace,monospace;font-size:22px;font-weight:bold}
  .carta p{margin:6px 0 0;font-size:13.5px;color:#55517a;line-height:1.45}
  .barra{height:9px;background:#e2d9c2;border-radius:5px;overflow:hidden;margin-top:8px}
  .barra i{display:block;height:100%;background:#c98a2d}
  .observar{margin-top:16px;font-size:14px;line-height:1.55}
  .observar li{margin-bottom:6px}
  textarea{width:100%;min-height:150px;font-family:ui-monospace,Menlo,monospace;font-size:12.5px;
    padding:10px;border:1px solid #b9b3d9;border-radius:4px;background:#fffaf0;color:#33304d}
  button{margin-top:12px;background:#c98a2d;color:#2b2108;border:2px solid #7a5410;border-radius:6px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer}
  button:hover{background:#d99c3d}
  .erro{color:#ff9d8a;font-family:ui-monospace,monospace;font-size:13px;margin-top:10px}
  .resumo{font-family:ui-monospace,monospace;font-size:13px;margin-top:12px;color:#33304d;line-height:1.6}
  footer{margin-top:28px;text-align:center;color:#b9b3d9;font-style:italic;font-size:13px}
</style>
</head>
<body>
<div class="observatorio">
  <div class="cabeca">
    <h1>Observatório · ARA 992</h1>
    <p>Futurologia — tendências, sinais fracos e futuros de longo prazo, com a luneta à mostra.</p>
  </div>
  <div class="aviso">⚠ Simulação rotulada: sinais fracos <b>fictícios</b> e cenários de brinquedo.
  Não é previsão, não usa dados reais. Roda só aqui (127.0.0.1:9920).</div>

  <div class="palco">
    <div>
      <svg viewBox="0 0 400 330" width="100%" role="img" aria-label="Observatório com cúpula aberta e luneta apontada para sinais fracos no céu">
        <g fill="#f4ecd9">
          <circle cx="40" cy="40" r="2"/><circle cx="110" cy="24" r="1.6"/><circle cx="190" cy="52" r="2.2"/>
          <circle cx="270" cy="28" r="1.6"/><circle cx="340" cy="60" r="2.4"/><circle cx="70" cy="96" r="1.6"/>
          <circle cx="316" cy="116" r="1.8"/><circle cx="238" cy="92" r="1.5"/><circle cx="150" cy="84" r="1.8"/>
        </g>
        <path d="M120 66 l4 10 10 4 -10 4 -4 10 -4 -10 -10 -4 10 -4 Z" fill="#e8c96a"/>
        <path d="M330 30 l3 8 8 3 -8 3 -3 8 -3 -8 -8 -3 8 -3 Z" fill="#e8c96a"/>
        <circle cx="356" cy="96" r="17" fill="#f4ecd9"/><circle cx="348" cy="90" r="15" fill="#232038"/>
        <path d="M60 330 V212 a140 108 0 0 1 280 0 V330 Z" fill="#37315c" stroke="#8a84ad" stroke-width="2"/>
        <path d="M196 108 a140 108 0 0 1 86 44 L238 196 L196 150 Z" fill="#232038"/>
        <g transform="rotate(-38 210 220)">
          <rect x="196" y="196" width="150" height="26" rx="10" fill="#c98a2d" stroke="#7a5410" stroke-width="2"/>
          <rect x="330" y="190" width="26" height="38" rx="6" fill="#a9763f" stroke="#7a5410" stroke-width="2"/>
          <rect x="176" y="202" width="24" height="14" rx="5" fill="#7a5410"/>
          <circle cx="343" cy="209" r="9" fill="#b9d9e8"/>
        </g>
        <path d="M210 226 L168 330 M210 226 L252 330 M210 226 L210 330" stroke="#8a84ad" stroke-width="6" stroke-linecap="round"/>
        <rect x="40" y="322" width="320" height="8" fill="#17142a"/>
        <rect x="176" y="272" width="48" height="58" rx="22" fill="#17142a" stroke="#8a84ad"/>
        <circle cx="216" cy="302" r="3.5" fill="#e8c96a"/>
      </svg>
      <p style="text-align:center;font-style:italic;color:#b9b3d9;margin:6px 0 0">
      Cada estrela é um sinal fraco; a luneta mede força e incerteza.</p>
      <div class="mesa" style="margin-top:18px">
        <h2>Seus sinais fracos (JSON)</h2>
        <textarea id="entrada">{"sinais": [
 {"nome":"Feiras de troca no bairro","tema":"cultura","forca":3,"incerteza":0.5,"horizonte_anos":8,"eixo_x":-0.4,"eixo_y":0.8,"indicador":"feiras por ano"},
 {"nome":"Aparelhos que ninguém abre","tema":"tecnologia","forca":4,"incerteza":0.4,"horizonte_anos":5,"eixo_x":0.8,"eixo_y":-0.6,"indicador":"parafusos proprietários novos"}
]}</textarea>
        <button id="analisar" type="button">Apontar a luneta</button>
        <div class="erro" id="erro"></div>
      </div>
    </div>

    <div class="mesa">
      <h2>Cartas de cenários 2×2 — tecnologia × abertura</h2>
      <div class="cartas" id="cartas"></div>
      <div class="resumo" id="resumo"></div>
      <h2 style="margin-top:20px">O que observar</h2>
      <ul class="observar" id="observar"></ul>
    </div>
  </div>
  <footer>ARA 992 · família 9xx Inteligência &amp; Pesquisa · local e privado, sem rede, sem telemetria.</footer>
</div>
<script>
const $ = id => document.getElementById(id);
const num = (v,c) => v.toFixed(c===undefined?1:c).replace(".", ",");
function mostrar(d){
  $("cartas").innerHTML = d.cenarios.map(c =>
    '<div class="carta ' + (c.nome===d.cenario_dominante ? "dominante" : "") + '">' +
    '<h3>' + c.nome + '</h3><div class="fatia">' + num(c.participacao_pct) + '%</div>' +
    '<div class="barra"><i style="width:' + c.participacao_pct + '%"></i></div>' +
    '<p>' + c.descricao + '</p></div>').join("");
  $("resumo").textContent = d.total_sinais + " sinais fictícios · incerteza média " +
    num(d.incerteza_media_ponderada, 2) + " · dominante no brinquedo: " + d.cenario_dominante +
    " · fatias são dos pontos inventados, não probabilidades.";
  $("observar").innerHTML = d.o_que_observar.map(s =>
    '<li><b>' + s.nome + '</b> (' + s.quadrante + ', vigilância ' + num(s.vigilancia,2) +
    ', horizonte ' + s.horizonte_anos + ' anos)<br><em>indicador:</em> ' + s.indicador + '</li>').join("");
}
fetch("/api/demo").then(r => r.json()).then(mostrar);
$("analisar").addEventListener("click", async () => {
  $("erro").textContent = "";
  try{
    const r = await fetch("/api/analisar", {method:"POST",
      headers:{"Content-Type":"application/json"}, body: $("entrada").value});
    const d = await r.json();
    if(!r.ok){ $("erro").textContent = "erro: " + (d.erro || r.status); return; }
    mostrar(d);
  }catch(e){ $("erro").textContent = "erro de rede local: " + e; }
});
</script>
</body>
</html>
`
