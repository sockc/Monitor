// Uses the real embedded markup, CSS and JS with deterministic mock API data.
// No production credentials, database or external requests.
const { chromium }=require('playwright');
const assert=require('node:assert/strict');
const fs=require('node:fs');const path=require('node:path');
const [fixture,out]=process.argv.slice(2);fs.mkdirSync(out,{recursive:true});
const now=Math.floor(Date.now()/1000),seen=new Date().toISOString();
const base={country_code:'DE',hostname:'test-host',public_ipv6:'2001:db8:abcd:1234:5678:90ab:cdef:1234',os:'Linux',arch:'amd64',agent_version:'v0.9.19.3',cpu:23.2,memory:52.1,disk:38.2,rx_speed:420000,tx_speed:120000,rx_bytes:120000000,tx_bytes:30000000,cpu_cores:4,memory_used:2147483648,memory_total:4294967296,disk_used:15000000000,disk_total:50000000000,uptime:123456,boot_time:new Date(Date.now()-123456000).toISOString(),online:true,last_seen:seen,group:'云服务器',location:'新加坡',profile:{price_value:20,price_currency:'USD',billing_cycle:'year',port_mbps:1000,has_ipv4:1,has_ipv6:0}};
const nodes=[{...base,name:'n-online',display_name:'在线测试节点',sort_order:1,boot_stability:{first_seen:now-86400,last_seen:now,gap_count:3,server_overlap_count:1}},{...base,name:'n-offline',display_name:'离线测试节点',country_code:'US',online:false,last_seen:new Date(Date.now()-600000).toISOString(),sort_order:2},{...base,name:'n-pending',display_name:'等待接入',online:false,last_seen:'0001-01-01T00:00:00Z',sort_order:3},{...base,name:'n-router',display_name:'OpenWrt 路由器 · 很长的服务器名称测试',boot_stability:{first_seen:now-86400,last_seen:now,gap_count:0,server_overlap_count:0},os:'OpenWrt',group:'路由器',temperature_c:49.3,public_ipv4:'203.0.113.25',wan_interface:'eth0',sort_order:2.5}];
const periods=Object.fromEntries(nodes.map(n=>[n.name,{timezone:'UTC',quota_gb:1000,today_rx:2000,today_tx:3000,month_rx:24000000000,month_tx:12000000000,has_samples:true,expires_on:''}]));
const settings={offline_seconds:60,cpu_threshold:90,memory_threshold:90,disk_threshold:90,duration_seconds:60,webhook:''};
const points=Array.from({length:12},(_,i)=>({time:now-(12-i)*1800,cpu:20+i*3,memory:50+i,disk:33,cpu_min:10,cpu_max:85,memory_min:30,memory_max:80,disk_min:30,disk_max:35,count:12}));
const traffic={rx:900000,tx:120000,buckets:points.map(p=>({time:p.time,rx:75000,tx:10000}))};
const storage={db_bytes:106954752,wal_bytes:262144,shm_bytes:32768,free_page_bytes:1048576,disk_free:68*1073741824,disk_total:145*1073741824,disk_known:true,low:false,auto_vacuum:2,archived_alerts:10,backup_bytes:19922944,managed_backup_bytes:19922944,backup_count:1,backup_updated:now,history_paused:false,pause_reason:'',db_limit_mb:256,backup_limit_mb:512};
const policyDefault={mode:'light',days:30,db_limit_mb:256,backup_limit_mb:512};
const types={'.html':'text/html; charset=utf-8','.css':'text/css; charset=utf-8','.js':'application/javascript; charset=utf-8','.svg':'image/svg+xml','.png':'image/png'};
(async()=>{
 const browser=await chromium.launch({headless:true});
 try{
 for(const [label,width,height] of [['desktop',1440,900],['tablet',540,900],['mobile',390,844],['narrow',320,700]]){
  const page=await browser.newPage({viewport:{width,height},deviceScaleFactor:label==='desktop'?1:2,isMobile:label!=='desktop',hasTouch:label!=='desktop'});
  const errors=[];const requests=[];let tokenRequests=0;await page.addInitScript(()=>{window.testClipboardFail=false;window.testCopied=[];Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async text=>{if(window.testClipboardFail)throw Error('mock denied');window.testCopied.push(text)},write:async items=>{if(window.testClipboardFail)throw Error('mock denied');window.testCopied.push(await (await items[0].getType('text/plain')).text())}}})});let policy={global:{...policyDefault},nodes:{}};let management={global:{...settings},policies:{},audit:[]};let limits={};let webBackups=[];let firstReport=false;let failBootHistory=false;const cyclePeriods=JSON.parse(JSON.stringify(periods));page.on('pageerror',e=>errors.push(String(e)));
  await page.route('http://monitor.test/**',async route=>{
   const url=new URL(route.request().url()),p=url.pathname;
   if(p.startsWith('/api/v1/')){
    requests.push(p+url.search);let data;
    if(p.endsWith('/tokens')&&route.request().method()==='POST'){tokenRequests++;return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify({name:'n-copy-'+tokenRequests,token:'a'.repeat(64)})})}
    if(p.endsWith('/web-backups')&&route.request().method()==='POST'){const v=route.request().postDataJSON();if(v.action==='create'){const item={id:'web-20261210-010203-aabbccddeeff0011',created:now,bytes:1048576,sha256:'a'.repeat(64)};webBackups.push(item);return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify(item)})}if(v.action==='verify')return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify(webBackups[0])});if(v.action==='delete'){webBackups=webBackups.filter(x=>x.id!==v.id);return route.fulfill({status:204})}return route.fulfill({status:400})}
    if(p.endsWith('/node-limits')&&route.request().method()==='POST'){const v=route.request().postDataJSON();limits[v.name]=v;Object.assign(cyclePeriods[v.name],{reset_day:v.reset_day,cycle_rx:84000000000,cycle_tx:6000000000,cycle_has_samples:true,cycle_start:Date.UTC(2026,10,15)/1000,cycle_end:Date.UTC(2026,11,15)/1000});return route.fulfill({status:204})}
    if(p.endsWith('/management-policy')&&route.request().method()==='POST'){const v=route.request().postDataJSON();management.policies[v.name]=v;management.audit.unshift({at:now,node:v.name,action:'alert_policy_saved'});return route.fulfill({status:204})}
    if(p.endsWith('/storage-policy')&&route.request().method()==='POST'){const v=route.request().postDataJSON();if(v.name){if(v.inherit)delete policy.nodes[v.name];else policy.nodes[v.name]={mode:v.mode,days:v.days}}else policy.global={mode:v.mode,days:v.days,db_limit_mb:v.db_limit_mb,backup_limit_mb:v.backup_limit_mb};return route.fulfill({status:204})}
    if(p.endsWith('/nodes'))data=nodes.map(n=>n.name==='n-pending'&&firstReport?{...n,last_seen:seen,online:true}:n);
    else if(p.endsWith('/traffic-summary'))data=cyclePeriods;
    else if(p.endsWith('/node-limits'))data=limits;
    else if(p.endsWith('/alerts'))data={settings,events:[{node:'n-offline',kind:'offline',start:now-600,end:0},{node:'n-online',kind:'offline',start:now-60,end:0},{node:'n-offline',kind:'cpu',start:now-620,end:0}]};
    else if(p.endsWith('/history'))data=points;
    else if(p.endsWith('/traffic'))data=traffic;
    else if(p.endsWith('/boot-cycles')){const name=url.searchParams.get('name');data={scope:'observed_boot_cycles',threshold_seconds:60,server_observed_since:now-90000,current:name==='n-online'?{id:now-86400,boot_id:'11111111-1111-1111-1111-111111111111',boot_estimate:now-100000,first_seen:now-86400,last_seen:now,last_uptime:100000,gap_count:3,gap_seconds:360,longest_gap_seconds:180,server_overlap_count:1,server_overlap_seconds:60}:null,previous:name==='n-online'?[{first_seen:now-200000,last_seen:now-100010,close_reason:'boot_id_changed',gap_count:2,gap_seconds:180}]:[],recent_gaps:name==='n-online'?[{start:now-360,end:now-180,seconds:180,cause:'server_overlap'},{start:now-800,end:now-710,seconds:90,cause:'unknown'}]:[]}}
    else if(p.endsWith('/boot-stability')){if(failBootHistory)return route.fulfill({status:503});data=url.searchParams.get('name')==='n-online'?{available:true,coverage_start:now-86400,coverage_end:now-60,history_limited:true,leading_unknown:true,heartbeat_percent:99.5,gap_count:5,missing_minutes:7,longest_gap_minutes:3,recorded_network_alerts:0,recent_gaps:[]}:{available:false}}
    else if(p.endsWith('/agent-stability'))data=url.searchParams.get('name')==='n-online'?[{id:'a'.repeat(32),boot_id:'11111111-1111-1111-1111-111111111111',start:now-200,end:now-190,start_uptime:99800,end_uptime:99810,kind:'http',interrupted:false},{id:'b'.repeat(32),boot_id:'22222222-2222-2222-2222-222222222222',start:now-500,end:now-400,start_uptime:100,end_uptime:200,kind:'transport',interrupted:true}]:[];
    else if(p.endsWith('/uptime'))data=[{hours:24,percent:100,observed_minutes:1440,expected_minutes:1440}];
    else if(p.endsWith('/storage-policy'))data=policy;
    else if(p.endsWith('/web-backups'))data={enabled:true,entries:webBackups,used_bytes:webBackups.reduce((n,x)=>n+x.bytes,0),limit_bytes:268435456,limit_count:3};
    else if(p.endsWith('/management-policy'))data=management;
    else if(p.endsWith('/agent-operations'))data={available:{},operations:[]};
    else if(p.endsWith('/agent-upgrades'))data={reference:'v0.9.22',enabled:false,nodes:nodes.map(n=>({name:n.name,version:'v0.9.21.1',platform:n.os+' '+n.arch,status:'older',eligible:false})),jobs:[]};
    else if(p.endsWith('/storage-tables'))data=[{name:'samples',bytes:87000000},{name:'history_rollup',bytes:15000000}];
    else if(p.endsWith('/traffic-daily'))data=[{day:'2026-12-09',rx:1000,tx:2000}];
    else if(p.endsWith('/storage'))data=storage;
    else return route.fulfill({status:404,body:'mock missing '+p});
    return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify(data)})
   }
   const name=p==='/'?'index.html':p==='/login'?'login.html':p==='/setup'?'setup.html':p.startsWith('/static/')?path.basename(p):'';
   const f=path.join(fixture,name);if(!name||!fs.existsSync(f))return route.fulfill({status:404});
   return route.fulfill({status:200,contentType:types[path.extname(f)],body:fs.readFileSync(f)})
  });
  const click=sel=>page.locator(sel).click();
  const count=async n=>{await page.waitForFunction(n=>document.querySelectorAll('#nodes [data-node]').length===n,n)};
  const checkOverflow=async view=>{const dim=await page.evaluate(()=>({doc:document.documentElement.scrollWidth,win:innerWidth}));assert.ok(dim.doc<=dim.win+3,label+' '+view+' horizontal overflow '+JSON.stringify(dim))};
  const checkPageThemes=async(view,selector)=>{
   for(const theme of ['glass','dark','light']){
    await page.locator('#theme-select').selectOption(theme);
    await page.waitForFunction(t=>document.documentElement.dataset.theme===t,theme);
    await checkOverflow(view+' '+theme);
    const panels=await page.locator(selector).evaluateAll(els=>els.filter(el=>el.getBoundingClientRect().height>0).map(el=>({width:el.getBoundingClientRect().width,scroll:el.scrollWidth,client:el.clientWidth,padding:parseFloat(getComputedStyle(el).paddingLeft)})));
    assert.ok(panels.length>0,label+' '+view+' missing visible panel');
    for(const p of panels){assert.ok(p.scroll<=p.client+3,label+' '+view+' '+theme+' panel overflow '+JSON.stringify(p));assert.ok(p.padding<=16,label+' '+view+' excessive panel padding')}
    await page.screenshot({path:path.join(out,label+'-'+view+'-'+theme+'.png'),fullPage:true});
   }
  };
  await page.goto('http://monitor.test/');
  await count(3);
  const assertFlat=async()=>{assert.equal(await page.locator('#nodes .node-group-heading,#nodes [data-group-header]').count(),0);assert.deepEqual(await page.locator('#nodes [data-node]').evaluateAll(els=>els.map(el=>el.dataset.node)),['n-online','n-router','n-offline'])};
  await assertFlat();
  assert.equal(await page.locator('#total').innerText(),'3');assert.equal(await page.locator('#online').innerText(),'2');assert.equal(await page.locator('#offline').innerText(),'1');
  firstReport=true;await page.reload();await page.waitForFunction(()=>document.querySelectorAll('#nodes [data-node]').length===4);assert.equal(await page.locator('#total').innerText(),'4');
  firstReport=false;await page.reload();await count(3);await assertFlat();
  await page.evaluate(()=>localStorage.setItem('monitor-collapsed-groups',JSON.stringify({'云服务器':true,'路由器':true})));await page.reload();await count(3);await assertFlat();
  for(const theme of ['glass','dark','light']){
   await page.locator('#theme-select').selectOption(theme);
   await page.waitForFunction(t=>document.documentElement.dataset.theme===t,theme);
   await checkOverflow('overview '+theme);
   await page.screenshot({path:path.join(out,label+'-overview-'+theme+'.png'),fullPage:true});
  }
  await click('[data-summary-filter="online"]');await count(2);
  await click('[data-summary-filter="offline"]');await count(1);
  await page.reload();await count(1);
  await click('[data-summary-filter="all"]');await count(3);
  const assertCardHeader=async()=>{
   const failures=await page.locator('#nodes [data-node]').evaluateAll(cards=>{
    const failures=[];const overlap=(a,b)=>Math.min(a.right,b.right)-Math.max(a.left,b.left)>.75&&Math.min(a.bottom,b.bottom)-Math.max(a.top,b.top)>.75;
    for(const c of cards){
     const header=c.querySelector('.card-identity'),main=c.querySelector('.card-identity-main'),actions=c.querySelector('.card-identity-actions'),status=c.querySelector('.state-text'),info=c.querySelector('.node-info-trigger');
     if(!header||!main||!actions||!status||!info){failures.push(c.dataset.node+' missing header elements');continue}
     const h=header.getBoundingClientRect(),m=main.getBoundingClientRect(),a=actions.getBoundingClientRect(),boxes=[status,info].map(x=>x.getBoundingClientRect()),card=c.getBoundingClientRect();
     if(overlap(m,a))failures.push(c.dataset.node+' identity overlaps actions');
     for(let i=0;i<boxes.length;i++){const x=boxes[i];if(x.width<=0||x.height<=0||x.left<h.left-1||x.right>h.right+1||x.top<h.top-1||x.bottom>h.bottom+1||x.left<card.left||x.right>card.right)failures.push(c.dataset.node+' clipped control '+i);for(let j=i+1;j<boxes.length;j++)if(overlap(x,boxes[j]))failures.push(c.dataset.node+' overlapping controls '+i+'/'+j)}
     for(const button of [info])if(getComputedStyle(button).position!=='static')failures.push(c.dataset.node+' floating button');
     if(status.scrollWidth>status.clientWidth+1)failures.push(c.dataset.node+' clipped status text');
     if(c.dataset.node==='n-online'&&status.textContent!=='在线')failures.push('stale offline event overrides actual online status');
     if(c.dataset.node==='n-offline'){const t=c.innerText;if(status.textContent!=='离线'||(t.match(/最后在线/g)||[]).length!==1||t.includes('节点离线')||t.includes('上次在线')||!t.includes('CPU 使用率过高'))failures.push('offline duplicate or independent alert missing: '+t)}

    }return failures
   });assert.deepEqual(failures,[],label+' card header '+failures.join('; '));
  };
  const assertCardDensity=async()=>{
   const problems=await page.locator('#nodes').evaluate(grid=>{
    const failures=[];if(getComputedStyle(grid).alignItems!=='start')failures.push('grid stretches cards');
    for(const card of grid.querySelectorAll('[data-node]')){
     const rect=card.getBoundingClientRect(),style=getComputedStyle(card);
     if(style.justifyContent!=='flex-start'||parseFloat(style.minHeight)!==0)failures.push(card.dataset.node+' reserved height');
     const sections=[...card.children].map(el=>el.getBoundingClientRect()).filter(r=>r.width>0&&r.height>0).sort((a,b)=>a.top-b.top);
     for(let i=1;i<sections.length;i++)if(sections[i].top-sections[i-1].bottom>16)failures.push(card.dataset.node+' excess section gap '+(sections[i].top-sections[i-1].bottom));
     if(sections.length&&rect.bottom-sections.at(-1).bottom>18)failures.push(card.dataset.node+' excess bottom space');
     const stack=card.querySelector('.resource-stack');if(stack){const sr=stack.getBoundingClientRect(),padding=parseFloat(style.paddingLeft)+parseFloat(style.paddingRight),bars=[...stack.querySelectorAll('.home-resource-bar')];if(sr.width<rect.width-padding-4)failures.push(card.dataset.node+' resource stack not full width '+sr.width+'/'+rect.width);for(let i=0;i<bars.length;i++){const r=bars[i].getBoundingClientRect();if(r.width<sr.width-2||r.height>46||r.height<20||bars[i].scrollWidth>bars[i].clientWidth+2)failures.push(card.dataset.node+' invalid resource bar geometry '+r.width+'x'+r.height);if(i&&r.top<bars[i-1].getBoundingClientRect().bottom)failures.push(card.dataset.node+' resource bars not stacked vertically');const q=bars[i].querySelector('.resource-quantity');if(q&&q.scrollWidth>q.clientWidth+2)failures.push(card.dataset.node+' resource capacity clipped')}}
     const meta=card.querySelector('.card-network-meta');if(meta&&!meta.children.length)failures.push(card.dataset.node+' empty network wrapper');
    }return failures
   });assert.deepEqual(problems,[],label+' card density '+problems.join('; '));
  };
  for(const layout of ['cards','compact','list']){
   if(label==='desktop')await click('[data-layout="'+layout+'"].layout-button');
   else await page.locator('#mobile-layout-select').selectOption(layout);
   await page.waitForFunction(l=>document.getElementById('nodes').dataset.layout===l,layout);
   for(const theme of ['glass','dark','light']){await page.locator('#theme-select').selectOption(theme);await page.waitForFunction(t=>document.documentElement.dataset.theme===t,theme);await checkOverflow('layout '+layout+' '+theme);await assertFlat();await assertCardHeader();await assertCardDensity();if(layout!=='list'){const bar=page.locator('#nodes [data-node="n-online"] .home-resource-bar');assert.equal(await bar.count(),3);assert.match(await bar.first().innerText(),/CPU · 4C/);assert.equal(await bar.nth(1).locator('.resource-quantity').innerText(),'2.00 GiB / 4.00 GiB');assert.equal(await bar.nth(1).locator('.resource-percent').innerText(),'52.1%');assert.match(await page.locator('#nodes [data-node="n-offline"] .home-resource-bar').first().innerText(),/—/);}await page.screenshot({path:path.join(out,label+'-header-'+layout+'-'+theme+'.png'),fullPage:true})}
  }
  // The optional field is off by default. Use the real appearance editor.
  assert.equal(await page.locator('#nodes .boot-card-line').count(),0);
  await click('[data-view="settings"]');await click('[data-settings-tab="appearance"]');
  for(const mode of ['cards','compact','list']){
   await page.locator('#card-fields-layout').selectOption(mode);
   await page.locator('#card-fields-options input[value="stability"]').check();
  }
  await click('[data-view="overview"]');
  for(const layout of ['cards','compact','list']){
   if(label==='desktop')await click('[data-layout="'+layout+'"].layout-button');else await page.locator('#mobile-layout-select').selectOption(layout);
   await page.waitForFunction(l=>document.getElementById('nodes').dataset.layout===l,layout);
   assert.match(await page.locator('#nodes [data-node="n-online"] .boot-card-line').innerText(),/3 次.*Server相关 1 次/);
   assert.equal(await page.locator('#nodes [data-node="n-pending"]').count(),0);
   assert.match(await page.locator('#nodes [data-node="n-router"] .boot-card-line').innerText(),/0 次/);
   await checkOverflow('boot field '+layout);await assertCardHeader();await assertCardDensity();
  }
  assert.equal(requests.filter(r=>r.includes('/api/v1/boot-cycles')||r.includes('/api/v1/boot-stability')||r.includes('/api/v1/agent-stability')).length,0,'homepage must not fan out boot requests');
  assert.equal(await page.locator('#nodes .node-favorite-trigger,[data-node-filter="favorite"]').count(),0);
  assert.deepEqual(await page.locator('#nodes [data-node]').evaluateAll(els=>els.map(el=>el.dataset.node)),['n-online','n-router','n-offline']);
  const info=page.locator('#nodes [data-node="n-online"] .node-info-trigger');
  await info.hover();
  if(width<780){assert.equal(await page.locator('#node-quick-info').isVisible(),false,'narrow hover must not open modal');assert.equal(await page.locator('#node-info-backdrop').isVisible(),false)}
  else {await page.locator('#node-quick-info').waitFor({state:'visible'});assert.equal(await page.locator('#node-info-backdrop').isVisible(),false)}
  await info.click();await page.locator('#node-quick-info').waitFor({state:'visible'});assert.equal(await page.locator('#view-overview').isVisible(),true);
  if(width<780){await page.locator('#node-info-backdrop').waitFor({state:'visible'});await page.locator('#node-quick-info .node-info-close').click();await page.locator('#node-quick-info').waitFor({state:'hidden'});await info.tap();await page.locator('#node-quick-info').waitFor({state:'visible'})}
  await page.keyboard.press('Escape');await page.locator('#node-quick-info').waitFor({state:'hidden'});assert.equal(await page.locator('#node-info-backdrop').isVisible(),false);
  for(const theme of ['glass','dark','light']){
   await page.locator('#theme-select').selectOption(theme);await page.waitForFunction(t=>document.documentElement.dataset.theme===t,theme);
   await info.click();const panel=page.locator('#node-quick-info');await panel.waitFor({state:'visible'});
   assert.match(await panel.innerText(),/2001:db8:abcd:1234:5678:90ab:cdef:1234/);
   const result=await panel.evaluate(el=>{const r=el.getBoundingClientRect();return {left:r.left,right:r.right,top:r.top,bottom:r.bottom,win:innerWidth,h:innerHeight,scroll:el.scrollWidth,client:el.clientWidth,close:el.querySelector('.node-info-close').getBoundingClientRect().height}});
   assert.ok(result.left>=-1&&result.right<=result.win+1&&result.top>=-1&&result.bottom<=result.h+1,label+' '+theme+' popup bounds '+JSON.stringify(result));
   assert.ok(result.scroll<=result.client+2&&result.close>=(width<780?39:29),label+' '+theme+' popup controls');
   await page.screenshot({path:path.join(out,label+'-quick-info-'+theme+'.png')});
   await panel.locator('.node-info-close').click();await panel.waitFor({state:'hidden'});
  }

  assert.equal(await page.locator('#node-group').count(),0);
  assert.equal(await page.locator('#node-search').isVisible(),false);
  assert.equal(await page.locator('[data-view="settings"] + #nav-search-toggle').count(),1);
  await click('#nav-search-toggle');await page.locator('#node-search').fill('路由器');await count(1);await checkOverflow('search');
  await page.screenshot({path:path.join(out,label+'-search.png'),fullPage:true});
  await page.keyboard.press('Escape');await count(3);assert.equal(await page.locator('#node-search').isVisible(),false);
  await click('#nav-search-toggle');await page.locator('#node-search').fill('路由器');await count(1);await click('#nav-search-close');await count(3);
  await click('[data-view="statistics"]');await click('#nav-search-toggle');assert.equal(await page.locator('#view-overview').isVisible(),true);await click('#nav-search-close');await count(3);
  await click('[data-summary-filter="online"]');await count(2);await click('[data-summary-filter="all"]');await count(3);
  assert.equal(await page.locator('#overview-ratio,.overview-quick-filters,[data-node-filter]').count(),0);assert.equal(await page.locator('[data-summary-filter]').count(),4);await page.waitForFunction(()=>document.getElementById('alert-count').textContent==='1');await click('[data-summary-filter="alert"]');await count(1);await click('[data-summary-filter="all"]');await count(3);
  await page.waitForFunction(()=>document.getElementById('overview-month').textContent==='108 GB');assert.equal(await page.locator('#view-overview .add-node-anchor,#add-node').count(),0);assert.equal(await page.locator('.dashboard-toolbar-actions .overview-network-strip + .layout-switch').count(),1);await checkOverflow('consolidated overview toolbar');
  const networkGeometry=await page.locator('.overview-network-strip').evaluate(el=>{const cells=[...el.children],r=cells.map(x=>x.getBoundingClientRect()),v=cells.map(x=>x.querySelector('strong').getBoundingClientRect());return {aligned:r.every(x=>Math.abs(x.top-r[0].top)<1)&&v.every(x=>Math.abs(x.top-v[0].top)<1),clipped:cells.some(x=>x.scrollWidth>x.clientWidth+2),coverage:!el.querySelector('#overview-month-coverage')}});assert.ok(networkGeometry.aligned&&!networkGeometry.clipped&&networkGeometry.coverage,label+' network totals '+JSON.stringify(networkGeometry));
  await page.evaluate(()=>{sessionStorage.setItem('monitor-overview-filters',JSON.stringify({search:'not-found',group:'obsolete'}))});await page.reload();await count(3);assert.equal(await page.locator('#node-search').isVisible(),false);
  await click('[data-view="settings"]');await click('[data-settings-tab="appearance"]');await page.locator('#home-alert-first').check();await click('[data-view="overview"]');assert.equal(await page.locator('#nodes [data-node]').first().getAttribute('data-node'),'n-online');
  await click('[data-view="settings"]');await click('[data-settings-tab="appearance"]');await page.locator('#home-alert-first').uncheck();await click('[data-view="overview"]');await assertFlat();
  await page.locator('#nodes [data-node="n-online"] .identity-text').click();
  await page.waitForFunction(()=>!document.getElementById('view-detail').hidden&&document.getElementById('detail-chart-status').textContent.includes('12'));
  assert.ok(await page.locator('#detail-metrics .detail-meter').count()===3);
  await page.locator('#detail-chart').focus();await page.keyboard.press('End');
  assert.match(await page.locator('#detail-point').innerText(),/最高/);
  await checkPageThemes('detail','#view-detail .history-panel');await page.screenshot({path:path.join(out,label+'-detail.png'),fullPage:true});
  await click('[data-detail-tab="network"]');
  await page.waitForFunction(()=>document.getElementById('boot-stability-status').textContent.startsWith('已更新'));
  const current=await page.locator('#boot-stability-current').innerText();
  assert.match(current,/已恢复上报中断\s*3 次/);assert.match(current,/Server 时段重叠次数\s*1 次/);assert.match(current,/不是完整开机历史/);
  for(const summary of await page.locator('.boot-stability-disclosure summary').all())await summary.click();
  assert.match(await page.locator('#boot-stability-events').innerText(),/与 Server 观测时段重叠/);
  assert.match(await page.locator('#boot-stability-cycles').innerText(),/系统 boot ID 变化/);
  assert.match(await page.locator('#boot-stability-history').innerText(),/99.50%/);
  assert.match(await page.locator('#boot-stability-agent').innerText(),/HTTP 异常 · 本观测周期/);
  assert.match(await page.locator('#boot-stability-agent').innerText(),/周期未匹配/);
  await checkPageThemes('network','#detail-network .history-panel');await page.screenshot({path:path.join(out,label+'-boot-stability.png'),fullPage:true});
  failBootHistory=true;await click('#boot-stability-refresh');
  await page.waitForFunction(()=>document.getElementById('boot-stability-status').textContent.includes('部分数据不可用'));
  assert.match(await page.locator('#boot-stability-current').innerText(),/已恢复上报中断\s*3 次/);
  assert.match(await page.locator('#boot-stability-history').innerText(),/暂不可用/);failBootHistory=false;
  await click('#detail-back');await page.locator('#nodes [data-node="n-router"] .identity-text').click();await click('[data-detail-tab="network"]');
  await page.waitForFunction(()=>document.getElementById('boot-stability-status').textContent.startsWith('已更新'));
  assert.match(await page.locator('#boot-stability-current').innerText(),/尚无有效开机观测周期/);
  assert.doesNotMatch(await page.locator('#boot-stability-current').innerText(),/3 次/);
  await checkOverflow('unobserved boot details');
  await click('#detail-back');await page.locator('#nodes [data-node="n-router"] .identity-text').click();await click('[data-detail-tab="system"]');
  assert.match(await page.locator('#detail-addresses').innerText(),/203\.0\.113\.25/);
  assert.match(await page.locator('#detail-addresses').innerText(),/2001:db8:abcd:1234:5678:90ab:cdef:1234/);
  assert.match(await page.locator('#detail-info').innerText(),/OpenWrt/);
  assert.match(await page.locator('#detail-hardware').innerText(),/Overlay 可写剩余/);
  assert.match(await page.locator('#detail-hardware').innerText(),/49\.3 °C/);
  await checkPageThemes('system details','#detail-system .history-panel');
  assert.ok(await page.locator('#detail-addresses > div').evaluateAll(els=>els.every(e=>e.scrollWidth<=e.clientWidth+2)));
  assert.equal(await page.locator('.monitor-brand .brand-logo').evaluate(el=>el.complete&&el.naturalWidth>0),true);
  assert.equal(await page.locator('link[rel="apple-touch-icon"]').getAttribute('href'),'/static/monitor-touch.png');
  await page.screenshot({path:path.join(out,label+'-system-details.png'),fullPage:true});
  await click('[data-view="statistics"]');
  await page.locator('#history-hours').selectOption('8760');
  await page.waitForFunction(()=>document.getElementById('traffic-summary').textContent.includes('最近30天'));
  assert.ok(requests.some(r=>r.includes('/api/v1/traffic?')&&r.includes('hours=720')));
  await page.locator('#history-metric').selectOption('memory');
  await page.waitForFunction(()=>document.getElementById('history-legend').dataset.metric==='memory');
  await page.locator('#history-chart').focus();await page.keyboard.press('End');
  assert.match(await page.locator('#history-point').innerText(),/最高/);
  await checkPageThemes('statistics','#view-statistics .history-panel');await page.screenshot({path:path.join(out,label+'-statistics.png'),fullPage:true});
  await click('[data-view="alerts"]');await page.locator('.event-item').first().waitFor();await checkPageThemes('alerts','#view-alerts .event-item');
  await click('[data-view="settings"]');await click('[data-settings-tab="nodes"]');await page.locator('#node-cost-summary .storage-kpi').first().waitFor();assert.equal(await page.locator('.row-group').count(),0);assert.match(await page.locator('#node-cost-summary').innerText(),/80.00 USD/);assert.match(await page.locator('#node-editor-list [data-edit-node="n-pending"]').innerText(),/等待首次上报/);await checkOverflow('node management');
  for(const theme of ['glass','dark','light']){
   await page.locator('#theme-select').selectOption(theme);await page.waitForFunction(t=>document.documentElement.dataset.theme===t,theme);
   assert.equal(await page.locator('#node-editor-list .node-maintenance,#node-editor-list .node-edit-toggle').count(),0);
   const failures=await page.locator('#node-editor-list .node-edit-row').evaluateAll(rows=>rows.flatMap(row=>{
    const problems=[],bounds=row.getBoundingClientRect(),buttons=[...row.querySelectorAll('.node-edit-actions button')];
    if(buttons.map(b=>b.dataset.nodeAction).join(',')!=='edit,advanced,rebind,delete')problems.push('missing direct actions');
    const rects=buttons.map(b=>b.getBoundingClientRect());
    rects.forEach((r,i)=>{if(r.height<(innerWidth<780?39:33)||r.left<bounds.left-1||r.right>bounds.right+1||r.width<=0)problems.push('clipped or hidden action '+i);
     for(let j=i+1;j<rects.length;j++){const q=rects[j];if(Math.min(r.right,q.right)-Math.max(r.left,q.left)>1&&Math.min(r.bottom,q.bottom)-Math.max(r.top,q.top)>1)problems.push('overlapping actions')}});
    if(!row.querySelector('.row-edit-fields').hidden)problems.push('editor unexpectedly expanded');

    return problems.map(p=>row.dataset.editNode+' '+p)
   }));assert.deepEqual(failures,[],label+' node editor '+theme+' '+failures.join('; '));
   await checkOverflow('node editor '+theme);
   await page.screenshot({path:path.join(out,label+'-node-editor-'+theme+'.png'),fullPage:true});
  }
  const direct=page.locator('#node-editor-list [data-edit-node="n-online"]');
  await direct.locator('[data-node-action="edit"]').click();assert.equal(await direct.locator('.row-display').isVisible(),true);const originalName=await direct.locator('.row-display').inputValue();await direct.locator('.row-display').fill('changed');assert.equal(await direct.locator('[data-node-action="save"]').isVisible(),true);await direct.locator('.row-display').fill(originalName);assert.equal(await direct.locator('[data-node-action="save"]').isVisible(),false);await direct.locator('.row-display').fill('changed');await direct.locator('[data-node-action="cancel"]').click();assert.equal(await direct.locator('.row-display').isVisible(),false);
  await click('#show-add-node');assert.equal(await page.locator('#add-menu').isVisible(),true);assert.equal(await page.locator('#add-menu [data-install-platform]').count(),3);await page.keyboard.press('Escape');assert.equal(await page.locator('#add-menu').isVisible(),false);
  const beforeTokens=tokenRequests;
  for(const [platform,part] of [['linux','install-release.sh'],['windows','install-windows.ps1'],['openwrt','install-openwrt.sh']]){
   await click('#show-add-node');page.once('dialog',d=>d.accept('https://monitor.example.com'));await click('#add-menu [data-install-platform="'+platform+'"]');await page.locator('#add-menu').waitFor({state:'hidden'});assert.ok((await page.evaluate(()=>window.testCopied.at(-1))).includes(part));
  }
  assert.equal(tokenRequests,beforeTokens+3);
  await page.evaluate(()=>window.testClipboardFail=true);await click('#show-add-node');page.once('dialog',d=>d.accept('https://monitor.example.com'));await click('#add-menu [data-install-platform="linux"]');await page.locator('#install-command').waitFor({state:'visible'});assert.match(await page.locator('#install-command').inputValue(),/install-release\.sh/);assert.equal(tokenRequests,beforeTokens+4);await page.evaluate(()=>window.testClipboardFail=false);await click('#add-menu [data-install-platform="linux"]');await page.locator('#add-menu').waitFor({state:'hidden'});assert.equal(tokenRequests,beforeTokens+4,'retry must reuse token');
  await direct.locator('[data-node-action="advanced"]').scrollIntoViewIfNeeded();await direct.locator('[data-node-action="advanced"]').evaluate(b=>b.addEventListener('click',()=>{window.testAdvancedScrollY=window.scrollY},{once:true,capture:true}));
  await direct.locator('[data-node-action="advanced"]').click();assert.equal(await page.locator('#metadata-dialog').evaluate(d=>d.open),true);assert.equal(await page.locator('#metadata-advanced').isVisible(),true);await checkOverflow('advanced dialog');await page.locator('#metadata-display').fill('unsaved detail');page.once('dialog',d=>d.dismiss());await click('#metadata-advanced-close');assert.equal(await page.locator('#metadata-dialog').evaluate(d=>d.open),true);page.once('dialog',d=>d.accept());await page.keyboard.press('Escape');await page.locator('#metadata-dialog').waitFor({state:'hidden'});await page.waitForFunction(()=>Math.abs(window.scrollY-window.testAdvancedScrollY)<2,undefined,{timeout:3000});
  const beforeMaintenance=requests.filter(r=>/node-rebind|node-manage/.test(r)).length;
  page.once('dialog',d=>d.dismiss());await direct.locator('[data-node-action="rebind"]').click();
  page.once('dialog',d=>d.dismiss());await direct.locator('[data-node-action="delete"]').click();
  assert.equal(requests.filter(r=>/node-rebind|node-manage/.test(r)).length,beforeMaintenance,'cancelled maintenance must not mutate');

  await click('[data-settings-tab="limits"]');await page.locator('#limit-name').selectOption('n-online');assert.equal(await page.locator('#limit-reset-day').inputValue(),'1');await page.locator('#limit-reset-day').fill('15');await click('#node-limits-form button[type="submit"]');await page.waitForFunction(()=>document.getElementById('limit-status').textContent==='已保存');assert.equal(limits['n-online'].reset_day,15);await page.waitForFunction(()=>document.getElementById('limit-reset-day').value==='15');await checkOverflow('billing cycle');
  await click('[data-view="overview"]');await page.waitForFunction(()=>document.getElementById('overview-month').textContent==='108 GB');await page.locator('#nodes [data-node="n-online"] .identity-text').click();await page.waitForFunction(()=>document.getElementById('detail-network-info').textContent.includes('本期套餐流量'));assert.match(await page.locator('#detail-network-info').innerText(),/每月 15 日/);await checkOverflow('cycle detail');
  await click('[data-view="settings"]');await click('[data-settings-tab="management"]');await page.waitForFunction(()=>!document.getElementById('management-save').disabled);await page.locator('#management-node').selectOption('n-router');await page.locator('#management-override').check();const policyGeometry=await page.locator('#management-form').evaluate(form=>{const cb=form.querySelector('#management-override'),r=cb.getBoundingClientRect(),label=cb.closest('label').querySelector('span').getBoundingClientRect(),input=form.querySelector('#management-cpu').getBoundingClientRect();return {checkbox:r.width>=14&&r.width<=20&&r.height>=14&&r.height<=20,inline:Math.abs((r.top+r.height/2)-(label.top+label.height/2))<5,field:input.height>=30&&input.height<=42,overflow:form.scrollWidth>form.clientWidth+2}});assert.ok(policyGeometry.checkbox&&policyGeometry.inline&&policyGeometry.field&&!policyGeometry.overflow,label+' settings geometry '+JSON.stringify(policyGeometry));await page.locator('#management-cpu').fill('75');await page.locator('#management-save').click();await page.waitForFunction(()=>document.getElementById('management-status').textContent.includes('已保存'));assert.equal(management.policies['n-router'].cpu_threshold,75);
  await page.waitForFunction(()=>document.getElementById('agent-op-availability').textContent.includes('不可用'));assert.equal(await page.locator('#agent-op-restart').isDisabled(),true);await page.waitForFunction(()=>document.getElementById('upgrade-summary').textContent.includes('旧版 4'));assert.equal(await page.locator('#upgrade-roster input:disabled').count(),4);assert.equal(await page.locator('#upgrade-submit').isDisabled(),true);await checkOverflow('node policy');await page.screenshot({path:path.join(out,label+'-node-policy.png'),fullPage:true});
  await page.locator('#management-node').selectOption('n-online');assert.equal(await page.locator('#management-override').isChecked(),false);await click('[data-settings-tab="storage"]');
  await page.waitForFunction(()=>document.querySelectorAll('#storage-kpis .storage-kpi').length===4&&!document.getElementById('storage-policy-save').disabled);
  await click('[data-storage-mode="full"]');assert.equal(await page.locator('#storage-days').inputValue(),'365');
  await click('#storage-policy-save');await page.waitForFunction(()=>document.getElementById('storage-policy-status').textContent.includes('已保存')&&!document.getElementById('storage-policy-save').disabled);
  assert.equal(policy.global.mode,'full');
  await click('[data-storage-mode="light"]');await click('#storage-policy-save');await page.waitForFunction(()=>document.getElementById('storage-policy-save').disabled===false);
  assert.equal(policy.global.mode,'light');
  await page.locator('#storage-policy-node').selectOption('n-router');
  await click('[data-storage-mode="minimal"]');await click('#storage-policy-save');await page.waitForFunction(()=>document.getElementById('storage-policy-save').disabled===false);
  assert.equal(policy.nodes['n-router'].mode,'minimal');
  await page.waitForFunction(()=>!document.getElementById('web-backup-create').disabled);page.once('dialog',d=>d.accept());await click('#web-backup-create');await page.waitForFunction(()=>document.querySelectorAll('.web-backup-row').length===1);assert.equal(webBackups.length,1);await click('.web-backup-row button:first-child');await page.waitForFunction(()=>document.getElementById('web-backup-status').textContent.includes('完整性校验通过'));await checkOverflow('backup list');page.once('dialog',d=>d.accept());await click('.web-backup-row button:last-child');await page.waitForFunction(()=>document.querySelectorAll('.web-backup-row').length===0);assert.equal(webBackups.length,0);
  await click('#storage-table-refresh');await page.locator('.storage-table-row').first().waitFor();
  await click('#storage-daily');await page.locator('.daily-traffic-row').first().waitFor();
  await checkPageThemes('storage','#view-settings .storage-section');await page.screenshot({path:path.join(out,label+'-storage.png'),fullPage:true});
  await page.goto('http://monitor.test/login');await page.locator('input[name="username"]').waitFor();await checkOverflow('login');
  await page.screenshot({path:path.join(out,label+'-login.png'),fullPage:true});
  assert.equal(errors.length,0,label+' JS errors: '+errors.join('; '));console.log('PASS',label,'all themes, layouts, header search, no group dropdown, summary filters, network totals, anomaly preference, charts, alerts, storage policy, table usage, daily traffic and login');await page.close();
 }
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
