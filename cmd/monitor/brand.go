package main

import _ "embed"

//go:embed monitor-touch.png
var monitorTouchPNG []byte

const monitorBrandSVG=`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect x="2" y="2" width="92" height="92" rx="22" fill="#102538"/><rect x="17" y="22" width="62" height="45" rx="8" fill="none" stroke="#59c9fa" stroke-width="4"/><path d="M24 45h11l7-13 9 25 8-16h13" fill="none" stroke="#4ade80" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/><path d="M48 67v9m-13 0h26" fill="none" stroke="#59c9fa" stroke-width="4" stroke-linecap="round"/></svg>`
const monitorBrandCSS=`
body>header .monitor-brand>.brand-logo{width:32px;height:32px;flex:none;display:block}
body>header .monitor-brand small{letter-spacing:.65px}
body>header .top-nav{background:var(--m-inset)!important;border:1px solid var(--m-line)!important;gap:3px!important;padding:3px!important;border-radius:10px!important}
body>header .top-nav .nav-btn{position:relative;color:var(--m-muted)!important;box-shadow:none!important;min-height:34px}
body>header .top-nav .nav-btn.selected{background:var(--m-surface)!important;color:var(--m-accent)!important;box-shadow:inset 0 0 0 1px var(--m-line)!important}
body>header .top-nav .nav-btn.selected::after{content:'';position:absolute;bottom:2px;left:calc(50% - 8px);width:16px;height:2px;background:var(--m-accent);border-radius:2px}
body>header .top-nav .nav-btn:focus-visible{outline:2px solid var(--m-focus);outline-offset:2px}
@media(min-width:781px){body>header{padding-top:8px!important;padding-bottom:8px!important}}
@media(max-width:779px){body>header .monitor-brand>.brand-logo{width:26px;height:26px}body>header .top-nav .nav-btn{gap:4px!important}}
`
const monitorAuthBrandCSS=`
.auth-brand{align-items:center;gap:10px}
.auth-brand .brand-logo{width:40px;height:40px;flex:none}
.auth-brand .brand-wordmark{display:flex;flex-direction:column;gap:3px}
.auth-brand small{margin:0}
`
