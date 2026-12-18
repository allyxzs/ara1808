package main

// Trilingual page (EN default, PT, ES); preference saved in localStorage.
const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1808 · EV Charging Trip Planner</title>
<style>
:root{--accent:#22d3ee;--accent2:#818cf8;--bg:#04121a;--panel:#0a2233;
--text:#f4f6fb;--muted:#a7b0c2;--line:#ffffff1f;--glass:#ffffff0d}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);
background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--accent) 26%,transparent),transparent),
radial-gradient(700px 420px at -10% 110%,color-mix(in srgb,var(--accent2) 20%,transparent),transparent),var(--bg);
min-height:100vh;padding:22px 16px 40px}
.wrap{max-width:1020px;margin:0 auto}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:0}
.logo{width:58px;height:58px;flex:none;border-radius:16px;background:var(--glass);border:1px solid var(--line);
display:grid;place-items:center}
.logo svg{width:42px;height:42px;fill:var(--accent);stroke:var(--accent)}
h1{margin:0;font-size:clamp(22px,4vw,34px);letter-spacing:-.02em}
.sub{color:var(--muted);margin:5px 0 0;max-width:620px;line-height:1.45}
.tag{display:inline-block;margin-top:9px;padding:4px 11px;border-radius:99px;border:1px solid var(--accent);
color:var(--accent);font-size:12px;font-weight:700}
.langs{display:flex;gap:6px;background:var(--glass);border:1px solid var(--line);border-radius:99px;padding:5px}
.langs button{border:0;background:transparent;color:var(--muted);font-weight:800;padding:7px 14px;
border-radius:99px;cursor:pointer;font-size:13px}
.langs button.on{background:var(--accent);color:#0b0f16}
.panel{background:color-mix(in srgb,var(--panel) 82%,transparent);border:1px solid var(--line);
border-radius:24px;padding:20px;margin-top:18px;backdrop-filter:blur(10px)}
.panel h2{margin:0 0 14px;font-size:16px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:12px}
.field{display:flex;flex-direction:column;gap:6px;font-size:13px;color:var(--muted)}
.field input{background:#0007;border:1px solid var(--line);border-radius:12px;color:var(--text);
padding:11px 12px;font-size:16px;width:100%}
.field input:focus{outline:2px solid var(--accent)}
.check{display:flex;gap:9px;align-items:center;font-size:14px;color:var(--muted);padding-top:24px}
.check input{width:19px;height:19px;accent-color:var(--accent)}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
.btn{border:0;border-radius:99px;padding:12px 22px;font-weight:800;font-size:15px;cursor:pointer}
.btn.primary{background:linear-gradient(90deg,var(--accent),var(--accent2));color:#0b0f16}
.btn.ghost{background:transparent;border:1px solid var(--line);color:var(--text)}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(145px,1fr));gap:12px;margin-bottom:14px}
.card{background:var(--glass);border:1px solid var(--line);border-radius:18px;padding:15px}
.card .v{font-size:27px;font-weight:900;color:var(--accent);overflow-wrap:anywhere}
.card .k{color:var(--muted);font-size:12.5px;margin-top:3px}
.sub2{color:var(--muted);font-size:12.5px}
.pill{display:inline-block;padding:7px 13px;border-radius:99px;border:1px solid var(--line);
background:var(--glass);font-size:13px}
.pill.hot{border-color:var(--accent);color:var(--accent)}
.pill.warn{border-color:#f59e0b;color:#fbbf24}
.gear{display:flex;flex-wrap:wrap;gap:8px}
.sec{margin:18px 0 10px;font-size:15px}
.err{color:#fca5a5}
footer{color:var(--muted);font-size:12.5px;margin-top:20px;text-align:center}
.limits{color:var(--muted);line-height:1.55;font-size:14px}
.route{display:flex;align-items:center;gap:0;padding:30px 6px 10px}
.node{flex:none;text-align:center}
.node .plug{width:44px;height:44px;border-radius:50%;border:2px solid var(--accent);display:grid;place-items:center;font-size:19px;color:var(--accent);background:var(--glass);box-shadow:0 0 18px -4px var(--accent);margin:0 auto}
.node small{display:block;color:var(--muted);margin-top:6px;font-size:11px;max-width:86px}
.leg{flex:1;height:4px;border-radius:99px;background:linear-gradient(90deg,var(--accent),var(--accent2));opacity:.75;margin-bottom:26px;min-width:18px}
.batt{display:flex;gap:3px;margin-top:8px}
.batt i{flex:1;height:16px;border-radius:3px;background:#ffffff14}
.batt i.on{background:linear-gradient(180deg,var(--accent),var(--accent2))}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand">
    <div class="logo"><svg viewBox="0 0 96 96" aria-hidden="true"><path d="M52 8 L26 50 L44 50 L36 88 L72 42 L52 42 Z"/></svg></div>
    <div>
      <h1 data-i18n="title"></h1>
      <p class="sub" data-i18n="subtitle"></p>
      <span class="tag" data-i18n="heroTag"></span>
    </div>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>
<section class="panel"><div class="route" id="heroDyn"></div></section>
<section class="panel">
  <h2 data-i18n="inputs"></h2>
  <div class="grid"><label class="field"><span data-i18n="f_distance_km"></span><input type="number" id="f_distance_km" value="640" step="10"></label><label class="field"><span data-i18n="f_battery_kwh"></span><input type="number" id="f_battery_kwh" value="62" step="1"></label><label class="field"><span data-i18n="f_consumption_kwh_100km"></span><input type="number" id="f_consumption_kwh_100km" value="17.5" step="0.5"></label><label class="field"><span data-i18n="f_start_soc"></span><input type="number" id="f_start_soc" value="90" step="5"></label><label class="field"><span data-i18n="f_min_soc"></span><input type="number" id="f_min_soc" value="10" step="5"></label><label class="field"><span data-i18n="f_target_soc"></span><input type="number" id="f_target_soc" value="80" step="5"></label><label class="field"><span data-i18n="f_charge_power_kw"></span><input type="number" id="f_charge_power_kw" value="120" step="10"></label><label class="field"><span data-i18n="f_price_per_kwh"></span><input type="number" id="f_price_per_kwh" value="0.45" step="0.01"></label><label class="field"><span data-i18n="f_avg_speed_kmh"></span><input type="number" id="f_avg_speed_kmh" value="95" step="5"></label></div>
  <div class="actions">
    <button class="btn primary" id="runBtn" type="button" data-i18n="run"></button>
    <button class="btn ghost" id="demoBtn" type="button" data-i18n="demo"></button>
  </div>
</section>
<section class="panel">
  <h2 data-i18n="results"></h2>
  <div id="results"><p class="sub2" data-i18n="loading"></p></div>
</section>
<section class="panel">
  <h2 data-i18n="limits"></h2>
  <p class="limits" data-i18n="limitsText"></p>
</section>
<footer data-i18n="footer"></footer>
</div>
<script>
var I18N = {"en":{"inputs":"Your numbers","run":"Calculate","demo":"Load demo","results":"Result","limits":"Honest limits","loading":"Loading demo…","error":"Could not calculate. Check the values and try again.","footer":"Local only · 127.0.0.1 · no account, no telemetry, zero dependencies.","f_distance_km":"Distance (km)","f_battery_kwh":"Battery (kWh)","f_consumption_kwh_100km":"Consumption (kWh/100 km)","f_start_soc":"Start charge (%)","f_min_soc":"Minimum reserve (%)","f_target_soc":"Charge target (%)","f_charge_power_kw":"Charger power (kW)","f_price_per_kwh":"Price / kWh","f_avg_speed_kmh":"Average speed (km/h)","r_stops":"Charging stops","r_charge_time":"Charging (min)","r_drive":"Driving (h)","r_total_time":"Total time (h)","r_energy":"Energy used (kWh)","r_charged":"Charged en route (kWh)","r_cost":"Charging cost","r_arrival":"Arrival charge","r_route":"Route","r_start":"Start","r_finish":"Arrival","r_at":"at km","r_charge_to":"charge to","title":"EV Charging Trip Planner","subtitle":"Plug-to-plug planning: where to stop, how long to charge, what it costs and the charge you arrive with.","heroTag":"Charging route · local only","limitsText":"Honest limits: this planner assumes chargers exist exactly where the maths wants them and are free and working — it has no charger map, no live availability and no weather or terrain model. Confirm real charging stations and keep a reserve before a long trip."},"pt":{"inputs":"Seus números","run":"Calcular","demo":"Carregar demo","results":"Resultado","limits":"Limites honestos","loading":"Carregando demo…","error":"Não foi possível calcular. Confira os valores e tente de novo.","footer":"Só local · 127.0.0.1 · sem conta, sem telemetria, zero dependências.","f_distance_km":"Distância (km)","f_battery_kwh":"Bateria (kWh)","f_consumption_kwh_100km":"Consumo (kWh/100 km)","f_start_soc":"Carga inicial (%)","f_min_soc":"Reserva mínima (%)","f_target_soc":"Alvo de recarga (%)","f_charge_power_kw":"Potência do carregador (kW)","f_price_per_kwh":"Preço / kWh","f_avg_speed_kmh":"Velocidade média (km/h)","r_stops":"Paradas de recarga","r_charge_time":"Carregando (min)","r_drive":"Dirigindo (h)","r_total_time":"Tempo total (h)","r_energy":"Energia usada (kWh)","r_charged":"Carregado no caminho (kWh)","r_cost":"Custo da recarga","r_arrival":"Carga na chegada","r_route":"Rota","r_start":"Saída","r_finish":"Chegada","r_at":"no km","r_charge_to":"carregar até","title":"EV Charging Trip Planner","subtitle":"Planejamento de tomada em tomada: onde parar, quanto tempo carregar, quanto custa e com que carga você chega.","heroTag":"Rota de recarga · só local","limitsText":"Limites honestos: este planejador supõe carregadores exatamente onde a conta quer, livres e funcionando — não tem mapa de carregadores, nem disponibilidade ao vivo, nem modelo de tempo ou relevo. Confirme estações reais e mantenha reserva antes de uma viagem longa."},"es":{"inputs":"Tus números","run":"Calcular","demo":"Cargar demo","results":"Resultado","limits":"Límites honestos","loading":"Cargando demo…","error":"No se pudo calcular. Revisa los valores e inténtalo de nuevo.","footer":"Solo local · 127.0.0.1 · sin cuenta, sin telemetría, cero dependencias.","f_distance_km":"Distancia (km)","f_battery_kwh":"Batería (kWh)","f_consumption_kwh_100km":"Consumo (kWh/100 km)","f_start_soc":"Carga inicial (%)","f_min_soc":"Reserva mínima (%)","f_target_soc":"Objetivo de carga (%)","f_charge_power_kw":"Potencia del cargador (kW)","f_price_per_kwh":"Precio / kWh","f_avg_speed_kmh":"Velocidad media (km/h)","r_stops":"Paradas de carga","r_charge_time":"Cargando (min)","r_drive":"Conduciendo (h)","r_total_time":"Tiempo total (h)","r_energy":"Energía usada (kWh)","r_charged":"Cargado en ruta (kWh)","r_cost":"Coste de la carga","r_arrival":"Carga al llegar","r_route":"Ruta","r_start":"Salida","r_finish":"Llegada","r_at":"en el km","r_charge_to":"cargar hasta","title":"EV Charging Trip Planner","subtitle":"Planificación de enchufe a enchufe: dónde parar, cuánto cargar, cuánto cuesta y con qué carga llegas.","heroTag":"Ruta de carga · solo local","limitsText":"Límites honestos: este planificador supone cargadores exactamente donde quiere el cálculo, libres y funcionando — no tiene mapa de cargadores, ni disponibilidad en vivo, ni modelo de tiempo o terreno. Confirma estaciones reales y mantén reserva antes de un viaje largo."}};
var FIELDS = ["distance_km", "battery_kwh", "consumption_kwh_100km", "start_soc", "min_soc", "target_soc", "charge_power_kw", "price_per_kwh", "avg_speed_kmh"];
var TYPES = {"distance_km": "number", "battery_kwh": "number", "consumption_kwh_100km": "number", "start_soc": "number", "min_soc": "number", "target_soc": "number", "charge_power_kw": "number", "price_per_kwh": "number", "avg_speed_kmh": "number"};
var ENDPOINT = "/api/plan";
var lang = localStorage.getItem("ara1808-lang") || "en";
if (!I18N[lang]) lang = "en";
var lastData = null;
function el(id){ return document.getElementById(id); }
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function fmt(n,d){ return Number(n).toLocaleString(lang==="en"?"en-US":(lang==="pt"?"pt-BR":"es-ES"),
  {minimumFractionDigits:d, maximumFractionDigits:d}); }
function esc(s){ return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
function card(k,v,sub){ return '<div class="card"><div class="v">'+v+'</div><div class="k">'+k+'</div>'
  + (sub ? '<div class="sub2">'+sub+'</div>' : '') + '</div>'; }
function applyLang(next){
  lang = I18N[next] ? next : "en";
  localStorage.setItem("ara1808-lang", lang);
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(n){
    n.textContent = t(n.getAttribute("data-i18n"));
  });
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on", b.getAttribute("data-lang") === lang);
  });
  if (lastData) render(lastData);
}
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click", function(){ applyLang(b.getAttribute("data-lang")); });
});
function collect(){
  var body = {};
  FIELDS.forEach(function(f){
    var input = el("f_" + f);
    if (TYPES[f] === "checkbox") body[f] = input.checked;
    else if (TYPES[f] === "time") body[f] = input.value;
    else body[f] = parseFloat(input.value);
  });
  return body;
}
function show(data){ lastData = data; render(data); }
function fail(){ el("results").innerHTML = '<p class="err">' + t("error") + '</p>'; }
el("runBtn").addEventListener("click", function(){
  fetch(ENDPOINT, {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify(collect())})
    .then(function(r){ if(!r.ok) throw new Error(r.status); return r.json(); })
    .then(show).catch(fail);
});
el("demoBtn").addEventListener("click", loadDemo);
function loadDemo(){
  fetch("/api/demo").then(function(r){ return r.json(); }).then(show).catch(fail);
}

