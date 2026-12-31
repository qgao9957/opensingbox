package panel

// adminPageV2 是新版面板（复刻 Open-Box 布局）：左侧图标导航 + 概览/代理/连接/设置。
// 旧版单页面仍然保留在 /admin/classic。
const adminPageV2 = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>{{NAME}} · 面板</title>
<style>
:root{--bg:#0b1119;--rail:#0e1722;--card:#141d29;--card2:#18232f;--line:#233040;--txt:#e9eff7;--mut:#8b9db4;--g:#34d18c;--y:#f2b53c;--r:#f2616a;--blue:#4aa8ff;--vio:#a78bfa;--rad:16px}
html[data-theme=light]{--bg:#f3f6fa;--rail:#ffffff;--card:#ffffff;--card2:#f6f9fc;--line:#e2e8f0;--txt:#18222f;--mut:#64748b;--g:#12a86b;--y:#c98a10;--r:#d3454f;--blue:#2f7fe0;--vio:#7c5cd6}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}
html,body{margin:0;background:var(--bg);color:var(--txt);font:13.5px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif}
a{color:var(--blue);text-decoration:none}
#app{display:flex;min-height:100vh}
/* ---------- 侧栏 ---------- */
.rail{width:218px;flex:0 0 218px;background:var(--rail);border-right:1px solid var(--line);display:flex;flex-direction:column;gap:8px;padding:12px 10px;position:sticky;top:0;height:100vh;overflow:hidden}
.rhead{display:flex;align-items:center;gap:9px;padding:2px 2px 6px}
.rlogo{width:34px;height:34px;flex:0 0 34px;border-radius:10px;background:linear-gradient(150deg,#1e8f63,#34d18c);color:#062218;font-weight:800;font-size:12.5px;display:flex;align-items:center;justify-content:center}
.rname{display:flex;flex-direction:column;min-width:0;line-height:1.25}
.rname b{font-size:12.5px;letter-spacing:.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.rname span{font-size:10.5px;color:var(--mut);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.rbtn{margin-left:auto;flex:0 0 26px;width:26px;height:26px;border-radius:8px;border:1px solid var(--line);background:none;color:var(--mut);cursor:pointer;line-height:1;font-size:13px}
.rbtn:hover{color:var(--txt);border-color:#3a4d63}
.rmenu{display:flex;flex-direction:column;gap:3px}
.nav{display:flex;align-items:center;gap:10px;padding:9px 10px;border:0;border-radius:10px;background:none;color:var(--mut);font-family:inherit;font-size:13px;cursor:pointer;text-align:left;white-space:nowrap}
.nav .ico{width:17px;flex:0 0 17px;text-align:center;font-size:15px;line-height:1}
.nav:hover{background:var(--card2);color:var(--txt)}
.nav.on{background:var(--card2);color:var(--txt);box-shadow:inset 0 0 0 1px var(--line)}
.rfoot{margin-top:auto;display:flex;flex-direction:column;gap:7px;min-height:0}
.krow{display:flex;align-items:center;gap:8px;width:100%;padding:5px 8px;border:0;border-radius:9px;background:none;color:var(--mut);font-family:inherit;font-size:11.5px;cursor:pointer;white-space:nowrap}
.krow:hover{background:var(--card2);color:var(--txt)}
.krow .klb{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.krow .kmore{margin-left:auto;font-size:10px;opacity:.7}
.ying{flex:0 0 15px;width:15px;height:15px;border-radius:50%;border:1.5px solid var(--txt);background:linear-gradient(90deg,var(--txt) 0 50%,transparent 50% 100%)}
.dotlive{flex:0 0 7px;width:7px;height:7px;border-radius:50%;background:var(--g);box-shadow:0 0 7px var(--g)}
.dotlive.off{background:var(--r);box-shadow:0 0 7px var(--r)}
.widget{background:var(--card2);border:1px solid var(--line);border-radius:11px;padding:8px 9px;font-size:10.5px;color:var(--mut)}
.widget .wt{display:flex;align-items:center;justify-content:space-between;gap:6px;margin-bottom:4px}
.widget .wt span{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.widget .wt b{color:var(--txt);font-size:12px;font-weight:600}
.wkv{display:flex;justify-content:space-between;gap:6px;line-height:1.75;white-space:nowrap}
.wkv b{color:var(--txt);font-weight:600;overflow:hidden;text-overflow:ellipsis}
.cbar{height:4px;border-radius:99px;background:#243141;overflow:hidden;margin:2px 0 4px}
.cbar i{display:block;height:100%;border-radius:99px;background:var(--g)}
.cbar i.y{background:var(--y)}.cbar i.r{background:var(--r)}.cbar i.b{background:var(--blue)}
.wrun{display:flex;align-items:center;justify-content:space-between;gap:6px;padding:1px 2px 0}
.rbtns{display:flex;gap:5px}
.round{width:26px;height:26px;border-radius:50%;border:1px solid var(--line);background:var(--card2);color:var(--txt);cursor:pointer;font-size:11px;line-height:1;padding:0}
.round:hover{border-color:var(--g);color:var(--g)}
.clink{display:block;text-align:center;font-size:10.5px;color:var(--mut);padding-top:1px}
body.rail-min .rail{width:62px;flex:0 0 62px;padding:12px 8px}
body.rail-min .rname,body.rail-min .nav .lb,body.rail-min .widget,body.rail-min .clink,body.rail-min .krow .klb,body.rail-min .krow .kmore,body.rail-min .wrun span{display:none}
body.rail-min .rhead{flex-direction:column;gap:6px}
body.rail-min .rbtn{margin:0}
body.rail-min .nav{justify-content:center;padding:10px 0}
body.rail-min .krow{justify-content:center;padding:6px 0}
body.rail-min .wrun{justify-content:center}
body.rail-min .rbtns{flex-direction:column}
.scrim{display:none}
/* ---------- 主体 ---------- */
main{flex:1;min-width:0;padding:14px 16px 80px}
.top{display:flex;align-items:center;gap:9px;margin-bottom:12px;flex-wrap:wrap}
.top h1{font-size:16px;margin:0;font-weight:600}
.pill{font-size:11px;color:var(--mut);border:1px solid var(--line);border-radius:999px;padding:2px 9px;white-space:nowrap}
.pill b{color:var(--txt);font-weight:600}
.spacer{flex:1}
.mbtn{display:none;width:32px;height:32px;border-radius:9px;border:1px solid var(--line);background:var(--card);color:var(--txt);font-size:15px;cursor:pointer}
.card{background:var(--card);border:1px solid var(--line);border-radius:var(--rad);padding:13px}
.card h3{margin:0 0 10px;font-size:13.5px;font-weight:600;display:flex;align-items:center;gap:8px;white-space:nowrap;overflow:hidden}
.card h3 .r{margin-left:auto;font-weight:400;font-size:11.5px;color:var(--mut);display:flex;gap:8px;align-items:center;flex:0 0 auto}
.tablewrap{width:100%;overflow-x:auto;-webkit-overflow-scrolling:touch}
.grid{display:grid;gap:12px}
.g2{grid-template-columns:repeat(2,minmax(0,1fr))}
.g3{grid-template-columns:repeat(3,minmax(0,1fr))}
.g4{grid-template-columns:repeat(4,minmax(0,1fr))}
.num{font-size:24px;font-weight:700;letter-spacing:.5px;line-height:1.2}
.num small{font-size:12px;color:var(--mut);font-weight:400;margin-left:3px}
.kv{display:flex;justify-content:space-between;gap:8px;font-size:12px;color:var(--mut);padding:3px 0}
.kv b{color:var(--txt);font-weight:600}
.bar{height:6px;border-radius:99px;background:#22303f;overflow:hidden;margin-top:6px}
.bar i{display:block;height:100%;border-radius:99px;background:var(--g)}
.bar i.y{background:var(--y)}.bar i.r{background:var(--r)}.bar i.b{background:var(--blue)}
.tabs{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:12px}
.tab{border:1px solid var(--line);background:var(--card);color:var(--mut);border-radius:999px;padding:6px 14px;font-size:12.5px;cursor:pointer;font-family:inherit}
.tab.on{background:#1f3b30;border-color:#2f6a53;color:#7ff0bd}
.row{display:flex;align-items:center;gap:10px;padding:10px 12px;border:1px solid var(--line);border-radius:12px;background:var(--card2);margin-bottom:8px;flex-wrap:wrap}
.row .name{font-weight:600}
.chips{display:flex;flex-wrap:wrap;gap:6px}
.chip{display:inline-flex;align-items:center;gap:5px;font-size:12px;padding:4px 9px;border:1px solid var(--line);border-radius:999px;background:var(--card2);color:var(--txt)}
.chip b{font-weight:600;color:var(--mut)}
.only-m{display:none}
@media (max-width:640px){#modal .tablewrap{max-height:24vh!important}.chips{gap:5px}.chip{font-size:11.5px;padding:3px 8px}.mhide{display:none!important}.only-m{display:inline-block}}
.row .sub{font-size:11.5px;color:var(--mut)}
.row .right{margin-left:auto;display:flex;gap:8px;align-items:center;flex-wrap:wrap}
select,input,button,textarea{font-family:inherit;font-size:12.5px}
select,input[type=text],input[type=password],input[type=number],textarea{background:var(--card2);border:1px solid var(--line);color:var(--txt);border-radius:8px;padding:6px 8px;outline:none}
select:focus,input:focus,textarea:focus{border-color:#2f6a53}
button{background:var(--card2);border:1px solid var(--line);color:var(--txt);border-radius:8px;padding:6px 11px;cursor:pointer}
button:hover{border-color:#3a4d63}
button.pri{background:#1f7a58;border-color:#2b9b70;color:#eafff5}
button.ghost{background:none}
button.sm{padding:4px 8px;font-size:11.5px}
.iconbtn{width:26px;height:26px;padding:0;border-radius:8px;font-size:12px;line-height:1}
.iconbtn.g{color:var(--g)}
.dots{display:flex;flex-wrap:wrap;gap:4px;margin-top:8px}
.dot{width:11px;height:11px;border-radius:50%;background:#2b3949;display:inline-block}
.dot.g{background:#2fcb87}.dot.y{background:#e8ab34}.dot.r{background:#e35a63}.dot.w{background:#7dd3fc}
.mini{font-size:11.5px;color:var(--mut)}
.badge{font-size:11px;padding:1px 7px;border-radius:999px;background:var(--card2);color:var(--mut);border:1px solid var(--line);white-space:nowrap}
.badge.g{color:#7ff0bd;border-color:#2f6a53;background:#16291f}
.badge.y{color:#ffd68a;border-color:#6b5525;background:#2a2315}
.badge.r{color:#ffb3b8;border-color:#6b2b30;background:#2a1719}
.term{font-weight:600;font-size:12.5px;line-height:1.3}
.modal h3{display:flex;align-items:center;gap:8px}
.modal h3 .r{margin-left:auto}
.shrow{display:flex;gap:10px;align-items:flex-start;justify-content:space-between;border-top:1px solid var(--line);padding:10px 0}
.shrow:first-of-type{border-top:0}
.subcard{border:1px solid var(--line);border-radius:var(--rad);padding:12px;margin-bottom:10px;background:var(--card2)}
.subcard.off{opacity:.55}
.shead{display:flex;align-items:center;gap:6px;flex-wrap:wrap;font-size:13px}
.shead .r{margin-left:auto}
.sfoot{display:flex;gap:6px;flex-wrap:wrap;margin-top:10px}
.picklist{display:flex;flex-direction:column;gap:6px;margin-top:6px}
.pick{display:flex;align-items:center;gap:8px;font-size:13px}
@media (max-width:640px){.shrow{flex-direction:column}.shrow .right{white-space:normal}}
.pgrid{display:grid;grid-template-columns:repeat(auto-fill,minmax(190px,1fr));gap:10px}
.pcard{background:var(--card);border:1px solid var(--line);border-radius:var(--rad);padding:12px;cursor:pointer;transition:border-color .15s}
.pcard:hover{border-color:#2b6a54}
.pcard.on{border-color:#2f9b70;box-shadow:inset 0 0 0 1px #2f9b70}
.phead{display:flex;align-items:center;gap:6px;font-size:13px}
.phead .r{margin-left:auto}
.pico{width:22px;height:22px;border-radius:7px;background:#1b2734;display:inline-flex;align-items:center;justify-content:center;font-size:12px}
.pout{margin-top:8px;font-size:12.5px;color:var(--mut)}
.lat{font-size:11px;padding:1px 6px;border-radius:6px;background:#16291f;color:#7ff0bd}
.lat.y{background:#2a2315;color:#ffd68a}
.lat.r{background:#2a1719;color:#ffb3b8}
.pchips{display:grid;grid-template-columns:repeat(auto-fill,minmax(140px,1fr));gap:8px;margin-top:10px}
.pchip{border:1px solid var(--line);border-radius:12px;padding:10px;cursor:pointer;display:flex;flex-direction:column;gap:2px;background:var(--card2)}
.pchip.on{border-color:#2f9b70;background:#12241c}
.nsec{margin-top:12px;max-height:440px;overflow:auto}
.nrowlbl{font-size:12px;color:var(--mut);margin:10px 0 6px}
.ncards{display:grid;grid-template-columns:repeat(auto-fill,minmax(160px,1fr));gap:8px}
.ncard{border:1px solid var(--line);border-radius:10px;padding:8px;cursor:pointer;background:var(--card2);display:flex;flex-direction:column;gap:2px}
.ncard b{font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ncard.on{border-color:#2f9b70}
@media (max-width:640px){.pgrid{grid-template-columns:repeat(auto-fill,minmax(150px,1fr))}.pchips{grid-template-columns:repeat(2,1fr)}.ncards{grid-template-columns:1fr 1fr}.nsec{max-height:none}}
.logmsg{word-break:break-all;max-width:520px;color:var(--mut)}
table{width:100%;border-collapse:collapse;font-size:12.5px}
th,td{text-align:left;padding:7px 6px;border-bottom:1px solid var(--line);vertical-align:middle}
th{color:var(--mut);font-weight:500;font-size:11.5px;white-space:nowrap}
td.r,th.r{text-align:right}
.mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px}
pre{background:var(--card2);border:1px solid var(--line);border-radius:10px;padding:10px;overflow:auto;font-size:11.5px;max-height:420px;margin:0}
.toast{position:fixed;left:50%;bottom:26px;transform:translateX(-50%);background:#1d2b3c;border:1px solid #34506b;color:#dbe9f8;padding:9px 16px;border-radius:999px;font-size:12.5px;z-index:200;opacity:0;transition:.2s;pointer-events:none;max-width:88vw;text-align:center}
.toast.on{opacity:1}
.hr{height:1px;background:var(--line);margin:12px 0}
.switch{position:relative;width:38px;height:21px;flex:0 0 38px;border-radius:99px;background:#2a3949;border:0;cursor:pointer;padding:0}
.switch.on{background:#2b9b70}
.switch i{position:absolute;top:2px;left:2px;width:17px;height:17px;border-radius:50%;background:#fff;transition:.15s}
.switch.on i{left:19px}
.sect{font-size:12px;color:var(--mut);margin:14px 0 8px;letter-spacing:.3px}
.flex{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.empty{color:var(--mut);font-size:12.5px;padding:14px 0;text-align:center}
.mini-dot{width:7px;height:7px;border-radius:50%;display:inline-block;margin-right:4px}
html[data-theme=light] .cbar,html[data-theme=light] .bar,html[data-theme=light] .sharebar{background:#e3e9f2}
html[data-theme=light] .switch{background:#cbd5e1}html[data-theme=light] .switch.on{background:#2b9b70}
html[data-theme=light] .dot,html[data-theme=light] .sig i,html[data-theme=light] .srow .sbar i{background:#d7e0ea}
html[data-theme=light] .daybar:hover{background:rgba(47,127,224,.07)}
html[data-theme=light] .avgline b{background:var(--card)}
html[data-theme=light] .toast{background:#16202c;border-color:#2b3a4a;color:#e9eff7}
.modal{position:fixed;inset:0;background:rgba(5,10,16,.68);display:none;align-items:center;justify-content:center;z-index:120;padding:16px}
.modal.on{display:flex}
.mbox{background:var(--card);border:1px solid var(--line);border-radius:16px;width:100%;max-width:640px;max-height:86vh;overflow:auto;padding:16px}
.oitem{display:flex;align-items:center;gap:6px;padding:5px 8px;border:1px solid var(--line);border-radius:9px;background:var(--card2);margin-bottom:6px;font-size:12.5px}
.oitem span{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
/* ---------- 概览 ---------- */
.ov-top{grid-template-columns:minmax(0,1.55fr) minmax(0,1fr)}
.hwmain{display:flex;gap:12px;align-items:stretch}
.hwx{flex:1;min-width:0}
.memcol{display:flex;gap:8px;flex:0 0 44%}
.memcard{flex:1;min-width:0;background:var(--card2);border:1px solid var(--line);border-radius:11px;padding:8px}
.memcard .mt{font-size:10.5px;color:var(--mut);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.memcard .mv{font-size:14px;font-weight:700;margin:1px 0 2px;white-space:nowrap}
.memcard .mv small{font-size:10px;font-weight:400;color:var(--mut);margin-left:2px}
.memscale{display:flex;justify-content:space-between;font-size:9.5px;color:var(--mut);margin-top:2px}
.cores{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:6px;margin-top:8px}
.corechip{background:var(--card2);border:1px solid var(--line);border-radius:9px;padding:5px 6px;font-size:10px;color:var(--mut)}
.corechip b{display:block;color:var(--txt);font-size:11.5px;font-weight:600}
.chart{display:block;width:100%}
.sites{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.site{background:var(--card2);border:1px solid var(--line);border-radius:11px;padding:8px;display:flex;align-items:center;gap:6px;min-width:0}
.site .sl{flex:1;min-width:0}
.site .sn{font-size:11px;color:var(--mut);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.site .sv{font-size:15px;font-weight:700;white-space:nowrap}
.site .sv small{font-size:9.5px;font-weight:400;color:var(--mut)}
.sig{display:flex;flex-direction:column-reverse;gap:2px;flex:0 0 6px}
.sig i{display:block;width:6px;height:3px;border-radius:1px;background:#2a3949}
.statrow{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:8px;margin-top:10px;padding-top:10px;border-top:1px solid var(--line)}
.statrow .si{min-width:0}
.statrow .si span{display:block;font-size:10.5px;color:var(--mut);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.statrow .si b{font-size:14px;font-weight:700;white-space:nowrap}
.miniCard{padding:10px 11px}
.miniCard .mcTop{display:flex;align-items:center;justify-content:space-between;gap:6px;font-size:11px;color:var(--mut);margin-bottom:4px}
.miniCard .mcVal{font-size:13.5px;font-weight:700;color:var(--txt)}
.miniCard .inf{font-size:10px;color:var(--mut);opacity:.8;cursor:help}
.mtabs{display:flex;align-items:center;gap:6px;flex-wrap:wrap}
.mtabs .mb{border:1px solid var(--line);background:var(--card2);color:var(--mut);border-radius:8px;width:24px;height:24px;padding:0;cursor:pointer;font-size:12px}
.mtabs .mlb{font-size:12.5px;font-weight:600;min-width:96px;text-align:center}
.daybars{position:relative;display:flex;align-items:flex-end;gap:2px;height:120px;margin-top:10px}
.daybar{flex:1;min-width:0;height:100%;display:flex;flex-direction:column;justify-content:flex-end;gap:1px;cursor:pointer;border-radius:3px}
.daybar:hover{background:rgba(120,160,200,.09)}
.daybar .bt{font-size:8px;color:var(--mut);text-align:center;white-space:nowrap;overflow:hidden}
.daybar .bi{background:var(--g);border-radius:2px 2px 0 0;min-height:1px}
.daybar .bo{background:var(--blue);border-radius:0 0 2px 2px;min-height:1px}
.daybar.sel .bi,.daybar.sel .bo{box-shadow:0 0 0 1px rgba(255,255,255,.35) inset}
.avgline{position:absolute;left:0;right:0;border-top:1px dashed var(--y);opacity:.75;pointer-events:none}
.avgline b{position:absolute;right:0;top:-14px;font-size:9px;color:var(--y);font-weight:500;background:var(--card);padding:0 3px}
.axis{display:flex;justify-content:space-between;font-size:9.5px;color:var(--mut);margin-top:4px}
.dblock{background:var(--card2);border:1px solid var(--line);border-radius:12px;padding:10px;margin-top:12px}
.dhead{display:flex;align-items:center;gap:8px;flex-wrap:wrap;font-size:12px}
.dhead b{font-size:13px}
.tabs2{display:flex;gap:6px;flex-wrap:wrap;margin:10px 0 8px}
.tab2{border:1px solid var(--line);background:var(--card2);color:var(--mut);border-radius:8px;padding:5px 11px;font-size:12px;cursor:pointer;font-family:inherit}
.tab2.on{background:#20303f;color:#bfe4ff;border-color:#2f5a7a}
.stable{width:100%;border-collapse:collapse;font-size:12px}
.stable th{font-size:10.5px;color:var(--mut)}
.stable td{padding:6px 4px}
.sharebar{height:5px;border-radius:99px;background:#22303f;overflow:hidden;min-width:44px}
.sharebar i{display:block;height:100%;background:var(--g);border-radius:99px}
.srow{display:flex;align-items:center;gap:10px;padding:9px 10px;border:1px solid var(--line);border-radius:12px;background:var(--card2);margin-bottom:7px;flex-wrap:wrap;cursor:pointer}
.srow .sc{width:34px;height:34px;flex:0 0 34px;border-radius:10px;display:flex;align-items:center;justify-content:center;font-weight:700;font-size:13px}
.srow .sc.g{background:#15291f;color:#7ff0bd;border:1px solid #2f6a53}
.srow .sc.y{background:#2a2315;color:#ffd68a;border:1px solid #6b5525}
.srow .sc.r{background:#2a1719;color:#ffb3b8;border:1px solid #6b2b30}
.srow .sname{font-weight:600;font-size:12.5px}
.srow .smeta{font-size:10.5px;color:var(--mut)}
.srow .sg{display:flex;gap:14px;flex-wrap:wrap;font-size:10.5px;color:var(--mut);margin-left:auto;text-align:right}
.srow .sg b{display:block;color:var(--txt);font-size:12px;font-weight:600}
.srow .sbar{display:flex;gap:2px;margin-top:4px;flex-wrap:wrap}
.srow .sbar i{width:4px;height:9px;border-radius:1px;background:#2a3949}
.srow .sbar i.g{background:#2fcb87}.srow .sbar i.y{background:#e8ab34}.srow .sbar i.r{background:#e35a63}
.nodegrid{display:grid;grid-template-columns:repeat(auto-fill,minmax(132px,1fr));gap:6px;margin-top:8px}
.nodecard{background:var(--card);border:1px solid var(--line);border-radius:9px;padding:6px 7px;font-size:10.5px;color:var(--mut);overflow:hidden}
.nodecard b{display:block;color:var(--txt);font-weight:600;font-size:11px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
@media(max-width:1180px){.ov-top{grid-template-columns:1fr}.memcol{flex:0 0 46%}.statrow{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:860px){
 body.rail-min .rail{width:250px;flex:0 0 250px}
 .rail{position:fixed;left:0;top:0;bottom:0;width:250px;flex:0 0 250px;z-index:90;transform:translateX(-101%);transition:transform .22s;box-shadow:0 10px 40px rgba(0,0,0,.45);height:100vh}
 body.nav-open .rail{transform:none}
 body.nav-open .scrim{display:block;position:fixed;inset:0;background:rgba(3,8,14,.55);z-index:80}
 body.rail-min .rname,body.rail-min .nav .lb,body.rail-min .widget,body.rail-min .clink,body.rail-min .krow .klb,body.rail-min .krow .kmore,body.rail-min .wrun span{display:flex}
 body.rail-min .nav{justify-content:flex-start;padding:9px 10px}
 body.rail-min .rhead{flex-direction:row}
 body.rail-min .wrun{justify-content:space-between}
 body.rail-min .rbtns{flex-direction:row}
 .mbtn{display:block}
 main{padding:10px 10px 80px}
 .top{gap:7px}
 .top h1{font-size:15px}
 .g2,.g3,.g4{grid-template-columns:1fr}
 .hwmain{flex-direction:column}
 .memcol{flex:1 1 auto}
 .sites{grid-template-columns:repeat(2,minmax(0,1fr))}
 .cores{grid-template-columns:repeat(2,minmax(0,1fr))}
 .statrow{grid-template-columns:repeat(3,minmax(0,1fr))}
 .num{font-size:20px}
 .card{padding:11px;border-radius:14px}
 .daybar .bt{display:none}
 .dblock{padding:9px}
 .srow .sg{width:100%;justify-content:space-between;text-align:left;margin-left:0}
 .scrollx{overflow-x:auto;-webkit-overflow-scrolling:touch}
 .stable{min-width:0}
 .stable th:nth-child(2),.stable td:nth-child(2),.stable th:nth-child(3),.stable td:nth-child(3){display:none}
 .srow .sg div{min-width:44%}
 .mbox{padding:13px;border-radius:14px}
}
</style></head><body>
<div id="app">
<aside class="rail" id="rail">
  <div class="rhead">
    <div class="rlogo">OB</div>
    <div class="rname"><b id="rTitle">{{NAME}}</b><span id="rVer">v-</span></div>
    <button class="rbtn" data-act="railtoggle" title="收起 / 展开侧栏">≡</button>
  </div>
  <nav class="rmenu">
    <button class="nav on" data-page="overview"><span class="ico">◎</span><span class="lb" data-i18n="ov">概览</span></button>
    <button class="nav" data-page="proxy"><span class="ico">🌐</span><span class="lb" data-i18n="px">代理</span></button>
    <button class="nav" data-page="conn"><span class="ico">⇄</span><span class="lb" data-i18n="cn">连接</span></button>
    <button class="nav" data-page="debug"><span class="ico">🩺</span><span class="lb" data-i18n="dbg">排错</span></button>
    <button class="nav" data-page="setting"><span class="ico">⚙</span><span class="lb" data-i18n="st">设置</span></button>
  </nav>
  <div class="rfoot">
    <button class="krow" data-act="langmenu"><span id="livedot" class="dotlive"></span><span class="klb" id="rCore">内核</span><span class="kmore">语言</span></button>
    <button class="krow" data-act="thememenu"><span class="ying"></span><span class="klb" id="rTheme">跟随系统</span></button>
    <div class="widget"><div class="wt"><span>CPU 总负载</span><b id="wCpu">—</b></div><div class="cbar"><i id="wCpuBar" style="width:0%"></i></div><div class="wkv" id="wCores"><span>CPU</span><b>—</b></div></div>
    <div class="widget"><div class="wt"><span>内存</span><b id="wMemTop">—</b></div><div class="wkv"><span>空余</span><b id="wMemFree">—</b></div><div class="wkv"><span>已用</span><b id="wMemUsed">—</b></div><div class="cbar"><i class="b" id="wMemBar" style="width:0%"></i></div><div class="wkv"><span>opensingbox</span><b id="wMemCore">—</b></div></div>
    <div class="widget"><div class="wkv"><span>连接数</span><b id="wConn">—</b></div><div class="wkv"><span>活跃终端</span><b id="wTerms">—</b></div><div class="wkv"><span>进站速率</span><b id="wRdn">—</b></div><div class="wkv"><span>进站流量</span><b id="wTdn">—</b></div><div class="wkv"><span>出站速率</span><b id="wRup">—</b></div><div class="wkv"><span>出站流量</span><b id="wTup">—</b></div></div>
    <div class="wrun"><span class="mini" id="wUp">运行时长 —</span><span class="rbtns"><button class="round" data-act="start" title="启动内核">▶</button><button class="round" data-act="stop" title="停止内核">■</button><button class="round" data-act="restart" title="重启内核">↻</button></span></div>
    <a class="clink" href="/admin/classic">经典版</a>
  </div>
</aside>
<div class="scrim" data-act="navclose"></div>
<main>
  <div class="top">
    <button class="mbtn" data-act="navopen" aria-label="菜单">☰</button>
    <h1 id="title">概览</h1>
    <span class="pill" id="pillCore">-</span><span class="pill" id="pillMode">-</span>
    <div class="spacer"></div><div class="flex" id="topActions"></div>
  </div>
  <div id="view"><div class="empty">加载中…</div></div>
</main>
</div>
<div class="modal" id="modal"><div class="mbox" id="mbox"></div></div>
<div class="toast" id="toast"></div>
<script>
var S={page:'overview',tab:{proxy:'policy',conn:'conn',set:'sub'},status:{},nodes:[],groups:[],subGroups:[],subs:{},settings:{},overview:{},probes:[],conns:[],timer:null,connGroup:'none',filter:'',logText:'',strat:null,score:null,scoreFilter:'',scoreSort:'score',api:null,audit:null,apiAt:0,apiQ:'',apiType:'',apiGroup:'',apiPage:1,chain:null,share:null,logQ:'',logLevel:'info',pxy:'',pxyQ:'',cexp:'',csub:'none',shares:null,shop:false,subtab:'sub'};
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function toast(m){var t=$('toast');t.textContent=m;t.className='toast on';setTimeout(function(){t.className='toast'},2200)}
function api(path,method,body){var o={credentials:'same-origin'};if(method){o.method=method}if(body!==undefined){o.headers={'Content-Type':'application/json'};o.body=JSON.stringify(body)}
 return fetch(path,o).then(function(r){return r.text().then(function(t){var d=null;try{d=JSON.parse(t)}catch(e){d=null}
  if(!r.ok){var msg=(d&&d.error)||('HTTP '+r.status);throw new Error(msg)}
  return d===null?t:d})})}
function fb(n){n=Math.round(Number(n||0));if(n<1024)return n+' B';var u=['KB','MB','GB','TB'],i=-1;do{n/=1024;i++}while(n>=1024&&i<3);return n.toFixed(n>=100?0:(n>=10?1:2))+' '+u[i]}
function fdur(s){s=Number(s||0);var d=Math.floor(s/86400),h=Math.floor(s%86400/3600),m=Math.floor(s%3600/60);if(d>0)return d+'天'+h+'小时';if(h>0)return h+'小时'+m+'分';return m+'分钟'}
function fago(ts){if(!ts)return '从没测过';if(typeof ts==='string'){var d=new Date(String(ts).replace(' ','T'));if(isNaN(d.getTime()))return ts;ts=d.getTime()}
 var s=Math.floor((Date.now()-ts)/1000);if(s<60)return '刚刚';if(s<3600)return Math.floor(s/60)+'分钟前';if(s<86400)return Math.floor(s/3600)+'小时前';return Math.floor(s/86400)+'天前'}
function eff(n){var r=Number(n.real||0),t=Number(n.tcp||0);if(r>0)return r;if(t>0)return t;return 0}
function dcls(ms){if(!ms)return '';if(ms<=150)return 'g';if(ms<=400)return 'y';return 'r'}
function dotCls(ms,usable){if(ms)return dcls(ms);if(usable===false)return 'r';return ''}

/* ---------------- 导航 ---------------- */
function setPage(p){S.page=p;document.querySelectorAll('.nav').forEach(function(b){b.className='nav'+(b.dataset.page===p?' on':'')});
 document.body.classList.remove('nav-open');window.scrollTo(0,0);render()}
function setTab(k,v){S.tab[k]=v;render()}
document.addEventListener('click',function(e){
 var n=e.target.closest('.nav');if(n){setPage(n.dataset.page);return}
 var t=e.target.closest('[data-tab]');if(t){setTab(t.dataset.tk,t.dataset.tab);return}
 var a=e.target.closest('[data-act]');if(a){act(a.dataset.act,a.dataset, a);return}
});
document.addEventListener('change',function(e){
 var el=e.target;
 if(el.dataset && el.dataset.sel==='global'){selectNode(el.value)}
 if(el.dataset && el.dataset.q==='usage'){UST.q=el.value.trim();paintUsage();return}
 if(el.dataset && el.dataset.q==='score'){UST.sq=el.value.trim();paintScoreBlock();return}
});

/* ---------------- 加载 ---------------- */
function refresh(){
 return Promise.all([api('/api/status'),api('/api/nodes'),api('/api/subs').catch(function(){return {}})]).then(function(r){
  S.status=r[0]||{};S.nodes=(r[1]&&r[1].nodes)||[];S.groups=(r[1]&&r[1].groups)||S.status.groups||[];S.subs=r[2]||{};
  $('pillCore').innerHTML='内核 <b>'+esc(S.status.core||'-')+'</b>'+(S.status.running?' 运行中':' 已停止');
  $('pillMode').innerHTML='模式 <b>'+esc(S.status.mode_label||S.status.mode||'-')+'</b>';
  if($('rVer'))$('rVer').textContent='v'+(S.status.version||'dev');
  if($('rCore'))$('rCore').textContent=coreLabel(S.status.core);
  $('livedot').className='dotlive'+(S.status.running?'':' off');
  render();
 }).catch(function(e){$('view').innerHTML='<div class="empty">加载失败：'+esc(e.message)+'</div>'})
}
function render(){
 var v=$('view');
 if(S.page==='overview'){renderOverview();return}
 if(S.page==='proxy'){renderProxy();return}
 if(S.page==='score'){renderScore();return}
 if(S.page==='conn'){renderConn();return}
 if(S.page==='debug'){renderDebug();return}
 renderSetting();
}
function loadSubGroups(){return api('/api/groups').then(function(d){S.subGroups=(d&&d.groups)||[]})}

/* ---------------- 主题 / 语言 / 侧栏 ---------------- */
var I18N={zh:{ov:'概览',px:'代理',cn:'连接',dbg:'排错',st:'设置',hw:'硬件负载',net:'网络状态',ins:'流量洞察',score:'节点评分'},
 en:{ov:'Overview',px:'Proxy',cn:'Connections',dbg:'Debug',st:'Settings',hw:'Hardware load',net:'Network',ins:'Traffic insight',score:'Node score'}};
function lang(){var u=v2ui();return u.lang==='en'?'en':'zh'}
function t(k){var l=I18N[lang()]||I18N.zh;return l[k]||I18N.zh[k]||k}
function applyLang(){Array.prototype.forEach.call(document.querySelectorAll('[data-i18n]'),function(el){el.textContent=t(el.getAttribute('data-i18n'))})}
function themeNow(){var u=v2ui();return u.theme||localStorage.getItem('ob_theme')||'auto'}
function applyTheme(){
 var m=themeNow(),dark=true;
 if(m==='light')dark=false;
 else if(m==='auto')dark=!(window.matchMedia&&window.matchMedia('(prefers-color-scheme: light)').matches);
 document.documentElement.setAttribute('data-theme',dark?'dark':'light');
 var lb=$('rTheme');if(lb)lb.textContent=(m==='light'?'亮色':(m==='dark'?'深色':'跟随系统'));
}
function saveUI(obj,cb){
 api('/api/v2/settings','PUT',{ui:obj}).then(function(r){S.v2=S.v2||{};S.v2.ui=(r&&r.ui)||S.v2.ui;if(cb)cb()}).catch(function(e){toast(e.message)});
}
function setTheme(v){S.v2=S.v2||{};S.v2.ui=S.v2.ui||{};S.v2.ui.theme=v;localStorage.setItem('ob_theme',v);applyTheme();saveUI({theme:v},function(){toast('主题已切换')})}
function setLang(v){S.v2=S.v2||{};S.v2.ui=S.v2.ui||{};S.v2.ui.lang=v;applyLang();render();saveUI({lang:v},function(){toast('界面语言已切换')})}
function coreLabel(c){return c==='mihomo'?'Mihomo':'Sing-Box'}
function themeRow(v,label){var on=themeNow()===v;
 return '<div class="row" data-act="themeset" data-v="'+v+'" style="cursor:pointer"><div class="name">'+label+'</div><div class="right">'+(on?'<span class="badge g">当前</span>':'<span class="mini">切换</span>')+'</div></div>'}
function langRow(v,label){var on=lang()===v;
 return '<div class="row" data-act="langset" data-v="'+v+'" style="cursor:pointer"><div class="name">'+label+'</div><div class="right">'+(on?'<span class="badge g">当前</span>':'<span class="mini">切换</span>')+'</div></div>'}

/* ---------------- 概览 ---------------- */
var SPK={cpu:[],conn:[],terms:[],rdn:[],rup:[]};
var UST={month:'',day:'',tab:'term',q:'',open:'',sq:''};
function pushSpk(k,v){var a=SPK[k];if(!a)return;a.push(Math.max(0,Number(v)||0));if(a.length>60)a.shift()}
function svgArea(vals,o){
 o=o||{};var W=o.w||320,H=o.h||80,pad=3,col=o.color||'var(--g)';
 if(!vals||vals.length<2)return '<div class="empty" style="padding:18px 0;font-size:11px">等采样…</div>';
 var max=o.max||0;
 if(!max){max=1;vals.forEach(function(v){if(v>max)max=v})}
 var n=vals.length,pts=[];
 for(var i=0;i<n;i++){var x=pad+(W-2*pad)*(n<2?0:i/(n-1));var y=H-pad-(H-2*pad)*Math.min(1,vals[i]/max);pts.push([x,y])}
 var line='';
 pts.forEach(function(pt,i){line+=(i?'L':'M')+pt[0].toFixed(1)+' '+pt[1].toFixed(1)+' '});
 var area=line+'L'+(W-pad).toFixed(1)+' '+(H-pad)+' L'+pad+' '+(H-pad)+' Z';
 var gid='gr'+((o.id||'')||Math.random().toString(36).slice(2,7));
 var grid='';
 (o.grid||[]).forEach(function(f){var y=(H-pad-(H-2*pad)*f).toFixed(1);grid+='<line x1="'+pad+'" y1="'+y+'" x2="'+(W-pad)+'" y2="'+y+'" stroke="var(--line)" stroke-dasharray="2 4"/>'});
 return '<svg class="chart" viewBox="0 0 '+W+' '+H+'" preserveAspectRatio="none" style="height:'+(o.cssH||H)+'px">'
  +'<defs><linearGradient id="'+gid+'" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="'+col+'" stop-opacity=".35"/><stop offset="1" stop-color="'+col+'" stop-opacity="0"/></linearGradient></defs>'
  +grid+'<path d="'+area+'" fill="url(#'+gid+')"/><path d="'+line+'" fill="none" stroke="'+col+'" stroke-width="1.6" stroke-linejoin="round"/></svg>';
}
function svgFill(ratio,o){
 o=o||{};var W=100,H=46,r=Math.max(0,Math.min(1,Number(ratio)||0)),y=H-H*r,col=o.color||'var(--g)',gid='fl'+(o.id||'x');
 return '<svg class="chart" viewBox="0 0 '+W+' '+H+'" preserveAspectRatio="none" style="height:'+H+'px">'
  +'<defs><linearGradient id="'+gid+'" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="'+col+'" stop-opacity=".42"/><stop offset="1" stop-color="'+col+'" stop-opacity=".05"/></linearGradient></defs>'
  +'<rect x="0" y="'+y.toFixed(1)+'" width="'+W+'" height="'+(H-y).toFixed(1)+'" fill="url(#'+gid+')"/>'
  +'<line x1="0" y1="'+y.toFixed(1)+'" x2="'+W+'" y2="'+y.toFixed(1)+'" stroke="'+col+'" stroke-width="1.4"/></svg>';
}
function memCard(id,title,val,total,color){
 var r=total?(val/total):0;
 return '<div class="memcard"><div class="mt">'+esc(title)+'</div><div class="mv">'+fb(val)+'</div>'
  +svgFill(r,{id:id,color:color})
  +'<div class="memscale"><span>'+fb(total)+'</span><span>0</span></div></div>';
}
function renderOverview(){
 $('title').textContent=t('ov');
 $('topActions').innerHTML='<button class="ghost" data-act="tcp">节点测速</button><button class="ghost" data-act="restart">重启内核</button>';
 var u=v2ui();
 var v=$('view');
 v.innerHTML='<div class="grid ov-top">'
  +'<div class="card"><h3>'+t('hw')+'<span class="r"><span class="mini" id="ovUp">运行时长 —</span></span></h3>'
   +'<div class="hwmain"><div class="hwx">'
    +'<div class="flex" style="justify-content:space-between;align-items:flex-start"><div><div class="mini">CPU 总负载</div><div class="num" id="ovCpu">—<small>%</small></div></div>'
    +'<div class="mini" style="text-align:right">90 / 60 / 30%<br><span id="ovCores" style="opacity:.8">—</span></div></div>'
    +'<div id="cpuChart" style="margin-top:6px">'+svgArea([],{h:84,id:'cpu',cssH:84,grid:[.3,.6,.9]})+'</div>'
    +'<div class="cores" id="coreList"></div>'
   +'</div><div class="memcol" id="memCol"></div></div>'
  +'</div>'
  +'<div class="card"><h3>'+t('net')+'<span class="r"><span class="mini">自动测速</span><button class="switch'+(u.auto_probe?' on':'')+'" data-act="uisw" data-k="auto_probe" data-v="'+(u.auto_probe?'0':'1')+'" title="打开概览自动测速"><i></i></button><button class="iconbtn" data-act="sprobe" title="立刻测速">⚡</button></span></h3>'
   +'<div class="sites" id="siteBox"></div><div class="statrow" id="statRow"></div></div>'
  +'</div>'
  +'<div class="grid g4" style="margin-top:12px">'
   +'<div class="card miniCard"><div class="mcTop"><span>连接数</span><span class="inf" title="当前内核里的活动连接总数">ⓘ</span></div><div class="mcVal" id="mvConn">—</div><div id="mcConn"></div></div>'
   +'<div class="card miniCard"><div class="mcTop"><span>活跃终端</span><span class="inf" title="按源 IP 去重后的终端数量">ⓘ</span></div><div class="mcVal" id="mvTerms">—</div><div id="mcTerms"></div></div>'
   +'<div class="card miniCard"><div class="mcTop"><span>进站速率</span><span class="inf" title="进站（下载）实时速率">ⓘ</span></div><div class="mcVal" id="mvRdn">—</div><div id="mcRdn"></div></div>'
   +'<div class="card miniCard"><div class="mcTop"><span>出站速率</span><span class="inf" title="出站（上传）实时速率">ⓘ</span></div><div class="mcVal" id="mvRup">—</div><div id="mcRup"></div></div>'
  +'</div>'
  +'<div class="card" style="margin-top:12px" id="usageCard"></div>'
  +'<div class="card" style="margin-top:12px" id="scoreCard"></div>';
 paintLive();paintUsage();loadScoreBlock();
 if(!S.ov)api('/api/overview').then(function(d){S.ov=d;S.overview=d;paintLive();if(S.page==='overview')paintUsage()}).catch(function(){});
}
function paintSide(ov){
 ov=ov||{};var cpu=ov.cpu||{},mem=ov.mem||{},tr=ov.traffic||{},cn=ov.conn||{};
 var pct=Math.round(cpu.pct||0);
 if($('wCpu'))$('wCpu').textContent=pct+'%';
 var bar=$('wCpuBar');if(bar){bar.style.width=Math.min(100,pct)+'%';bar.className=pct>90?'r':(pct>60?'y':'')}
 var per=cpu.per||[],ch='';
 for(var i=0;i<Math.min(4,per.length);i++)ch+='<span>CPU'+i+': '+Math.round(per[i])+'%</span>';
 if($('wCores'))$('wCores').innerHTML=ch||('<span>'+(cpu.cores||1)+' 核</span>');
 if($('wMemTop'))$('wMemTop').textContent=fb(mem.total);
 if($('wMemFree'))$('wMemFree').textContent=fb(mem.free);
 if($('wMemUsed'))$('wMemUsed').textContent=fb(mem.used);
 var mb=$('wMemBar');if(mb)mb.style.width=(mem.total?Math.min(100,mem.used/mem.total*100):0)+'%';
 if($('wMemCore'))$('wMemCore').textContent=fb(mem.core);
 if($('wConn'))$('wConn').textContent=cn.now||0;
 if($('wTerms'))$('wTerms').textContent=cn.terms||0;
 if($('wRdn'))$('wRdn').textContent=fb(tr.rate_dn)+'/s';
 if($('wTdn'))$('wTdn').textContent=fb(tr.dn);
 if($('wRup'))$('wRup').textContent=fb(tr.rate_up)+'/s';
 if($('wTup'))$('wTup').textContent=fb(tr.up);
 if($('wUp'))$('wUp').textContent='运行时长 '+fdur(ov.uptime||0);
}
function paintSites(){
 var box=$('siteBox');if(!box)return;
 var items=(S.probes&&S.probes.length)?S.probes:[{name:'百度',ms:-1},{name:'Google',ms:-1},{name:'OpenAI',ms:-1},{name:'Telegram',ms:-1}];
 var h='';
 items.forEach(function(p){
  var ms=(p.ms==null?-1:p.ms);
  var col=ms<0?'var(--mut)':(ms<=150?'var(--g)':(ms<=400?'var(--y)':'var(--r)'));
  var lvl=ms<0?0:(ms<=100?4:(ms<=200?3:(ms<=400?2:1)));
  var sig='';
  for(var i=0;i<4;i++)sig+='<i style="height:'+(3+i*2)+'px;background:'+(i<lvl?col:'#2a3949')+'"></i>';
  h+='<div class="site"><div class="sig">'+sig+'</div><div class="sl"><div class="sn">'+esc(p.name)+'</div>'
   +'<div class="sv" style="color:'+col+'">'+(ms<0?'—':ms)+'<small>ms</small></div></div></div>';
 });
 box.innerHTML=h;
}
function paintLive(){
 var ov=S.ov||{};
 pushSpk('cpu',(ov.cpu||{}).pct);pushSpk('conn',(ov.conn||{}).now);pushSpk('terms',(ov.conn||{}).terms);
 pushSpk('rdn',(ov.traffic||{}).rate_dn);pushSpk('rup',(ov.traffic||{}).rate_up);
 paintSide(ov);
 if(S.page!=='overview'||!$('cpuChart'))return;
 var cpu=ov.cpu||{},mem=ov.mem||{},tr=ov.traffic||{},cn=ov.conn||{};
 var pct=Math.round(cpu.pct||0),col=pct>90?'var(--r)':(pct>60?'var(--y)':'var(--g)');
 $('ovCpu').innerHTML=pct+'<small>%</small>';$('ovCpu').style.color=col;
 $('ovCores').textContent=(cpu.cores||1)+' 核';
 $('cpuChart').innerHTML=svgArea(SPK.cpu,{h:84,id:'cpu',cssH:84,color:col,max:100,grid:[.3,.6,.9]});
 var per=cpu.per||[],ch='';
 for(var i=0;i<Math.min(4,per.length);i++){
  var q=Math.round(per[i]);
  ch+='<div class="corechip"><b>'+q+'%</b>CPU'+i+'<div class="cbar" style="margin-top:3px"><i class="'+(q>90?'r':(q>60?'y':''))+'" style="width:'+q+'%"></i></div></div>';
 }
 $('coreList').innerHTML=ch||'<div class="mini">读不到每核数据</div>';
 $('memCol').innerHTML=memCard('mFree','空余内存',mem.free,mem.total,'var(--g)')+memCard('mUsed','已用内存',mem.used,mem.total,'var(--blue)')+memCard('mCore','opensingbox',mem.core,mem.total,'var(--vio)');
 $('ovUp').textContent='运行时长 '+fdur(ov.uptime||0);
 paintSites();
 var it=[['连接数',cn.now||0],['活跃终端',cn.terms||0],['进站速率',fb(tr.rate_dn)+'/s'],['进站流量',fb(tr.dn)],['出站速率',fb(tr.rate_up)+'/s'],['出站流量',fb(tr.up)]];
 var sh='';it.forEach(function(x){sh+='<div class="si"><span>'+x[0]+'</span><b>'+x[1]+'</b></div>'});
 if($('statRow'))$('statRow').innerHTML=sh;
 var c=SPK.conn,tm=SPK.terms,dn=SPK.rdn,up=SPK.rup;
 if($('mcConn')){$('mcConn').innerHTML=svgArea(c,{h:42,id:'mc1',color:'var(--g)',max:Math.max(4,c.length?c[c.length-1]:0)});$('mvConn').textContent=c.length?c[c.length-1]:'—'}
 if($('mcTerms')){$('mcTerms').innerHTML=svgArea(tm,{h:42,id:'mc2',color:'var(--vio)',max:Math.max(3,tm.length?tm[tm.length-1]:0)});$('mvTerms').textContent=tm.length?tm[tm.length-1]:'—'}
 if($('mcRdn')){$('mcRdn').innerHTML=svgArea(dn,{h:42,id:'mc3',color:'var(--blue)'});$('mvRdn').textContent=(dn.length?fb(dn[dn.length-1]):'—')+'/s'}
 if($('mcRup')){$('mcRup').innerHTML=svgArea(up,{h:42,id:'mc4',color:'var(--y)'});$('mvRup').textContent=(up.length?fb(up[up.length-1]):'—')+'/s'}
}
function monthOf(d){d=d||new Date();return d.getFullYear()+'-'+('0'+(d.getMonth()+1)).slice(-2)}
function todayKey(){var d=new Date();return monthOf(d)+'-'+('0'+d.getDate()).slice(-2)}
function monthDays(mk){var p=mk.split('-'),y=Number(p[0]),m=Number(p[1]),last=new Date(y,m,0).getDate(),out=[];
 for(var i=1;i<=last;i++)out.push(mk+'-'+('0'+i).slice(-2));
 return out}
function monthLabel(mk){var p=mk.split('-');return p[0]+'年'+Number(p[1])+'月'}
function paintUsage(){
 var card=$('usageCard');if(!card)return;
 var ov=S.ov||{},dm=ov.daymap||{},u=v2ui();
 if(!UST.month)UST.month=monthOf();
 if(!UST.day)UST.day=todayKey();
 var days=monthDays(UST.month),rows=[],max=1,tot=0,totCn=0,cnt=0;
 days.forEach(function(d){
  var v=dm[d]||{},a=v.up||0,b=v.dn||0,tt=a+b;
  tot+=tt;totCn+=(v.cn||0);if(tt>0)cnt++;if(tt>max)max=tt;
  rows.push({d:d,up:a,dn:b,t:tt});
 });
 var avg=cnt?tot/cnt:0,bars='';
 rows.forEach(function(r,idx){
  var hh=r.t?r.t/max*100:0;
  var inH=r.t?hh*(r.dn/r.t):0,outH=r.t?hh*(r.up/r.t):0;
  var lab=(idx%5===0||r.d===UST.day)&&r.t?fb(r.t).replace(/ /g,''):'';
  bars+='<div class="daybar'+(r.d===UST.day?' sel':'')+'" data-act="uday" data-k="'+r.d+'" title="'+r.d+' 共 '+fb(r.t)+'（进 '+fb(r.dn)+' / 出 '+fb(r.up)+'）">'
   +'<div class="bt">'+lab+'</div>'
   +'<div class="bo" style="height:'+outH.toFixed(1)+'%"></div><div class="bi" style="height:'+inH.toFixed(1)+'%"></div></div>';
 });
 var avgTop=max?Math.max(0,120-120*(avg/max)):0;
 var head='<h3>'+t('ins')+'<span class="r"><span class="mini">统计直连流量</span><button class="switch'+(u.count_direct?' on':'')+'" data-act="uisw" data-k="count_direct" data-v="'+(u.count_direct?'0':'1')+'"><i></i></button></span></h3>';
 var mnav='<div class="flex" style="justify-content:space-between"><div class="mtabs">'
  +'<button class="mb" data-act="umon" data-d="-1" title="上个月">‹</button>'
  +'<span class="mlb">'+monthLabel(UST.month)+'</span>'
  +'<button class="mb" data-act="umon" data-d="1" title="下个月">›</button>'
  +'<button class="mb" data-act="umon" data-d="0" title="回到本月">•</button></div>'
  +'<div class="mini">'+monthLabel(UST.month)+'共 '+fb(tot)+'，'+totCn+' 个连接</div></div>';
 card.innerHTML=head+mnav
  +'<div class="daybars">'+(avg>0?'<div class="avgline" style="top:'+avgTop.toFixed(0)+'px"><b>日均 '+fb(avg)+'</b></div>':'')+bars+'</div>'
  +'<div class="axis"><span>'+days[0].slice(5)+'</span><span>进站 / 出站</span><span>'+days[days.length-1].slice(5)+'</span></div>'
  +usageDetail(ov,rows);
}
function usageDetail(ov,rows){
 var row=null;rows.forEach(function(r){if(r.d===UST.day)row=r});
 if(!row)row={d:UST.day,up:0,dn:0,t:0};
 var isToday=row.d===todayKey();
 var hours=ov.hours||[],hs=[],peakV=-1,peak=0;
 hours.forEach(function(h){var v=(h.dn||0)+(h.up||0);hs.push(v);if(v>peakV){peakV=v;peak=h.h||0}});
 var h='<div class="dblock"><div class="dhead"><b>'+esc(Number(row.d.slice(5,7)))+'月'+esc(Number(row.d.slice(8,10)))+'日</b>'
  +'<span class="mini">共 '+fb(row.t)+'</span><span class="badge">进 '+fb(row.dn)+'</span><span class="badge">出 '+fb(row.up)+'</span>'
  +(isToday?'':'<button class="sm" data-act="ufull">恢复看整天</button>')
  +'<span class="spacer"></span><span class="mini">峰值时段 '+(peakV>0?('0'+peak).slice(-2)+':00':'—')+'</span></div>'
  +'<div style="margin-top:6px">'+(isToday?svgArea(hs,{h:74,id:'hour',cssH:74,color:'var(--blue)',max:Math.max(peakV,1)}):'<div class="mini" style="padding:12px 0">历史日期只留日汇总，按小时曲线只有当天的。</div>')+'</div>'
  +'<div class="axis"><span>00:00</span><span>12:00</span><span>23:00</span></div>';
 if(!isToday)return h+'<div class="mini" style="margin-top:8px">终端 / 出站节点 / 访问目标明细只有当天的。</div></div>';
 var agg=ov.agg||{};
 var map=UST.tab==='term'?(agg.terms||{}):(UST.tab==='node'?(agg.nodes||{}):(agg.hosts||{}));
 var arr=[];
 Object.keys(map).forEach(function(k){var v=map[k]||{};arr.push({k:k,up:v.up||0,dn:v.dn||0,cn:v.cn||0,t:(v.up||0)+(v.dn||0)})});
 arr.sort(function(a,b){return b.t-a.t});
 if(UST.q)arr=arr.filter(function(x){return String(x.k).toLowerCase().indexOf(UST.q.toLowerCase())>=0});
 var sum=0;arr.forEach(function(x){sum+=x.t});
 h+='<div class="tabs2">'
  +'<button class="tab2'+(UST.tab==='term'?' on':'')+'" data-act="utab" data-k="term">终端设备</button>'
  +'<button class="tab2'+(UST.tab==='node'?' on':'')+'" data-act="utab" data-k="node">出站节点</button>'
  +'<button class="tab2'+(UST.tab==='host'?' on':'')+'" data-act="utab" data-k="host">访问目标</button>'
  +'<input type="text" data-q="usage" value="'+esc(UST.q)+'" placeholder="搜索…" style="margin-left:auto;width:150px">'
  +'<span class="mini">'+arr.length+' 项</span></div>';
 h+='<div class="scrollx"><table class="stable"><thead><tr><th>名称</th><th class="r">进站</th><th class="r">出站</th><th class="r">总流量</th><th class="r">连接</th><th style="width:26%">占比</th></tr></thead><tbody>';
 if(!arr.length)h+='<tr><td colspan="6" class="mini">还没有聚合数据，面板每分钟记一次</td></tr>';
 arr.slice(0,40).forEach(function(x){
  var p=sum?x.t/sum*100:0;
  h+='<tr><td style="word-break:break-all">'+esc(x.k||'未知')+'</td><td class="r">'+fb(x.dn)+'</td><td class="r">'+fb(x.up)+'</td><td class="r">'+fb(x.t)+'</td><td class="r">'+x.cn+'</td>'
   +'<td><div class="flex" style="gap:6px;flex-wrap:nowrap"><div class="sharebar" style="flex:1"><i style="width:'+Math.max(1,p).toFixed(0)+'%"></i></div><span class="mini" style="flex:0 0 32px;text-align:right">'+p.toFixed(0)+'%</span></div></td></tr>';
 });
 return h+'</tbody></table></div></div>';
}
function loadScoreBlock(){
 if(S.score&&Date.now()-(S.scoreAt||0)<60000){paintScoreBlock();return}
 api('/api/v2/score').then(function(d){S.score=d;S.scoreAt=Date.now();paintScoreBlock()}).catch(function(){});
}
function paintScoreBlock(){
 var card=$('scoreCard');if(!card)return;
 var d=S.score||{},sm=d.summary||{},subs=d.subs||[],nodes=d.nodes||[];
 var show=subs;
 if(UST.sq)show=subs.filter(function(s){return String(s.name).toLowerCase().indexOf(UST.sq.toLowerCase())>=0});
 var pending=(sm.nodes||0)-(sm.alive||0)-(sm.failed||0);if(pending<0)pending=0;
 var h='<h3>'+t('score')+'<span class="r"><span class="mini">'+(sm.subs||0)+' 个订阅 · '+(sm.nodes||0)+' 个节点 · '+(sm.failed||0)+' 个失败 · '+pending+' 个待测</span>'
  +'<input type="text" data-q="score" value="'+esc(UST.sq)+'" placeholder="搜索订阅" style="width:120px"></span></h3>';
 if(!subs.length){card.innerHTML=h+'<div class="empty">还没有订阅，先到「设置 → 订阅管理」添加</div>';return}
 show.forEach(function(s){
  var cls=scoreCls(s.score),bySub=nodes.filter(function(n){return n.sub===s.name}),bars='';
  bySub.slice(0,140).forEach(function(n){bars+='<i class="'+dotCls(n.delay,n.alive)+'"></i>'});
  h+='<div class="srow" data-act="sexp" data-k="'+esc(s.name)+'">'
   +'<div class="sc '+cls+'">'+s.score+'</div>'
   +'<div style="min-width:0;flex:1"><div class="sname">'+esc(s.name)+' <span class="badge">订阅</span></div>'
   +'<div class="smeta">'+s.alive+' / '+s.nodes+' 节点可用 · '+s.failed+' 个失败</div><div class="sbar">'+bars+'</div></div>'
   +'<div class="sg">'
   +'<div><b>'+s.score+' 分</b>'+esc(s.grade||'')+'</div>'
   +'<div><b>'+(s.tries||0)+' 次</b>健康检测</div>'
   +'<div><b>'+(s.avail||0)+'%</b>可用率</div>'
   +'<div><b>'+(s.delay?s.delay+' ms':'—')+'</b>平均延迟 ± '+(s.jitter||0)+'</div>'
   +'<div><b>'+(s.bw?s.bw+' Mbps':'— Mbps')+'</b>上传'+(s.bw?'':'未检测')+'</div>'
   +'<div><b>'+fago(s.at)+'</b>采集时长</div></div></div>';
  if(UST.open===s.name){
   var g='';
   bySub.slice(0,80).forEach(function(n){
    g+='<div class="nodecard"><b>'+esc(n.tag)+'</b>'+(n.delay?n.delay+' ms':'未测')+' · '+esc(n.type||'')+(n.alive?'':' <span style="color:var(--r)">失败</span>')+'</div>';
   });
   h+='<div class="nodegrid">'+(g||'<div class="mini">没有节点</div>')+'</div>';
  }
 });
 card.innerHTML=h;
}

/* ---------------- 排错 ---------------- */
function renderDebug(){
 $('title').textContent=t('dbg');
 $('topActions').innerHTML='<button class="ghost" data-act="logrefresh">刷新日志</button><button class="ghost" data-act="diag">导出诊断包</button>';
 var st=S.status||{},v=$('view');
 var cores=(st.cores||[]).filter(function(c){return c.installed});
 v.innerHTML='<div class="grid g2">'
  +'<div class="card"><h3>运行状态<span class="r"><span class="badge '+(st.running?'g':'r')+'">'+(st.running?'运行中':'已停止')+'</span></span></h3>'
  +'<div class="kv"><span>内核</span><b>'+esc(st.core||'-')+'</b></div>'
  +'<div class="kv"><span>内核版本</span><b>'+esc(st.core_version||'-')+'</b></div>'
  +'<div class="kv"><span>面板版本</span><b>v'+esc(st.version||'dev')+'</b></div>'
  +'<div class="kv"><span>节点</span><b>'+(st.nodes||0)+' 个</b></div>'
  +'<div class="kv"><span>已装内核</span><b>'+esc(cores.map(function(c){return c.name}).join(' / ')||'—')+'</b></div>'
  +'<div class="kv"><span>运行根目录</span><b class="mono">'+esc(st.root||'-')+'</b></div></div>'
  +'<div class="card"><h3>诊断包<span class="r"><button class="sm" data-act="diag">导出</button></span></h3>'
  +'<div class="mini">包含：版本、固件与架构、内核状态、脱敏配置、最近日志。导出的是一个 json 文件，可以直接贴给维护者。</div>'
  +'<div class="flex" style="margin-top:10px"><button class="pri" data-act="diag">导出诊断包</button><button data-act="restart">重启内核</button></div></div>'
  +'</div>'
  +'<div class="card" style="margin-top:12px"><h3>内核日志<span class="r"><span class="mini">最近 200 行</span></span></h3><div class="scrollx"><pre id="dbgLog">读取中…</pre></div></div>';
 api('/api/logs?lines=200').then(function(d){var el=$('dbgLog');if(el)el.textContent=(d&&d.log)||'（没有日志）'}).catch(function(e){var el=$('dbgLog');if(el)el.textContent=e.message});
}

/* ---------------- 代理 ---------------- */
function routeOptions(cur){
 var opts=[['follow','跟随当前策略'],['direct','直连'],['auto','自动优选'],['balance','负载均衡']];
 var h='';
 var isSpecial=function(v){return ['follow','direct','auto','balance'].indexOf(v)>=0};
 if(cur&&!isSpecial(cur)){h+='<option value="'+esc(cur)+'" selected>'+esc(cur)+'</option>'}
 opts.forEach(function(o){h+='<option value="'+o[0]+'"'+(cur===o[0]?' selected':'')+'>'+o[1]+'</option>'});
 var bySrc={};(S.nodes||[]).forEach(function(n){var s=n.source||'未分组';(bySrc[s]=bySrc[s]||[]).push(n)});
 Object.keys(bySrc).forEach(function(s){
  h+='<optgroup label="'+esc(s)+'">';
  bySrc[s].sort(function(a,b){return (eff(a)||1e9)-(eff(b)||1e9)}).slice(0,200).forEach(function(n){
   h+='<option value="'+esc(n.tag)+'"'+(cur===n.tag?' selected':'')+'>'+esc(n.tag)+(eff(n)?' · '+eff(n)+'ms':'')+'</option>'});
  h+='</optgroup>';
 });
 return h;
}
function outLabel(v){
 var m={follow:'跟随当前策略',direct:'直连',auto:'自动优选',balance:'负载均衡'};
 return m[v]||v||'—';
}
function groupIcon(n){
 var k={'Speed':'⚡','AI':'🤖','YouTube':'▶','TikTok':'🎵','Netflix':'🎬','GitHub':'🐙','Google':'🔍','Microsoft':'🪟','Apple':'🍎','Games':'🎮','国外':'🌍','国内':'🇨🇳','其他':'✦'};
 return k[n]||'◆';
}
function loadStrat(cb){api('/api/traffic/prefs').then(function(d){S.strat=d||{};if(cb)cb()}).catch(function(){S.strat=S.strat||{};if(cb)cb()})}
function stratCfg(){var st=(S.strat&&S.strat.strategy)||{};return {sort:st.sort||'default',group_by_sub:!!st.group_by_sub,card_width:st.card_width||155}}
function stratOrder(){if(S.strat&&S.strat.order&&S.strat.order.length)return S.strat.order.slice();return (S.groups||[]).map(function(g){return g.name})}
function stratRule(){if(S.strat&&S.strat.rule&&S.strat.rule.length)return S.strat.rule.slice();return (S.groups||[]).map(function(g){return g.name})}
function dotsBySub(){
 var bySrc={};
 (S.nodes||[]).forEach(function(n){var k=n.source||'未分组';(bySrc[k]=bySrc[k]||[]).push(n)});
 var keys=Object.keys(bySrc);
 if(!keys.length)return '<div class="mini" style="margin-top:8px">没有节点</div>';
 var h='';
 keys.forEach(function(k){
  h+='<div class="mini" style="margin-top:8px">'+esc(k)+' <span style="opacity:.55">'+bySrc[k].length+'</span></div>'+dotsFor(bySrc[k],18);
 });
 return h;
}
function openModal(h){$('mbox').innerHTML=h;$('modal').className='modal on'}
function closeModal(){var m=$('modal');if(m)m.className='modal'}
function orderList(list,kind){
 var h='';
 list.forEach(function(n,i){
  h+='<div class="oitem"><button class="sm" data-act="omove" data-k="'+kind+'" data-i="'+i+'" data-d="-1">↑</button>'
   +'<button class="sm" data-act="omove" data-k="'+kind+'" data-i="'+i+'" data-d="1">↓</button>'
   +'<span>'+groupIcon(n)+' '+esc(n)+'</span></div>';
 });
 if(!list.length)h='<div class="mini">没有类别</div>';
 return h;
}
function paintOrderLists(){
 var o=$('stOrder'),r=$('stRule');
 if(o)o.innerHTML=orderList(stratOrder(),'o');
 if(r)r.innerHTML=orderList(stratRule(),'r');
}
function openStrat(){
 loadStrat(function(){
  var cfg=stratCfg();
  var h='<h3>策略设置<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:96px">排序方式</span><select id="stSort">'+opt('',[['default','默认顺序'],['name','按名称'],['rules','按规则条数'],['route','按当前出口']],cfg.sort)+'</select></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:96px">按订阅分组</span><button class="switch'+(cfg.group_by_sub?' on':'')+'" id="stGroup" data-bool="1"><i></i></button><span class="mini">卡片里的节点圆点按订阅分开显示</span></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:96px">卡片最小宽度</span><input type="number" id="stW" value="'+esc(cfg.card_width)+'" style="width:92px"><span class="mini">px（100~400）</span>'
   +'<button class="sm" data-act="stwidth" data-v="130">窄</button><button class="sm" data-act="stwidth" data-v="155">标准</button><button class="sm" data-act="stwidth" data-v="240">宽</button></div>'
   +'<div class="hr"></div>'
   +'<div class="grid g2"><div><div class="sect">显示排序</div><div id="stOrder">'+orderList(stratOrder(),'o')+'</div></div>'
   +'<div><div class="sect">命中规则排序<span class="mini" style="margin-left:6px">越靠上越先匹配</span></div><div id="stRule">'+orderList(stratRule(),'r')+'</div></div></div>'
   +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="savestrat">保存</button><button data-act="closemodal">取消</button><span class="mini">改命中顺序会重新下发内核配置</span></div>';
  openModal(h);
 });
}
function globalOptions(cur){
 var h='';
 var isSpecial=function(v){return ['follow','direct','auto','balance'].indexOf(v)>=0};
 if(cur&&!isSpecial(cur)){h+='<option value="'+esc(cur)+'" selected>'+esc(cur)+'</option>'}
 h+='<option value="auto"'+(cur==='auto'?' selected':'')+'>自动优选</option>';
 h+='<option value="balance"'+(cur==='balance'?' selected':'')+'>负载均衡</option>';
 var bySrc={};(S.nodes||[]).forEach(function(n){var s=n.source||'未分组';(bySrc[s]=bySrc[s]||[]).push(n)});
 Object.keys(bySrc).forEach(function(s){
  h+='<optgroup label="'+esc(s)+'">';
  bySrc[s].sort(function(a,b){return (eff(a)||1e9)-(eff(b)||1e9)}).slice(0,200).forEach(function(n){
   h+='<option value="'+esc(n.tag)+'"'+(cur===n.tag?' selected':'')+'>'+esc(n.tag)+(eff(n)?' · '+eff(n)+'ms':'')+'</option>'});
  h+='</optgroup>';
 });
 return h;
}
function dotsFor(list,max){
 max=max||260;var h='<div class="dots">';
 list.slice(0,max).forEach(function(n){var ms=eff(n);h+='<i class="dot '+dotCls(ms,n.usable)+'" title="'+esc(n.tag)+' '+(ms?ms+'ms':'未测')+'"></i>'});
 if(!list.length)h+='<span class="mini">没有节点</span>';
 h+='</div>';return h;
}
function renderProxy(){
 $('title').textContent='代理';
 $('topActions').innerHTML='<button data-act="tcp">测速</button><button data-act="real">真连接测速</button><button data-act="restart">重启内核</button>';
 var tab=S.tab.proxy;
 var subN=((S.subs&&S.subs.sources)||[]).length||((S.subGroups||[]).length);
 var html='<div class="tabs"><button class="tab'+(tab==='policy'?' on':'')+'" data-tk="proxy" data-tab="policy">策略 ('+((S.groups||[]).length)+')</button>'
  +'<button class="tab'+(tab==='node'?' on':'')+'" data-tk="proxy" data-tab="node">节点 (2)</button>'
  +'<button class="tab'+(tab==='sub'?' on':'')+'" data-tk="proxy" data-tab="sub">订阅 ('+subN+')</button></div>';
 if(tab==='policy'){
  if(!S.strat){loadStrat(function(){if(S.page==='proxy'&&S.tab.proxy==='policy')renderProxy()})}
  var groups=(S.groups||[]).slice(),q=(S.pxyQ||'').trim().toLowerCase();
  if(q)groups=groups.filter(function(g){return (String(g.name)+' '+outNameCN(g.route||'follow')).toLowerCase().indexOf(q)>=0});
  html+='<div class="flex" style="margin-bottom:10px"><input type="text" placeholder="搜索策略 / 出口" value="'+esc(S.pxyQ||'')+'" oninput="S.pxyQ=this.value;renderProxy()" style="flex:1;min-width:140px">'
   +'<button class="sm" data-act="strat">策略设置</button></div>';
  html+='<div class="pgrid">';
  groups.forEach(function(g){
   var cur=g.route||'follow',lat=nodeLat(cur);
   html+='<div class="pcard'+(S.pxy===g.name?' on':'')+'" data-act="pxy" data-g="'+esc(g.name)+'">'
    +'<div class="phead"><span class="pico">'+groupIcon(g.name)+'</span><b>'+esc(g.name)+'</b>'
    +(g.kind==='final'?'<span class="badge">兜底</span>':((g.kind==='global'||g.kind==='cn')?'<span class="badge">域名穿透</span>':''))
    +'<span class="r">'+(lat?('<span class="lat '+(lat<300?'g':(lat<800?'y':'r'))+'">'+lat+'</span>'):'')+'</span></div>'
    +'<div class="pout">'+esc(outNameCN(cur))+'</div>'
    +'<div class="mini">'+(g.domains||0)+' 域名 · '+(g.cidrs||0)+' 网段</div></div>';
  });
  if(!groups.length)html+='<div class="card"><div class="empty">没有匹配的策略</div></div>';
  html+='</div>';
  if(S.pxy){
   var one=(S.groups||[]).filter(function(x){return x.name===S.pxy})[0];
   if(one)html+=proxyDetail(one);
  }
 } else if(tab==='node'){
  var all=(S.nodes||[]).slice(),use=all.filter(function(n){return eff(n)});
  html+='<div class="card"><h3>所有-自动<span class="r">自动优选 ('+use.length+'/'+all.length+')</span></h3>'+dotsFor(sorted(),400)+'</div>';
  html+='<div class="card" style="margin-top:10px"><h3>所有-手动<span class="r">手动选择 ('+use.length+'/'+all.length+')'+(S.status.selected&&S.status.selected!=='auto'?(' · '+esc(S.status.selected)):'')+'</span></h3>'+dotsFor(sorted(),400)+'</div>';
  var pi=(S.v2&&S.v2.ui&&S.v2.ui.probe_int)||300,th=(S.v2&&S.v2.ui&&S.v2.ui.delay_th)||[0,500,1000];
  html+='<div class="mini" style="margin:8px 0 12px">检测间隔 '+pi+' 秒 · 延时容差 '+th[1]+' 毫秒</div>';
  html+='<div class="card"><h3>节点明细<span class="r">按延迟排序</span></h3><table><thead><tr><th>节点</th><th>类型</th><th class="r">延迟</th><th class="r">测速时间</th></tr></thead><tbody>';
  sorted().slice(0,300).forEach(function(n){
   html+='<tr><td>'+esc(n.tag)+(n.pool?' <span class="badge g">池</span>':'')+(n.usable===false?' <span class="badge r">当前内核不支持</span>':'')+'</td><td class="mini">'+esc(n.type||'')+'</td><td class="r">'+(eff(n)?eff(n)+'ms':'—')+'</td><td class="r mini">'+fago(n.lat_at)+'</td></tr>';
  });
  html+='</tbody></table></div>';
 } else {
  loadSubGroups();
  (S.subGroups||[]).forEach(function(g){
   var list=(S.nodes||[]).filter(function(n){return (n.source||'未分组')===g.name});
   var src=((S.subs&&S.subs.sources)||[]).filter(function(x){return x.name===g.name})[0]||{};
   html+='<div class="card" style="margin-bottom:10px"><h3>'+esc(g.name)+'<span class="r"><span class="badge">'+g.ok+'/'+g.total+' 可用</span><span class="badge '+(g.score>=65?'g':(g.score>=40?'y':'r'))+'">'+g.score+' 分</span></span></h3>'
    +'<div class="mini">平均延迟 '+(g.avg_ms?g.avg_ms+'ms':'—')+' · 更新于 '+esc(src.updated||'—')+' · '+(src.disabled?'已停用':'已启用')+'</div>'+dotsFor(list,400)+'</div>';
  });
  if(!((S.subGroups||[]).length))html+='<div class="card"><div class="empty">还没有订阅，去「设置 → 订阅管理」加一条</div></div>';
 }
 $('view').innerHTML=html;
}
/* 某一类当前出口的中文名 */
function outNameCN(v){
 var m={follow:'跟随当前策略',direct:'直连',auto:'所有-自动 · 自动优选',balance:'所有-平衡 · 负载均衡',reject:'拒绝'};
 return m[v]||v||'—';
}
function nodeLat(tag){
 var hit=(S.nodes||[]).filter(function(n){return n.tag===tag})[0];
 return hit?eff(hit):0;
}
/* 策略卡展开：四个出口 + 按延迟分组的节点网格 */
function proxyDetail(g){
 var cur=g.route||'follow';
 var pinned=['follow','direct','auto','balance','reject'].indexOf(cur)<0?cur:'';
 var opts=[['direct','直连','不经过代理直接出网'],['auto','所有-自动','自动优选最快的节点'],['manual','所有-手动','钉在指定节点上'],['reject','拒绝','这一类直接拒绝连接']];
 var h='<div class="card pdetail" style="margin-top:12px"><h3>'+esc(g.name)+'<span class="r"><button class="sm" data-act="pxy" data-g="'+esc(g.name)+'">收起</button></span></h3><div class="pchips">';
 opts.forEach(function(o){
  var on=o[0]==='manual'?!!pinned:cur===o[0];
  h+='<div class="pchip'+(on?' on':'')+'" data-act="pxyset" data-g="'+esc(g.name)+'" data-o="'+o[0]+'"><b>'+o[1]+'</b><span class="mini">'+o[2]+'</span>'+(on?'<span class="badge g">当前</span>':'')+'</div>';
 });
 h+='</div><div class="mini" style="margin:8px 0 4px">'+(pinned?('已钉在节点：'+esc(pinned)+'（点其它节点可直接换）'):'点下面的节点可以把这一类固定到某个节点')+'</div>';
 var list=(S.nodes||[]).slice().sort(function(a,b){return (eff(a)||1e9)-(eff(b)||1e9)});
 if(S.hideDead)list=list.filter(function(n){return eff(n)});
 var bucket={},un=[];
 list.slice(0,240).forEach(function(n){var v=eff(n);if(!v){un.push(n);return}var k=Math.floor(v/100)*100;(bucket[k]=bucket[k]||[]).push(n)});
 var keys=Object.keys(bucket).map(Number).sort(function(a,b){return a-b});
 h+='<div class="nsec">';
 keys.forEach(function(k){
  h+='<div class="nrowlbl">'+k+'–'+(k+99)+'ms <span class="mini">'+bucket[k].length+' 个</span></div><div class="ncards">';
  bucket[k].slice(0,60).forEach(function(n){
   h+='<div class="ncard'+(n.tag===pinned?' on':'')+'" data-act="pxyset" data-g="'+esc(g.name)+'" data-o="'+esc(n.tag)+'"><b>'+esc(n.tag)+'</b><span class="mini">'+esc(n.type||'')+' · '+eff(n)+'ms</span></div>';
  });
  h+='</div>';
 });
 if(un.length){h+='<div class="nrowlbl">未测速 <span class="mini">'+un.length+' 个</span></div><div class="ncards">';
  un.slice(0,40).forEach(function(n){h+='<div class="ncard'+(n.tag===pinned?' on':'')+'" data-act="pxyset" data-g="'+esc(g.name)+'" data-o="'+esc(n.tag)+'"><b>'+esc(n.tag)+'</b><span class="mini">'+esc(n.type||'')+'</span></div>'});
  h+='</div>'}
 if(!keys.length&&!un.length)h+='<div class="empty">还没有节点</div>';
 h+='</div></div>';
 return h;
}
function sorted(){return (S.nodes||[]).slice().sort(function(a,b){return (eff(a)||1e9)-(eff(b)||1e9)})}
function setGroupRoute(el){api('/api/traffic','POST',{group:el.dataset.group,out:el.value}).then(function(){toast('已切换 '+el.dataset.group);refresh()}).catch(function(e){toast('失败：'+e.message)})}
function selectNode(tag){api('/api/nodes/select','POST',{tag:tag}).then(function(d){toast('已切到 '+tag+(d&&d.warn?'（'+d.warn+'）':''));refresh()}).catch(function(e){toast('失败：'+e.message)})}

/* ---------------- 节点评分 ---------------- */
function loadScore(){return api('/api/v2/score').then(function(d){S.score=d})}
function gradeBadge(g){
 var m={A:['g','A'],B:['y','B'],C:['','C'],D:['r','D'],unsupported:['r','不支持']},v=m[g]||['','—'];
 return '<span class="badge '+v[0]+'">'+v[1]+'</span>'
}
function scoreCls(s,th){th=th||[56,70];return s>=th[1]?'g':(s>=th[0]?'y':'r')}
function scoreBar(v,cls){var p=Math.max(0,Math.min(100,Number(v||0)));return '<div class="bar"><i class="'+cls+'" style="width:'+p+'%"></i></div>'}
function renderScore(){
 $('title').textContent='节点评分';
 $('topActions').innerHTML='<button class="pri" data-act="scorehealth">健康检测</button><button class="sm" data-act="scorehealthall">检测全部</button><button data-act="scorebw">带宽测速</button><button class="sm" data-act="scorereset">清空历史</button>';
 if(!S.score){
  $('view').innerHTML='<div class="empty">正在加载评分数据…</div>';
  loadScore().then(function(){if(S.page==='score')renderScore()}).catch(function(e){$('view').innerHTML='<div class="empty">'+esc(e.message)+'</div>'});
  return;
 }
 var d=S.score,sm=d.summary||{},w=d.weights||{},pr=d.probe||{},th=d.th||{},bwth=th.bw||[5,20,100];
 var subs=(d.subs||[]).slice(),nodes=(d.nodes||[]).slice();
 var html='<div class="grid" style="grid-template-columns:repeat(auto-fill,minmax(150px,1fr));margin-bottom:12px">'
  +'<div class="card"><div class="mini">订阅</div><div class="num">'+(sm.subs||0)+'</div></div>'
  +'<div class="card"><div class="mini">节点</div><div class="num">'+(sm.nodes||0)+'</div></div>'
  +'<div class="card"><div class="mini">可用 / 失败</div><div class="num">'+(sm.alive||0)+'<small>/ '+(sm.failed||0)+'</small></div></div>'
  +'<div class="card"><div class="mini">健康检测样本</div><div class="num">'+(sm.samples||0)+'</div></div></div>';
 html+='<div class="card" style="margin-bottom:12px"><h3>评分口径<span class="r"><button class="sm" data-act="scoreset">评分设置</button></span></h3>'
  +'<div class="mini">综合质量分 = 延迟分 × '+(w.delay||0)+' + 带宽分 × '+(w.bw||0)+' + 抖动分 × '+(w.jitter||0)+'（未测过的维度不参与，按剩余权重折算），最后乘可用率；带宽分按 '+bwth.join(' / ')+' Mbps 分档</div>'
  +'<div class="mini" style="margin-top:4px">自动健康检测 '+(pr.health_min?('每 '+pr.health_min+' 分钟'):'关闭')+'（上次 '+esc(pr.health_at||'—')+'）· 带宽测速 每 '+esc(pr.cycle_h||0)+' 小时（上次 '+esc(pr.bw_at||'—')+'）</div>'
  +'<div class="mini" style="margin-top:2px">带宽测速地址 '+esc(pr.url||'')+'（'+(Math.round((pr.size||0)/1048576))+' MB，按整包下载耗时估算）</div></div>';
 html+='<div class="sect">订阅质量（按综合分排序）</div>';
 subs.forEach(function(s){
  var cls=scoreCls(s.score,th.score);
  html+='<div class="card" style="margin-bottom:10px;cursor:pointer'+(S.scoreFilter===s.name?';border-color:#2b9b70':'')+'" data-act="scorefilter" data-sub="'+esc(s.name)+'">'
   +'<h3>'+esc(s.name)+'<span class="r"><span class="badge '+cls+'">'+s.score+' 分</span>'+gradeBadge(s.grade)+'</span></h3>'
   +scoreBar(s.score,cls)
   +'<div class="mini" style="margin-top:6px">节点 '+(s.nodes||0)+' · 可用 '+(s.alive||0)+' · 失败 '+(s.failed||0)+' · 可用率 '+(s.tries?((s.avail||0)+'%'):'未检测')+' · 检测 '+(s.tries||0)+' 次</div>'
   +'<div class="mini">延迟 '+(s.delay?(s.delay+'ms'):'—')+' · 抖动 '+(s.jitter?(s.jitter+'ms'):'—')+' · 带宽 '+(s.bw?(s.bw+' Mbps'):'—')+' · 最近检测 '+esc(s.at||'—')+'</div></div>';
 });
 if(!subs.length)html+='<div class="card" style="margin-bottom:10px"><div class="empty">还没有订阅，先去「设置 → 订阅管理」加一条</div></div>';
 var list=nodes.filter(function(n){return !S.scoreFilter||n.sub===S.scoreFilter});
 html+='<div class="card"><h3>节点明细<span class="r">'+(S.scoreFilter?('订阅：'+esc(S.scoreFilter)+' <button class="sm" data-act="scorefilter" data-sub="">看全部</button>'):'按质量分排序')+' · 显示 '+Math.min(list.length,300)+'/'+list.length+'</span></h3><table><thead><tr><th>节点</th><th>订阅</th><th class="r">检测</th><th class="r">可用率</th><th class="r">延迟</th><th class="r">抖动</th><th class="r">带宽</th><th class="r">评分</th></tr></thead><tbody>';
 list.slice(0,300).forEach(function(n){
  html+='<tr><td>'+esc(n.tag)+(n.pool?' <span class="badge">池</span>':'')+(n.grade==='unsupported'?' <span class="badge r">内核不支持</span>':'')+'</td>'
   +'<td class="mini">'+esc(n.sub)+'</td><td class="r">'+(n.tries||0)+'</td><td class="r">'+(n.tries?(n.avail+'%'):'—')+'</td>'
   +'<td class="r">'+(n.delay?(n.delay+'ms'):'—')+'</td><td class="r">'+((n.tries>=2&&n.delay)?(n.jitter+'ms'):'—')+'</td>'
   +'<td class="r">'+(n.bw?(n.bw+' Mbps'):'—')+'</td><td class="r"><span class="badge '+scoreCls(n.score,th.score)+'">'+n.score+'</span></td></tr>';
 });
 if(!list.length)html+='<tr><td colspan="8" class="mini">没有节点</td></tr>';
 html+='</tbody></table></div>';
 $('view').innerHTML=html;
}

/* ---------------- 连接 ---------------- */
function renderConn(){
 $('title').textContent='连接';
 var tab=S.tab.conn;
 $('topActions').innerHTML='<button data-act="termopen">终端名称</button><button data-act="connrefresh">刷新</button>';
 var html='<div class="tabs"><button class="tab'+(tab==='conn'?' on':'')+'" data-tk="conn" data-tab="conn">连接</button>'
  +'<button class="tab'+(tab==='route'?' on':'')+'" data-tk="conn" data-tab="route">路由</button>'
  +'<button class="tab'+(tab==='log'?' on':'')+'" data-tk="conn" data-tab="log">日志</button></div>';
 if(tab==='conn'){
  html+='<div class="flex" style="margin-bottom:8px"><input type="text" placeholder="过滤域名 / IP" value="'+esc(S.filter)+'" oninput="S.filter=this.value;paintConns()" style="flex:1;min-width:160px">'
   +'<select onchange="S.connGroup=this.value;paintConns()"><option value="none"'+(S.connGroup==='none'?' selected':'')+'>不分组</option><option value="src"'+(S.connGroup==='src'?' selected':'')+'>按终端</option><option value="dst"'+(S.connGroup==='dst'?' selected':'')+'>按目标</option></select></div><div id="connbox"></div>';
  $('view').innerHTML=html;paintConns();
  api('/api/conns').then(function(d){S.conns=(d&&d.conns)||[];paintConns()}).catch(function(e){$('connbox').innerHTML='<div class="empty">'+esc(e.message)+'</div>'});
  if(S.timer)clearInterval(S.timer);
  S.timer=setInterval(function(){if(S.page==='conn'&&S.tab.conn==='conn'){api('/api/conns').then(function(d){S.conns=(d&&d.conns)||[];paintConns()}).catch(function(){})}},4000);
  return;
 }
 if(S.timer){clearInterval(S.timer);S.timer=null}
 if(tab==='route'){
  html+='<div class="card"><h3>路由规则<span class="r">来自当前内核生成的配置</span></h3><div id="routebox"><div class="empty">读取中…</div></div></div>';
  $('view').innerHTML=html;
  api('/api/config').then(function(txt){paintRules(txt)}).catch(function(e){$('routebox').innerHTML='<div class="empty">'+esc(e.message)+'</div>'});
  return;
 }
 html+='<div class="card"><h3>内核日志<span class="r">只留最近 3 分钟 · 仅内存</span></h3>'
  +'<div class="flex" style="margin-bottom:8px"><select onchange="S.logLevel=this.value;paintLogs()">'
  +opt('',[['all','全部等级'],['info','info'],['warning','warning'],['error','error'],['debug','debug']],S.logLevel||'info')
  +'</select><input type="text" placeholder="关键字 / 域名 / IP" value="'+esc(S.logQ||'')+'" oninput="S.logQ=this.value;paintLogs()" style="flex:1;min-width:140px">'
  +'<button class="sm" data-act="logrefresh">刷新</button></div><div id="logbox"><div class="empty">读取中…</div></div></div>';
 $('view').innerHTML=html;paintLogs();
 if(S.timer)clearInterval(S.timer);
 S.timer=setInterval(function(){if(S.page==='conn'&&S.tab.conn==='log')paintLogs()},5000);
 return;
}
function paintConns(){
 var box=$('connbox');if(!box)return;
 var list=(S.conns||[]).slice();
 var f=(S.filter||'').toLowerCase();
 if(f)list=list.filter(function(c){return (c.host||'').toLowerCase().indexOf(f)>=0||(c.ip||'').indexOf(f)>=0||(c.source||'').indexOf(f)>=0||(c.chain||'').toLowerCase().indexOf(f)>=0});
 if(S.connGroup==='none'){
  var h='<div class="card"><table><thead><tr><th>源 / 目标</th><th>策略</th><th class="r">下行 / 上行</th><th></th></tr></thead><tbody>';
  list.slice(0,300).forEach(function(c){
   var src=c.sname?('<div class="term">'+esc(c.sname)+'</div><div class="mono mini">'+esc(c.source||'-')+'</div>'):('<div class="mono">'+esc(c.source||'-')+'</div>');
   h+='<tr><td>'+src+'<div class="mini">'+esc((c.host||c.ip||'')+':'+(c.port||''))+' · '+esc(c.network||'')+'</div></td>'
    +'<td><span class="badge">'+esc(c.chain||'-')+'</span><div class="mini">'+esc((c.rule||'')+(c.payload?' ('+c.payload+')':''))+'</div></td>'
    +'<td class="r">'+fb(c.down)+' / '+fb(c.up)+'</td><td class="r" style="white-space:nowrap"><button class="sm" data-act="chg" data-g="'+esc(c.chain||'')+'" data-t="'+esc(c.host||c.ip||'')+'">改分流</button> <button class="sm" data-act="closeconn" data-id="'+esc(c.id)+'">✕</button></td></tr>'});
  if(!list.length)h+='<tr><td colspan="4" class="empty">没有连接</td></tr>';
  h+='</tbody></table></div>';
  box.innerHTML=h;return;
 }
 var g={};
 list.forEach(function(c){
  var k=S.connGroup==='src'?(c.source||'未知'):(c.host||c.ip||'未知');
  if(!g[k])g[k]={k:k,n:0,dn:0,up:0,items:[],name:(S.connGroup==='src'?(c.sname||''):'')};g[k].n++;g[k].dn+=c.down||0;g[k].up+=c.up||0;g[k].items.push(c)});
 var arr=Object.keys(g).map(function(k){return g[k]}).sort(function(a,b){return b.dn-a.dn});
 var h2='<div class="card"><table><thead><tr><th>'+(S.connGroup==='src'?'终端':'目标')+'</th><th class="r">连接</th><th class="r">下行 / 上行</th><th></th></tr></thead><tbody>';
 arr.slice(0,200).forEach(function(x){
  var cell=x.name?('<div class="term">'+esc(x.name)+'</div><div class="mono mini">'+esc(x.k)+'</div>'):('<div class="mono">'+esc(x.k)+'</div>');
  var open=(S.connGroup==='src'&&S.cexp===x.k);
  h2+='<tr data-act="cexp" data-k="'+esc(x.k)+'" style="cursor:pointer"><td>'+cell+'</td><td class="r">'+x.n+'</td><td class="r">'+fb(x.dn)+' / '+fb(x.up)+'</td>'
   +'<td class="r mini">'+(S.connGroup==='src'?(open?'▾':'▸'):'')+'</td></tr>';
  if(open){
   var sub=connSub(x.items);
   h2+='<tr><td colspan="4" style="background:var(--card2)"><div class="tabs2">'
    +[['none','不分组'],['route','按分流'],['dst','按目标']].map(function(t){return '<button class="tab2'+(S.csub===t[0]?' on':'')+'" data-act="csub" data-s="'+t[0]+'">'+t[1]+'</button>'}).join('')
    +'</div>'+sub+'</td></tr>';
  }});
 if(!arr.length)h2+='<tr><td colspan="3" class="empty">没有连接</td></tr>';
 h2+='</tbody></table></div>';
 box.innerHTML=h2;
}
/* 展开某个终端后的内层列表：不分组 / 按分流 / 按目标 */
function connSub(items){
 var mode=S.csub||'none';
 if(mode==='none'){
  var h='<table><thead><tr><th>目标</th><th>分流结果</th><th class="r">进 / 出</th><th></th></tr></thead><tbody>';
  (items||[]).slice(0,120).forEach(function(c){
   h+='<tr><td class="mono mini">'+esc((c.host||c.ip||'')+':'+(c.port||''))+'</td><td><span class="badge">'+esc(c.chain||'-')+'</span><div class="mini">'+esc(c.rule||'')+'</div></td>'
    +'<td class="r mini">'+fb(c.up)+' / '+fb(c.down)+'</td><td class="r"><button class="sm" data-act="closeconn" data-id="'+esc(c.id)+'">✕</button></td></tr>';
  });
  return h+'</tbody></table>';
 }
 var g={};
 (items||[]).forEach(function(c){
  var k=mode==='route'?(c.chain||'直连'):(c.host||c.ip||'未知');
  if(!g[k])g[k]={k:k,n:0,up:0,dn:0};g[k].n++;g[k].up+=c.up||0;g[k].dn+=c.down||0;
 });
 var arr=Object.keys(g).map(function(k){return g[k]}).sort(function(a,b){return b.dn-a.dn});
 var t='<table><thead><tr><th>'+(mode==='route'?'分流结果':'目标')+'</th><th class="r">连接</th><th class="r">进 / 出</th></tr></thead><tbody>';
 arr.forEach(function(x){t+='<tr><td class="mini">'+esc(x.k)+'</td><td class="r">'+x.n+'</td><td class="r mini">'+fb(x.up)+' / '+fb(x.dn)+'</td></tr>'});
 return t+'</tbody></table>';
}
/* 改分流：就地弹窗，直接改这一类流量的出口 */
function chgModal(gname,target){
 var groups=(S.groups||[]).slice();
 var h='<h3>改分流<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="mini">目标 '+(target?'<b>'+esc(target)+'</b>':'—')+(gname?(' · 当前走 <b>'+esc(gname)+'</b>'):'')+'。选一类分流就能改它整体的出口，立刻对新连接生效，已建立的连接不动。</div>'
  +'<div class="pchips" style="margin-top:10px">';
 groups.forEach(function(g){
  h+='<div class="pchip'+(g.name===gname?' on':'')+'" data-act="chgset" data-g="'+esc(g.name)+'"><b>'+groupIcon(g.name)+' '+esc(g.name)+'</b><span class="mini">'+esc(outNameCN(g.route||'follow'))+'</span></div>';
 });
 h+='</div>';
 openModal(h);
}
function chgSetModal(name){
 var g=(S.groups||[]).filter(function(x){return x.name===name})[0]||{name:name,route:'follow'};
 var cur=g.route||'follow';
 var pinned=['follow','direct','auto','balance','reject'].indexOf(cur)<0?cur:'';
 var h='<h3>'+esc(name)+' 的出口<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3><div class="pchips">';
 [['direct','直连'],['auto','所有-自动'],['reject','拒绝']].forEach(function(o){
  h+='<div class="pchip'+(cur===o[0]?' on':'')+'" data-act="chgout" data-g="'+esc(name)+'" data-o="'+o[0]+'"><b>'+o[1]+'</b>'+(cur===o[0]?'<span class="badge g">当前</span>':'')+'</div>';
 });
 h+='</div><div class="sect" style="margin-top:10px">或者指定一个节点</div><div class="ncards">';
 (S.nodes||[]).slice(0,60).forEach(function(n){
  h+='<div class="ncard'+(n.tag===pinned?' on':'')+'" data-act="chgout" data-g="'+esc(name)+'" data-o="'+esc(n.tag)+'"><b>'+esc(n.tag)+'</b><span class="mini">'+(eff(n)?eff(n)+'ms':'未测速')+'</span></div>';
 });
 h+='</div><div class="flex" style="margin-top:12px"><button data-act="chg" data-g="'+esc(name)+'" data-t="">返回分流列表</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function paintRules(txt){
 var box=$('routebox');if(!box)return;
 var rows=[], cfg=null, raw='';
 if(txt&&typeof txt==='object'){cfg=txt}
 else if(typeof txt==='string'){raw=txt;try{cfg=JSON.parse(txt)}catch(e){cfg=null}}
 if(cfg&&cfg.route){
  var rules=(cfg.route.rules)||[];
  rules.forEach(function(r,i){var parts=[];Object.keys(r).forEach(function(k){if(k==='outbound'||k==='action')return;var v=r[k];if(Array.isArray(v))parts.push(k+'='+v.slice(0,3).join(','));else parts.push(k+'='+v)});
   rows.push([i+1,parts.join(' '),r.outbound?('→ '+r.outbound):(r.action?('→ '+r.action):'')])});
 } else if(cfg&&cfg.rules){
  /* mihomo 的 yaml 里规则在顶层 rules */
  (cfg.rules||[]).forEach(function(x,i){
   var line='';
   if(typeof x==='string')line=x;
   else if(x&&x.type){line=x.type+(x.payload?','+[].concat(x.payload).join(','):'')+','+(x.proxy||x.outbound||'')}
   if(!line)return;
   var p=line.split(',');rows.push([i+1,p.slice(0,-1).join(','),'→ '+p[p.length-1]]);
  });
 } else if(raw){
  raw.split('\n').forEach(function(line){var m=line.match(/^\s*-\s+(.*)$/);if(m&&(m[1].indexOf('DOMAIN')>=0||m[1].indexOf('IP-CIDR')>=0||m[1].indexOf('GEOIP')>=0||m[1].indexOf('RULE-SET')>=0||m[1].indexOf('DOMAIN-SUFFIX')>=0)){var p=m[1].split(',');rows.push([rows.length+1,p.slice(0,-1).join(','),'→ '+p[p.length-1]])}});
 }
 if(!rows.length){box.innerHTML='<div class="empty">配置里没有可展示的规则</div>';return}
 var h='<table><thead><tr><th style="width:44px">#</th><th>条件</th><th class="r">出站</th></tr></thead><tbody>';
 rows.slice(0,250).forEach(function(r){h+='<tr><td class="mini">'+r[0]+'</td><td class="mono">'+esc(r[1])+'</td><td class="r mini">'+esc(r[2])+'</td></tr>'});
 h+='</tbody></table>';
 box.innerHTML=h;
}

/* ---------------- 连接 → 日志（内存 3 分钟） ---------------- */
function paintLogs(){
 var box=$('logbox');if(!box)return;
 var q='?lines=300&level='+encodeURIComponent(S.logLevel||'info')+'&q='+encodeURIComponent(S.logQ||'');
 api('/api/v2/logs'+q).then(function(d){
  S.logs=d;
  var items=(d&&d.items)||[];
  if(!items.length){box.innerHTML='<div class="empty">'+(d&&d.total===0?'最近 3 分钟没有日志（内核没运行，或还没流量）':'没有匹配的日志')+'</div>';return}
  var h='<table><thead><tr><th>时间</th><th>等级</th><th>终端</th><th>目标</th><th>消息</th></tr></thead><tbody>';
  items.forEach(function(l){
   var tm=new Date((l.t||0)*1000),hh=('0'+tm.getHours()).slice(-2)+':'+('0'+tm.getMinutes()).slice(-2)+':'+('0'+tm.getSeconds()).slice(-2);
   h+='<tr><td class="mono mini">'+hh+'</td><td><span class="badge'+(l.level==='error'?' r':(l.level==='warning'?' y':''))+'">'+esc(l.level||'info')+'</span></td>'
    +'<td>'+(l.name?('<div class="term">'+esc(l.name)+'</div><div class="mono mini">'+esc(l.term||'')+'</div>'):'<span class="mono mini">'+esc(l.term||'-')+'</span>')+'</td>'
    +'<td class="mono mini">'+esc(l.target||'-')+(l.chain?(' <span class="badge">'+esc(l.chain)+'</span>'):'')+'</td>'
    +'<td class="mini"><div class="logmsg">'+esc(l.msg||'')+'</div></td></tr>';
  });
  h+='</tbody></table>';
  box.innerHTML=h;
 }).catch(function(e){box.innerHTML='<div class="empty">'+esc(e.message)+'</div>'});
}

/* ---------------- 终端名称映射 ---------------- */
var TERM=[];
function termLoad(){
 var u=(S.v2&&S.v2.ui)||{};
 TERM=((u.term_names)||[]).map(function(t){return {type:t.type||'ip',value:t.value||'',name:t.name||''}});
}
function termRowsHTML(){
 if(!TERM.length)return '<div class="empty">还没有映射，点下面加一行</div>';
 return TERM.map(function(t,i){
  return '<div class="trow flex" data-i="'+i+'" style="gap:6px;margin-bottom:6px">'
   +'<select data-tk="type" style="width:118px">'+opt(t.type,[['ip','按 IP'],['mac','按 MAC'],['cidr','按网段'],['eui64','按 IPv6'],['regex','按正则']],t.type)+'</select>'
   +'<input data-tk="value" type="text" value="'+esc(t.value)+'" placeholder="192.168.8.42" style="flex:1;min-width:110px">'
   +'<input data-tk="name" type="text" value="'+esc(t.name)+'" placeholder="客厅电视" style="width:120px">'
   +'<button class="sm" data-act="termdel" data-i="'+i+'">✕</button></div>';
 }).join('');
}
function termPaint(){var b=$('termrows');if(b)b.innerHTML=termRowsHTML()}
function termCollect(){
 var rows=document.querySelectorAll('#termrows .trow'),out=[];
 Array.prototype.forEach.call(rows,function(r){
  var g=function(k){var e=r.querySelector('[data-tk="'+k+'"]');return e?e.value:''};
  out.push({type:g('type'),value:g('value').trim(),name:g('name').trim()});
 });
 return out.filter(function(t){return t.value&&t.name});
}
function openTermModal(){
 termLoad();
 var h='<h3>终端名称<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="mini">把连接里的 IP / MAC 换成好认的名字。匹配顺序：MAC ＞ 精确 IP ＞ IPv6 ＞ 网段（前缀长的优先）＞ 正则。没配的照原样显示 IP，不会被吞成「未知」。</div>'
  +'<div id="termrows" style="margin-top:10px">'+termRowsHTML()+'</div>'
  +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="termadd">+ 添加一行</button></div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="termsave">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}

/* ---------------- 设置 ---------------- */
/* ---------------- 设置 → 订阅管理（含订阅分享） ---------------- */
function sameData(a,b){try{return JSON.stringify(a==null?null:a)===JSON.stringify(b==null?null:b)}catch(e){return false}}
/* 各页签的加载器只在数据真的变了才重绘整页：
   否则「渲染 -> 拉数据 -> 再渲染」会自己转圈，页面一直重建，按钮点下去瞬间就被替换掉 */
function rrSet(tab){return S.page==='setting'&&S.tab.set===tab}
function loadSubShares(){
 api('/api/v2/subshare').then(function(d){var diff=!sameData(S.shares,d);S.shares=d;if(diff&&rrSet('sub'))renderSetting()}).catch(function(){});
}
function shModal(id){
 var list=((S.shares&&S.shares.subs)||[]);
 var sh=id?(((S.shares&&S.shares.shares)||[]).filter(function(x){return x.id===id})[0]||{}):{};
 var picked=sh.sources||[];
 var h='<h3>'+(id?'编辑分享':'新增订阅分享')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">标题</div><input id="shname" type="text" value="'+esc(sh.name||'')+'" placeholder="例如 给朋友用" style="width:100%">'
  +'<div class="sect">包含哪些订阅（都不勾 = 全部）</div><div class="picklist">';
 if(!list.length)h+='<div class="empty">还没有订阅可分享</div>';
 list.forEach(function(x){
  h+='<label class="pick"><input type="checkbox" data-sub="'+esc(x.name)+'"'+(picked.indexOf(x.name)>=0?' checked':'')+'> <span>'+esc(x.name)+'</span> <span class="mini">'+x.nodes+' 节点</span></label>';
 });
 h+='</div><div class="mini" style="margin-top:6px">保存后会自动生成一条 /sub/&lt;口令&gt; 地址，面板里能复制，也能直接喂给客户端。</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="shsave" data-id="'+esc(id||'')+'">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
/* ---------------- 订阅管理 → 节点命名规则 ---------------- */
function subRule(){var r=(S.subs&&S.subs.rule)||{};r.normalize=null;return r}
function subRuleCard(srcs){
 var r=JSON.parse(JSON.stringify(subRule()));
 var open=!!S.subrule;
 var h='<div class="card" style="margin-bottom:12px"><h3>节点命名规则<span class="r"><span class="badge'+(r.on?' g':'')+'">'+(r.on?'已启用':'未启用')+'</span><button class="sm" data-act="srOpen">'+(open?'收起':'展开')+'</button></span></h3>';
 if(!open){
  h+='<div class="mini">合并订阅后统一改节点名：加订阅名前缀、批量替换、把「香港/日本」这类地区词折成 HK/JP 短标签，还能排订阅顺序。'
   +(r.on?('当前：'+(r.prefix?'加前缀「'+esc(r.sep||'-')+'」':'不加前缀')+' · 替换 '+(r.renames||[]).length+' 条 · 地区词 '+(r.regions||[]).length+' 条'):'不启用时保持「订阅名-节点名」的老样子')+'。</div></div>';
  return h;
 }
 h+='<div class="row"><div><div class="name">启用命名规则</div><div class="sub">关掉就回到默认的「订阅名-节点名」。</div></div>'
  +'<div class="right"><button class="switch'+(r.on?' on':'')+'" data-act="srFlag" data-k="on"><i></i></button></div></div>'
  +'<div class="row"><div><div class="name">节点名前加订阅名</div><div class="sub">多机场混在一起时，一眼看出节点来自哪家。</div></div>'
  +'<div class="right"><button class="switch'+(r.prefix!==false?' on':'')+'" data-act="srFlag" data-k="prefix"><i></i></button></div></div>'
  +'<div class="flex" style="margin-top:8px"><span class="sect" style="margin:0;min-width:96px">分隔符</span>'
  +'<input id="srSep" type="text" value="'+esc(r.sep||'-')+'" style="width:80px" placeholder="-"></div>';

 /* 批量替换 */
 h+='<div class="hr"></div><div class="sect">批量替换 <button class="sm" data-act="srRenameAdd">+ 添加</button></div>'
  +'<div class="mini">按顺序对节点名做字符串替换，例如把「专线」换成「IPLC」、把机场代号去掉。</div>'
  +'<div style="max-height:220px;overflow:auto;padding-right:4px">';
 (r.renames||[]).forEach(function(x,i){
  h+='<div class="flex" style="margin-top:8px;align-items:center">'
   +'<input type="text" value="'+esc(x.from||'')+'" placeholder="原文本" oninput="srSet(\'renames\','+i+',\'from\',this.value)" style="flex:1;min-width:110px">'
   +'<span class="mini">→</span>'
   +'<input type="text" value="'+esc(x.to||'')+'" placeholder="替换成" oninput="srSet(\'renames\','+i+',\'to\',this.value)" style="flex:1;min-width:110px">'
   +'<button class="sm'+(x.on?' pri':'')+'" data-act="srTog" data-k="renames" data-i="'+i+'">'+(x.on?'开':'关')+'</button>'
   +'<button class="sm" data-act="srDel" data-k="renames" data-i="'+i+'">✕</button></div>';
 });
 if(!(r.renames||[]).length)h+='<div class="empty">还没有替换条目</div>';
 h+='</div>';

 /* 地区关键词 */
 h+='<div class="hr"></div><div class="sect">地区关键词 <button class="sm" data-act="srRegionAdd">+ 添加</button> <button class="sm" data-act="srRegionFill">填充常用地区</button></div>'
  +'<div class="mini">节点名里出现关键词就换成短标签，例如「香港 01」→「HK 01」。填好的词表只影响合并后的显示名，不改节点本身。</div>'
  +'<div style="max-height:300px;overflow:auto;padding-right:4px">';
 (r.regions||[]).forEach(function(x,i){
  h+='<div class="flex" style="margin-top:8px;align-items:center">'
   +'<input type="text" value="'+esc(x.kw||'')+'" placeholder="关键词，如 香港" oninput="srSet(\'regions\','+i+',\'kw\',this.value)" style="flex:1;min-width:110px">'
   +'<span class="mini">→</span>'
   +'<input type="text" value="'+esc(x.label||'')+'" placeholder="标签，如 HK" oninput="srSet(\'regions\','+i+',\'label\',this.value)" style="width:90px">'
   +'<button class="sm'+(x.on?' pri':'')+'" data-act="srTog" data-k="regions" data-i="'+i+'">'+(x.on?'开':'关')+'</button>'
   +'<button class="sm" data-act="srDel" data-k="regions" data-i="'+i+'">✕</button></div>';
 });
 if(!(r.regions||[]).length)h+='<div class="empty">还没有地区词</div>';
 h+='</div>';

 /* 订阅顺序 */
 var order=(r.order||[]).slice();
 srcs.forEach(function(x){if(order.indexOf(x.id)<0)order.push(x.id)});
 var nameOf={};srcs.forEach(function(x){nameOf[x.id]=x.name});
 h+='<div class="hr"></div><div class="sect">订阅顺序</div>'
  +'<div class="mini">顺序决定节点在池子里的先后（也就决定测速列表、失败重试的默认次序）。桌面端可以直接拖动，手机端点 ▲▼。</div>'
  +'<div class="mini" style="color:var(--warn)">改名会换掉节点标签：链式代理、出口组里写死的旧节点名会失效，改完记得回去看一眼。</div>'
  +'<div id="srOrder" style="margin-top:8px">';
 order.forEach(function(id,i){
  h+='<div class="flex" draggable="true" data-oid="'+esc(id)+'" data-idx="'+i+'" style="align-items:center;margin-top:6px;padding:6px 8px;border:1px solid var(--line);border-radius:8px;cursor:grab">'
   +'<span class="mini" style="min-width:22px">'+(i+1)+'</span><b style="flex:1">'+esc(nameOf[id]||id)+'</b>'
   +'<button class="sm" data-act="srMove" data-i="'+i+'" data-d="-1">▲</button>'
   +'<button class="sm" data-act="srMove" data-i="'+i+'" data-d="1">▼</button></div>';
 });
 if(!order.length)h+='<div class="empty">还没有订阅可排序</div>';
 h+='</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="srSave">保存并重新合并</button>'
  +'<button class="sm" data-act="srReset">恢复默认</button></div></div>';
 return h;
}
/* 规则编辑只改 S.subs.rule 这份草稿，点保存才提交 */
function srDraft(){
 var r=(S.subs&&S.subs.rule)||{};
 if(!r.renames)r.renames=[];
 if(!r.regions)r.regions=[];
 if(!r.order)r.order=[];
 S.subs.rule=r;
 return r;
}
function srSet(k,i,f,v){var r=srDraft();if(!r[k][i])return;r[k][i][f]=v}
function srMove(i,d){
 var r=srDraft();
 var ids=(r.order||[]).slice();
 ((S.subs&&S.subs.sources)||[]).forEach(function(x){if(ids.indexOf(x.id)<0)ids.push(x.id)});
 var j=i+d;if(j<0||j>=ids.length)return;
 var t=ids[i];ids[i]=ids[j];ids[j]=t;
 r.order=ids;renderSetting();
}
function srSave(){
 var r=srDraft();
 api('/api/subs','POST',{action:'rule',rule:r}).then(function(d){
  toast(d.warn?('已保存，但合并失败：'+d.warn):('已保存，当前 '+((d.nodes||d.added||0))+' 个节点'));
  return api('/api/subs');
 }).then(function(x){S.subs=x;refresh()}).catch(function(e){toast(e.message)});
}
function openAddSub(){
 var h='<h3>添加订阅或节点<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="tabs2">'+[['login','登录'],['sub','订阅'],['node','节点']].map(function(t){return '<button class="tab2'+((S.subtab||'sub')===t[0]?' on':'')+'" data-act="subtab" data-s="'+t[0]+'">'+t[1]+'</button>'}).join('')+'</div><div id="subform"></div>';
 openModal(h);paintSubForm();
}
function paintSubForm(){
 var box=$('subform');if(!box)return;
 var t=S.subtab||'sub';
 if(t==='login'){
  box.innerHTML='<div class="mini">机场账号登录（Xboard / V2Board）这一版先不做。请用「订阅」把机场给你的订阅链接粘进来，效果一样，而且不用把账号密码存在路由器上。</div>';
  return;
 }
 if(t==='sub'){
  box.innerHTML='<div class="sect">名称</div><input id="sname" type="text" placeholder="例如 主力机场" style="width:100%">'
   +'<div class="sect">订阅链接（一行一个，多条会合并）</div><textarea id="surls" rows="4" placeholder="https://…/sub?token=xxx" style="width:100%"></textarea>'
   +'<div class="mini">支持内网与本机地址，不校验 https 证书。</div>'
   +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="subaddmulti">添加并合并</button><button data-act="closemodal">取消</button></div>';
  return;
 }
 box.innerHTML='<div class="sect">名称</div><input id="nname" type="text" placeholder="例如 手动节点" style="width:100%">'
  +'<div class="sect">节点内容</div><textarea id="ntext" rows="6" placeholder="ss://  trojan://  hysteria2://  vless://  socks5://，或整段 Clash / sing-box 配置" style="width:100%"></textarea>'
  +'<div class="mini">同名节点会被跳过，不会重复加。</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="nodeadd">导入</button><button data-act="closemodal">取消</button></div>';
}
/* ---------------- 设置 → 出站 / 目标分流 / 终端分流 / 后端 ---------------- */
function orow(title,sub,val,cur){
 var manual=(['auto','balance','direct','follow','reject'].indexOf(cur)<0);
 var on=(val==='manual')?manual:(cur===val);
 return '<div class="row"><div><div class="name">'+esc(title)+'</div><div class="sub">'+esc(sub)+'</div></div>'
  +'<div class="right">'+(on?'<span class="badge g">当前</span>':'<button class="sm" data-act="setglobal" data-v="'+esc(val)+'">设为默认</button>')+'</div></div>';
}
function outBadge(v){
 if(v==='reject')return '<span class="badge r">拒绝</span>';
 if(v==='direct')return '<span class="badge y">直连</span>';
 if(v==='auto'||v==='balance')return '<span class="badge g">'+esc(outLabel(v))+'</span>';
 if(!v||v==='follow')return '<span class="badge">跟随默认</span>';
 return '<span class="badge">'+esc(v)+'</span>';
}
function krow(name,desc,st,key){
 var ins=st.installed||'',tgt=st.target||'';
 var need=!!(tgt&&ins&&String(ins).replace(/^v/,'')!==String(tgt).replace(/^v/,''));
 return '<div class="row"><div><div class="name">'+esc(name)+' <span class="badge">'+esc(ins||'未安装')+'</span>'
  +(!ins?'':' '+(need?'<span class="badge y">可更新到 '+esc(tgt)+'</span>':'<span class="badge g">已最新</span>'))+'</div>'
  +'<div class="sub">'+esc(desc)+' · 配套版本 '+esc(tgt||'—')+'</div></div>'
  +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="updchk">检测</button>'
  +'<button class="pri sm" data-act="updkernel" data-k="'+esc(key)+'">更新</button></div></div>';
}
function loadUpd(force){
 api('/api/update'+(force?'?force=1':'')).then(function(d){var diff=!sameData(S.upd,d);S.upd=d;if((force||diff)&&rrSet('core'))renderSetting()}).catch(function(){});
}
function setStratSort(v){
 var cur=(S.strat&&S.strat.strategy)||{};
 api('/api/traffic/prefs','POST',{strategy:{sort:v,group_by_sub:!!cur.group_by_sub,card_width:cur.card_width||155,order:(S.strat&&S.strat.order)||[],rule:(S.strat&&S.strat.rule)||[]}})
  .then(function(d){S.strat=d||S.strat;toast('已按'+({default:'默认顺序',name:'名称',rules:'规则条数',route:'当前出口'}[v]||v)+'排序');renderSetting()})
  .catch(function(e){toast(e.message)});
}
function devModal(cidr){
 var l=(S.settings&&S.settings.lists)||{}, lim=(S.settings&&S.settings.limits)||{}, trs=lim.rules||[];
 var mode='',limr=null,nm='';
 if(cidr){
  if((l.direct_cidrs||[]).indexOf(cidr)>=0)mode='direct';
  if((l.proxy_cidrs||[]).indexOf(cidr)>=0)mode='proxy';
  limr=(trs.filter(function(x){return x.cidr===cidr})[0])||null;
  ((S.settings&&S.settings.ui&&S.settings.ui.term_names)||[]).forEach(function(t){if(t.value===cidr)nm=t.name});
 }
 var h='<h3>'+(cidr?'终端分流 · '+esc(cidr):'添加终端规则')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">终端名称（可留空）</div><input id="dvName" type="text" value="'+esc(nm)+'" placeholder="例如 客厅电视" style="width:100%">'
  +'<div class="sect">地址（单台 IP 或网段）</div><input id="dvCidr" type="text" value="'+esc(cidr||'')+'" placeholder="192.168.1.23 或 192.168.1.0/24"'+(cidr?' readonly':'')+' style="width:100%">'
  +'<div class="sect">怎么走</div><div class="flex">'
  +'<button class="sm'+(mode==='proxy'?' pri':'')+'" data-act="dvmode" data-m="proxy">强制走代理</button>'
  +'<button class="sm'+(mode==='direct'?' pri':'')+'" data-act="dvmode" data-m="direct">强制直连</button>'
  +'<button class="sm'+(mode===''?' pri':'')+'" data-act="dvmode" data-m="">按默认出口</button></div>'
  +'<div class="sect">限速（kbit/s，0 = 不限）</div><div class="flex">'
  +'<span class="mini">下行</span><input id="dvDown" type="number" value="'+esc(limr?limr.down:0)+'" style="width:110px">'
  +'<span class="mini">上行</span><input id="dvUp" type="number" value="'+esc(limr?limr.up:0)+'" style="width:110px"></div>'
  +'<div class="mini" style="margin-top:6px">限速走 tc/HTB，按来源 IP 生效；一台设备可以既走代理又限速。</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="devsave" data-cidr="'+esc(cidr||'')+'" data-mode="'+esc(mode)+'">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function devSave(el){
 var cidr=($('dvCidr')?$('dvCidr').value.trim():''),nm=($('dvName')?$('dvName').value.trim():'');
 var mode=el.dataset.mode||'',down=Number($('dvDown')?$('dvDown').value:0)||0,up=Number($('dvUp')?$('dvUp').value:0)||0;
 if(!cidr){toast('先填地址');return}
 var l=JSON.parse(JSON.stringify((S.settings&&S.settings.lists)||{})),lim=JSON.parse(JSON.stringify((S.settings&&S.settings.limits)||{rules:[]}));
 l.direct_cidrs=(l.direct_cidrs||[]).filter(function(x){return x!==cidr});
 l.proxy_cidrs=(l.proxy_cidrs||[]).filter(function(x){return x!==cidr});
 if(mode==='direct')l.direct_cidrs.push(cidr);
 if(mode==='proxy')l.proxy_cidrs.push(cidr);
 lim.rules=(lim.rules||[]).filter(function(x){return x.cidr!==cidr});
 if(down>0||up>0)lim.rules.push({cidr:cidr,down:down,up:up});
 var names=(((S.settings&&S.settings.ui)||{}).term_names||[]).filter(function(t){return t.value!==cidr});
 if(nm)names.push({type:cidr.indexOf('/')>=0?'cidr':'ip',value:cidr,name:nm});
 api('/api/settings','PUT',{lists:l,limits:lim}).then(function(){
  return api('/api/v2/settings','PUT',{ui:{term_names:names}});
 }).then(function(){toast('已保存，内核重载配置');closeModal();return api('/api/settings')})
  .then(function(d){S.settings=d;loadV2();renderSetting()})
  .catch(function(e){toast('保存失败：'+e.message)});
}
function devDel(cidr){
 if(!confirm('移除 '+cidr+' 的分流和限速？'))return;
 var l=JSON.parse(JSON.stringify((S.settings&&S.settings.lists)||{})),lim=JSON.parse(JSON.stringify((S.settings&&S.settings.limits)||{rules:[]}));
 l.direct_cidrs=(l.direct_cidrs||[]).filter(function(x){return x!==cidr});
 l.proxy_cidrs=(l.proxy_cidrs||[]).filter(function(x){return x!==cidr});
 lim.rules=(lim.rules||[]).filter(function(x){return x.cidr!==cidr});
 var names=(((S.settings&&S.settings.ui)||{}).term_names||[]).filter(function(x){return x.value!==cidr});
 api('/api/settings','PUT',{lists:l,limits:lim}).then(function(){return api('/api/v2/settings','PUT',{ui:{term_names:names}})})
  .then(function(){toast('已移除');return api('/api/settings')})
  .then(function(d){S.settings=d;loadV2();renderSetting()})
  .catch(function(e){toast(e.message)});
}
/* ---------------- 设置 → DNS（复刻 Open-Box） ---------------- */
var DNSM={side:'direct',proto:'udp',addr:'',port:0,idx:-1,match:'suffix',values:'',note:'',ups:[],rwmode:'domain',from:'',to:'',fid:'',fname:'',furl:''};
function dnsD(){return (S.dns&&S.dns.dns)||{}}
function loadV2DNS(){
 api('/api/v2/dns').then(function(d){S.dns=d;if(S.page==='setting'&&S.tab.set==='dns')renderSetting()}).catch(function(e){toast(e.message)});
}
function dnsqLoad(rerender){
 var q=encodeURIComponent(S.dnsqQ||''),f=encodeURIComponent(S.dnsqMode||''),pg=S.dnsqPage||1;
 api('/api/v2/dns/queries?q='+q+'&filter='+f+'&page='+pg+'&size=10').then(function(r){
  S.dnsq=r;S.dnsqAt=Date.now();
  if(rerender!==false&&S.page==='setting'&&S.tab.set==='dns')renderSetting();
 }).catch(function(e){S.dnsqAt=Date.now();if(rerender)toast(e.message)});
}
function dnsqSearch(){
 var qi=$('dnsQ'),fi=$('dnsQf');
 S.dnsqQ=qi?qi.value.trim():'';S.dnsqMode=fi?fi.value:'';S.dnsqPage=1;dnsqLoad(true);
}
function dnsqPage(p){S.dnsqPage=Number(p||1);dnsqLoad(true)}
function dnsqRecover(){
 // 回落过一版（采集被自动关掉）时，点这里重新开：打开采集并重载内核
 dnsSave({capture:true},true,function(r){toast((r&&r.warn)||'已重新开启采集');dnsqLoad(true)});
}
function dnsSave(patch,apply,cb){
 var d=JSON.parse(JSON.stringify(dnsD()||{}));
 Object.keys(patch||{}).forEach(function(k){d[k]=patch[k]});
 api('/api/v2/dns','PUT',{dns:d,apply:!!apply}).then(function(r){
  S.dns=Object.assign({},S.dns||{},{dns:r.dns});
  if(r.warn){toast(r.warn)}else if(apply){toast('DNS 设置已保存并生效')}
  if(S.page==='setting'&&S.tab.set==='dns')renderSetting();
  if(cb)cb(r);
 }).catch(function(e){toast(e.message)});
}
function dnsAct(body,cb){
 api('/api/v2/dns/action','POST',body).then(function(r){
  if(cb){cb(r);return}
  if(r&&r.ok){toast('完成')}else{toast((r&&r.error)||'操作失败')}
 }).catch(function(e){toast(e.message)});
}
function dnsSw(k,on){return '<button class="switch'+(on?' on':'')+'" data-act="dnssw" data-k="'+k+'"><i></i></button>'}
function dnsProtoName(p){return ({udp:'UDP',tcp:'TCP',doh:'DoH',dot:'DoT'})[String(p||'udp').toLowerCase()]||'UDP'}
function dnsUpText(u){
 var a=u.addr||'',p=u.port||0,proto=String(u.proto||'udp').toLowerCase();
 return a+(p&&!(proto==='doh'&&a.indexOf('://')>0)?(':'+p):'');
}
function dnsUpRow(u,side,i){
 return '<div class="row"><div><div class="name mono">'+esc(dnsUpText(u))+' <span class="badge">'+dnsProtoName(u.proto)+'</span></div>'
  +'<div class="sub">'+(side==='direct'?'用于直连解析（国内域名、局域网名字）':'用于代理解析（走代理出口查询，避免 DNS 泄漏）')+'</div></div>'
  +'<div class="right" style="white-space:nowrap"><span class="mini" id="upt_'+side+'_'+i+'"></span>'
  +'<button class="sm" data-act="dnsuptest" data-side="'+side+'" data-i="'+i+'">⚡ 测试</button>'
  +'<button class="sm" data-act="dnsupedit" data-side="'+side+'" data-i="'+i+'">✎</button>'
  +'<button class="sm" data-act="dnsupdel" data-side="'+side+'" data-i="'+i+'">🗑</button></div></div>';
}
function dnsPage(){
 if(!S.dns){loadV2DNS();return '<div class="card"><div class="empty">正在读取 DNS 配置…</div></div>'}
 var d=dnsD(),dirs=d.dir_ups||[],proxies=d.proxy_ups||[],rules=d.rules||[],rws=d.rewrites||[],flts=d.filters||[],allow=d.allow||[];
 var core=(S.dns&&S.dns.core)||'',h='';
 if(core==='sing-box'){
  h+='<div class="card" style="margin-bottom:12px"><h3>当前内核 sing-box<span class="r"><span class="badge g">面板应答</span></span></h3>'
   +'<div class="mini">sing-box 没有独立 DNS 监听端口，所以 7853 由<b>面板自己应答</b>：上游（直连/代理）、指定域名、过滤名单、<b>域名 → 固定 IP</b>、<b>域名 → 域名改写</b>、<b>通配 *.x</b> 全部按设置生效，解析流水也照常记录。'
   +'代价只有一条：这条链路上 <b>FakeIP 不参与</b>（假地址还原在内核里做），局域网拿到的是真实 IP，分流仍按域名与规则走。</div></div>';
 }
 h+='<div class="card" style="margin-bottom:12px"><h3>DNS 劫持<span class="r"><button class="pri sm" data-act="dnsapply">保存并生效</button></span></h3>'
  +'<div class="flex"><span class="sect" style="margin:0;min-width:96px">DNS 端口</span><input id="dnsPort" type="number" value="'+esc(d.port||7853)+'" style="width:110px"><span class="mini">'+(core==='sing-box'?'面板自己在这个端口应答（sing-box 无独立 DNS 端口）':'内核自己监听，默认 7853')+'</span></div>'
  +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:96px">防火墙劫持</span>'
  +'<select id="dnsHijack" style="min-width:150px"><option value="1"'+(d.hijack?' selected':'')+'>启用（拦 53 端口）</option><option value="0"'+(d.hijack?'':' selected')+'>禁用</option></select>'
  +'<span class="mini">启用后，局域网设备把 DNS 指向路由器就走这里</span></div>'
  +'<div class="row" style="margin-top:10px"><div><div class="name">FakeIP</div><div class="sub">域名先返回 198.18.x.x 的假地址，连接时再按域名分流，避免先解析再判断导致走错出口。</div></div>'
  +'<div class="right">'+dnsSw('fake_ip',!!d.fake_ip)+'</div></div>'
  +'<div class="flex"><span class="sect" style="margin:0;min-width:96px">FakeIP 网段</span><input id="dnsCidr" type="text" value="'+esc(d.fake_cidr||'198.18.0.0/16')+'" style="width:190px">'
  +'<button class="sm" data-act="dnscidr">保存网段</button></div>'
  +'<div class="row" style="margin-top:10px"><div><div class="name">监听 DNS 53 端口</div><div class="sub">直接在本机 53 端口开 DNS 服务；如果 53 被 dnsmasq 占着，改用上面的劫持方式。</div></div>'
  +'<div class="right">'+dnsSw('listen_53',!!d.listen_53)+'</div></div></div>';

 /* DNS 上游 */
 h+='<div class="card" style="margin-bottom:12px"><h3>DNS 上游<span class="r"><button class="pri sm" data-act="dnsupnew" data-side="direct">+ 添加 DNS</button></span></h3>'
  +'<div class="mini">国内域名走「直连 DNS」，被代理的域名走「代理 DNS」，两条链路互不干扰；上游列表按顺序依次尝试。</div>'
  +'<div class="chips" style="margin-top:10px"><span class="chip"><b>路由器在</b> 中国大陆</span>'
  +'<button class="sm" data-act="dnspreset" data-r="cn">国内常用</button>'
  +'<button class="sm" data-act="dnspreset" data-r="ww">境外常用</button></div>';
 h+='<div class="sect" style="margin-top:12px">直连 DNS</div>';
 if(!dirs.length){h+='<div class="empty">还没有直连上游</div>'}else{dirs.forEach(function(u,i){h+=dnsUpRow(u,'direct',i)})}
 h+='<div class="sect" style="margin-top:12px">代理 DNS</div>';
 if(!proxies.length){h+='<div class="empty">还没有代理上游</div>'}else{proxies.forEach(function(u,i){h+=dnsUpRow(u,'proxy',i)})}
 h+='</div>';

 /* 指定域名 DNS */
 h+='<div class="card" style="margin-bottom:12px"><h3>指定域名 DNS<span class="r">'
  +(d.rules_on?'<span class="badge g">生效</span>':'<span class="badge">已关闭</span>')+dnsSw('rules_on',!!d.rules_on)
  +'<button class="pri sm" data-act="dnsrulenew">+</button></span></h3>'
  +'<div class="mini">为特定域名或通配子域指定直连上游 DNS，匹配后不再进入 FakeIP 或全局代理 DNS。</div>';
 if(!rules.length){h+='<div class="empty" style="margin-top:10px">还没有指定域名规则</div>'}
 rules.forEach(function(r){
  var mt=r.match==='domain'?'精确':(r.match==='keyword'?'关键词':'后缀含子域');
  h+='<div class="row"><div><div class="name mono">'+esc((r.values||[]).join(', '))+' <span class="badge">'+mt+'</span></div>'
   +'<div class="sub">上游 '+(r.ups||[]).map(function(u){return esc(dnsUpText(u))}).join(' · ')+(r.note?(' · '+esc(r.note)):'')+'</div></div>'
   +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="dnsruleedit" data-id="'+esc(r.id)+'">✎</button>'
   +'<button class="sm" data-act="dnsruledel" data-id="'+esc(r.id)+'">🗑</button></div></div>';
 });
 h+='</div>';

 /* DNS 重写 */
 h+='<div class="card" style="margin-bottom:12px"><h3>DNS 重写<span class="r">'
  +(d.rewrites_on?'<span class="badge g">生效</span>':'<span class="badge">已关闭</span>')+dnsSw('rewrites_on',!!d.rewrites_on)
  +'<button class="pri sm" data-act="dnsrwnew">+</button></span></h3>'
  +'<div class="mini">把某个域名的查询改写成另一个域名或固定 IP，适合内网服务、镜像加速这类场景。</div>';
 if(!rws.length){h+='<div class="empty" style="margin-top:10px">还没有重写规则</div>'}
 rws.forEach(function(w,i){
  var unsup=false; // sing-box 下由面板应答，CNAME 改写与通配都支持
  h+='<div class="row"><div><div class="name mono">'+esc(w.from)+' <span class="badge">→</span> '+esc(w.to)+'</div>'
   +'<div class="sub">'+(w.mode==='ip'?'固定 IP':'改写成域名')+(unsup?' · <span style="color:var(--warn)">sing-box 下不生效</span>':'')+(core==='sing-box'?' · <span style="color:var(--ok)">面板应答生效</span>':'')+'</div></div>'
   +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="dnsrwedit" data-i="'+i+'">✎</button>'
   +'<button class="sm" data-act="dnsrwdel" data-i="'+i+'">🗑</button></div></div>';
 });
 h+='</div>';

 /* 域名过滤 */
 h+='<div class="card" style="margin-bottom:12px"><h3>域名过滤<span class="r">'
  +(d.filter_on?'<span class="badge g">生效</span>':'<span class="badge">已关闭</span>')+dnsSw('filter_on',!!d.filter_on)
  +'<button class="pri sm" data-act="dnsfltnew">+</button></span></h3>'
  +'<div class="mini">订阅广告 / 追踪名单，命中的域名直接拒绝，两个内核都支持；名单会下载成本地文件，定时更新。</div>';
 if(!flts.length){h+='<div class="empty" style="margin-top:10px">还没有过滤名单</div>'}
 flts.forEach(function(f){
  var files=((S.dns&&S.dns.files)||{})[f.id]||{};
  h+='<div class="row"><div><div class="name">'+esc(f.name||'名单')+' '+(f.on?'<span class="badge g">启用</span>':'<span class="badge">停用</span>')
   +' <span class="badge">'+esc(f.count||0)+' 条</span></div>'
   +'<div class="sub mono" style="word-break:break-all">'+esc(f.url)+'</div>'
   +'<div class="mini">'+(f.updated?('上次更新 '+esc(f.updated)):'还没下载过')+(files.size?(' · 本地 '+Math.round(files.size/1024)+' KB'):'')+(f.err?(' · '+esc(f.err)):'')+'</div></div>'
   +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="dnsfltprev" data-id="'+esc(f.id)+'">预览</button>'
   +'<button class="sm" data-act="dnsfltfetch" data-id="'+esc(f.id)+'">刷新</button>'
   +'<button class="sm" data-act="dnsfltedit" data-id="'+esc(f.id)+'">编辑</button>'
   +'<button class="sm" data-act="dnsfltdel" data-id="'+esc(f.id)+'">删除</button></div></div>';
 });
 h+='<div class="row" style="margin-top:6px"><div><div class="name">自动更新</div><div class="sub">按下面的周期在后台重新拉取所有启用的名单。</div></div>'
  +'<div class="right">'+dnsSw('filter_auto',!!d.filter_auto)+'</div></div>'
  +'<div class="flex"><span class="mini">每</span><input id="dnsFdays" type="number" value="'+esc(d.filter_days||1)+'" style="width:70px"><span class="mini">天，在</span>'
  +'<input id="dnsFtime" type="text" value="'+esc(d.filter_time||'04:00')+'" style="width:90px"><button class="sm" data-act="dnsfltauto">保存周期</button></div>'
  +'<div class="sect" style="margin-top:12px"><button class="sm" data-act="dnsallowopen">放行域名 ('+allow.length+')</button></div>';
 if(S.dnsAllow){
  h+='<div class="flex" style="margin-top:6px"><input id="dnsAllowIn" type="text" placeholder="例如 apple.com" style="flex:1;min-width:160px"><button class="sm" data-act="dnsallowadd">添加</button></div>';
  allow.forEach(function(a,i){h+='<div class="chips" style="margin-top:6px"><span class="chip mono">'+esc(a)+' <button class="sm" data-act="dnsallowdel" data-i="'+i+'">✕</button></span></div>'});
 }
 h+='</div>';

 /* 解析查询：面板自己当 DNS 中继，流水只在内存里留 3 分钟 */
 var dq=S.dnsq||{items:[],total:0,page:1,pages:1,size:10,window:'3 分钟',cap:2000,relay:{}};
 if(!S.dnsqAt||Date.now()-S.dnsqAt>3000)dnsqLoad(!S.dnsq);
 var rl=dq.relay||{},fq=S.dnsqQ||'';
 h+='<div class="card"><h3>域名解析查询<span class="r"><span class="badge'+(rl.on?' g':' y')+'">'+(rl.on?'采集中':'未采集')+'</span>'
  +((!rl.on&&(d.hijack||d.listen53))?'<button class="sm" data-act="dnsqrecover">开启解析采集</button>':'')
  +'<button class="sm" data-act="dnsqrefresh">刷新</button></span></h3>'
  +'<div class="mini">面板接管 DNS 端口，'+(core==='sing-box'?'按上面的设置自己把查询答掉':'转发给内核')+'，顺手记一条流水：只留最近 '+esc(dq.window||'3 分钟')+'、最多 '+esc(dq.cap||2000)+' 条，全在内存里，不写日志文件。面板起不来或端口被占时会自动回落成内核直听，不会让局域网 DNS 断。</div>'
  +(rl.error?'<div class="mini" style="color:var(--warn)">中继提示：'+esc(rl.error)+'</div>':'')
  +'<div class="flex" style="margin-top:10px"><input id="dnsQ" type="text" placeholder="搜索域名 / IP / 终端" value="'+esc(fq)+'" style="flex:1;min-width:150px" onkeydown="if(event.key===\'Enter\')dnsqSearch()">'
  +'<select id="dnsQf" style="min-width:110px">'
  +[['','全部结果'],['blocked','已拦截'],['fakeip','FakeIP'],['rewrite','已重写']].map(function(o){return '<option value="'+o[0]+'"'+((S.dnsqMode||'')===o[0]?' selected':'')+'>'+o[1]+'</option>'}).join('')
  +'</select><button class="sm" data-act="dnsqrefresh">查询</button></div>'
  +'<div class="tablewrap" style="margin-top:10px"><table><thead><tr><th>时间</th><th>域名</th><th class="mhide">类型</th><th>结果</th><th class="mhide">终端</th><th class="mhide">命中</th><th class="r mhide">耗时</th></tr></thead><tbody>';
 (dq.items||[]).forEach(function(q){
  h+='<tr><td class="mini mono">'+esc((q.at||'').slice(11))+'</td>'
   +'<td class="mono" style="font-size:12px;word-break:break-all">'+esc(q.domain||'—')+'</td>'
   +'<td class="mini mhide">'+esc(q.type||'')+'</td>'
   +'<td class="mini" style="word-break:break-all">'+esc(q.result||'')+(q.blocked?' <span class="badge y">拦截</span>':'')+'</td>'
   +'<td class="mini mhide">'+esc(q.term||q.client||'—')+(q.term?'<div class="mini">'+esc(q.client||'')+'</div>':'')+'</td>'
   +'<td class="mini mhide">'+(q.hit?'<span class="badge">'+esc(q.hit)+'</span>':'—')+'</td>'
   +'<td class="r mini mhide">'+esc(q.ms||0)+' ms</td></tr>';
 });
 if(!(dq.items||[]).length)h+='<tr><td colspan="7" class="empty">'+(rl.on?'最近 '+esc(dq.window||'3 分钟')+'还没有解析记录':'采集未开启：勾上「DNS 劫持」并保存一次即可开始')+'</td></tr>';
 h+='</tbody></table></div>'
  +'<div class="flex" style="margin-top:10px;align-items:center"><span class="mini">共 '+esc(dq.total||0)+' 条</span><span style="flex:1"></span>'
  +'<button class="sm" data-act="dnsqpage" data-p="'+Math.max(1,(dq.page||1)-1)+'">上一页</button>'
  +'<span class="mini">'+esc(dq.page||1)+' / '+esc(dq.pages||1)+'</span>'
  +'<button class="sm" data-act="dnsqpage" data-p="'+Math.min((dq.pages||1),(dq.page||1)+1)+'">下一页</button></div></div>';
 return h;
}
function dnsUpModal(side,i){
 var d=dnsD(),arr=(side==='proxy'?(d.proxy_ups||[]):(d.dir_ups||[]));
 var u=(i>=0&&arr[i])?arr[i]:{proto:'udp',addr:'',port:0};
 DNSM.side=side;DNSM.idx=(i>=0?i:-1);DNSM.proto=u.proto||'udp';DNSM.addr=u.addr||'';DNSM.port=u.port||0;
 var h='<h3>'+(i>=0?'编辑 DNS 上游':'添加 DNS 上游')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">用在哪一侧</div><div class="flex">'
  +'<button class="sm'+(side==='direct'?' pri':'')+'" data-act="dnsupside" data-s="direct">直连 DNS</button>'
  +'<button class="sm'+(side==='proxy'?' pri':'')+'" data-act="dnsupside" data-s="proxy">代理 DNS</button></div>'
  +'<div class="sect">上游 DNS</div><input id="dnsuAddr" type="text" value="'+esc(DNSM.addr)+'" placeholder="223.5.5.5 或 https://1.1.1.1/dns-query" style="width:100%">'
  +'<div class="sect">协议</div><select id="dnsuProto" style="min-width:140px">'
  +['udp','tcp','doh','dot'].map(function(p){return '<option value="'+p+'"'+(DNSM.proto===p?' selected':'')+'>'+dnsProtoName(p)+'</option>'}).join('')+'</select>'
  +'<div class="sect">端口</div><div class="flex"><button class="sm" data-act="dnsuport" data-d="-1">－</button>'
  +'<input id="dnsuPort" type="number" value="'+esc(DNSM.port||0)+'" style="width:110px" placeholder="0 = 按协议默认">'
  +'<button class="sm" data-act="dnsuport" data-d="1">＋</button><span class="mini">UDP/TCP/DoT 默认 53，DoH 默认 443</span></div>'
  +'<div class="flex" style="margin-top:12px"><button class="sm" data-act="dnsutest">⚡ 测试</button><span class="mini" id="dnsuMsg"></span></div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="dnsusave">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function dnsRuleModal(id){
 var d=dnsD(),arr=d.rules||[],r=(arr.filter(function(x){return x.id===id})[0])||{match:'suffix',values:[],ups:[],note:''};
 DNSM.rid=id||'';DNSM.match=r.match||'suffix';DNSM.ups=JSON.parse(JSON.stringify(r.ups||[(d.dir_ups||[])[0]||{proto:'udp',addr:'223.5.5.5'}]));
 var h='<h3>'+(id?'编辑指定域名 DNS':'添加指定域名 DNS')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">匹配方式</div><div class="flex">'
  +'<button class="sm'+(DNSM.match==='domain'?' pri':'')+'" data-act="dnsrmatch" data-m="domain">精确域名</button>'
  +'<button class="sm'+(DNSM.match==='suffix'?' pri':'')+'" data-act="dnsrmatch" data-m="suffix">后缀（含子域）</button>'
  +'<button class="sm'+(DNSM.match==='keyword'?' pri':'')+'" data-act="dnsrmatch" data-m="keyword">关键词</button></div>'
  +'<div class="sect">域名</div><textarea id="dnsrVal" rows="3" style="width:100%" placeholder="每行一个，例如 example.com">'+esc((r.values||[]).join('\n'))+'</textarea>'
  +'<div class="sect">上游 DNS</div><div id="dnsrUps">'+dnsRuleUpRows()+'</div>'
  +'<div class="flex" style="margin-top:8px"><button class="sm" data-act="dnsrupadd">+ 添加 DNS</button></div>'
  +'<div class="sect">备注</div><input id="dnsrNote" type="text" value="'+esc(r.note||'')+'" placeholder="可选" style="width:100%">'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="dnsrsave" data-id="'+esc(id||'')+'">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function dnsRuleUpRows(){
 if(!DNSM.ups.length)DNSM.ups=[{proto:'udp',addr:'',port:0}];
 return DNSM.ups.map(function(u,i){
  return '<div class="flex" style="margin-bottom:6px">'
   +'<select data-rp="'+i+'" style="min-width:90px">'+['udp','tcp','doh','dot'].map(function(p){return '<option value="'+p+'"'+((u.proto||'udp')===p?' selected':'')+'>'+dnsProtoName(p)+'</option>'}).join('')+'</select>'
   +'<input data-ra="'+i+'" type="text" value="'+esc(u.addr||'')+'" placeholder="地址" style="flex:1;min-width:120px">'
   +'<input data-rport="'+i+'" type="number" value="'+esc(u.port||0)+'" placeholder="端口" style="width:90px">'
   +(DNSM.ups.length>1?'<button class="sm" data-act="dnsrupdel" data-i="'+i+'">✕</button>':'')+'</div>';
 }).join('');
}
function dnsRuleUpsRaw(){
 var out=[];
 DNSM.ups.forEach(function(u,i){
  var a=document.querySelector('[data-ra="'+i+'"]'),p=document.querySelector('[data-rp="'+i+'"]'),pt=document.querySelector('[data-rport="'+i+'"]');
  out.push({proto:p?p.value:'udp',addr:a?a.value.trim():'',port:pt?Number(pt.value||0):0});
 });
 return out;
}
function dnsRuleCollect(){
 var vals=($('dnsrVal')?$('dnsrVal').value:'').split('\n').map(function(x){return x.trim()}).filter(Boolean);
 return {values:vals,ups:dnsRuleUpsRaw().filter(function(u){return u.addr})};
}
function dnsRwModal(i){
 var d=dnsD(),arr=d.rewrites||[],w=(i>=0&&arr[i])?arr[i]:{from:'',to:'',mode:'domain'};
 DNSM.rwi=i;DNSM.rwmode=w.mode||'domain';
 var h='<h3>'+(i>=0?'编辑 DNS 重写':'添加 DNS 重写')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">查询域名</div><input id="dnsrwFrom" type="text" value="'+esc(w.from)+'" placeholder="api.example.com" style="width:100%">'
  +'<div class="sect">改写为</div><div class="flex">'
  +'<button class="sm'+(DNSM.rwmode==='domain'?' pri':'')+'" data-act="dnsrwmode" data-m="domain">另一个域名</button>'
  +'<button class="sm'+(DNSM.rwmode==='ip'?' pri':'')+'" data-act="dnsrwmode" data-m="ip">固定 IP</button></div>'
  +'<div class="sect">目标</div><input id="dnsrwTo" type="text" value="'+esc(w.to)+'" placeholder="real.example.com 或 10.0.0.2" style="width:100%">'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="dnsrwsave" data-i="'+i+'">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function dnsFltModal(id){
 var d=dnsD(),arr=d.filters||[],f=(arr.filter(function(x){return x.id===id})[0])||{name:'',url:''};
 var h='<h3>'+(id?'编辑过滤名单':'添加过滤名单')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">名称</div><input id="dnsfName" type="text" value="'+esc(f.name||'')+'" placeholder="例如 广告拦截" style="width:100%">'
  +'<div class="sect">名单网址</div><input id="dnsfUrl" type="text" value="'+esc(f.url||'')+'" placeholder="https://... 规则或域名列表" style="width:100%">'
  +'<div class="mini" style="margin-top:6px">支持域名列表、hosts、dnsmasq、adblock 几种常见写法，下载后自动折成域名文本给内核用。</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="dnsfsave" data-id="'+esc(id||'')+'">保存并下载</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}

function renderSetting(){
 $('title').textContent='设置';
 $('topActions').innerHTML='';
 var tab=S.tab.set;
 function T(k,label){return '<button class="tab'+(tab===k?' on':'')+'" data-tk="set" data-tab="'+k+'">'+label+'</button>'}
 var html='<div class="tabs">'+T('sub','订阅管理')+T('out','出站节点')+T('route','目标分流')+T('dev','终端分流')+T('chain','链式代理')+T('share','共享网络')+T('dns','DNS')+T('panel','前端面板')+T('api','API')+T('core','后端设置')+'</div>';
 if(tab==='sub'){
  loadSubShares();
  var srcs=(S.subs&&S.subs.sources)||[];
  var shares=((S.shares&&S.shares.shares)||[]);
  var sg={};((S.subGroups||[]).forEach(function(g){sg[g.name]=g}));
  html+=subRuleCard(srcs);
  html+='<div class="card" style="margin-bottom:12px"><h3>订阅分享<span class="r"><button class="sm" data-act="shtoggle">'+(S.shop?'收起':'展开')+'</button> <button class="pri sm" data-act="shnew">+</button></span></h3>';
  if(!S.shop){
   html+='<div class="mini">把已拉取的订阅单独发布成一个订阅地址发给别人；只有你在弹窗里勾选的订阅，其节点才会被放出去，不开就是默认全部。</div>';
  }else if(!shares.length){
   html+='<div class="empty">还没有分享链接，点右上角 + 新建一条</div>';
  }else{
   shares.forEach(function(sh){
    html+='<div class="shrow"><div><div class="name">'+esc(sh.name)+' <span class="badge">'+sh.nodes+' 节点</span>'+(sh.enabled?'':' <span class="badge y">已停用</span>')+'</div>'
     +'<div class="sub mono">'+esc(location.origin+sh.link)+'</div>'
     +'<div class="mini">'+((sh.sources&&sh.sources.length)?('只含：'+sh.sources.join('、')):'包含全部订阅')+' · '+esc(sh.at||'')+'</div></div>'
     +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="shtoggle1" data-id="'+esc(sh.id)+'">'+(sh.enabled?'停用':'启用')+'</button>'
     +'<button class="sm" data-act="shcopy" data-link="'+esc(location.origin+sh.link)+'">复制</button>'
     +'<button class="sm" data-act="shregen" data-id="'+esc(sh.id)+'">换口令</button>'
     +'<button class="sm" data-act="shedit" data-id="'+esc(sh.id)+'">编辑</button>'
     +'<button class="sm" data-act="shdel" data-id="'+esc(sh.id)+'">删除</button></div></div>';
   });
  }
  html+='</div>';
  html+='<div class="card"><h3>订阅<span class="r"><button class="pri sm" data-act="addsubopen">+ 添加订阅</button><button class="sm" data-act="merge">合并全部并下发</button></span></h3>';
  if(!srcs.length)html+='<div class="empty">还没有订阅源</div>';
  srcs.forEach(function(src){
   var g=sg[src.name]||{},list=(S.nodes||[]).filter(function(n){return n.source===src.name});
   html+='<div class="subcard'+(src.disabled?' off':'')+'"><div class="shead"><b>'+esc(src.name)+'</b>'
    +'<span class="badge">订阅</span>'
    +'<span class="badge">'+(g.ok||0)+'/'+(g.total||list.length||0)+'</span>'
    +(g.score?('<span class="badge '+(g.score>=65?'g':(g.score>=40?'y':'r'))+'">'+g.score+' 分</span>'):'')
    +'<span class="r mini">更新于 '+fago(src.updated)+'</span></div>'
    +'<div class="mini">'+(src.count||list.length||0)+' 个节点 · '+(src.disabled?'已停用':'已启用')+' · '+esc(src.url||'')+'</div>'
    +dotsFor(list,120)
    +'<div class="sfoot">'
    +'<button class="sm" data-act="toggleSub" data-id="'+esc(src.id)+'">'+(src.disabled?'启用':'停用')+'</button>'
    +'<button class="sm" data-act="subtest" data-id="'+esc(src.id)+'">测速</button>'
    +'<button class="sm" data-act="subupdate" data-id="'+esc(src.id)+'">更新</button>'
    +'<button class="sm" data-act="subedit" data-id="'+esc(src.id)+'">编辑</button>'
    +'<button class="sm" data-act="delSub" data-id="'+esc(src.id)+'">删除</button>'
    +'</div></div>';
  });
  html+='</div>';
 } else if(tab==='out'){
  var cur=S.status.selected||'auto';
  var pool=(S.status.balance_pool||0);
  var alive=(S.nodes||[]).filter(function(n){return n.usable!==false}).length;
  var manual=(['auto','balance','direct','follow','reject'].indexOf(cur)<0);
  html+='<div class="card" style="margin-bottom:12px"><h3>默认出口<span class="r"><span class="badge">'+esc(outLabel(cur))+'</span></span></h3>'
   +'<div class="mini">没被「目标分流」「终端分流」单独指派的流量，全部走这里。改完点应用，内核会重载一次配置。</div>'
   +'<div class="flex" style="margin-top:10px"><select id="outSel" style="flex:1;min-width:240px">'+globalOptions(cur)+'</select>'
   +'<button class="pri" data-act="setglobal">应用</button></div>'
   +'<div class="hr"></div><div class="grid g3">'
   +'<div><div class="mini">节点总数</div><b>'+alive+'</b></div>'
   +'<div><div class="mini">负载均衡池</div><b>'+pool+' 个</b></div>'
   +'<div><div class="mini">运行模式</div><b>'+esc({rule:'规则分流',global:'全局代理',direct:'全局直连'}[S.status.mode]||S.status.mode||'')+'</b></div></div></div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>出口组<span class="r"><span class="mini">单选，点右侧按钮切换</span></span></h3>'
   +orow('所有 · 自动优选','自动挑延迟最低的节点，节点挂了自动换','auto',cur)
   +orow('所有 · 负载均衡','在最快的 '+pool+' 个节点之间轮询，适合多线程下载','balance',cur)
   +orow('所有 · 手动指定','固定走某一个节点，不自动切换','manual',cur)
   +orow('拒绝','直接丢弃（REJECT），用于广告 / 追踪 / 挖矿域名','reject',cur)
   +'<div class="hr"></div>'
   +(manual?('<div class="flex"><span class="sect" style="margin:0;min-width:90px">指定节点</span><select id="outNode" style="flex:1;min-width:220px">'+globalOptions(cur)+'</select><button class="pri" data-act="setglobal">应用</button></div>')
     :('<div class="mini">当前没有手动指定节点；选「所有 · 手动指定」后这里会出现节点下拉。</div>'))
   +'</div>';

  html+='<div class="card"><h3>按类别派出口<span class="r"><button class="sm" data-act="goroute">去目标分流</button></span></h3>'
   +'<div class="mini">这几类流量可以在「目标分流」里各走各的出口，不影响上面的默认出口。</div>'
   +'<div class="chips" style="margin-top:10px">'
   +(S.groups||[]).map(function(g){return '<span class="chip">'+groupIcon(g.name)+' '+esc(g.name)+' <b>'+esc(outLabel(g.route||'follow'))+'</b></span>'}).join('')
   +'</div></div>';
 } else if(tab==='route'){
  if(!S.strat)loadStrat(function(){if(S.page==='setting'&&S.tab.set==='route')renderSetting()});
  var q=(S.routeQ||'').trim().toLowerCase();
  var gs=(S.groups||[]).slice();
  if(q)gs=gs.filter(function(g){return (String(g.name)+' '+outLabel(g.route||'follow')).toLowerCase().indexOf(q)>=0});
  html+='<div class="card" style="margin-bottom:12px"><h3>目标分流</h3>'
   +'<div class="mini">每一类流量单独指定出口：选「跟随当前策略」就跟着默认出口走，选具体节点就固定走它。改动立即下发内核。</div>'
   +'<div class="flex" style="margin-top:10px"><input type="text" placeholder="搜索类别 / 出口" value="'+esc(S.routeQ||'')+'" oninput="S.routeQ=this.value;renderSetting()" style="flex:1;min-width:140px">'
   +'<select onchange="setStratSort(this.value)">'+opt('',[['default','默认顺序'],['name','按名称'],['rules','按规则条数'],['route','按当前出口']],stratCfg().sort)+'</select>'
   +'<button class="sm" data-act="allfollow">全部跟随默认</button><button class="sm" data-act="strat">排序与命中</button></div></div>';

  html+='<div class="card" style="margin-bottom:12px"><div class="scrollx"><table><thead><tr><th>类别</th><th class="mhide">匹配规则</th><th class="r">出口</th><th class="r mhide">生效</th></tr></thead><tbody>';
  gs.forEach(function(g){
   var rl=g.kind==='cn'?'geosite-cn + geoip-cn 规则集':(g.kind==='final'?'兜底：以上都没命中的流量':((g.domains||0)+' 条域名'+(g.cidrs?(' + '+g.cidrs+' 个 IP 段'):'')+(g.kind==='global'?' + 境外规则集':'')));
   html+='<tr><td><b>'+groupIcon(g.name)+' '+esc(g.name)+'</b>'+(g.kind==='cn'?' <span class="badge">国内</span>':(g.kind==='final'?' <span class="badge">兜底</span>':(g.kind==='global'?' <span class="badge">境外</span>':'')))+'</td>'
    +'<td class="mini mhide">'+esc(rl)+'</td>'
    +'<td class="r"><select data-group="'+esc(g.name)+'" onchange="setGroupRoute(this)">'+routeOptions(g.route||'follow')+'</select></td>'
    +'<td class="r mhide">'+outBadge(g.out||g.route||'follow')+'</td></tr>';
  });
  if(!gs.length)html+='<tr><td colspan="4" class="empty">没有匹配的类别</td></tr>';
  html+='</tbody></table></div></div>';

  html+='<div class="card"><h3>解锁能力<span class="r"><span class="badge y">只记录，不真检测</span></span></h3>'
   +'<div class="mini">给需要原生解锁的类别（ChatGPT、Netflix、Disney+、TikTok）标一个期望值，面板只用它给节点排序提示；这一版不发起真实解锁检测，避免白刷流量。</div>'
   +'<div class="chips" style="margin-top:10px">'
   +['ChatGPT','Netflix','Disney+','YouTube Premium','TikTok','Spotify','Prime Video'].map(function(x){return '<span class="chip">'+esc(x)+'</span>'}).join('')
   +'</div><div class="flex" style="margin-top:12px"><span class="sect" style="margin:0">检测周期</span>'
   +'<select><option>每 1 天</option><option>每 3 天</option><option>每 7 天</option></select>'
   +'<button class="sm" data-act="unlock">立即检测</button><span class="badge">空闲</span></div></div>';
 } else if(tab==='dev'){
  loadSettings();
  var l=(S.settings&&S.settings.lists)||{}, lim=(S.settings&&S.settings.limits)||{}, trs=lim.rules||[];
  var rows={};
  (l.direct_cidrs||[]).forEach(function(c){rows[c]=rows[c]||{};rows[c].mode='direct'});
  (l.proxy_cidrs||[]).forEach(function(c){rows[c]=rows[c]||{};rows[c].mode='proxy'});
  trs.forEach(function(x){rows[x.cidr]=rows[x.cidr]||{};rows[x.cidr].lim=x});
  var names={};
  ((S.settings&&S.settings.ui&&S.settings.ui.term_names)||[]).forEach(function(t){if(t.type==='ip'||t.type==='cidr')names[t.value]=t.name});
  var keys=Object.keys(rows);
  html+='<div class="card" style="margin-bottom:12px"><h3>终端分流<span class="r"><button class="pri sm" data-act="devnew">+ 添加终端规则</button></span></h3>'
   +'<div class="mini">按来源地址决定一台设备怎么走：<b>直连</b>不进代理、<b>走代理</b>强制进代理、<b>限速</b>单独限制它的上下行。同一台设备可以既走代理又限速。</div>';
  if(!keys.length)html+='<div class="empty" style="margin-top:12px">还没有终端规则；不配置时所有设备都按默认出口走。</div>';
  keys.forEach(function(c){
   var r=rows[c],nm=names[c]||'',lim2=r.lim;
   html+='<div class="row"><div><div class="name">'+esc(nm||c)+' <span class="badge mono">'+esc(c)+'</span></div>'
    +'<div class="sub">'+(r.mode==='direct'?'强制直连，不进内核':(r.mode==='proxy'?'强制走代理':'按默认出口'))
    +(lim2?(' · 限速 下行 '+esc(lim2.down||0)+' / 上行 '+esc(lim2.up||0)+' kbit/s'):'')+'</div></div>'
    +'<div class="right" style="white-space:nowrap"><button class="sm" data-act="devedit" data-cidr="'+esc(c)+'">改分流</button>'
    +'<button class="sm" data-act="devdel" data-cidr="'+esc(c)+'">移除</button></div></div>';
  });
  html+='</div>';

  html+='<div class="card"><h3>终端名单<span class="r"><button class="pri sm" data-act="saveLists">保存名单</button></span></h3>'
   +'<div class="mini">批量名单适合把整个网段丢进去；细到某台设备的，用上面的终端规则。</div>'
   +'<div class="sect">强制直连的 IP / 网段（每行一个）</div><textarea id="dcidr" rows="3" style="width:100%">'+esc((l.direct_cidrs||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制走代理的 IP / 网段</div><textarea id="pcidr" rows="3" style="width:100%">'+esc((l.proxy_cidrs||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制直连的域名</div><textarea id="ddom" rows="2" style="width:100%">'+esc((l.direct_domains||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制走代理的域名</div><textarea id="pdom" rows="2" style="width:100%">'+esc((l.proxy_domains||[]).join('\n'))+'</textarea></div>';
 } else if(tab==='chain'){
  if(!S.chain)loadChain();
  var ch=(S.chain&&S.chain.chains)||[], nd=(S.chain&&S.chain.nodes)||[];
  var live=(S.chain&&S.chain.live)||0, coreName=(S.chain&&S.chain.core)||S.status.core||'';
  html+='<div class="card" style="margin-bottom:12px"><h3>链式代理<span class="r"><button class="pri sm" data-act="chainnew">新建链路</button></span></h3>'
   +'<div class="mini">一条链 = 前置线路 + 落地节点：流量先从前置那条线路出去，再由落地节点出网（多跳一次，用于中转提速或让落地点更干净）。'
   +'落地节点会被复制成一个新的出站，所以链路和普通节点一样能当默认出口，也能在「目标分流」里单独指派。</div>'
   +'<div class="hr"></div><div class="flex"><span class="badge">'+esc(ch.length)+' 条</span><span class="badge g">生效 '+esc(live)+'</span><span class="badge">'+esc(coreName)+'</span>'
   +'<span class="mini">最多 '+esc((S.chain&&S.chain.max)||20)+' 条 · 节点 '+esc(nd.length)+' 个</span></div></div>';

  if(!ch.length){
   html+='<div class="card"><div class="empty">还没有链路</div><div class="mini" style="margin-top:8px">点右上角「新建链路」，选一条前置（比如香港中转）和一个落地（比如日本落地），保存后会自动下发到内核。</div></div>';
  } else {
   html+='<div class="card"><table><thead><tr><th>链路</th><th>前置 → 落地</th><th>状态</th><th class="r">操作</th></tr></thead><tbody>';
   ch.forEach(function(c){
    html+='<tr><td><b>'+esc(c.name)+'</b><div class="mini mono">'+esc(c.tag)+'</div>'+(c.note?'<div class="mini">'+esc(c.note)+'</div>':'')+'</td>'
     +'<td class="mini">'+esc(c.front_label)+' <span class="badge">→</span> '+esc(c.back_label)+(c.back_type?' <span class="badge">'+esc(c.back_type)+'</span>':'')+'</td>'
     +'<td>'+(c.active?'<span class="badge g">生效</span>':'<span class="badge y">未生效</span><div class="mini">'+esc(c.reason||'')+'</div>')+(c.enabled?'':'<div class="mini">已停用</div>')+'</td>'
     +'<td class="r"><button class="sm" data-act="chainedit" data-id="'+esc(c.id)+'">编辑</button>'
     +'<button class="sm" data-act="chaintoggle" data-id="'+esc(c.id)+'">'+(c.enabled?'停用':'启用')+'</button>'
     +'<button class="sm" data-act="chainremove" data-id="'+esc(c.id)+'" data-name="'+esc(c.name)+'">删除</button></td></tr>';
   });
   html+='</tbody></table></div>';
  }
  html+='<div class="card" style="margin-top:12px"><h3>怎么用</h3>'
   +'<div class="mini">建好链路后：<b>设置 → 出站节点</b> 里可以直接把它选成默认出口；<b>设置 → 目标分流</b> 里也能让某一类流量（比如 Netflix）单独走这条链。'
   +'链路名前面带一个 🔗，和普通节点区分开；订阅分享（/sub/&lt;token&gt;）里同样会导出这些链。</div>'
   +'<div class="hr"></div><div class="mini">前置选「自动优选」时，跳板会用延迟最低的节点，节点挂了会自动换；选「当前策略组」则跟着代理页里选中的节点走。</div></div>';
 } else if(tab==='share'){
  if(!S.share)loadShare();
  var sv2=S.share||{}, sh=sv2.share||{};
  var on=!!sh.on, auth=!!sh.auth;
  html+='<div class="card" style="margin-bottom:12px"><h3>局域网共享<span class="r"><button class="pri sm" data-act="sharesave">保存并应用</button></span></h3>'
   +'<div class="row"><div><div class="name">开启共享</div><div class="sub">把代理端口开给同一个局域网里的手机、电视、另一台电脑；关掉只服务本机。</div></div>'
   +'<div class="right"><button class="switch'+(on?' on':'')+'" data-bool="1" id="shOn"><i></i></button></div></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:90px">共享端口</span>'
   +'<input id="shPort" type="number" value="'+esc(sh.port||7891)+'" style="width:110px"><span class="mini">默认 7891，不能和本机 7890 / 面板端口冲突</span></div>'
   +'<div class="row" style="margin-top:10px"><div><div class="name">需要账号密码</div><div class="sub">开启后其它设备要先填用户名和密码才能用；家里自用可以关掉。</div></div>'
   +'<div class="right"><button class="switch'+(auth?' on':'')+'" data-bool="1" id="shAuth"><i></i></button></div></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:90px">用户名</span><input id="shUser" type="text" value="'+esc(sh.user||'')+'" style="width:150px">'
   +'<span class="sect" style="margin:0 0 0 10px">密码</span><input id="shPass" type="text" value="'+esc(sh.pass||'')+'" style="width:190px">'
   +'<button class="sm" data-act="sharegen">随机生成</button></div>'
   +'<div class="mini" style="margin-top:8px">改端口或开关后内核会重启一次（几秒），已连上的设备需要重新连。</div></div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>连接信息<span class="r">'+esc((sv2.lan_ip||'')||'未取到本机地址')+'</span></h3>';
  if(!on){
   html+='<div class="empty">还没开启共享</div><div class="mini" style="margin-top:8px">打开上面的开关并保存，这里就会出现给其它设备填的地址。</div>';
  } else {
   html+='<div class="kv"><span>HTTP 代理</span><b class="mono">'+esc(sv2.http||'')+'</b></div>'
    +'<div class="kv"><span>SOCKS5 代理</span><b class="mono">'+esc(sv2.socks||'')+'</b></div>'
    +'<div class="kv"><span>主机 / 端口</span><b class="mono">'+esc((sv2.lan_ip||'')+':'+(sh.port||7891))+'</b></div>'
    +(sv2.sub?('<div class="kv"><span>订阅链接</span><b class="mono" style="word-break:break-all">'+esc(sv2.sub)+'</b></div>'):'')
    +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="sharecopy" data-v="'+esc(sv2.http||'')+'">复制 HTTP 地址</button>'
    +'<button class="sm" data-act="sharecopy" data-v="'+esc(sv2.socks||'')+'">复制 SOCKS 地址</button>'
    +(sv2.clash?('<a class="sm" href="'+esc(sv2.clash)+'">一键导入 Clash</a>'):'')
    +(sv2.sub?'<button class="sm" data-act="sharecopy" data-v="'+esc(sv2.sub)+'">复制订阅链接</button>':'')+'</div>'
    +'<div class="hr"></div><div class="mini">手机 / 电视里把「HTTP 代理」或「SOCKS5 代理」填进去就行（同一 Wi-Fi 下）；要按节点分流、看延迟，就用订阅链接或一键导入。</div>';
  }
  html+='</div>';

  html+='<div class="card"><h3>正在使用的设备<span class="r"><button class="sm" data-act="sharedev">刷新</button></span></h3>'
   +'<div id="shDevBox" class="mini">点「刷新」看当前连到这台设备的来源 IP。</div></div>';
 } else if(tab==='dns'){
  html+=dnsPage();
 } else if(tab==='panel'){
  loadV2();
  var u=v2ui(), sites=u.sites||[]; var geo=(S.v2&&S.v2.geo)||{};
  html+='<div class="card" style="margin-bottom:12px"><h3>通用<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:110px">面板语言</span>'+v2sel('lang',[['zh-CN','简体中文'],['zh-TW','繁體中文'],['en','English']],150)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:110px">面板背景</span>'+v2txt('bg_url',u.bg_url,'图片直链或留空',0)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:110px">全局圆角</span>'
   +'<button class="sm" data-act="radius" data-d="-1">－</button><b id="radiusVal">'+esc(u.radius||16)+'</b><span class="mini">px</span><button class="sm" data-act="radius" data-d="1">＋</button></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:110px">主题</span>'+v2sel('theme',[['auto','跟随系统'],['dark','深色'],['light','浅色']],150)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:110px">修改密码</span><button class="sm" data-act="goPwd">修改密码</button></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:110px">IP 信息 API</span>'+v2sel('ip_api',[['Net.Coffee','Net.Coffee'],['ip.sb','ip.sb'],['ipinfo.io','ipinfo.io'],['ip-api.com','ip-api.com']],150)+'</div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>布局<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:150px">PC 端代理组列数</span>'+v2sel('pc_cols',[['1','单列'],['2','双列']],120)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:150px">移动端代理组列数</span>'+v2sel('mobile_cols',[['1','单列'],['2','双列']],120)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:150px">左侧栏显示</span>'+v2sel('rail_items',[['hw+net','硬件负载 + 网络状态'],['hw','只显示硬件负载'],['none','不显示']],200)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:150px">隐藏不可用节点</span>'+v2sw('hide_dead',u.hide_dead)+'</div>'
   +'<div class="mini" style="margin-top:10px">PC 和手机共用同一套配置，样式按窗口宽度自动切换（640px 为界）：宽屏是左侧栏 + 多列；窄屏是抽屉侧栏 + 单列。上面两个「列数」只影响对应宽度的排列。</div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>检测阈值<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="sect">延时检测（毫秒）</div><div class="flex">'
   +v2th('delay_th',u.delay_th,['较低','一般','严重'],500)+'</div>'
   +'<div class="sect">带宽检测（Mbps）</div><div class="flex">'+v2th('bw_th',u.bw_th,['较低','一般','较高'],5)+'</div>'
   +'<div class="sect">负载检测（%）</div><div class="flex">'+v2th('load_th',u.load_th,['较小','一般'],50)+'</div>'
   +'<div class="sect">节点评分（分）</div><div class="flex">'+v2th('score_th',u.score_th,['较低','一般'],56)+'</div>'
   +'<div class="flex" style="margin-top:12px"><span class="sect" style="margin:0">IPv6 测试</span>'+v2sw('ipv6_test',u.ipv6_test)+'</div></div>'

  +'<div class="card"><h3>测试站点<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="mini" style="margin-bottom:8px">自动优选组和代理页的延迟测试用这几个地址；直连站点只给内置直连用。</div>';
  sites.forEach(function(s,i){
   html+='<div class="row"><div class="flex" style="flex:1;min-width:220px"><input type="text" data-ui="sites" data-i="'+i+'" data-f="name" value="'+esc(s.name)+'" style="width:110px"><input type="text" data-ui="sites" data-i="'+i+'" data-f="url" value="'+esc(s.url)+'" style="flex:1;min-width:200px"></div>'
    +'<div class="right" style="white-space:nowrap"><span class="badge">'+esc(s.key||'')+'</span>'+(s.direct?'<span class="badge y">直连</span>':'')
    +'<button class="sm" data-act="sitedel" data-i="'+i+'">删除</button></div></div>';
  });
  html+='<div class="flex" style="margin-top:10px"><button class="sm" data-act="siteadd">+ 添加站点</button><span class="mini">站点名只影响显示；直连站点用于判断「本地网络是否正常」。</span></div>'
   +'</div>';
} else if(tab==='api'){
  html+=apiPage();
 } else {
  loadV2(); loadUpd();
  var u=v2ui(), geo=(S.v2&&S.v2.geo)||{}, cores=(S.v2&&S.v2.cores)||[], plat=(S.v2&&S.v2.uname)||'';
  var up=S.upd||{}, sb=up.singbox||{}, mh=up.mihomo||{}, pv=(up.panel_version||S.status.version||'dev');
  var hasP=!!up.panel_has_update;
  var pTag=up.latest||'';

  var pvTxt=/^v?\d/.test(String(pv))?('v'+String(pv).replace(/^v/,'')):'开发版';
  html+='<div class="card" style="margin-bottom:12px"><h3>opensingbox <span class="badge">'+esc(pvTxt)+'</span>'
   +'<span class="r"><a class="sm" href="https://github.com/qgao9957/opensingbox" target="_blank" rel="noopener">GitHub</a></span></h3>'
   +'<div class="row"><div><div class="name">项目更新</div><div class="sub">当前 '+esc(pvTxt)+(pTag?(' · 最新 '+esc(pTag)):'')+(up.checked_at?(' · 检测于 '+esc(up.checked_at)):'')+'</div></div>'
   +'<div class="right">'+(hasP?'<span class="badge y">有新版本</span>':'<span class="badge g">已是最新</span>')+'</div></div>'
   +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="updchkforce">检查更新</button>'
   +'<button class="sm" data-act="updpanel"'+(hasP?'':' disabled')+'>更新到 '+esc(pTag||'最新')+'</button>'
   +(up.error?('<span class="mini" style="color:var(--y)">'+esc(up.error)+'</span>'):'')+'</div>'
   +'<div class="mini" style="margin-top:8px">检查更新会去 GitHub Releases 读最新 tag（匿名接口每小时 60 次，别连点）；更新会替换面板二进制后自动重启面板服务。</div>'
   +'<div class="hr"></div><div class="row"><div><div class="name">本机</div><div class="sub">'+esc(plat)+' · '+esc((S.v2&&S.v2.hostname)||'')+' · 数据目录 '+esc((S.v2&&S.v2.root)||'')+'</div></div><div class="right">'+(S.status.running?'<span class="badge g">内核运行中</span>':'<span class="badge y">内核已停止</span>')+'</div></div>'
   +'<div class="flex" style="margin-top:10px"><span class="badge">GeoSite '+esc(geo.site||0)+'</span><span class="badge">GeoIP '+esc(geo.ip||0)+'</span><span class="mini">数据更新 '+esc(geo.updated||u.geo_updated||'—')+'</span>'
   +'<button class="sm" data-act="updgeo">更新 Geo 数据</button></div></div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>内核<span class="r"><span class="mini">官方发行版，二选一</span></span></h3>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:76px">内核引擎</span><select id="coreSel" onchange="pickCore(this.value)">'
   +[['singbox','sing-box'],['mihomo','mihomo']].map(function(c){
     var got=(cores||[]).filter(function(x){return x.name===c[0]})[0]||{};
     return '<option value="'+c[0]+'"'+(got.current?' selected':'')+'>'+c[1]+(got.installed?(' '+esc(got.version||'')):'（未安装）')+'</option>';
   }).join('')
   +'</select><span class="mini">切换后会用新内核重新生成配置并重启，naive 节点只有 mihomo 能跑。</span></div>';

  html+='<div class="hr"></div>'+krow('sing-box','sing-box 官方发行版',sb,'singbox');
  html+='<div class="hr"></div>'+krow('mihomo','mihomo 官方发行版（Meta 分支，支持 naive / anytls）',mh,'mihomo');
  html+='<div class="mini" style="margin-top:10px">「检测」只比对本地内核与本面板配套版本，不发请求；「更新」按当前镜像前缀从官方 Release 拉对应架构的包，替换完自动重启内核。</div></div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>运行与服务<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="flex"><span class="badge'+(S.status.running?' g':' y')+'">内核 '+(S.status.running?'运行中':'已停止')+'</span><span class="badge g">面板 运行中</span>'
   +'<span class="sect" style="margin:0 0 0 12px">开机自启</span>'+v2sw('auto_start',u.auto_start)+'</div>'
   +'<div class="flex" style="margin-top:10px"><button data-act="start">启动</button><button data-act="stop">停止</button><button data-act="restart">重启</button></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0">自动重启</span>'+v2sw('auto_restart.on',u.auto_restart&&u.auto_restart.on)+'<span class="mini">每</span>'+v2txt('auto_restart.days',(u.auto_restart&&u.auto_restart.days)||1,'',60)+'<span class="mini">天</span>'+v2txt('auto_restart.time',(u.auto_restart&&u.auto_restart.time)||'04:00','04:00',80)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0">自动更新</span>'+v2sw('auto_update.on',u.auto_update&&u.auto_update.on)+'<span class="mini">每</span>'+v2txt('auto_update.days',(u.auto_update&&u.auto_update.days)||1,'',60)+'<span class="mini">天</span>'+v2txt('auto_update.time',(u.auto_update&&u.auto_update.time)||'04:00','04:00',80)+'</div></div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>路由器标识<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="mini" style="margin-bottom:8px">共享网络的节点、本地分流卡片都显示这里的图标、名称和地区。</div>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:80px">图标</span>'+v2sel('ident.icon',[['router','路由器'],['box','盒子'],['pi','树莓派']],120)
   +'<span class="sect" style="margin:0 0 0 12px">名称</span>'+v2txt('ident.name',(u.ident&&u.ident.name)||'','',140)
   +'<span class="sect" style="margin:0 0 0 12px">地区</span>'+v2sel('ident.region',[['auto','自动判断'],['cn','中国'],['hk','香港'],['jp','日本'],['us','美国']],140)+'</div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>进内核前的行为<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="row"><div><div class="name">直连不进内核</div><div class="sub">能在入口确认直连的流量绕过内核，不计入连接和流量统计；按域名分流需开启 FakeIP。</div></div><div class="right">'+v2sw('direct_bypass',u.direct_bypass)+'</div></div>'
   +'<div class="row"><div><div class="name">屏蔽 QUIC</div><div class="sub">走代理线路的 QUIC(UDP 443) 直接拒绝，浏览器会自动退回 TCP；直连站点不受影响。</div></div><div class="right">'+v2sw('block_quic',u.block_quic)+'</div></div>'
   +'<div class="sect">进内核前放行的端口</div>'
   +'<div class="flex"><button class="'+(u.port_mode!=='white'?'pri':'')+' sm" data-act="portmode" data-m="black">黑名单</button><button class="'+(u.port_mode==='white'?'pri':'')+' sm" data-act="portmode" data-m="white">白名单</button></div>'
   +'<input type="text" data-ui="port_list" value="'+esc(u.port_list||'')+'" placeholder="例如 21114-21119, 2233" style="width:100%;margin-top:8px">'
   +'<div class="mini" style="margin-top:6px">黑名单：列出的端口不进内核，其余全部进；白名单反之。单个端口、范围（用 -）都行，多个用逗号隔开。</div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>IPv6 与 TUN<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="row"><div><div class="name">IPv6</div><div class="sub">默认关闭；关着时不解析 IPv6 域名，也不访问 IPv6 地址。</div></div><div class="right">'+v2sw('ipv6',u.ipv6)+'</div></div>'
   +'<div class="flex"><span class="sect" style="margin:0">走代理的 IPv6</span>'+v2sel('ipv6_proxy',[['node','交给节点'],['direct','直连']],140)+'</div>'
   +'<div class="sect">TUN 参数</div><div class="flex">'
   +'<input id="tunaddr" type="text" value="'+esc((S.v2&&S.v2.tun&&S.v2.tun.address)||'')+'" placeholder="172.19.0.1/30" style="width:160px">'
   +'<select id="tunstack">'+opt('',[['gvisor','gvisor'],['system','system'],['mixed','mixed']],(S.v2&&S.v2.tun&&S.v2.tun.stack)||'gvisor')+'</select>'
   +'<input id="tunmtu" type="number" value="'+esc((S.v2&&S.v2.tun&&S.v2.tun.mtu)||9000)+'" style="width:110px"><button class="sm" data-act="saveTun">应用</button></div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>测速与评分<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="sect">测速地址</div><div class="flex">'+v2txt('speed_url',u.speed_url,'http://www.gstatic.com/generate_204',0)+'</div>'
   +'<div class="sect">直连测速地址</div><div class="flex">'+v2txt('speed_direct',u.speed_direct,'',0)+'</div>'
   +'<div class="sect">可接受状态码</div><div class="flex">'+v2txt('speed_codes',u.speed_codes,'留空 = 不限，例如 200-299',0)+'</div>'
   +'<div class="hr"></div><div class="sect">带宽测试</div><div class="flex">'
   +'<span class="mini">周期</span>'+v2txt('bw_cycle_h',u.bw_cycle_h,'',70)+'<span class="mini">小时</span>'
   +'<span class="mini">单次上限</span>'+v2txt('bw_max_mb',u.bw_max_mb,'',70)+'<span class="mini">MB</span></div>'
   +'<div class="flex" style="margin-top:10px"><span class="mini">测速站点</span>'+v2sel('bw_site',[['cloudflare','Cloudflare'],['custom','自定义']],140)
   +v2txt('bw_custom',u.bw_custom,'https://speed.example.com/100mb.bin',0)+'</div>'
   +'<div class="hr"></div><div class="sect">评分权重（%）</div><div class="flex">'
   +'<span class="mini">延时</span>'+v2txt('w_delay',u.w_delay,'',60)+'<span class="mini">带宽</span>'+v2txt('w_bw',u.bw_bw,'',60)+'<span class="mini">抖动</span>'+v2txt('w_jitter',u.w_jitter,'',60)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="mini">自动健康检测</span>'+v2txt('health_min',u.health_min,'',70)+'<span class="mini">分钟（0 = 关，只测优选池）</span><button class="sm" data-act="goscore">去评分页</button></div>'
   +'<div class="sect">业务优选</div><div class="flex"><span class="mini">可靠性衰减</span>'+v2txt('decay_min',u.decay_min,'',60)+'<span class="mini">分钟</span>'
   +'<span class="mini">可信度效期</span>'+v2txt('ttl_sec',u.ttl_sec,'',60)+'<span class="mini">秒</span></div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>数据与时区<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="flex"><span class="sect" style="margin:0">分析数据保留时长</span>'+v2txt('retention_months',u.retention_months,'',70)+'<span class="mini">个月（1~36）</span></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0">时区</span>'+v2sel('timezone',[['Asia/Shanghai','Asia/Shanghai  UTC+08:00'],['Asia/Tokyo','Asia/Tokyo  UTC+09:00'],['UTC','UTC  UTC+00:00']],260)+'</div>'
   +'<div class="mini" style="margin-top:6px">路由器时间 '+esc((S.v2&&S.v2.now)||'')+'</div></div>'

  +'<div class="card"><h3>导出与导入</h3>'
   +'<div class="mini" style="margin-bottom:8px">把目标分流、节点组、DNS、面板设置打成一个文件；新设备导入即用。</div>'
   +'<div class="flex"><a class="sm" href="/api/v2/export" download="opensingbox-export.json">导出</a>'
   +'<button class="sm" data-act="pickimport">导入</button><input id="impfile" type="file" accept="application/json" style="display:none" onchange="doImport(this)">'
   +'<span class="mini">不含面板密码</span></div>'
   +'<div class="hr"></div><div class="sect">导出诊断包</div>'
   +'<div class="flex"><a class="sm pri" href="/api/v2/diag" download="opensingbox-diag.txt">导出诊断包</a><span class="mini">已去掉密码、密钥、节点和订阅地址，可以直接贴到公开 issue</span></div></div>';
 }
 $('view').innerHTML=html;
 if(tab==='sub')bindSubOrder();
}
/* 桌面端拖动排序；手机端点 ▲▼，两者都只改本地草稿 */
function bindSubOrder(){
 var box=$('srOrder');if(!box)return;
 var drag=null;
 Array.prototype.forEach.call(box.querySelectorAll('[data-oid]'),function(el){
  el.addEventListener('dragstart',function(){drag=el;el.style.opacity='.5'});
  el.addEventListener('dragend',function(){el.style.opacity='1';drag=null;var r=srDraft();
   var ids=Array.prototype.map.call(box.querySelectorAll('[data-oid]'),function(x){return x.getAttribute('data-oid')});
   r.order=ids;renderSetting()});
  el.addEventListener('dragover',function(e){
   e.preventDefault();if(!drag||drag===el)return;
   var r=box.getBoundingClientRect(),mid=r.top+r.height/2;
   if(e.clientY<mid)box.insertBefore(drag,el);else box.insertBefore(drag,el.nextSibling);
  });
 });
}
function loadSettings(){api('/api/settings').then(function(d){S.settings=d||{};if(S.page==='setting'){var t=S.tab.set;if(t==='dev'||t==='dns'||t==='panel'){/* 已渲染的输入框不回填，避免打断输入 */}}}).catch(function(){})}

/* ---------------- 新版设置页的通用控件 ---------------- */
function v2ui(){return (S.v2&&S.v2.ui)||{}}
function opt(_k,list,cur){return (list||[]).map(function(o){return '<option value="'+o[0]+'"'+(String(cur)===String(o[0])?' selected':'')+'>'+esc(o[1])+'</option>'}).join('')}
function v2sel(key,list,w){var u=v2ui();return '<select data-ui="'+key+'" style="min-width:'+(w||140)+'px">'+opt(key,list,u[key])+'</select>'}
function v2txt(key,val,ph,w){return '<input type="text" data-ui="'+key+'" value="'+esc(val==null?'':val)+'" placeholder="'+esc(ph||'')+'" style="'+(w?('width:'+w+'px'):'flex:1;min-width:180px')+'">'}
function v2sw(key,on){return '<button class="switch'+(on?' on':'')+'" data-ui="'+key+'" data-bool="1"><i></i></button>'}
/* 反向开关：界面上显示「开」，存下去是 false（audit_off 这种默认开的字段用） */
function v2swInv(key,on){return '<button class="switch'+(on?' on':'')+'" data-ui="'+key+'" data-bool="1" data-inv="1"><i></i></button>'}
/* ---------------- 设置 → 链式代理 / 共享网络 ---------------- */
function loadChain(){
 api('/api/v2/chain').then(function(d){S.chain=d;if(S.page==='setting'&&S.tab.set==='chain')renderSetting()}).catch(function(e){toast(e.message)});
}
function loadShare(){
 api('/api/v2/share').then(function(d){S.share=d;if(S.page==='setting'&&S.tab.set==='share')renderSetting()}).catch(function(e){toast(e.message)});
}
/* 节点下拉：按订阅分组，当前内核用不了的节点也列出来但标注一下 */
function nodeOpts(cur){
 var bySrc={};
 ((S.chain&&S.chain.nodes)||[]).forEach(function(n){var k=n.source||'未分组';(bySrc[k]=bySrc[k]||[]).push(n)});
 var h='';
 Object.keys(bySrc).forEach(function(k){
  h+='<optgroup label="'+esc(k)+'">';
  bySrc[k].forEach(function(n){
   h+='<option value="'+esc(n.tag)+'"'+(cur===n.tag?' selected':'')+'>'+esc(n.tag)+' · '+esc(n.type)+(n.usable?'':'（当前内核不可用）')+'</option>';
  });
  h+='</optgroup>';
 });
 return h;
}
function openChainModal(id){
 var list=(S.chain&&S.chain.chains)||[], c=null;
 list.forEach(function(x){if(x.id===id)c=x});
 var name=c?c.name:'', front=c?c.front:'auto', back=c?c.back:'', note=c?c.note:'';
 var h='<h3>'+(c?'编辑链路':'新建链路')+'<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">链路名称</div><input id="chname" type="text" value="'+esc(name)+'" placeholder="例如 香港中转→日本落地" style="width:100%" maxlength="20">'
  +'<div class="sect">前置线路（从哪条线出去）</div><select id="chfront" style="width:100%">'
  +((S.chain&&S.chain.fronts)||[]).map(function(f){return '<option value="'+esc(f.value)+'"'+(front===f.value?' selected':'')+'>'+esc(f.label)+'</option>'}).join('')+nodeOpts(front)+'</select>'
  +'<div class="sect">落地节点（由谁出网）</div><select id="chback" style="width:100%"><option value="">选择落地节点…</option>'+nodeOpts(back)+'</select>'
  +'<div class="sect">备注（可空）</div><input id="chnote" type="text" value="'+esc(note)+'" placeholder="例如 只给 Netflix 用" style="width:100%">'
  +'<div class="mini" style="margin-top:10px">落地节点会被复制成一个新的出站再挂上前置；同一条链改了落地就是另一条线路，原有选择需要重新选一次。</div>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="chainsave" data-id="'+esc(c?c.id:'')+'">保存</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
}
function shareCopy(v){
 if(!v){toast('没有可复制的地址');return}
 if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(v).then(function(){toast('已复制')},function(){toast('复制失败，手动选中吧')})}
 else{toast('请手动选中复制')}
}
function shareDevices(){
 api('/api/conns').then(function(d){
  var box=$('shDevBox');if(!box)return;
  var g={};
  (d.conns||[]).forEach(function(c){var k=c.source||'未知';g[k]=g[k]||{n:0,dn:0,up:0,chain:{}};g[k].n++;g[k].dn+=c.down||0;g[k].up+=c.up||0;if(c.chain)g[k].chain[c.chain]=1});
  var arr=Object.keys(g).map(function(k){return {k:k,v:g[k]}}).sort(function(a,b){return b.v.n-a.v.n});
  if(!arr.length){box.innerHTML='<div class="empty">当前没有连接</div>';return}
  var h='<table><thead><tr><th>来源 IP</th><th class="r">连接</th><th>走的出口</th><th class="r">下行 / 上行</th></tr></thead><tbody>';
  arr.forEach(function(x){
   var outs=Object.keys(x.v.chain).slice(0,3).map(function(s){return '<span class="badge">'+esc(s)+'</span>'}).join(' ');
   h+='<tr><td class="mono">'+esc(x.k)+'</td><td class="r">'+x.v.n+'</td><td>'+outs+'</td><td class="r">'+fb(x.v.dn)+' / '+fb(x.v.up)+'</td></tr>';
  });
  h+='</tbody></table>';
  box.innerHTML=h;
 }).catch(function(e){var box=$('shDevBox');if(box)box.textContent=e.message});
}
/* ---------------- 设置 → API（复刻 Open-Box：权限组 / 密钥 / 审计） ---------------- */
var KM={group:'custom',read:[],write:[],days:0,preset:''};
function apiMods(){return ((S.api&&S.api.modules)||[])}
function apiGroups(){return ((S.api&&S.api.groups)||[])}
var KSHOW={};
function keyReveal(id,name){
 if(window.innerWidth<=640){
  api('/api/v2/apikeys','POST',{action:'reveal',id:id}).then(function(r){
   KSHOW[id]=r.token||'';tokenModal(r.token||'',name);
  }).catch(function(e){toast(e.message)});
  return;
 }
 var cell=$('kcell-'+id); if(!cell)return;
 if(KSHOW[id]){keyHide(id);return}
 api('/api/v2/apikeys','POST',{action:'reveal',id:id}).then(function(r){
  KSHOW[id]=r.token||'';
  cell.innerHTML='<span class="mono" style="word-break:break-all">'+esc(KSHOW[id])+'</span> '
   +'<button class="sm keye" title="收起" data-act="keyhide" data-id="'+esc(id)+'">🙈</button> '
   +'<button class="sm" data-act="keycp" data-id="'+esc(id)+'">复制</button>';
 }).catch(function(e){toast(e.message)});
}
function keyHide(id){
 var cell=$('kcell-'+id); if(!cell)return;
 delete KSHOW[id];
 cell.innerHTML='<span class="kpre">'+esc(cell.getAttribute('data-pre')||'')+'</span> '
  +'<button class="sm keye" data-act="keyreveal" data-id="'+esc(id)+'">👁</button>';
}
function keyCopy(id){
 var t=KSHOW[id]||'';
 if(!t){toast('先点小眼睛展开');return}
 if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(t).then(function(){toast('已复制')},function(){toast('复制失败，手动选中吧')})}
 else{toast('这个浏览器不支持剪贴板，手动选中复制')}
}
function tokenModal(token,name){
 $('modal').innerHTML='<div class="mbox"><div class="mh"><b>'+esc(name?('「'+name+'」的密钥'):'密钥已生成')+'</b><button class="x" data-act="mclose">×</button></div>'
  +'<div class="mb"><div class="mini">可以随时回到列表点小眼睛再看；要作废旧密钥就点「重发」。</div>'
  +'<div class="mono" id="tokbox2" style="margin-top:10px;background:var(--card2);border:1px solid var(--line);border-radius:10px;padding:10px;word-break:break-all;font-size:12px">'+esc(token)+'</div>'
  +'<div class="flex" style="margin-top:12px"><button class="pri" onclick="keyCopy2()">复制密钥</button></div></div></div>';
 $('modal').classList.add('on');
}
function keyCopy2(){var el=$('tokbox2');var t=el?el.textContent:'';if(!t)return;
 if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(t).then(function(){toast('已复制')},function(){toast('复制失败，手动选中吧')})}}
function apiPage(){
 loadV2();
 if(!S.api||!S.audit)loadAPI();
 var kk=(S.api&&S.api.keys)||[], mods=apiMods(), gg=apiGroups();
 var au=S.audit||{items:[],total:0,page:1,pages:1,types:[],groups:[]};
 var tlab={}; (au.types||[]).forEach(function(t){tlab[t.value]=t.label});
 var h='';

 /* 权限组 */
 h+='<div class="card" style="margin-bottom:12px"><h3>权限组<span class="r"><button class="pri sm" data-act="grpnew">+</button></span></h3>'
  +'<div class="mini">预设可复用的模块权限模板，创建 API Key 时可直接快捷套用。</div>';
 if(!gg.length){h+='<div class="empty" style="margin-top:10px">还没有权限组</div>'}
 gg.forEach(function(g){
  h+='<div class="row"><div><div class="name">'+esc(g.label)+' <span class="badge">'+esc(g.name)+'</span> <span class="badge">'+esc(g.keys||0)+' 把</span>'
   +(g.custom?' <span class="badge y">自建</span>':'')+'</div><div class="sub">'+esc(g.desc||'未填写说明')+'</div></div>'
   +'<div class="right" style="white-space:nowrap">'
   +(g.custom?'<button class="sm" data-act="grpdel" data-id="'+esc(g.name)+'" data-label="'+esc(g.label)+'">删除</button>':'')
   +'<button class="sm" data-act="keynew" data-group="'+esc(g.name)+'">用这套建 Key</button></div></div>';
 });
 h+='</div>';

 /* API Key */
 h+='<div class="card" style="margin-bottom:12px"><h3>API Key<span class="r"><span class="mini">'+(S.api&&S.api.active||0)+' / '+(S.api&&S.api.total||0)+' 在用</span><button class="pri sm" data-act="keynew">+ 创建密钥</button></span></h3>';
 if(!kk.length){
  h+='<div style="text-align:center;padding:26px 10px">'
   +'<div style="font-size:26px;color:var(--mut)">🔑</div>'
   +'<div class="mini" style="margin-top:8px">暂无 API Key，点击右上角 + 创建密钥。</div>'
   +'<div style="margin-top:12px"><button class="pri" data-act="keynew">+ 创建 API Key</button></div></div>';
 } else {
  h+='<table><thead><tr><th>名称</th><th class="mhide">权限</th><th class="mhide">密钥</th><th class="mhide">有效期</th><th class="mhide">最近使用</th><th class="r mhide">次数</th><th class="r">状态</th><th class="r"></th></tr></thead><tbody>';
  kk.forEach(function(k){
   var perm=(k.read_labels||[]).length?('读 '+(k.read_labels||[]).length+' · 写 '+(k.write_labels||[]).length):esc(k.group_label);
   h+='<tr><td><b>'+esc(k.name)+'</b><div class="mini">'+esc(k.group_label)+'</div>'
    +(k.can_view
      ?'<div class="only-m" style="margin-top:4px"><button class="sm" data-act="keyreveal" data-id="'+esc(k.id)+'" data-name="'+esc(k.name)+'">👁 查看密钥</button></div>'
      :'<div class="only-m" style="margin-top:4px"><button class="sm" data-act="keyregen" data-id="'+esc(k.id)+'" data-name="'+esc(k.name)+'">重发密钥</button></div>')
    +'</td>'
    +'<td class="mini mhide">'+perm+'</td>'
    +'<td class="mono mini mhide" id="kcell-'+esc(k.id)+'" data-pre="'+esc(k.prefix)+'…">'
    +'<span class="kpre">'+esc(k.prefix)+'…</span> '
    +(k.can_view
      ?'<button class="sm keye" title="查看完整密钥" data-act="keyreveal" data-id="'+esc(k.id)+'">👁</button>'
      :'<button class="sm" title="旧密钥没存副本，重发一把" data-act="keyregen" data-id="'+esc(k.id)+'" data-name="'+esc(k.name)+'">重发</button>')
    +'</td>'
    +'<td class="mini mhide">'+esc(k.expire_at||'永不过期')+'</td>'
    +'<td class="mini mhide">'+esc(k.last_used||'—')+'</td>'
    +'<td class="r mini mhide">'+esc(k.uses||0)+'</td>'
    +'<td class="r">'+(k.expired?'<span class="badge y">已过期</span>':(k.enabled?'<span class="badge g">启用</span>':'<span class="badge y">已停用</span>'))+'</td>'
    +'<td class="r" style="white-space:nowrap"><button class="sm" data-act="keytoggle" data-id="'+esc(k.id)+'">'+(k.enabled?'停用':'启用')+'</button>'
    +'<button class="sm" data-act="keydel" data-id="'+esc(k.id)+'" data-name="'+esc(k.name)+'">删除</button></td></tr>';
  });
  h+='</tbody></table>';
 }
 h+='</div>';

 /* 给智能体用 */
 var base=location.origin;
 h+='<div class="card" style="margin-bottom:12px"><h3>接入智能体<span class="r"><button class="sm" data-act="agenthelp">查看能力清单</button></span></h3>'
  +'<div class="mini">这把 Key 可以直接交给豆包、千问、WordBuy 这类智能体或自建脚本，让它们读状态、切出口、改分流、查 DNS 流水。'
  +'把下面的 <span class="mono">$KEY</span> 换成创建时拿到的密钥即可。</div>'
  +'<div class="mono" style="margin-top:10px;background:var(--card2);border:1px solid var(--line);border-radius:10px;padding:10px;font-size:12px;white-space:pre-wrap;word-break:break-all">'
  +esc('# 接口地址（智能体里填这个作为 base_url）\n'+base+'\n\n# 鉴权：X-API-Key 或 Authorization: Bearer 都行\ncurl -H "X-API-Key: $KEY" '+base+'/api/status\n\n# 切换默认出口\ncurl -X POST -H "X-API-Key: $KEY" -H "Content-Type: application/json" \\\n  -d \'{"tag":"节点名"}\' '+base+'/api/nodes/select\n\n# 看最近的 DNS 解析流水\ncurl -H "X-API-Key: $KEY" "'+base+'/api/v2/dns/queries?q=&page=1"\n\n# 自描述接口：告诉智能体自己能用哪些接口\ncurl -H "X-API-Key: $KEY" '+base+'/api/v2/agent/help')
  +'</div>'
  +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="apicopy" data-v="'+esc(base)+'">复制接口地址</button>'
  +'<button class="sm" data-act="agenthelp">打开能力清单</button></div></div>';

 /* 操作审计 */
 h+='<div class="card"><h3>操作审计<span class="r">'
  +'<button class="sm'+(S.apiType===undefined?'':'')+'" data-act="auditrefresh">刷新</button></span></h3>'
  +'<div class="mini">持久化审计保留最近 300 条记录，且不含完整密钥明文；只读访问按需记录。</div>'
  +'<div class="flex" style="margin-top:10px"><input id="aq" type="text" placeholder="搜索路径、密钥、IP 或详情" value="'+esc(S.apiQ||'')+'" style="flex:1;min-width:170px">'
  +'<select onchange="setAudit(\'group\',this.value)"><option value="">全部权限组</option>'
  +(au.groups||[]).map(function(g){return '<option value="'+esc(g.name)+'"'+(S.apiGroup===g.name?' selected':'')+'>'+esc(g.label)+'</option>'}).join('')+'</select>'
  +'<select onchange="setAudit(\'type\',this.value)"><option value="">全部事件类型</option>'
  +(au.types||[]).map(function(t){return '<option value="'+esc(t.value)+'"'+(S.apiType===t.value?' selected':'')+'>'+esc(t.label)+'</option>'}).join('')+'</select>'
  +'<button class="sm" data-act="auditsearch">搜索</button></div>'
  +'<div class="tablewrap" style="margin-top:10px"><table><thead><tr><th>时间</th><th>事件</th><th>密钥 / 权限组</th><th class="mhide">目标接口 / 详情</th><th class="mhide">来源 IP</th></tr></thead><tbody>';
 (au.items||[]).forEach(function(e){
  h+='<tr><td class="mini mono">'+esc(e.at)+'</td>'
   +'<td class="mini">'+esc(tlab[e.type]||e.type)+'</td>'
   +'<td class="mini">'+esc(e.actor)+(e.group?(' <span class="badge">'+esc(e.group)+'</span>'):'')+'</td>'
   +'<td class="mini mhide">'+esc(e.action+(e.target?('：'+e.target):''))+(e.result==='ok'?'':' <span class="badge y">失败</span>')+'</td>'
   +'<td class="mini mono mhide">'+esc(e.ip||'—')+'</td></tr>';
 });
 if(!(au.items||[]).length)h+='<tr><td colspan="5" class="empty">暂无符合条件的操作审计记录</td></tr>';
 h+='</tbody></table></div>'
  +'<div class="flex" style="margin-top:10px;align-items:center"><span class="mini">共 '+esc(au.total||0)+' 条</span>'
  +'<span class="spacer" style="flex:1"></span>'
  +'<select onchange="setAudit(\'size\',this.value)"><option value="10"'+(au.size===10?' selected':'')+'>10 行/页</option><option value="20"'+(au.size===20?' selected':'')+'>20 行/页</option><option value="50"'+(au.size===50?' selected':'')+'>50 行/页</option></select>'
  +'<button class="sm" data-act="auditpage" data-p="'+Math.max(1,(au.page||1)-1)+'">上一页</button>'
  +'<span class="mini">'+esc(au.page||1)+' / '+esc(au.pages||1)+'</span>'
  +'<button class="sm" data-act="auditpage" data-p="'+Math.min((au.pages||1),(au.page||1)+1)+'">下一页</button></div></div>';
 return h;
}
function keyModal(group){
 var mods=apiMods(), gg=apiGroups();
 KM={group:group||'custom',read:[],write:[],days:0,preset:group||''};
 if(group&&group!=='custom'){
  var g=gg.filter(function(x){return x.name===group})[0]||{};
  if(g.modules){KM.read=(g.modules.read||[]).slice();KM.write=(g.modules.write||[]).slice()}
  else{ // 内置三档：按作用域展开成模块
   apiMods().forEach(function(m){
    if(g.name==='read'){KM.read.push(m.key)}
    if(g.name==='ops'){KM.read.push(m.key);if(m.key!=='apikey')KM.write.push(m.key)}
    if(g.name==='admin'){KM.read.push(m.key)}
   });
  }
 }
 keyModalPaint();
}
function keyModalPaint(){
 var mods=apiMods(),gg=apiGroups();
 var ropts='<option value="custom">自定义</option>'+gg.map(function(g){return '<option value="'+esc(g.name)+'"'+(KM.group===g.name?' selected':'')+'>'+esc(g.label)+'</option>'}).join('');
 var h='<h3>创建 API Key<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="grid g2" style="gap:10px"><div><div class="sect">密钥名称</div><input id="kname" type="text" placeholder="例如 监控看板 或 AI 排障助手" style="width:100%"></div>'
  +'<div><div class="sect">权限预设</div><select id="kpreset" onchange="kmPreset(this.value)" style="width:100%">'+ropts+'</select></div></div>'
  +'<div class="flex" style="margin-top:10px"><b style="font-size:12.5px">读权限 ('+KM.read.length+'/'+mods.length+')</b>'
  +'<button class="sm" data-act="kmall" data-m="read" data-v="1">全选</button><button class="sm" data-act="kmall" data-m="read" data-v="0">反选</button><button class="sm" data-act="kmall" data-m="read" data-v="-1">不选</button>'
  +'<span class="spacer" style="flex:1"></span>'
  +'<b style="font-size:12.5px">写权限 ('+KM.write.length+'/'+mods.filter(function(m){return m.write}).length+')</b>'
  +'<button class="sm" data-act="kmall" data-m="write" data-v="1">全选</button><button class="sm" data-act="kmall" data-m="write" data-v="0">反选</button><button class="sm" data-act="kmall" data-m="write" data-v="-1">不选</button></div>'
  +'<div class="tablewrap" style="margin-top:8px;max-height:46vh;overflow:auto"><table><thead><tr><th>模块</th><th class="r">读</th><th class="r">写</th></tr></thead><tbody>';
 var sec='';
 mods.forEach(function(m){
  if(m.sec!==sec){sec=m.sec;h+='<tr><td colspan="3" class="mini" style="background:var(--card2)">'+(sec==='front'?'前台':'设置')+'</td></tr>'}
  h+='<tr><td><b style="font-size:12.5px">'+esc(m.label)+'</b><div class="mini">'+esc(m.desc)+'</div></td>'
   +'<td class="r"><input type="checkbox" data-kread="'+m.key+'"'+(KM.read.indexOf(m.key)>=0?' checked':'')+' onchange="kmPick(\'read\',\''+m.key+'\',this.checked)"></td>'
   +'<td class="r">'+(m.write?'<input type="checkbox" data-kwrite="'+m.key+'"'+(KM.write.indexOf(m.key)>=0?' checked':'')+' onchange="kmPick(\'write\',\''+m.key+'\',this.checked)">':'<span class="mini">—</span>')+'</td></tr>';
 });
 h+='</tbody></table></div>'
  +'<div class="mini" style="margin-top:8px">勾选写权限会自动勾上对应模块的读权限；API 密钥管理接口始终拒绝 Key 访问。</div>'
  +'<div class="sect">有效期</div><div class="flex">'
  +[['30','30 天'],['90','90 天'],['365','365 天'],['0','永不过期']].map(function(d){
    return '<button class="sm'+(KM.days===Number(d[0])?' pri':'')+'" data-act="kmdays" data-d="'+d[0]+'">'+d[1]+'</button>';
   }).join('')+'</div>'
  +'<div class="flex" style="margin-top:14px"><span class="mini">生成后可在列表点击小眼睛随时查看或复制</span><span class="spacer" style="flex:1"></span>'
  +'<button data-act="closemodal">取消</button><button class="pri" data-act="keycreate">生成密钥</button></div>';
 openModal(h);
}
function kmPreset(v){
 KM.group=v;
 var g=apiGroups().filter(function(x){return x.name===v})[0]||{};
 if(v==='custom'){KM.read=[];KM.write=[]}
 else if(g.modules){KM.read=(g.modules.read||[]).slice();KM.write=(g.modules.write||[]).slice()}
 else{
  KM.read=[];KM.write=[];
  apiMods().forEach(function(m){
   if(v==='read'){KM.read.push(m.key)}
   if(v==='ops'){KM.read.push(m.key);if(m.key!=='apikey'&&m.write)KM.write.push(m.key)}
   if(v==='admin'){KM.read.push(m.key)}
  });
 }
 var nm=$('kname')?$('kname').value:'';
 keyModalPaint();
 if($('kname'))$('kname').value=nm;
}
function kmPick(kind,key,on){
 var arr=kind==='read'?KM.read:KM.write;
 var i=arr.indexOf(key);
 if(on&&i<0)arr.push(key);
 if(!on&&i>=0)arr.splice(i,1);
 if(kind==='write'){var r=KM.read.indexOf(key);if(on&&r<0)KM.read.push(key)}
 var nm=$('kname')?$('kname').value:'';
 keyModalPaint();
 if($('kname'))$('kname').value=nm;
}
function kmAll(kind,mode){
 var mods=apiMods(),arr=[];
 mode=Number(mode);
 if(mode===1){mods.forEach(function(m){if(kind==='write'&&!m.write)return;arr.push(m.key)})}
 else if(mode===0){var cur=kind==='read'?KM.read:KM.write;mods.forEach(function(m){if(kind==='write'&&!m.write)return;if(cur.indexOf(m.key)<0)arr.push(m.key)})}
 if(kind==='read'){KM.read=arr}else{KM.write=arr;arr.forEach(function(k){if(KM.read.indexOf(k)<0)KM.read.push(k)})}
 var nm=$('kname')?$('kname').value:'';
 keyModalPaint();
 if($('kname'))$('kname').value=nm;
}
function grpModal(){
 var mods=apiMods();
 var h='<h3>新建权限组<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">名称</div><input id="gname" type="text" placeholder="例如 只读看板 / AI 排障" style="width:100%">'
  +'<div class="sect">说明</div><input id="gdesc" type="text" placeholder="这个组给谁用、能干什么" style="width:100%">'
  +'<div class="sect">包含模块（写权限自动带读）</div><div class="tablewrap" style="max-height:300px;overflow:auto"><table><thead><tr><th>模块</th><th class="r">读</th><th class="r">写</th></tr></thead><tbody>';
 KM.read=[];KM.write=[];
 mods.forEach(function(m){
  h+='<tr><td class="mini"><b>'+esc(m.label)+'</b></td>'
   +'<td class="r"><input type="checkbox" data-gread="'+m.key+'" onchange="kmPick(\'read\',\''+m.key+'\',this.checked)"></td>'
   +'<td class="r">'+(m.write?'<input type="checkbox" data-gwrite="'+m.key+'" onchange="kmPick(\'write\',\''+m.key+'\',this.checked)">':'<span class="mini">—</span>')+'</td></tr>';
 });
 h+='</tbody></table></div><div class="flex" style="margin-top:14px"><span class="spacer" style="flex:1"></span>'
  +'<button data-act="closemodal">取消</button><button class="pri" data-act="grpsave">保存</button></div>';
 openModal(h);
}
function agentHelpModal(){
 api('/api/v2/agent/help').then(function(d){
  var rows=(d.endpoints||[]).map(function(e){
   return '<tr><td class="mono mini">'+esc(e.method)+'</td><td class="mono mini" style="word-break:break-all">'+esc(e.path)+'</td>'
    +'<td class="mini">'+esc(e.label)+'<div class="mini">'+esc(e.desc)+'</div></td><td class="mini">'+esc(e.module)+'</td></tr>';
  }).join('');
  var h='<h3>能力清单<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
   +'<div class="mini">把这页内容发给智能体，它就知道该怎么调：'+esc(d.auth||'')+'</div>'
   +'<div class="tablewrap" style="max-height:52vh;overflow:auto;margin-top:10px"><table><thead><tr><th>方法</th><th>路径</th><th>说明</th><th>模块</th></tr></thead><tbody>'+rows+'</tbody></table></div>'
   +'<div class="sect">示例</div><div class="mono mini" style="white-space:pre-wrap;word-break:break-all">'+esc((d.examples||[]).join('\n'))+'</div>';
  openModal(h);
 }).catch(function(e){toast('读取失败：'+e.message)});
}
/* ---------------- 设置 → API ---------------- */
function loadAPI(){
 var q=encodeURIComponent(S.apiQ||''),ty=encodeURIComponent(S.apiType||''),gp=encodeURIComponent(S.apiGroup||'');
 Promise.all([
  api('/api/v2/apikeys'),
  api('/api/v2/audit?q='+q+'&type='+ty+'&group='+gp+'&page='+(S.apiPage||1)+'&size=10')
 ]).then(function(r){
  var diff=!sameData(S.api,r[0])||!sameData(S.audit,r[1]);
  S.api=r[0];S.audit=r[1];S.apiAt=Date.now();
  if(diff&&rrSet('api'))renderSetting();
 }).catch(function(e){toast(e.message)});
}
function setAudit(k,v){
 if(k==='q'){S.apiQ=v}else if(k==='type'){S.apiType=v}else if(k==='group'){S.apiGroup=v}else if(k==='page'){S.apiPage=Number(v||1)}
 if(k!=='page')S.apiPage=1;
 loadAPI();
}
function openKeyModal(){
 var h='<h3>新建 API Key<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="sect">名称</div><input id="kname" type="text" placeholder="例如 HA 自动化 / 监控脚本" style="width:100%">'
  +'<div class="sect">权限组</div><select id="kgroup" style="width:100%">'+opt('',[['read','只读：只能读状态与节点'],['ops','运维：可启停内核、测速、断连接'],['admin','管理员：全部权限']],'read')+'</select>'
  +'<div class="sect">有效期</div><select id="kdays" style="width:100%">'+opt('',[['0','永不过期'],['30','30 天'],['90','90 天'],['365','1 年']],'0')+'</select>'
  +'<div class="flex" style="margin-top:14px"><button class="pri" data-act="keycreate">创建</button><button data-act="closemodal">取消</button></div>';
 openModal(h);
 var el=$('kname');if(el)el.focus();
}
function showToken(t){
 var h='<h3>密钥已创建<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +'<div class="mini">只显示这一次，关掉就看不到了；丢了就删掉重建。</div>'
  +'<div class="mono" id="tokbox" style="word-break:break-all;background:#0d1620;border:1px solid var(--line);border-radius:10px;padding:10px;margin-top:10px;font-size:12.5px">'+esc(t)+'</div>'
  +'<div class="flex" style="margin-top:12px"><button class="pri" data-act="keycopy">复制</button><button data-act="closemodal">我已保存</button></div>';
 openModal(h);
}
function v2th(key,arr,labs,step){
 var a=arr||[];var h='';
 for(var i=0;i<labs.length;i++){
  h+='<span class="mini-dot dot'+(i===0?' g':(i===1?' y':' r'))+'"></span><span class="mini" style="margin-right:6px">'+esc(labs[i])+'</span>'
   +'<input type="number" data-ui="'+key+'" data-i="'+i+'" value="'+esc(a[i]==null?'':a[i])+'" style="width:84px;margin-right:12px">';
 }
 return h;
}
function loadV2(){
 if(S.v2&&Date.now()-(S.v2At||0)<4000)return;
 api('/api/v2/settings').then(function(d){
  var first=!S.v2;
  S.v2=d;S.v2At=Date.now();
  if(first){applyTheme();applyLang();if(v2ui().rail_open===false)document.body.classList.add('rail-min');else document.body.classList.remove('rail-min')}
  if(first&&S.page==='setting')renderSetting();
 }).catch(function(){})
}
function collectV2(){
 var root={},arrs={};
 // 这些字段后端是整数：文本框里填的字符串要先转成数字，否则保存时会被后端丢掉。
 var NUM={radius:1,bw_cycle_h:1,bw_max_mb:1,w_delay:1,w_bw:1,w_jitter:1,decay_min:1,ttl_sec:1,retention_months:1,health_min:1};
 Array.prototype.forEach.call(document.querySelectorAll('[data-ui]'),function(el){
  var key=el.getAttribute('data-ui'),v;
  if(el.hasAttribute('data-bool')){v=el.classList.contains('on');if(el.hasAttribute('data-inv'))v=!v}
  else if(el.type==='checkbox'){v=el.checked}
  else if(el.type==='number'){v=Number(el.value||0)}
  else{v=el.value;if(NUM[key]&&v!==''&&!isNaN(Number(v))){v=Number(v)}}
  var i=el.getAttribute('data-i');
  if(i!==null){
   if(!arrs[key])arrs[key]=[];
   var f=el.getAttribute('data-f');
   if(f){arrs[key][i]=arrs[key][i]||{};arrs[key][i][f]=v}else{arrs[key][i]=v}
   return;
  }
  var parts=key.split('.'),o=root;
  for(var k=0;k<parts.length-1;k++){o[parts[k]]=o[parts[k]]||{};o=o[parts[k]]}
  o[parts[parts.length-1]]=v;
 });
 for(var k in arrs){
  var parts2=k.split('.'),o2=root;
  for(var j=0;j<parts2.length-1;j++){o2[parts2[j]]=o2[parts2[j]]||{};o2=o2[parts2[j]]}
  o2[parts2[parts2.length-1]]=arrs[k];
 }
 return root;
}
function saveV2(){
 var ui=collectV2();
 api('/api/v2/settings','PUT',{ui:ui}).then(function(d){S.v2=S.v2||{};S.v2.ui=d.ui;S.v2At=Date.now();toast('已保存')}).catch(function(e){toast(e.message)});
}
function pickCore(v){toast('切换内核…');api('/api/settings','PUT',{core:v}).then(function(){return api('/api/core/restart','POST',{})}).then(function(){toast('已切换并重启');refresh()}).catch(function(e){toast(e.message)})}
function doImport(el){
 var f=el.files&&el.files[0];if(!f)return;
 var r=new FileReader();
 r.onload=function(){
  fetch('/api/v2/import',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:r.result})
   .then(function(res){return res.json().then(function(d){if(!res.ok)throw new Error((d&&d.error)||('HTTP '+res.status));return d})})
   .then(function(d){toast('导入完成'+(d.warn?('，但：'+d.warn):''));refresh()})
   .catch(function(e){toast('导入失败：'+e.message)});
 };
 r.readAsText(f);
}
document.addEventListener('click',function(ev){
 if(ev.target&&ev.target.id==='modal'){closeModal();return}
 var el=ev.target.closest?ev.target.closest('[data-bool]'):null;
 if(el){el.classList.toggle('on');ev.preventDefault();ev.stopPropagation();}
},true);

function setMode(m){api('/api/settings','PUT',{mode:m}).then(function(){toast('模式已切换');refresh()}).catch(function(e){toast(e.message)})}

/* ---------------- 动作 ---------------- */
function act(name,d,el){
 var p;
 if(name==='restart'){toast('重启内核…');api('/api/core/restart','POST',{}).then(function(){toast('已重启');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='start'){api('/api/core/start','POST',{}).then(function(){toast('已启动');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='stop'){api('/api/core/stop','POST',{}).then(function(){toast('已停止');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='probe'){toast('探测中…');api('/api/probes').then(function(x){S.probes=x.items||[];paintSites();toast('探测完成')}).catch(function(e){toast(e.message)});return}
 if(name==='railtoggle'){document.body.classList.toggle('rail-min');var op=!document.body.classList.contains('rail-min');
  S.v2=S.v2||{};S.v2.ui=S.v2.ui||{};S.v2.ui.rail_open=op;saveUI({rail_open:op});return}
 if(name==='navopen'){document.body.classList.add('nav-open');return}
 if(name==='navclose'){document.body.classList.remove('nav-open');return}
 if(name==='thememenu'){openModal('<h3>主题<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +themeRow('auto','跟随系统')+themeRow('light','亮色')+themeRow('dark','深色')
  +'<div class="mini" style="margin-top:8px">「跟随系统」会跟着手机 / 电脑的深浅色自动切。</div>');return}
 if(name==='themeset'){setTheme(d.v);closeModal();return}
 if(name==='langmenu'){openModal('<h3>界面语言<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3>'
  +langRow('zh','简体中文')+langRow('en','English'));return}
 if(name==='langset'){setLang(d.v);closeModal();return}
 if(name==='uisw'){
  var wk=d.k,want=d.v==='1';
  if(el&&el.classList&&el.classList.contains('switch')){if(want)el.classList.add('on');else el.classList.remove('on')}
  var body={};body[wk]=want;
  S.v2=S.v2||{};S.v2.ui=S.v2.ui||{};S.v2.ui[wk]=want;
  saveUI(body,function(){toast('已保存');if(S.page==='overview'){if(wk==='count_direct')paintUsage()}else{render()}});
  return}
 if(name==='sprobe'){toast('探测站点 + 节点测速…');
  api('/api/probes').then(function(x){S.probes=x.items||[];paintSites();return api('/api/latency','POST',{mode:'tcp',tags:[]})})
   .then(function(){toast('测速完成');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='umon'){var dl=Number(d.d||0);
  if(!dl){UST.month=monthOf()}
  else{var mm=UST.month.split('-'),dd=new Date(Number(mm[0]),Number(mm[1])-1+dl,1);UST.month=dd.getFullYear()+'-'+('0'+(dd.getMonth()+1)).slice(-2)}
  paintUsage();return}
 if(name==='uday'){UST.day=d.k;paintUsage();return}
 if(name==='utab'){UST.tab=d.k;UST.q='';paintUsage();return}
 if(name==='ufull'){UST.day=todayKey();paintUsage();return}
 if(name==='sexp'){UST.open=(UST.open===d.k?'':d.k);paintScoreBlock();return}
 if(name==='diag'){toast('生成诊断包…');api('/api/v2/diag').then(function(x){
   var blob=new Blob([JSON.stringify(x,null,2)],{type:'application/json'}),a=document.createElement('a');
   a.href=URL.createObjectURL(blob);a.download='opensingbox-diag.json';document.body.appendChild(a);a.click();
   setTimeout(function(){URL.revokeObjectURL(a.href);if(a.parentNode)a.parentNode.removeChild(a)},1500);toast('诊断包已导出');
  }).catch(function(e){toast(e.message)});return}
 if(name==='tcp'||name==='real'){toast('测速中…');api('/api/latency','POST',{mode:name,tags:[]}).then(function(){toast('测速完成');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='connrefresh'||name==='logrefresh'){if(name==='logrefresh'&&S.tab.conn==='log'){paintLogs();return}renderConn();return}
 if(name==='chg'){chgModal(d.g||'',d.t||'');return}
 if(name==='chgset'){chgSetModal(d.g);return}
 if(name==='chgout'){api('/api/traffic','POST',{group:d.g,out:d.o}).then(function(r){closeModal();toast('已切换 '+d.g+(r&&r.warn?('（'+r.warn+'）'):''));refresh()}).catch(function(e){toast('失败：'+e.message)});return}
 if(name==='cexp'){S.cexp=(S.cexp===d.k?'':d.k);paintConns();return}
 if(name==='csub'){S.csub=d.s;paintConns();return}
 if(name==='pxy'){S.pxy=(S.pxy===d.g?'':d.g);renderProxy();return}
 if(name==='pxyset'){if(d.o==='manual'){toast('在下面节点里点一个，就钉在这个节点上');return}
  api('/api/traffic','POST',{group:d.g,out:d.o}).then(function(r){toast('已切换 '+d.g+(r&&r.warn?('（'+r.warn+'）'):''));refresh()}).catch(function(e){toast('失败：'+e.message)});return}
 if(name==='termopen'){openTermModal();return}
 if(name==='termadd'){TERM=termCollect();TERM.push({type:'ip',value:'',name:''});termPaint();return}
 if(name==='termdel'){TERM=termCollect();TERM.splice(Number(d.i),1);termPaint();return}
 if(name==='termsave'){var list=termCollect();saveUI({term_names:list},function(){toast('已保存 '+list.length+' 条映射');closeModal();api('/api/conns').then(function(x){S.conns=x.conns||[];paintConns()})});return}
 if(name==='closeconn'){api('/api/conns?id='+encodeURIComponent(d.id),'DELETE').then(function(){toast('已断开');api('/api/conns').then(function(x){S.conns=x.conns||[];paintConns()})}).catch(function(e){toast(e.message)});return}
 if(name==='shtoggle'){S.shop=!S.shop;renderSetting();return}
 if(name==='shnew'){shModal('');return}
 if(name==='shedit'){shModal(d.id);return}
 if(name==='shsave'){
  var picks=[];Array.prototype.forEach.call(document.querySelectorAll('#subform input,#modal input[data-sub]'),function(el){if(el.dataset.sub&&el.checked)picks.push(el.dataset.sub)});
  var nm=($('shname')?$('shname').value.trim():'');
  var id=d.id||'';
  api('/api/v2/subshare','POST',{action:id?'update':'create',id:id,name:nm,sources:picks}).then(function(){toast('已保存');closeModal();loadSubShares()}).catch(function(e){toast(e.message)});return}
 if(name==='shtoggle1'){api('/api/v2/subshare','POST',{action:'toggle',id:d.id}).then(function(){loadSubShares()}).catch(function(e){toast(e.message)});return}
 if(name==='shregen'){if(!confirm('换口令后旧地址立即失效，继续？'))return;api('/api/v2/subshare','POST',{action:'regen',id:d.id}).then(function(){toast('已换新口令');loadSubShares()}).catch(function(e){toast(e.message)});return}
 if(name==='shdel'){if(!confirm('删除这条分享？'))return;api('/api/v2/subshare','POST',{action:'del',id:d.id}).then(function(){toast('已删除');loadSubShares()}).catch(function(e){toast(e.message)});return}
 if(name==='shcopy'){shareCopy(d.link);return}
 if(name==='addsubopen'){S.subtab='sub';openAddSub();return}
 if(name==='subtab'){S.subtab=d.s;paintSubForm();return}
 if(name==='subaddmulti'){
  var raw=($('surls')?$('surls').value:'').split('\n').map(function(x){return x.trim()}).filter(Boolean);
  var nm2=($('sname')?$('sname').value.trim():'');
  if(!raw.length){toast('先填订阅链接');return}
  var step=function(i){
   if(i>=raw.length){toast('已添加 '+raw.length+' 条，开始合并…');closeModal();api('/api/subs','POST',{action:'merge'}).then(function(){toast('合并完成');refresh()}).catch(function(e){toast(e.message)});return}
   api('/api/subs','POST',{action:'add',url:raw[i],name:nm2?((raw.length>1?nm2+'-'+(i+1):nm2)):''}).then(function(){step(i+1)}).catch(function(e){toast('第 '+(i+1)+' 条失败：'+e.message);step(i+1)});
  };step(0);return}
 if(name==='nodeadd'){
  var txt=($('ntext')?$('ntext').value.trim():''),nn=($('nname')?$('nname').value.trim():'');
  if(!txt){toast('先粘贴节点');return}
  api('/api/subs','POST',{action:'links',text:txt,name:nn}).then(function(r){toast('导入 '+((r&&r.added)||0)+' 个节点'+(r&&r.warn?('（'+r.warn+'）'):''));closeModal();refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='subtest'){
  var tags=(S.nodes||[]).filter(function(n){return n.source===(d.id||d.name)}).map(function(n){return n.tag});
  var src=((S.subs&&S.subs.sources)||[]).filter(function(x){return x.id===d.id})[0]||{};
  var byName=(S.nodes||[]).filter(function(n){return n.source===src.name}).map(function(n){return n.tag});
  api('/api/latency','POST',{mode:'tcp',tags:byName.length?byName:tags}).then(function(){toast('测速完成');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='subupdate'){toast('重新拉取全部订阅…');api('/api/subs','POST',{action:'merge'}).then(function(){toast('已更新');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='subedit'){toast('订阅改名/改地址下一版做，现在删掉重加最快');return}
 if(name==='addsub'){var u=$('suburl').value.trim(),n=$('subname').value.trim();if(!u){toast('先填订阅链接');return}
  toast('拉取订阅…');api('/api/subs','POST',{action:'add',url:u,name:n}).then(function(){return api('/api/subs','POST',{action:'merge'})}).then(function(){toast('已合并');refresh();renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='srOpen'){S.subrule=!S.subrule;renderSetting();return}
 if(name==='srSave'){srSave();return}
 if(name==='srMove'){srMove(Number(d.i),Number(d.d));return}
 if(name==='srTog'){var r3=srDraft(),k3=d.k,i3=Number(d.i);if(r3[k3]&&r3[k3][i3]){r3[k3][i3].on=!r3[k3][i3].on;renderSetting()}return}
 if(name==='srDel'){var r4=srDraft(),k4=d.k,i4=Number(d.i);if(r4[k4]){r4[k4].splice(i4,1);renderSetting()}return}
 if(name==='srRenameAdd'){var r5=srDraft();r5.renames.push({from:'',to:'',on:true});renderSetting();return}
 if(name==='srRegionAdd'){var r6=srDraft();r6.regions.push({kw:'',label:'',on:true});renderSetting();return}
 if(name==='srRegionFill'){api('/api/subs/regions').then(function(d){var r7=srDraft();r7.regions=d.regions||[];renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='srReset'){if(!confirm('恢复成默认（加前缀、不改名、无地区词）？'))return;var r8={on:false,prefix:true,sep:'-',renames:[],regions:[],order:[]};S.subs.rule=r8;renderSetting();return}
 if(name==='merge'){toast('合并中…');api('/api/subs','POST',{action:'merge'}).then(function(){toast('已更新节点');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='toggleSub'){api('/api/subs','POST',{action:'toggle',id:d.id}).then(function(){return api('/api/subs')}).then(function(x){S.subs=x;renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='delSub'){if(!confirm('删除这条订阅源？'))return;api('/api/subs','POST',{action:'del',id:d.id}).then(function(){return api('/api/subs')}).then(function(x){S.subs=x;renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='saveLists'){var arr=function(id){return $(id).value.split('\n').map(function(s){return s.trim()}).filter(Boolean)};
  api('/api/settings','PUT',{lists:{direct_cidrs:arr('dcidr'),proxy_cidrs:arr('pcidr'),direct_domains:arr('ddom'),proxy_domains:arr('pdom')}}).then(function(){toast('已保存');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='dnssw'){var kk=d.k,p2={};p2[kk]=!((dnsD()||{})[kk]);dnsSave(p2,false);return}
 if(name==='srFlag'){var kx=d.k,r9=srDraft();r9[kx]=!r9[kx];if(kx==='on'&&r9.on&&!(r9.regions||[]).length){/* 首次开启给一份常用地区词 */}renderSetting();return}
 if(name==='dnsapply'){dnsSave({port:Number($('dnsPort').value||7853),hijack:$('dnsHijack').value==='1'},true);return}
 if(name==='dnscidr'){dnsSave({fake_cidr:($('dnsCidr')?$('dnsCidr').value.trim():'')},true);return}
 if(name==='dnspreset'){if(d.r==='cn'){dnsSave({dir_ups:[{proto:'udp',addr:'223.5.5.5'},{proto:'udp',addr:'119.29.29.29'}]},true)}else{dnsSave({proxy_ups:[{proto:'doh',addr:'https://1.1.1.1/dns-query'},{proto:'doh',addr:'https://dns.google/dns-query'}]},true)}return}
 if(name==='dnsupnew'){dnsUpModal(d.side||'direct',-1);return}
 if(name==='dnsupedit'){dnsUpModal(d.side,Number(d.i));return}
 if(name==='dnsupside'){
  DNSM.addr=$('dnsuAddr').value.trim();DNSM.proto=$('dnsuProto').value;DNSM.port=Number($('dnsuPort').value||0);
  dnsUpModal(d.s,-1);return}
 if(name==='dnsuport'){var pu=$('dnsuPort');var nv=Number(pu.value||0)+Number(d.d);if(nv<0)nv=0;pu.value=nv;return}
 if(name==='dnsutest'){
  var body={action:'up_test',up:{proto:$('dnsuProto').value,addr:$('dnsuAddr').value.trim(),port:Number($('dnsuPort').value||0)}};
  if($('dnsuMsg'))$('dnsuMsg').textContent='测试中…';
  dnsAct(body,function(r){if($('dnsuMsg'))$('dnsuMsg').textContent=r.ok?('可用 · '+r.ip+' · '+r.ms+' ms'):('不可用：'+(r.error||''))});return}
 if(name==='dnsusave'){
  var side=DNSM.side,idx=DNSM.idx,dd2=dnsD();
  var key=side==='proxy'?'proxy_ups':'dir_ups';
  var list=JSON.parse(JSON.stringify((side==='proxy'?dd2.proxy_ups:dd2.dir_ups)||[]));
  var item={proto:$('dnsuProto').value,addr:$('dnsuAddr').value.trim(),port:Number($('dnsuPort').value||0)};
  if(!item.addr){toast('先填上游地址');return}
  if(idx>=0){list[idx]=item}else{list.push(item)}
  var patch={};patch[key]=list;dnsSave(patch,true,function(){closeModal()});return}
 if(name==='dnsupdel'){
  var side3=d.side,i3=Number(d.i),dd3=dnsD(),key3=side3==='proxy'?'proxy_ups':'dir_ups';
  var l3=JSON.parse(JSON.stringify((side3==='proxy'?dd3.proxy_ups:dd3.dir_ups)||[]));
  if(!confirm('删除这条 DNS 上游？'))return;
  l3.splice(i3,1);var p3={};p3[key3]=l3;dnsSave(p3,true);return}
 if(name==='dnsuptest'){
  var dd4=dnsD(),arr4=(d.side==='proxy'?dd4.proxy_ups:dd4.dir_ups)||[],u4=arr4[Number(d.i)];
  if(!u4)return;
  var box=$('upt_'+d.side+'_'+d.i);if(box)box.textContent='…';
  dnsAct({action:'up_test',up:u4},function(r){var b=$('upt_'+d.side+'_'+d.i);if(b)b.textContent=r.ok?('✓ '+r.ms+' ms'):'✗';
   toast(r.ok?('可用 · '+r.ip+' · '+r.ms+' ms'):('不可用：'+(r.error||'')))});return}
 if(name==='dnsrulenew'){dnsRuleModal('');return}
 if(name==='dnsruleedit'){dnsRuleModal(d.id);return}
 if(name==='dnsrmatch'){DNSM.match=d.m;dnsRuleModal(DNSM.rid);return}
 if(name==='dnsrupadd'){DNSM.ups=dnsRuleUpsRaw().concat([{proto:'udp',addr:'',port:0}]);if($('dnsrUps'))$('dnsrUps').innerHTML=dnsRuleUpRows();return}
 if(name==='dnsrupdel'){var cc0=dnsRuleUpsRaw();cc0.splice(Number(d.i),1);DNSM.ups=cc0.length?cc0:[{proto:'udp',addr:'',port:0}];if($('dnsrUps'))$('dnsrUps').innerHTML=dnsRuleUpRows();return}
 if(name==='dnsrsave'){
  var col=dnsRuleCollect();if(!col.values.length){toast('先填域名');return}
  if(!col.ups.length){toast('至少填一个上游 DNS');return}
  var dd5=dnsD(),rs=JSON.parse(JSON.stringify(dd5.rules||[])),rid=d.id||'';var note=$('dnsrNote')?$('dnsrNote').value.trim():'';
  if(rid){rs=rs.filter(function(x){return x.id!==rid})}
  rs.push({id:rid,match:DNSM.match,values:col.values,ups:col.ups,note:note,on:true});
  dnsSave({rules:rs,rules_on:true},true,function(){closeModal()});return}
 if(name==='dnsruledel'){
  if(!confirm('删除这条指定域名规则？'))return;
  var dd6=dnsD(),rs6=(dd6.rules||[]).filter(function(x){return x.id!==d.id});
  dnsSave({rules:rs6},true);return}
 if(name==='dnsrwnew'){dnsRwModal(-1);return}
 if(name==='dnsrwedit'){dnsRwModal(Number(d.i));return}
 if(name==='dnsrwmode'){DNSM.to=$('dnsrwTo').value;DNSM.from=$('dnsrwFrom').value;DNSM.rwmode=d.m;dnsRwModal(DNSM.rwi);
  if($('dnsrwTo'))$('dnsrwTo').value=DNSM.to;if($('dnsrwFrom'))$('dnsrwFrom').value=DNSM.from;return}
 if(name==='dnsrwsave'){
  var from=$('dnsrwFrom').value.trim(),to=$('dnsrwTo').value.trim();
  if(!from||!to){toast('域名和目标都要填');return}
  var dd7=dnsD(),rw=JSON.parse(JSON.stringify(dd7.rewrites||[])),i7=Number(d.i);
  var it={from:from,to:to,mode:DNSM.rwmode,on:true};
  if(i7>=0){rw[i7]=it}else{rw.push(it)}
  dnsSave({rewrites:rw,rewrites_on:true},true,function(){closeModal()});return}
 if(name==='dnsrwdel'){
  if(!confirm('删除这条重写规则？'))return;
  var dd8=dnsD(),rw8=JSON.parse(JSON.stringify(dd8.rewrites||[]));rw8.splice(Number(d.i),1);
  dnsSave({rewrites:rw8},true);return}
 if(name==='dnsfltnew'){dnsFltModal('');return}
 if(name==='dnsfltedit'){dnsFltModal(d.id);return}
 if(name==='dnsfsave'){
  var fn=$('dnsfName').value.trim(),fu=$('dnsfUrl').value.trim();
  if(!fu){toast('先填名单网址');return}
  dnsAct({action:'filter_fetch',id:d.id||'',url:fu,name:fn},function(r){
   if(!r.ok){toast('下载失败：'+(r.error||''));return}
   toast('已下载 '+(r.filter&&r.filter.count||0)+' 条');closeModal();loadV2DNS();});return}
 if(name==='dnsfltfetch'){
  var ft=((dnsD().filters||[]).filter(function(x){return x.id===d.id})[0])||{};
  toast('正在下载名单…');dnsAct({action:'filter_fetch',id:d.id,url:ft.url,name:ft.name},function(r){
   if(!r.ok){toast('下载失败：'+(r.error||''));return}toast('已更新 '+(r.filter&&r.filter.count||0)+' 条');loadV2DNS();});return}
 if(name==='dnsfltprev'){
  dnsAct({action:'filter_preview',id:d.id,limit:60},function(r){
   if(!r.ok){toast(r.error||'没有本地文件');return}
   openModal('<h3>名单预览<span class="r"><button class="sm" data-act="closemodal">✕</button></span></h3><div class="mini mono" style="max-height:60vh;overflow:auto;white-space:pre-wrap">'+esc((r.lines||[]).join('\n'))+'</div>');});return}
 if(name==='dnsfltdel'){
  if(!confirm('删除这份过滤名单？本地文件会一起清掉吗？不会，仅从配置移除。'))return;
  var dd9=dnsD(),fl9=(dd9.filters||[]).filter(function(x){return x.id!==d.id});
  dnsSave({filters:fl9},true);return}
 if(name==='dnsfltauto'){dnsSave({filter_days:Number($('dnsFdays').value||1),filter_time:$('dnsFtime').value.trim()},false);return}
 if(name==='dnsallowopen'){S.dnsAllow=!S.dnsAllow;renderSetting();return}
 if(name==='dnsallowadd'){
  var av=($('dnsAllowIn')?$('dnsAllowIn').value.trim():'');if(!av)return;
  var dd10=dnsD(),al=(dd10.allow||[]).slice();if(al.indexOf(av)<0)al.push(av);
  dnsSave({allow:al},true);return}
 if(name==='dnsallowdel'){
  var dd11=dnsD(),al2=(dd11.allow||[]).slice();al2.splice(Number(d.i),1);
  dnsSave({allow:al2},true);return}
 if(name==='dnsqrefresh'){dnsqSearch();return}
 if(name==='dnsqpage'){dnsqPage(d.p);return}
 if(name==='saveName'){api('/api/settings','PUT',{panel_name:$('pname').value.trim()}).then(function(){toast('已保存');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='savePort'){api('/api/settings','PUT',{panel_port:Number($('pport').value)}).then(function(r){toast('端口已改，可能需要重启面板服务：'+(r&&r.message||''))}).catch(function(e){toast(e.message)});return}
 if(name==='savePwd'){api('/api/password','POST',{new:$('pwd').value}).then(function(){toast('密码已修改');$('pwd').value=''}).catch(function(e){toast(e.message)});return}
 if(name==='saveV2'){saveV2();return}
 if(name==='radius'){var b=$('radiusVal');var v=Number(b.textContent||16)+Number(d||0);v=Math.max(4,Math.min(40,v));b.textContent=v;
  api('/api/v2/settings','PUT',{ui:{radius:v}}).then(function(x){S.v2=S.v2||{};S.v2.ui=x.ui;document.documentElement.style.setProperty('--rad',v+'px')}).catch(function(e){toast(e.message)});return}
 if(name==='portmode'){var pm=d.m||'black';api('/api/v2/settings','PUT',{ui:{port_mode:pm}}).then(function(){toast('已切换为'+(pm==='black'?'黑名单':'白名单'));renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='pickimport'){$('impfile').click();return}
 if(name==='saveTun'){api('/api/settings','PUT',{tun:{address:$('tunaddr').value.trim(),stack:$('tunstack').value,mtu:Number($('tunmtu').value||0)}}).then(function(){toast('TUN 参数已应用');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='updgeo'){toast('Geo 数据随内核更新一起拉取，正在更新内核…');api('/api/update','POST',{core:true,force:true}).then(function(){toast('内核与 Geo 数据已更新');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='setglobal'){
  var v=d.v||($('outNode')?$('outNode').value:($('outSel')?$('outSel').value:''));
  if(v==='manual'){toast('先在下面选一个节点再应用');return}
  if(!v){toast('没取到出口');return}
  api('/api/nodes/select','POST',{tag:v}).then(function(){toast('默认出口已切换');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='goroute'){S.tab.set='route';renderSetting();return}
 if(name==='allfollow'){
  var gl=(S.groups||[]).map(function(g){return g.name});
  var step=function(i){
   if(i>=gl.length){toast('已全部跟随默认出口');refresh();return}
   api('/api/traffic','POST',{group:gl[i],out:'follow'}).then(function(){step(i+1)}).catch(function(e){toast(gl[i]+'：'+e.message);step(i+1)});
  };if(!gl.length){toast('没有分流类别');return}step(0);return}
 if(name==='siteadd'){
  var u0=v2ui(),arr=(u0.sites||[]).slice();
  arr.push({key:'site'+(arr.length+1),name:'自定义站点',url:'https://'});
  api('/api/v2/settings','PUT',{ui:{sites:arr}}).then(function(d){S.v2=d;toast('已添加站点');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='sitedel'){
  var u1=v2ui(),arr2=(u1.sites||[]).slice(),ix=Number(d.i);
  if(arr2.length<=1){toast('至少留一个站点');return}
  arr2.splice(ix,1);
  api('/api/v2/settings','PUT',{ui:{sites:arr2}}).then(function(x){S.v2=x;toast('已删除');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='devnew'){loadSettings();setTimeout(function(){devModal('')},120);return}
 if(name==='devedit'){devModal(d.cidr);return}
 if(name==='devdel'){devDel(d.cidr);return}
 if(name==='dvmode'){d.mode=d.m;var b=document.querySelectorAll('[data-act=dvmode]');Array.prototype.forEach.call(b,function(x){x.className='sm'+(x.dataset.m===d.m?' pri':'')});var sv=document.querySelector('[data-act=devsave]');if(sv)sv.dataset.mode=d.m;return}
 if(name==='devsave'){devSave(el);return}
 if(name==='updchkforce'){toast('检查中…');loadUpd(true);return}
 if(name==='updkernel'){
  var k=d.k||'singbox';
  if(!confirm('从官方 Release 更新 '+k+' 并重启内核？'))return;
  toast('正在更新 '+k+'…');
  api('/api/update','POST',{core:true,core_name:k,force:true}).then(function(r){
   var ls=(r&&r.logs)||[];toast(k+' 更新完成'+(ls.length?('：'+String(ls[ls.length-1])):''));
   loadUpd();refresh();
  }).catch(function(e){toast('更新失败：'+e.message)});return}
 if(name==='updpanel'){
  if(!confirm('更新面板会替换当前二进制并重启面板服务，继续？'))return;
  toast('更新面板中…');
  api('/api/update','POST',{panel:true,force:true}).then(function(){toast('面板已更新，正在重启');loadUpd()}).catch(function(e){toast('失败：'+e.message)});return}
 if(name==='unlock'){toast('当前没有启用解锁匹配的分流，先到「目标分流」开启');return}
 if(name==='strat'){openStrat();return}
 if(name==='scorefilter'){S.scoreFilter=d.sub||'';renderScore();return}
 if(name==='scoreset'){S.tab.set='core';setPage('setting');return}
 if(name==='goscore'){S.score=null;setPage('score');return}
 if(name==='scorehealth'||name==='scorehealthall'){
  var all=name==='scorehealthall';
  toast(all?'健康检测全部节点，节点多时较慢…':'健康检测优选池…');
  api('/api/v2/score','POST',{action:'health',all:all}).then(function(r){
   S.score=r;var x=(r&&r.run)||{};
   toast('检测完成：成功 '+(x.ok||0)+'，失败 '+(x.fail||0)+(x.error?'（'+x.error+'）':''));
   if(S.page==='score')renderScore();
  }).catch(function(e){toast('检测失败：'+e.message)});
  return}
 if(name==='scorebw'){
  toast('带宽测速中，别同时跑别的测速…');
  api('/api/v2/score','POST',{action:'bandwidth'}).then(function(r){
   S.score=r;var x=(r&&r.run)||{};
   toast('带宽测速完成：成功 '+(x.ok||0)+'，失败 '+(x.fail||0)+(x.error?'（'+x.error+'）':''));
   if(S.page==='score')renderScore();
  }).catch(function(e){toast('带宽测速失败：'+e.message)});
  return}
 if(name==='scorereset'){
  if(!confirm('清空所有节点的健康历史？测速结果（latency.json）不受影响。'))return;
  api('/api/v2/score','POST',{action:'reset'}).then(function(r){S.score=r;toast('已清空健康历史');if(S.page==='score')renderScore()}).catch(function(e){toast(e.message)});
  return}
 if(name==='chainnew'){openChainModal();return}
 if(name==='chainedit'){openChainModal(d.id);return}
 if(name==='chainsave'){
  var cb={action:(d.id?'update':'add'),name:(($('chname')||{}).value||'').trim(),front:(($('chfront')||{}).value||''),back:(($('chback')||{}).value||''),note:(($('chnote')||{}).value||'').trim()};
  if(d.id)cb.id=d.id;
  toast('保存链路…');
  api('/api/v2/chain','POST',cb).then(function(r){S.chain=r;closeModal();toast('已保存'+(r&&r.warn?('：'+r.warn):''));renderSetting()}).catch(function(e){toast('保存失败：'+e.message)});
  return}
 if(name==='chaintoggle'){api('/api/v2/chain','POST',{action:'toggle',id:d.id}).then(function(r){S.chain=r;toast('已切换');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='chainremove'){if(!confirm('删除链路「'+(d.name||'')+'」？用它的分流和默认出口会退回自动优选。'))return;
  api('/api/v2/chain','POST',{action:'remove',id:d.id}).then(function(r){S.chain=r;toast('已删除');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='sharesave'){
  var son=$('shOn'),sau=$('shAuth');
  var sb={on:!!(son&&son.classList.contains('on')),port:Number(($('shPort')||{}).value||7891),auth:!!(sau&&sau.classList.contains('on')),user:(($('shUser')||{}).value||'').trim(),pass:(($('shPass')||{}).value||'').trim()};
  toast('保存并重启内核…');
  api('/api/v2/share','POST',sb).then(function(r){S.share=r;toast('已保存'+(r&&r.warn?('：'+r.warn):''));renderSetting()}).catch(function(e){toast('保存失败：'+e.message)});
  return}
 if(name==='sharegen'){api('/api/v2/share','POST',{regen:true,auth:true}).then(function(r){S.share=r;toast('已生成新密码');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='sharecopy'){shareCopy(d.v);return}
 if(name==='sharedev'){shareDevices();return}
 if(name==='closemodal'){closeModal();return}
 if(name==='keycreate'){
  var kn=$('kname'),nm=kn?kn.value.trim():'';
  if(!nm){toast('先给这把 Key 起个名字');return}
  if(!KM.read.length&&!KM.write.length){toast('至少勾一个模块权限');return}
  toast('生成中…');
  api('/api/v2/apikeys','POST',{action:'create',name:nm,group:KM.group,days:KM.days,read:KM.read,write:KM.write}).then(function(r){
   S.api=r;showToken(r.token||'');
   api('/api/v2/audit?page=1&size=10').then(function(a){S.audit=a;if(S.page==='setting'&&S.tab.set==='api')renderSetting()}).catch(function(){});
  }).catch(function(e){toast('生成失败：'+e.message)});
  return}
 if(name==='keynew'){keyModal(d.group||'');return}
 if(name==='kmdays'){KM.days=Number(d.d||0);var nm2=$('kname')?$('kname').value:'';keyModalPaint();if($('kname'))$('kname').value=nm2;return}
 if(name==='kmall'){kmAll(d.m,d.v);return}
 if(name==='grpnew'){grpModal();return}
 if(name==='grpsave'){
  var gn=$('gname'),gd=$('gdesc');
  var lab=gn?gn.value.trim():'';
  if(!lab){toast('先给权限组起个名字');return}
  if(!KM.read.length&&!KM.write.length){toast('至少勾一个模块');return}
  api('/api/v2/apikeys','POST',{action:'group_add',label:lab,desc_text:gd?gd.value.trim():'',read:KM.read,write:KM.write}).then(function(r){S.api=r;closeModal();toast('权限组已建');renderSetting()}).catch(function(e){toast('保存失败：'+e.message)});
  return}
 if(name==='grpdel'){if(!confirm('删除权限组「'+(d.label||'')+'」？'))return;
  api('/api/v2/apikeys','POST',{action:'group_del',id:d.id}).then(function(r){S.api=r;toast('已删除');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='agenthelp'){agentHelpModal();return}
 if(name==='apicopy'){shareCopy(d.v||'');return}
 if(name==='keycopy'){
  var tb=$('tokbox');if(!tb)return;
  var txt=tb.textContent||'';
  if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(txt).then(function(){toast('已复制')},function(){toast('复制失败，手动选中吧')})}
  else{var rg=document.createRange();rg.selectNodeContents(tb);var sel=window.getSelection();sel.removeAllRanges();sel.addRange(rg);toast('已选中，按 Ctrl+C 复制')}
  return}
 if(name==='dnsqrecover'){dnsqRecover();return}
 if(name==='keyreveal'){keyReveal(d.id,d.name);return}
 if(name==='keyhide'){keyHide(d.id);return}
 if(name==='keycp'){keyCopy(d.id);return}
 if(name==='keyregen'){
  if(!confirm('重发后旧密钥立刻失效，用到它的脚本要换成新的。继续？'))return;
  api('/api/v2/apikeys','POST',{action:'regen',id:d.id}).then(function(r){
   S.api=r;toast('已重发');renderSetting();tokenModal(r.token||'')
  }).catch(function(e){toast(e.message)});return}
 if(name==='keytoggle'){api('/api/v2/apikeys','POST',{action:'toggle',id:d.id}).then(function(r){S.api=r;toast('已切换');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='keydel'){if(!confirm('删除这把 API Key？用它的脚本会立刻失效。'))return;
  api('/api/v2/apikeys','POST',{action:'remove',id:d.id}).then(function(r){S.api=r;toast('已删除');renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='auditsearch'){var ae=$('aq');setAudit('q',ae?ae.value.trim():'');return}
 if(name==='auditrefresh'){loadAPI();return}
 if(name==='auditpage'){setAudit('page',d.p);return}
 if(name==='omove'){var kk=d.k==='o'?'order':'rule';var arr=kk==='order'?stratOrder():stratRule();var i=Number(d.i),j=i+Number(d.d);
  if(j<0||j>=arr.length)return;var tmp=arr[i];arr[i]=arr[j];arr[j]=tmp;
  S.strat=S.strat||{};
  if(kk==='order'){S.strat.order=arr}else{S.strat.rule=arr}
  paintOrderLists();return}
 if(name==='stwidth'){var we=$('stW');if(we)we.value=d.v;return}
 if(name==='savestrat'){var soi=$('stSort'),gw=$('stGroup'),ww=$('stW');if(!soi)return;
  var body={sort:soi.value,group_by_sub:!!(gw&&gw.classList.contains('on')),card_width:Number(ww.value||155),order:stratOrder(),rule_order:stratRule()};
  api('/api/traffic/prefs','POST',body).then(function(r){S.strat={strategy:r.strategy||body,order:body.order,rule:body.rule_order};closeModal();toast('策略设置已保存'+(r&&r.warn?'：'+r.warn:''));refresh()}).catch(function(e){toast('保存失败：'+e.message)});return}
 if(name==='goPwd'){S.tab.set='panel';var w=document.querySelector('[data-tk="set"][data-tab="panel"]');if(w)w.click();setTimeout(function(){var e=$('pwd');if(e)e.focus()},200);return}
 if(name==='core'){toast('切换内核…');api('/api/settings','PUT',{core:d.core}).then(function(){return api('/api/core/restart','POST',{})}).then(function(){toast('已切换并重启');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='updcheck'){api('/api/update?force=1').then(function(d){
   var h='面板 v'+esc(d.panel_version||'')+' → 最新 '+esc(d.latest||'未取到');
   if(d.error)h+='<br><span style="color:var(--y)">'+esc(d.error)+'</span>';
   h+='<br>sing-box '+esc((d.singbox||{}).installed||'?')+' → '+esc((d.singbox||{}).target||'')+' · mihomo '+esc((d.mihomo||{}).installed||'?')+' → '+esc((d.mihomo||{}).target||'');
   h+='<br>'+(d.panel_has_update?'<span class="badge y">面板有新版</span> ':'')+(d.core_has_update?'<span class="badge y">内核有新版</span>':'内核已最新');
   $('updbox').innerHTML=h;
  }).catch(function(e){$('updbox').textContent=e.message});return}
 if(name==='updpanel'||name==='updcore'||name==='updall'){
  var body={panel:(name!=='updcore'),core:(name!=='updpanel'),force:true};
  toast('更新中，稍等…');
  api('/api/update','POST',body).then(function(r){var ls=(r&&r.logs)||[];var last=ls.length?String(ls[ls.length-1]):'';toast('更新完成'+(last?'：'+last:''))}).catch(function(e){toast('更新失败：'+e.message)});return}
}

/* ---------------- 启动 ---------------- */
loadV2();
setTimeout(function(){applyTheme();applyLang();if(v2ui().rail_open===false)document.body.classList.add('rail-min')},60);
if(window.matchMedia){try{window.matchMedia('(prefers-color-scheme: light)').addEventListener('change',function(){if(themeNow()==='auto')applyTheme()})}catch(e){}}
refresh();
setInterval(function(){
 api('/api/overview').then(function(d){
  S.ov=d;S.overview=d;paintLive();
  if(S.page==='overview'){
   var ae=document.activeElement;
   if(!ae||!ae.closest||!ae.closest('#usageCard'))paintUsage();
  }
 }).catch(function(){});
},5000);
setInterval(function(){if(S.page==='overview'){S.scoreAt=0;loadScoreBlock()}},120000);
setInterval(function(){if(S.page==='overview'&&(!S.probes||!S.probes.length))api('/api/probes').then(function(d){S.probes=(d&&d.items)||[];paintSites()}).catch(function(){})},30000);
</script></body></html>
`
