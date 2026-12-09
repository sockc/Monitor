package main

// Presentation-only refinements. Keep the existing theme, layout and API
// contracts, and override the previous cascade in one final layer.
const uiV020CSS = `
html{--m-cpu:#3b82f6;--m-memory:#a78bfa;--m-disk:#2bbfa4;--m-good:#159a73;--m-warn:#bd7927;--m-bad:#dc6276;--m-muted:#92a6bf;--m-grid:#31435a;--m-surface:#152337;--m-inset:#101d2e;--m-line:#2d4159;--m-text:#e7edf7;--m-accent:#7eb3ff;--m-focus:#73aaff}
html[data-theme=dark]{--m-good:#43caa1;--m-warn:#efb567;--m-bad:#ff8293;color-scheme:dark}
html[data-theme=light]{--m-cpu:#2563b6;--m-memory:#7950c5;--m-disk:#087f72;--m-good:#08765b;--m-warn:#976011;--m-bad:#b8324b;--m-muted:#52657e;--m-grid:#dbe4ef;--m-surface:#fff;--m-inset:#f4f7fb;--m-line:#dce5ef;--m-text:#1e3048;--m-accent:#255eaa;--m-focus:#2563b6;color-scheme:light}
html[data-theme=glass]{--m-cpu:#3566b9;--m-memory:#7852ad;--m-disk:#087f78;--m-good:#08765b;--m-warn:#976011;--m-bad:#b8324b;--m-muted:#52617a;--m-grid:#cbd2e2;--m-surface:#ffffffb8;--m-inset:#ffffff91;--m-line:#ffffffd8;--m-text:#27344e;--m-accent:#3c5797;--m-focus:#4169ad;color-scheme:light}
body{font-family:Inter,-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif!important;font-variant-numeric:tabular-nums}
[hidden]{display:none!important}
:where(button,a,input,select,textarea,canvas,[tabindex]):focus-visible{outline:2px solid var(--m-focus)!important;outline-offset:3px}
button:disabled{opacity:.55;cursor:not-allowed!important}
.ui-icon{width:18px;height:18px;flex-shrink:0;vertical-align:middle}
body>header .monitor-brand{display:flex;align-items:center;gap:8px;white-space:nowrap;letter-spacing:-.4px;font-size:19px!important;color:var(--m-text)!important}
.monitor-brand>.ui-icon{width:28px;height:28px;color:var(--m-accent)}
.monitor-brand small{color:var(--m-muted);font-size:8px;font-weight:650;letter-spacing:1px;margin-left:4px}
body>header .top-nav .nav-btn{display:inline-flex!important;align-items:center;justify-content:center;gap:6px;border-radius:8px!important;white-space:nowrap}
body>header .top-nav .nav-btn .ui-icon{width:15px;height:15px}
body>header .top-nav .nav-btn.selected{color:var(--m-accent)!important;background:var(--m-surface)!important}
body>header{border-bottom-color:var(--m-line)!important}
main .section-heading h1,#view-overview .dashboard-heading h1,#view-detail .detail-heading h1{font-size:clamp(18px,2vw,23px)!important;font-weight:720!important;letter-spacing:-.35px}
#view-overview .dashboard-heading .dashboard-updated{display:flex;align-items:center;gap:7px;min-width:0}
.overview-refresh{border:1px solid var(--m-line)!important;background:var(--m-inset)!important;color:var(--m-accent)!important;border-radius:8px!important;min-width:32px;min-height:32px;padding:3px 6px!important;font-size:20px!important;line-height:1!important}
.dashboard-updated[data-state=error] .refresh-dot{background:var(--m-bad)!important}
.dashboard-updated[data-state=error] #updated{color:var(--m-bad)!important}
#view-overview .summary-strip>div{border:1px solid var(--m-line)!important;border-radius:12px!important;background:var(--m-surface)!important}
#view-overview .summary-strip>div strong{color:var(--m-text)!important;font-size:clamp(19px,2vw,26px)!important;line-height:1.2}
#view-overview .summary-strip>div:nth-child(2) strong{color:var(--m-good)!important}
#view-overview .summary-strip>div:nth-child(3) strong{color:var(--m-bad)!important}
#view-overview .summary-strip>div:nth-child(4) strong{color:var(--m-warn)!important}
#view-overview .summary-strip small{color:var(--m-muted)!important}
#view-overview .overview-quick-filters{display:flex!important;gap:5px!important;min-width:0;flex-wrap:wrap}
#view-overview .overview-quick-filters button{min-height:32px!important;border-radius:8px!important;padding:5px 10px!important}
#view-overview .overview-quick-filters button.selected{color:var(--m-accent)!important;background:var(--m-surface)!important;box-shadow:inset 0 0 0 1px var(--m-accent)}
#view-overview .dashboard-toolbar-head #node-group,#view-overview #node-search{background:var(--m-inset)!important;border-color:var(--m-line)!important;color:var(--m-text)!important}
#view-overview .node-group-heading{border:0!important;border-bottom:1px solid var(--m-line)!important;border-radius:0!important;background:transparent!important;color:var(--m-text)!important;box-shadow:none!important;text-align:left!important;padding:8px 3px!important}
#view-overview .node-group-heading small{color:var(--m-muted)!important;font-weight:500}
#view-overview .server-grid .dashboard-node.glass-node{border:1px solid var(--m-line)!important;border-radius:14px!important;background:var(--m-surface)!important;box-shadow:0 2px 6px #101c3210!important;transition:border-color .15s,box-shadow .15s}
#view-overview .server-grid .dashboard-node.glass-node:hover{border-color:var(--m-accent)!important;box-shadow:0 4px 12px #20334a14!important}
#view-overview .server-grid .dashboard-node.glass-node .identity-text strong{font-size:14px!important;letter-spacing:-.15px;color:var(--m-text)!important}
#view-overview .glass-node .state-text{background:color-mix(in srgb,var(--m-good) 10%,transparent);color:var(--m-good)!important;border-radius:6px;padding:3px 6px;font-weight:650}
#view-overview .glass-node.node-warning .state-text{background:color-mix(in srgb,var(--m-warn) 12%,transparent);color:var(--m-warn)!important}
#view-overview .glass-node.node-offline .state-text{background:color-mix(in srgb,var(--m-bad) 10%,transparent);color:var(--m-bad)!important}
#view-overview .glass-node.node-pending .state-text{background:var(--m-inset);color:var(--m-muted)!important}
#view-overview .glass-node .metric-five{grid-template-columns:repeat(var(--metric-count,5),minmax(0,1fr))!important;gap:4px!important}
#view-overview .glass-node .five-metric strong{font-size:13px!important;font-weight:700!important;color:var(--m-text)!important}
#view-overview .glass-node .five-metric small{color:var(--m-muted)!important}
#view-overview .glass-node .five-track:not(.ghost){background:var(--m-grid)!important;height:5px!important}
#view-overview .glass-node .five-track:not(.ghost) i:not(.warm):not(.critical){background:var(--m-cpu)!important}
#view-overview .glass-node .five-metric:nth-child(2) .five-track i:not(.warm):not(.critical){background:var(--m-memory)!important}
#view-overview .glass-node .five-metric:nth-child(3) .five-track i:not(.warm):not(.critical){background:var(--m-disk)!important}
#view-overview .glass-node .compact-month,#view-overview .glass-node .quota-figures,#view-overview .glass-node .card-cumulative{border-top:1px solid var(--m-line);padding-top:7px;color:var(--m-muted)!important}
#view-overview .glass-node .card-alerts span{color:var(--m-warn)!important;background:color-mix(in srgb,var(--m-warn) 10%,transparent)!important;border-color:color-mix(in srgb,var(--m-warn) 26%,transparent)!important}
#view-overview .dashboard-empty,.event-empty{padding:32px 16px!important;text-align:center;border:1px dashed var(--m-line);border-radius:12px;color:var(--m-muted)!important}
#view-detail .detail-live{color:var(--m-muted)!important}
#view-detail .detail-live[data-state=online]{color:var(--m-good)!important}
#view-detail .detail-live[data-state=offline]{color:var(--m-bad)!important}
#view-detail .detail-metrics>div{background:var(--m-surface)!important;border:1px solid var(--m-line)!important;border-radius:12px!important;padding:14px!important}
#view-detail .detail-metrics strong{color:var(--m-text)!important;font-size:24px!important}
.detail-meter{height:5px;border-radius:6px;background:var(--m-grid);overflow:hidden;margin-top:8px}
.detail-meter i{display:block;height:100%;background:var(--m-cpu);border-radius:6px}
.detail-metric-memory .detail-meter i{background:var(--m-memory)}
.detail-metric-disk .detail-meter i{background:var(--m-disk)}
#view-detail .history-panel,#view-statistics .history-panel,#view-alerts .history-panel,#view-settings .settings-card{background:var(--m-surface)!important;border:1px solid var(--m-line)!important;border-radius:14px!important;box-shadow:0 2px 8px #101c320a!important}
#view-detail .history-panel h3,#view-statistics .history-panel h3,#view-alerts .history-panel h3,#view-settings .settings-card h3{font-size:15px!important;color:var(--m-text)!important;margin:0!important}
#view-detail .detail-data-grid>div,#view-settings .detail-data-grid>div,#view-detail .network-quality-kpis>div{background:var(--m-inset)!important;border-color:var(--m-line)!important;color:var(--m-text)!important}
#view-detail .detail-data-grid strong,#view-settings .detail-data-grid strong{color:var(--m-text)!important}
.chart-legend{display:flex;align-items:center;flex-wrap:wrap;gap:10px 15px;padding:6px 0;color:var(--m-muted);font-size:11px}
.chart-legend span{display:inline-flex;align-items:center;gap:5px}
.chart-legend span:before{content:"";width:13px;height:3px;border-radius:3px;background:var(--m-cpu)}
.chart-legend .legend-memory:before{background:var(--m-memory)}
.chart-legend .legend-disk:before{background:var(--m-disk)}
.chart-legend .legend-range:before{height:9px;background:color-mix(in srgb,var(--m-cpu) 22%,transparent);border:1px solid var(--m-cpu)}
#history-legend[data-metric=memory]{--m-cpu:var(--m-memory)}
#history-legend[data-metric=disk]{--m-cpu:var(--m-disk)}
#history-chart,#detail-chart{display:block;width:100%!important;max-width:100%;max-height:none!important;object-fit:fill!important;border-radius:8px;background:var(--m-inset)!important}
.chart-readout{background:var(--m-inset)!important;border:1px solid var(--m-line)!important;border-radius:8px!important;padding:8px 10px!important;color:var(--m-text)!important;line-height:1.55}
#traffic-bars .traffic-row{display:grid!important;grid-template-columns:minmax(90px,130px) minmax(0,1fr) minmax(60px,auto);align-items:center;gap:10px;color:var(--m-muted);padding:4px 0}
#traffic-bars .traffic-row strong{color:var(--m-text);text-align:right;font-size:12px}
.traffic-stack{height:8px;border-radius:8px;background:var(--m-grid);overflow:hidden;display:flex}
.traffic-stack i{display:block;height:100%;background:var(--m-cpu)}
.traffic-stack i+i{background:var(--m-memory)}
#view-alerts .event-item{border-color:var(--m-line)!important;background:var(--m-inset)!important;border-radius:10px!important}
#view-alerts .event-item .event-status{color:var(--m-bad)!important}
#view-alerts .event-item.recovered .event-status{color:var(--m-good)!important}
#view-settings .settings-menu .settings-tab{border-radius:10px!important}
#view-settings .settings-menu .settings-tab.selected{box-shadow:inset 3px 0 var(--m-accent)!important}
#view-settings .storage-section{display:flex;flex-direction:column;gap:12px;padding:16px!important;margin-bottom:12px!important}
.storage-status{font-size:11px;line-height:1.5;color:var(--m-muted);text-align:right}
.storage-status[data-state=ok]{color:var(--m-good)}
.storage-status[data-state=warning],.storage-status[data-state=error]{color:var(--m-warn);font-weight:650}
.storage-kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(125px,1fr));gap:8px}
.storage-kpi{background:var(--m-inset);border:1px solid var(--m-line);border-radius:11px;display:grid;gap:6px;padding:11px;min-width:0}
.storage-kpi small,.storage-kpi span{color:var(--m-muted);font-size:11px;overflow-wrap:anywhere}
.storage-kpi strong{font-size:20px;color:var(--m-text);overflow-wrap:anywhere}
.storage-budget-bars{display:grid;gap:10px}
.budget-row{display:grid;gap:5px;color:var(--m-muted);font-size:11px}
.budget-row>div:first-child{display:flex;justify-content:space-between;align-items:baseline;gap:8px;flex-wrap:wrap}
.budget-row strong{color:var(--m-text)}
.budget-track{height:7px;border-radius:8px;background:var(--m-grid);overflow:hidden;min-width:0}
.budget-track i{height:100%;display:block;background:var(--m-cpu);border-radius:8px}
.budget-track i.over{background:var(--m-warn)}
.storage-disclosure{border-top:1px solid var(--m-line);padding-top:8px}
.storage-disclosure summary{cursor:pointer;color:var(--m-accent);padding:8px 0;font-weight:650}
#storage-policy-form{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:11px;align-items:end}
#storage-policy-form .form-field{margin:0!important;min-width:0}
#storage-policy-form .form-field select,#storage-policy-form .form-field input{width:100%;min-width:0;box-sizing:border-box;min-height:40px!important}
.storage-mode-choices{grid-column:1/-1;display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}
.storage-mode-choices button{display:flex;flex-direction:column;align-items:flex-start;gap:5px;text-align:left;min-width:0;white-space:normal!important;border:1px solid var(--m-line)!important;border-radius:11px!important;padding:12px!important;background:var(--m-inset)!important;color:var(--m-text)!important}
.storage-mode-choices button.selected{border-color:var(--m-accent)!important;box-shadow:inset 0 0 0 1px var(--m-accent)!important}
.storage-mode-choices button strong{font-size:14px}
.storage-mode-choices button small,.storage-mode-choices button span{font-size:11px;color:var(--m-muted)}
.storage-mode-choices button.selected strong{color:var(--m-accent)}
#storage-global-limits{grid-column:1/-1;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.storage-policy-hint,.storage-save-row{grid-column:1/-1}
.storage-save-row{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.storage-save-row p{margin:0!important;font-size:12px;overflow-wrap:anywhere}
#storage-policy-status[data-state=ok]{color:var(--m-good)}
#storage-policy-status[data-state=error]{color:var(--m-bad)}
.storage-table-list{display:grid;gap:7px;color:var(--m-muted);font-size:12px}
.storage-table-row{display:grid;grid-template-columns:minmax(115px,1fr) minmax(50px,1.3fr) minmax(52px,auto) 42px;gap:9px;align-items:center;border-bottom:1px solid var(--m-line);padding:5px 0}
.storage-table-row>span{overflow-wrap:anywhere}
.storage-table-row>strong,.storage-table-row>small{text-align:right;white-space:nowrap}
.storage-table-row>strong{color:var(--m-text)}
.storage-daily-controls{display:flex;flex-wrap:wrap;gap:8px}
.storage-daily-controls select{flex:1 1 130px;min-width:0}
#storage-daily-list{color:var(--m-muted);max-height:420px;overflow:auto}
.daily-traffic-row{display:grid;grid-template-columns:1fr 1fr 1fr;gap:8px;padding:8px 0;border-bottom:1px solid var(--m-line)}
.daily-traffic-row span:not(:first-child){text-align:right}
@media(min-width:1050px){#view-overview .dashboard-heading h1{font-size:22px!important}#view-overview .summary-strip>div{min-height:64px!important}#view-overview .server-grid[data-layout=compact] .dashboard-node.glass-node{padding:12px!important}}
@media(max-width:779px){
 html[data-theme=glass] body:before{display:none}
 html[data-theme=glass] body{background-attachment:scroll!important}
 body>header .monitor-brand small{display:none}
 body>header .top-nav .nav-btn{min-height:40px!important;padding:7px 4px!important;font-size:12px!important}
 body>header .top-nav .nav-btn .ui-icon{width:15px;height:15px}
 #view-overview .dashboard-heading h1{font-size:18px!important}
 #view-overview .overview-quick-filters{gap:4px!important;grid-column:1/-1!important}
 #view-overview .overview-quick-filters button{padding:5px 7px!important;font-size:11px!important;min-height:32px!important}
 #view-overview .summary-strip>div{min-height:52px!important;padding:7px 3px!important}
 #view-overview .glass-node .five-metric strong{font-size:12px!important}
 #view-detail .detail-metrics>div{padding:10px!important}
 #view-detail .detail-metrics strong{font-size:19px!important}
 #view-settings .storage-section{padding:12px!important}
 .storage-kpis{grid-template-columns:repeat(2,minmax(0,1fr))}
 .storage-kpi{padding:9px;gap:4px}
 .storage-kpi strong{font-size:17px}
 .storage-mode-choices{gap:5px}
 .storage-mode-choices button{padding:9px 7px!important}
 .storage-table-row{grid-template-columns:minmax(95px,1fr) minmax(28px,.7fr) minmax(50px,auto) 36px;gap:6px;font-size:11px}
 #traffic-bars .traffic-row{grid-template-columns:minmax(85px,106px) minmax(0,1fr) auto;gap:6px;font-size:10px!important}
 #traffic-bars .traffic-row strong{font-size:11px}
}
@media(max-width:360px){.storage-mode-choices{grid-template-columns:1fr}.storage-mode-choices button{display:grid;grid-template-columns:auto 1fr auto;align-items:center;gap:7px}#storage-policy-form,#storage-global-limits{grid-template-columns:1fr}#view-overview .overview-quick-filters button{padding:4px 5px!important}.monitor-brand>.ui-icon{width:23px;height:23px}}
@media(prefers-reduced-motion:reduce){*,*::before,*::after{scroll-behavior:auto!important;transition:none!important;animation:none!important}}
`

