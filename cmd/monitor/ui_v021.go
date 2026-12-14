package main

// Homepage-only final layer. Search is in the header, with no reserved row.
const uiV021CSS=`
body>header{position:sticky!important;top:0;z-index:50}
body>header .top-nav #nav-search-toggle{display:inline-flex!important;align-items:center;justify-content:center;flex:0 0 auto;min-width:36px;min-height:36px;padding:7px!important;border:0!important;border-radius:8px!important;color:var(--m-muted)!important;background:transparent!important}
body>header #nav-search-toggle[aria-expanded=true]{color:var(--m-accent)!important;background:var(--m-surface)!important}
.nav-search-panel{position:absolute;top:calc(100% + 7px);right:clamp(10px,4vw,72px);width:min(380px,calc(100vw - 24px));box-sizing:border-box;background:var(--m-surface);border:1px solid var(--m-line);border-radius:13px;box-shadow:0 8px 30px #18243d30;padding:10px;z-index:51;backdrop-filter:blur(16px)}
.nav-search-input{display:flex;align-items:center;gap:8px;color:var(--m-muted)}
.nav-search-input input{flex:1;min-width:0;width:100%;box-sizing:border-box;min-height:40px;border:1px solid var(--m-line);border-radius:8px;background:var(--m-inset)!important;color:var(--m-text)!important;padding:8px 10px;font-size:14px}
.nav-search-input button{flex:0 0 32px;min-height:34px;border:0!important;background:transparent!important;color:var(--m-muted)!important;font-size:21px!important;padding:0!important}
#nav-search-result{display:block;padding:5px 0 0 25px;color:var(--m-muted);font-size:11px}
#view-overview .dashboard-toolbar{display:flex!important;flex-direction:row!important;align-items:center!important;justify-content:space-between!important;gap:8px!important;margin:8px 0!important;padding:0!important;flex-wrap:wrap!important}
#view-overview .dashboard-toolbar-head{display:flex!important;flex:1 1 auto!important;justify-content:space-between!important;align-items:center!important;width:auto!important;gap:8px!important;flex-wrap:nowrap!important;min-width:0!important}
#view-overview .dashboard-toolbar-head .dashboard-toolbar-actions{display:flex!important;flex:0 0 auto!important;width:auto!important;gap:7px!important;align-items:center!important;flex-wrap:nowrap!important}
#view-overview .dashboard-toolbar-head .toolbar-label{white-space:nowrap;display:flex!important;gap:6px!important;align-items:baseline}
#view-overview .dashboard-toolbar-head #add-node{order:0!important}
#view-overview .overview-quick-filters{flex:0 0 auto;justify-content:flex-end;gap:4px!important;flex-wrap:nowrap!important}
#view-overview .summary-action{cursor:pointer}
#view-overview .summary-action[aria-pressed=true]{box-shadow:inset 0 0 0 1px var(--m-accent)!important}
.overview-network-strip{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px;margin:8px 0 10px}
.overview-network-strip>div{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:5px 9px;min-width:0;border:1px solid var(--m-line);border-radius:10px;background:var(--m-surface);padding:9px 12px;color:var(--m-muted);font-size:11px}
.overview-network-strip strong{font-size:15px;color:var(--m-text);font-variant-numeric:tabular-nums;white-space:nowrap}
.overview-network-strip>div:first-child strong{color:var(--m-cpu)}
.overview-network-strip>div:nth-child(2) strong{color:var(--m-disk)}
.overview-ratio-track{width:100%;height:4px;border-radius:8px;background:var(--m-grid);overflow:hidden}
.overview-ratio-track i{height:100%;display:block;background:var(--m-good);border-radius:8px}
#view-overview .server-grid[data-layout=cards] .dashboard-node.glass-node,#view-overview .server-grid[data-layout=compact] .dashboard-node.glass-node{text-align:left!important;padding:14px!important;gap:8px!important}
#view-overview .server-grid[data-layout=cards] .glass-node .card-identity,#view-overview .server-grid[data-layout=compact] .glass-node .card-identity{justify-content:flex-start!important;text-align:left!important;padding-right:36px;box-sizing:border-box;margin:0!important;min-height:34px!important}
#view-overview .glass-node .identity-text{max-width:none!important}
#view-overview .glass-node .home-resource{min-width:0;display:grid;gap:3px}
#view-overview .glass-node .home-resource .five-metric{align-items:flex-start!important}
#view-overview .glass-node .home-resource .five-track{width:100%!important}
#view-overview .glass-node .home-resource-cpu .five-track i:not(.warm):not(.critical){background:var(--m-cpu)!important}
#view-overview .glass-node .home-resource-memory .five-track i:not(.warm):not(.critical){background:var(--m-memory)!important}
#view-overview .glass-node .home-resource-disk .five-track i:not(.warm):not(.critical){background:var(--m-disk)!important}
#view-overview .glass-node .metric-five{margin:0!important;gap:10px!important}
#view-overview .home-sparkline{display:block;width:100%;height:18px;color:var(--m-cpu)}
#view-overview .home-resource-memory .home-sparkline{color:var(--m-memory)}
.home-trend-empty{font-size:9px;color:var(--m-muted);min-height:18px}
.home-speed{display:grid;grid-template-columns:1fr 1fr;gap:6px}
.home-speed>div{min-width:0;background:var(--m-inset);border:1px solid var(--m-line);border-radius:8px;padding:7px 8px;display:flex;align-items:center;justify-content:space-between;gap:4px}
.home-speed small{font-size:10px;color:var(--m-cpu);white-space:nowrap}
.home-speed>div+div small{color:var(--m-disk)}
.home-speed strong{font-size:12px;color:var(--m-text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
#view-overview .glass-node .card-plan{margin:0!important;justify-content:space-between!important;min-height:20px!important}
#view-overview .glass-node .card-cumulative{margin:0!important}
#view-overview .glass-node .card-alerts{margin:0!important}
#view-overview .glass-node .card-quota,#view-overview .glass-node .compact-month{margin:0!important}
#view-overview .server-grid[data-layout=compact] .dashboard-node.glass-node{padding:10px!important;gap:6px!important}
#view-overview .server-grid[data-layout=compact] .home-speed>div{padding:4px 5px}
#view-overview .server-grid[data-layout=compact] .home-speed strong{font-size:11px}
#view-overview .server-grid[data-layout=list] .glass-node .card-identity{justify-content:flex-start!important;text-align:left!important}
.home-pref{display:flex;align-items:center;gap:9px;font-size:13px;color:var(--m-text);padding:5px}
.home-pref input{width:16px;height:16px;accent-color:var(--m-accent)}
@media(min-width:1050px){
 #view-overview .server-grid[data-layout=cards]{grid-template-columns:repeat(auto-fill,minmax(278px,1fr))!important}
 #view-overview .server-grid[data-layout=compact]{grid-template-columns:repeat(auto-fill,minmax(225px,1fr))!important}
}
@media(max-width:779px){
 body>header .top-nav #nav-search-toggle{min-width:32px;min-height:40px}
 #view-overview .dashboard-toolbar{gap:6px!important}
 #view-overview .dashboard-toolbar-head{flex:1 1 100%!important}
 #view-overview .overview-quick-filters{flex:1 1 100%;justify-content:space-between}
 #view-overview .overview-quick-filters button{flex:1 1 auto;min-width:0;padding:5px 3px!important}
 .overview-network-strip{grid-template-columns:repeat(2,minmax(0,1fr));gap:5px;margin:5px 0 8px}
 .overview-network-strip>div{padding:6px 7px;gap:3px;font-size:10px}
 .overview-network-strip strong{font-size:12px}
 #view-overview .server-grid[data-layout=compact] .dashboard-node.glass-node{padding:10px!important}
 #view-overview .server-grid[data-layout=cards] .dashboard-node.glass-node{padding:12px!important}
}
@media(min-width:540px) and (max-width:779px){#view-overview .server-grid[data-layout=compact]{grid-template-columns:repeat(2,minmax(0,1fr))!important}}
#view-settings .node-editor-head,#view-settings .node-edit-row{grid-template-columns:minmax(145px,1.25fr) minmax(120px,1fr) minmax(110px,1fr) minmax(58px,.45fr) minmax(180px,1.35fr)}
#view-settings #node-cost-summary{grid-template-columns:repeat(auto-fit,minmax(140px,1fr))!important}
#node-cost-summary .field-hint{grid-column:1/-1}
#view-settings #management-form input[type=checkbox]{width:16px;height:16px;accent-color:var(--m-accent)}
@media(max-width:1380px){#view-settings .node-edit-row{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:720px){#view-settings .node-edit-row{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:420px){#view-settings .node-edit-row{grid-template-columns:1fr}}
#upgrade-roster .upgrade-node-row{display:flex;align-items:center;gap:8px;min-width:0;padding:8px;border:1px solid var(--m-line);border-radius:8px}
#upgrade-roster .upgrade-node-row input{flex:0 0 16px;width:16px;height:16px;accent-color:var(--m-accent)}
#upgrade-roster .upgrade-node-row span{display:grid;gap:3px;min-width:0;overflow-wrap:anywhere}
#upgrade-roster .upgrade-node-row small{color:var(--m-muted)}
#view-settings #upgrade-roster{grid-template-columns:repeat(auto-fit,minmax(min(100%,210px),1fr))!important}
.web-backup-list{display:grid;gap:8px;margin-top:10px}
.web-backup-row{display:flex;align-items:center;justify-content:space-between;gap:8px;border:1px solid var(--m-line);border-radius:8px;padding:8px;min-width:0;flex-wrap:wrap}
.web-backup-row>div:first-child{min-width:0;flex:1 1 180px;display:grid;gap:4px;overflow-wrap:anywhere}
.web-backup-digest{font-family:monospace;font-size:10px;color:var(--m-muted);overflow-wrap:anywhere}
.web-backup-actions{display:flex;gap:5px;flex-wrap:wrap}
/* V0.9.22.1: status and both controls participate in the same flex flow.
   Wrap the whole action group on truly narrow cards, never overlay text. */
#view-overview .server-grid .dashboard-node.glass-node .card-identity{
 display:flex!important;align-items:center!important;justify-content:space-between!important;flex-wrap:wrap!important;
 padding:0!important;gap:6px 8px!important;width:100%;box-sizing:border-box;min-width:0;text-align:left!important
}
#view-overview .glass-node .card-identity-main{display:flex;align-items:center;gap:6px;min-width:0;flex:1 1 100px;overflow:hidden}
#view-overview .glass-node .card-identity-main .identity-text{flex:1 1 0;min-width:0;max-width:none!important;overflow:hidden;align-items:flex-start!important;text-align:left!important}
#view-overview .glass-node .card-identity-main .identity-text strong,#view-overview .glass-node .card-identity-main .identity-text small{display:block;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
#view-overview .glass-node .card-identity-actions{display:flex;align-items:center;justify-content:flex-end;flex:0 0 auto;gap:5px;margin-left:auto;white-space:nowrap}
#view-overview .server-grid .dashboard-node.glass-node .card-identity-actions .state-text{flex:0 0 auto!important;margin:0!important;white-space:nowrap!important;position:static!important;line-height:1.25}
#view-overview .server-grid .dashboard-node.glass-node .card-identity-actions button{
 position:static!important;inset:auto!important;transform:none!important;float:none!important;flex:0 0 26px!important;
 width:26px!important;height:26px!important;min-width:26px!important;min-height:26px!important;max-width:26px!important;box-sizing:border-box;
 padding:0!important;margin:0!important;display:grid!important;place-items:center!important;line-height:1!important
}
#view-overview .glass-node .card-identity-actions .node-info-trigger{font-size:14px!important}
#view-overview .glass-node .card-alerts span{max-width:100%;overflow-wrap:anywhere;box-sizing:border-box}
@media(max-width:779px){
 #view-overview .server-grid .dashboard-node.glass-node .card-identity-actions button{flex-basis:28px!important;width:28px!important;min-width:28px!important;max-width:28px!important;height:28px!important;min-height:28px!important}
}
/* Boot statistics: independent optional field, never alters status controls. */
#view-overview .glass-node .boot-card-line{display:flex;justify-content:space-between;align-items:baseline;gap:4px 8px;flex-wrap:wrap;min-width:0;font-size:11px;color:var(--m-muted);text-align:left}
#view-overview .glass-node .boot-card-line strong{font-size:11px;color:var(--m-ink,var(--node-ink));font-weight:650;min-width:0;overflow-wrap:anywhere}
.boot-stability-panel,.boot-stability-content{min-width:0;overflow-wrap:anywhere}
.boot-stability-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,145px),1fr));gap:8px;margin:8px 0}
.boot-stability-grid>div{display:grid;align-content:start;gap:4px;min-width:0;padding:10px;border:1px solid var(--m-line);border-radius:9px}
.boot-stability-grid small,.boot-stability-row small{color:var(--m-muted);font-size:11px}
.boot-stability-grid strong{font-size:16px;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
.boot-stability-disclosure{margin-top:10px;padding:9px 0;border-top:1px solid var(--m-line);min-width:0}
.boot-stability-disclosure summary{cursor:pointer;font-weight:650;font-size:13px;overflow-wrap:anywhere}
.boot-stability-content h4{font-size:13px;margin:12px 0 6px}
.boot-stability-row{display:flex;align-items:baseline;justify-content:space-between;gap:6px 12px;flex-wrap:wrap;padding:7px 0;border-bottom:1px solid var(--m-line);min-width:0}
.boot-stability-row>div{display:grid;gap:3px;flex:1 1 160px;min-width:0}
.boot-stability-row>span{font-size:12px;font-variant-numeric:tabular-nums;overflow-wrap:anywhere;min-width:0}

/* V0.9.24 content-driven card density and direct node editor. */
#view-overview .server-grid{align-items:start!important;gap:9px!important}
#view-overview .server-grid .dashboard-node.glass-node{align-self:start!important;height:auto!important;min-height:0!important;justify-content:flex-start!important;box-sizing:border-box}
#view-overview .server-grid[data-layout=cards] .dashboard-node.glass-node{padding:10px!important;gap:5px!important}
#view-overview .server-grid[data-layout=compact] .dashboard-node.glass-node{padding:9px!important;gap:4px!important}
#view-overview .server-grid[data-layout=list] .dashboard-node.glass-node{padding:8px 10px!important;gap:4px!important}
#view-overview .server-grid .dashboard-node.glass-node .card-identity{min-height:0!important;margin:0!important;gap:4px 6px!important}
#view-overview .glass-node .card-identity-main .identity-text{gap:2px}
#view-overview .glass-node .metric-five{margin:0!important;gap:7px!important}
#view-overview .server-grid[data-layout=compact] .glass-node .metric-five{gap:5px!important;margin:0!important}
#view-overview .glass-node .home-resource{gap:2px}
#view-overview .glass-node .five-metric{gap:3px!important}
#view-overview .home-sparkline{height:12px}
#view-overview .home-trend-empty{min-height:0;line-height:12px}
#view-overview .glass-node .home-speed{gap:5px}
#view-overview .glass-node .home-speed>div{padding:4px 6px;min-height:0;box-sizing:border-box}
#view-overview .glass-node .card-cumulative{min-height:0!important;padding:4px 6px!important;margin:0!important;gap:4px!important}
#view-overview .glass-node .card-cumulative>span{flex-wrap:wrap;justify-content:flex-start;gap:2px 4px;white-space:normal}
#view-overview .glass-node .card-cumulative b{overflow-wrap:anywhere}
#view-overview .glass-node .card-network-meta{display:flex;align-items:center;flex-wrap:wrap;gap:4px 8px;min-width:0}
#view-overview .glass-node .capability-tags{justify-content:flex-start;min-height:0!important;margin:0!important;gap:3px;flex:0 1 auto}
#view-overview .glass-node .plan-tag{padding:3px 5px;line-height:1.25}
#view-overview .glass-node .card-network-meta .compact-month{flex:1 1 130px;border-top:0;padding:0!important;gap:5px}
#view-overview .glass-node .card-network-meta .card-quota{flex:1 1 100%;min-width:0}
#view-overview .glass-node .card-quota{gap:3px;margin:0!important}
#view-overview .glass-node .compact-month{padding-top:4px!important;gap:5px;min-width:0;flex-wrap:wrap}
#view-overview .glass-node .compact-quota{margin:0!important}
#view-overview .glass-node .quota-figures{padding-top:3px}
#view-overview .glass-node .card-plan{min-height:0!important;margin:0!important;gap:3px 6px}
#view-overview .glass-node .node-boot-line{margin:0!important;padding-top:4px!important;gap:2px 6px;line-height:1.35}
#view-overview .glass-node .node-boot-line,#view-overview .glass-node .node-boot-line time{font-size:11px}
#view-overview .glass-node .boot-card-line{gap:2px 6px}
#view-overview .glass-node .router-meta{margin:0!important}
#view-overview .server-grid .dashboard-node.glass-node .card-alerts{justify-content:flex-start;margin:0!important;gap:3px}
#view-overview .glass-node .node-list-summary{padding-left:0;white-space:normal;overflow-wrap:anywhere}
#view-settings .node-editor-head,#view-settings .node-edit-row{grid-template-columns:minmax(120px,1fr) minmax(110px,1fr) minmax(100px,1fr) 72px minmax(250px,1.45fr)!important}
#view-settings .node-edit-row{gap:7px!important;padding:8px!important;align-items:center!important}
#view-settings .node-edit-row input{padding:6px 8px!important;min-height:34px}
#view-settings .node-edit-row .node-edit-actions{display:flex!important;justify-content:flex-start;gap:5px!important;align-items:center;flex-wrap:wrap}
#view-settings .node-edit-row .node-edit-actions button{font-size:12px;min-height:34px;padding:6px 9px;white-space:nowrap}
#view-settings .node-edit-row .node-edit-actions .danger-btn{margin-left:auto}
#view-settings .node-edit-row[data-dirty=true] [data-node-action=save]::after{content:" · 未保存";font-size:10px}
#view-settings .node-edit-row .node-edit-mobile-label{color:var(--m-muted)}
#view-settings .node-edit-row .row-feedback:empty{display:none!important}
@media(max-width:1380px){
 #view-settings .node-edit-row{grid-template-columns:minmax(0,1fr) minmax(0,1fr) 72px!important}
 #view-settings .node-edit-row .edit-node-identity,#view-settings .node-edit-row .node-edit-actions,#view-settings .node-edit-row .row-feedback{grid-column:1/-1!important}
 #view-settings .node-edit-row .node-edit-mobile-label{display:block}
 #view-settings .node-edit-row .node-edit-actions .danger-btn{margin-left:0}
}
@media(max-width:779px){
 #view-overview .server-grid .dashboard-node.glass-node .card-identity-actions button{flex-basis:32px!important;width:32px!important;min-width:32px!important;max-width:32px!important;height:32px!important;min-height:32px!important}
 #view-settings .node-edit-row{grid-template-columns:minmax(0,1fr) 72px!important}
 #view-settings .node-edit-row .edit-node-identity{grid-column:1/-1!important}
 #view-settings .node-edit-row label:has(.row-display){grid-column:1/-1!important}
 #view-settings .node-edit-row label:has(.row-location){grid-column:1!important}
 #view-settings .node-edit-row label:has(.row-sort){grid-column:2!important}
 #view-settings .node-edit-row .node-edit-actions{display:grid!important;grid-template-columns:repeat(2,minmax(0,1fr));gap:6px!important}
 #view-settings .node-edit-row .node-edit-actions button{min-height:40px;margin:0!important}
 #view-settings .node-edit-row input{min-height:38px}
}

/* RC2: common visual language for management, detail, history and alerts.
   Scope to existing dashboard controls; never change hidden/disabled states. */
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.field-hint,.form-field,.storage-status){color:var(--m-muted)!important}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) .form-field>span:first-child{color:var(--m-text)}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.form-field input:not([type=checkbox]):not([type=radio]),.form-field select,.form-field textarea){
 background:var(--m-inset)!important;color:var(--m-text)!important;border:1px solid var(--m-line)!important;border-radius:8px!important;box-sizing:border-box;min-width:0
}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.primary-btn,.subtle-btn,.danger-btn){
 border-radius:8px!important;box-shadow:none!important;min-height:34px;line-height:1.35
}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) .primary-btn{
 background:color-mix(in srgb,var(--m-accent) 13%,var(--m-surface))!important;color:var(--m-accent)!important;border:1px solid var(--m-accent)!important;font-weight:650
}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) .subtle-btn{
 background:var(--m-inset)!important;color:var(--m-text)!important;border:1px solid var(--m-line)!important
}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) .danger-btn{
 background:transparent!important;color:var(--m-bad)!important;border:1px solid color-mix(in srgb,var(--m-bad) 55%,var(--m-line))!important
}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.primary-btn,.subtle-btn,.danger-btn):not(:disabled):hover{border-color:var(--m-accent)!important}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) .danger-btn:not(:disabled):hover{border-color:var(--m-bad)!important;background:color-mix(in srgb,var(--m-bad) 8%,transparent)!important}
main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.primary-btn,.subtle-btn,.danger-btn):disabled{opacity:.55;cursor:not-allowed}
#view-settings .settings-card,#view-settings .settings-card:has(.node-editor-list),#view-detail .history-panel,#view-statistics .history-panel,#view-alerts .history-panel{padding:12px!important;min-width:0;box-sizing:border-box}
#view-settings .settings-card-heading{gap:8px;align-items:center;flex-wrap:wrap}
#view-settings .settings-card-heading h3{line-height:1.35}
#view-settings .storage-section{padding:12px!important;gap:9px;margin-bottom:9px!important}
#view-settings .storage-kpi{padding:9px;gap:4px}
#view-settings .settings-tab{color:var(--m-muted)!important;min-width:0}
#view-settings .settings-tab.selected{color:var(--m-accent)!important;background:var(--m-inset)!important}
#view-detail .detail-tab{color:var(--m-muted)!important}
#view-detail .detail-tab.selected{color:var(--m-accent)!important;background:var(--m-inset)!important}
#view-detail .detail-metrics>div{padding:10px!important;min-width:0}
#view-detail .detail-metrics strong{font-variant-numeric:tabular-nums}
#view-alerts .event-item{padding:9px 10px!important;min-width:0}
#view-alerts .event-item :is(small,time){color:var(--m-muted)!important;overflow-wrap:anywhere}
#view-settings .node-edit-row{background:var(--m-inset)!important;border-color:var(--m-line)!important}
#view-settings .node-edit-row input{background:var(--m-surface)!important;border-color:var(--m-line)!important;color:var(--m-text)!important}
#view-settings .node-edit-row input::placeholder{color:var(--m-muted);opacity:1}
#view-settings .edit-node-label small{color:var(--m-muted)!important}
#view-settings .row-feedback[data-result=success]{color:var(--m-good)!important}
#view-settings .row-feedback[data-result=error]{color:var(--m-bad)!important}
#view-settings .storage-status[data-state=ok]{color:var(--m-good)!important}
#view-settings .storage-status[data-state=warning]{color:var(--m-warn)!important}
#view-settings .storage-status[data-state=error]{color:var(--m-bad)!important}
@media(max-width:779px){
 main :is(#view-settings,#view-detail,#view-statistics,#view-alerts) :is(.primary-btn,.subtle-btn,.danger-btn){min-height:40px}
 #view-settings .settings-card,#view-settings .settings-card:has(.node-editor-list),#view-detail .history-panel,#view-statistics .history-panel,#view-alerts .history-panel{padding:10px!important}
 #view-settings .storage-section{padding:10px!important}
 #view-detail .detail-metrics>div{padding:8px!important}
}

/* RC3: quick-info and network detail share theme tokens and compact spacing. */
#view-overview .node-quick-info{
 padding:10px 12px!important;border:1px solid var(--m-line)!important;border-radius:12px!important;
 background:var(--m-surface)!important;color:var(--m-text)!important;
 max-height:calc(100vh - 20px);max-height:calc(100dvh - 20px);overscroll-behavior:contain
}
#view-overview .node-quick-info .node-info-heading{align-items:center;gap:8px;padding-bottom:6px;border-bottom-color:var(--m-line)!important}
#view-overview .node-quick-info .node-info-heading>div{gap:2px}
#view-overview .node-quick-info .node-info-heading strong,#view-overview .node-quick-info dd{color:var(--m-text)!important}
#view-overview .node-quick-info .node-info-heading small,#view-overview .node-quick-info dt,#view-overview .node-quick-info .node-info-foot{color:var(--m-muted)!important}
#view-overview .node-quick-info .node-info-close{width:30px;height:30px;flex:0 0 30px;border:1px solid var(--m-line);background:var(--m-inset)!important;color:var(--m-text)!important}
#view-overview .node-quick-info .node-info-grid{margin:5px 0 4px}
#view-overview .node-quick-info .info-line{padding:4px 0;gap:6px;border-bottom-color:var(--m-line)!important}
#view-overview .node-quick-info dt{flex:0 1 44%;min-width:0;overflow-wrap:anywhere}
#view-overview .node-quick-info dd{flex:1 1 56%;font-variant-numeric:tabular-nums}
#view-overview .node-quick-info .node-info-foot{margin:5px 0 0;line-height:1.45}
#view-detail #detail-network .panel-title{gap:6px 10px;align-items:center;flex-wrap:wrap;min-width:0}
#view-detail #detail-network .panel-title>div{min-width:0}
#view-detail #detail-network .panel-title p{color:var(--m-muted)!important;margin:3px 0 0!important;font-size:11px;line-height:1.4}
#view-detail #detail-network .network-quality-kpis{gap:6px!important;margin:6px 0!important}
#view-detail #detail-network .network-quality-kpis>div{padding:8px!important;gap:3px!important;min-width:0;border-radius:8px}
#view-detail #detail-network .network-quality-kpis small{color:var(--m-muted)!important}
#view-detail #detail-network .network-quality-kpis strong{color:var(--m-text)!important;font-size:clamp(13px,1.5vw,18px)!important;line-height:1.3}
#view-detail #detail-network #uptime-windows{grid-template-columns:repeat(3,minmax(0,1fr));font-variant-numeric:tabular-nums}
#view-detail #detail-network .field-hint{margin:5px 0!important;line-height:1.5;font-size:11px}
#view-detail .boot-stability-panel .boot-stability-grid{grid-template-columns:repeat(3,minmax(0,1fr));gap:6px;margin:6px 0}
#view-detail .boot-stability-panel .boot-stability-grid>div{padding:7px 8px;gap:3px;background:var(--m-inset);border-radius:8px}
#view-detail .boot-stability-panel .boot-stability-grid strong{color:var(--m-text);font-size:15px;line-height:1.3}
#view-detail .boot-stability-panel .boot-stability-disclosure{margin-top:5px;padding:0;border-top:1px solid var(--m-line)}
#view-detail .boot-stability-panel .boot-stability-disclosure summary{padding:8px 2px;color:var(--m-text);line-height:1.4}
#view-detail .boot-stability-panel .boot-stability-disclosure[open] summary{color:var(--m-accent)}
#view-detail .boot-stability-panel .boot-stability-content h4{margin:7px 0 4px;color:var(--m-text)}
#view-detail .boot-stability-panel .boot-stability-row{padding:5px 0;gap:4px 8px}
#view-detail .boot-stability-panel .boot-stability-row>div{gap:2px}
#view-detail .boot-stability-panel .boot-stability-row>span{color:var(--m-text)}
@media(max-width:779px){
 #view-overview .node-quick-info .node-info-close{width:40px;height:40px;flex-basis:40px}
 #view-overview .node-quick-info .info-line{padding:6px 0}
 #view-detail .boot-stability-panel .boot-stability-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
 #view-detail #detail-network #uptime-windows{grid-template-columns:repeat(2,minmax(0,1fr))!important}
 #view-detail .boot-stability-panel .boot-stability-disclosure summary{padding:11px 2px}
}

/* V0.9.25: resource values inside a fixed full-width track. */
#view-overview .server-grid .glass-node .resource-stack{display:grid!important;grid-template-columns:minmax(0,1fr)!important;gap:4px!important}
#view-overview .glass-node .home-resource-bar{position:relative;isolation:isolate;display:flex;align-items:center;justify-content:space-between;gap:4px;min-width:0;min-height:24px;padding:3px 7px;box-sizing:border-box;border-radius:6px;overflow:hidden;background:var(--m-inset);color:var(--m-text);font-size:12px;line-height:1.3}
#view-overview .glass-node .home-resource-bar i{position:absolute;inset:0 auto 0 0;z-index:-1;opacity:.36;border-radius:6px;background:var(--m-cpu)}
#view-overview .glass-node .home-resource-memory .home-resource-bar i{background:var(--m-memory)}
#view-overview .glass-node .home-resource-disk .home-resource-bar i{background:var(--m-disk)}
#view-overview .glass-node .home-resource-bar.warm i{background:#e8a044}
#view-overview .glass-node .home-resource-bar.critical i{background:#e35b61}
#view-overview .glass-node .home-resource-bar span{flex:none;white-space:nowrap}
#view-overview .glass-node .home-resource-bar b{min-width:0;text-align:right;font-size:inherit;font-variant-numeric:tabular-nums;overflow-wrap:anywhere}
#view-overview .glass-node .resource-stack .home-resource{gap:1px}
#view-overview .glass-node .resource-stack .home-sparkline{height:9px}
#view-overview .server-grid[data-layout=compact] .glass-node .home-resource-bar{min-height:21px;font-size:11px;padding:2px 5px}

/* V0.9.25: small vertical install menu anchored to the current button. */
.add-node-anchor{position:relative;flex:none;display:inline-flex}
.add-menu{position:absolute;right:0;top:calc(100% + 5px);z-index:45;width:184px;max-width:calc(100vw - 24px);padding:4px;border:1px solid var(--m-line);background:var(--m-surface);color:var(--m-text);border-radius:9px;box-shadow:0 8px 24px #0003;box-sizing:border-box}
.add-menu[hidden],.add-menu textarea[hidden],.add-menu button[hidden],.add-copy-feedback[hidden]{display:none!important}
.add-menu button{display:flex!important;align-items:center;justify-content:space-between;width:100%;min-height:36px;padding:6px 10px!important;border:0!important;background:transparent!important;color:var(--m-text)!important;border-radius:5px;text-align:left;font-size:13px}
.add-menu button:hover,.add-menu button:focus-visible{background:var(--m-inset)!important}
.add-menu button span{color:var(--m-muted)}
.add-menu textarea{width:100%;box-sizing:border-box;font-size:10px}
.add-copy-feedback{position:fixed;bottom:20px;left:50%;transform:translateX(-50%);z-index:70;max-width:90vw;padding:8px 12px;background:var(--m-surface);color:var(--m-text);border:1px solid var(--m-line);border-radius:8px;font-size:13px;box-shadow:0 4px 20px #0003}

/* Compact node summaries; edit fields only on demand. */
#view-settings .row-edit-fields[hidden],#view-settings .row-edit-controls button[hidden]{display:none!important}
#view-settings .node-editor-head,#view-settings .node-edit-row{grid-template-columns:minmax(0,1.4fr) minmax(90px,.8fr) minmax(0,1.4fr)!important}
#view-settings .node-edit-row>.edit-node-identity{grid-column:1!important;grid-row:1!important;min-width:0}
#view-settings .row-location-preview{grid-column:2;grid-row:1;min-width:0;color:var(--m-muted);font-size:12px;overflow-wrap:anywhere}
#view-settings .node-edit-row>.node-edit-actions{grid-column:3!important;grid-row:1!important;justify-content:flex-end!important}
#view-settings .row-edit-fields{grid-column:1/-1!important;grid-row:2;display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1fr) 72px;align-items:end;gap:6px}
#view-settings .row-edit-fields .node-edit-mobile-label{display:block}
#view-settings .row-edit-controls{grid-column:1/-1;display:flex;justify-content:flex-end;gap:6px}
#view-settings .node-edit-row>.row-feedback{grid-column:1/-1!important}
@media(max-width:780px){
 #view-settings .node-edit-row{grid-template-columns:minmax(0,1fr) auto!important}
 #view-settings .node-edit-row>.edit-node-identity{grid-column:1/-1!important}
 #view-settings .row-location-preview{grid-column:1/-1;grid-row:2}
 #view-settings .node-edit-row>.node-edit-actions{grid-column:1/-1!important;grid-row:3!important;display:flex!important;justify-content:flex-start!important;flex-wrap:wrap}
 #view-settings .node-edit-row>.row-edit-fields{grid-row:4;grid-template-columns:minmax(0,1fr) 72px}
 #view-settings .row-edit-fields label:has(.row-display){grid-column:1/-1}
 #view-settings .row-edit-fields label:has(.row-location){grid-column:1}
 #view-settings .row-edit-fields label:has(.row-sort){grid-column:2}
}

/* Native dialog: detailed settings never scroll the node list away. */
#view-settings .metadata-dialog{box-sizing:border-box;width:min(760px,calc(100vw - 24px));max-width:calc(100vw - 24px);max-height:calc(100dvh - 32px);padding:0;border:1px solid var(--m-line);border-radius:13px;background:var(--m-surface);color:var(--m-text);overflow:auto;box-shadow:0 16px 50px #0005}
#view-settings .metadata-dialog::backdrop{background:#0007}
#view-settings .metadata-dialog .settings-card{margin:0!important;border:0!important;box-shadow:none!important}
#view-settings .metadata-dialog:not([open]){display:none!important}

/* V0.9.26: one filter/count strip, toolbar traffic, isolated full-width resource rows. */
#view-overview .server-grid .glass-node>.resource-stack{display:flex!important;flex-direction:column!important;align-items:stretch!important;align-self:stretch!important;gap:4px!important;width:100%!important;min-width:0!important;margin:0!important;box-sizing:border-box}
#view-overview .server-grid .glass-node>.resource-stack>.home-resource{display:flex!important;flex-direction:column!important;align-items:stretch!important;width:100%!important;min-width:0!important;gap:1px}
#view-overview .server-grid .glass-node .home-resource-bar{width:100%!important;min-width:0;min-height:24px;height:auto;flex:none;box-sizing:border-box}
#view-overview .glass-node .home-resource-bar b{display:flex;justify-content:flex-end;align-items:center;flex-wrap:wrap;gap:0 6px;min-width:0;line-height:1.3;overflow-wrap:normal;word-break:normal}
#view-overview .glass-node .home-resource-bar .resource-label,#view-overview .glass-node .home-resource-bar .resource-percent{white-space:nowrap;flex:none}
#view-overview .glass-node .home-resource-bar .resource-quantity{white-space:nowrap;min-width:0;max-width:100%;overflow:hidden;text-overflow:ellipsis}
#view-overview .server-grid[data-layout=compact] .glass-node .home-resource-bar{min-height:22px}
#view-overview .overview-headline .summary-strip{display:grid!important;grid-template-columns:repeat(4,minmax(0,1fr))!important;gap:5px!important;margin:0!important}
#view-overview .overview-headline .summary-strip>div{min-height:34px!important;padding:5px 8px!important;justify-content:center;gap:4px!important;border-radius:8px!important}
#view-overview .overview-headline .summary-strip .summary-icon{display:none!important}
#view-overview .overview-headline .summary-strip>div>div{display:flex!important;align-items:center;justify-content:center;gap:6px!important}
#view-overview .overview-headline .summary-strip strong{font-size:16px!important;margin:0!important}
#view-overview .dashboard-toolbar-head{display:flex!important;flex-wrap:wrap!important}
#view-overview .dashboard-toolbar-head .dashboard-toolbar-actions{display:flex!important;flex-wrap:wrap!important;justify-content:flex-end;flex:1 1 auto!important;min-width:0!important;width:auto!important;gap:6px!important}
#view-overview .dashboard-toolbar-actions .overview-network-strip{display:flex;flex-wrap:wrap;align-items:center;gap:5px 12px;margin:0;min-width:0;max-width:100%;flex:0 1 auto}
#view-overview .dashboard-toolbar-actions .overview-network-strip>div{display:flex;flex-wrap:nowrap;align-items:center;gap:4px;padding:3px 0;border:0;background:transparent;white-space:nowrap;font-size:11px}
#view-overview .dashboard-toolbar-actions .overview-network-strip strong{font-size:12px}
@media(max-width:779px){
 #view-overview .dashboard-toolbar-head .dashboard-toolbar-actions{flex:1 1 100%!important;justify-content:flex-end!important}
 #view-overview .dashboard-toolbar-actions .overview-network-strip{flex:1 1 100%;justify-content:space-between;gap:3px 7px}
 #view-overview .dashboard-toolbar-actions .overview-network-strip>div{font-size:10px;gap:3px}
 #view-overview .dashboard-toolbar-actions .overview-network-strip strong{font-size:11px}
 #view-overview .overview-headline .summary-strip>div{padding:5px 2px!important}
 #view-overview .overview-headline .summary-strip>div>div{gap:3px!important}
}
/* V0.9.28: aligned network totals; keep coverage on narrow screens. */
#view-overview .dashboard-toolbar-actions .overview-network-strip{display:grid;grid-template-columns:repeat(2,minmax(76px,1fr)) minmax(112px,1.3fr);align-items:stretch;gap:0;flex:0 1 334px;padding:4px 0;border:1px solid var(--m-line);border-radius:9px;background:var(--m-inset);box-sizing:border-box}
#view-overview .dashboard-toolbar-actions .overview-network-strip>.network-total{display:grid;grid-template-rows:auto auto;align-content:start;justify-content:start;gap:2px;padding:3px 10px;min-width:0;white-space:normal;border-radius:0}
#view-overview .dashboard-toolbar-actions .overview-network-strip>.network-total+.network-total{border-left:1px solid var(--m-line)}
#view-overview .dashboard-toolbar-actions .overview-network-strip>.network-total>span{font-size:11px;line-height:1.25;white-space:nowrap}
#view-overview .dashboard-toolbar-actions .overview-network-strip strong{font-size:14px;line-height:1.25;font-variant-numeric:tabular-nums;white-space:nowrap}
@media(max-width:779px){
 #view-overview .dashboard-toolbar-actions .overview-network-strip{grid-template-columns:repeat(2,minmax(0,1fr)) minmax(0,1.2fr);flex:1 1 100%;width:100%;padding:3px 0}
 #view-overview .dashboard-toolbar-actions .overview-network-strip>.network-total{padding:3px 6px}
 #view-overview .dashboard-toolbar-actions .overview-network-strip strong{font-size:12px}
 #view-overview .dashboard-toolbar-actions .overview-network-strip>.network-total>span{font-size:10px}
}
/* V0.9.28: compact admin forms, scoped to settings only. */
#view-settings .settings-content,#view-settings .settings-pane,#view-settings .settings-card{min-width:0;box-sizing:border-box}
#view-settings .settings-form{display:grid!important;grid-template-columns:repeat(2,minmax(0,1fr));align-items:start;gap:10px 12px!important;margin:0!important}
#view-settings .settings-form>.form-wide,#view-settings .settings-form>.form-actions{grid-column:1/-1}
#view-settings .form-field{display:flex!important;flex-direction:column;align-items:stretch;min-width:0;gap:4px!important;margin:0!important;font-size:12px}
#view-settings .form-field>span,#view-settings .form-field>label{font-size:12px!important;line-height:1.4}
#view-settings .form-field :is(input:not([type=checkbox]):not([type=radio]):not([type=hidden]),select,textarea){width:100%;min-width:0;box-sizing:border-box;font-size:13px!important;padding:6px 9px!important;min-height:34px!important;border-radius:7px!important}
#view-settings .form-field :is(input:not([type=checkbox]):not([type=radio]):not([type=hidden]),select){height:34px!important}
#view-settings .form-field textarea{height:auto}
#view-settings .form-field small,#view-settings .field-hint{font-size:11px!important;line-height:1.45;overflow-wrap:anywhere}
#view-settings input[type=checkbox],#view-settings input[type=radio]{appearance:auto!important;display:inline-block!important;width:16px!important;height:16px!important;min-width:16px!important;min-height:16px!important;max-width:16px!important;max-height:16px!important;margin:0!important;padding:0!important;flex:0 0 16px!important;accent-color:var(--m-accent)}
#view-settings .settings-form>.settings-check{display:flex!important;flex-direction:row!important;align-items:center!important;justify-content:flex-start!important;gap:8px!important;min-height:34px;cursor:pointer}
#view-settings .settings-form>.settings-check>span{flex:0 1 auto}
#view-settings .settings-form :is(input,select):disabled{opacity:.65;cursor:not-allowed}
#view-settings .settings-form>.form-actions{display:flex;flex-wrap:wrap;align-items:center;gap:8px;margin-top:2px}
#view-settings .settings-card-heading{margin-bottom:10px!important}
#view-settings .settings-pane-heading{margin-bottom:10px!important}
#view-settings #management-form>.field-hint{align-self:center}
#view-settings #management-form>label:has(#management-until){max-width:460px}
@media(min-width:1000px){
 #view-settings .settings-form{grid-template-columns:repeat(6,minmax(0,1fr))}
 #view-settings .settings-form>.form-field{grid-column:span 2}
 #view-settings .settings-form>.form-wide,#view-settings .settings-form>.form-actions{grid-column:1/-1}
 #view-settings :is(#management-form,#alerts-form)>label:has(:is(#management-offline,#management-duration,#a-offline,#a-duration)){grid-column:span 3}
 #view-settings #management-form>label:has(#management-node){grid-column:span 3;max-width:420px}
 #view-settings #management-form>.settings-check{grid-column:span 3;align-self:end}
 #view-settings #management-form>label:has(#management-until){grid-column:span 3}
 #view-settings #management-form>.field-hint{grid-column:span 3}
 #view-settings #telegram-form>label:has(:is(#telegram-token,#telegram-chat)){grid-column:span 3}
 #view-settings #node-limits-form>label:has(#limit-name){max-width:420px}
 #view-settings #node-limits-form>.form-field:not(.form-wide){grid-column:span 3}
 #view-settings .settings-form{max-width:1000px}
 #view-settings .settings-card>.form-field{max-width:460px}
}
@media(max-width:779px){
 #view-settings .settings-form{gap:8px!important}
 #view-settings .form-field :is(input:not([type=checkbox]):not([type=radio]):not([type=hidden]),select){height:40px!important;min-height:40px!important;font-size:14px!important}
 #view-settings .settings-form>.settings-check{min-height:40px}
}
@media(max-width:420px){
 #view-settings #telegram-form,#view-settings #node-limits-form,#view-settings #metadata-form{grid-template-columns:minmax(0,1fr)}
 #view-settings #management-form>.form-field:has(#management-until){max-width:none}
}
`