function render(d){
  var h='<div class="node"><div class="plug">⌂</div><small>'+t('r_start')+' '+fmt(d.start_soc,0)+'%</small></div>';
  d.stops.forEach(function(s){
    h+='<div class="leg"></div><div class="node"><div class="plug">⚡</div><small>'+t('r_at')+' '+fmt(s.at_km,0)
      +' · '+fmt(s.charge_min,0)+' min · '+t('r_charge_to')+' '+fmt(s.to_soc,0)+'%</small></div>';
  });
  h+='<div class="leg"></div><div class="node"><div class="plug">⚑</div><small>'+t('r_finish')+' '+fmt(d.arrival_soc,0)+'%</small></div>';
  el('heroDyn').innerHTML=h;
  var bars=''; for(var i=0;i<10;i++){ bars+='<i class="'+(d.arrival_soc>= (i+1)*10?'on':'')+'"></i>'; }
  el('results').innerHTML='<div class="cards">'
    +card(t('r_stops'),fmt(d.stops.length,0),'')+card(t('r_charge_time'),fmt(d.charge_min_total,0),'')
    +card(t('r_total_time'),fmt(d.total_time_h,1),'')+card(t('r_cost'),'$'+fmt(d.charging_cost,2),'')
    +card(t('r_energy'),fmt(d.energy_kwh,1),'')+card(t('r_arrival'),fmt(d.arrival_soc,0)+'%','')
    +'</div><div class="batt">'+bars+'</div>';
}

applyLang(lang);
loadDemo();
</script>
</body>
</html>
`
