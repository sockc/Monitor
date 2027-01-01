package main

const loginHTML=`<!doctype html><html lang="zh"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Monitor 登录</title><link rel="icon" type="image/svg+xml" href="/static/monitor.svg"><link rel="apple-touch-icon" sizes="180x180" href="/static/monitor-touch.png"><style>body{background:#0b1220;color:#e5ecf7;font:16px system-ui;display:grid;place-items:center;min-height:90vh}form{display:grid;gap:16px;background:#172339;padding:32px;border-radius:16px;width:min(340px,80vw)}input,button{padding:13px;border-radius:9px;border:1px solid #52617a;background:#0b1220;color:white}button{background:#2d77ca;cursor:pointer}</style><form method="post"><h2>Monitor 管理登录</h2><input type="password" name="token" placeholder="管理员令牌" required autocomplete="current-password"><button>登录</button></form></html>`
const dashboardHTML=`<!doctype html><html lang="zh"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Monitor · 监控中心</title><link rel="icon" type="image/svg+xml" href="/static/monitor.svg"><link rel="apple-touch-icon" sizes="180x180" href="/static/monitor-touch.png"><link rel="stylesheet" href="/static/style.css?v=0933"></head><body><header><h2 class="monitor-brand"><img class="brand-logo" src="/static/monitor.svg" alt="" width="32" height="32"><span>Monitor</span><small>CONTROL CENTER</small></h2><nav class="top-nav"><button type="button" class="nav-btn selected" data-view="overview" aria-current="page"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg><span>概览</span></button><button type="button" class="nav-btn" data-view="statistics"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 4v16h16M8 15l4-5 4 3 5-7"/></svg><span>统计</span></button><button type="button" class="nav-btn" data-view="alerts"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4"/></svg><span>告警</span></button><button type="button" class="nav-btn" data-view="settings"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3v3m0 12v3M3 12h3m12 0h3M5.6 5.6l2.1 2.1m8.6 8.6 2.1 2.1m0-12.8-2.1 2.1m-8.6 8.6-2.1 2.1"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/></svg><span>设置</span></button><button type="button" id="nav-search-toggle" class="nav-search-toggle" aria-expanded="false" aria-controls="nav-search-panel" aria-label="搜索服务器" title="搜索服务器"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4.5 4.5"/></svg></button></nav><div class="header-tools"><label class="theme-switch" for="theme-select"><span aria-hidden="true">✦</span><select id="theme-select" aria-label="页面主题"><option value="glass">梦幻玻璃</option><option value="dark">经典深色</option><option value="light">简约浅色</option></select></label><form method="post" action="/logout"><button class="logout-btn">退出</button></form></div><div id="nav-search-panel" class="nav-search-panel" role="search" aria-label="搜索服务器" hidden><div class="nav-search-input"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4.5 4.5"/></svg><input id="node-search" type="search" maxlength="120" aria-label="搜索服务器" placeholder="搜索名称、地区" autocomplete="off"><button type="button" id="nav-search-close" aria-label="关闭搜索" title="关闭并清除搜索">×</button></div><small id="nav-search-result" role="status">输入关键词筛选服务器</small></div></header><main><section class="view" id="view-overview">
 <div class="overview-headline">
  <div class="page-heading dashboard-heading"><div><h1>服务器概览</h1><p id="overview-hint" class="muted">节点实时状态与资源使用</p></div><div class="dashboard-updated"><span class="refresh-dot" aria-hidden="true"></span><span id="updated">加载中</span><button type="button" class="overview-refresh" id="overview-refresh" aria-label="立即刷新" title="立即刷新">↻</button></div></div>
  <div class="stats summary-strip" aria-label="节点状态汇总">
   <div class="summary-action" role="button" tabindex="0" data-summary-filter="all" aria-label="筛选总节点" aria-pressed="false"><span class="summary-icon">▣</span><div><small>全部</small><strong id="total">—</strong></div></div>
   <div class="summary-action" role="button" tabindex="0" data-summary-filter="online" aria-label="筛选在线节点" aria-pressed="false"><span class="summary-icon">●</span><div><small>在线</small><strong id="online">—</strong></div></div>
   <div class="summary-action" role="button" tabindex="0" data-summary-filter="offline" aria-label="筛选离线节点" aria-pressed="false"><span class="summary-icon">◌</span><div><small>离线</small><strong id="offline">—</strong></div></div>
   <div class="summary-action" role="button" tabindex="0" data-summary-filter="alert" aria-label="筛选异常节点" aria-pressed="false"><span class="summary-icon">◇</span><div><small>异常</small><strong id="alert-count">—</strong></div></div>
  </div>
 </div>
 <div class="dashboard-toolbar">
  <div class="dashboard-toolbar-head">
   <div class="toolbar-label"><h3>服务器列表</h3><span id="node-visible-count" class="muted">—</span></div>
   <div class="dashboard-toolbar-actions">
    <div class="overview-network-strip" aria-label="全局网络汇总"><div class="network-total network-rx"><span>↓ 下载</span><strong id="overview-rx">—</strong></div><div class="network-total network-tx"><span>↑ 上传</span><strong id="overview-tx">—</strong></div><div class="network-total network-month" title="各节点按配置时区统计的自然月采样流量之和；不受套餐重置日影响；共享链路可能重复计算"><span>本月流量</span><strong id="overview-month">—</strong></div></div>
    <div class="layout-switch" role="group" aria-label="服务器显示方式"><button type="button" class="layout-button" data-layout="cards">标准</button><button type="button" class="layout-button active" data-layout="compact">紧凑</button><button type="button" class="layout-button" data-layout="list">列表</button><select id="mobile-layout-select" aria-label="服务器显示方式"><option value="cards">标准</option><option value="compact" selected>紧凑</option><option value="list">列表</option></select></div>
   </div>
  </div>
 </div>
 <section id="nodes" aria-label="服务器列表"></section>
 <div id="node-info-backdrop" class="node-info-backdrop" hidden></div><div id="node-quick-info" class="node-quick-info" role="region" aria-label="机器基本信息" hidden></div>
</section><section class="view" id="view-detail" hidden>
 <div class="detail-heading detail-top"><button type="button" id="detail-back" class="subtle-btn">← 返回列表</button><div class="detail-identity"><span class="eyebrow">节点详情</span><h1 id="detail-title">服务器详情</h1><p id="detail-subtitle" class="muted"></p></div><div id="detail-status" class="detail-live muted"></div></div>
 <div class="section-tabs" id="detail-tabs" role="tablist" aria-label="服务器详情分类"><button type="button" class="detail-tab selected" data-detail-tab="performance" role="tab" aria-selected="true" aria-controls="detail-performance">性能</button><button type="button" class="detail-tab" data-detail-tab="network" role="tab" aria-selected="false" aria-controls="detail-network">网络</button><button type="button" class="detail-tab" data-detail-tab="system" role="tab" aria-selected="false" aria-controls="detail-system">系统</button></div>
 <div class="detail-pane" id="detail-performance" role="tabpanel">
  <div class="detail-metrics" id="detail-metrics"></div>
  <section class="history-panel ui-panel"><div class="panel-title"><div><h3>历史资源趋势</h3><p class="muted">CPU、内存及磁盘的使用率变化</p></div><select id="detail-hours" aria-label="趋势范围"><option value="24">24 小时</option><option value="168">7 天</option><option value="720">30 天</option><option value="8760">365 天（资源，流量30天）</option></select></div><div class="chart-legend"><span class="legend-cpu">CPU</span><span class="legend-memory">内存</span><span class="legend-disk">磁盘</span><small>折线为平均值，触摸查看区间峰值</small></div><canvas id="detail-chart" width="900" height="240" aria-label="CPU、内存和磁盘趋势图" tabindex="0"></canvas><div id="detail-point" class="chart-readout" role="status">触摸图表查看各项指标</div><p id="detail-chart-status" class="muted"></p></section>
 </div>
 <div class="detail-pane" id="detail-network" role="tabpanel" hidden>
  <section class="history-panel ui-panel network-quality-panel">
   <div class="panel-title"><div><h3>网络质量</h3><p class="muted">Agent 至 Monitor 服务端的 TCP 连接探测</p></div></div>
   <div class="network-quality-kpis">
    <div><small>TCP 连接延迟</small><strong id="network-rtt">—</strong></div>
    <div><small>TCP 探测失败率</small><strong id="network-fail">—</strong></div>
    <div><small>ICMP 丢包率</small><strong id="network-icmp-loss">—</strong></div>
    <div><small>探测时间</small><strong id="network-time">暂无数据</strong></div>
   </div>
   <p class="field-hint">每分钟尝试 3 次 TCP 连接及可用时的 ICMP Ping；TCP 失败率不是丢包率。部分服务端禁 Ping 时可能显示 ICMP 100% 丢包，但 HTTPS 仍然可用。</p>
   <div class="panel-title"><h3>服务端心跳覆盖率</h3></div>
   <div class="network-quality-kpis" id="uptime-windows"><div>24 小时：—</div><div>7 天：—</div><div>30 天：—</div></div>
   <p class="field-hint">以 Monitor 收到心跳的分钟数计算；新节点从首次上报开始统计。不是独立 SLA 在线率。</p>
  </section>
  <section class="history-panel ui-panel boot-stability-panel" aria-labelledby="boot-stability-title">
   <div class="panel-title"><div><h3 id="boot-stability-title">本次开机稳定性</h3><p class="muted">上报中断、Server 相关时段及 Agent 本地证据</p></div><button type="button" id="boot-stability-refresh" class="subtle-btn">刷新</button></div>
   <p id="boot-stability-status" class="field-hint" role="status">按需加载</p>
   <div id="boot-stability-current" class="boot-stability-content"></div>
   <p class="field-hint">上报间隔不等于实际断网；Server 时段重叠仅提示可能相关。三个来源独立统计，不相加。</p>
   <details class="boot-stability-disclosure"><summary>最近中断及历次开机观测周期</summary><div id="boot-stability-events" class="boot-stability-content"></div><div id="boot-stability-cycles" class="boot-stability-content"></div></details>
   <details class="boot-stability-disclosure"><summary>保留心跳历史（约31天，分钟级估算）</summary><div id="boot-stability-history" class="boot-stability-content"></div></details>
   <details class="boot-stability-disclosure"><summary>Agent 本地故障证据（最近256条）</summary><div id="boot-stability-agent" class="boot-stability-content"></div></details>
  </section>
  <section class="history-panel ui-panel"><div class="panel-title"><div><h3>网络概览</h3><p class="muted">实时速率、流量及统计口径</p></div></div><div id="detail-network-info" class="detail-data-grid"></div></section>
  <section class="history-panel ui-panel"><div class="panel-title"><h3>历史网络流量</h3></div><p id="detail-traffic" class="muted"></p><p class="field-hint">历史流量为采样估算，可能与服务商计费数据不同。</p></section>
 </div>
 <div class="detail-pane" id="detail-system" role="tabpanel" hidden>
  <section class="history-panel ui-panel system-detail-panel"><div class="panel-title"><div><h3>网络地址</h3><p class="muted">WAN 分配地址或出站公网地址，不代表入站可达性</p></div></div><div id="detail-addresses" class="detail-data-grid system-data-grid"></div></section>
  <div class="system-detail-columns">
   <section class="history-panel ui-panel system-detail-panel"><div class="panel-title"><div><h3>系统信息</h3><p class="muted">主机、操作系统与 Agent</p></div></div><div id="detail-info" class="detail-data-grid system-data-grid"></div></section>
   <section class="history-panel ui-panel system-detail-panel"><div class="panel-title"><div><h3>硬件资源</h3><p class="muted">处理器、内存与存储</p></div></div><div id="detail-hardware" class="detail-data-grid system-data-grid"></div></section>
  </div>
  <section class="history-panel ui-panel" id="detail-fixed-disks-panel" hidden><div class="panel-title"><div><h3>固定磁盘</h3><p class="muted">各盘符独立统计，不改变系统盘告警</p></div></div><div id="detail-fixed-disks" class="detail-data-grid"></div></section>
 </div>
</section>
<section class="view" id="view-alerts" hidden>
 <div class="section-heading"><div><span class="eyebrow">系统事件</span><h1>告警记录</h1><p class="muted">查看触发中的问题与已经恢复的事件</p></div></div>
 <section class="history-panel ui-panel"><div class="panel-title"><div><h3>近期事件</h3><p class="muted">按最新时间排序</p></div><button type="button" id="refresh-alerts" class="subtle-btn">刷新</button></div><div class="event-filters" role="group" aria-label="告警筛选"><button type="button" data-alert-mode="active" class="selected">告警中</button><button type="button" data-alert-mode="recovered">已恢复</button><button type="button" data-alert-mode="all">全部</button><span id="alert-summary" class="muted"></span></div><div id="alert-events" class="event-list"></div></section>
</section>
<section class="view" id="view-settings" hidden>
 <div class="section-heading"><div><span class="eyebrow">Monitor / 管理中心</span><h1>系统设置</h1><p class="muted">按任务分类管理服务器、流量提醒与安全选项</p></div></div>
 <div class="settings-shell">
  <nav class="settings-menu" role="tablist" aria-label="设置分类">
   <button type="button" class="settings-tab selected" data-settings-tab="nodes" role="tab" aria-selected="true" aria-controls="settings-nodes"><span class="menu-icon">▣</span><span class="menu-copy"><strong>节点管理</strong><small>名称、排序、添加和删除</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="limits" role="tab" aria-selected="false" aria-controls="settings-limits"><span class="menu-icon">◷</span><span class="menu-copy"><strong>流量与到期</strong><small>额度、时区和提醒</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="alerts" role="tab" aria-selected="false" aria-controls="settings-alerts"><span class="menu-icon">♢</span><span class="menu-copy"><strong>告警规则</strong><small>阈值、离线和通知</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="management" role="tab" aria-selected="false" aria-controls="settings-management"><span class="menu-icon">◈</span><span class="menu-copy"><strong>节点策略</strong><small>独立告警、维护窗口、操作记录</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="appearance" role="tab" aria-selected="false" aria-controls="settings-appearance"><span class="menu-icon">☼</span><span class="menu-copy"><strong>外观主题</strong><small>玻璃、深色、浅色</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="storage" role="tab" aria-selected="false" aria-controls="settings-storage"><span class="menu-icon">▤</span><span class="menu-copy"><strong>存储维护</strong><small>数据库、磁盘及历史保留</small></span></button>
   <button type="button" class="settings-tab" data-settings-tab="account" role="tab" aria-selected="false" aria-controls="settings-account"><span class="menu-icon">◈</span><span class="menu-copy"><strong>账户安全</strong><small>管理员密码</small></span></button>
  </nav>
  <div class="settings-content">
   <div class="settings-pane" id="settings-nodes" role="tabpanel">
    <div class="settings-pane-heading"><div><h2>节点管理</h2><p class="muted">维护名称、位置和备注，或生成新的 Agent 安装命令</p></div><div class="add-node-anchor"><button type="button" id="show-add-node" aria-expanded="false" aria-controls="add-menu" class="primary-btn">＋ 添加节点</button></div></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>费用汇总</h3><p class="muted">按原币种分别显示月均与年化经常性费用；一次性费用独立统计，不换算汇率。</p></div><div id="node-cost-summary" class="detail-data-grid"></div></section>
    <section class="settings-card"><div class="settings-card-heading"><h3>编辑节点</h3><p class="muted">可拖动排序（电脑）或点击上下箭头（手机），自动同步；编辑名称、位置等资料仍需单独保存。</p></div>
     <div class="node-editor-head" aria-hidden="true"><span>节点 / 状态</span><span>位置</span><span>操作</span></div>
     <div id="node-order-status" class="form-feedback" role="status"></div>
     <div id="node-editor-list" class="node-editor-list"><p class="field-hint">正在读取节点…</p></div>
    </section>
    <dialog id="metadata-dialog" class="metadata-dialog" aria-labelledby="metadata-title"><section class="settings-card" id="metadata-advanced" hidden><div class="settings-card-heading"><div><h3 id="metadata-title">完整配置</h3><p class="muted">修改套餐、国旗、线路和到期信息；这些设置不会影响 Agent 在线</p></div><button type="button" id="metadata-advanced-close" class="subtle-btn">关闭</button></div>
     <form id="metadata-form" class="settings-form">
      <label class="form-field form-wide node-identity-readonly" hidden><span>节点 ID（系统生成，固定）</span><select id="metadata-name" aria-label="选择服务器"></select></label>
      <label class="form-field"><span>显示名称</span><input id="metadata-display" maxlength="60" placeholder="例如 香港主服务器"></label>
      <input id="metadata-group" type="hidden"><label class="form-field"><span>首页显示顺序</span><input id="metadata-sort" type="number" min="0" max="9999" step="1" placeholder="0"><small>数字越小越靠前；相同则按名称排序</small></label><label class="form-field"><span>服务器位置（手动覆盖）</span><input id="metadata-location" maxlength="80" placeholder="留空使用 IP 自动定位" autocomplete="off"><small id="metadata-auto-location">等待 Agent 获取公网 IP 位置</small></label>
      <div class="form-section-title form-wide"><strong>套餐与线路</strong><small>价格、G 口和 IP 支持由你确认填写，避免误识别</small></div>
      <label class="form-field"><span>服务商</span><input id="metadata-provider" maxlength="80" placeholder="例如 CloudCone / Oracle"></label>
      <label class="form-field"><span>国家代码（国旗）</span><input id="metadata-country" maxlength="2" placeholder="留空根据 IP 获取，例如 US / HK" autocapitalize="characters"><small>两位英文国家代码；留空自动识别</small></label>
      <label class="form-field"><span>价格</span><input id="metadata-price" type="number" min="0" max="100000000" step="0.01" value="0"></label>
      <label class="form-field"><span>币种</span><select id="metadata-currency"><option value="USD">USD 美元</option><option value="CNY">CNY 人民币</option><option value="EUR">EUR 欧元</option><option value="GBP">GBP 英镑</option><option value="HKD">HKD 港币</option><option value="JPY">JPY 日元</option><option value="SGD">SGD 新币</option><option value="TWD">TWD 台币</option><option value="AUD">AUD 澳元</option><option value="CAD">CAD 加元</option></select></label>
      <label class="form-field"><span>计费周期</span><select id="metadata-cycle"><option value="year">每年</option><option value="month">每月</option><option value="quarter">每季度</option><option value="one_time">一次性</option></select></label>
      <label class="form-field"><span>带宽端口（Mbps）</span><input id="metadata-port" type="number" min="0" max="1000000" step="1" placeholder="例如 1000 = 1G 口"><small>0 表示未知，不等于测速结果</small></label>
      <label class="form-field"><span>IPv4</span><select id="metadata-ipv4"><option value="-1">自动检测／未知时隐藏</option><option value="1">支持</option><option value="0">不支持</option></select></label>
      <label class="form-field"><span>IPv6</span><select id="metadata-ipv6"><option value="-1">自动检测／未知时隐藏</option><option value="1">支持</option><option value="0">不支持</option></select></label>
      <div class="form-section-title form-wide"><strong>费用与到期</strong><small>与「流量与到期」页面共用同一组数据</small></div>
      <label class="form-field"><span>本期开始日期</span><input id="metadata-start" type="date"><small>用于计算到期进度；不填写则隐藏进度条</small></label>
      <label class="form-field"><span>到期日期</span><input id="metadata-expires" type="date"></label>
      <label class="form-field"><span>每月流量额度（GB）</span><input id="metadata-quota" type="number" min="0" max="1000000" step="0.1" value="0"><small>0 表示未设置流量套餐</small></label>
      <label class="form-field form-wide"><span>备注信息</span><textarea id="metadata-notes" maxlength="500" rows="3" placeholder="可选：用途、配置说明或运营商"></textarea></label>
      <div class="form-actions"><button type="submit" class="primary-btn">保存基本资料</button><span id="metadata-status" class="form-feedback" role="status"></span></div>
     </form>
    </section></dialog>
    <section class="settings-card" id="node-rebind-panel" hidden><div class="settings-card-heading"><div><h3>重新连接 Agent</h3><p class="muted">复制这一条命令到对应 VPS，即可更新节点凭据并恢复上报。不需要卸载重装</p></div><button type="button" id="node-rebind-close" class="subtle-btn">收起</button></div>
     <label class="form-field"><span>重新连接命令（仅显示本次生成的令牌）</span><textarea id="node-rebind-command" readonly rows="3" spellcheck="false"></textarea></label>
     <div class="form-actions"><button id="node-rebind-copy" type="button" class="primary-btn">复制命令</button><span id="node-rebind-status" class="form-feedback" role="status"></span></div>
     <p class="field-hint">重新连接会轮换该节点认证令牌，原令牌立即失效。节点历史和显示资料不变，请立即在对应 VPS 执行命令。</p>
    </section>
    <div id="add-menu" class="add-menu" hidden><button type="button" data-install-platform="linux">Linux <span aria-hidden="true">⧉</span></button><button type="button" data-install-platform="windows">Windows <span aria-hidden="true">⧉</span></button><button type="button" data-install-platform="openwrt">OpenWrt <span aria-hidden="true">⧉</span></button><textarea id="install-command" readonly rows="3" spellcheck="false" aria-label="安装命令（复制失败时手动复制）" hidden></textarea><button id="finish-manual-copy" type="button" hidden>已手动复制 <span aria-hidden="true">✓</span></button></div><span id="create-status" class="add-copy-feedback" role="status" hidden></span>
   </div>
   <div class="settings-pane" id="settings-limits" role="tabpanel" hidden>
    <div class="settings-pane-heading"><div><h2>流量与到期提醒</h2><p class="muted">按服务器分别设置统计时区、月额度及续费提醒</p></div></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>节点流量规则</h3><p class="muted">流量汇总按采样计数，无法补齐掉线期间的数据</p></div>
     <form id="node-limits-form" class="settings-form">
      <label class="form-field form-wide"><span>选择服务器</span><select id="limit-name" aria-label="服务器节点"></select></label>
      <label class="form-field"><span>统计时区</span><input id="limit-timezone" list="monitor-timezones" maxlength="64" placeholder="Asia/Shanghai" required><small>决定今日、自然月与套餐周期的日期边界</small></label>
      <datalist id="monitor-timezones"><option value="UTC"><option value="Asia/Shanghai"><option value="Asia/Hong_Kong"><option value="Asia/Tokyo"><option value="Europe/Amsterdam"><option value="Europe/London"><option value="America/Los_Angeles"><option value="America/New_York"></datalist>
      <label class="form-field"><span>每月流量重置日</span><input id="limit-reset-day" type="number" min="1" max="31" step="1" value="1" required><small>1 日为自然月；短月份按月末重置。调整后根据已有采样重新计算本期，不删除历史。</small></label>
      <label class="form-field"><span>月流量额度（GB）</span><input id="limit-quota" type="number" min="0" max="1000000" step="0.1" value="0"><small>填 0 表示不启用额度告警</small></label>
      <label class="form-field"><span>到期日期</span><input id="limit-expires" type="date"><small>留空则不提醒到期</small></label>
      <div class="form-actions"><button type="submit" class="primary-btn">保存流量与到期设置</button><span id="limit-status" class="form-feedback" role="status"></span></div>
     </form>
    </section>
    <div class="settings-note"><strong>提醒触发条件</strong><p>套餐周期流量达到 80%、90%、100%；到期前 30、15、7 天。统计流量并非云服务商的计费数据。</p></div>
   </div>
   <div class="settings-pane" id="settings-alerts" role="tabpanel" hidden>
    <div class="settings-pane-heading"><div><h2>告警规则</h2><p class="muted">调整触发阈值与 Webhook 通知地址</p></div></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>资源与离线阈值</h3><p class="muted">资源异常达到持续时间后触发，避免瞬时波动误报</p></div>
     <form id="alerts-form" class="settings-form">
      <label class="form-field"><span>离线判定（秒）</span><input id="a-offline" type="number" min="30" max="3600"></label>
      <label class="form-field"><span>持续时间（秒）</span><input id="a-duration" type="number" min="30" max="3600"></label>
      <label class="form-field"><span>CPU 告警阈值（%）</span><input id="a-cpu" type="number" min="1" max="100"></label>
      <label class="form-field"><span>内存告警阈值（%）</span><input id="a-memory" type="number" min="1" max="100"></label>
      <label class="form-field"><span>磁盘告警阈值（%）</span><input id="a-disk" type="number" min="1" max="100"></label>
      <label class="form-field form-wide"><span>Webhook 通知地址</span><input id="a-webhook" type="url" placeholder="https://example.com/webhook"><small>可选，仅允许 HTTPS 地址</small></label>
      <div class="form-actions"><button type="submit" class="primary-btn">保存告警规则</button><span id="alerts-status" class="form-feedback" role="status"></span></div>
     </form>
    </section>
       <section class="settings-card"><div class="settings-card-heading"><div><h3>Telegram 通知</h3><p class="muted">复用现有告警及维护静默规则。Bot Token 仅用于服务端发送，不回显。</p></div><button type="button" class="subtle-btn" id="telegram-refresh">刷新</button></div>
     <form id="telegram-form" class="settings-form" autocomplete="off">
      <label class="form-field form-wide settings-check"><input type="checkbox" id="telegram-enabled"><span>启用 Telegram 通知</span></label>
      <label class="form-field"><span>Bot Token</span><input type="password" id="telegram-token" maxlength="160" autocomplete="new-password" placeholder="留空保留已保存凭据"><small id="telegram-configured"></small></label>
      <label class="form-field"><span>Chat ID</span><input type="text" id="telegram-chat" maxlength="20" autocomplete="off" placeholder="-100…"></label>
      <label class="form-field settings-check"><input type="checkbox" id="telegram-ipv4"><span>公网 IPv4 变化</span></label>
      <label class="form-field"><span>公网 IPv6 变化</span><select id="telegram-ipv6"><option value="off">关闭</option><option value="prefix">仅 /64 前缀变化</option><option value="address">完整地址变化</option></select></label>
      <label class="form-field settings-check"><input type="checkbox" id="telegram-wan"><span>OpenWrt WAN 重拨</span></label>
      <label class="form-field settings-check"><input type="checkbox" id="telegram-wan-ipv4"><span>OpenWrt 私网 / CGNAT WAN IPv4 变化</span></label>
       <label class="form-field settings-check"><input type="checkbox" id="telegram-ipv6-pd"><span>OpenWrt IPv6-PD 委派前缀变化</span></label>
       <small class="form-wide field-hint">IP 变化连续三次有效上报确认，随后在 120 秒窗口内合并同节点同类型变化；前缀模式忽略同一 /64 内的地址轮换。WAN 重拨检测需要支持 WAN 时长的 Agent。</small>
      <div class="form-actions"><button type="submit" class="primary-btn">保存通知设置</button><button type="button" id="telegram-test" class="subtle-btn" disabled>测试发送</button><button type="button" id="telegram-clear" class="danger-btn" disabled>清除凭据</button><span id="telegram-status" class="form-feedback" role="status"></span></div>
     </form>
     <details><summary>最近投递记录</summary><div id="telegram-deliveries" class="detail-data-grid"></div></details>
    </section>
</div>
   <div class="settings-pane" id="settings-management" role="tabpanel" hidden>
    <div class="settings-pane-heading"><div><h2>节点策略</h2><p class="muted">单节点告警配置及限时维护，不影响实时监控、流量和历史数据。</p></div><button type="button" id="management-refresh" class="subtle-btn">刷新</button></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>独立告警与维护窗口</h3></div><form id="management-form" class="settings-form">
    <label class="form-field form-wide"><span>选择服务器</span><select id="management-node"></select></label><label class="form-field form-wide settings-check"><input id="management-override" type="checkbox"><span>使用独立资源告警阈值</span></label>
    <label class="form-field"><span>离线判定（秒）</span><input id="management-offline" type="number" min="30" max="3600" required></label><label class="form-field"><span>持续时间（秒）</span><input id="management-duration" type="number" min="30" max="3600" required></label>
    <label class="form-field"><span>CPU（%）</span><input id="management-cpu" type="number" min="1" max="100" step="0.1" required></label><label class="form-field"><span>内存（%）</span><input id="management-memory" type="number" min="1" max="100" step="0.1" required></label><label class="form-field"><span>磁盘（%）</span><input id="management-disk" type="number" min="1" max="100" step="0.1" required></label>
    <label class="form-field form-wide"><span>维护结束时间（本地时间）</span><input id="management-until" type="datetime-local"><small id="management-current">留空结束维护，最长7天。</small></label><div class="form-wide field-hint">维护期间暂停离线、CPU、内存、磁盘、网络告警的评估和通知；已有未恢复事件保留，流量与到期提醒继续运行。结束后按实际状态恢复评估。所有阈值仍使用全局 Webhook。</div>
    <div class="form-actions"><button type="submit" id="management-save" class="primary-btn" disabled>保存节点策略</button><span id="management-status" role="status" class="form-feedback"></span></div></form></section>
    <section class="settings-card"><div class="settings-card-heading"><div><h3>Agent 受限操作</h3><p class="muted">仅本地显式启用且在线的 Linux systemd Agent 可重启；不执行 Shell 或主机重启。</p></div><button type="button" id="agent-op-refresh" class="subtle-btn">刷新</button></div><div class="form-field"><label for="agent-op-node">服务器</label><select id="agent-op-node"></select><small id="agent-op-availability" role="status">正在读取状态</small></div><div class="form-actions"><button type="button" id="agent-op-restart" class="subtle-btn" disabled>重启 Agent</button><span id="agent-op-status" role="status" class="form-feedback"></span></div><div id="agent-op-history" class="detail-data-grid"></div></section>
    <section class="settings-card"><div class="settings-card-heading"><div><h3>Agent 版本与升级</h3><p class="muted">按当前 Server 版本比较；仅在线、独立授权、支持升级的 Linux 节点可提交。同一批最多3台，默认关闭。</p></div><button type="button" id="upgrade-refresh" class="subtle-btn">刷新版本</button></div><div id="upgrade-summary" class="detail-data-grid" role="status">等待读取版本</div><div id="upgrade-roster" class="detail-data-grid"></div><div class="form-actions"><button type="button" id="upgrade-submit" class="primary-btn" disabled>升级所选节点</button><span id="upgrade-status" role="status" class="form-feedback"></span></div><details><summary>升级记录</summary><div id="upgrade-history" class="detail-data-grid"></div></details></section>
    <section class="settings-card"><div class="settings-card-heading"><h3>管理操作记录</h3><p class="muted">最近100条关键管理操作；不记录令牌或密码。远程重启与升级另有任务记录。</p></div><div id="management-audit" class="detail-data-grid"></div></section>
   </div>
   <div class="settings-pane" id="settings-appearance" role="tabpanel" hidden>
    <div class="settings-pane-heading"><div><h2>外观主题</h2><p class="muted">主题只影响当前浏览器，不修改服务器运行配置</p></div></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>选择面板外观</h3><p class="muted">默认使用参考图中的柔和背景和磨砂玻璃卡片风格</p></div>
      <div class="theme-options" role="group" aria-label="选择监控面板主题">
       <button class="theme-choice" type="button" data-theme-choice="glass"><span class="theme-thumb theme-thumb-glass"></span><strong>梦幻玻璃</strong><small>默认 · 柔和背景与透明卡片</small></button>
       <button class="theme-choice" type="button" data-theme-choice="dark"><span class="theme-thumb theme-thumb-dark"></span><strong>经典深色</strong><small>高对比度的深色监控面板</small></button>
       <button class="theme-choice" type="button" data-theme-choice="light"><span class="theme-thumb theme-thumb-light"></span><strong>简约浅色</strong><small>清爽亮色，适合白天使用</small></button>
      </div>
      <p id="theme-status" class="field-hint" role="status">主题选择将保存在当前浏览器中。</p>
    </section>
    <section class="settings-card"><div class="settings-card-heading"><h3>首页显示</h3><p class="muted">仅影响当前浏览器，不改变已保存的服务器顺序。</p></div><label class="home-pref"><input type="checkbox" id="home-alert-first">异常节点优先（全部节点）</label></section><section class="settings-card"><div class="settings-card-heading"><h3>卡片字段自定义</h3><p class="muted">每种显示模式分别选择字段；在线状态与重要告警始终保留。只影响当前浏览器。</p></div>
      <div class="card-fields-head"><label>卡片模式 <select id="card-fields-layout"><option value="cards">标准</option><option value="compact">紧凑</option><option value="list">列表</option></select></label><button type="button" id="card-fields-reset" class="subtle-btn">恢复该模式默认</button></div>
      <div id="card-fields-options" class="card-fields-options" role="group" aria-label="卡片可见字段"></div>
      <p class="field-hint">修改后首页对应卡片即时更新。异常提示及服务器状态不能隐藏。</p>
      <div id="card-fields-preview" class="card-fields-preview" aria-live="polite"></div>
    </section>
   </div>
 <div class="settings-pane" id="settings-storage" role="tabpanel" hidden>
  <div class="settings-pane-heading"><div><h2>存储维护</h2><p class="muted">查看磁盘使用、调整资源历史策略和长期流量</p></div><button type="button" id="storage-refresh" class="subtle-btn">刷新状态</button></div>
  <section class="settings-card storage-section"><div class="panel-title"><h3>存储概览</h3><span id="storage-status" class="storage-status" role="status">按需加载</span></div>
  <div id="storage-kpis" class="storage-kpis"></div><div id="storage-budget-bars" class="storage-budget-bars"></div>
  <details class="storage-disclosure"><summary>数据库与备份详细信息</summary><div id="storage-values" class="detail-data-grid"></div></details>
  <p class="field-hint">数据库有效页与 WAL 使用软上限；物理压缩请使用 sudo monitorctl db-maintain。</p></section>
  <section class="settings-card storage-section"><div class="panel-title"><div><h3>网页数据库备份</h3><p class="muted">独立于命令行备份，默认关闭；最多3份，合计256 MiB。新网页备份不含 Telegram 凭据，恢复后需重新配置通知。</p></div><button type="button" id="web-backup-refresh" class="subtle-btn">刷新</button></div>
  <div id="web-backup-summary" class="field-hint" role="status">按需读取</div><div class="form-actions"><button type="button" id="web-backup-create" class="primary-btn" disabled>创建备份</button></div><p id="web-backup-status" role="status" class="form-feedback"></p>
  <div id="web-backup-list" class="web-backup-list"></div><p class="field-hint">快照包含配置和凭据哈希，请妥善保管。网页不支持在线恢复；不影响 root 备份，不自动删除。恢复或大数据库备份仍使用本地维护流程。</p></section>
  <section class="settings-card storage-section"><div class="panel-title"><h3>资源历史策略</h3><span class="muted">实时监控和流量不受影响</span></div>
  <form id="storage-policy-form">
  <label class="form-field"><span>适用范围</span><select id="storage-policy-node"><option value="">全局默认</option></select></label>
  <label class="form-field"><span>存储模式</span><select id="storage-mode"><option value="inherit">继承全局</option><option value="minimal">极简 · 不保存资源曲线</option><option value="light">轻量 · 5分钟汇总</option><option value="full">完整 · 5秒及分级汇总</option></select></label>
  <div class="storage-mode-choices" id="storage-mode-choices" role="group" aria-label="存储模式快速选择">
   <button type="button" data-storage-mode="minimal"><strong>极简</strong><small>仅实时资源状态</small><span>无新历史</span></button>
   <button type="button" data-storage-mode="light"><strong>轻量</strong><small>5分钟汇总</small><span>默认30天</span></button>
   <button type="button" data-storage-mode="full"><strong>完整</strong><small>5秒及分级归档</small><span>默认365天</span></button>
  </div>
  <label class="form-field"><span>新历史保留天数（1–365）</span><input type="number" id="storage-days" min="1" max="365" required></label>
  <div id="storage-global-limits"><label class="form-field"><span>数据库软上限（MiB）</span><input type="number" id="storage-db-limit" min="32" max="1048576" required></label><label class="form-field"><span>备份目录软上限（MiB）</span><input type="number" id="storage-backup-limit" min="32" max="1048576" required></label></div>
  <p class="field-hint storage-policy-hint">策略仅影响新资源历史，不自动删除已有历史。磁盘不足或数据库超额时暂停非必要历史；备份优先保留至少3份托管恢复点及手工备份。断电可能丢失未落盘的资源汇总，不影响已提交的流量。</p>
  <div class="storage-save-row"><button type="submit" id="storage-policy-save" class="primary-btn" disabled>保存策略</button><p id="storage-policy-status" role="status"></p></div></form></section>
  <section class="settings-card storage-section"><div class="panel-title"><div><h3>数据表空间分布</h3><p class="muted">SQLite 实际页面占用，包含索引</p></div><button type="button" id="storage-table-refresh" class="subtle-btn">查询</button></div><div id="storage-tables" class="storage-table-list" role="status">按需查询，不进行持续全库扫描。</div></section>
  <section class="settings-card storage-section"><div class="panel-title"><h3>长期流量（UTC 日汇总）</h3></div><div class="storage-daily-controls"><select id="storage-node" aria-label="选择节点"></select><button type="button" id="storage-daily">查询最近 366 条</button><button type="button" id="storage-older" disabled>更早记录</button></div><div id="storage-daily-list" role="status">选择节点查询长期流量。</div></section>
 </div>
 <div class="settings-pane" id="settings-account" role="tabpanel" hidden>
    <div class="settings-pane-heading"><div><h2>账户安全</h2><p class="muted">管理管理员凭据与账户访问</p></div></div>
    <section class="settings-card"><div class="settings-card-heading"><h3>管理员密码</h3><p class="muted">定期更换管理员密码，避免在不受信任的环境中保存令牌</p></div><a class="primary-link" href="/password">修改管理员密码 →</a></section>
   </div>
  </div>
 </div>
</section>
<section class="view" id="view-statistics" hidden>
 <div class="section-heading"><div><span class="eyebrow">趋势与用量</span><h1>历史统计</h1><p class="muted">切换节点和时间范围，分析资源与网络使用情况</p></div></div>
 <section class="history-panel ui-panel"><div class="panel-title"><div><h3>资源使用趋势</h3><p class="muted">CPU、内存、磁盘历史使用率</p></div></div>
  <div class="history-controls stat-filters"><button type="button" id="history-node-pick" class="subtle-btn">选择服务器</button><select id="history-name" class="accessible-picker-source" aria-label="服务器"></select><dialog id="history-node-dialog" class="node-picker" aria-label="选择服务器"><div class="node-picker-head"><strong>选择服务器</strong><button type="button" id="history-node-close" class="subtle-btn">关闭</button></div><input type="search" id="history-node-query" placeholder="搜索名称、地区" aria-label="搜索服务器"><div id="history-node-options" class="node-picker-options"></div></dialog><select id="history-hours" aria-label="范围"><option value="24">24 小时</option><option value="168">7 天</option><option value="720">30 天</option><option value="8760">365 天</option></select><select id="history-metric" aria-label="指标"><option value="cpu">CPU</option><option value="memory">内存</option><option value="disk">磁盘</option></select></div>
  <div class="chart-legend" id="history-legend" data-metric="cpu"><span class="legend-cpu">平均值</span><span class="legend-range">最低—最高区间</span></div><canvas id="history-chart" width="900" height="260" aria-label="历史趋势图" tabindex="0"></canvas><div id="history-point" class="chart-readout" role="status">触摸或移动到曲线上查看数值</div><p id="history-status" class="muted"></p>
 </section>
 <section class="history-panel ui-panel"><div class="panel-title"><div><h3>历史网络流量</h3><p class="muted" id="traffic-range-note">流量历史最多30天，柱状图展示最近24个小时区间</p></div></div><p id="traffic-summary" class="muted">选择节点和时间范围查看接收、发送量。</p><div id="traffic-kpis" class="storage-kpis"></div><div class="chart-legend"><span class="legend-cpu">接收</span><span class="legend-memory">发送</span></div><div id="traffic-bars"></div></section>
</section><footer class="muted">Monitor · V0.9.33 · 实时状态每 5 秒更新</footer></main><script src="/static/app.js?v=0933" defer></script></body></html>`
