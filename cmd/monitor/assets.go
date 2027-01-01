package main

import ("net/http";"strings")

func init() {
 // The main server uses this handler at /static/ to serve embedded assets.
}
func staticHandler() http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/static/flags/"){serveFlagSVG(w,r);return}
  switch r.URL.Path{
  case "/static/monitor-touch.png":w.Header().Set("Content-Type","image/png");w.Header().Set("Cache-Control","public, max-age=86400");w.Header().Set("X-Content-Type-Options","nosniff");w.Write(monitorTouchPNG)
  case "/static/monitor.svg":w.Header().Set("Content-Type","image/svg+xml");w.Header().Set("Cache-Control","public, max-age=86400");w.Header().Set("X-Content-Type-Options","nosniff");w.Write([]byte(monitorBrandSVG))
  case "/static/style.css":w.Header().Set("Content-Type","text/css; charset=utf-8");w.Write([]byte(styleCSS));w.Write([]byte(mobileRefinementCSS));w.Write([]byte(uiInteractionCSS));w.Write([]byte(uiV015CSS));w.Write([]byte(uiV017CSS));w.Write([]byte(uiV018CSS));w.Write([]byte(uiV020CSS));w.Write([]byte(uiV021CSS));w.Write([]byte(monitorBrandCSS));w.Write([]byte(systemDetailsCSS))
  case "/static/auth.css":w.Header().Set("Content-Type","text/css; charset=utf-8");w.Write([]byte(authV020CSS));w.Write([]byte(monitorAuthBrandCSS))
  case "/static/app.js":w.Header().Set("Content-Type","application/javascript; charset=utf-8");w.Write([]byte(appJS))
  default:http.NotFound(w,r)
  }
 })
}
const styleCSS=styleCSSFoundation+styleCSSDashboard+styleCSSThemes+styleCSSCards+styleCSSAdmin+styleCSSResponsive+styleCSSPersonal
const appJS=`const $=x=>document.getElementById(x);
const validThemes=['glass','dark','light'];
let currentTheme='glass';
try{const stored=localStorage.getItem('monitor-theme');if(validThemes.includes(stored))currentTheme=stored}catch(e){}
function setTheme(next){if(!validThemes.includes(next))next='glass';currentTheme=next;document.documentElement.dataset.theme=next;const chooser=$('theme-select');if(chooser)chooser.value=next;document.querySelectorAll('[data-theme-choice]').forEach(b=>{const active=b.dataset.themeChoice===next;b.classList.toggle('selected',active);b.setAttribute('aria-pressed',String(active))});try{localStorage.setItem('monitor-theme',next)}catch(e){}requestAnimationFrame(()=>repaintResourceCharts())}
setTheme(currentTheme);
$('theme-select').addEventListener('change',e=>setTheme(e.target.value));
document.querySelectorAll('[data-theme-choice]').forEach(b=>b.addEventListener('click',()=>{setTheme(b.dataset.themeChoice);$('theme-status').textContent='已切换为：'+({glass:'梦幻玻璃',dark:'经典深色',light:'简约浅色'}[currentTheme])}));

function esc(v){return String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))}
function metric(label,n){n=Math.max(0,Math.min(100,Number(n)||0));return '<div><div class="metric-row"><span>'+label+'</span><b>'+n.toFixed(1)+'%</b></div><div class="bar"><div class="fill" style="width:'+n+'%"></div></div></div>'}
function formatBytes(n){if(!n)return '0 B';const units=['B','KB','MB','GB','TB'];let i=0;while(n>=1024&&i<units.length-1){n/=1024;i++}return n.toFixed(i?1:0)+' '+units[i]}
let prevNames="";let cachedNodes=[];let nodeFetchSequence=0,nodeMutationSequence=0,trafficFetchSequence=0,alertFetchSequence=0,historyFetchSequence=0,detailHistorySequence=0,nodeFetchBusy=false,trafficFetchBusy=false;
async function refresh(){if(nodeFetchBusy)return;nodeFetchBusy=true;const ticket=++nodeFetchSequence,mutation=nodeMutationSequence;try{const r=await fetch('/api/v1/nodes',{cache:'no-store'});if(r.status===401){location.href='/login';return}if(!r.ok)throw Error('HTTP '+r.status);const nodes=await r.json();if(ticket!==nodeFetchSequence||mutation!==nodeMutationSequence)return;nodes.sort(nodeOrder);cachedNodes=nodes;recordHomeTrends(nodes);if(selectedNode)updateDetail();const names=nodes.map(n=>n.name+'|'+(n.display_name||n.hostname||n.name)).join('|');if(names!==prevNames){prevNames=names;const ed=$("metadata-name"),old=ed.value;ed.replaceChildren(...nodes.map(n=>new Option(n.display_name||n.name,n.name)));if(nodes.some(n=>n.name===old))ed.value=old;if(!$('metadata-dialog').open)loadMetadata();else if(!nodes.some(n=>n.name===old)){ed.selectedIndex=-1;$('metadata-status').textContent='节点已不存在，请关闭配置窗口'}const sel=$('history-name');const limitSelect=$('limit-name'),previousLimit=limitSelect.value;limitSelect.replaceChildren(...nodes.map(n=>new Option(n.display_name||n.name,n.name)));if(nodes.some(n=>n.name===previousLimit))limitSelect.value=previousLimit;fillLimitsForm();const previousHistoryName=sel.value;sel.replaceChildren(...nodes.map(n=>new Option(n.display_name||n.hostname||n.name,n.name)));if(nodes.some(n=>n.name===previousHistoryName))sel.value=previousHistoryName;updateHistoryPickerLabel();drawHistory();}renderNodeEditorRows(nodes);renderNodeCosts(nodes);const reported=nodes.filter(hasReported),up=reported.filter(n=>n.online).length;$('total').textContent=reported.length;$('online').textContent=up;$('offline').textContent=reported.length-up;$('offline').title='';$('overview-hint').textContent='节点实时状态与资源使用';renderOverviewNodes();$('updated').textContent='更新 '+new Date().toLocaleTimeString();$('updated').parentElement.dataset.state='ok'}catch(e){if(ticket===nodeFetchSequence){$('updated').textContent='节点更新失败：'+e.message+'（保留上次数据）';$('updated').parentElement.dataset.state='error'}}finally{nodeFetchBusy=false}}
let historyChartPoints=[],detailChartPoints=[],historyChartCursor=-1,detailChartCursor=-1;
function updateHistoryPickerLabel(){const select=$('history-name');const o=select.selectedOptions[0];$('history-node-pick').textContent=o?o.textContent+' ▾':'选择服务器 ▾'}
function renderHistoryPicker(){
 const search=$('history-node-query').value.trim().toLowerCase();
 const root=$('history-node-options');root.replaceChildren();
 for(const n of cachedNodes.filter(n=>!search||[n.name,n.display_name,n.hostname,n.location].some(x=>String(x||'').toLowerCase().includes(search)))){
  const button=document.createElement('button');button.type='button';button.className='node-picker-item';
  const name=document.createElement('strong');name.textContent=n.display_name||n.hostname||n.name;
  const sub=document.createElement('small');sub.textContent=n.location||'节点';
  button.append(name,sub);button.setAttribute('aria-pressed',String(n.name===$('history-name').value));
  button.addEventListener('click',()=>{$('history-name').value=n.name;updateHistoryPickerLabel();$('history-name').dispatchEvent(new Event('change',{bubbles:true}));$('history-node-dialog').close()});root.append(button)
 }
 if(!root.children.length){const t=document.createElement('p');t.className='muted';t.textContent='没有找到匹配的服务器';root.append(t)}
}
$('history-node-pick').addEventListener('click',()=>{$('history-node-query').value='';renderHistoryPicker();const dialog=$('history-node-dialog');if(typeof dialog.showModal==='function'){dialog.showModal();$('history-node-query').focus()}else{dialog.setAttribute('open','');$('history-node-query').focus()}});
$('history-node-close').addEventListener('click',()=>{$('history-node-dialog').close()});
$('history-node-dialog').addEventListener('click',e=>{if(e.target===$('history-node-dialog'))$('history-node-dialog').close()});
$('history-node-query').addEventListener('input',renderHistoryPicker);
const chartGeometry=new WeakMap(),chartState=new WeakMap();
function paintResourceChart(canvas,points,keys,hours){
 if(!canvas||canvas.closest('[hidden]'))return;
 const w=Math.max(1,Math.round(canvas.getBoundingClientRect().width)),h=w<520?210:255;
 if(w<80)return;
 const dpr=Math.min(window.devicePixelRatio||1,2),ctx=canvas.getContext('2d');
 canvas.width=Math.round(w*dpr);canvas.height=Math.round(h*dpr);canvas.style.height=h+'px';ctx.setTransform(dpr,0,0,dpr,0,0);
 const css=getComputedStyle(document.documentElement),ink=css.getPropertyValue('--m-muted').trim()||'#8295aa',grid=css.getPropertyValue('--m-grid').trim()||'#34455e';
 const colors={cpu:css.getPropertyValue('--m-cpu').trim()||'#60a5fa',memory:css.getPropertyValue('--m-memory').trim()||'#a78bfa',disk:css.getPropertyValue('--m-disk').trim()||'#2dd4bf'};
 const left=40,right=12,top=13,bottom=29,plotW=w-left-right,plotH=h-top-bottom,now=Math.floor(Date.now()/1000);
 const max=Math.max(now,...points.map(p=>Number(p.time)||0)),min=max-Number(hours)*3600;
 const x=t=>left+Math.max(0,Math.min(1,(t-min)/(max-min)))*plotW,y=v=>top+(100-Math.max(0,Math.min(100,Number(v)||0)))/100*plotH;
 chartGeometry.set(canvas,{width:w,min,max,left,plotW});chartState.set(canvas,{points,keys,hours});
 ctx.font='11px system-ui';ctx.fillStyle=ink;ctx.strokeStyle=grid;ctx.lineWidth=1;
 for(let n=0;n<=100;n+=25){const py=y(n);ctx.beginPath();ctx.moveTo(left,py);ctx.lineTo(w-right,py);ctx.stroke();ctx.textAlign='right';ctx.fillText(n+'%',left-6,py+4)}
 const ticks=w<450?3:5;
 for(let j=0;j<ticks;j++){const t=min+(max-min)*j/(ticks-1),date=new Date(t*1000),fmt=Number(hours)<=24?{hour:'2-digit',minute:'2-digit'}:{month:'numeric',day:'numeric'};ctx.textAlign=j===0?'left':j===ticks-1?'right':'center';ctx.fillText(date.toLocaleString('zh-CN',fmt),x(t),h-7)}
 const valid=points.filter(p=>Number.isFinite(Number(p.time))&&p.time>=min&&p.time<=max);
 if(!valid.length){ctx.textAlign='center';ctx.font='13px system-ui';ctx.fillText('暂无历史采样',left+plotW/2,top+plotH/2);return}
 // Server returns bucketed data. Do not draw a continuous line across long gaps.
 const gap=Math.max(900,Number(hours)*3600/240*3),segments=[];
 for(const point of valid){const last=segments[segments.length-1];if(!last||point.time-last[last.length-1].time>gap)segments.push([point]);else last.push(point)}
 for(const key of keys){
  for(const segment of segments){
   if(keys.length===1){ctx.save();ctx.globalAlpha=.13;ctx.fillStyle=colors[key];ctx.beginPath();segment.forEach((p,i)=>{const a=x(p.time),b=y(p[key+'_max']??p[key]);i?ctx.lineTo(a,b):ctx.moveTo(a,b)});for(const p of [...segment].reverse())ctx.lineTo(x(p.time),y(p[key+'_min']??p[key]));ctx.closePath();ctx.fill();ctx.restore()}
   ctx.strokeStyle=colors[key];ctx.fillStyle=colors[key];ctx.lineWidth=2;ctx.lineJoin='round';ctx.lineCap='round';ctx.beginPath();segment.forEach((p,i)=>{const a=x(p.time),b=y(p[key]);i?ctx.lineTo(a,b):ctx.moveTo(a,b)});ctx.stroke();
   if(segment.length===1){ctx.beginPath();ctx.arc(x(segment[0].time),y(segment[0][key]),3,0,Math.PI*2);ctx.fill()}
  }
 }
}
function repaintResourceCharts(){for(const id of ['history-chart','detail-chart']){const c=$(id),s=chartState.get(c);if(s&&!c.closest('[hidden]'))paintResourceChart(c,s.points,s.keys,s.hours)}}
let chartResizeTimer;window.addEventListener('resize',()=>{clearTimeout(chartResizeTimer);chartResizeTimer=setTimeout(repaintResourceCharts,100)});
function bindHistoryPoint(canvasId,statusId,kind){
 const canvas=$(canvasId),out=$(statusId);
 const getPoints=()=>{const points=kind==='detail'?detailChartPoints:historyChartPoints,g=chartGeometry.get(canvas);return g?points.filter(p=>p.time>=g.min&&p.time<=g.max):points};
 const getCursor=()=>kind==='detail'?detailChartCursor:historyChartCursor;
 const setCursor=i=>{if(kind==='detail')detailChartCursor=i;else historyChartCursor=i};
 const show=i=>{
  const points=getPoints();if(i<0||i>=points.length)return;
  setCursor(i);const p=points[i],date=new Date(p.time*1000).toLocaleString();
  const metric=k=>({cpu:'CPU',memory:'内存',disk:'磁盘'}[k])+' '+Number(p[k]).toFixed(1)+'%（最低 '+Number(p[k+'_min']??p[k]).toFixed(1)+'%，最高 '+Number(p[k+'_max']??p[k]).toFixed(1)+'%）';
  out.textContent=date+' · '+(kind==='detail'?['cpu','memory','disk'].map(metric).join(' · '):metric($('history-metric').value))+(p.count?' · '+p.count+' 次采样':'')
 };
 const byPosition=clientX=>{
  const points=getPoints();if(!points.length)return;
  const rect=canvas.getBoundingClientRect(),g=chartGeometry.get(canvas);if(!g||rect.width===0)return;
  const x=(clientX-rect.left)*g.width/rect.width;
  const min=g.min,max=g.max;
  const fraction=Math.max(0,Math.min(1,(x-g.left)/g.plotW));
  const at=min+fraction*(max-min);let index=0;
  for(let i=1;i<points.length;i++)if(Math.abs(points[i].time-at)<Math.abs(points[index].time-at))index=i;
  show(index)
 };
 canvas.addEventListener('pointermove',e=>byPosition(e.clientX));
 canvas.addEventListener('pointerdown',e=>byPosition(e.clientX));
 canvas.addEventListener('keydown',e=>{
  if(e.key!=='ArrowLeft'&&e.key!=='ArrowRight'&&e.key!=='Home'&&e.key!=='End')return;
  const pts=getPoints();if(!pts.length)return;e.preventDefault();
  const next=e.key==='Home'?0:e.key==='End'?pts.length-1:Math.min(pts.length-1,Math.max(0,getCursor()<0?0:getCursor()+(e.key==='ArrowRight'?1:-1)));
  show(next)
 });
}
bindHistoryPoint('history-chart','history-point','history');
bindHistoryPoint('detail-chart','detail-point','detail');
async function drawHistory(){if(document.hidden||$('view-statistics').hidden)return;const ticket=++historyFetchSequence,name=$('history-name').value,hours=$('history-hours').value,metricValue=$('history-metric').value;if(!name)return;try{const r=await fetch('/api/v1/history?name='+encodeURIComponent(name)+'&hours='+encodeURIComponent($('history-hours').value));if(!r.ok)throw Error('HTTP '+r.status);const data=await r.json();if(ticket!==historyFetchSequence||$('history-name').value!==name||$('history-hours').value!==hours||$('history-metric').value!==metricValue||$('view-statistics').hidden)return;historyChartPoints=data;historyChartCursor=-1;$('history-legend').dataset.metric=metricValue;$('history-point').textContent=data.length?'触摸或移动到曲线上查看具体数值':'当前时间段没有监控采样';paintResourceChart($('history-chart'),data,[metricValue],hours);$('history-status').textContent=data.length+' 个采样区间';drawTraffic()}catch(e){if(ticket===historyFetchSequence){historyChartPoints=[];paintResourceChart($('history-chart'),[],[metricValue],hours);$('history-point').textContent='历史数据暂不可用';$('history-status').textContent='历史数据获取失败：'+e.message}}}
['history-name','history-hours','history-metric'].forEach(k=>document.addEventListener('change',e=>{if(e.target.id===k){historyChartPoints=[];historyChartCursor=-1;paintResourceChart($('history-chart'),[],[$('history-metric').value],$('history-hours').value);$('history-point').textContent='正在读取历史数据…';$('traffic-kpis').replaceChildren();$('traffic-bars').replaceChildren();drawHistory()}}));async function drawTraffic(){if(document.hidden||$('view-statistics').hidden)return;const ticket=historyFetchSequence,name=$('history-name').value,hours=$('history-hours').value;if(!name)return;try{const r=await fetch('/api/v1/traffic?name='+encodeURIComponent(name)+'&hours='+(hours==='8760'?'720':hours));if(!r.ok)throw Error('HTTP '+r.status);const d=await r.json();if(ticket!==historyFetchSequence||$('history-name').value!==name||$('history-hours').value!==hours||$('view-statistics').hidden)return;$('traffic-summary').textContent=hours==='8760'?'365天资源趋势 · 流量仅查询最近30天':'统计范围内的采样增量';$('traffic-kpis').innerHTML=storageKPI('接收流量',formatBytes(d.rx),'下载')+storageKPI('发送流量',formatBytes(d.tx),'上传')+storageKPI('合计',formatBytes(d.rx+d.tx),'接收 + 发送');const shown=d.buckets.slice(-24),max=Math.max(1,...shown.map(b=>b.rx+b.tx));$('traffic-bars').innerHTML=shown.length?shown.map(b=>'<div class="item traffic-row"><span>'+esc(new Date(b.time*1000).toLocaleString())+'</span><div class="traffic-stack" aria-label="'+esc('接收 '+formatBytes(b.rx)+'，发送 '+formatBytes(b.tx))+'"><i style="width:'+(b.rx/max*100)+'%"></i><i style="width:'+(b.tx/max*100)+'%"></i></div><strong>'+formatBytes(b.rx+b.tx)+'</strong></div>').join(''):'<p class="muted">当前范围没有流量记录</p>'}catch(e){if(ticket===historyFetchSequence&&$('history-name').value===name){$('traffic-summary').textContent='流量查询失败：'+e.message;$('traffic-kpis').replaceChildren();$('traffic-bars').replaceChildren()}}}
function switchSettingsTab(tab){if(tab!=='nodes'&&document.getElementById('settings-nodes')&&!document.getElementById('settings-nodes').hidden&&!confirmPendingEdits())return;if(tab!=='nodes')closeAddMenu();document.querySelectorAll('.settings-tab').forEach(b=>{const selected=b.dataset.settingsTab===tab;b.classList.toggle('selected',selected);b.setAttribute('aria-selected',String(selected));b.tabIndex=0});document.querySelectorAll('.settings-pane').forEach(p=>p.hidden=p.id!=='settings-'+tab);if(tab==='storage'){refreshStorage();loadStoragePolicy();loadWebBackups()}if(tab==='alerts'){loadTelegram()}if(tab==='management'){loadManagementPolicy();loadAgentOperations();loadUpgradeInventory();}if(tab==='nodes'&&typeof renderNodeCosts==='function'&&cachedNodes.length)renderNodeCosts(cachedNodes)}
document.querySelectorAll('.settings-tab').forEach(b=>b.addEventListener('click',()=>switchSettingsTab(b.dataset.settingsTab)));
let addAnchor=null,addBusy=false,pendingInstall=null,addStatusTimer=0;
function closeAddMenu(){if(addBusy)return;$('add-menu').hidden=true;if(addAnchor)addAnchor.setAttribute('aria-expanded','false')}
function toggleAddMenu(button){
 if(addBusy)return;
 if(addAnchor===button&&!$('add-menu').hidden){closeAddMenu();return}
 closeAddMenu();addAnchor=button;button.parentElement.append($('add-menu'));$('add-menu').hidden=false;button.setAttribute('aria-expanded','true');
 $('install-command').hidden=!pendingInstall;$('finish-manual-copy').hidden=!pendingInstall;
}
function addFeedback(message){clearTimeout(addStatusTimer);const status=$('create-status');document.body.append(status);status.textContent=message;status.hidden=false;addStatusTimer=setTimeout(()=>{status.hidden=true},3500)}
$('show-add-node').addEventListener('click',()=>toggleAddMenu($('show-add-node')));
document.addEventListener('click',e=>{if(!e.target.closest('.add-node-anchor')&&!e.target.closest('#add-menu'))closeAddMenu()});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!$('add-menu').hidden){closeAddMenu();if(addAnchor&&addAnchor.offsetParent)addAnchor.focus()}});
 switchSettingsTab('nodes');
 function generatedInstallCommand(url,id,token,target){
 if(target==='openwrt'){
  return "wget -O /tmp/install-openwrt.sh https://github.com/sockc/Monitor/releases/latest/download/install-openwrt.sh && printf '%s\\n' '"+token+"' | sh /tmp/install-openwrt.sh '"+url+"' '"+id+"'";
 }
 if(target==='windows'){
  return "$p=Join-Path $env:TEMP 'monitor-install-windows.ps1'; Invoke-WebRequest -UseBasicParsing -ErrorAction Stop -TimeoutSec 40 'https://github.com/sockc/Monitor/releases/latest/download/install-windows.ps1' -OutFile $p; & $p -Action Install -Server '"+url+"' -NodeName '"+id+"' -Token '"+token+"'";
 }
 return 'curl -fsSL https://github.com/sockc/Monitor/releases/latest/download/install-release.sh -o monitor-install.sh && sudo env MONITOR_SERVER='+url+' MONITOR_NODE_NAME='+id+' MONITOR_AGENT_TOKEN='+token+' bash monitor-install.sh agent';
}
function generatedReconnectCommand(url,id,token){
 return 'curl -fsSL https://raw.githubusercontent.com/sockc/Monitor/main/scripts/rebind-agent.sh -o /tmp/monitor-rebind.sh && sudo env MONITOR_SERVER='+url+' MONITOR_NODE_NAME='+id+' MONITOR_AGENT_TOKEN='+token+' bash /tmp/monitor-rebind.sh';
}
async function installForPlatform(target){
 if(pendingInstall){pendingInstall.command=generatedInstallCommand(pendingInstall.url,pendingInstall.name,pendingInstall.token,target);return pendingInstall.command}
 let parsed;try{parsed=new URL(location.origin)}catch(e){}
 if(!parsed||parsed.protocol!=='https:'){
  const value=prompt('请输入 Monitor 的 HTTPS Server 地址');if(!value)throw Error('已取消');
  try{parsed=new URL(value.trim())}catch(e){throw Error('Server 地址无效')}
 }
 if(parsed.protocol!=='https:'||!parsed.hostname||![...parsed.hostname].every(c=>'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-'.includes(c))||parsed.username||parsed.password||parsed.search||parsed.hash||parsed.pathname!=='/')throw Error('请输入完整的 HTTPS Server 域名');
 const r=await fetch('/api/v1/tokens',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});
 if(!r.ok)throw Error('HTTP '+r.status);
 const data=await r.json();
 pendingInstall={url:parsed.origin,name:data.name,token:data.token,command:generatedInstallCommand(parsed.origin,data.name,data.token,target)};
 return pendingInstall.command
}
$('add-menu').addEventListener('click',async e=>{
 if(e.target.closest('#finish-manual-copy')&&!addBusy&&pendingInstall){pendingInstall=null;$('install-command').value='';$('install-command').hidden=true;$('finish-manual-copy').hidden=true;closeAddMenu();refresh();return}
 const button=e.target.closest('[data-install-platform]');if(!button||addBusy)return;
 addBusy=true;const buttons=[...$('add-menu').querySelectorAll('button')];buttons.forEach(b=>b.disabled=true);
 try{
  const commandPromise=installForPlatform(button.dataset.installPlatform);
  let copyPromise;
  if(navigator.clipboard&&typeof ClipboardItem==='function'&&navigator.clipboard.write){
   try{copyPromise=navigator.clipboard.write([new ClipboardItem({'text/plain':commandPromise.then(s=>new Blob([s],{type:'text/plain'}))})]);copyPromise.catch(()=>{})}catch(e){}
  }
  const command=await commandPromise;
  try{if(copyPromise)await copyPromise;else await navigator.clipboard.writeText(command)}
  catch(e){$('install-command').value=command;$('install-command').hidden=false;$('finish-manual-copy').hidden=false;$('install-command').focus();$('install-command').select();addFeedback('自动复制失败，请手动复制；再次点击不会重复创建节点');return}
  pendingInstall=null;$('install-command').value='';$('install-command').hidden=true;$('finish-manual-copy').hidden=true;addBusy=false;closeAddMenu();addFeedback('安装命令已复制');refresh();
 }catch(err){addFeedback('创建失败：'+err.message)}
 finally{addBusy=false;buttons.forEach(b=>b.disabled=false)}
});
 let editorSignature='';
function renderNodeEditorRows(nodes,force=false){
 const area=$('node-editor-list');
 if(!area)return;
 const signature=nodes.map(n=>[hasReported(n),n.name,n.display_name,n.group,n.manual_location,n.location,n.sort_order,n.online,n.agent_version,n.os,n.arch].join('|')).join('\\n');
 if(!force&&signature===editorSignature)return;
 if(!force&&(area.contains(document.activeElement)||area.dataset.dirty==='true'||area.querySelector('[data-editing=true]')))return;
 editorSignature=signature;
 if(!nodes.length){area.innerHTML='<p class="field-hint">暂无节点，请点击右上角「添加节点」自动生成。</p>';return}
 area.innerHTML=nodes.map(n=>{
  const id=esc(n.name),label=esc(n.display_name||n.name),loc=esc(n.manual_location||'');
  return '<div class="node-edit-row" data-edit-node="'+id+'">'+
   '<div class="edit-node-identity"><span class="order-move-controls"><button type="button" class="node-drag-handle" draggable="true" title="拖动调整服务器顺序" aria-label="拖动 '+label+' 排序">⠿</button><button type="button" data-node-action="up" class="node-move" title="上移" aria-label="将 '+label+' 上移">↑</button><button type="button" data-node-action="down" class="node-move" title="下移" aria-label="将 '+label+' 下移">↓</button></span><span class="edit-node-state '+(n.online?'on':'off')+'"></span><span class="edit-node-label"><strong>'+label+'</strong><small title="固定节点 ID">ID: '+id+'</small><small>'+esc(hasReported(n)?([n.os,n.arch,n.agent_version].filter(Boolean).join(' · ')||'已接入'):'等待首次上报')+'</small></span></div>'+
   '<span class="row-location-preview">'+esc(n.location||'自动 IP 位置')+'</span><div class="row-edit-fields" hidden>'+ 
   '<label><span class="node-edit-mobile-label">首页名称</span><input class="row-display" maxlength="60" placeholder="首页显示名称" aria-label="'+id+' 的首页名称" value="'+esc(n.display_name||'')+'"></label>'+
   '<label><span class="node-edit-mobile-label">位置</span><input class="row-location" maxlength="80" placeholder="自动 IP 位置" aria-label="'+id+' 的手动位置" value="'+loc+'"></label>'+
   '<label><span class="node-edit-mobile-label">排序</span><input class="row-sort" type="number" min="0" max="9999" step="1" aria-label="'+id+' 的首页顺序" title="1 最靠前；0 使用默认名称排序" value="'+(Number(n.sort_order)||0)+'"></label>'+
   
   '<div class="row-edit-controls"><button type="button" data-node-action="save" class="primary-btn" hidden>保存</button><button type="button" data-node-action="cancel" class="subtle-btn">取消</button></div></div>'+
   '<div class="node-edit-actions"><button type="button" data-node-action="edit" class="subtle-btn">编辑</button><button type="button" data-node-action="advanced" class="subtle-btn">详细配置</button><button type="button" data-node-action="rebind" class="subtle-btn">重新连接</button><button type="button" data-node-action="delete" class="danger-btn">删除节点</button></div>'+
   '<div class="row-feedback" aria-live="polite"></div></div>'
 }).join('')
}
let advancedDirty=false,advancedSaving=false,advancedTrigger=null,advancedScrollX=0,advancedScrollY=0;
function showAdvancedNode(id){
 const sel=$('metadata-name'),dialog=$('metadata-dialog'),rows=$('node-editor-list');
 if(rows.dataset.dirty==='true'){$('node-order-status').textContent='请先保存或取消节点资料修改';return}
 if(![...sel.options].some(o=>o.value===id)||dialog.open)return;
 advancedTrigger=document.activeElement;advancedScrollX=window.scrollX;advancedScrollY=window.scrollY;advancedDirty=false;sel.value=id;loadMetadata();$('metadata-status').textContent='';$('metadata-title').textContent='完整配置 · '+(cachedNodes.find(n=>n.name===id)?.display_name||id);
 $('metadata-advanced').hidden=false;dialog.showModal();$('metadata-display').focus({preventScroll:true})
}
function closeAdvancedNode(){
 if(advancedSaving)return;
 if(advancedDirty&&!confirm('详细配置尚未保存，确定放弃修改吗？'))return;
 advancedDirty=false;$('metadata-dialog').close();$('metadata-advanced').hidden=true;
 if(advancedTrigger?.isConnected)advancedTrigger.focus({preventScroll:true});advancedTrigger=null;prevNames='';
 const left=advancedScrollX,top=advancedScrollY;
 window.scrollTo({left,top,behavior:'instant'});
 requestAnimationFrame(()=>{if(!$('metadata-dialog').open)window.scrollTo({left,top,behavior:'instant'})});
}
$('metadata-advanced-close').addEventListener('click',closeAdvancedNode);
$('metadata-dialog').addEventListener('cancel',e=>{e.preventDefault();closeAdvancedNode()});
$('metadata-form').addEventListener('input',()=>{advancedDirty=true});
$('metadata-form').addEventListener('change',()=>{advancedDirty=true});
$('node-rebind-close').addEventListener('click',()=>{$('node-rebind-panel').hidden=true;$('node-rebind-command').value=''});
$('node-rebind-copy').addEventListener('click',async()=>{
 try{await navigator.clipboard.writeText($('node-rebind-command').value);$('node-rebind-status').textContent='已复制；请到对应 VPS 执行'}
 catch(e){$('node-rebind-status').textContent='复制失败，请手动复制'}
});
let nodeOrderSaving=false,nodeDraggedID='';
async function persistNodeOrder(){
 const area=$('node-editor-list');
 if(nodeOrderSaving)return;
 const names=[...area.querySelectorAll('[data-edit-node]')].map(row=>row.dataset.editNode);
 if(names.length!==cachedNodes.length)return;
 nodeOrderSaving=true;$('node-order-status').textContent='正在保存顺序…';
 try{
  const r=await fetch('/api/v1/node-ui',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action:'reorder',names})});
  if(!r.ok)throw Error(await r.text());
  nodeMutationSequence++;
  names.forEach((name,i)=>{const n=cachedNodes.find(x=>x.name===name);if(n)n.sort_order=i+1});
  cachedNodes.sort(nodeOrder);editorSignature='';$('node-order-status').textContent='顺序已同步到服务器';
  renderNodeEditorRows(cachedNodes,true);renderOverviewNodes();
 }catch(e){$('node-order-status').textContent='排序失败：'+e.message;editorSignature='';renderNodeEditorRows(cachedNodes,true)}
 finally{nodeOrderSaving=false}
}
$('node-editor-list').addEventListener('dragstart',e=>{
 const handle=e.target.closest('.node-drag-handle');if(!handle)return;
 const area=$('node-editor-list');if(area.dataset.dirty==='true'||area.querySelector('[data-editing=true]')||nodeOrderSaving){e.preventDefault();$('node-order-status').textContent='请先保存节点资料，再调整排序';return}
 const row=handle.closest('[data-edit-node]');if(!row)return;
 nodeDraggedID=row.dataset.editNode;e.dataTransfer.effectAllowed='move';e.dataTransfer.setData('text/plain',nodeDraggedID);
});
$('node-editor-list').addEventListener('dragover',e=>{
 if(!nodeDraggedID)return;const target=e.target.closest('[data-edit-node]');if(!target||target.dataset.editNode===nodeDraggedID)return;
 e.preventDefault();e.dataTransfer.dropEffect='move'
});
$('node-editor-list').addEventListener('drop',e=>{
 if(!nodeDraggedID)return;
 const target=e.target.closest('[data-edit-node]'),source=[...$('node-editor-list').children].find(x=>x.dataset.editNode===nodeDraggedID);
 if(target&&source&&target!==source){
  e.preventDefault();const before=[...$('node-editor-list').children].indexOf(source)<[...$('node-editor-list').children].indexOf(target);
  $('node-editor-list').insertBefore(source,before?target.nextSibling:target);persistNodeOrder();
 }
 nodeDraggedID=''
});
$('node-editor-list').addEventListener('dragend',()=>{nodeDraggedID=''});

function updateNodeEditorDirty(){const area=$('node-editor-list');area.dataset.dirty=[...area.querySelectorAll('[data-edit-node]')].some(row=>row.dataset.dirty==='true')?'true':'false'}
$('node-editor-list').addEventListener('input',e=>{if(e.target.matches('input')){const row=e.target.closest('[data-edit-node]');if(row){const node=cachedNodes.find(n=>n.name===row.dataset.editNode);const dirty=!!node&&(row.querySelector('.row-display').value!==(node.display_name||'')||row.querySelector('.row-location').value!==(node.manual_location||'')||Number(row.querySelector('.row-sort').value)!==(Number(node.sort_order)||0));row.dataset.dirty=String(dirty);row.querySelector('[data-node-action=save]').hidden=!dirty}updateNodeEditorDirty()}});
$('node-editor-list').addEventListener('click',async e=>{
 const btn=e.target.closest('button[data-node-action]');if(!btn)return;
 const row=btn.closest('[data-edit-node]');if(!row)return;
 const id=row.dataset.editNode,action=btn.dataset.nodeAction,feedback=row.querySelector('.row-feedback');
 const node=cachedNodes.find(n=>n.name===id);if(!node)return;
 if(action==='up'||action==='down'){
  if($('node-editor-list').dataset.dirty==='true'||$('node-editor-list').querySelector('[data-editing=true]')||nodeOrderSaving){$('node-order-status').textContent='请先保存节点资料，再调整排序';return}
  const rows=[...$('node-editor-list').querySelectorAll('[data-edit-node]')],index=rows.indexOf(row),next=rows[index+(action==='up'?-1:1)];
  if(!next)return;
  if(action==='up')row.parentNode.insertBefore(row,next);else row.parentNode.insertBefore(next,row);
  persistNodeOrder();return
 }
 if(action==='edit'){
  if(nodeOrderSaving)return;row.dataset.editing='true';row.querySelector('.row-edit-fields').hidden=false;row.querySelector('.row-display').focus();return
 }
 if(action==='cancel'){
  row.querySelector('.row-display').value=node.display_name||'';row.querySelector('.row-location').value=node.manual_location||'';row.querySelector('.row-sort').value=Number(node.sort_order)||0;
  row.dataset.dirty='false';row.dataset.editing='false';row.querySelector('.row-edit-fields').hidden=true;row.querySelector('[data-node-action=save]').hidden=true;feedback.textContent='';updateNodeEditorDirty();return
 }
 if(action==='advanced'){showAdvancedNode(id);return}
 if(action==='save'){
   if(btn.disabled||row.dataset.dirty!=='true')return;
   if(!row.querySelector('.row-sort').checkValidity()){row.querySelector('.row-sort').reportValidity();return}
   btn.disabled=true;
  const payload={name:id,display_name:row.querySelector('.row-display').value.trim(),group:node.group||'',location:row.querySelector('.row-location').value.trim(),sort_order:Number(row.querySelector('.row-sort').value),notes:node.notes||''};
  try{
   const r=await fetch('/api/v1/node-metadata',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});
   if(!r.ok)throw Error(await r.text());
   nodeMutationSequence++;
   Object.assign(node,{display_name:payload.display_name,group:payload.group,manual_location:payload.location,location:payload.location||node.auto_location||'',sort_order:payload.sort_order});
   const label=row.querySelector('.edit-node-identity strong');if(label)label.textContent=payload.display_name||node.hostname||id;
   row.dataset.dirty='false';row.dataset.editing='false';row.querySelector('.row-edit-fields').hidden=true;btn.hidden=true;row.querySelector('.row-location-preview').textContent=node.location||'自动 IP 位置';updateNodeEditorDirty();
   feedback.textContent='✓ 已保存至服务器';feedback.dataset.result='success';
   cachedNodes.sort(nodeOrder);prevNames='';renderOverviewNodes();
   if($('node-editor-list').dataset.dirty!=='true')refresh()
  }catch(error){feedback.textContent='保存失败，修改内容已保留：'+error.message;feedback.dataset.result='error'}finally{btn.disabled=false}
  return
 }
 if(action==='rebind'){
  if(!confirm('重新连接 '+(node.display_name||id)+' 会轮换令牌，旧 Agent 必须执行新命令。确定继续吗？'))return;
  btn.disabled=true;
  try{
   const r=await fetch('/api/v1/node-rebind',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:id})});
   if(!r.ok)throw Error(await r.text());
   const data=await r.json();
   $('node-rebind-command').value=generatedReconnectCommand(location.origin,data.name,data.token);
   $('node-rebind-status').textContent='节点 '+(node.display_name||id)+' 的命令已生成';
   $('node-rebind-panel').hidden=false;
   $('node-rebind-panel').scrollIntoView({behavior:'smooth',block:'nearest'})
  }catch(error){feedback.textContent='重新连接失败：'+error.message}finally{btn.disabled=false}
  return
 }
 if(action==='delete'){
  if(prompt('删除将永久清除节点历史。请输入固定节点 ID '+id+' 确认删除：')!==id)return;
  btn.disabled=true;
  try{
   const r=await fetch('/api/v1/node-manage',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action:'delete',name:id})});
   if(!r.ok)throw Error(await r.text());prevNames='';editorSignature='';await refresh()
  }catch(error){feedback.textContent='删除失败：'+error.message}finally{btn.disabled=false}
 }
});
function fillPlanLimits(name){const v=nodeLimitsCache[name]||{};$("metadata-quota").value=v.quota_gb||0;$("metadata-expires").value=v.expires_on||""}
function loadMetadata(){const n=cachedNodes.find(x=>x.name===$("metadata-name").value);if(!n)return;
 const p=n.profile||{};
 $("metadata-display").value=n.display_name||"";
 $("metadata-group").value=n.group||"";
 $("metadata-sort").value=Number(n.sort_order)||0;
 $("metadata-location").value=n.manual_location||"";
 $("metadata-auto-location").textContent=n.auto_location?"IP 自动识别："+n.auto_location+(n.public_ip?"（"+n.public_ip+"）":"")+" · 清空手动位置即可恢复自动识别":n.public_ip?"公网 IP "+n.public_ip+" · 定位暂不可用":"等待 Agent 上报公网 IP 位置；旧 Agent 需升级";
 $("metadata-notes").value=n.notes||"";
 $("metadata-provider").value=p.provider||"";
 $("metadata-country").value=p.country_code||"";
 $("metadata-price").value=p.price_value||0;
 $("metadata-currency").value=p.price_currency||"USD";
 $("metadata-cycle").value=p.billing_cycle||"year";
 $("metadata-port").value=p.port_mbps||0;
 $("metadata-ipv4").value=String(p.has_ipv4??-1);
 $("metadata-ipv6").value=String(p.has_ipv6??-1);
 $("metadata-start").value=p.period_start||"";
 fillPlanLimits(n.name)
}
$("metadata-name").addEventListener("change",loadMetadata);
$("metadata-form").addEventListener("submit",async e=>{
 e.preventDefault();
 if(advancedSaving)return;
 const selected=$("metadata-name").value;if(!cachedNodes.some(n=>n.name===selected)){$("metadata-status").textContent="节点已不存在，请关闭配置窗口";return}
 const payload={name:selected,display_name:$("metadata-display").value,group:$("metadata-group").value,sort_order:Number($("metadata-sort").value),location:$("metadata-location").value,notes:$("metadata-notes").value,
  profile:{provider:$("metadata-provider").value.trim(),country_code:$("metadata-country").value.trim().toUpperCase(),price_value:Number($("metadata-price").value),price_currency:$("metadata-currency").value,billing_cycle:$("metadata-cycle").value,period_start:$("metadata-start").value,port_mbps:Number($("metadata-port").value),has_ipv4:Number($("metadata-ipv4").value),has_ipv6:Number($("metadata-ipv6").value)},
  quota_gb:Number($("metadata-quota").value),expires_on:$("metadata-expires").value
 };
 advancedSaving=true;const submit=$("metadata-form").querySelector('button[type=submit]');submit.disabled=true;
 try{
  const r=await fetch("/api/v1/node-metadata",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)});
  if(!r.ok)throw Error(await r.text());
  advancedDirty=false;$("metadata-status").textContent="保存成功，套餐与到期数据已同步";
  prevNames="";await loadNodeLimits();await refresh();await refreshPeriods()
 }catch(err){$("metadata-status").textContent="保存失败："+err.message}finally{advancedSaving=false;submit.disabled=false}
});
// Search is opt-in; never retain a hidden filter from an older version.
let homeSearchOpen=false,homeAlertFirst=false;
try{homeAlertFirst=localStorage.getItem('monitor-home-alert-first')==='true';sessionStorage.removeItem('monitor-overview-filters')}catch(e){}
function saveOverviewFilters(){try{sessionStorage.setItem('monitor-overview-filters',JSON.stringify({search:homeSearchOpen?$('node-search').value:''}))}catch(e){}}
function closeNodeSearch(focus=false){
 if(!homeSearchOpen)return;
 homeSearchOpen=false;$('nav-search-panel').hidden=true;$('nav-search-toggle').setAttribute('aria-expanded','false');$('node-search').value='';saveOverviewFilters();renderOverviewNodes();if(focus)$('nav-search-toggle').focus()
}
function openNodeSearch(){
 if(homeSearchOpen){closeNodeSearch(true);return}
 switchView('overview');if($('view-overview').hidden)return;
 homeSearchOpen=true;$('nav-search-panel').hidden=false;$('nav-search-toggle').setAttribute('aria-expanded','true');$('node-search').focus();renderOverviewNodes()
}
$('nav-search-toggle').addEventListener('click',openNodeSearch);
$('nav-search-close').addEventListener('click',()=>closeNodeSearch(true));
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&homeSearchOpen){e.preventDefault();closeNodeSearch(true)}});
document.addEventListener('pointerdown',e=>{if(homeSearchOpen&&!e.target.closest('#nav-search-panel,#nav-search-toggle,#nodes'))closeNodeSearch()});
$('home-alert-first').checked=homeAlertFirst;
$('home-alert-first').addEventListener('change',()=>{homeAlertFirst=$('home-alert-first').checked;try{localStorage.setItem('monitor-home-alert-first',String(homeAlertFirst))}catch(e){};renderOverviewNodes()});
const homeTrends=new Map();
function recordHomeTrends(nodes){
 const names=new Set(nodes.map(n=>n.name));for(const name of homeTrends.keys())if(!names.has(name))homeTrends.delete(name);
 const now=Date.now();for(const n of nodes){if(!n.online){homeTrends.delete(n.name);continue}
 const prev=homeTrends.get(n.name)||[],stamp=Date.parse(n.last_seen);if(!Number.isFinite(stamp)||prev.length&&stamp<=prev[prev.length-1].stamp)continue;
 const series=prev.filter(p=>now-p.at<180000);series.push({stamp,at:now,cpu:Math.max(0,Math.min(100,Number(n.cpu)||0)),memory:Math.max(0,Math.min(100,Number(n.memory)||0))});homeTrends.set(n.name,series.slice(-24))
 }
}
function homeTrend(n,key){const series=homeTrends.get(n.name)||[];if(!n.online||series.length<2)return '<span class="home-trend-empty">采样中</span>';const points=series.map((v,i)=>(i*100/(series.length-1)).toFixed(1)+','+(22-v[key]*.2).toFixed(1)).join(' ');return '<svg class="home-sparkline" viewBox="0 0 100 24" preserveAspectRatio="none" aria-label="本次浏览实时趋势"><polyline points="'+points+'" fill="none" stroke="currentColor" stroke-width="1.4" vector-effect="non-scaling-stroke"/></svg>'}
function updateOverviewNetwork(){
 const reported=cachedNodes.filter(hasReported),live=reported.filter(n=>n.online),sum=(xs,key)=>xs.reduce((v,n)=>v+Math.max(0,Number(n[key])||0),0),covered=reported.map(n=>trafficPeriods[n.name]).filter(p=>p&&p.has_samples);
 $('overview-rx').textContent=reported.length?compactSpeed(sum(live,'rx_speed')):'—';$('overview-tx').textContent=reported.length?compactSpeed(sum(live,'tx_speed')):'—';
 $('overview-month').textContent=covered.length?planAmountGB((sum(covered,'month_rx')+sum(covered,'month_tx'))/1000000000):'—';
}
function nodeOrder(a,b){const aa=Number(a.sort_order)>0?Number(a.sort_order):10000,bb=Number(b.sort_order)>0?Number(b.sort_order):10000;return aa-bb||(a.display_name||a.hostname||a.name).localeCompare(b.display_name||b.hostname||b.name,'zh-Hans-CN')}
function cycleDate(seconds,zone){try{return new Intl.DateTimeFormat("zh-CN",{timeZone:zone||"UTC",year:"numeric",month:"2-digit",day:"2-digit"}).format(new Date(Number(seconds)*1000))}catch(e){return "—"}}
function cycleTraffic(p){return Number(p.reset_day)>1?{rx:Number(p.cycle_rx)||0,tx:Number(p.cycle_tx)||0,has:Boolean(p.cycle_has_samples),label:"本期"}:{rx:Number(p.month_rx)||0,tx:Number(p.month_tx)||0,has:Boolean(p.has_samples),label:"本月"}}
function nodeHasAlert(n){
 const p=trafficPeriods[n.name]||{},c=cycleTraffic(p),quota=Number(p.quota_gb)||0,used=c.rx+c.tx;
 return (!n.online&&Date.parse(n.last_seen)>0)||(n.online&&[n.cpu,n.memory,n.disk].some(v=>Number(v)>=90))||
  (n.online&&n.wan_interface==='unavailable')||(n.online&&n.network_checked_at&&Date.now()/1000-n.network_checked_at<180&&Number(n.network_failure_percent)>=66)||
  (quota>0&&c.has&&used>=quota*800000000)||
  (p.expires_on&&daysUntil(p.expires_on,p.timezone)<=7)||
  lastAlertEvents.some(e=>!e.end&&e.node===n.name&&e.kind!=='offline');
}
function hasReported(n){return Date.parse(n.last_seen)>0}
function filteredNodes(nodes){const q=homeSearchOpen?$('node-search').value.trim().toLowerCase():'';return nodes.filter(n=>hasReported(n)&&(!q||[n.name,n.display_name,n.location,n.os,n.notes,n.hostname].some(x=>String(x||'').toLowerCase().includes(q)))&&(nodeFilter!=='alert'||nodeHasAlert(n))&&(nodeFilter!=='online'||n.online)&&(nodeFilter!=='offline'||(!n.online&&n.last_seen&&Date.parse(n.last_seen)>0))).sort(nodeOrder)}
$('node-search').addEventListener('input',()=>{saveOverviewFilters();renderOverviewNodes()});
let currentLayout='compact';let trafficPeriods={};let nodeLimitsCache={};
const cardFieldLabels={cpu:'CPU 使用率',memory:'内存使用率',disk:'磁盘使用率',speed:'实时上传／下载',traffic:'套餐周期流量',price:'套餐与到期',cumulative:'累计网卡流量',tags:'IPv4／IPv6 与带宽',boot:'开机时间',stability:'本次开机上报中断次数',trend:'实时微趋势（浏览器内存）'};
const cardFieldDefaults={cards:['cpu','memory','disk','speed','traffic','price','cumulative','tags','boot','trend'],compact:['cpu','memory','disk','speed','traffic'],list:['cpu','memory','disk']};
const cardFieldAllowed={cards:Object.keys(cardFieldLabels),compact:['cpu','memory','disk','speed','traffic','price','boot','trend','stability'],list:['cpu','memory','disk','speed','traffic','stability']};
let cardFieldPreferences={};
try{const saved=JSON.parse(localStorage.getItem('monitor-card-fields')||'{}');for(const mode of Object.keys(cardFieldDefaults)){if(Array.isArray(saved[mode]))cardFieldPreferences[mode]=saved[mode].filter(x=>cardFieldAllowed[mode].includes(x))}}catch(e){}
function cardFieldOn(mode,key){return (cardFieldPreferences[mode]||cardFieldDefaults[mode]).includes(key)}
function saveCardFields(){try{localStorage.setItem('monitor-card-fields',JSON.stringify(cardFieldPreferences))}catch(e){}}
function updateCardFieldsEditor(){
 const mode=$('card-fields-layout').value,selected=cardFieldPreferences[mode]||cardFieldDefaults[mode],root=$('card-fields-options');
 root.replaceChildren();for(const key of cardFieldAllowed[mode]){
  const label=document.createElement('label'),check=document.createElement('input');check.type='checkbox';check.value=key;check.checked=selected.includes(key);check.addEventListener('change',()=>{const current=cardFieldPreferences[mode]||cardFieldDefaults[mode];cardFieldPreferences[mode]=check.checked?[...new Set([...current,key])]:current.filter(x=>x!==key);saveCardFields();renderOverviewNodes();updateCardFieldsEditor()});label.append(check,document.createTextNode(cardFieldLabels[key]));root.append(label);
 }
 $('card-fields-preview').textContent='预览：服务器名称 · 在线状态'+(selected.length?' · '+selected.map(x=>cardFieldLabels[x]).join(' · '):'（仅基础信息）')+' · 异常提醒';
}
$('card-fields-layout').addEventListener('change',updateCardFieldsEditor);
$('card-fields-reset').addEventListener('click',()=>{delete cardFieldPreferences[$('card-fields-layout').value];saveCardFields();updateCardFieldsEditor();renderOverviewNodes()});
updateCardFieldsEditor();
let nodeFilter='all';
try{const f=localStorage.getItem('monitor-quick-filter');if(['all','alert','online','offline'].includes(f))nodeFilter=f;localStorage.removeItem('monitor-collapsed-groups')}catch(e){}
function setNodeFilter(next){nodeFilter=next;updateSummarySelection();try{localStorage.setItem('monitor-quick-filter',next)}catch(e){};renderOverviewNodes()}
function updateSummarySelection(){document.querySelectorAll('[data-summary-filter]').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.summaryFilter===nodeFilter)))}
function summaryFilter(next){closeNodeSearch();setNodeFilter(next)}
document.querySelectorAll('[data-summary-filter]').forEach(b=>{b.addEventListener('click',()=>summaryFilter(b.dataset.summaryFilter));b.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();summaryFilter(b.dataset.summaryFilter)}})});
updateSummarySelection();

try{const saved=localStorage.getItem('monitor-node-layout');if(['cards','compact','list'].includes(saved))currentLayout=saved}catch(e){}
function updateLayout(){const container=$('nodes');container.classList.add('server-grid');container.dataset.layout=currentLayout;document.querySelectorAll('.layout-button').forEach(b=>{const active=b.dataset.layout===currentLayout;b.classList.toggle('active',active);b.setAttribute('aria-pressed',String(active))});const mobile=$('mobile-layout-select');if(mobile)mobile.value=currentLayout}
function chooseNodeLayout(layout){if(!['cards','compact','list'].includes(layout))return;currentLayout=layout;try{localStorage.setItem('monitor-node-layout',currentLayout)}catch(e){}updateLayout();renderOverviewNodes()}
document.querySelectorAll('.layout-button').forEach(b=>b.addEventListener('click',()=>chooseNodeLayout(b.dataset.layout)));
$('mobile-layout-select').addEventListener('change',e=>chooseNodeLayout(e.target.value));
updateLayout();
function capacity(n){return n>0?formatBytes(n):'—'}
function hardware(n){return '<div class="hardware-line"><span>'+((n.cpu_cores>0?n.cpu_cores+'C':'—')+' CPU')+'</span><span>内存 '+capacity(n.memory_total)+'</span><span>磁盘 '+capacity(n.disk_total)+'</span></div>'}
function resourceMetric(label,val,used,total){const v=Math.min(100,Math.max(0,Number(val)||0)),status=v>=90?'critical':v>=75?'hot':'',quantity=total>0?capacity(used)+' / '+capacity(total):'';return '<div class="resource-line"><div class="metric-row"><span>'+label+'</span><span class="resource-numbers">'+(quantity?'<small>'+quantity+'</small>':'')+'<b>'+Math.round(v)+'%</b></span></div><div class="bar"><div class="fill '+status+'" style="width:'+v+'%"></div></div></div>'}
function resourceWithCapacity(label,pct,used,total){return resourceMetric(label,pct,used,total)}
// Incremental patch: retain card DOM, pointer focus and open info popovers while
// telemetry refreshes every five seconds. Only changed attributes/text are updated.
function patchDashboardElement(oldNode,newNode){
 if(oldNode.nodeType!==newNode.nodeType||oldNode.nodeName!==newNode.nodeName){oldNode.replaceWith(newNode.cloneNode(true));return}
 if(oldNode.nodeType===3){if(oldNode.nodeValue!==newNode.nodeValue)oldNode.nodeValue=newNode.nodeValue;return}
 if(oldNode.nodeType!==1)return;
 for(const attr of [...oldNode.attributes])if(!newNode.hasAttribute(attr.name))oldNode.removeAttribute(attr.name);
 for(const attr of [...newNode.attributes])if(oldNode.getAttribute(attr.name)!==attr.value)oldNode.setAttribute(attr.name,attr.value);
 let a=oldNode.firstChild,b=newNode.firstChild;
 while(a||b){
  if(!a){oldNode.appendChild(b.cloneNode(true));b=b.nextSibling;continue}
  if(!b){const next=a.nextSibling;a.remove();a=next;continue}
  const nextA=a.nextSibling,nextB=b.nextSibling;
  patchDashboardElement(a,b);a=nextA;b=nextB;
 }
}
const renderedCardHTML=new WeakMap();
function renderOverviewNodes(){
 const reported=cachedNodes.filter(hasReported),visible=filteredNodes(reported),root=$('nodes'),layoutChanged=root.dataset.renderedLayout!==currentLayout,searching=homeSearchOpen&&!!$('node-search').value.trim();
 updateOverviewNetwork();$('alert-count').textContent=reported.filter(nodeHasAlert).length;$('nav-search-result').textContent=searching?'匹配 '+visible.length+' / '+reported.length+' 台':'输入关键词筛选服务器';
 if(layoutChanged){root.replaceChildren();root.dataset.renderedLayout=currentLayout}
 // One flat roster: saved order is global, independent of legacy group metadata.
 const desired=[...visible].sort((a,b)=>Number(Boolean(b.online))-Number(Boolean(a.online))||(homeAlertFirst&&a.online&&b.online?Number(nodeHasAlert(b))-Number(nodeHasAlert(a)):0)||nodeOrder(a,b));
 const keys=new Set(desired.map(n=>n.name)),existingByKey=new Map();
 for(const el of [...root.children]){const key=el.dataset.node;if(!key||!keys.has(key))el.remove();else existingByKey.set(key,el)}
 if(!desired.length){
  root.replaceChildren();const empty=document.createElement('div');empty.className='dashboard-empty';
  empty.textContent=searching?'没有匹配的服务器':nodeFilter==='alert'?'当前筛选中没有异常服务器':nodeFilter==='online'?'暂无在线服务器':nodeFilter==='offline'?'暂无离线服务器':'没有匹配的服务器';
  root.appendChild(empty)
 }else{
  const tpl=document.createElement('template');
  for(let i=0;i<desired.length;i++){
   const node=desired[i],existing=existingByKey.get(node.name),markup=renderNode(node);
   if(existing&&renderedCardHTML.get(existing)===markup){
    if(root.children[i]!==existing)root.insertBefore(existing,root.children[i]||null);
    continue;
   }
   tpl.innerHTML=markup;const fresh=tpl.content.firstElementChild;
   if(!existing)root.insertBefore(fresh,root.children[i]||null);
   else{if(root.children[i]!==existing)root.insertBefore(existing,root.children[i]||null);patchDashboardElement(existing,fresh)}
   renderedCardHTML.set(existing||fresh,markup);
  }
 }
 $('node-visible-count').textContent=visible.length+' / '+reported.length;
 if(quickInfoNode){
  if(visible.some(n=>n.name===quickInfoNode)){
   const trigger=[...document.querySelectorAll('.node-info-trigger')].find(b=>b.dataset.infoNode===quickInfoNode);
   if(trigger)trigger.setAttribute('aria-expanded','true');
   if(!layoutChanged)positionNodeInfo();else showNodeInfo(quickInfoNode,quickInfoPinned)
  }else hideNodeInfo()
 }
}
function dateInZone(zone){try{const d=new Intl.DateTimeFormat('en-GB',{timeZone:zone||'UTC',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date());const get=x=>d.find(y=>y.type===x).value;return get('year')+'-'+get('month')+'-'+get('day')}catch(e){return new Date().toISOString().slice(0,10)}}
function daysUntil(date,zone){if(!date)return null;return Math.round((Date.parse(date+'T00:00:00Z')-Date.parse(dateInZone(zone)+'T00:00:00Z'))/86400000)}
function countryFlag(code){const c=String(code||'').toUpperCase();if(!/^[A-Z]{2}$/.test(c))return '';return '<img class="flag-image" src="/static/flags/'+c.toLowerCase()+'.svg" alt="'+c+' 国旗" width="24" height="18" loading="lazy">'}
function binaryAmount(bytes){let n=Number(bytes);if(!Number.isFinite(n)||n<0)return '—';const units=['B','KiB','MiB','GiB','TiB'];let i=0;while(n>=1024&&i<units.length-1){n/=1024;i++}return n.toFixed(i?i<3?1:2:0)+' '+units[i]}
function planAmountGB(gb){const n=Number(gb)||0;return n>=1000?(n/1000).toFixed(n%1000===0?0:1)+' TB':n.toFixed(n%1===0?0:1)+' GB'}
function compactSpeed(bytes){const n=Number(bytes)||0;return formatBytes(Math.max(0,n)).replace(' KB',' K').replace(' MB',' M').replace(' GB',' G')+'/s'}
function planPort(mbps){const n=Number(mbps)||0;if(n<=0)return '';return n>=1000&&n%1000===0?(n/1000)+'G 口':n+'Mbps'}
function expiryInfo(p,profile){if(!p||!p.expires_on)return '';const d=daysUntil(p.expires_on,p.timezone);if(d===null)return '';const left=d<0?'已到期 '+(-d)+' 天':d===0?'今天到期':'剩余 '+d+' 天';let bar='';if(profile.period_start){const start=Date.parse(profile.period_start+'T00:00:00Z'),end=Date.parse(p.expires_on+'T00:00:00Z'),now=Date.parse(dateInZone(p.timezone)+'T00:00:00Z');if(Number.isFinite(start)&&Number.isFinite(end)&&end>start){const pct=Math.max(0,Math.min(100,(now-start)/(end-start)*100));bar='<span class="expiry-progress" title="本期已过 '+pct.toFixed(0)+'%"><i style="width:'+pct.toFixed(1)+'%"></i></span>'}}return '<span class="plan-remaining">'+left+'</span>'+bar}
function metricFive(label,value,percentage,kind){const isPercent=kind==='percent',pct=Math.max(0,Math.min(100,Number(percentage)||0));return '<div class="five-metric"><small>'+label+'</small><strong>'+value+'</strong>'+(isPercent?'<span class="five-track"><i class="'+(pct>=90?'critical':pct>=75?'warm':'')+'" style="width:'+(value==='—'?0:pct)+'%"></i></span>':'<span class="five-track ghost"></span>')+'</div>'}
function ipCapability(label,manualValue,publicIP,cls,wanSource){const manual=Number(manualValue);if(manual===0||(manual!==1&&!publicIP))return '';const hint=publicIP?(wanSource==='netifd'?'WAN 公网地址：':'出站公网地址：')+esc(publicIP):'手动标注支持；尚未获取出站地址';return '<span class="plan-tag '+cls+'" title="'+hint+'">'+label+'</span>'}
function nodeBootDate(value,withSeconds=false){
 if(!value)return '';
 const d=new Date(value);
 if(!Number.isFinite(d.getTime()))return '';
 const fmt={year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',hour12:false};
 if(withSeconds)fmt.second='2-digit';
 return new Intl.DateTimeFormat('zh-CN',fmt).format(d).replaceAll('/','-');
}
function nodeUptime(seconds){
 const n=Number(seconds)||0;if(n<=0)return '';
 const days=Math.floor(n/86400),hours=Math.floor(n%86400/3600),mins=Math.floor(n%3600/60);
 return days?days+'天 '+hours+'小时':hours?hours+'小时 '+mins+'分':mins+'分钟';
}
function nodeInfoContent(n){
 const rows=[];
 const add=(label,value)=>{if(value!==null&&value!==undefined&&String(value)!=='')rows.push('<div class="info-line"><dt>'+esc(label)+'</dt><dd>'+esc(value)+'</dd></div>')};
 add('固定节点 ID',n.name);
 add('主机名称',n.hostname);
 add('系统发行版',n.os);
 add('系统架构',n.arch);
 if(n.temperature_c!=null)add('CPU 温度',Number(n.temperature_c).toFixed(1)+' °C');
 if(n.wan_interface)add('WAN 接口',n.wan_interface);
 if(n.wan_uptime!=null)add('WAN 连接时长',stabilityDuration(n.wan_uptime));
 if(n.lan_neighbors!=null)add('LAN IPv4 邻居',String(n.lan_neighbors));
 if(n.conntrack_count!=null)add('连接跟踪',String(n.conntrack_count)+(n.conntrack_max!=null?' / '+n.conntrack_max:''));
 if(n.wan6_interface)add('WAN6 接口',n.wan6_interface);
 if(n.os&&n.os.startsWith('OpenWrt')&&n.disk_total)add('Overlay 可写剩余',formatBytes(n.disk_total-n.disk_used));
 const cpu=[n.cpu_model,n.cpu_cores>0?n.cpu_cores+' 核':''].filter(Boolean).join(' · ');
 add('CPU',cpu);
 if(n.memory_total>0)add('物理内存',formatBytes(n.memory_total));
 if(n.disk_total>0)add('系统磁盘',formatBytes(n.disk_total));
 if(n.swap_total>0)add('Swap',formatBytes(n.swap_used)+' / '+formatBytes(n.swap_total));
 add('服务器位置',n.location);
 add('服务商',n.profile?.provider);
 if(n.wan_ip_source==='netifd'){
  add('WAN IPv4',n.wan_ipv4||'未检测到');
  add('公网 IPv4（WAN）',n.public_ipv4||(n.wan_ipv4?'无直接公网地址':'未检测到'));
  add('WAN IPv6',n.wan_ipv6||'未检测到');
  add('公网 IPv6（WAN）',n.public_ipv6||(n.wan_ipv6?'无全球公网地址':'未检测到'));
 }else{
  add('公网 IPv4（出站）',n.public_ipv4);
  add('公网 IPv6（出站）',n.public_ipv6);
 }
 add('开机时间（估算，本地）',nodeBootDate(n.boot_time,true));
 add('已运行',nodeUptime(n.uptime));
 add('Agent 版本',n.agent_version);
 if(n.last_seen){const d=nodeBootDate(n.last_seen,true);add('最后上报（本地）',d)}
 return '<div class="node-info-heading"><div><strong>'+esc(n.display_name||n.name)+'</strong><small>机器基本信息 · 不影响节点连接</small></div><button class="node-info-close" type="button" aria-label="关闭机器信息">×</button></div><dl class="node-info-grid">'+rows.join('')+'</dl><p class="node-info-foot">开机时间由 Agent 的系统运行时长推算；时间按当前浏览器所在时区显示。</p>';
}
let quickInfoNode='',quickInfoPinned=false,quickInfoTimer=0;
function hideNodeInfo(){
 clearTimeout(quickInfoTimer);quickInfoTimer=0;
 quickInfoNode='';quickInfoPinned=false;
 const panel=$('node-quick-info');panel.hidden=true;$('node-info-backdrop').hidden=true;
 document.querySelectorAll('.node-info-trigger[aria-expanded="true"]').forEach(b=>b.setAttribute('aria-expanded','false'));
}
function positionNodeInfo(){
 const panel=$('node-quick-info');if(panel.hidden||!quickInfoNode)return;
 const btn=[...document.querySelectorAll('#nodes .node-info-trigger')].find(b=>b.dataset.infoNode===quickInfoNode);
 if(!btn){hideNodeInfo();return}
 const narrow=window.matchMedia('(max-width:779px)').matches;
 if(narrow&&!quickInfoPinned){hideNodeInfo();return}
 $('node-info-backdrop').hidden=!narrow;
 if(narrow){panel.style.left='';panel.style.top='';return}
 const rect=btn.getBoundingClientRect(),w=panel.offsetWidth,h=panel.offsetHeight;
 const left=Math.max(10,Math.min(rect.right-w,window.innerWidth-w-10));
 const below=rect.bottom+9,above=rect.top-h-9;
 const top=below+h<=window.innerHeight-10?below:Math.max(10,above);
 panel.style.left=Math.round(left)+'px';panel.style.top=Math.round(top)+'px';
}
function showNodeInfo(id,pinned=false){
 const n=cachedNodes.find(x=>x.name===id);if(!n)return;
 clearTimeout(quickInfoTimer);
 quickInfoNode=id;quickInfoPinned=pinned;
 const panel=$('node-quick-info');panel.innerHTML=nodeInfoContent(n);panel.hidden=false;$('node-info-backdrop').hidden=!window.matchMedia('(max-width:779px)').matches;
 document.querySelectorAll('.node-info-trigger').forEach(b=>b.setAttribute('aria-expanded',String(b.dataset.infoNode===id)));
 positionNodeInfo();
}
function scheduleHideNodeInfo(){clearTimeout(quickInfoTimer);if(!quickInfoPinned)quickInfoTimer=setTimeout(hideNodeInfo,180)}
function percentLabel(pct){return pct>0&&pct<0.1?'<0.1%':pct.toFixed(1)+'%'}
function homeResourceBar(n,key){
 const cores=Number(n.cpu_cores),label=key==='cpu'?'CPU'+(Number.isInteger(cores)&&cores>0?' · '+cores+'C':''):key==='memory'?'内存':'磁盘';
 const raw=n[key],valid=Boolean(n.online)&&raw!=null&&Number.isFinite(Number(raw)),pct=valid?Math.max(0,Math.min(100,Number(raw))):0;
 const total=Number(n[key+'_total']),used=Number(n[key+'_used']);
 const quantity=valid&&key!=='cpu'&&total>0&&n[key+'_used']!=null&&Number.isFinite(used)&&used>=0?binaryAmount(used)+' / '+binaryAmount(total)+' · ':'';
 const percent=valid?pct.toFixed(1)+'%':'—',value=valid?quantity+percent:'—';
 return '<div class="home-resource-bar '+(pct>=90?'critical':pct>=70?'warm':'')+'" role="group" aria-label="'+esc(label+' '+value)+'"><i aria-hidden="true" style="width:'+pct+'%"></i><span class="resource-label">'+label+'</span><b>'+(quantity?'<span class="resource-quantity">'+quantity.slice(0,-3)+'</span>':'')+'<span class="resource-percent">'+percent+'</span></b></div>';
}
function renderNode(n){
 const name=esc(n.display_name||n.name),id=esc(n.name),online=Boolean(n.online),profile=n.profile||{},period=trafficPeriods[n.name]||{},code=n.country_code||'';
 const loc=n.location||'',provider=profile.provider||'';
 const context=[loc,provider].filter(Boolean).map(esc).join(' · ');
 const isRouter=String(n.os||'').startsWith('OpenWrt');
 const routerLabels=[n.temperature_c!=null?'温度 '+Number(n.temperature_c).toFixed(1)+'℃':'',n.wan_interface?'WAN '+esc(n.wan_interface):''].filter(Boolean);
 const routerInfo=isRouter&&routerLabels.length?'<div class="router-meta">'+routerLabels.join(' · ')+'</div>':'';
 const p=Number(profile.price_value)||0,cycle=({month:'月',quarter:'季',year:'年',one_time:'一次'})[profile.billing_cycle]||'年';
 const price=p>0?p.toLocaleString('en-US',{maximumFractionDigits:2})+' '+esc(profile.price_currency||'USD')+'/'+cycle:'';
 const expiration=expiryInfo(period,profile);
 const priceRow=price||expiration?'<div class="card-plan">'+(price?'<span class="plan-price">'+price+'</span>':'')+expiration+'</div>':'';
 const chosen=['cpu','memory','disk'].filter(key=>cardFieldOn(currentLayout,key));
 const speedOn=cardFieldOn(currentLayout,'speed'),speedBlock=speedOn?'<div class="home-speed"><div><small>↓ 下载</small><strong>'+(online?compactSpeed(n.rx_speed):'—')+'</strong></div><div><small>↑ 上传</small><strong>'+(online?compactSpeed(n.tx_speed):'—')+'</strong></div></div>':'';
 const trendOn=cardFieldOn(currentLayout,'trend')&&online;
 const metrics='<div class="resource-stack">'+chosen.map(key=>'<div class="home-resource home-resource-'+key+'">'+homeResourceBar(n,key)+(trendOn&&key!=='disk'?homeTrend(n,key):'')+'</div>').join('')+'</div>';
 const cumulative='<div class="card-cumulative"><span>↑ 累计上传 <b>'+binaryAmount(n.tx_bytes||0)+'</b></span><span>↓ 累计下载 <b>'+binaryAmount(n.rx_bytes||0)+'</b></span></div>';
 const port=planPort(profile.port_mbps);
 const tags=(port?'<span class="plan-tag tag-bandwidth">'+port+'</span>':'')+(Number(period.quota_gb)>0?'<span class="plan-tag tag-quota">'+planAmountGB(period.quota_gb)+'/月</span>':'')+ipCapability('IPv4',profile.has_ipv4??-1,n.public_ipv4||'','tag-ip4',n.wan_ip_source)+ipCapability('IPv6',profile.has_ipv6??-1,n.public_ipv6||'','tag-ip6',n.wan_ip_source);
 const labels=tags?'<div class="capability-tags">'+tags+'</div>':'';
 const billing=cycleTraffic(period),used=billing.rx+billing.tx,quota=(Number(period.quota_gb)||0)*1000000000,has=billing.has,ratio=quota>0?used/quota*100:0,clamp=Math.min(100,Math.max(0,ratio));
 const quotaBar=quota>0&&has?'<div class="card-quota" title="'+esc(billing.label+'套餐流量')+'"><div class="quota-figures"><span>'+planAmountGB(used/1000000000)+' <em>/ '+planAmountGB(period.quota_gb)+'</em></span><b>'+percentLabel(ratio)+'</b></div><div class="quota-linear"><i class="'+(ratio>=100?'danger':ratio>=80?'warn':'')+'" style="width:'+clamp.toFixed(1)+'%"></i></div></div>':'';
 const days=daysUntil(period.expires_on,period.timezone),warnings=[];
 const neverSeen=!(Date.parse(n.last_seen)>0);
 // The header is the sole online/offline badge. Every layout uses the same
 // last-seen text; offline alert history remains intact in the alerts view.
 if(!online)warnings.push(neverSeen?'等待首次上报':'最后在线 '+new Date(n.last_seen).toLocaleString('zh-CN'));
 if(online&&n.wan_interface==='unavailable')warnings.push('出口网卡未识别');
 if(online&&n.network_checked_at&&Date.now()/1000-n.network_checked_at<180&&Number(n.network_failure_percent)>=66)warnings.push('网络连接异常');
 if(days!==null&&days<=7)warnings.push(days<0?'服务器已到期':'距离到期 '+days+' 天');
 if(quota>0&&has&&ratio>=80)warnings.push('流量已用 '+percentLabel(ratio));
 if(isRouter&&n.disk_total>0&&n.disk_total-n.disk_used<10*1024*1024)warnings.push('Overlay 剩余 '+formatBytes(n.disk_total-n.disk_used));
 if(isRouter&&n.temperature_c!=null&&Number(n.temperature_c)>=85)warnings.push('CPU 高温 '+Number(n.temperature_c).toFixed(1)+'℃');
 if(online){for(const [label,value] of [['CPU',n.cpu],['内存',n.memory],['存储',n.disk]]){if(Number.isFinite(Number(value))&&Number(value)>=90)warnings.push(label+' '+Math.round(Number(value))+'%')}}
 const existing=new Set(warnings);
 for(const event of lastAlertEvents.filter(e=>!e.end&&e.node===n.name)){
  // A pending/resolved-but-not-yet-polled offline event cannot contradict the
  // actual current status, and an offline node already has its status badge.
  if(event.kind==='offline')continue;
  const reason=alertName(event.kind);
  if(reason&&!existing.has(reason)){warnings.push(reason);existing.add(reason)}
 }
 const alert=warnings.length?'<div class="card-alerts" aria-label="节点异常提醒">'+warnings.slice(0,4).map(w=>'<span title="'+esc(w)+'">'+esc(w)+'</span>').join('')+(warnings.length>4?'<span title="'+esc(warnings.slice(4).join('；'))+'">另有 '+(warnings.length-4)+' 项</span>':'')+'</div>':'';
 const flag=countryFlag(code);
 const boot=nodeBootDate(n.boot_time);
 const bootLine=boot?'<div class="node-boot-line"><span>开机 <time datetime="'+esc(n.boot_time)+'">'+esc(boot)+'</time></span>'+(nodeUptime(n.uptime)?'<span>'+esc(nodeUptime(n.uptime))+'</span>':'')+'</div>':'';
 const stabilityLine=cardFieldOn(currentLayout,'stability')?renderBootCard(n):'';
 const infoButton='<button type="button" class="node-info-trigger" data-info-node="'+id+'" aria-label="查看 '+name+' 的机器基本信息" aria-controls="node-quick-info" aria-expanded="false" title="机器基本信息">!</button>';
 const header='<div class="card-identity"><div class="card-identity-main"><span class="status-dot '+(online?'on':'off')+'"></span>'+(flag?'<span class="country-flag" title="'+esc(code)+'">'+flag+'</span>':'')+'<div class="identity-text"><strong title="'+name+'">'+name+'</strong>'+(context?'<small title="'+context+'">'+context+'</small>':'')+'</div></div><div class="card-identity-actions"><span class="state-text">'+(online?(warnings.length?'异常':'在线'):(neverSeen?'待接入':'离线'))+'</span>'+infoButton+'</div></div>';
 const cardStart='<article role="button" tabindex="0" data-node="'+id+'" class="node dashboard-node glass-node '+(online?(warnings.length?'node-warning':''):(neverSeen?'node-pending':'node-offline'))+'" aria-label="查看 '+name+' 详情">';
 if(currentLayout==='list'){
  const parts=[cardFieldOn('list','cpu')?'CPU '+(Number(n.cpu_cores)>0?Number(n.cpu_cores)+'C · ':'')+Math.round(Number(n.cpu)||0)+'%':'',cardFieldOn('list','memory')?'内存 '+Math.round(Number(n.memory)||0)+'%':'',cardFieldOn('list','disk')?'存储 '+Math.round(Number(n.disk)||0)+'%':'',cardFieldOn('list','speed')?'↓ '+compactSpeed(n.rx_speed)+' ↑ '+compactSpeed(n.tx_speed):''].filter(Boolean);
  const listStat=online?parts.join(' · '):'';
  return cardStart+header+(listStat?'<div class="node-list-summary">'+listStat+'</div>':'')+(cardFieldOn('list','traffic')&&has?'<div class="compact-month">'+billing.label+' '+planAmountGB(used/1000000000)+'</div>':'')+stabilityLine+alert+'</article>';
 }
 if(currentLayout==='compact'){
  const compactMonthly=quota>0&&has?
   '<div class="compact-month"><span>'+billing.label+' <b>'+planAmountGB(used/1000000000)+'</b> / '+planAmountGB(period.quota_gb)+'</span><span>'+percentLabel(ratio)+'</span></div><div class="compact-quota"><i class="'+(ratio>=100?'danger':ratio>=80?'warn':'')+'" style="width:'+clamp.toFixed(1)+'%"></i></div>':
   has?'<div class="compact-month"><span>'+billing.label+'流量</span><b>'+planAmountGB(used/1000000000)+'</b></div>':'';
  return cardStart+header+(chosen.length?metrics:'')+speedBlock+(cardFieldOn('compact','price')?priceRow:'')+(cardFieldOn('compact','traffic')?compactMonthly:'')+(cardFieldOn('compact','boot')?bootLine:'')+stabilityLine+routerInfo+alert+'</article>';
 }
 const visibleTags=cardFieldOn('cards','tags')?labels:'';
 const visibleTraffic=cardFieldOn('cards','traffic')?(quotaBar||(has?'<div class="compact-month"><span>'+billing.label+'流量</span><b>'+planAmountGB(used/1000000000)+'</b></div>':'')):'';
 const networkMeta=visibleTags||visibleTraffic?'<div class="card-network-meta">'+visibleTags+visibleTraffic+'</div>':'';
 return cardStart+header+(chosen.length?metrics:'')+speedBlock+(cardFieldOn('cards','cumulative')?cumulative:'')+networkMeta+(cardFieldOn('cards','price')?priceRow:'')+(cardFieldOn('cards','boot')?bootLine:'')+stabilityLine+routerInfo+alert+'</article>';
}
async function alertsLoad(){try{const r=await fetch('/api/v1/alerts');if(!r.ok)return;const d=await r.json(),a=d.settings;$('a-offline').value=a.offline_seconds;$('a-cpu').value=a.cpu_threshold;$('a-memory').value=a.memory_threshold;$('a-disk').value=a.disk_threshold;$('a-duration').value=a.duration_seconds;$('a-webhook').value=a.webhook||'';renderAlerts(d.events)}catch(e){$('alerts-status').textContent=e.message}}
function alertAge(start,end){const seconds=Math.max(0,Math.floor((end||Date.now()/1000)-start));return seconds<60?seconds+'秒':seconds<3600?Math.floor(seconds/60)+'分钟':seconds<86400?Math.floor(seconds/3600)+'小时':Math.floor(seconds/86400)+'天'}
function alertName(k){return ({offline:'节点离线',cpu:'CPU 使用率过高',memory:'内存使用率过高',disk:'磁盘使用率过高',network:'Monitor TCP 连接不稳定',quota_80:'月流量达到 80%',quota_90:'月流量达到 90%',quota_100:'月流量达到 100%',expiry_30:'30 天内到期',expiry_15:'15 天内到期',expiry_7:'7 天内到期',expiry_overdue:'服务器已到期',storage_low:'Server 磁盘空间不足'})[k]||k}
let lastAlertEvents=[],alertFilter='active';
document.querySelectorAll('[data-alert-mode]').forEach(button=>button.addEventListener('click',()=>{
 alertFilter=button.dataset.alertMode;renderAlerts(lastAlertEvents);
}));
function renderAlerts(items){
 lastAlertEvents=Array.isArray(items)?items:[];
 renderOverviewNodes();
 const active=lastAlertEvents.filter(e=>!e.end).length;
 const recovered=lastAlertEvents.length-active;
 $('alert-summary').textContent=active+' 条告警中 · '+recovered+' 条已恢复';
 document.querySelectorAll('[data-alert-mode]').forEach(b=>{const selected=b.dataset.alertMode===alertFilter;b.classList.toggle('selected',selected);b.setAttribute('aria-pressed',String(selected))});
 const root=$('alert-events');root.replaceChildren();
 const visible=lastAlertEvents.filter(e=>alertFilter==='all'||(alertFilter==='active'?!e.end:!!e.end));
 if(!visible.length){const empty=document.createElement('div');empty.className='event-empty';empty.textContent=alertFilter==='active'?'目前没有未恢复的告警':alertFilter==='recovered'?'暂无已恢复记录':'暂无告警记录';root.append(empty);return}
 for(const e of visible.slice(0,60)){
  const item=document.createElement('div');item.className='event-item'+(e.end?' recovered':'');
  const dot=document.createElement('span');dot.className='event-dot';
  const content=document.createElement('div');content.className='event-content';
  const title=document.createElement('strong');title.textContent=alertName(e.kind);
  const sub=document.createElement('small');const n=cachedNodes.find(n=>n.name===e.node);
  sub.textContent=(n?(n.display_name||n.hostname||n.name):(e.node||'Monitor Server'))+' · '+new Date(e.start*1000).toLocaleString()+' · '+(e.end?'持续':'已持续')+' '+alertAge(e.start,e.end);
  content.append(title,sub);
  const status=document.createElement('span');status.className='event-status';status.textContent=e.end?'已恢复':'告警中';
  item.append(dot,content,status);root.append(item)
 }
}

$('alerts-form').addEventListener('submit',async e=>{e.preventDefault();const payload={offline_seconds:Number($('a-offline').value),cpu_threshold:Number($('a-cpu').value),memory_threshold:Number($('a-memory').value),disk_threshold:Number($('a-disk').value),duration_seconds:Number($('a-duration').value),webhook:$('a-webhook').value.trim()};try{const r=await fetch('/api/v1/alerts',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});if(!r.ok)throw Error(await r.text());$('alerts-status').textContent='已保存'}catch(err){$('alerts-status').textContent=err.message}});
let selectedNode=null;
let uptimeFetchTicket=0,bootStabilityTicket=0;
function stabilityNumber(v){return typeof v==='number'&&Number.isSafeInteger(v)&&v>=0?v:null}
function stabilityTime(v){return typeof v==='number'&&v>0?nodeBootDate(v*1000,true)||'—':'—'}
function stabilityDuration(v){if(!Number.isFinite(v)||v<0)return '—';let s=Math.floor(v);const d=Math.floor(s/86400),h=Math.floor(s%86400/3600),m=Math.floor(s%3600/60);return (d?d+'天 ':'')+(h?h+'小时 ':'')+(m?m+'分 ':'')+(s%60||(!d&&!h&&!m)?s%60+'秒':'')}
function renderBootCard(n){
 const v=n.boot_stability,count=stabilityNumber(v?.gap_count),overlap=stabilityNumber(v?.server_overlap_count);
 if(!v||count===null||overlap===null||overlap>count||!(v.last_seen>v.first_seen))return '<div class="boot-card-line"><span>开机观测中断</span><strong>暂无统计</strong></div>';
 const hint='从 '+stabilityTime(v.first_seen)+' 开始记录；'+overlap+' 次与 Server 观测中断重叠；不等于实际断网';
 return '<div class="boot-card-line" title="'+esc(hint)+'"><span>开机观测中断</span><strong>'+count+' 次'+(overlap?' · Server相关 '+overlap+' 次':'')+'</strong></div>';
}
const stabilityRootIDs=['boot-stability-current','boot-stability-events','boot-stability-cycles','boot-stability-history','boot-stability-agent'];
function stabilityText(text){return '<p class="field-hint">'+esc(text)+'</p>'}
function stabilityKPI(label,value){return '<div><small>'+esc(label)+'</small><strong>'+esc(value)+'</strong></div>'}
function stabilityGrid(items){return '<div class="boot-stability-grid">'+items.map(x=>stabilityKPI(x[0],x[1])).join('')+'</div>'}
function stabilityRow(label,sub,value){return '<div class="boot-stability-row"><div><strong>'+esc(label)+'</strong><small>'+esc(sub)+'</small></div><span>'+esc(value)+'</span></div>'}
function renderPersistentStability(data){
 const c=data?.current;
 if(!c){
  $('boot-stability-current').innerHTML=stabilityText('尚无有效开机观测周期；等待有效上报，不能判断为零次中断。');
 }else{
  const hasCoverage=Number(c.last_seen)>Number(c.first_seen),count=stabilityNumber(c.gap_count),overlap=stabilityNumber(c.server_overlap_count);
  const countText=v=>hasCoverage&&v!==null?String(v)+' 次':'—';
  $('boot-stability-current').innerHTML=stabilityText('开机时间（估算）：'+stabilityTime(c.boot_estimate)+' · '+(c.boot_id?'系统 boot ID 已识别':'uptime 连续性估算')+'；统计从 '+stabilityTime(c.first_seen)+' 到 '+stabilityTime(c.last_seen)+'，不是完整开机历史。')+
   stabilityGrid([['最后上报时系统已运行',stabilityDuration(c.last_uptime)],['已恢复上报中断',countText(count)],['累计上报间隔',hasCoverage?stabilityDuration(c.gap_seconds):'—'],['最长上报间隔',hasCoverage?stabilityDuration(c.longest_gap_seconds):'—'],['Server 时段重叠次数',countText(overlap)],['重叠时长',hasCoverage?stabilityDuration(c.server_overlap_seconds):'—']])+
   stabilityText('当前中断判定阈值 '+(stabilityNumber(data.threshold_seconds)??60)+' 秒（最低60秒，慢速上报自动提高；历史事件按当时阈值统计）；Server 运行观测起点：'+stabilityTime(data.server_observed_since))+
   (Number(data.unconfirmed_seconds)>0?stabilityText('尚未确认恢复：自 '+stabilityTime(data.unconfirmed_since)+' 起 '+stabilityDuration(data.unconfirmed_seconds)+'；不计入已恢复累计。'):'');
 }
 const gaps=Array.isArray(data?.recent_gaps)?data.recent_gaps:[];
 $('boot-stability-events').innerHTML='<h4>最近已恢复中断（最多20次）</h4>'+(gaps.length?gaps.map(g=>stabilityRow(g.cause==='server_overlap'?'与 Server 观测时段重叠':'原因未知',stabilityTime(g.start)+' → '+stabilityTime(g.end),stabilityDuration(g.seconds))).join(''):stabilityText('暂无已保存中断明细'));
 const previous=Array.isArray(data?.previous)?data.previous:[];
 const reasons={uptime_reset:'uptime 重置',boot_id_changed:'系统 boot ID 变化',continuity_uncertain:'连续性不确定',uptime_unavailable:'uptime 缺失',credential_rebound:'节点重新绑定',identity_revoked:'节点撤销',identity_renamed:'节点身份变更'};
 $('boot-stability-cycles').innerHTML='<h4>此前观测周期（最多15个）</h4>'+(previous.length?previous.map(x=>stabilityRow(reasons[x.close_reason]||'周期结束',stabilityTime(x.first_seen)+' → '+stabilityTime(x.last_seen),(x.last_seen>x.first_seen?String(stabilityNumber(x.gap_count)??'—')+' 次 · '+stabilityDuration(x.gap_seconds):'观测不足'))).join(''):stabilityText('暂无此前周期'));
}
function renderRetainedStability(data){
 if(!data?.available){$('boot-stability-history').innerHTML=stabilityText('暂无足够的历史心跳数据，不能判断为零次中断。');return}
 const percent=typeof data.heartbeat_percent==='number'?data.heartbeat_percent.toFixed(2)+'%':'样本不足';
 const network=stabilityNumber(data.recorded_network_alerts);
 $('boot-stability-history').innerHTML=stabilityText('覆盖 '+stabilityTime(data.coverage_start)+' 至 '+stabilityTime(data.coverage_end)+(data.history_limited||data.leading_unknown?'；此前历史不完整':'')+'。分钟级缺失不代表精确断网时长。')+
  stabilityGrid([['心跳分钟覆盖率',percent],['缺失区间',String(stabilityNumber(data.gap_count)??'—')+' 次'],['累计缺失分钟',String(stabilityNumber(data.missing_minutes)??'—')+' 分钟'],['最长缺失区间',String(stabilityNumber(data.longest_gap_minutes)??'—')+' 分钟'],['已记录网络告警',network===null?'未统计':network+' 次']])+
  stabilityText('网络告警受旧版探测、告警阈值及维护策略限制；零条告警并非零次断网。历史统计与新版累计有重叠，不相加。')+
  (Array.isArray(data.recent_gaps)?data.recent_gaps.map(g=>stabilityRow('历史心跳缺失（估算）',stabilityTime(g.start)+' → '+stabilityTime(g.end),String(stabilityNumber(g.missing_minutes)??'—')+' 分钟')).join(''):'');
}
function renderAgentStability(events,current){
 const root=$('boot-stability-agent'),all=Array.isArray(events)?events:[];
 if(!all.length){root.innerHTML=stabilityText('暂无已补传证据。旧 Agent、记录缺失或未恢复均可能导致无记录，不能判断为零次断网。');return}
 const labels={transport:'传输失败',http:'HTTP 异常',mixed:'混合故障'};
 const matched=e=>Boolean(current?.boot_id&&e.boot_id===current.boot_id&&Number(e.start_uptime)>=Number(current.first_seen)-Number(current.boot_estimate)&&Number(e.end_uptime)<=Number(current.last_uptime)+15);
 const confirmed=all.filter(matched);
 const summary=current?.boot_id?stabilityText('本观测周期内可匹配的保留证据：'+confirmed.length+' 条（传输 '+confirmed.filter(e=>e.kind==='transport').length+' · HTTP '+confirmed.filter(e=>e.kind==='http').length+' · 混合 '+confirmed.filter(e=>e.kind==='mixed').length+'）。这不是完整累计次数。'):stabilityText('缺少稳定 boot ID，无法可靠地把本地证据归入本次开机周期。');
 root.innerHTML=summary+stabilityText('以下展示最近 '+Math.min(20,all.length)+' / '+all.length+' 条保留证据；时间来自 Agent，可能有时钟偏差。')+all.slice(0,20).map(e=>stabilityRow((labels[e.kind]||'未知故障')+(matched(e)?' · 本观测周期':' · 周期未匹配')+(e.interrupted?' · 连续性不确定':''),stabilityTime(e.start)+' → '+stabilityTime(e.end),stabilityDuration(Number(e.end)-Number(e.start)))).join('');
}
async function loadBootStability(name){
 const ticket=++bootStabilityTicket;
 const active=()=>ticket===bootStabilityTicket&&selectedNode===name&&!$('view-detail').hidden&&!$('detail-network').hidden;
 const status=$('boot-stability-status'),button=$('boot-stability-refresh');
 stabilityRootIDs.forEach(id=>$(id).replaceChildren());status.textContent='正在读取稳定性统计…';button.disabled=true;
 const get=async path=>{const r=await fetch('/api/v1/'+path+'?name='+encodeURIComponent(name),{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);return r.json()};
 const [cycles,history,agent]=await Promise.allSettled([get('boot-cycles'),get('boot-stability'),get('agent-stability')]);
 if(!active())return;
 const failures=[];
 if(cycles.status==='fulfilled')renderPersistentStability(cycles.value);else{$('boot-stability-current').innerHTML=stabilityText('开机周期统计暂不可用');failures.push('开机周期')}
 if(history.status==='fulfilled')renderRetainedStability(history.value);else{$('boot-stability-history').innerHTML=stabilityText('历史心跳统计暂不可用');failures.push('历史心跳')}
 if(agent.status==='fulfilled')renderAgentStability(agent.value,cycles.status==='fulfilled'?cycles.value.current:null);else{$('boot-stability-agent').innerHTML=stabilityText('Agent 证据暂不可用');failures.push('Agent 证据')}
 status.textContent=failures.length?'部分数据不可用：'+failures.join('、'):'已更新 · '+new Date().toLocaleTimeString();button.disabled=false;
}
$('boot-stability-refresh').addEventListener('click',()=>{if(selectedNode)loadBootStability(selectedNode)});

async function loadUptime(name){
 const ticket=++uptimeFetchTicket,root=$('uptime-windows');
 root.textContent='正在计算心跳覆盖率…';
 try{
  const response=await fetch('/api/v1/uptime?name='+encodeURIComponent(name),{cache:'no-store'});
  if(!response.ok)throw Error('HTTP '+response.status);
  const windows=await response.json();
  if(ticket!==uptimeFetchTicket||selectedNode!==name)return;
  root.replaceChildren();
  for(const w of windows){
   const cell=document.createElement('div'),small=document.createElement('small'),strong=document.createElement('strong');
   small.textContent=({24:'24 小时',168:'7 天',720:'30 天',8760:'365 天'})[w.hours]||w.hours+' 小时';
   strong.textContent=w.percent===null?'样本不足':w.percent.toFixed(1)+'%';
   cell.title=w.observed_minutes+' / '+w.expected_minutes+' 分钟有上报';
   cell.append(small,strong);root.append(cell);
  }
 }catch(error){if(ticket===uptimeFetchTicket&&selectedNode===name)root.textContent='在线率暂不可用：'+error.message}
}
function openNode(name){selectedNode=name;switchDetailTab('performance');switchView('detail');updateDetail();window.scrollTo(0,0)}
function detailRow(label,value){return '<div><span class="muted">'+esc(label)+'</span><br><strong>'+esc(value)+'</strong></div>'}
function renderFixedDisks(n){
 const panel=$('detail-fixed-disks-panel'),root=$('detail-fixed-disks');
 const disks=Array.isArray(n.fixed_disks)?n.fixed_disks.filter(d=>/^[A-Z]:$/.test(d.drive)&&Number.isFinite(d.total)&&Number.isFinite(d.used)&&d.total>0&&d.used>=0&&d.used<=d.total):[];
 panel.hidden=!disks.length;root.replaceChildren();
 for(const d of disks){
  const cell=document.createElement('div'),label=document.createElement('small'),value=document.createElement('strong'),sub=document.createElement('small'),bar=document.createElement('progress');
  const percent=d.used/d.total*100;
  label.textContent=d.drive+' 固定卷';value.textContent=formatBytes(d.used)+' / '+formatBytes(d.total);
  sub.textContent='剩余 '+formatBytes(d.total-d.used)+' · '+percent.toFixed(1)+'% 已用';
  bar.max=100;bar.value=percent;bar.setAttribute('aria-label',d.drive+' 使用率');bar.style.width='100%';
  cell.append(label,value,bar,sub);root.append(cell);
 }
}
function updateDetail(){if(!selectedNode)return;const n=cachedNodes.find(x=>x.name===selectedNode);if(!n){renderFixedDisks({});$('detail-title').textContent='节点不存在';$('detail-status').textContent='此节点可能已删除';return}
$('detail-title').textContent=n.display_name||n.name;$('detail-subtitle').textContent=[n.location,n.name].filter(Boolean).join(' · ');
$('detail-status').dataset.state=n.online?'online':(!n.last_seen||Date.parse(n.last_seen)<=0?'pending':'offline');$('detail-status').textContent=n.online?'● 在线 · 监控数据实时更新':(!n.last_seen||Date.parse(n.last_seen)<=0?'◌ 等待首次上报':'● 离线 · 最后上报 '+new Date(n.last_seen).toLocaleString());
const fresh=n.online&&n.network_checked_at&&Date.now()/1000-n.network_checked_at<180;
$('network-rtt').textContent=fresh&&n.network_rtt_ms!=null?Number(n.network_rtt_ms).toFixed(1)+' ms':'—';
$('network-fail').textContent=fresh&&n.network_failure_percent!=null?Number(n.network_failure_percent).toFixed(0)+'%':'—';
$('network-icmp-loss').textContent=fresh&&n.network_icmp_loss_percent!=null?Number(n.network_icmp_loss_percent).toFixed(0)+'%':'未检测';
$('network-time').textContent=fresh?new Date(n.network_checked_at*1000).toLocaleTimeString():'暂无有效探测';

$('detail-metrics').innerHTML=[['CPU',n.cpu,'cpu'],['内存',n.memory,'memory'],['磁盘',n.disk,'disk']].map(x=>{const value=Math.max(0,Math.min(100,Number(x[1])||0));return '<div class="detail-metric-'+x[2]+'"><small>'+x[0]+'</small><strong>'+(n.online?value.toFixed(1)+'%':'—')+'</strong><div class="detail-meter"><i style="width:'+(n.online?value:0)+'%"></i></div></div>'}).join('');
renderFixedDisks(n);
$('detail-addresses').innerHTML=(n.wan_ip_source==='netifd'?detailRow('WAN IPv4',n.wan_ipv4||'未检测到')+detailRow('公网 IPv4（WAN）',n.public_ipv4||(n.wan_ipv4?'无直接公网地址':'未检测到'))+detailRow('WAN IPv6',n.wan_ipv6||'未检测到')+detailRow('公网 IPv6（WAN）',n.public_ipv6||(n.wan_ipv6?'无全球公网地址':'未检测到'))+detailRow('IPv6-PD 委派前缀',n.wan_ipv6_pd||'未检测到'):detailRow('公网 IPv4（出站）',n.public_ipv4||'未检测到')+detailRow('公网 IPv6（出站）',n.public_ipv6||'未检测到'))+detailRow('服务器位置',n.location||'尚未定位')+detailRow('位置来源',({manual:'手动覆盖',ip:'公网 IP 自动识别',wan_ipv6:'WAN IPv6 自动识别',wan_ipv4:'WAN IPv4 自动识别',wan_history:'历史 WAN 定位（待更新）'}[n.location_source]||'未识别'))+detailRow('定位 IP',n.public_ip||'—');
$('detail-info').innerHTML=detailRow('主机名',n.hostname||'—')+detailRow('系统发行版',n.os||'—')+detailRow('架构',n.arch||'—')+detailRow('Agent 版本',n.agent_version||'未上报')+detailRow('运行时长',n.uptime?stabilityDuration(n.uptime):'—')+detailRow('最后上报',n.last_seen?new Date(n.last_seen).toLocaleString():'—')+(n.notes?detailRow('备注',n.notes):'');
$('detail-hardware').innerHTML=detailRow('CPU 逻辑核心',n.cpu_cores>0?n.cpu_cores+' C':'—')+detailRow('CPU 型号',n.cpu_model||'—')+(n.temperature_c!=null?detailRow('CPU 温度',Number(n.temperature_c).toFixed(1)+' °C'):'')+detailRow('负载 1/5/15 分钟',[n.load1,n.load5,n.load15].every(x=>x!==undefined)?[n.load1,n.load5,n.load15].map(x=>Number(x).toFixed(2)).join(' / '):'—')+detailRow('内存使用',n.memory_total>0?capacity(n.memory_used)+' / '+capacity(n.memory_total):'—')+detailRow('Swap',n.swap_total>0?capacity(n.swap_used)+' / '+capacity(n.swap_total):'无或未上报')+detailRow('磁盘使用',n.disk_total>0?capacity(n.disk_used)+' / '+capacity(n.disk_total):'—')+(n.os&&n.os.startsWith('OpenWrt')&&n.disk_total>0?detailRow('Overlay 可写剩余',formatBytes(Math.max(0,n.disk_total-n.disk_used))):'');
const p=trafficPeriods[n.name];$('detail-network-info').innerHTML=detailRow('实时下载',n.online?formatBytes(n.rx_speed)+'/s':'—')+detailRow('实时上传',n.online?formatBytes(n.tx_speed)+'/s':'—')+(n.wan_interface?detailRow('WAN 接口',n.wan_interface):'')+(n.wan6_interface?detailRow('WAN6 接口',n.wan6_interface):'')+(n.wan_uptime!=null?detailRow('WAN 连接时长（最近接口查询）',stabilityDuration(n.wan_uptime)):'')+(n.lan_neighbors!=null?detailRow('LAN IPv4 已解析邻居',n.lan_neighbors):'')+(n.conntrack_count!=null?detailRow('连接跟踪',n.conntrack_count+(n.conntrack_max!=null?' / '+n.conntrack_max:'')):'')+(n.conntrack_count!=null&&n.conntrack_max>0?detailRow('连接跟踪使用率',(100*n.conntrack_count/n.conntrack_max).toFixed(1)+'%'):'')+detailRow('累计接收（网卡计数）',formatBytes(n.rx_bytes))+detailRow('累计发送（网卡计数）',formatBytes(n.tx_bytes))+detailRow('今日流量',p&&p.has_samples?formatBytes(p.today_rx+p.today_tx):'—')+detailRow('本月流量',p&&p.has_samples?formatBytes(p.month_rx+p.month_tx):'—')+ (p&&Number(p.reset_day)>1?detailRow('本期套餐流量',p.cycle_has_samples?formatBytes((Number(p.cycle_rx)||0)+(Number(p.cycle_tx)||0)):'—')+detailRow('套餐重置日','每月 '+p.reset_day+' 日（短月取月末）')+detailRow('套餐周期',cycleDate(p.cycle_start,p.timezone)+' 至 '+cycleDate(p.cycle_end,p.timezone)+'（不含结束日）'):'')+detailRow('统计时区',p?p.timezone||'UTC':'UTC')+detailRow('月流量额度',p&&p.quota_gb>0?p.quota_gb+' GB':'未设置')+detailRow('磁盘读取',n.online?formatBytes(n.disk_read_speed)+'/s':'—')+detailRow('磁盘写入',n.online?formatBytes(n.disk_write_speed)+'/s':'—');
}
async function updateDetailHistory(){if(!selectedNode||document.hidden||$('view-detail').hidden||$('detail-performance').hidden)return;const ticket=++detailHistorySequence,name=selectedNode,hours=$('detail-hours').value;try{const rs=await Promise.all([fetch('/api/v1/history?name='+encodeURIComponent(name)+'&hours='+hours),fetch('/api/v1/traffic?name='+encodeURIComponent(name)+'&hours='+(hours==='8760'?'720':hours))]);if(!rs.every(r=>r.ok))throw Error('数据接口异常');const points=await rs[0].json(),traffic=await rs[1].json();if(ticket!==detailHistorySequence||selectedNode!==name||$('detail-hours').value!==hours||$('view-detail').hidden||$('detail-performance').hidden)return;detailChartPoints=points;detailChartCursor=-1;$('detail-point').textContent=points.length?'触摸图表查看 CPU、内存和磁盘':'当前时间段没有监控采样';paintResourceChart($('detail-chart'),points,['cpu','memory','disk'],hours);
$('detail-chart-status').textContent='CPU（蓝） · 内存（紫） · 磁盘（青） · '+points.length+' 个区间';
$('detail-traffic').textContent='接收 ↓ '+formatBytes(traffic.rx)+'　发送 ↑ '+formatBytes(traffic.tx)+'（采样估算）'}catch(e){if(ticket===detailHistorySequence){detailChartPoints=[];paintResourceChart($('detail-chart'),[],['cpu','memory','disk'],hours);$('detail-point').textContent='历史数据暂不可用';$('detail-chart-status').textContent='历史数据加载失败：'+e.message}}}
$('nodes').addEventListener('click',e=>{
 const info=e.target.closest('.node-info-trigger');
 if(info){
  e.stopPropagation();const id=info.dataset.infoNode;
  if(quickInfoNode===id&&quickInfoPinned)hideNodeInfo();else showNodeInfo(id,true);
  return;
 }
 const card=e.target.closest('[data-node]');if(card){hideNodeInfo();openNode(card.dataset.node)}
});
$('nodes').addEventListener('keydown',e=>{
 if(e.target.closest('.node-info-trigger'))return;
 if(e.key==='Enter'||e.key===' '){const card=e.target.closest('[data-node]');if(card){e.preventDefault();hideNodeInfo();openNode(card.dataset.node)}}
});
$('nodes').addEventListener('pointerover',e=>{
 const button=e.target.closest('.node-info-trigger');
 // Narrow layouts use a modal sheet with a backdrop: hovering must never
 // open it before the user's click/tap can reach the information button.
 if(button&&e.pointerType==='mouse'&&!quickInfoPinned&&!window.matchMedia('(max-width:779px)').matches)showNodeInfo(button.dataset.infoNode,false);
});
$('nodes').addEventListener('pointerout',e=>{
 const button=e.target.closest('.node-info-trigger');
 if(button&&!button.contains(e.relatedTarget))scheduleHideNodeInfo();
});
$('node-quick-info').addEventListener('pointerenter',()=>clearTimeout(quickInfoTimer));
$('node-quick-info').addEventListener('pointerleave',scheduleHideNodeInfo);
$('node-info-backdrop').addEventListener('click',hideNodeInfo);
$('node-quick-info').addEventListener('click',e=>{if(e.target.closest('.node-info-close'))hideNodeInfo();e.stopPropagation()});
document.addEventListener('click',e=>{
 if(!e.target.closest('.node-info-trigger')&&!e.target.closest('#node-quick-info'))hideNodeInfo();
});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&quickInfoNode)hideNodeInfo()});
window.addEventListener('scroll',()=>{if(quickInfoNode)positionNodeInfo()},{passive:true,capture:true});
window.addEventListener('resize',()=>{if(quickInfoNode)positionNodeInfo()});

function switchDetailTab(tab){if(tab!=='network'){bootStabilityTicket++;$('boot-stability-refresh').disabled=false}document.querySelectorAll('.detail-tab').forEach(b=>{const on=b.dataset.detailTab===tab;b.classList.toggle('selected',on);b.setAttribute('aria-selected',String(on));b.tabIndex=0});document.querySelectorAll('.detail-pane').forEach(p=>p.hidden=p.id!=='detail-'+tab)}
document.querySelectorAll('.detail-tab').forEach(b=>b.addEventListener('click',()=>{switchDetailTab(b.dataset.detailTab);if(b.dataset.detailTab==='network'&&selectedNode){loadUptime(selectedNode);loadBootStability(selectedNode)}if(b.dataset.detailTab==='performance')updateDetailHistory()}));
switchDetailTab('performance');
$('refresh-alerts').addEventListener('click',refreshAlertEvents);
$('detail-back').addEventListener('click',()=>switchView('overview'));
$('detail-hours').addEventListener('change',updateDetailHistory);
async function loadNodeLimits(){try{const r=await fetch('/api/v1/node-limits',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);nodeLimitsCache=await r.json();fillLimitsForm();if($('metadata-name').value&&!$('metadata-dialog').open)fillPlanLimits($('metadata-name').value)}catch(e){$('limit-status').textContent='加载失败：'+e.message}}
function fillLimitsForm(){const name=$('limit-name').value;if(!name)return;const v=nodeLimitsCache[name]||{};$('limit-timezone').value=v.timezone||'UTC';$('limit-quota').value=v.quota_gb||0;$('limit-reset-day').value=v.reset_day||1;$('limit-expires').value=v.expires_on||''}
$('limit-name').addEventListener('change',fillLimitsForm);
$('node-limits-form').addEventListener('submit',async e=>{e.preventDefault();const payload={name:$('limit-name').value,timezone:$('limit-timezone').value.trim(),quota_gb:Number($('limit-quota').value),reset_day:Number($('limit-reset-day').value),expires_on:$('limit-expires').value};try{const r=await fetch('/api/v1/node-limits',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});if(!r.ok)throw Error(await r.text());$('limit-status').textContent='已保存';await loadNodeLimits();await refreshPeriods()}catch(err){$('limit-status').textContent='保存失败：'+err.message}});
function confirmPendingEdits(){const rows=$('node-editor-list');if(rows.dataset.dirty==='true'){if(!confirm('节点资料尚未保存，确定放弃修改吗？'))return false;rows.dataset.dirty='false';renderNodeEditorRows(cachedNodes,true)}return true}
window.addEventListener('beforeunload',e=>{if($('node-editor-list').dataset.dirty==='true'){e.preventDefault();e.returnValue=''}});
let currentView='overview',overviewScrollY=0;
function switchView(view){if(view!=='settings'&&!$('view-settings').hidden&&!confirmPendingEdits())return;closeAddMenu();if(currentView==='overview'&&view!=='overview')overviewScrollY=window.scrollY;if(view!=='overview'){closeNodeSearch();if(quickInfoNode)hideNodeInfo();}for(const el of document.querySelectorAll('.view'))el.hidden=el.id!=='view-'+view;for(const b of document.querySelectorAll('.nav-btn')){const active=b.dataset.view===view;b.classList.toggle('selected',active);b.setAttribute('aria-current',active?'page':'false')}if(view!=='statistics')historyFetchSequence++;if(view!=='detail'){detailHistorySequence++;bootStabilityTicket++;$('boot-stability-refresh').disabled=false}if(view==='statistics')drawHistory();if(view==='alerts')refreshAlertEvents();if(view==='detail')updateDetailHistory();if(view==='overview'&&currentView!=='overview')requestAnimationFrame(()=>window.scrollTo({top:overviewScrollY,behavior:'instant'}));currentView=view}
document.querySelectorAll('.nav-btn').forEach(b=>b.addEventListener('click',()=>switchView(b.dataset.view)));
async function refreshAlertEvents(){const ticket=++alertFetchSequence;try{const r=await fetch('/api/v1/alerts');if(!r.ok)throw Error('HTTP '+r.status);const data=await r.json();if(ticket!==alertFetchSequence)return;renderAlerts(data.events)}catch(e){if(ticket===alertFetchSequence&&!$('view-alerts').hidden)$('alert-summary').textContent='刷新失败 · 请稍后重试'}}
switchView('overview');async function refreshPeriods(){if(trafficFetchBusy)return;trafficFetchBusy=true;const ticket=++trafficFetchSequence;try{const r=await fetch('/api/v1/traffic-summary',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);const data=await r.json();if(ticket!==trafficFetchSequence)return;trafficPeriods=data;renderOverviewNodes();if(selectedNode)updateDetail()}catch(e){if(ticket===trafficFetchSequence&&$('updated').textContent.includes('加载中'))$('updated').textContent='流量数据暂不可用'}finally{trafficFetchBusy=false}}
// Pause background polling and refresh immediately when the page is visible.
let pollTimer,periodTimer,historyTimer,alertTimer;
function stopPolling(){[pollTimer,periodTimer,historyTimer,alertTimer].forEach(clearInterval)}
function startPolling(){
 stopPolling();if(document.hidden)return;
 pollTimer=setInterval(refresh,5000);periodTimer=setInterval(refreshPeriods,15000);
 historyTimer=setInterval(()=>{if(currentView==='statistics')drawHistory();if(currentView==='detail')updateDetailHistory()},30000);
 alertTimer=setInterval(refreshAlertEvents,30000);
}
document.addEventListener('visibilitychange',()=>{
 if(document.hidden){stopPolling();return}
 refresh();refreshPeriods();refreshAlertEvents();
 if(currentView==='statistics')drawHistory();if(currentView==='detail')updateDetailHistory();startPolling();
});
$('overview-refresh').addEventListener('click',async()=>{const b=$('overview-refresh');b.disabled=true;try{await Promise.all([refresh(),refreshPeriods(),refreshAlertEvents()])}finally{b.disabled=false}});
let storageBusy=false,storageBefore='',storageSelected='';
function storageKPI(label,value,note){return '<div class="storage-kpi"><small>'+esc(label)+'</small><strong>'+esc(value)+'</strong><span>'+esc(note)+'</span></div>'}
function budgetLine(label,used,limit){
 const known=Number.isFinite(used)&&Number.isFinite(limit)&&limit>0,pct=known?used/limit*100:0;
 return '<div class="budget-row"><div><span>'+esc(label)+'</span><strong>'+(known?esc(formatBytes(used)+' / '+formatBytes(limit)):'未知')+'</strong></div><div class="budget-track"><i class="'+(pct>=100?'over':'')+'" style="width:'+Math.max(0,Math.min(100,pct))+'%"></i></div><small>'+(known?Math.round(pct)+'%'+(pct>=100?' · 超过软上限':''):'尚无可用统计')+'</small></div>'
}
async function refreshStorage(){
 if(storageBusy||$('settings-storage').hidden)return;storageBusy=true;
 const sel=$('storage-node'),old=sel.value;sel.replaceChildren(...cachedNodes.map(n=>new Option(n.display_name||n.name,n.name)));if(cachedNodes.some(n=>n.name===old))sel.value=old;
 try{const r=await fetch('/api/v1/storage',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);const s=await r.json();
 $('storage-status').textContent=s.history_paused?'资源历史暂停：'+({disk_low:'磁盘空间不足',database_budget:'数据库软上限',storage_check_failed:'容量检查失败'}[s.pause_reason]||s.pause_reason):s.low?'警告：Server 磁盘空间不足':'存储状态 · '+new Date().toLocaleTimeString();
 const effective=Math.max(0,s.db_bytes-s.free_page_bytes);
 $('storage-status').dataset.state=s.history_paused||s.low?'warning':'ok';
 $('storage-kpis').innerHTML=storageKPI('数据库文件',formatBytes(s.db_bytes),'含库内可复用页')+storageKPI('有效数据',formatBytes(effective),'可复用 '+formatBytes(s.free_page_bytes))+storageKPI('备份目录',s.backup_bytes==null?'未知':formatBytes(s.backup_bytes),'托管 '+(s.backup_count||0)+' 份')+storageKPI('磁盘剩余',s.disk_known?formatBytes(s.disk_free):'未知',s.disk_known?'总量 '+formatBytes(s.disk_total):'无法读取');
 $('storage-budget-bars').innerHTML=budgetLine('数据库有效页 + WAL',effective+Number(s.wal_bytes),s.db_limit_mb*1048576)+budgetLine('备份目录',s.backup_bytes==null?NaN:Number(s.backup_bytes),s.backup_limit_mb*1048576)+(s.disk_known?budgetLine('文件系统已用',s.disk_total-s.disk_free,s.disk_total):'');
 $('storage-values').innerHTML=[['数据库',formatBytes(s.db_bytes)],['数据库软上限',formatBytes(s.db_limit_mb*1048576)],['备份软上限',formatBytes(s.backup_limit_mb*1048576)+(s.backup_bytes!=null&&s.backup_bytes>s.backup_limit_mb*1048576?'（超额，恢复点优先）':'')],['WAL',formatBytes(s.wal_bytes)],['SHM',formatBytes(s.shm_bytes)],['库内可复用空间',formatBytes(s.free_page_bytes)],['磁盘剩余',s.disk_known?formatBytes(s.disk_free)+' / '+formatBytes(s.disk_total):'未知'],['空间回收',s.auto_vacuum===2?'增量回收':'旧库，需离线压缩'],['备份文件',s.backup_bytes==null?'尚无状态，请在 Server 查看':formatBytes(s.backup_bytes)+(s.backup_updated?' · '+s.backup_count+' 份 · '+new Date(s.backup_updated*1000).toLocaleString():'')],['托管备份',s.managed_backup_bytes==null?'未知':formatBytes(s.managed_backup_bytes)],['归档告警数量',s.archived_alerts]].map(x=>detailRow(x[0],x[1])).join('');
 }catch(e){$('storage-status').textContent='存储状态查询失败：'+e.message;$('storage-status').dataset.state='error'}finally{storageBusy=false}
}
async function loadDailyStorage(older){
 const name=$('storage-node').value;if(!name)return;if(!older||name!==storageSelected)storageBefore='';
 storageSelected=name;const before=storageBefore;
 try{const r=await fetch('/api/v1/traffic-daily?name='+encodeURIComponent(name)+'&before='+encodeURIComponent(before));if(!r.ok)throw Error('HTTP '+r.status);const rows=await r.json();if($('storage-node').value!==name||storageBefore!==before)return;
 const root=$('storage-daily-list');root.replaceChildren();for(const v of rows){const line=document.createElement('div');line.className='daily-traffic-row';line.innerHTML='<span>'+esc(v.day)+'</span><span>↓ '+esc(formatBytes(v.rx))+'</span><span>↑ '+esc(formatBytes(v.tx))+'</span>';root.append(line)}if(!rows.length)root.textContent='没有更多记录';else storageBefore=rows[rows.length-1].day;
 $('storage-older').disabled=rows.length<366;
 }catch(e){$('storage-daily-list').textContent='查询失败：'+e.message}
}
let storagePolicies=null;
function updateStorageModeCards(){const mode=$('storage-mode').value;document.querySelectorAll('[data-storage-mode]').forEach(b=>{const on=b.dataset.storageMode===mode;b.classList.toggle('selected',on);b.setAttribute('aria-pressed',String(on))})}
function renderStoragePolicy(){
 if(!storagePolicies)return;
 const name=$('storage-policy-node').value,g=storagePolicies.global,v=name?storagePolicies.nodes[name]:g;
 $('storage-mode').querySelector('option[value="inherit"]').disabled=!name;
 $('storage-mode').value=v?v.mode:'inherit';
 $('storage-days').value=v?v.days:g.days;
 $('storage-days').disabled=$('storage-mode').value==='inherit'||$('storage-mode').value==='minimal';
 $('storage-global-limits').hidden=!!name;
 $('storage-db-limit').value=g.db_limit_mb;$('storage-backup-limit').value=g.backup_limit_mb;
 updateStorageModeCards();$('storage-policy-save').disabled=false;
}
async function loadStoragePolicy(){
 $('storage-policy-save').disabled=true;
 try{const r=await fetch('/api/v1/storage-policy',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);storagePolicies=await r.json();
 const sel=$('storage-policy-node'),old=sel.value;sel.replaceChildren(new Option('全局默认',''),...cachedNodes.map(n=>new Option(n.display_name||n.name,n.name)));if(cachedNodes.some(n=>n.name===old))sel.value=old;renderStoragePolicy();
 }catch(e){$('storage-policy-status').textContent='策略读取失败：'+e.message}
}
$('storage-policy-node').addEventListener('change',renderStoragePolicy);
$('storage-mode').addEventListener('change',()=>{const v=$('storage-mode').value;$('storage-days').disabled=v==='minimal'||v==='inherit';if(v==='light')$('storage-days').value=30;if(v==='full')$('storage-days').value=365;updateStorageModeCards()});
document.querySelectorAll('[data-storage-mode]').forEach(b=>b.addEventListener('click',()=>{$('storage-mode').value=b.dataset.storageMode;$('storage-mode').dispatchEvent(new Event('change',{bubbles:true}))}));
$('storage-policy-form').addEventListener('submit',async e=>{e.preventDefault();if(!storagePolicies)return;const mode=$('storage-mode').value,name=$('storage-policy-node').value;const data={name,mode,days:Number($('storage-days').value),db_limit_mb:Number($('storage-db-limit').value),backup_limit_mb:Number($('storage-backup-limit').value),inherit:mode==='inherit'};
 $('storage-policy-save').disabled=true;try{const r=await fetch('/api/v1/storage-policy',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});if(!r.ok)throw Error('HTTP '+r.status);$('storage-policy-status').dataset.state='ok';$('storage-policy-status').textContent='已保存，仅影响新采样；已有历史保留';await loadStoragePolicy();refreshStorage()}catch(e){$('storage-policy-status').dataset.state='error';$('storage-policy-status').textContent='保存失败：'+e.message;$('storage-policy-save').disabled=false}
});
$('storage-table-refresh').addEventListener('click',async()=>{const b=$('storage-table-refresh');b.disabled=true;try{const r=await fetch('/api/v1/storage-tables');if(!r.ok)throw Error('HTTP '+r.status);const rows=await r.json();const root=$('storage-tables');root.replaceChildren();const total=rows.reduce((n,r)=>n+Number(r.bytes||0),0),max=Math.max(1,...rows.map(r=>Number(r.bytes)||0));for(const v of rows){const d=document.createElement('div');d.className='storage-table-row';d.innerHTML='<span>'+esc(v.name)+'</span><div class="budget-track"><i style="width:'+(Number(v.bytes)/max*100)+'%"></i></div><strong>'+esc(formatBytes(v.bytes))+'</strong><small>'+((Number(v.bytes)/Math.max(1,total))*100).toFixed(1)+'%</small>';root.append(d)}if(!rows.length)root.textContent='暂无数据表统计'}catch(e){$('storage-tables').textContent='暂时无法查询实际页面占用：'+e.message}finally{b.disabled=false}});
$('storage-refresh').addEventListener('click',refreshStorage);
$('storage-daily').addEventListener('click',()=>loadDailyStorage(false));
$('storage-older').addEventListener('click',()=>loadDailyStorage(true));

let managementData=null,managementBusy=false;
const managementFields={offline:'offline_seconds',duration:'duration_seconds',cpu:'cpu_threshold',memory:'memory_threshold',disk:'disk_threshold'};
function localDateTimeInput(seconds){const d=new Date(seconds*1000);if(!Number.isFinite(d.getTime()))return '';return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16)}
function renderManagementPolicy(){
 if(!managementData)return;
 const name=$('management-node').value,p=managementData.policies[name]||{},g=managementData.global,over=Boolean(p.override);
 $('management-override').checked=over;
 for(const [id,key] of Object.entries(managementFields)){$('management-'+id).value=(over?p:g)[key];$('management-'+id).disabled=!over}
 const until=Number(p.maintenance_until)||0;
 $('management-until').value=until>Date.now()/1000?localDateTimeInput(until):'';
 $('management-current').textContent=until>Date.now()/1000?'维护中，至 '+new Date(until*1000).toLocaleString():'未开启维护';
 $('management-save').disabled=!name||managementBusy;
}
function renderNodeCosts(nodes){
 const root=$('node-cost-summary');if(!root||$('settings-nodes').hidden)return;
 const totals=new Map();let configured=0;
 for(const n of nodes){const p=n.profile||{},v=Number(p.price_value),currency=String(p.price_currency||'');if(!Number.isFinite(v)||v<=0||!currency)continue;const months={month:1,quarter:3,year:12};if(p.billing_cycle!=='one_time'&&!months[p.billing_cycle])continue;configured++;const t=totals.get(currency)||{monthly:0,once:0};if(p.billing_cycle==='one_time')t.once+=v;else t.monthly+=v/months[p.billing_cycle];totals.set(currency,t)}
 const money=(n,c)=>n.toLocaleString('zh-CN',{minimumFractionDigits:2,maximumFractionDigits:2})+' '+c;
 const markup=totals.size?[...totals].sort(([a],[b])=>a.localeCompare(b)).map(([c,t])=>storageKPI(c+' 月均',money(t.monthly,c),'年化 '+money(t.monthly*12,c)+' · 一次性 '+money(t.once,c))).join(''):'<p class="muted">暂无已填写费用的服务器</p>';
 const note='<p class="field-hint">已填写费用 '+configured+' / '+nodes.length+' 台；费用为套餐配置推算，不代表实际账单。</p>';
 if(root.dataset.rendered!==markup+note){root.innerHTML=markup+note;root.dataset.rendered=markup+note}
}
async function loadManagementPolicy(){
 if(managementBusy)return;managementBusy=true;$('management-save').disabled=true;$('management-refresh').disabled=true;
 try{const r=await fetch('/api/v1/management-policy',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);managementData=await r.json();
 const sel=$('management-node'),old=sel.value;sel.replaceChildren(...cachedNodes.map(n=>new Option(n.display_name||n.name,n.name)));if(cachedNodes.some(n=>n.name===old))sel.value=old;
 const audit=$('management-audit');audit.replaceChildren();for(const a of managementData.audit||[]){const d=document.createElement('div');d.textContent=new Date(a.at*1000).toLocaleString()+' · '+a.node+' · '+(managementAuditLabels[a.action]||a.action);audit.append(d)}if(!audit.childNodes.length)audit.textContent='暂无操作记录';
 $('management-status').textContent='已读取节点策略';
 }catch(e){managementData=null;$('management-status').textContent='读取失败：'+e.message}
 finally{managementBusy=false;$('management-refresh').disabled=false;renderManagementPolicy()}
}
$('management-refresh').addEventListener('click',loadManagementPolicy);
$('management-node').addEventListener('change',renderManagementPolicy);
$('management-override').addEventListener('change',()=>{for(const id of Object.keys(managementFields))$('management-'+id).disabled=!$('management-override').checked});
$('management-form').addEventListener('submit',async e=>{
 e.preventDefault();if(managementBusy||!managementData)return;
 const name=$('management-node').value,raw=$('management-until').value,until=raw?Math.floor(new Date(raw).getTime()/1000):0;
 if(raw&&(!Number.isFinite(until)||until<=Date.now()/1000||until>Date.now()/1000+7*86400)){$('management-status').textContent='请选择未来7天内的维护结束时间，或留空结束维护';return}
 const payload={name,override:$('management-override').checked,maintenance_until:until};
 for(const [id,key] of Object.entries(managementFields))payload[key]=Number($('management-'+id).value);
 managementBusy=true;$('management-save').disabled=true;$('management-refresh').disabled=true;
 try{const r=await fetch('/api/v1/management-policy',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});if(!r.ok)throw Error('HTTP '+r.status);managementBusy=false;await loadManagementPolicy();if(managementData)$('management-status').textContent='已保存节点策略'}
 catch(e){$('management-status').textContent='保存失败：'+e.message}
 finally{managementBusy=false;$('management-save').disabled=!managementData||!$('management-node').value;$('management-refresh').disabled=false}
});


let agentOpData=null,agentOpBusy=false;
const opLabels={queued:'等待领取',dispatched:'已下发，等待新进程连接',reconnected:'新进程已连接',expired:'未领取已过期',unknown:'结果未知，不自动重试',cancelled:'已取消',dropped:'队列已满，未发送'};
function renderAgentOperationAvailability(){
 const name=$('agent-op-node').value,available=Boolean(agentOpData&&agentOpData.available[name]);
 const latest=(agentOpData?.operations||[]).find(a=>a.node===name),cooldown=latest&&Date.now()/1000-latest.created<180;
 $('agent-op-availability').textContent=!available?'不可用：需在线、专属令牌及本地启用远程重启':cooldown?'操作冷却中，最近任务：'+(opLabels[latest.state]||latest.state):'支持 Linux Agent 重启';
 $('agent-op-restart').disabled=agentOpBusy||!available||Boolean(cooldown);
}
async function loadAgentOperations(){
 if(agentOpBusy||$('settings-management').hidden)return;agentOpBusy=true;$('agent-op-refresh').disabled=true;$('agent-op-restart').disabled=true;
 try{const r=await fetch('/api/v1/agent-operations',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);agentOpData=await r.json();
 const sel=$('agent-op-node'),old=sel.value;sel.replaceChildren(...cachedNodes.map(n=>new Option(n.display_name||n.name,n.name)));if(cachedNodes.some(n=>n.name===old))sel.value=old;
 const root=$('agent-op-history');root.replaceChildren();for(const a of agentOpData.operations||[]){const d=document.createElement('div');const n=cachedNodes.find(x=>x.name===a.node);d.textContent=new Date(a.created*1000).toLocaleString()+' · '+(n?.display_name||a.node)+' · 重启 Agent · '+(opLabels[a.state]||a.state);root.append(d)}if(!root.childNodes.length)root.textContent='暂无远程操作记录';
 }catch(e){agentOpData=null;$('agent-op-status').textContent='读取操作状态失败：'+e.message}
 finally{agentOpBusy=false;$('agent-op-refresh').disabled=false;renderAgentOperationAvailability()}
}
$('agent-op-refresh').addEventListener('click',loadAgentOperations);
$('agent-op-node').addEventListener('change',renderAgentOperationAvailability);
$('agent-op-restart').addEventListener('click',async()=>{
 if(agentOpBusy||$('agent-op-restart').disabled)return;const name=$('agent-op-node').value,n=cachedNodes.find(x=>x.name===name);
 if(!confirm('仅重启 '+(n?.display_name||name)+' 的 Monitor Agent，监控可能短暂中断；不重启服务器。确定继续？'))return;
 agentOpBusy=true;$('agent-op-restart').disabled=true;
 try{const r=await fetch('/api/v1/agent-operations',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name,action:'restart'})});if(!r.ok)throw Error('HTTP '+r.status);$('agent-op-status').textContent='已提交，等待节点领取；请查看操作记录'}
 catch(e){$('agent-op-status').textContent='提交失败或结果未知：'+e.message+'；刷新状态确认，勿重复提交'}
 finally{agentOpBusy=false;await loadAgentOperations()}
});
setInterval(()=>{if(!document.hidden&&!$('view-settings').hidden&&!$('settings-management').hidden)loadAgentOperations()},15000);


let upgradeData=null,upgradeBusy=false;
const upgradeStates={older:'旧版本',current:'与 Server 一致',newer:'高于 Server 版本',unknown:'未知版本',queued:'等待领取',dispatched:'已领取，等待结果',expired:'未领取已过期',succeeded:'已验证新版本上报',failed:'升级失败',rolled_back:'组件报告已回退',cancelled:'已取消',dropped:'队列已满，未发送'};
function updateUpgradeSelection(){
 const checks=[...document.querySelectorAll('#upgrade-roster input:checked')];$('upgrade-submit').disabled=upgradeBusy||!upgradeData?.enabled||checks.length<1||checks.length>3;
}
function renderUpgradeInventory(){
 const d=upgradeData,root=$('upgrade-roster'),old=new Set([...root.querySelectorAll('input:checked')].map(e=>e.value));root.replaceChildren();
 if(!d){$('upgrade-summary').textContent='无法读取版本';updateUpgradeSelection();return}
 const counts={older:0,current:0,newer:0,unknown:0};for(const n of d.nodes)counts[n.status]=(counts[n.status]||0)+1;
 $('upgrade-summary').textContent='Server '+d.reference+' · 一致 '+counts.current+' · 旧版 '+counts.older+' · 较新 '+counts.newer+' · 未知 '+counts.unknown+' · '+(d.enabled?'已启用升级通道':'远程升级关闭');
 const ordered=[...d.nodes].sort((a,b)=>{const na=cachedNodes.find(n=>n.name===a.name)||{name:a.name},nb=cachedNodes.find(n=>n.name===b.name)||{name:b.name};return nodeOrder(na,nb)});
 for(const n of ordered){const label=document.createElement('label');label.className='upgrade-node-row';const check=document.createElement('input');check.type='checkbox';check.value=n.name;check.disabled=!n.eligible;check.checked=n.eligible&&old.has(n.name);check.addEventListener('change',updateUpgradeSelection);
 const content=document.createElement('span'),title=document.createElement('strong'),detail=document.createElement('small');title.textContent=cachedNodes.find(x=>x.name===n.name)?.display_name||n.name;detail.textContent=[n.platform,n.version||'未知版本',upgradeStates[n.status]||n.status,n.eligible?'可升级':'暂不可升级'].filter(Boolean).join(' · ');content.append(title,detail);label.append(check,content);root.append(label)}
 if(!ordered.length)root.textContent='暂无节点';
 const history=$('upgrade-history');history.replaceChildren();for(const a of d.jobs||[]){const item=document.createElement('div');item.textContent=new Date(a.created*1000).toLocaleString()+' · '+(cachedNodes.find(x=>x.name===a.node)?.display_name||a.node)+' · '+a.target+' · '+(upgradeStates[a.state]||opLabels[a.state]||a.state);history.append(item)}if(!history.childNodes.length)history.textContent='暂无升级记录';updateUpgradeSelection()
}
async function loadUpgradeInventory(){
 if(upgradeBusy||$('settings-management').hidden)return;upgradeBusy=true;$('upgrade-refresh').disabled=true;updateUpgradeSelection();
 try{const r=await fetch('/api/v1/agent-upgrades',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);upgradeData=await r.json()}
 catch(e){upgradeData=null;$('upgrade-status').textContent='读取失败：'+e.message}
 finally{upgradeBusy=false;$('upgrade-refresh').disabled=false;renderUpgradeInventory()}
}
$('upgrade-refresh').addEventListener('click',loadUpgradeInventory);
$('upgrade-submit').addEventListener('click',async()=>{
 if(upgradeBusy||$('upgrade-submit').disabled)return;const names=[...document.querySelectorAll('#upgrade-roster input:checked')].map(e=>e.value);
 if(!confirm('向 '+names.length+' 台已授权节点提交升级至 '+upgradeData.reference+' 的任务？不会升级 Monitor Server。'))return;
 upgradeBusy=true;updateUpgradeSelection();try{const r=await fetch('/api/v1/agent-upgrades',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({names})});if(!r.ok)throw Error('HTTP '+r.status);$('upgrade-status').textContent='已整批入队，等待本地组件领取';for(const e of document.querySelectorAll('#upgrade-roster input'))e.checked=false}
 catch(e){$('upgrade-status').textContent='提交未确认：'+e.message+'；请刷新记录，勿重复提交'}
 finally{upgradeBusy=false;await loadUpgradeInventory()}
});
setInterval(()=>{if(!document.hidden&&!$('view-settings').hidden&&!$('settings-management').hidden)loadUpgradeInventory()},30000);


const managementAuditLabels={storage_policy_saved:'保存存储策略',node_created:'新增节点',node_credential_rotated:'轮换节点令牌',node_revoked:'撤销节点',node_deleted:'删除节点',node_identity_renamed:'变更节点身份',node_limits_saved:'保存流量与到期',node_metadata_saved:'保存节点资料',node_order_saved:'保存节点顺序',admin_password_changed:'修改管理员密码',global_alert_settings_saved:'保存全局告警',alert_policy_saved:'保存节点策略',web_backup_create_requested:'请求创建备份',web_backup_created:'备份已创建',web_backup_verify_requested:'请求校验备份',web_backup_verified:'备份校验通过',web_backup_download_requested:'请求下载备份',web_backup_download_authorized:'备份下载已授权',web_backup_delete_requested:'请求删除网页备份',web_backup_deleted:'网页备份已删除'};
let webBackupData=null,webBackupBusy=false;
function renderWebBackups(){
 const d=webBackupData,root=$('web-backup-list');root.replaceChildren();
 $('web-backup-create').disabled=webBackupBusy||!d?.enabled||d.entries.length>=d.limit_count||d.used_bytes>=d.limit_bytes;
 if(!d){$('web-backup-summary').textContent='无法读取网页备份';return}
 if(!d.enabled){$('web-backup-summary').textContent='未启用：需服务器管理员本地授权 MONITOR_WEB_BACKUP_ENABLED=1（Linux）';return}
 $('web-backup-summary').textContent=d.entries.length+' / '+d.limit_count+' 份 · '+formatBytes(d.used_bytes||0)+' / '+formatBytes(d.limit_bytes)+' · 不自动删除';
 for(const v of d.entries){
  const row=document.createElement('div');row.className='web-backup-row';
  const meta=document.createElement('div'),title=document.createElement('strong'),detail=document.createElement('small'),digest=document.createElement('small');
  title.textContent=v.id;detail.textContent=new Date(v.created*1000).toLocaleString()+' · '+formatBytes(v.bytes);digest.textContent='SHA256 '+v.sha256;digest.className='web-backup-digest';meta.append(title,detail,digest);
  const actions=document.createElement('div');actions.className='web-backup-actions';
  for(const [action,label] of [['verify','校验'],['download','下载'],['delete','删除']]){
   const b=document.createElement('button');b.type='button';b.className='subtle-btn';b.textContent=label;b.disabled=webBackupBusy;b.addEventListener('click',()=>webBackupAction(action,v.id));actions.append(b)
  }row.append(meta,actions);root.append(row)
 }
 if(!d.entries.length)root.textContent='暂无网页备份';
}
async function loadWebBackups(){
 if(webBackupBusy)return;webBackupBusy=true;$('web-backup-refresh').disabled=true;renderWebBackups();
 try{const r=await fetch('/api/v1/web-backups',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);webBackupData=await r.json()}
 catch(e){webBackupData=null;$('web-backup-status').textContent='读取失败：'+e.message}
 finally{webBackupBusy=false;$('web-backup-refresh').disabled=false;renderWebBackups()}
}
async function webBackupAction(action,id=''){
 if(webBackupBusy||!webBackupData?.enabled)return;
 if(action==='delete'&&!confirm('删除这份网页备份 '+id+'？不会影响命令行备份或运行中的数据库。'))return;
 if(action==='create'&&!confirm('创建一致性数据库快照？可能增加短时磁盘读写，原有备份不会删除。'))return;
 if(action==='download'){
  if(!confirm('备份含配置和凭据哈希，请保存到可信设备。确认下载？'))return;
  const form=document.createElement('form');form.method='POST';form.action='/api/v1/web-backups';form.target='_blank';
  for(const [key,value] of Object.entries({action,id})){const input=document.createElement('input');input.type='hidden';input.name=key;input.value=value;form.append(input)}
  document.body.append(form);form.submit();form.remove();$('web-backup-status').textContent='已发起下载请求，以浏览器下载结果为准';return
 }
 webBackupBusy=true;renderWebBackups();$('web-backup-refresh').disabled=true;$('web-backup-status').textContent=action==='create'?'正在生成并校验快照…':'正在处理…';
 try{const r=await fetch('/api/v1/web-backups',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action,id})});if(!r.ok)throw Error('HTTP '+r.status);$('web-backup-status').textContent=({create:'已创建并校验',verify:'SHA256 与 SQLite 完整性校验通过',delete:'已删除指定网页备份'})[action]}
 catch(e){$('web-backup-status').textContent='未确认结果：'+e.message+'；请刷新列表，勿重复提交'}
 finally{webBackupBusy=false;await loadWebBackups()}
}
$('web-backup-refresh').addEventListener('click',loadWebBackups);
$('web-backup-create').addEventListener('click',()=>webBackupAction('create'));


let telegramBusy=false,telegramDirty=false,telegramSaved=null;
function renderTelegramDeliveries(rows){
 const root=$('telegram-deliveries');root.replaceChildren();
 const states={pending:'等待发送',sent:'已发送',failed:'发送失败',cancelled:'已取消',dropped:'队列已满，未发送'};
 for(const v of (Array.isArray(rows)?rows:[])){
  const item=document.createElement('div'),title=document.createElement('strong'),sub=document.createElement('small');
  title.textContent=(v.phase==='test'?'测试通知':v.phase==='lifecycle'?(v.display_name||v.node||'Monitor')+' · '+({reboot:'检测到节点重启',ipv4_changed:'公网 IPv4 变化',ipv6_changed:'公网 IPv6 地址变化',ipv6_prefix_changed:'公网 IPv6 /64 前缀变化',wan_ipv4_changed:'OpenWrt WAN IPv4 变化',ipv6_pd_changed:'OpenWrt IPv6-PD 变化',wan_reconnected:'WAN 重拨',upgrade_succeeded:'Agent 升级成功',upgrade_failed:'Agent 升级失败',upgrade_rolled_back:'Agent 升级已回滚'}[v.kind]||v.kind):(v.display_name||v.node||'Monitor')+' · '+alertName(v.kind)+(v.phase==='resolved'?' · 恢复':' · 告警'))+' · '+(states[v.state]||v.state);
  sub.textContent=new Date(v.created*1000).toLocaleString()+' · 尝试 '+v.attempts+' 次'+(v.http_status?' · HTTP '+v.http_status:'');
  item.append(title,sub);root.append(item);
 }
 if(!root.childElementCount)root.textContent='暂无投递记录';
}
function telegramControls(){
 $('telegram-refresh').disabled=telegramBusy;
 $('telegram-form').querySelectorAll('input,select,button[type=submit]').forEach(x=>x.disabled=telegramBusy);
 $('telegram-test').disabled=telegramBusy||telegramDirty||!telegramSaved||!telegramSaved.enabled||!telegramSaved.configured;
 $('telegram-clear').disabled=telegramBusy||!telegramSaved||!telegramSaved.configured;
}
async function loadTelegram(){
 if(telegramBusy)return;telegramBusy=true;telegramControls();
 try{
  const r=await fetch('/api/v1/telegram',{cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);
  const d=await r.json();telegramSaved=d.settings;
  if(!telegramDirty){$('telegram-enabled').checked=!!d.settings.enabled;$('telegram-chat').value=d.settings.chat_id||'';const n=d.settings.network||{};$('telegram-ipv4').checked=!!n.ipv4;$('telegram-ipv6').value=n.ipv6_mode||'off';$('telegram-wan').checked=!!n.wan;$('telegram-wan-ipv4').checked=!!n.wan_ipv4;$('telegram-ipv6-pd').checked=!!n.ipv6_pd;}
  $('telegram-configured').textContent=d.settings.configured?'已保存凭据':'尚未保存凭据';
  renderTelegramDeliveries(d.deliveries);
 }catch(e){$('telegram-status').textContent='读取失败，请重试'}
 finally{telegramBusy=false;telegramControls()}
}
async function submitTelegram(action){
 if(telegramBusy)return;telegramBusy=true;telegramControls();
 try{
  let payload={action:action==='clear'?'save':action};
  if(action==='save')Object.assign(payload,{enabled:$('telegram-enabled').checked,chat_id:$('telegram-chat').value.trim(),token:$('telegram-token').value.trim(),network:{ipv4:$('telegram-ipv4').checked,ipv6_mode:$('telegram-ipv6').value,wan:$('telegram-wan').checked,wan_ipv4:$('telegram-wan-ipv4').checked,ipv6_pd:$('telegram-ipv6-pd').checked}});
  if(action==='clear')Object.assign(payload,{enabled:false,clear_token:true});
  const r=await fetch('/api/v1/telegram',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});
  if(!r.ok){$('telegram-status').textContent=r.status===429?'发送过于频繁或队列已满':r.status===400?'配置无效，请检查 Token 与 Chat ID':'操作失败，请重试';return}
  if(action!=='test'){telegramDirty=false;$('telegram-token').value=''}
  $('telegram-status').textContent=action==='test'?'已加入发送队列，请刷新投递记录':action==='clear'?'凭据已清除':'已保存';
 }catch(e){$('telegram-status').textContent='请求失败，请重试';return}
 finally{telegramBusy=false;telegramControls()}
 await loadTelegram();
}
$('telegram-form').addEventListener('input',()=>{telegramDirty=true;telegramControls()});
$('telegram-form').addEventListener('change',()=>{telegramDirty=true;telegramControls()});
$('telegram-form').addEventListener('submit',e=>{e.preventDefault();submitTelegram('save')});
$('telegram-refresh').addEventListener('click',loadTelegram);
$('telegram-test').addEventListener('click',()=>submitTelegram('test'));
$('telegram-clear').addEventListener('click',()=>{if(confirm('关闭 Telegram 并清除已保存的 Bot Token？'))submitTelegram('clear')});

refresh();alertsLoad();loadNodeLimits();refreshPeriods();startPolling();`
