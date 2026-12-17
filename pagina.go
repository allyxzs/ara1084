package main

// Page is the trilingual interface (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1084 — Building Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 10% -10%,#342a6e,transparent),radial-gradient(820px 520px at 112% 112%,#241a52,transparent),#100d1c;color:#f3f0ff}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e6e0ff;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#8b7bff,#b18cff);color:#170f38}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#cfc6f5;max-width:760px;line-height:1.55}
.lab{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:18px;margin-top:18px}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px)}
.slider{margin:20px 0}.slider label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;font-weight:700;margin-bottom:8px}
.slider output{color:#8b7bff;font-size:20px}
input[type=range]{width:100%;accent-color:#8b7bff;height:28px}
.big{font-size:clamp(42px,7vw,68px);font-weight:900;line-height:1}.big small{font-size:18px;color:#bdb2f2}
.stat{margin:16px 0}.stat small{color:#8b7bff;font-weight:800;letter-spacing:.08em}
.bar{height:14px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;margin-top:8px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#8b7bff,#38bdf8);transition:width .25s}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#140f2a;color:#f3f0ff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#8b7bff,#b18cff);color:#170f38;cursor:pointer;margin-top:12px}
.note{color:#c2b8ea;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1084</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="lab">
<div class="card"><h2 data-i18n="bench"></h2>
<div class="slider"><label><span data-i18n="insulation"></span><output id="o-ins"></output></label><input type="range" id="ins" min="0" max="10" step="0.5" value="6"></div>
<div class="slider"><label><span data-i18n="shading"></span><output id="o-shade"></output></label><input type="range" id="shade" min="0" max="100" step="5" value="40"></div>
<div class="slider"><label><span data-i18n="occupancy"></span><output id="o-occ"></output></label><input type="range" id="occ" min="0" max="600" step="10" value="180"></div>
<div class="slider"><label><span data-i18n="climate"></span><output id="o-cli"></output></label><input type="range" id="cli" min="5" max="38" step="1" value="27"></div>
<p class="note" data-i18n="benchhint"></p></div>
<div class="card"><h2 data-i18n="projection"></h2>
<div class="stat"><small data-i18n="energy"></small><div class="big"><span id="r-energy">–</span> <small>kWh/m²·yr</small></div>
<div class="bar"><i id="r-energybar"></i></div></div>
<div class="stat"><small data-i18n="comfort"></small><div class="big"><span id="r-comfort">–</span><small>%</small></div>
<div class="bar"><i id="r-comfortbar"></i></div></div>
<div class="row"><span data-i18n="grade"></span><strong id="r-grade">–</strong></div>
<div class="row"><span data-i18n="co2"></span><strong id="r-co2">–</strong></div>
<div class="row"><span data-i18n="saving"></span><strong id="r-saving">–</strong></div></div>
</section>
<section class="card" style="margin-top:18px"><h2 data-i18n="scenarios"></h2><div id="rows"></div></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="simulate"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{title:"Building Lab",subtitle:"A bench for building experiments: slide insulation, shading, occupancy and climate, and project estimated energy and comfort — private and offline.",bench:"Experiment bench",benchhint:"Fixed lab building: 2,400 m². Estimates update as you slide; the same transparent model runs in the CLI and API.",insulation:"Insulation (0–10)",shading:"Shading (%)",occupancy:"Occupancy (people)",climate:"Mean climate (°C)",projection:"Projection",energy:"ESTIMATED ENERGY",comfort:"THERMAL COMFORT",grade:"Energy grade",co2:"CO₂ per year",saving:"Saving vs baseline sliders",scenarios:"Demo scenarios ranked by energy",try:"Simulate your scenarios",tryhint:"Paste JSON like the example and simulate locally through the API.",simulate:"Simulate",limits:"Honest limits: a transparent toy model for comparing options, not an energy audit. It does not replace licensed engineers, energy certification or official building codes.",people:"people",ok:"Simulation updated.",err:"Invalid JSON or parameters."},
pt:{title:"Laboratório de Prédios",subtitle:"Bancada de experimentos com prédios: deslize isolamento, sombreamento, ocupação e clima e projete energia e conforto estimados — privado e offline.",bench:"Bancada de experimentos",benchhint:"Prédio de laboratório fixo: 2.400 m². As estimativas atualizam ao deslizar; o mesmo modelo transparente roda no CLI e na API.",insulation:"Isolamento (0–10)",shading:"Sombreamento (%)",occupancy:"Ocupação (pessoas)",climate:"Clima médio (°C)",projection:"Projeção",energy:"ENERGIA ESTIMADA",comfort:"CONFORTO TÉRMICO",grade:"Classe energética",co2:"CO₂ por ano",saving:"Economia vs sliders-base",scenarios:"Cenários da demo ordenados por energia",try:"Simule seus cenários",tryhint:"Cole JSON como o exemplo e simule localmente pela API.",simulate:"Simular",limits:"Limites honestos: modelo transparente e simplificado para comparar opções, não uma auditoria energética. Não substitui engenheiros habilitados, certificação energética nem normas oficiais.",people:"pessoas",ok:"Simulação atualizada.",err:"JSON ou parâmetros inválidos."},
es:{title:"Laboratorio de Edificios",subtitle:"Banco de experimentos con edificios: desliza aislamiento, sombreado, ocupación y clima y proyecta energía y confort estimados — privado y sin conexión.",bench:"Banco de experimentos",benchhint:"Edificio de laboratorio fijo: 2.400 m². Las estimaciones se actualizan al deslizar; el mismo modelo transparente funciona en el CLI y la API.",insulation:"Aislamiento (0–10)",shading:"Sombreado (%)",occupancy:"Ocupación (personas)",climate:"Clima medio (°C)",projection:"Proyección",energy:"ENERGÍA ESTIMADA",comfort:"CONFORT TÉRMICO",grade:"Clase energética",co2:"CO₂ por año",saving:"Ahorro vs controles base",scenarios:"Escenarios de la demo ordenados por energía",try:"Simula tus escenarios",tryhint:"Pega JSON como el ejemplo y simula localmente mediante la API.",simulate:"Simular",limits:"Límites honestos: modelo transparente y simplificado para comparar opciones, no una auditoría energética. No sustituye a ingenieros habilitados, la certificación energética ni las normas oficiales.",people:"personas",ok:"Simulación actualizada.",err:"JSON o parámetros no válidos."}};
let lang=localStorage.getItem("ara1084-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const AREA=2400, BASE={ins:2,shade:10,occ:180,cli:27};
function model(ins,shade,occ,cli){
 const stress=Math.abs(cli-21)/10, density=Math.min(occ/AREA,0.3);
 const base=95+55*stress+90*density;
 const energy=base*(1-0.45*(1-Math.exp(-ins/3.5)))*(1-0.28*shade/100);
 let comfort=52+4.2*ins+0.22*shade-26*stress-40*density;
 comfort=Math.max(5,Math.min(98,comfort));
 const grade=energy<70?"A":energy<95?"B":energy<125?"C":"D";
 return {energy:energy,comfort:comfort,grade:grade,co2:energy*AREA*0.09/1000};}
function project(){
 const ins=+document.getElementById("ins").value, shade=+document.getElementById("shade").value,
 occ=+document.getElementById("occ").value, cli=+document.getElementById("cli").value;
 document.getElementById("o-ins").textContent=ins.toFixed(1);
 document.getElementById("o-shade").textContent=shade+"%";
 document.getElementById("o-occ").textContent=occ+" "+I18N[lang].people;
 document.getElementById("o-cli").textContent=cli+"°C";
 const r=model(ins,shade,occ,cli), b=model(BASE.ins,BASE.shade,BASE.occ,BASE.cli);
 document.getElementById("r-energy").textContent=r.energy.toFixed(0);
 document.getElementById("r-energybar").style.width=Math.min(100,r.energy/1.8)+"%";
 document.getElementById("r-comfort").textContent=r.comfort.toFixed(0);
 document.getElementById("r-comfortbar").style.width=r.comfort+"%";
 document.getElementById("r-grade").textContent=r.grade;
 document.getElementById("r-co2").textContent=r.co2.toFixed(1)+" t";
 document.getElementById("r-saving").textContent=((b.energy-r.energy)/b.energy*100).toFixed(1)+"%";}
function render(){
 document.getElementById("rows").innerHTML=data.results.map(r=>
  '<div class="row"><strong>'+r.name+'</strong><span>'+r.energy_kwh_m2_year.toFixed(1)+' kWh/m² · '+r.grade+' · '+r.comfort_pct.toFixed(0)+'%</span></div>').join("");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 project(); if(data)render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1084-lang",lang);apply();});
["ins","shade","occ","cli"].forEach(id=>document.getElementById(id).oninput=project);
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({scenarios:[{name:"My retrofit",area_m2:2400,insulation:8,shading:70,occupancy:180,climate_c:27}]},null,2);
apply();
</script></body></html>
`
