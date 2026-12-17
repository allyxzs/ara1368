package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1368 — Popular Festival Explorer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#7c2d12,transparent),radial-gradient(820px 520px at 112% 112%,#431407,transparent),#140b05;color:#fff7ed}
.wrap{max-width:1220px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,237,213,.08);border:1px solid rgba(253,186,116,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fed7aa;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f97316,#fbbf24);color:#431407}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;line-height:1.05}
h1 .flame{background:linear-gradient(90deg,#fb923c,#fbbf24,#ef4444);-webkit-background-clip:text;background-clip:text;color:transparent}
.sub{color:#fdba74;max-width:760px;line-height:1.55}
.badge{display:inline-block;border:1px solid rgba(251,191,36,.55);color:#fde68a;border-radius:999px;padding:4px 12px;font-size:13px;font-weight:700}
.grid{display:grid;grid-template-columns:minmax(320px,1.55fr) minmax(280px,1fr);gap:18px;margin-top:22px}
@media(max-width:900px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,237,213,.06);border:1px solid rgba(253,186,116,.22);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.mapbox{border-radius:20px;overflow:hidden;border:1px solid rgba(253,186,116,.25);background:radial-gradient(600px 380px at 50% 45%,#3a1c07,#1a0e05)}
svg text{font-family:system-ui,sans-serif}
.node{cursor:pointer}.node circle{transition:filter .2s}.node:hover circle{filter:brightness(1.35)}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:12px}
.kpi{background:rgba(255,237,213,.06);border:1px solid rgba(253,186,116,.2);border-radius:20px;padding:14px}
.kpi b{font-size:32px;display:block;color:#fdba74}.kpi span{color:#fed7aa;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.chips{display:flex;flex-wrap:wrap;gap:8px;margin-top:10px}
.chip{border:1px solid rgba(251,191,36,.45);background:rgba(249,115,22,.14);color:#ffedd5;border-radius:999px;padding:5px 12px;font-size:13px}
.chip small{color:#fdba74}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center}
select,textarea{border-radius:14px;border:1px solid rgba(253,186,116,.35);background:#1d1007;color:#fff7ed;padding:11px 14px;font:inherit}
textarea{width:100%;min-height:150px;font-family:monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#f97316,#fbbf24);color:#431407;cursor:pointer}
.btn.ghost{background:rgba(255,237,213,.1);color:#fed7aa;border:1px solid rgba(253,186,116,.4)}
.note{color:#fdba74;font-size:14px;line-height:1.55}
.detail h3{margin:4px 0 8px;font-size:24px;color:#fde68a}
.nb{padding:9px 12px;border-radius:14px;background:rgba(255,237,213,.06);margin-top:8px;border-left:5px solid #f97316}
.nb small{color:#fdba74;display:block}
.pathout{font-weight:800;color:#fde68a;word-break:break-word}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1368</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1><span class="flame" data-i18n="title"></span></h1>
<p class="sub" data-i18n="subtitle"></p>
<span class="badge" data-i18n="fictional"></span>
<div class="grid">
<section class="card"><h2 data-i18n="map"></h2><p class="note" data-i18n="maphint"></p>
<div class="mapbox"><svg id="map" viewBox="0 0 720 520" width="100%" role="img"></svg></div></section>
<section class="card"><div class="kpis">
<div class="kpi"><span data-i18n="festivals"></span><b id="k-count">–</b></div>
<div class="kpi"><span data-i18n="connections"></span><b id="k-edges">–</b></div>
<div class="kpi"><span data-i18n="groups"></span><b id="k-groups">–</b></div>
<div class="kpi"><span data-i18n="hub"></span><b id="k-hubdeg">–</b></div></div>
<p class="note"><span data-i18n="hub"></span>: <strong id="hubname">–</strong></p>
<div class="detail" id="detail"></div></section>
</div>
<div class="grid">
<section class="card"><h2 data-i18n="rare"></h2><p class="note" data-i18n="rarehint"></p><div class="chips" id="rare"></div></section>
<section class="card"><h2 data-i18n="pathfinder"></h2>
<div class="row"><label><span data-i18n="from"></span><br><select id="from"></select></label>
<label><span data-i18n="to"></span><br><select id="to"></select></label>
<button class="btn" id="find" data-i18n="findpath"></button></div>
<p class="pathout" id="pathout"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="explore"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Popular Festival Explorer",subtitle:"A local celebration map: festivals you describe become glowing nodes, and every line is a trait they share — music, dance, bonfire, water. Find the hub, the groups, the rare traits and the shortest path between two celebrations.",fictional:"Demo data is fictional — invented names, 2026-12-17",map:"Celebration map",maphint:"Click a node to see its connections. Bigger and brighter means more connected; grey means isolated in this data.",festivals:"Festivals",connections:"Connections",groups:"Groups",hub:"Most connected",detail:"Festival detail",degree:"degree",month:"month",region:"region",traits:"traits",neighbors:"Connected to",shared:"shared",rare:"Rare traits — curiosities",rarehint:"Traits that appear in exactly one festival of the supplied data. Curiosity of the dataset, not a claim about the real world.",pathfinder:"Path between two festivals",from:"From",to:"To",findpath:"Find path",nopath:"No path in this data — they sit in different groups.",try:"Explore your own festivals",tryhint:"Paste JSON like the example ({festivals:[{name,month,region,traits:[...]}],from,to}) and explore locally. Trait labels are yours to choose.",explore:"Explore",ok:"Map updated from your data.",err:"Invalid JSON or festival data.",limits:"Honest limits: this agent explores only the data you supply. It is not an ethnographic source and asserts no real origin, meaning or historical relation between festivals. Everything runs locally on 127.0.0.1:13680 — no cloud, no telemetry.",clickhint:"Click a node on the map.",isolated:"Isolated in this data — no shared traits."},
pt:{title:"Explorador de Festas Populares",subtitle:"Um mapa local de celebrações: as festas que você descreve viram nós brilhantes e cada linha é um traço compartilhado — música, dança, fogueira, água. Encontre a festa mais conectada, os grupos, os traços raros e o caminho mais curto entre duas celebrações.",fictional:"Dados da demo são fictícios — nomes inventados, 2026-12-17",map:"Mapa de celebrações",maphint:"Clique num nó para ver suas conexões. Maior e mais brilhante significa mais conectado; cinza significa isolado nestes dados.",festivals:"Festas",connections:"Conexões",groups:"Grupos",hub:"Mais conectada",detail:"Detalhe da festa",degree:"grau",month:"mês",region:"região",traits:"traços",neighbors:"Conectada a",shared:"compartilhados",rare:"Traços raros — curiosidades",rarehint:"Traços que aparecem em exatamente uma festa dos dados fornecidos. Curiosidade do conjunto de dados, não afirmação sobre o mundo real.",pathfinder:"Caminho entre duas festas",from:"De",to:"Para",findpath:"Achar caminho",nopath:"Sem caminho nestes dados — estão em grupos diferentes.",try:"Explore suas próprias festas",tryhint:"Cole JSON como o exemplo ({festivals:[{name,month,region,traits:[...]}],from,to}) e explore localmente. Os rótulos de traços são você quem escolhe.",explore:"Explorar",ok:"Mapa atualizado com seus dados.",err:"JSON ou dados de festas inválidos.",limits:"Limites honestos: este agente explora apenas os dados que você fornece. Não é fonte etnográfica nem afirma origem, significado ou relação histórica real entre festas. Tudo roda localmente em 127.0.0.1:13680 — sem nuvem, sem telemetria.",clickhint:"Clique num nó do mapa.",isolated:"Isolada nestes dados — nenhum traço compartilhado."},
es:{title:"Explorador de Fiestas Populares",subtitle:"Un mapa local de celebraciones: las fiestas que describes se vuelven nodos brillantes y cada línea es un rasgo compartido — música, danza, hoguera, agua. Encuentra la fiesta más conectada, los grupos, los rasgos raros y el camino más corto entre dos celebraciones.",fictional:"Los datos de la demo son ficticios — nombres inventados, 2026-12-17",map:"Mapa de celebraciones",maphint:"Haz clic en un nodo para ver sus conexiones. Más grande y brillante significa más conectado; gris significa aislado en estos datos.",festivals:"Fiestas",connections:"Conexiones",groups:"Grupos",hub:"Más conectada",detail:"Detalle de la fiesta",degree:"grado",month:"mes",region:"región",traits:"rasgos",neighbors:"Conectada con",shared:"compartidos",rare:"Rasgos raros — curiosidades",rarehint:"Rasgos que aparecen en exactamente una fiesta de los datos aportados. Curiosidad del conjunto de datos, no una afirmación sobre el mundo real.",pathfinder:"Camino entre dos fiestas",from:"Desde",to:"Hasta",findpath:"Buscar camino",nopath:"Sin camino en estos datos — están en grupos diferentes.",try:"Explora tus propias fiestas",tryhint:"Pega JSON como el ejemplo ({festivals:[{name,month,region,traits:[...]}],from,to}) y explora localmente. Las etiquetas de rasgos las eliges tú.",explore:"Explorar",ok:"Mapa actualizado con tus datos.",err:"JSON o datos de fiestas no válidos.",limits:"Límites honestos: este agente explora solo los datos que aportas. No es una fuente etnográfica ni afirma origen, significado o relación histórica real entre fiestas. Todo corre localmente en 127.0.0.1:13680 — sin nube, sin telemetría.",clickhint:"Haz clic en un nodo del mapa.",isolated:"Aislada en estos datos — ningún rasgo compartido."}};
let lang=localStorage.getItem("ara1368-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, selected=null, pathSet={};
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function positions(n){const p=[];for(let i=0;i<n;i++){const a=i*2.39996,d=185*Math.sqrt((i+0.5)/Math.max(n,1));p.push([360+d*1.72*Math.cos(a),260+d*1.22*Math.sin(a)]);}return p;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-count").textContent=d.count;
 document.getElementById("k-edges").textContent=d.edge_count;
 document.getElementById("k-groups").textContent=d.components.length;
 document.getElementById("k-hubdeg").textContent=d.hub_degree;
 document.getElementById("hubname").textContent=d.hub;
 const pos=positions(d.festivals.length), idx={}; d.festivals.forEach((f,i)=>idx[f.name]=i);
 const deg={}; d.nodes.forEach(n=>deg[n.name]=n.degree);
 let s='<circle cx="360" cy="260" r="105" fill="none" stroke="#fb923c" stroke-opacity=".16" stroke-dasharray="3 7"/><circle cx="360" cy="260" r="185" fill="none" stroke="#fb923c" stroke-opacity=".13" stroke-dasharray="3 7"/><circle cx="360" cy="260" r="248" fill="none" stroke="#fb923c" stroke-opacity=".1" stroke-dasharray="3 7"/>';
 d.edges.forEach(e=>{const p=pos[idx[e.a]],q=pos[idx[e.b]],hot=selected&&(e.a===selected||e.b===selected),onpath=pathSet[e.a+"|"+e.b]||pathSet[e.b+"|"+e.a];
  s+='<line x1="'+p[0]+'" y1="'+p[1]+'" x2="'+q[0]+'" y2="'+q[1]+'" stroke="'+(onpath?"#fbbf24":hot?"#fdba74":"#f97316")+'" stroke-opacity="'+(onpath||hot?0.95:0.4)+'" stroke-width="'+(onpath?5:1+e.weight)+'"><title>'+esc(e.a)+" — "+esc(e.b)+": "+esc(e.shared.join(", "))+'</title></line>';});
 d.festivals.forEach((f,i)=>{const p=pos[i],r=13+deg[f.name]*2.4,fill=deg[f.name]===0?"#78716c":(f.name===d.hub?"#fbbf24":"#f97316");
  s+='<g class="node" data-name="'+esc(f.name)+'"><circle cx="'+p[0]+'" cy="'+p[1]+'" r="'+(r+7)+'" fill="'+fill+'" fill-opacity="0.18"/><circle cx="'+p[0]+'" cy="'+p[1]+'" r="'+r+'" fill="'+fill+'" stroke="'+(f.name===selected?"#fff7ed":"#ffedd5")+'" stroke-width="'+(f.name===selected?4:2)+'"/><text x="'+p[0]+'" y="'+(p[1]+4)+'" text-anchor="middle" font-size="13" font-weight="800" fill="#431407">'+deg[f.name]+'</text><text x="'+p[0]+'" y="'+(p[1]+r+17)+'" text-anchor="middle" font-size="12.5" font-weight="700" fill="#ffedd5">'+esc(f.name)+'</text></g>';});
 document.getElementById("map").innerHTML=s;
 document.querySelectorAll(".node").forEach(g=>g.onclick=()=>{selected=g.dataset.name;render();});
 const from=document.getElementById("from"),to=document.getElementById("to"),keepF=from.value,keepT=to.value;
 const opts=d.festivals.map(f=>'<option>'+esc(f.name)+'</option>').join("");
 from.innerHTML=opts;to.innerHTML=opts;
 if(idx[keepF]!==undefined)from.value=keepF; if(idx[keepT]!==undefined)to.value=keepT; else if(d.festivals.length>1)to.selectedIndex=d.festivals.length-1;
 document.getElementById("rare").innerHTML=d.rare_traits.map(r=>'<span class="chip">'+esc(r.trait)+' <small>'+esc(r.festival)+'</small></span>').join("");
 renderDetail();}
function renderDetail(){const d=data,t=I18N[lang],box=document.getElementById("detail");
 if(!selected){box.innerHTML='<h3>'+esc(t.detail)+'</h3><p class="note">'+esc(t.clickhint)+'</p>';return;}
 const n=d.nodes.find(x=>x.name===selected); if(!n){selected=null;renderDetail();return;}
 const nb=d.edges.filter(e=>e.a===selected||e.b===selected).map(e=>({name:e.a===selected?e.b:e.a,shared:e.shared}));
 let h='<h3>'+esc(n.name)+'</h3><p class="note">'+esc(t.month)+' '+n.month+' · '+esc(t.region)+': '+esc(n.region||"—")+' · '+esc(t.degree)+' '+n.degree+'<br>'+esc(t.traits)+': '+esc(n.traits.join(", "))+'</p>';
 if(nb.length===0)h+='<p class="note">'+esc(t.isolated)+'</p>';
 else h+='<strong>'+esc(t.neighbors)+'</strong>'+nb.map(x=>'<div class="nb"><strong>'+esc(x.name)+'</strong><small>'+esc(t.shared)+': '+esc(x.shared.join(", "))+'</small></div>').join("");
 box.innerHTML=h;}
async function post(body){const r=await fetch("/api/explore",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
 if(!r.ok)throw 0; return r.json();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1368-lang",lang);apply();});
document.getElementById("find").onclick=async()=>{try{const d=await post({festivals:data.festivals,from:document.getElementById("from").value,to:document.getElementById("to").value});
 data=d;pathSet={};for(let i=0;i+1<d.path.length;i++)pathSet[d.path[i]+"|"+d.path[i+1]]=true;
 document.getElementById("pathout").textContent=d.path_found?d.path.join(" → "):I18N[lang].nopath;render();}
 catch(e){document.getElementById("pathout").textContent=I18N[lang].err;}};
document.getElementById("run").onclick=async()=>{try{const body=JSON.parse(document.getElementById("input").value);
 data=await post(body);selected=null;pathSet={};
 document.getElementById("pathout").textContent=data.path_found?data.path.join(" → "):"";
 document.getElementById("msg").textContent=I18N[lang].ok;render();}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;selected=d.hub;
 document.getElementById("input").value=JSON.stringify({festivals:d.festivals,from:d.path_from,to:d.path_to},null,2);
 pathSet={};for(let i=0;i+1<d.path.length;i++)pathSet[d.path[i]+"|"+d.path[i+1]]=true;
 document.getElementById("pathout").textContent=d.path.join(" → ");apply();});
apply();
</script></body></html>`
