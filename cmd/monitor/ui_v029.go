package main

const systemDetailsCSS=`
#detail-system .system-detail-columns{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;align-items:start}
#detail-system .system-detail-columns>.history-panel{min-width:0;margin:0}
#detail-system .system-data-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
#detail-system #detail-addresses{grid-template-columns:repeat(3,minmax(0,1fr))}
#detail-system #detail-addresses>div:nth-child(-n+2){grid-column:span 1}
#detail-system .system-data-grid>div{min-width:0;padding:9px 12px;border-radius:8px;line-height:1.45}
#detail-system .system-data-grid strong{font-size:14px;overflow-wrap:anywhere;word-break:normal;white-space:normal}
#detail-system .system-data-grid .muted{font-size:12px}
@media(max-width:820px){#detail-system .system-detail-columns{grid-template-columns:minmax(0,1fr)}#detail-system #detail-addresses{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:420px){#detail-system #detail-addresses>div:nth-child(-n+2){grid-column:1/-1}#detail-system .system-data-grid>div{padding:8px 9px}#detail-system .system-data-grid strong{font-size:13px}}
`
