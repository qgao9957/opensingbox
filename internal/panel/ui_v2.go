package panel

// adminPageV2 是新版面板（复刻 Open-Box 布局）：左侧图标导航 + 概览/代理/连接/设置。
// 旧版单页面仍然保留在 /admin/classic。
const adminPageV2 = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>{{NAME}} · 面板</title>
<style>
:root{--bg:#0d151f;--rail:#101a26;--card:#16202c;--card2:#1b2634;--line:#25313f;--txt:#e9eff7;--mut:#8b9db4;--g:#34d18c;--y:#f2b53c;--r:#f2616a;--blue:#4aa8ff;--vio:#a78bfa}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}
html,body{margin:0;background:var(--bg);color:var(--txt);font:14px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif}
a{color:var(--blue);text-decoration:none}
#app{display:flex;min-height:100vh}
.rail{width:88px;flex:0 0 88px;background:var(--rail);border-right:1px solid var(--line);display:flex;flex-direction:column;align-items:center;padding:14px 0;gap:6px;position:sticky;top:0;height:100vh}
.logo{width:44px;height:44px;border-radius:12px;background:linear-gradient(160deg,#1f8f63,#34d18c);display:flex;align-items:center;justify-content:center;font-weight:800;font-size:15px;color:#06231a;margin-bottom:8px}
.nav{width:70px;padding:9px 0 7px;border-radius:12px;display:flex;flex-direction:column;align-items:center;gap:3px;color:var(--mut);cursor:pointer;font-size:11px;border:0;background:none;font-family:inherit}
.nav .ico{font-size:17px;line-height:1}
.nav.on{background:#1d2b3c;color:#fff}
.rail .foot{margin-top:auto;display:flex;flex-direction:column;align-items:center;gap:6px;font-size:10px;color:var(--mut);padding-bottom:4px}
.dotlive{width:8px;height:8px;border-radius:50%;background:var(--g);box-shadow:0 0 8px var(--g)}
.dotlive.off{background:var(--r);box-shadow:0 0 8px var(--r)}
main{flex:1;min-width:0;padding:14px 16px 70px}
.top{display:flex;align-items:center;gap:10px;margin-bottom:12px;flex-wrap:wrap}
.top h1{font-size:17px;margin:0;font-weight:600}
.pill{font-size:11px;color:var(--mut);border:1px solid var(--line);border-radius:999px;padding:2px 9px}
.pill b{color:var(--txt);font-weight:600}
.spacer{flex:1}
.card{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:14px}
.card h3{margin:0 0 10px;font-size:14px;font-weight:600;display:flex;align-items:center;gap:8px;white-space:nowrap;overflow:hidden}
.card h3 .r{flex:0 0 auto}
.card h3 .badge{white-space:nowrap}
.card h3 .r{margin-left:auto;font-weight:400;font-size:12px;color:var(--mut);display:flex;gap:8px;align-items:center}
.grid{display:grid;gap:12px}
.g2{grid-template-columns:repeat(2,minmax(0,1fr))}
.g3{grid-template-columns:repeat(3,minmax(0,1fr))}
.g4{grid-template-columns:repeat(4,minmax(0,1fr))}
@media(max-width:820px){.g2,.g3,.g4{grid-template-columns:1fr}}
.num{font-size:24px;font-weight:700;letter-spacing:.5px}
.num small{font-size:12px;color:var(--mut);font-weight:400;margin-left:3px}
.kv{display:flex;justify-content:space-between;font-size:12px;color:var(--mut);padding:3px 0}
.kv b{color:var(--txt);font-weight:600}
.bar{height:6px;border-radius:99px;background:#22303f;overflow:hidden;margin-top:6px}
.bar i{display:block;height:100%;border-radius:99px;background:var(--g)}
.bar i.y{background:var(--y)}.bar i.r{background:var(--r)}.bar i.b{background:var(--blue)}
.tabs{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:12px}
.tab{border:1px solid var(--line);background:var(--card);color:var(--mut);border-radius:999px;padding:6px 14px;font-size:12.5px;cursor:pointer;font-family:inherit}
.tab.on{background:#1f3b30;border-color:#2f6a53;color:#7ff0bd}
.row{display:flex;align-items:center;gap:10px;padding:10px 12px;border:1px solid var(--line);border-radius:12px;background:var(--card2);margin-bottom:8px;flex-wrap:wrap}
.row .name{font-weight:600}
.row .sub{font-size:11.5px;color:var(--mut)}
.row .right{margin-left:auto;display:flex;gap:8px;align-items:center;flex-wrap:wrap}
select,input,button,textarea{font-family:inherit;font-size:12.5px}
select,input[type=text],input[type=password],input[type=number],textarea{background:#111b26;border:1px solid var(--line);color:var(--txt);border-radius:8px;padding:6px 8px;outline:none}
select:focus,input:focus,textarea:focus{border-color:#2f6a53}
button{background:#1e2b3b;border:1px solid var(--line);color:var(--txt);border-radius:8px;padding:6px 11px;cursor:pointer}
button:hover{border-color:#3a4d63}
button.pri{background:#1f7a58;border-color:#2b9b70;color:#eafff5}
button.ghost{background:none}
button.sm{padding:4px 8px;font-size:11.5px}
.dots{display:flex;flex-wrap:wrap;gap:4px;margin-top:8px}
.dot{width:11px;height:11px;border-radius:50%;background:#2b3949;display:inline-block}
.dot.g{background:#2fcb87}.dot.y{background:#e8ab34}.dot.r{background:#e35a63}.dot.w{background:#7dd3fc}
.mini{font-size:11.5px;color:var(--mut)}
.badge{font-size:11px;padding:1px 7px;border-radius:999px;background:#1e2b3b;color:var(--mut);border:1px solid var(--line)}
.badge.g{color:#7ff0bd;border-color:#2f6a53;background:#16291f}
.badge.y{color:#ffd68a;border-color:#6b5525;background:#2a2315}
.badge.r{color:#ffb3b8;border-color:#6b2b30;background:#2a1719}
table{width:100%;border-collapse:collapse;font-size:12.5px}
th,td{text-align:left;padding:7px 6px;border-bottom:1px solid #1e2937;vertical-align:middle}
th{color:var(--mut);font-weight:500;font-size:11.5px}
td.r,th.r{text-align:right}
.mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px}
pre{background:#0f1822;border:1px solid var(--line);border-radius:10px;padding:10px;overflow:auto;font-size:11.5px;max-height:420px;margin:0}
.toast{position:fixed;left:50%;bottom:26px;transform:translateX(-50%);background:#1d2b3c;border:1px solid #34506b;color:#dbe9f8;padding:9px 16px;border-radius:999px;font-size:12.5px;z-index:99;opacity:0;transition:.2s;pointer-events:none}
.toast.on{opacity:1}
.hr{height:1px;background:var(--line);margin:12px 0}
.switch{position:relative;width:38px;height:21px;border-radius:99px;background:#2a3949;border:0;cursor:pointer}
.switch.on{background:#2b9b70}
.switch i{position:absolute;top:2px;left:2px;width:17px;height:17px;border-radius:50%;background:#fff;transition:.15s}
.switch.on i{left:19px}
.sect{font-size:12px;color:var(--mut);margin:14px 0 8px;letter-spacing:.3px}
.flex{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
.empty{color:var(--mut);font-size:12.5px;padding:14px 0;text-align:center}
.mini-dot{width:7px;height:7px;border-radius:50%;display:inline-block;margin-right:4px}
.modal{position:fixed;inset:0;background:rgba(5,10,16,.68);display:none;align-items:center;justify-content:center;z-index:120;padding:16px}
.modal.on{display:flex}
.mbox{background:var(--card);border:1px solid var(--line);border-radius:16px;width:100%;max-width:640px;max-height:86vh;overflow:auto;padding:16px}
.oitem{display:flex;align-items:center;gap:6px;padding:5px 8px;border:1px solid var(--line);border-radius:9px;background:var(--card2);margin-bottom:6px;font-size:12.5px}
.oitem span{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
</style></head><body>
<div id="app">
<aside class="rail">
  <div class="logo">OB</div>
  <button class="nav" data-page="overview"><span class="ico">◎</span>概览</button>
  <button class="nav" data-page="proxy"><span class="ico">🌐</span>代理</button>
  <button class="nav" data-page="score"><span class="ico">★</span>评分</button>
  <button class="nav" data-page="conn"><span class="ico">⇄</span>连接</button>
  <button class="nav" data-page="setting"><span class="ico">⚙</span>设置</button>
  <div class="foot"><span id="livedot" class="dotlive"></span><span id="livever">-</span><a href="/admin/classic">经典版</a></div>
</aside>
<main>
  <div class="top"><h1 id="title">概览</h1><span class="pill" id="pillCore">-</span><span class="pill" id="pillMode">-</span><div class="spacer"></div><div class="flex" id="topActions"></div></div>
  <div id="view"><div class="empty">加载中…</div></div>
</main>
</div>
<div class="modal" id="modal"><div class="mbox" id="mbox"></div></div>
<div class="toast" id="toast"></div>
<script>
var S={page:'overview',tab:{proxy:'policy',conn:'conn',set:'sub'},status:{},nodes:[],groups:[],subGroups:[],subs:{},settings:{},overview:{},probes:[],conns:[],timer:null,connGroup:'none',filter:'',logText:'',strat:null,score:null,scoreFilter:'',scoreSort:'score',api:null,audit:null,apiAt:0,apiQ:'',apiType:'',apiGroup:'',apiPage:1,chain:null,share:null};
function $(id){return document.getElementById(id)}
function esc(s){return String(s==null?'':s).replace(/[&<>"']/g,function(c){return {'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]})}
function toast(m){var t=$('toast');t.textContent=m;t.className='toast on';setTimeout(function(){t.className='toast'},2200)}
function api(path,method,body){var o={credentials:'same-origin'};if(method){o.method=method}if(body!==undefined){o.headers={'Content-Type':'application/json'};o.body=JSON.stringify(body)}
 return fetch(path,o).then(function(r){return r.text().then(function(t){var d=null;try{d=JSON.parse(t)}catch(e){d=null}
  if(!r.ok){var msg=(d&&d.error)||('HTTP '+r.status);throw new Error(msg)}
  return d===null?t:d})})}
function fb(n){n=Number(n||0);if(n<1024)return n+' B';var u=['KB','MB','GB','TB'],i=-1;do{n/=1024;i++}while(n>=1024&&i<3);return n.toFixed(n>=100?0:(n>=10?1:2))+' '+u[i]}
function fdur(s){s=Number(s||0);var d=Math.floor(s/86400),h=Math.floor(s%86400/3600),m=Math.floor(s%3600/60);if(d>0)return d+'天'+h+'小时';if(h>0)return h+'小时'+m+'分';return m+'分钟'}
function fago(ts){if(!ts)return '从没测过';if(typeof ts==='string'){var d=new Date(String(ts).replace(' ','T'));if(isNaN(d.getTime()))return ts;ts=d.getTime()}
 var s=Math.floor((Date.now()-ts)/1000);if(s<60)return '刚刚';if(s<3600)return Math.floor(s/60)+'分钟前';if(s<86400)return Math.floor(s/3600)+'小时前';return Math.floor(s/86400)+'天前'}
function eff(n){var r=Number(n.real||0),t=Number(n.tcp||0);if(r>0)return r;if(t>0)return t;return 0}
function dcls(ms){if(!ms)return '';if(ms<=150)return 'g';if(ms<=400)return 'y';return 'r'}
function dotCls(ms,usable){if(ms)return dcls(ms);if(usable===false)return 'r';return ''}

/* ---------------- 导航 ---------------- */
function setPage(p){S.page=p;document.querySelectorAll('.nav').forEach(function(b){b.className='nav'+(b.dataset.page===p?' on':'')});render()}
function setTab(k,v){S.tab[k]=v;render()}
document.addEventListener('click',function(e){
 var n=e.target.closest('.nav');if(n){setPage(n.dataset.page);return}
 var t=e.target.closest('[data-tab]');if(t){setTab(t.dataset.tk,t.dataset.tab);return}
 var a=e.target.closest('[data-act]');if(a){act(a.dataset.act,a.dataset, a);return}
});
document.addEventListener('change',function(e){
 var el=e.target;
 if(el.dataset && el.dataset.sel==='global'){selectNode(el.value)}
});

/* ---------------- 加载 ---------------- */
function refresh(){
 return Promise.all([api('/api/status'),api('/api/nodes'),api('/api/subs').catch(function(){return {}})]).then(function(r){
  S.status=r[0]||{};S.nodes=(r[1]&&r[1].nodes)||[];S.groups=(r[1]&&r[1].groups)||S.status.groups||[];S.subs=r[2]||{};
  $('pillCore').innerHTML='内核 <b>'+esc(S.status.core||'-')+'</b>'+(S.status.running?' 运行中':' 已停止');
  $('pillMode').innerHTML='模式 <b>'+esc(S.status.mode_label||S.status.mode||'-')+'</b>';
  $('livever').textContent='v'+(S.status.version||'dev');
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
 renderSetting();
}
function loadSubGroups(){return api('/api/groups').then(function(d){S.subGroups=(d&&d.groups)||[]})}

/* ---------------- 概览 ---------------- */
function renderOverview(){
 $('title').textContent='概览';
 $('topActions').innerHTML='<button data-act="probe">网络探测</button><button data-act="restart">重启内核</button>';
 var v=$('view');
 api('/api/overview').then(function(ov){S.overview=ov||{};paintOverview()}).catch(function(e){v.innerHTML='<div class="empty">'+esc(e.message)+'</div>'});
 loadSubGroups().then(paintOverview).catch(function(){});
 api('/api/probes').then(function(d){S.probes=(d&&d.items)||[];if(S.page==='overview')paintOverview()}).catch(function(){});
 api('/api/conns').then(function(d){S.conns=(d&&d.conns)||[];if(S.page==='overview')paintOverview()}).catch(function(){});
 paintOverview();
}
function paintOverview(){
 if(S.page!=='overview')return;
 var v=$('view'),ov=S.overview||{},cpu=ov.cpu||{},mem=ov.mem||{},tr=ov.traffic||{},cn=ov.conn||{};
 var pct=Math.round(cpu.pct||0);
 var memTotal=mem.total||0,memUsed=mem.used||0,memFree=mem.free||0,coreMem=mem.core||0;
 var h=ov.uptime||0;
 var html='<div class="grid g2">';
 html+='<div class="card"><h3>硬件负载<span class="r">'+(ov.running?'':'内核未运行')+'</span></h3>'
  +'<div class="flex" style="justify-content:space-between"><div><div class="num" style="color:'+(pct>85?'var(--r)':(pct>60?'var(--y)':'var(--g)'))+'">'+pct+'<small>%</small></div><div class="mini">CPU 总负载 · '+(cpu.cores||1)+' 核</div></div>'
  +'<div style="text-align:right"><div class="num">'+fb(memFree)+'</div><div class="mini">空闲内存 / 共 '+fb(memTotal)+'</div></div></div>'
  +'<div class="bar" style="margin-top:12px"><i style="width:'+Math.min(100,pct)+'%"></i></div>'
  +'<div class="hr"></div>'
  +'<div class="kv"><span>已用内存</span><b>'+fb(memUsed)+'</b></div><div class="bar"><i class="y" style="width:'+(memTotal?memUsed/memTotal*100:0)+'%"></i></div>'
  +'<div class="kv" style="margin-top:8px"><span>面板内核占用</span><b>'+fb(coreMem)+'</b></div><div class="bar"><i class="b" style="width:'+(memTotal?coreMem/memTotal*100:0)+'%"></i></div>'
  +'<div class="kv" style="margin-top:8px"><span>运行时长</span><b>'+fdur(h)+'</b></div>'
  +'</div>';
 var pb='';
 (S.probes.length?S.probes:[{name:'百度',ms:-1},{name:'Google',ms:-1},{name:'OpenAI',ms:-1},{name:'Telegram',ms:-1}]).forEach(function(p){
  var ms=p.ms;var col=ms<0?'var(--mut)':(ms<=200?'var(--g)':(ms<=500?'var(--y)':'var(--r)'));
  var bars='';var level=ms<0?0:(ms<=100?4:(ms<=200?3:(ms<=400?2:1)));
  for(var i=0;i<4;i++){bars+='<i style="display:inline-block;width:5px;height:'+(6+i*4)+'px;margin-right:2px;background:'+(i<level?col:'#2b3949')+';border-radius:2px"></i>'}
  pb+='<div class="row" style="margin-bottom:8px"><div><div class="name">'+esc(p.name)+'</div><div class="mini">'+bars+'</div></div><div class="right"><span class="num" style="font-size:18px;color:'+col+'">'+(ms<0?'—':ms)+'<small>ms</small></span></div></div>';
 });
 html+='<div class="card"><h3>网络状态<span class="r"><button class="sm" data-act="probe">重新探测</button></span></h3>'+pb+'</div></div>';
 html+='<div class="grid g4" style="margin-top:12px">'
  +'<div class="card"><div class="mini">连接数</div><div class="num">'+(cn.now||0)+'</div></div>'
  +'<div class="card"><div class="mini">进站速率</div><div class="num" style="color:var(--g)">'+fb(tr.rate_dn)+'<small>/s</small></div></div>'
  +'<div class="card"><div class="mini">出站速率</div><div class="num" style="color:var(--blue)">'+fb(tr.rate_up)+'<small>/s</small></div></div>'
  +'<div class="card"><div class="mini">今日流量</div><div class="num">'+fb(((ov.today||{}).dn||0)+((ov.today||{}).up||0))+'</div></div>'
  +'</div>';
 html+='<div class="grid g2" style="margin-top:12px"><div class="card"><h3>24 小时流量<span class="r"><span class="mini-dot" style="background:var(--g)"></span>进站 <span class="mini-dot" style="background:var(--blue);margin-left:8px"></span>出站</span></h3>'+lineChart(ov.series||[])+'</div>';
 html+='<div class="card"><h3>近 30 天<span class="r">累计 '+fb(tr.dn)+' 进 / '+fb(tr.up)+' 出</span></h3>'+barChart(ov.days||[])+'</div></div>';
 // 终端设备
 var dev={};
 (S.conns||[]).forEach(function(c){var k=c.source||'未知';if(!dev[k])dev[k]={ip:k,n:0,up:0,dn:0};dev[k].n++;dev[k].up+=c.up||0;dev[k].dn+=c.down||0});
 var dl=Object.keys(dev).map(function(k){return dev[k]}).sort(function(a,b){return b.dn-a.dn});
 var rows='';
 if(!dl.length){rows='<tr><td colspan="3" class="mini">暂无活动连接</td></tr>'}
 dl.forEach(function(d){rows+='<tr><td class="mono">'+esc(d.ip)+'</td><td class="r">'+d.n+' 条</td><td class="r">'+fb(d.dn)+' / '+fb(d.up)+'</td></tr>'});
 html+='<div class="grid g2" style="margin-top:12px"><div class="card"><h3>终端设备<span class="r">'+dl.length+' 台</span></h3><table><thead><tr><th>地址</th><th class="r">连接</th><th class="r">进/出</th></tr></thead><tbody>'+rows+'</tbody></table></div>';
 var sr='';
 (S.subGroups||[]).slice(0,8).forEach(function(g){sr+='<tr><td>'+esc(g.name)+'<span class="mini"> ('+g.ok+'/'+g.total+')</span></td><td class="r">'+(g.avg_ms?g.avg_ms+'ms':'—')+'</td><td class="r"><span class="badge '+(g.score>=65?'g':(g.score>=40?'y':'r'))+'">'+g.score+' 分</span></td></tr>'});
 if(!sr)sr='<tr><td colspan="3" class="mini">还没有订阅</td></tr>';
 html+='<div class="card"><h3>订阅评分<span class="r">'+((S.subGroups||[]).length)+' 个</span></h3><table><thead><tr><th>订阅</th><th class="r">平均延迟</th><th class="r">评分</th></tr></thead><tbody>'+sr+'</tbody></table></div></div>';
 v.innerHTML=html;
}
function lineChart(series){
 if(!series.length)return '<div class="empty">还没有采样数据，面板每分钟记一次，等一两分钟就有曲线了</div>';
 var W=640,H=150,pad=4;
 var max=1;var arr=[];
 for(var i=1;i<series.length;i++){var d=Math.max(0,series[i].dn-series[i-1].dn);arr.push(d);if(d>max)max=d}
 var path='';var path2='';
 arr.forEach(function(v,i){var x=pad+(W-2*pad)*(arr.length<2?0:i/(arr.length-1));var y=H-pad-(H-2*pad)*(v/max);
  path+=(i?'L':'M')+x.toFixed(1)+' '+y.toFixed(1)+' '});
 var area=path+'L'+(W-pad)+' '+(H-pad)+' L'+pad+' '+(H-pad)+' Z';
 return '<svg viewBox="0 0 '+W+' '+H+'" style="width:100%;height:150px" preserveAspectRatio="none">'
  +'<defs><linearGradient id="lg" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#34d18c" stop-opacity=".45"/><stop offset="1" stop-color="#34d18c" stop-opacity="0"/></linearGradient></defs>'
  +'<path d="'+area+'" fill="url(#lg)"/><path d="'+path+'" fill="none" stroke="#34d18c" stroke-width="1.6"/>'
  +'</svg><div class="mini" style="text-align:right">每分钟进站峰值 '+fb(max)+'</div>';
}
function barChart(days){
 if(!days.length)return '<div class="empty">暂无数据</div>';
 var max=1;days.forEach(function(d){var t=(d.up||0)+(d.dn||0);if(t>max)max=t});
 var html='<div style="display:flex;align-items:flex-end;gap:3px;height:130px">';
 days.forEach(function(d){var t=(d.up||0)+(d.dn||0);var hh=Math.max(2,t/max*120);
  html+='<div title="'+d.date+' '+fb(t)+'" style="flex:1;display:flex;flex-direction:column;justify-content:flex-end;height:100%"><div style="height:'+hh+'px;background:#2f8f6b;border-radius:3px 3px 0 0"></div></div>'});
 html+='</div><div class="flex" style="justify-content:space-between;margin-top:6px"><span class="mini">'+esc(days[0].date.slice(5))+'</span><span class="mini">今天</span></div>';
 return html;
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
 var html='<div class="tabs"><button class="tab'+(tab==='policy'?' on':'')+'" data-tk="proxy" data-tab="policy">策略 ('+((S.groups||[]).length)+')</button>'
  +'<button class="tab'+(tab==='node'?' on':'')+'" data-tk="proxy" data-tab="node">节点 ('+(S.nodes.length)+')</button>'
  +'<button class="tab'+(tab==='sub'?' on':'')+'" data-tk="proxy" data-tab="sub">订阅 ('+((S.subGroups||[]).length)+')</button></div>';
 if(tab==='policy'){
  if(!S.strat){loadStrat(function(){if(S.page==='proxy'&&S.tab.proxy==='policy')renderProxy()})}
  var cfg=stratCfg(),groups=(S.groups||[]).slice();
  if(cfg.sort==='name')groups.sort(function(a,b){return String(a.name).localeCompare(String(b.name),'zh')});
  if(cfg.sort==='rules')groups.sort(function(a,b){return ((b.domains||0)+(b.cidrs||0))-((a.domains||0)+(a.cidrs||0))});
  if(cfg.sort==='route')groups.sort(function(a,b){return String(a.out||'').localeCompare(String(b.out||''),'zh')});
  var cur=S.status.selected||'auto';
  html+='<div class="card" style="margin-bottom:12px"><h3>当前策略<span class="r"><button class="sm" data-act="strat">策略设置</button>负载均衡池 '+((S.status.balance_pool)||0)+' 个节点</span></h3>'
   +'<div class="flex"><select data-sel="global" style="min-width:260px">'+globalOptions(cur)+'</select>'
   +'<span class="mini">'+(S.status.core==='sing-box'?'sing-box 没有 load-balance 出站，“负载均衡”会按自动优选走；要真轮询请切 mihomo 内核':'mihomo 的负载均衡按 round-robin 在优选池里轮询')+'</span></div></div>';
  html+='<div class="grid" style="grid-template-columns:repeat(auto-fill,minmax('+Math.max(100,Math.min(400,cfg.card_width))+'px,1fr))">';
  groups.forEach(function(g){
   var outName=g.out||'auto';
   var tip=g.kind==='global'?'境外兜底：Telegram 等已知服务按域名/IP 命中，其余境外域名走 geosite 规则集':(g.kind==='cn'?'国内流量（geosite-cn / geoip-cn）':(g.kind==='final'?'没被上面任何一类命中的流量':''));
   html+='<div class="card"><h3><span style="opacity:.9">'+groupIcon(g.name)+'</span>'+esc(g.name)+'<span class="r"><span class="badge">'+((g.domains||0)?(g.domains+' 域名'):(g.kind?'规则集':'0 域名'))+(g.cidrs?' / '+g.cidrs+' 网段':'')+'</span></span></h3>'
    +'<div class="flex"><select data-group="'+esc(g.name)+'" onchange="setGroupRoute(this)" style="flex:1;min-width:0">'+routeOptions(g.route||'follow')+'</select></div>'
    +'<div class="kv" style="margin-top:8px"><span>当前出口</span><b>'+esc(outLabel(outName))+'</b></div>'
    +(tip?'<div class="mini" style="margin-top:2px">'+esc(tip)+'</div>':'')
    +(cfg.group_by_sub?dotsBySub():dotsFor(sorted().slice(0,18),18))+'</div>';
  });
  if(!groups.length)html+='<div class="card"><div class="empty">没有分流类别</div></div>';
  html+='</div>';
 } else if(tab==='node'){
  var pool=(S.nodes||[]).filter(function(n){return n.pool});
  html+='<div class="card" style="margin-bottom:12px"><h3>自动优选<span class="r">可用 '+S.nodes.filter(function(n){return eff(n)}).length+'/'+S.nodes.length+'</span></h3>'+dotsFor(sorted(),400)+'</div>';
  html+='<div class="card"><h3>手动选择 / 负载均衡池<span class="r">池子 '+pool.length+' 个</span></h3>'+dotsFor(pool.length?pool:sorted().slice(0,20),80)+'</div>';
  html+='<div class="card" style="margin-top:12px"><h3>节点明细<span class="r">按延迟排序</span></h3><table><thead><tr><th>节点</th><th>类型</th><th class="r">TCP</th><th class="r">真连</th><th class="r">测速时间</th></tr></thead><tbody>';
  sorted().slice(0,300).forEach(function(n){html+='<tr><td>'+esc(n.tag)+(n.pool?' <span class="badge g">池</span>':'')+(n.usable===false?' <span class="badge r">当前内核不支持</span>':'')+'</td><td class="mini">'+esc(n.type)+'</td><td class="r">'+(n.tcp?n.tcp+'ms':'—')+'</td><td class="r">'+(n.real?n.real+'ms':'—')+'</td><td class="r mini">'+fago(n.lat_at)+'</td></tr>'});
  html+='</tbody></table></div>';
 } else {
  loadSubGroups();
  (S.subGroups||[]).forEach(function(g){
   var list=(S.nodes||[]).filter(function(n){return (n.source||'未分组')===g.name});
   var src=(S.subs&&S.subs.sources||[]).filter(function(x){return x.name===g.name})[0]||{};
   html+='<div class="card" style="margin-bottom:10px"><h3>'+esc(g.name)+'<span class="r"><span class="badge">'+g.ok+'/'+g.total+' 可用</span><span class="badge '+(g.score>=65?'g':(g.score>=40?'y':'r'))+'">'+g.score+' 分</span></span></h3>'
    +'<div class="mini">平均延迟 '+(g.avg_ms?g.avg_ms+'ms':'—')+' · 更新于 '+esc(src.updated||'—')+' · '+(src.disabled?'已停用':'已启用')+'</div>'+dotsFor(list,400)+'</div>';
  });
  if(!(S.subGroups||[]).length)html+='<div class="card"><div class="empty">还没有订阅，去「设置 → 订阅」加一条</div></div>';
 }
 $('view').innerHTML=html;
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
 $('topActions').innerHTML='<button data-act="connrefresh">刷新</button>';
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
 html+='<div class="card"><h3>内核日志<span class="r"><button class="sm" data-act="logrefresh">刷新</button></span></h3><pre id="logbox">读取中…</pre></div>';
 $('view').innerHTML=html;
 api('/api/logs?lines=300').then(function(d){$('logbox').textContent=(d&&d.log)||'(空)'}).catch(function(e){$('logbox').textContent=e.message});
}
function paintConns(){
 var box=$('connbox');if(!box)return;
 var list=(S.conns||[]).slice();
 var f=(S.filter||'').toLowerCase();
 if(f)list=list.filter(function(c){return (c.host||'').toLowerCase().indexOf(f)>=0||(c.ip||'').indexOf(f)>=0||(c.source||'').indexOf(f)>=0||(c.chain||'').toLowerCase().indexOf(f)>=0});
 if(S.connGroup==='none'){
  var h='<div class="card"><table><thead><tr><th>源 / 目标</th><th>策略</th><th class="r">下行 / 上行</th><th></th></tr></thead><tbody>';
  list.slice(0,300).forEach(function(c){
   h+='<tr><td><div class="mono">'+esc(c.source||'-')+'</div><div class="mini">'+esc((c.host||c.ip||'')+':'+(c.port||''))+' · '+esc(c.network||'')+'</div></td>'
    +'<td><span class="badge">'+esc(c.chain||'-')+'</span><div class="mini">'+esc((c.rule||'')+(c.payload?' ('+c.payload+')':''))+'</div></td>'
    +'<td class="r">'+fb(c.down)+' / '+fb(c.up)+'</td><td class="r"><button class="sm" data-act="closeconn" data-id="'+esc(c.id)+'">✕</button></td></tr>'});
  if(!list.length)h+='<tr><td colspan="4" class="empty">没有连接</td></tr>';
  h+='</tbody></table></div>';
  box.innerHTML=h;return;
 }
 var g={};
 list.forEach(function(c){var k=S.connGroup==='src'?(c.source||'未知'):(c.host||c.ip||'未知');if(!g[k])g[k]={k:k,n:0,dn:0,up:0,items:[]};g[k].n++;g[k].dn+=c.down||0;g[k].up+=c.up||0;g[k].items.push(c)});
 var arr=Object.keys(g).map(function(k){return g[k]}).sort(function(a,b){return b.dn-a.dn});
 var h2='<div class="card"><table><thead><tr><th>'+(S.connGroup==='src'?'终端':'目标')+'</th><th class="r">连接</th><th class="r">下行 / 上行</th></tr></thead><tbody>';
 arr.slice(0,200).forEach(function(x){h2+='<tr><td class="mono">'+esc(x.k)+'</td><td class="r">'+x.n+'</td><td class="r">'+fb(x.dn)+' / '+fb(x.up)+'</td></tr>'});
 if(!arr.length)h2+='<tr><td colspan="3" class="empty">没有连接</td></tr>';
 h2+='</tbody></table></div>';
 box.innerHTML=h2;
}
function paintRules(txt){
 var box=$('routebox');if(!box)return;
 var rows=[];
 try{var cfg=JSON.parse(txt);var rules=((cfg.route||{}).rules)||[];
  rules.forEach(function(r,i){var parts=[];Object.keys(r).forEach(function(k){if(k==='outbound'||k==='action')return;var v=r[k];if(Array.isArray(v))parts.push(k+'='+v.slice(0,3).join(','));else parts.push(k+'='+v)});
   rows.push([i+1,parts.join(' '),r.outbound?('→ '+r.outbound):(r.action?('→ '+r.action):'')])});
 }catch(e){
  txt.split('\n').forEach(function(line){var m=line.match(/^\s*-\s+(.*)$/);if(m&&(m[1].indexOf('DOMAIN')>=0||m[1].indexOf('IP-CIDR')>=0||m[1].indexOf('GEOIP')>=0||m[1].indexOf('RULE-SET')>=0)){var p=m[1].split(',');rows.push([rows.length+1,p.slice(0,-1).join(','),'→ '+p[p.length-1]])}});
 }
 if(!rows.length){box.innerHTML='<div class="empty">配置里没有可展示的规则</div>';return}
 var h='<table><thead><tr><th style="width:44px">#</th><th>条件</th><th class="r">出站</th></tr></thead><tbody>';
 rows.slice(0,250).forEach(function(r){h+='<tr><td class="mini">'+r[0]+'</td><td class="mono">'+esc(r[1])+'</td><td class="r mini">'+esc(r[2])+'</td></tr>'});
 h+='</tbody></table>';
 box.innerHTML=h;
}

/* ---------------- 设置 ---------------- */
function renderSetting(){
 $('title').textContent='设置';
 $('topActions').innerHTML='';
 var tab=S.tab.set;
 function T(k,label){return '<button class="tab'+(tab===k?' on':'')+'" data-tk="set" data-tab="'+k+'">'+label+'</button>'}
 var html='<div class="tabs">'+T('sub','订阅管理')+T('out','出站节点')+T('route','目标分流')+T('dev','终端分流')+T('chain','链式代理')+T('share','共享网络')+T('dns','DNS')+T('panel','前端面板')+T('api','API')+T('core','后端设置')+'</div>';
 if(tab==='sub'){
  S.subs=S.subs||{};
  html+='<div class="card" style="margin-bottom:12px"><h3>新增订阅<span class="r">支持 Clash YAML / sing-box JSON / 通用 base64</span></h3>'
   +'<div class="flex"><input id="suburl" type="text" placeholder="订阅链接" style="flex:1;min-width:200px"><input id="subname" type="text" placeholder="名称（可空）" style="width:130px"><button class="pri" data-act="addsub">添加并合并</button></div>'
   +'<div class="hr"></div><div class="mini">订阅分享：'+(S.subs.path?('<a href="'+esc(S.subs.path)+'" target="_blank">'+esc('http://'+(location.host)+esc(S.subs.path))+'</a>'):'未生成')+' · 节点 '+((S.subs.nodes)||0)+' 个 · 更新于 '+esc(S.subs.updated||'—')+'</div></div>';
  var srcs=(S.subs.sources)||[];
  if(!srcs.length){html+='<div class="card"><div class="empty">还没有订阅源</div></div>'}
  srcs.forEach(function(s){
   html+='<div class="row"><div><div class="name">'+esc(s.name)+' <span class="badge">'+(s.count||0)+' 节点</span>'+(s.disabled?' <span class="badge y">已停用</span>':'')+'</div><div class="sub mono">'+esc(s.url)+'</div><div class="mini">更新于 '+esc(s.updated||'—')+'</div></div>'
    +'<div class="right"><button class="sm" data-act="toggleSub" data-id="'+esc(s.id)+'">'+(s.disabled?'启用':'停用')+'</button><button class="sm" data-act="delSub" data-id="'+esc(s.id)+'">删除</button></div></div>';
  });
  html+='<div class="flex" style="margin-top:10px"><button class="pri" data-act="merge">合并全部并下发</button></div>';
 } else if(tab==='out'){
  var cur=S.status.selected||'auto';
  html+='<div class="card"><h3>默认出口</h3><div class="flex"><select data-sel="global" style="min-width:280px">'+globalOptions(cur)+'</select></div>'
   +'<div class="hr"></div><div class="kv"><span>内核</span><b>'+esc(S.status.core)+' '+esc(S.status.core_version||'')+'</b></div>'
   +'<div class="kv"><span>负载均衡池</span><b>'+((S.status.balance_pool)||0)+' 个节点</b></div>'
   +'<div class="kv"><span>运行模式</span><b>'+esc(S.status.mode_label||'')+'</b></div>'
   +'<div class="flex" style="margin-top:10px"><select onchange="setMode(this.value)">'+['rule','global','direct'].map(function(m){return '<option value="'+m+'"'+(S.status.mode===m?' selected':'')+'>'+({rule:'规则分流',global:'全局代理',direct:'全局直连'})[m]+'</option>'}).join('')+'</select>'
   +'<button data-act="restart">应用并重启</button></div></div>';
 } else if(tab==='route'){
  html+='<div class="card"><h3>目标分流<span class="r">每类流量单独指定出口</span></h3><table><thead><tr><th>类别</th><th>规则</th><th class="r">出口</th></tr></thead><tbody>';
  (S.groups||[]).forEach(function(g){
   var rl=g.kind==='cn'?'geosite-cn / geoip-cn':(g.kind==='final'?'兜底（其余流量）':((g.domains||0)+' 条域名'+(g.cidrs?(' / '+g.cidrs+' 网段'):'')+(g.kind==='global'?' + 境外规则集':'')));
   html+='<tr><td><b>'+esc(g.name)+'</b></td><td class="mini">'+esc(rl)+'</td>'
    +'<td class="r"><select data-group="'+esc(g.name)+'" onchange="setGroupRoute(this)">'+routeOptions(g.route||'follow')+'</select></td></tr>'});
  if(!(S.groups||[]).length)html+='<tr><td colspan="3" class="empty">没有分流类别</td></tr>';
  html+='</tbody></table></div>';
 } else if(tab==='dev'){
  loadSettings();
  var l=(S.settings&&S.settings.lists)||{};
  html+='<div class="card"><h3>终端 / 名单分流</h3>'
   +'<div class="sect">强制直连的 IP / 网段（每行一个，不经过代理）</div><textarea id="dcidr" rows="4" style="width:100%">'+esc((l.direct_cidrs||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制走代理的 IP / 网段</div><textarea id="pcidr" rows="3" style="width:100%">'+esc((l.proxy_cidrs||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制直连的域名</div><textarea id="ddom" rows="3" style="width:100%">'+esc((l.direct_domains||[]).join('\n'))+'</textarea>'
   +'<div class="sect">强制走代理的域名</div><textarea id="pdom" rows="3" style="width:100%">'+esc((l.proxy_domains||[]).join('\n'))+'</textarea>'
   +'<div class="flex" style="margin-top:10px"><button class="pri" data-act="saveLists">保存并重启</button></div></div>';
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
  loadSettings();
  var d=(S.settings&&S.settings.dns)||{};
  html+='<div class="card"><h3>DNS 上游</h3><div class="sect">直连 DNS</div><input id="dnsd" type="text" value="'+esc(d.direct||'223.5.5.5')+'" style="width:100%">'
   +'<div class="sect">代理 DNS</div><input id="dnsp" type="text" value="'+esc(d.proxy||'1.1.1.1:53')+'" style="width:100%">'
   +'<div class="flex" style="margin-top:10px"><button class="pri" data-act="saveDNS">保存并重启</button></div>'
   +'<div class="hr"></div><div class="mini">TUN 地址 '+esc(((S.settings&&S.settings.tun)||{}).address||'-')+' · 栈 '+esc(((S.settings&&S.settings.tun)||{}).stack||'-')+' · MTU '+esc(((S.settings&&S.settings.tun)||{}).mtu||'-')+'</div></div>';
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
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0;min-width:150px">隐藏不可用节点</span>'+v2sw('hide_dead',u.hide_dead)+'</div></div>'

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
    +'<div class="right"><span class="badge">'+esc(s.key||'')+'</span>'+(s.direct?'<span class="badge y">直连</span>':'')+'</div></div>';
  });
  html+='</div>';
 } else if(tab==='api'){
  loadV2();
  if(!S.api||!S.audit)loadAPI();
  var u=v2ui(), kk=(S.api&&S.api.keys)||[], gg=(S.api&&S.api.groups)||[];
  var au=S.audit||{items:[],total:0,page:1,pages:1,types:[],groups:[]};
  var tlab={}; (au.types||[]).forEach(function(t){tlab[t.value]=t.label});

  html+='<div class="card" style="margin-bottom:12px"><h3>权限组<span class="r">'+esc((S.api&&S.api.total)||0)+' 把 Key · '+esc((S.api&&S.api.active)||0)+' 把在用</span></h3>';
  gg.forEach(function(g){
   html+='<div class="row"><div><div class="name">'+esc(g.label)+' <span class="badge">'+esc(g.name)+'</span> <span class="badge">'+esc(g.keys)+' 把</span></div><div class="sub">'+esc(g.desc)+'</div></div>'
    +'<div class="right mini">'+esc((g.scopes||[]).join(' · '))+'</div></div>';
  });
  html+='</div>';

  html+='<div class="card" style="margin-bottom:12px"><h3>API Key<span class="r"><button class="pri sm" data-act="keynew">新建 Key</button></span></h3>';
  if(!kk.length){
   html+='<div class="empty">暂无 API Key</div><div class="mini" style="margin-top:8px">创建后可以用 <span class="mono">X-API-Key</span> 头调用面板接口，例如 <span class="mono">curl -H "X-API-Key: obx_…" http://面板地址/api/status</span>；也可以直接拼 <span class="mono">?key=obx_…</span>。</div>';
  } else {
   html+='<table><thead><tr><th>名称</th><th>权限组</th><th>密钥</th><th>创建</th><th>最近使用</th><th class="r">次数</th><th class="r">状态</th><th class="r"></th></tr></thead><tbody>';
   kk.forEach(function(k){
    html+='<tr><td><b>'+esc(k.name)+'</b></td><td class="mini">'+esc(k.group_label)+'</td><td class="mono mini">'+esc(k.prefix)+'…</td>'
     +'<td class="mini">'+esc(k.created)+'</td><td class="mini">'+esc(k.last_used||'—')+'</td><td class="r mini">'+esc(k.uses||0)+'</td>'
     +'<td class="r">'+(k.expired?'<span class="badge y">已过期</span>':(k.enabled?'<span class="badge g">启用</span>':'<span class="badge y">已停用</span>'))+'</td>'
     +'<td class="r"><button class="sm" data-act="keytoggle" data-id="'+esc(k.id)+'">'+(k.enabled?'停用':'启用')+'</button>'
     +'<button class="sm" data-act="keydel" data-id="'+esc(k.id)+'" data-name="'+esc(k.name)+'">删除</button></td></tr>';
   });
   html+='</tbody></table>';
  }
  html+='</div>';

  html+='<div class="card"><h3>操作审计<span class="r"><button class="pri sm" data-act="saveV2">保存开关</button></span></h3>'
   +'<div class="row"><div><div class="name">持久化</div><div class="sub">关掉只留内存里最近 500 条，面板重启就清空；开着写入 data/audit.jsonl。</div></div><div class="right">'+v2swInv('audit_off',!u.audit_off)+'</div></div>'
   +'<div class="row"><div><div class="name">拒绝遥测</div><div class="sub">不再自动联网检查版本，只保留手动「检查更新」；日志、诊断包不受影响。</div></div><div class="right">'+v2sw('deny_telemetry',u.deny_telemetry)+'</div></div>'
   +'<div class="hr"></div>'
   +'<div class="flex"><input id="aq" type="text" placeholder="搜索操作、对象、来源 IP" value="'+esc(S.apiQ||'')+'" style="flex:1;min-width:180px">'
   +'<select onchange="setAudit(\'type\',this.value)"><option value="">全部事件类型</option>'
   +(au.types||[]).map(function(t){return '<option value="'+esc(t.value)+'"'+(S.apiType===t.value?' selected':'')+'>'+esc(t.label)+'</option>'}).join('')+'</select>'
   +'<select onchange="setAudit(\'group\',this.value)"><option value="">全部权限组</option>'
   +(au.groups||[]).map(function(g){return '<option value="'+esc(g.name)+'"'+(S.apiGroup===g.name?' selected':'')+'>'+esc(g.label)+'</option>'}).join('')+'</select>'
   +'<button class="sm" data-act="auditsearch">搜索</button><button class="sm" data-act="auditrefresh">刷新</button></div>'
   +'<div class="mini" style="margin-top:8px">共 '+esc(au.total||0)+' 条 · 第 '+esc(au.page||1)+'/'+esc(au.pages||1)+' 页 · 每页 '+esc(au.size||10)+' 条 · 审计'+(au.persist?'已持久化':'只在内存')+'</div>'
   +'<table style="margin-top:8px"><thead><tr><th>时间</th><th>来源</th><th>权限组</th><th>类型</th><th>操作</th><th>IP</th><th class="r">结果</th></tr></thead><tbody>';
  (au.items||[]).forEach(function(e){
   html+='<tr><td class="mini mono">'+esc(e.at)+'</td><td class="mini">'+esc(e.actor)+'</td><td class="mini">'+esc(e.group||'—')+'</td>'
    +'<td class="mini">'+esc(tlab[e.type]||e.type)+'</td><td class="mini">'+esc(e.action+(e.target?('：'+e.target):''))+'</td>'
    +'<td class="mini mono">'+esc(e.ip||'—')+'</td><td class="r">'+(e.result==='ok'?'<span class="badge g">成功</span>':'<span class="badge y">失败</span>')+'</td></tr>';
  });
  if(!(au.items||[]).length)html+='<tr><td colspan="7" class="empty">还没有审计记录</td></tr>';
  html+='</tbody></table>'
   +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="auditpage" data-p="'+Math.max(1,(au.page||1)-1)+'">上一页</button>'
   +'<button class="sm" data-act="auditpage" data-p="'+Math.min((au.pages||1),(au.page||1)+1)+'">下一页</button></div></div>';
 } else {
  loadV2();
  var u=v2ui(), geo=(S.v2&&S.v2.geo)||{}, cores=(S.v2&&S.v2.cores)||[], plat=(S.v2&&S.v2.uname)||'';
  html+='<div class="card" style="margin-bottom:12px"><h3>'+esc((S.status.panel_name||'Open-Box'))+' <span class="badge">v'+esc(S.status.version||'')+'</span>'
   +'<span class="r"><a class="sm" href="https://github.com/qgao9957/opensingbox" target="_blank">GitHub</a><a class="sm" href="/admin/classic">教程</a></span></h3>'
   +'<div class="row"><div><div class="name">本机</div><div class="sub">'+esc(plat)+' · '+esc((S.v2&&S.v2.hostname)||'')+'</div></div><div class="right"><span class="badge g">运行中</span></div></div>'
   +'<div class="flex"><span class="sect" style="margin:0">内核切换</span><select id="coreSel" onchange="pickCore(this.value)">'
   +cores.map(function(c){return '<option value="'+esc(c.name)+'"'+(c.current?' selected':'')+'>'+esc(c.name)+(c.installed?(' '+esc(c.version||'')):'（未安装）')+'</option>'}).join('')
   +'</select></div>'
   +'<div class="hr"></div><div class="kv"><span>GeoSite / GeoIP</span><b>'+esc(geo.site||0)+' 份 / '+esc(geo.ip||0)+' 份</b></div>'
   +'<div class="kv"><span>数据更新时间</span><b>'+esc(geo.updated||u.geo_updated||'—')+'</b></div>'
   +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="updgeo">更新 Geo 数据</button></div>'
   +'<div class="hr"></div>'
   +'<div class="flex"><span class="badge g">内核 运行中</span><span class="badge g">面板 运行中</span><span class="sect" style="margin:0 0 0 12px">开机自启</span>'+v2sw('auto_start',u.auto_start)+'</div>'
   +'<div class="flex" style="margin-top:10px"><button data-act="start">启动</button><button data-act="stop">停止</button><button data-act="restart">重启</button></div>'
   +'<div class="flex" style="margin-top:10px"><span class="sect" style="margin:0">自动重启</span>'+v2sw('auto_restart.on',u.auto_restart&&u.auto_restart.on)+'<span class="mini">每</span>'+v2txt('auto_restart.days',(u.auto_restart&&u.auto_restart.days)||1,'',60)+'<span class="mini">天</span>'+v2txt('auto_restart.time',(u.auto_restart&&u.auto_restart.time)||'04:00','04:00',80)+'</div>'
   +'<div class="flex" style="margin-top:10px"><button class="sm" data-act="updcheck">检查更新</button><span class="sect" style="margin:0 0 0 8px">自动更新</span>'+v2sw('auto_update.on',u.auto_update&&u.auto_update.on)+'<span class="mini">每</span>'+v2txt('auto_update.days',(u.auto_update&&u.auto_update.days)||1,'',60)+'<span class="mini">天</span>'+v2txt('auto_update.time',(u.auto_update&&u.auto_update.time)||'04:00','04:00',80)+'</div>'
   +'<div class="flex" style="margin-top:10px"><button data-act="updpanel">更新面板</button><button data-act="updcore">更新内核</button><button class="pri" data-act="updall">一键全部更新</button></div>'
   +'<div id="updbox" class="mini" style="margin-top:8px">当前 v'+esc(S.status.version||'')+' · 数据目录 '+esc((S.v2&&S.v2.root)||'')+'</div>'
   +'<div class="flex" style="margin-top:10px"><button class="pri sm" data-act="saveV2">保存</button></div></div>'

  +'<div class="card" style="margin-bottom:12px"><h3>路由器标识<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="mini" style="margin-bottom:8px">共享网络的节点、本地分流的配置卡片都显示这里的图标、名称和地区。</div>'
   +'<div class="flex"><span class="sect" style="margin:0;min-width:80px">图标</span>'+v2sel('ident.icon',[['router','路由器'],['box','盒子'],['pi','树莓派']],120)
   +'<span class="sect" style="margin:0 0 0 12px">名称</span>'+v2txt('ident.name',(u.ident&&u.ident.name)||'','',140)
   +'<span class="sect" style="margin:0 0 0 12px">地区</span>'+v2sel('ident.region',[['auto','自动：判断中'],['cn','中国'],['hk','香港'],['jp','日本'],['us','美国']],140)+'</div></div>'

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

  +'<div class="card" style="margin-bottom:12px"><h3>测速与带宽<span class="r"><button class="pri sm" data-act="saveV2">保存</button></span></h3>'
   +'<div class="sect">测速地址</div><div class="flex">'+v2txt('speed_url',u.speed_url,'http://www.gstatic.com/generate_204',0)+'</div>'
   +'<div class="sect">直连测速地址</div><div class="flex">'+v2txt('speed_direct',u.speed_direct,'',0)+'</div>'
   +'<div class="sect">可接受状态码</div><div class="flex">'+v2txt('speed_codes',u.speed_codes,'留空 = 不限，例如 200-299',0)+'</div>'
   +'<div class="hr"></div><div class="sect">带宽测试</div><div class="flex">'
   +'<span class="mini">周期</span>'+v2txt('bw_cycle_h',u.bw_cycle_h,'',70)+'<span class="mini">小时</span>'
   +'<span class="mini">单次上限</span>'+v2txt('bw_max_mb',u.bw_max_mb,'',70)+'<span class="mini">MB</span></div>'
   +'<div class="flex" style="margin-top:10px"><span class="mini">测速站点</span>'+v2sel('bw_site',[['cloudflare','Cloudflare'],['custom','自定义']],140)
   +v2txt('bw_custom',u.bw_custom,'https://speed.example.com/100mb.bin',0)+'</div>'
   +'<div class="hr"></div><div class="sect">评分权重（%）</div><div class="flex">'
   +'<span class="mini">延时</span>'+v2txt('w_delay',u.w_delay,'',60)+'<span class="mini">带宽</span>'+v2txt('w_bw',u.w_bw,'',60)+'<span class="mini">抖动</span>'+v2txt('w_jitter',u.w_jitter,'',60)+'</div>'
   +'<div class="flex" style="margin-top:10px"><span class="mini">自动健康检测</span>'+v2txt('health_min',u.health_min,'',70)+'<span class="mini">分钟（0 = 关，只测优选池）</span><button class="sm" data-act="goscore">去评分页</button></div>'
   +'<div class="sect">业务优选</div><div class="flex"><span class="mini">可靠性衰减</span>'+v2txt('decay_min',u.decay_min,'',60)+'<span class="mini">分钟</span>'
   +'<span class="mini">可信度效期</span>'+v2txt('ttl_sec',u.ttl_sec,'',60)+'<span class="mini">秒</span></div>'
   +'<div class="sect">解锁检测</div><div class="flex"><span class="mini">周期</span><select><option>每 1 天</option><option>每 3 天</option><option>每 7 天</option></select><button class="sm" data-act="unlock">立即检测</button><span class="badge">空闲</span></div>'
   +'<div class="mini" style="margin-top:6px">当前没有启用解锁能力匹配的目标分流；在任意目标分流开启后即可配置周期并自动按需去重检测。</div></div>'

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
/* ---------------- 设置 → API ---------------- */
function loadAPI(){
 var q=encodeURIComponent(S.apiQ||''),ty=encodeURIComponent(S.apiType||''),gp=encodeURIComponent(S.apiGroup||'');
 Promise.all([
  api('/api/v2/apikeys'),
  api('/api/v2/audit?q='+q+'&type='+ty+'&group='+gp+'&page='+(S.apiPage||1)+'&size=10')
 ]).then(function(r){
  S.api=r[0];S.audit=r[1];S.apiAt=Date.now();
  if(S.page==='setting'&&S.tab.set==='api')renderSetting();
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
 if(name==='probe'){toast('探测中…');api('/api/probes').then(function(x){S.probes=x.items||[];paintOverview();toast('探测完成')}).catch(function(e){toast(e.message)});return}
 if(name==='tcp'||name==='real'){toast('测速中…');api('/api/latency','POST',{mode:name,tags:[]}).then(function(){toast('测速完成');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='connrefresh'||name==='logrefresh'){renderConn();return}
 if(name==='closeconn'){api('/api/conns?id='+encodeURIComponent(d.id),'DELETE').then(function(){toast('已断开');api('/api/conns').then(function(x){S.conns=x.conns||[];paintConns()})}).catch(function(e){toast(e.message)});return}
 if(name==='addsub'){var u=$('suburl').value.trim(),n=$('subname').value.trim();if(!u){toast('先填订阅链接');return}
  toast('拉取订阅…');api('/api/subs','POST',{action:'add',url:u,name:n}).then(function(){return api('/api/subs','POST',{action:'merge'})}).then(function(){toast('已合并');refresh();renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='merge'){toast('合并中…');api('/api/subs','POST',{action:'merge'}).then(function(){toast('已更新节点');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='toggleSub'){api('/api/subs','POST',{action:'toggle',id:d.id}).then(function(){return api('/api/subs')}).then(function(x){S.subs=x;renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='delSub'){if(!confirm('删除这条订阅源？'))return;api('/api/subs','POST',{action:'del',id:d.id}).then(function(){return api('/api/subs')}).then(function(x){S.subs=x;renderSetting()}).catch(function(e){toast(e.message)});return}
 if(name==='saveLists'){var arr=function(id){return $(id).value.split('\n').map(function(s){return s.trim()}).filter(Boolean)};
  api('/api/settings','PUT',{lists:{direct_cidrs:arr('dcidr'),proxy_cidrs:arr('pcidr'),direct_domains:arr('ddom'),proxy_domains:arr('pdom')}}).then(function(){toast('已保存');refresh()}).catch(function(e){toast(e.message)});return}
 if(name==='saveDNS'){api('/api/settings','PUT',{dns:{direct:$('dnsd').value.trim(),proxy:$('dnsp').value.trim()}}).then(function(){toast('已保存');refresh()}).catch(function(e){toast(e.message)});return}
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
 if(name==='keynew'){openKeyModal();return}
 if(name==='keycreate'){
  var kn=$('kname'),kg=$('kgroup'),kd=$('kdays');
  var nm=kn?kn.value.trim():'';
  if(!nm){toast('先给这把 Key 起个名字');return}
  toast('创建中…');
  api('/api/v2/apikeys','POST',{action:'create',name:nm,group:kg?kg.value:'read',days:kd?Number(kd.value||0):0}).then(function(r){
   S.api=r;showToken(r.token||'');
   api('/api/v2/audit?page=1&size=10').then(function(a){S.audit=a;if(S.page==='setting'&&S.tab.set==='api')renderSetting()}).catch(function(){});
  }).catch(function(e){toast('创建失败：'+e.message)});
  return}
 if(name==='keycopy'){
  var tb=$('tokbox');if(!tb)return;
  var txt=tb.textContent||'';
  if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(txt).then(function(){toast('已复制')},function(){toast('复制失败，手动选中吧')})}
  else{var rg=document.createRange();rg.selectNodeContents(tb);var sel=window.getSelection();sel.removeAllRanges();sel.addRange(rg);toast('已选中，按 Ctrl+C 复制')}
  return}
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
refresh();
setInterval(function(){if(S.page==='overview'){api('/api/overview').then(function(d){S.overview=d;paintOverview()}).catch(function(){})}},5000);
</script></body></html>
`
