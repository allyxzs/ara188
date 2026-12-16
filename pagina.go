package main

// PaginaHTML: estação meteorológica escura premium, acento azul-céu,
// termômetro-herói à direita e números grandes à esquerda.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 188 · Clima &amp; Tempo</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#eaf4ff;background:radial-gradient(900px 500px at 85% -10%,#14406e,transparent),radial-gradient(700px 500px at -10% 110%,#0a2c4d,transparent),#07101f;min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:34px 22px 60px}
.eyebrow{color:#7fd4ff;font-weight:800;letter-spacing:.18em;font-size:13px}
h1{font-size:52px;margin:6px 0 4px}.sub{color:#9db8d6;font-size:18px;margin:0 0 20px}
.pills{display:flex;gap:10px;flex-wrap:wrap;margin-bottom:22px}
.pill{border:1px solid #2b5a8a;background:rgba(20,44,74,.55);color:#bfe3ff;padding:9px 18px;border-radius:999px;font-weight:700;cursor:pointer}
.pill.on{background:#38b6ff;color:#04263f;border-color:#38b6ff}
.grid{display:grid;grid-template-columns:1fr 300px;gap:20px}@media(max-width:820px){.grid{grid-template-columns:1fr}}
.card{background:rgba(17,34,58,.62);border:1px solid rgba(127,212,255,.25);border-radius:26px;padding:24px;backdrop-filter:blur(10px)}
.big{font-size:96px;font-weight:900;line-height:1;color:#7fd4ff}.big small{font-size:40px}
.rotulo{color:#9db8d6;font-weight:700;letter-spacing:.08em;text-transform:uppercase;font-size:13px}
.nums{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.num{background:rgba(10,24,44,.7);border-radius:20px;padding:16px}.num b{font-size:34px;display:block}
.termo{display:flex;flex-direction:column;align-items:center;gap:14px}
.tubo{width:74px;height:360px;border:3px solid #38b6ff;border-radius:40px;position:relative;background:rgba(10,24,44,.8);overflow:hidden}
.mercurio{position:absolute;bottom:0;left:14px;right:14px;height:62%;background:linear-gradient(#7fd4ff,#1d7fe0);border-radius:30px;transition:height .6s}
.bulbo{width:110px;height:110px;border-radius:50%;background:radial-gradient(circle at 35% 30%,#aee6ff,#1d7fe0);margin-top:-34px;border:3px solid #38b6ff}
textarea{width:100%;min-height:150px;background:#081426;color:#dff1ff;border:1px solid #2b5a8a;border-radius:16px;padding:14px;font-family:ui-monospace,monospace}
button.acao{background:#38b6ff;color:#04263f;border:0;padding:13px 24px;border-radius:999px;font-weight:900;cursor:pointer;font-size:16px}
pre{white-space:pre-wrap;background:#081426;border-radius:16px;padding:16px;color:#cfe9ff}
.barras{display:flex;align-items:flex-end;gap:12px;height:150px;margin-top:10px}
.barra{flex:1;background:linear-gradient(#ffb35c,#ff7a45);border-radius:12px 12px 4px 4px;min-height:8px;position:relative}
.barra span{position:absolute;top:-26px;left:0;right:0;text-align:center;font-weight:800;color:#ffb35c}
</style></head><body><div class="wrap">
<div class="eyebrow">ARA 188 · FUNDAMENTOS &amp; APRENDIZADO</div>
<h1>Clima &amp; Tempo</h1>
<p class="sub">Previsão, estações e fenômenos explicados — estação meteorológica local, sem sair da sua máquina.</p>
<nav class="pills"><button class="pill on" onclick="demo()">Semana fictícia</button><button class="pill" onclick="document.getElementById('entrada').focus()">Analisar meus dias</button><button class="pill" onclick="fenomeno()">Fenômeno: frente fria</button></nav>
<div class="grid">
<section class="card">
<div class="rotulo" id="cidade">Temperatura média da semana</div>
<div class="big"><span id="media">—</span><small> °C</small></div>
<div class="barras" id="barras"></div>
<div class="nums">
<div class="num"><span class="rotulo">Máxima</span><b id="maxima">—</b></div>
<div class="num"><span class="rotulo">Chuva total</span><b id="chuva">—</b></div>
<div class="num"><span class="rotulo">Tendência</span><b id="tendencia">—</b></div>
<div class="num"><span class="rotulo">Estação (sul)</span><b id="estacao">—</b></div>
</div>
<p id="leitura" style="color:#bfe3ff;font-size:18px"></p>
</section>
<aside class="card termo"><div class="rotulo">Termômetro-herói</div>
<div class="tubo"><div class="mercurio" id="mercurio"></div></div><div class="bulbo"></div>
<div style="font-size:34px;font-weight:900" id="termovalor">— °C</div>
<div class="rotulo">127.0.0.1:1880 · local e privado</div></aside>
</div>
<section class="card" style="margin-top:20px"><h2>Analisar um período (JSON)</h2>
<textarea id="entrada"></textarea>
<p><button class="acao" onclick="analisar()">Analisar</button></p>
<pre id="saida">Carregando a semana fictícia…</pre></section>
</div>
<script>
function mostra(r,dias){
 document.getElementById('cidade').textContent=r.cidade+' · '+r.dias+' dias';
 document.getElementById('media').textContent=r.temp_media.toFixed(1).replace('.',',');
 document.getElementById('maxima').textContent=r.temp_maxima.toFixed(0)+' °C';
 document.getElementById('chuva').textContent=r.chuva_total_mm.toFixed(0)+' mm';
 document.getElementById('tendencia').textContent=(r.tendencia_graus_por_dia>0?'+':'')+r.tendencia_graus_por_dia.toFixed(1).replace('.',',')+' °C/dia';
 document.getElementById('estacao').textContent=r.estacao;
 document.getElementById('leitura').textContent='Leitura: '+r.leitura+'. Estimativa simples p/ próximo dia: média de '+r.previsao_proximo_dia_media.toFixed(1).replace('.',',')+' °C.';
 document.getElementById('mercurio').style.height=Math.max(8,Math.min(96,(r.temp_maxima/40)*100))+'%';
 document.getElementById('termovalor').textContent=r.temp_maxima.toFixed(0)+' °C máx.';
 var b=document.getElementById('barras'); b.innerHTML='';
 (dias||[]).forEach(function(d){var div=document.createElement('div');div.className='barra';div.style.height=(d.temp_max*3.4)+'px';div.innerHTML='<span>'+d.temp_max.toFixed(0)+'°</span>';b.appendChild(div);});
 document.getElementById('saida').textContent='Alertas:\n- '+r.alertas.join('\n- ');
}
function demo(){fetch('/api/demo').then(function(r){return r.json()}).then(function(j){
 document.getElementById('entrada').value=JSON.stringify(j.entrada,null,2); mostra(j.resumo,j.entrada.dias);});}
function analisar(){var corpo=document.getElementById('entrada').value;
 fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:corpo})
 .then(function(r){return r.json()}).then(function(j){
  if(j.erro){document.getElementById('saida').textContent='Erro: '+j.erro;return;}
  var dias=[]; try{dias=JSON.parse(corpo).dias}catch(e){}
  mostra(j,dias);});}
function fenomeno(){fetch('/api/fenomeno?nome=frente%20fria').then(function(r){return r.json()})
 .then(function(j){document.getElementById('saida').textContent=j.nome+': '+j.explicacao;});}
demo();
</script></body></html>
`
