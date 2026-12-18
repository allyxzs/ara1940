package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Farmers Market Trip Planner · ara1940</title>
<style>
:root{--acc:#f59e0b}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#f59e0b33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(25px,4.2vw,40px);margin:0;letter-spacing:-.02em}h1 .num{color:#f59e0b}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px);max-width:760px}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#f59e0b;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:560px}.hero p{color:#f59e0b;font-weight:700;margin:8px 0 0}
.form{display:grid;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#f59e0b;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#f59e0b;border:1.5px solid #f59e0b;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#f59e0b14;border:1px solid #f59e0b55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px;min-width:0}
.stat b{display:block;font-size:clamp(19px,2.6vw,27px);color:#f59e0b;word-break:break-word;line-height:1.25}
.stat b.long{font-size:16px;color:#e8edf5;font-weight:650}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1fr;gap:18px}.hero{padding:14px 22px}.form{grid-template-columns:repeat(auto-fit,minmax(160px,1fr))!important}.grid{grid-template-columns:repeat(auto-fit,minmax(190px,1fr))}
</style></head><body>
<header><div><h1><span class="num">ara1940</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="100%" height="200" role="img" aria-label="hero"><path d="M40 120 C 90 96, 140 140, 180 118 S 270 108, 292 140" fill="none" stroke="#f59e0b" stroke-width="4" stroke-dasharray="9 8" stroke-linecap="round"/><path d="M14 62 l26 -22 l26 22 z" fill="#f59e0b"/><rect x="20" y="62" width="40" height="34" rx="5" fill="#1b2637" stroke="#3a4a63" stroke-width="3"/><circle cx="40" cy="79" r="8" fill="#f59e0b"/><path d="M84 62 l26 -22 l26 22 z" fill="#4ade80"/><rect x="90" y="62" width="40" height="34" rx="5" fill="#1b2637" stroke="#3a4a63" stroke-width="3"/><circle cx="110" cy="79" r="8" fill="#4ade80"/><path d="M154 62 l26 -22 l26 22 z" fill="#38bdf8"/><rect x="160" y="62" width="40" height="34" rx="5" fill="#1b2637" stroke="#3a4a63" stroke-width="3"/><circle cx="180" cy="79" r="8" fill="#38bdf8"/><path d="M224 62 l26 -22 l26 22 z" fill="#f472b6"/><rect x="230" y="62" width="40" height="34" rx="5" fill="#1b2637" stroke="#3a4a63" stroke-width="3"/><circle cx="250" cy="79" r="8" fill="#f472b6"/><path d="M262 132 h48 l-6 52 a8 8 0 0 1 -8 7 h-20 a8 8 0 0 1 -8 -7 z" fill="#241a08" stroke="#f59e0b" stroke-width="4"/><path d="M274 132 a12 12 0 0 1 24 0" fill="none" stroke="#f59e0b" stroke-width="4"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Farmers Market Trip Planner", "subtitle": "A stall-by-stall market list that fits the season, the tote and the budget.", "hero": "Follow the dashed route, stall by stall", "run": "Plan the trip", "demo": "Load demo", "result": "Tote route plan", "note": "Prices are demo estimates — check the stall board before you buy.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "r_warnings": "Warnings", "f_budget": "Budget", "f_people": "People", "f_meals": "Meals to cover", "f_season": "Season", "f_tote_capacity_kg": "Tote capacity (kg)", "opt_spring": "Spring", "opt_summer": "Summer", "opt_autumn": "Autumn", "opt_winter": "Winter", "r_season": "Season", "r_total_cost": "Total cost", "r_budget_left": "Budget left", "r_total_kg": "Tote weight (kg)", "r_items_count": "Items", "r_stalls_visited": "Stalls visited", "r_cost_per_meal": "Cost per meal", "r_route": "Walking route", "r_basket": "Basket", "w_tight_budget": "Budget nearly spent: keep a little cash for surprises.", "w_tote_full": "Tote nearly full: bring a second bag.", "w_bring_cooler": "Eggs or cheese aboard: bring a cooler bag.", "w_seasonal_gaps": "Several catalog items are out of season and were skipped."}, "pt": {"title": "Farmers Market Trip Planner", "subtitle": "Uma lista de feira banca a banca que cabe na estação, na sacola e no orçamento.", "hero": "Siga a rota tracejada, banca a banca", "run": "Planejar a feira", "demo": "Carregar demo", "result": "Plano da rota da sacola", "note": "Os preços são estimativas de demonstração — confira a placa da banca antes de comprar.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "r_warnings": "Alertas", "f_budget": "Orçamento", "f_people": "Pessoas", "f_meals": "Refeições a cobrir", "f_season": "Estação", "f_tote_capacity_kg": "Capacidade da sacola (kg)", "opt_spring": "Primavera", "opt_summer": "Verão", "opt_autumn": "Outono", "opt_winter": "Inverno", "r_season": "Estação", "r_total_cost": "Custo total", "r_budget_left": "Sobra do orçamento", "r_total_kg": "Peso da sacola (kg)", "r_items_count": "Itens", "r_stalls_visited": "Bancas visitadas", "r_cost_per_meal": "Custo por refeição", "r_route": "Rota a pé", "r_basket": "Cesta", "w_tight_budget": "Orçamento quase todo gasto: guarde um trocado para surpresas.", "w_tote_full": "Sacola quase cheia: leve uma segunda sacola.", "w_bring_cooler": "Ovos ou queijo a bordo: leve uma bolsa térmica.", "w_seasonal_gaps": "Vários itens do catálogo estão fora de estação e foram pulados."}, "es": {"title": "Farmers Market Trip Planner", "subtitle": "Una lista de mercado puesto a puesto que cabe en la estación, la bolsa y el presupuesto.", "hero": "Sigue la ruta punteada, puesto a puesto", "run": "Planificar el mercado", "demo": "Cargar demo", "result": "Plan de ruta de la bolsa", "note": "Los precios son estimaciones de demostración: revisa el cartel del puesto antes de comprar.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "r_warnings": "Avisos", "f_budget": "Presupuesto", "f_people": "Personas", "f_meals": "Comidas a cubrir", "f_season": "Estación", "f_tote_capacity_kg": "Capacidad de la bolsa (kg)", "opt_spring": "Primavera", "opt_summer": "Verano", "opt_autumn": "Otoño", "opt_winter": "Invierno", "r_season": "Estación", "r_total_cost": "Costo total", "r_budget_left": "Presupuesto restante", "r_total_kg": "Peso de la bolsa (kg)", "r_items_count": "Artículos", "r_stalls_visited": "Puestos visitados", "r_cost_per_meal": "Costo por comida", "r_route": "Ruta a pie", "r_basket": "Cesta", "w_tight_budget": "Presupuesto casi gastado: guarda algo para sorpresas.", "w_tote_full": "Bolsa casi llena: lleva una segunda bolsa.", "w_bring_cooler": "Huevos o queso a bordo: lleva una bolsa térmica.", "w_seasonal_gaps": "Varios artículos están fuera de estación y se omitieron."}};
var FIELDS=[{"id": "budget", "type": "number", "options": null, "default": 120}, {"id": "people", "type": "number", "options": null, "default": 2}, {"id": "meals", "type": "number", "options": null, "default": 4}, {"id": "season", "type": "select", "options": ["spring", "summer", "autumn", "winter"], "default": "summer"}, {"id": "tote_capacity_kg", "type": "number", "options": null, "default": 12}];
var lang=localStorage.getItem("ara1940-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string"&&t("opt_"+v)!==("opt_"+v))return t("opt_"+v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");var s=fmt(data[k]);b.textContent=s;
      if(s.length>26)b.className="long";
      var sp=document.createElement("span");sp.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(sp);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/market",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1940-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
