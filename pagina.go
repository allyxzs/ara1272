package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1272 — Recruitment Panel</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -12%,#0b3d3a,transparent),radial-gradient(820px 520px at 112% 112%,#06302e,transparent),#04151a;color:#e6fff9}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(94,234,212,.25);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#b9f2e6;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2dd4bf,#14b8a6);color:#03211c}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#93cfc2;max-width:740px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,400px) 1fr;gap:18px;margin-top:22px}
@media(max-width:840px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(94,234,212,.2);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38)}
.donutwrap{display:flex;flex-wrap:wrap;gap:20px;align-items:center}
.donut{width:190px;height:190px;border-radius:50%;flex:none;display:grid;place-items:center;background:conic-gradient(#2dd4bf 0deg,#123c3a 0deg);box-shadow:0 0 42px rgba(45,212,191,.35)}
.donut .hole{width:138px;height:138px;border-radius:50%;background:#062026;display:grid;place-items:center;text-align:center}
.donut b{font-size:36px;display:block;line-height:1}.donut span{color:#7dd8c8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.05);border:1px solid rgba(94,234,212,.16);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block}.kpi span{color:#93cfc2;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.timebar{position:relative;height:34px;border-radius:12px;background:rgba(255,255,255,.08);margin:14px 0 6px;overflow:visible}
.timefill{height:100%;border-radius:12px;background:linear-gradient(90deg,#14b8a6,#2dd4bf);transition:width .6s}
.timemark{position:absolute;top:-6px;bottom:-6px;width:4px;border-radius:4px;background:#fbbf24;box-shadow:0 0 12px #fbbf24}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:14px 16px;border-radius:18px;background:rgba(255,255,255,.05);margin-top:10px;border:1px solid rgba(255,255,255,.08)}
.row .name{flex:1 1 200px;min-width:0}.row .name small{color:#93cfc2;display:block}
.bar{flex:2 1 180px;height:16px;border-radius:999px;background:rgba(255,255,255,.1);overflow:hidden}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#14b8a6,#5eead4)}
.bar i.late{background:linear-gradient(90deg,#f59e0b,#fbbf24)}.bar i.critical{background:linear-gradient(90deg,#f43f5e,#fb7185)}
.tag{border-radius:999px;padding:5px 12px;font-size:12px;font-weight:800;text-transform:uppercase;letter-spacing:.06em;background:rgba(45,212,191,.18);color:#5eead4}
.tag.late{background:rgba(251,191,36,.18);color:#fcd34d}.tag.critical{background:rgba(251,113,133,.2);color:#fda4af}
.dept{display:flex;flex-wrap:wrap;gap:10px;align-items:center;margin-top:10px}
.dept .name{flex:1 1 130px}.dept .bar{flex:3 1 160px}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(94,234,212,.3);background:#031114;color:#e6fff9;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#2dd4bf,#14b8a6);color:#03211c;cursor:pointer;margin-top:12px}
.note{color:#82b8ac;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1272</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="fillrate"></h2><div class="donutwrap">
<div class="donut" id="donut"><div class="hole"><div><b id="k-fill">–</b><span data-i18n="fillrate"></span></div></div></div>
<div class="kpis" style="flex:1 1 160px">
<div class="kpi"><span data-i18n="filled"></span><b id="k-filled">–</b></div>
<div class="kpi"><span data-i18n="open"></span><b id="k-open">–</b></div></div></div>
<p class="note" data-i18n="goalnote"></p></section>
<section class="card"><h2 data-i18n="avgdays"></h2>
<div class="kpis">
<div class="kpi"><span data-i18n="avgdays"></span><b id="k-avg">–</b></div>
<div class="kpi"><span data-i18n="targetdays"></span><b id="k-target">–</b></div>
<div class="kpi"><span data-i18n="delta"></span><b id="k-delta">–</b></div>
<div class="kpi"><span data-i18n="lateroles"></span><b id="k-late">–</b></div>
<div class="kpi"><span data-i18n="candidates"></span><b id="k-cand">–</b></div>
<div class="kpi"><span data-i18n="peropen"></span><b id="k-peropen">–</b></div></div>
<div class="timebar"><div class="timefill" id="timefill"></div><div class="timemark" id="timemark"></div></div>
<p class="note" data-i18n="timenote"></p>
<h2 data-i18n="departments"></h2><div id="depts"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="roles"></h2><div id="roles"></div></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Recruitment Panel",subtitle:"Openings, fill rate and time to hire versus target — a local, private dashboard of the hiring numbers you provide.",fillrate:"Fill rate",goalnote:"Goal progress is the share of all openings already filled. The ring fills toward 100%.",filled:"Filled",open:"Still open",avgdays:"Avg time to hire",targetdays:"Target",delta:"Vs target",lateroles:"Late roles",candidates:"Candidates",peropen:"Candidates / open role",timenote:"Bar: average time to hire. Amber mark: the weighted target.",departments:"Fill rate by department",roles:"Roles by urgency",try:"Build your panel",tryhint:"Paste JSON like the example ({\"roles\":[...]}) and build the panel locally.",run:"Build panel",limits:"Honest limits: a local panel of the numbers you supply. It does not replace an applicant tracking system (ATS) or an HR professional, and it makes no hiring decisions.",complete:"complete",ontrack:"on track",late:"late",critical:"critical",days:"days",vs:"vs target",ok:"Panel updated.",err:"Invalid JSON or roles."},
pt:{title:"Painel de Recrutamento",subtitle:"Vagas, taxa de preenchimento e tempo de contratação versus meta — painel local e privado dos números que você fornece.",fillrate:"Taxa de preenchimento",goalnote:"O progresso da meta é a parcela de todas as vagas já preenchidas. O anel enche até 100%.",filled:"Preenchidas",open:"Ainda abertas",avgdays:"Tempo médio de contratação",targetdays:"Meta",delta:"Versus a meta",lateroles:"Vagas atrasadas",candidates:"Candidatos",peropen:"Candidatos / vaga aberta",timenote:"Barra: tempo médio de contratação. Marca âmbar: a meta ponderada.",departments:"Preenchimento por departamento",roles:"Vagas por urgência",try:"Monte seu painel",tryhint:"Cole JSON como o exemplo ({\"roles\":[...]}) e monte o painel localmente.",run:"Montar painel",limits:"Limites honestos: painel local dos números que você fornece. Não substitui um sistema de recrutamento (ATS) nem um profissional de RH, e não toma decisões de contratação.",complete:"completa",ontrack:"no prazo",late:"atrasada",critical:"crítica",days:"dias",vs:"versus a meta",ok:"Painel atualizado.",err:"JSON ou vagas inválidos."},
es:{title:"Panel de Reclutamiento",subtitle:"Vacantes, tasa de cobertura y tiempo de contratación frente a la meta: un panel local y privado de los números que aportas.",fillrate:"Tasa de cobertura",goalnote:"El progreso de la meta es la parte de todas las vacantes ya cubiertas. El anillo se llena hasta el 100%.",filled:"Cubiertas",open:"Aún abiertas",avgdays:"Tiempo medio de contratación",targetdays:"Meta",delta:"Frente a la meta",lateroles:"Vacantes atrasadas",candidates:"Candidatos",peropen:"Candidatos / vacante abierta",timenote:"Barra: tiempo medio de contratación. Marca ámbar: la meta ponderada.",departments:"Cobertura por departamento",roles:"Vacantes por urgencia",try:"Crea tu panel",tryhint:"Pega JSON como el ejemplo ({\"roles\":[...]}) y crea el panel localmente.",run:"Crear panel",limits:"Límites honestos: panel local de los números que aportas. No sustituye a un sistema de seguimiento de candidatos (ATS) ni a un profesional de RR. HH., y no toma decisiones de contratación.",complete:"completa",ontrack:"en plazo",late:"atrasada",critical:"crítica",days:"días",vs:"frente a la meta",ok:"Panel actualizado.",err:"JSON o vacantes no válidos."}};
let lang=localStorage.getItem("ara1272-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-fill").textContent=d.fill_rate_pct.toFixed(1)+"%";
 document.getElementById("donut").style.background="conic-gradient(#2dd4bf "+(d.fill_rate_pct*3.6)+"deg,#123c3a 0deg)";
 document.getElementById("k-filled").textContent=d.total_filled+"/"+d.total_openings;
 document.getElementById("k-open").textContent=d.total_open;
 document.getElementById("k-avg").textContent=d.avg_days.toFixed(1)+" "+t.days;
 document.getElementById("k-target").textContent=d.target_days.toFixed(1)+" "+t.days;
 document.getElementById("k-delta").textContent=(d.days_delta>=0?"+":"")+d.days_delta.toFixed(1)+" "+t.days;
 document.getElementById("k-late").textContent=d.late_roles;
 document.getElementById("k-cand").textContent=d.total_candidates;
 document.getElementById("k-peropen").textContent=d.candidates_per_open.toFixed(1);
 const scale=Math.max(d.avg_days,d.target_days)*1.25||1;
 document.getElementById("timefill").style.width=(d.avg_days/scale*100)+"%";
 document.getElementById("timemark").style.left=(d.target_days/scale*100)+"%";
 document.getElementById("depts").innerHTML=d.departments.map(x=>'<div class="dept"><span class="name">'+x.department+'</span><span class="bar"><i style="width:'+x.fill_rate_pct+'%"></i></span><strong>'+x.filled+"/"+x.openings+" · "+x.fill_rate_pct.toFixed(0)+"%</strong></div>").join("");
 document.getElementById("roles").innerHTML=d.roles.map(r=>'<div class="row"><span class="name"><strong>'+r.title+'</strong><small>'+r.department+" · "+r.candidates+" "+t.candidates.toLowerCase()+'</small></span><span class="bar"><i class="'+r.status+'" style="width:'+r.fill_rate_pct+'%"></i></span><span>'+r.filled+"/"+r.openings+" · "+r.avg_days.toFixed(0)+" "+t.days+" "+t.vs+" "+r.target_days.toFixed(0)+'</span><span class="tag '+r.status+'">'+t[r.status]+"</span></div>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1272-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/panel",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"roles":[{"title":"Backend Engineer","department":"Engineering","openings":6,"filled":4,"target_days":35,"avg_days":41,"candidates":128}]},null,2);
apply();
</script></body></html>`
