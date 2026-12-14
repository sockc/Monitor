package main

const monitorBrandSVG=`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 96 96"><rect x="2" y="2" width="92" height="92" rx="22" fill="#102538"/><rect x="17" y="22" width="62" height="45" rx="8" fill="none" stroke="#59c9fa" stroke-width="4"/><path d="M24 45h11l7-13 9 25 8-16h13" fill="none" stroke="#4ade80" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/><path d="M48 67v9m-13 0h26" fill="none" stroke="#59c9fa" stroke-width="4" stroke-linecap="round"/></svg>`
const monitorBrandCSS=`
body>header .monitor-brand>.brand-logo{width:32px;height:32px;flex:none;display:block}
body>header .monitor-brand small{letter-spacing:.65px}
@media(max-width:779px){body>header .monitor-brand>.brand-logo{width:26px;height:26px}}
`
const monitorAuthBrandCSS=`
.auth-brand{align-items:center;gap:10px}
.auth-brand .brand-logo{width:40px;height:40px;flex:none}
.auth-brand .brand-wordmark{display:flex;flex-direction:column;gap:3px}
.auth-brand small{margin:0}
`