const authV020CSS=`
:root{color-scheme:dark;font:15px/1.5 system-ui,-apple-system,"Segoe UI",sans-serif;background:#0e1726;color:#edf3fb}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;min-height:100dvh;display:grid;place-items:center;padding:20px;background:radial-gradient(ellipse at 20% 5%,#233c60 0%,transparent 55%),#0e1726}
.auth-card{width:min(100%,400px);background:#172438;border:1px solid #344960;border-radius:18px;padding:clamp(20px,5vw,32px);box-shadow:0 16px 48px #0003}
.auth-brand{display:flex;align-items:baseline;gap:9px;color:#90baff;font-size:20px;font-weight:700;letter-spacing:-.4px;margin-bottom:24px}
.auth-brand small{font-size:9px;letter-spacing:1.1px;color:#9badc5}
h1{font-size:23px;margin:0 0 20px;letter-spacing:-.5px}
form{display:grid;gap:14px}
label{display:grid;gap:5px;font-size:13px;color:#b8c8dd}
input,button{width:100%;min-height:44px;border:1px solid #405672;border-radius:9px;background:#0f1b2c;color:#edf3fb;padding:10px 12px;font:inherit}
input:focus-visible,button:focus-visible,a:focus-visible{outline:2px solid #8cb8ff;outline-offset:3px}
button{background:#377cce;border-color:#377cce;font-weight:650;cursor:pointer;margin-top:4px}
button:hover{background:#448cde}
p{font-size:13px;color:#aabbd1;margin:18px 0 0}
a{display:inline-block;color:#90baff;margin-top:18px}
@media(prefers-color-scheme:light){:root{color-scheme:light;color:#25364d;background:#eef3f9}body{background:radial-gradient(ellipse at 20% 5%,#dceafe 0%,transparent 55%),#eef3f9}.auth-card{background:#fff;border-color:#dbe4ef;box-shadow:0 14px 40px #35558213}.auth-brand,a{color:#245fa8}.auth-brand small,p,label{color:#516681}input{background:#f5f8fc;border-color:#cedaeb;color:#25364d}button{color:white}}
`
