package panel

// 面板前端页面。版式参照常见路由器代理面板的通用做法：左侧竖排导航 + 顶部页签 + 卡片式内容区。
// 全部 HTML/CSS/JS 为本仓库自写，不引用任何第三方面板的代码或素材。

const baseStyle = `
<style>
:root{
  --bg:#f3f4f6;--card:#fff;--line:#e6e8ec;--fg:#1f2328;--dim:#6b7280;--dim2:#9aa1ab;
  --acc:#16a34a;--acc-bg:#e8f6ed;--blue:#3b82f6;--blue-bg:#eaf2fe;--warn:#d97706;--err:#dc2626;
  --side:#fff;--radius:12px;
}
*{box-sizing:border-box}
html,body{height:100%}
body{margin:0;background:var(--bg);color:var(--fg);
  font:14px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI","Noto Sans SC","PingFang SC",system-ui,sans-serif}
a{color:var(--blue);text-decoration:none}
button{font-family:inherit}
</style>`

const authStyle = baseStyle + `
<style>
.wrap{max-width:420px;margin:12vh auto;padding:0 20px}
.card{background:var(--card);border:1px solid var(--line);border-radius:var(--radius);padding:26px;box-shadow:0 1px 2px rgba(16,24,40,.04)}
.brand{display:flex;align-items:center;gap:8px;margin-bottom:18px}
.mark{width:22px;height:22px;border-radius:7px;background:var(--acc);color:#fff;display:grid;place-items:center;font-size:12px;font-weight:700}
h1{font-size:17px;margin:0 0 4px;font-weight:600}
p.sub{color:var(--dim);margin:0 0 18px;font-size:13px}
label{display:block;font-size:12px;color:var(--dim);margin:14px 0 6px}
input{width:100%;padding:10px 12px;border-radius:9px;border:1px solid var(--line);background:#fff;color:var(--fg);font-size:14px;outline:none}
input:focus{border-color:var(--blue);box-shadow:0 0 0 3px var(--blue-bg)}
button.go{width:100%;margin-top:18px;padding:10px;border:0;border-radius:9px;background:var(--acc);color:#fff;font-size:14px;font-weight:500;cursor:pointer}
button.go:hover{filter:brightness(1.06)}
.msg{margin-top:12px;font-size:13px;min-height:20px;color:var(--err)}
</style>`

const setupPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{NAME}} 初始化</title>` + authStyle + `</head>
<body><div class="wrap"><div class="card">
<div class="brand"><span class="mark">O</span><b>{{NAME}}</b></div>
<h1>初始化面板</h1>
<p class="sub">第一次打开，先设置一个管理密码（至少 6 位）。</p>
<label>面板密码</label><input id="p1" type="password" autocomplete="new-password">
<label>再输一次</label><input id="p2" type="password" autocomplete="new-password">
<button class="go" id="go">设置密码并进入</button>
<div class="msg" id="msg"></div>
</div></div><script>
const $=s=>document.querySelector(s);
$('#go').onclick=async()=>{const m=$('#msg');m.className='msg';
 const p1=$('#p1').value,p2=$('#p2').value;
 if(p1.length<6){m.textContent='密码至少 6 位';return}
 if(p1!==p2){m.textContent='两次输入不一致';return}
 const r=await fetch('/api/setup',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({password:p1})});
 const j=await r.json().catch(()=>({}));
 if(r.ok){location.href='/admin'}else{m.textContent=j.error||'设置失败'}
};
$('#p2').onkeydown=e=>{if(e.key==='Enter')$('#go').click()};
</script></body></html>`

const loginPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{NAME}} 登录</title>` + authStyle + `</head>
<body><div class="wrap"><div class="card">
<div class="brand"><span class="mark">O</span><b>{{NAME}}</b></div>
<h1>登录</h1>
<p class="sub">sing-box / mihomo 路由器端面板</p>
<label>面板密码</label><input id="p" type="password" autocomplete="current-password">
<button class="go" id="go">登录</button>
<div class="msg" id="msg"></div>
</div></div><script>
const $=s=>document.querySelector(s);
const send=async()=>{const m=$('#msg');m.className='msg';
 const r=await fetch('/api/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({password:$('#p').value})});
 const j=await r.json().catch(()=>({}));
 if(r.ok){location.href='/admin'}else{m.textContent=j.error||'登录失败'}};
$('#go').onclick=send;$('#p').onkeydown=e=>{if(e.key==='Enter')send()};
</script></body></html>`

const noFrontendPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{NAME}}</title>` + authStyle + `</head>
<body><div class="wrap"><div class="card">
<div class="brand"><span class="mark">O</span><b>{{NAME}}</b></div>
<h1>前端还没装好</h1>
<p class="sub">面板服务已经在跑，但 <code>panel/web</code> 里没有 zashboard 静态文件。
重新跑一次 install.sh / update.sh 会补上。管理页面可以直接用 <a href="/admin">/admin</a>。</p>
</div></div></body></html>`

const adminPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>{{NAME}} 控制台</title>` + baseStyle + `
<style>
.app{display:flex;min-height:100vh}

/* ---------- 左侧栏 ---------- */
.side{width:186px;flex:0 0 186px;background:var(--side);border-right:1px solid var(--line);
  display:flex;flex-direction:column;position:sticky;top:0;height:100vh;transition:flex-basis .18s,width .18s}
.brand{display:flex;align-items:center;gap:8px;padding:14px 14px 10px}
.mark{width:22px;height:22px;border-radius:7px;background:var(--acc);color:#fff;display:grid;place-items:center;font-size:12px;font-weight:700;flex:0 0 auto}
.bname{font-size:13.5px;font-weight:600;letter-spacing:.2px;white-space:nowrap;overflow:hidden}
.collapse{margin-left:auto;border:0;background:transparent;color:var(--dim2);cursor:pointer;font-size:14px;line-height:1;padding:2px 4px;border-radius:6px}
.collapse:hover{background:var(--bg);color:var(--fg)}
nav{padding:4px 10px;display:flex;flex-direction:column;gap:2px}
.nav{display:flex;align-items:center;gap:9px;padding:8px 10px;border-radius:9px;color:#404652;font-size:13.5px;cursor:pointer;white-space:nowrap}
.nav:hover{background:#f6f7f9}
.nav.on{background:#eef1f5;color:#111827;font-weight:500}
.nav svg{width:16px;height:16px;flex:0 0 auto;opacity:.75}
.nav.on svg{opacity:1}
.nav .badge{margin-left:auto;font-size:11px;color:var(--dim);background:#eef1f5;border-radius:999px;padding:0 6px}
.side-foot{margin-top:auto;padding:12px;border-top:1px solid var(--line);font-size:12px}
.kf-title{display:flex;align-items:center;gap:6px;color:var(--dim);margin-bottom:8px;font-size:11.5px}
.kf-title b{color:var(--fg);font-weight:600;font-size:12px}
.kf-row{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:3px 0;color:var(--dim)}
.kf-row b{color:var(--fg);font-weight:500;font-variant-numeric:tabular-nums;max-width:96px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.kf-state{display:flex;align-items:center;gap:6px;margin-top:8px;padding:6px 8px;border-radius:8px;background:var(--bg)}
.dot{width:7px;height:7px;border-radius:50%;background:var(--dim2);flex:0 0 auto}
.dot.on{background:var(--acc);box-shadow:0 0 0 3px var(--acc-bg)}
.dot.off{background:var(--err);box-shadow:0 0 0 3px #fdeaea}
.kf-actions{display:flex;gap:6px;margin-top:8px}
.mini{flex:1;display:grid;place-items:center;height:26px;border:1px solid var(--line);border-radius:8px;background:#fff;color:var(--dim);cursor:pointer;font-size:13px}
.mini:hover{border-color:#cfd4da;color:var(--fg)}

/* ---------- 主区 ---------- */
.main{flex:1;min-width:0;padding:0 14px 22px}
.top{display:flex;align-items:center;gap:8px;padding:10px 2px;position:sticky;top:0;background:rgba(243,244,246,.92);backdrop-filter:blur(6px);z-index:4}
.tabs{display:flex;align-items:center;gap:2px;background:var(--card);border:1px solid var(--line);border-radius:10px;padding:3px;overflow:auto;max-width:100%}
.tab{border:0;background:transparent;color:#4b5563;font-size:13px;padding:5px 11px;border-radius:7px;cursor:pointer;white-space:nowrap}
.tab:hover{color:#111827}
.tab.on{background:#eef1f5;color:#111827;font-weight:500}
.tab i{font-style:normal;color:var(--dim2);font-size:11.5px;margin-left:4px}
.sp{flex:1}
.ico{width:30px;height:30px;display:grid;place-items:center;border:1px solid var(--line);border-radius:9px;background:var(--card);color:var(--dim);cursor:pointer;font-size:13px}
.ico:hover{color:var(--fg);border-color:#cfd4da}
.page{display:none}
.page.on{display:block}
.card{background:var(--card);border:1px solid var(--line);border-radius:var(--radius);padding:14px 16px;margin-bottom:10px;box-shadow:0 1px 2px rgba(16,24,40,.035)}
.card>h2{display:flex;align-items:center;gap:8px;font-size:13px;font-weight:600;margin:0 0 12px;color:#111827}
.card>h2 .tag{font-size:11px;font-weight:400;color:var(--dim);background:var(--bg);border-radius:999px;padding:1px 7px}
.card>h2 .right{margin-left:auto;display:flex;align-items:center;gap:8px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:10px}
.kv{background:#fafbfc;border:1px solid var(--line);border-radius:10px;padding:11px 12px}
.kv span{display:block;color:var(--dim);font-size:11.5px;margin-bottom:4px}
.kv b{font-size:16px;font-weight:600;font-variant-numeric:tabular-nums}
.kv b small{font-size:11.5px;font-weight:400;color:var(--dim);margin-left:4px}
label.f{display:block;font-size:12px;color:var(--dim);margin:12px 0 6px}
input.i,textarea.i,select.i{width:100%;padding:8px 11px;border-radius:9px;border:1px solid var(--line);background:#fff;color:var(--fg);font-size:13px;outline:none;font-family:inherit}
input.i:focus,textarea.i:focus,select.i:focus{border-color:var(--blue);box-shadow:0 0 0 3px var(--blue-bg)}
textarea.i{min-height:104px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.row .grow{flex:1 1 240px;min-width:0}
.btn{padding:7px 13px;border-radius:9px;border:1px solid var(--line);background:#fff;color:#374151;font-size:13px;cursor:pointer;white-space:nowrap}
.btn:hover{border-color:#cfd4da}
.btn.primary{background:var(--acc);border-color:var(--acc);color:#fff}
.btn.primary:hover{filter:brightness(1.06)}
.btn.ghost{background:#fafbfc}
.btn.danger{color:var(--err);border-color:#f3d4d4;background:#fdf6f6}
.seg{display:inline-flex;background:#f4f5f7;border:1px solid var(--line);border-radius:10px;padding:3px;gap:2px}
.seg button{border:0;background:transparent;color:#4b5563;font-size:13px;padding:5px 12px;border-radius:7px;cursor:pointer;white-space:nowrap}
.seg button:hover{color:#111827}
.seg button.on{background:#fff;color:#111827;font-weight:500;box-shadow:0 1px 2px rgba(16,24,40,.12)}
.seg button:disabled{color:var(--dim2);cursor:not-allowed}
.src{display:flex;align-items:center;gap:10px;padding:9px 0;border-bottom:1px solid var(--line);font-size:13px}
.src:last-child{border-bottom:0}
.src .nm{font-weight:500;min-width:96px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.src .u{color:var(--dim);font-size:12px;flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-family:ui-monospace,Menlo,monospace}
.src .c{color:var(--dim);font-size:12px;white-space:nowrap}
.src.off .nm,.src.off .u{opacity:.45;text-decoration:line-through}
.feed{display:flex;gap:8px;align-items:center;flex-wrap:wrap;margin-top:8px}
.feed input{flex:1 1 320px;min-width:0;font-family:ui-monospace,Menlo,monospace;font-size:12px}
.hint{color:var(--dim2);font-size:12px}
table{width:100%;border-collapse:collapse;font-size:13px}
th,td{text-align:left;padding:9px 8px;border-bottom:1px solid var(--line)}
th{color:var(--dim);font-weight:500;font-size:11.5px;background:#fafbfc}
tbody tr:hover{background:#fafbfc}
tbody tr.sel{background:var(--acc-bg)}
td.mono{font-family:ui-monospace,Menlo,monospace;font-size:12px;color:#4b5563}
td .nm{display:flex;align-items:center;gap:7px}
pre#log{margin:0;background:#fafbfc;border:1px solid var(--line);border-radius:10px;padding:12px;max-height:420px;overflow:auto;font-size:12px;white-space:pre-wrap;word-break:break-all;line-height:1.55}
.toast{position:fixed;right:16px;bottom:16px;background:#111827;color:#fff;border-radius:10px;padding:9px 14px;font-size:13px;opacity:0;transition:.2s;max-width:340px;z-index:20}
.toast.show{opacity:.95}
.toast.err{background:var(--err)}

@media (max-width:820px){
  .side{position:fixed;z-index:10;box-shadow:0 8px 30px rgba(16,24,40,.12)}
  .side.mini-mode{width:0;flex-basis:0;overflow:hidden;border-right:0}
  .main{padding:0 10px 20px}
}
.side.mini-mode{width:56px;flex-basis:56px}
.side.mini-mode .bname,.side.mini-mode .nav span.tx,.side.mini-mode .side-foot{display:none}
.side.mini-mode .nav{justify-content:center;padding:8px 0}
</style></head><body>
<div class="app">
  <aside class="side" id="side">
    <div class="brand"><span class="mark">O</span><span class="bname">{{NAME}}</span>
      <button class="collapse" id="collapse" title="收起 / 展开侧栏">‹</button></div>
    <nav id="nav">
      <a class="nav on" data-page="overview">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M15.5 8.5l-2 5-5 2 2-5z"/></svg><span class="tx">概览</span></a>
      <a class="nav" data-page="sub">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3v12M8 11l4 4 4-4"/><path d="M4 17v2a2 2 0 002 2h12a2 2 0 002-2v-2"/></svg><span class="tx">订阅</span></a>
      <a class="nav" data-page="nodes">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="6" cy="12" r="2.5"/><circle cx="18" cy="6" r="2.5"/><circle cx="18" cy="18" r="2.5"/><path d="M8.3 10.9L15.7 7M8.3 13.1L15.7 17"/></svg><span class="tx">节点</span><span class="badge" id="nav-nodes">0</span></a>
      <a class="nav" data-page="settings">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 00.3 1.9l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.7 1.7 0 00-1.9-.3 1.7 1.7 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.7 1.7 0 00-1.1-1.5 1.7 1.7 0 00-1.9.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.7 1.7 0 00.3-1.9 1.7 1.7 0 00-1.5-1H3a2 2 0 110-4h.1A1.7 1.7 0 004.6 8.9a1.7 1.7 0 00-.3-1.9l-.1-.1a2 2 0 112.8-2.8l.1.1a1.7 1.7 0 001.9.3H9a1.7 1.7 0 001-1.5V3a2 2 0 114 0v.1a1.7 1.7 0 001 1.5 1.7 1.7 0 001.9-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.7 1.7 0 00-.3 1.9V9a1.7 1.7 0 001.5 1H21a2 2 0 110 4h-.1a1.7 1.7 0 00-1.5 1z"/></svg><span class="tx">设置</span></a>
      <a class="nav" data-page="logs">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 4h14v16H5z"/><path d="M8 8h8M8 12h8M8 16h5"/></svg><span class="tx">日志</span></a>
    </nav>
    <div class="side-foot">
      <div class="kf-title"><b>sing-box / mihomo</b><span>内核</span></div>
      <div class="kf-row"><span>当前内核</span><b id="f-core">-</b></div>
      <div class="kf-row"><span>代理模式</span><b id="f-mode">-</b></div>
      <div class="kf-row"><span>内核版本</span><b id="f-ver">-</b></div>
      <div class="kf-row"><span>服务管理</span><b id="f-init">-</b></div>
      <div class="kf-row"><span>面板端口</span><b id="f-port">-</b></div>
      <div class="kf-row"><span>节点数</span><b id="f-nodes">0</b></div>
      <div class="kf-state"><span class="dot" id="f-dot"></span><span id="f-state">读取中…</span></div>
      <div class="kf-actions">
        <button class="mini" id="f-restart" title="重启内核">⟳</button>
        <a class="mini" href="/ui/" target="_blank" rel="noreferrer" title="打开 zashboard">◱</a>
      </div>
    </div>
  </aside>

  <main class="main">
    <div class="top">
      <div class="tabs" id="tabs">
        <button class="tab on" data-page="overview">概览</button>
        <button class="tab" data-page="sub">订阅</button>
        <button class="tab" data-page="nodes">节点 <i id="tab-nodes">0</i></button>
        <button class="tab" data-page="settings">设置</button>
        <button class="tab" data-page="logs">日志</button>
      </div>
      <span class="sp"></span>
      <button class="ico" id="refresh" title="刷新">⟳</button>
      <a class="ico" href="/ui/" target="_blank" rel="noreferrer" title="zashboard">◱</a>
      <button class="ico" id="logout" title="退出登录">⎋</button>
    </div>

    <!-- 概览 -->
    <section class="page on" id="page-overview">
      <div class="card">
        <h2>运行状态 <span class="tag" id="ov-badge">-</span></h2>
        <div class="grid">
          <div class="kv"><span>内核版本</span><b id="ov-core">-</b></div>
          <div class="kv"><span>节点数</span><b id="ov-nodes">0</b></div>
          <div class="kv"><span>面板端口</span><b id="ov-port">-</b></div>
          <div class="kv"><span>服务管理</span><b id="ov-init">-</b></div>
        </div>
        <div class="row" style="margin-top:12px">
          <button class="btn primary" id="c-start">启动内核</button>
          <button class="btn" id="c-restart">重启内核</button>
          <button class="btn danger" id="c-stop">停止内核</button>
          <span class="hint" id="ov-selected"></span>
        </div>
        <div class="row" style="margin-top:10px;padding-top:10px;border-top:1px solid var(--line)">
          <span class="hint">内核</span>
          <select class="i" id="core-select" style="width:180px">
            <option value="sing-box">sing-box</option>
            <option value="mihomo">mihomo</option>
          </select>
          <button class="btn" id="core-apply">切换内核</button>
          <span class="hint" id="core-hint">naive 节点：mihomo 1.19.36+ 原生支持；sing-box 需要带 naive 出站的构建</span>
        </div>
        <div class="row" style="margin-top:10px;padding-top:10px;border-top:1px solid var(--line)">
          <span class="hint">代理模式</span>
          <div class="seg" id="mode-seg">
            <button data-mode="rule">规则代理</button>
            <button data-mode="global">全局代理</button>
            <button data-mode="direct">直连</button>
          </div>
          <span class="hint" id="mode-hint">规则：国内直连、其余走代理 · 全局：除局域网外全走代理 · 直连：不代理</span>
        </div>
      </div>

      <div class="card">
        <h2>分流概况 <span class="tag" id="ov-coret">
          <span class="right"><a class="btn ghost" href="/ui/" target="_blank" rel="noreferrer">打开 zashboard</a></span></h2>
        <div class="grid">
          <div class="kv"><span>当前策略</span><b id="ov-policy">-</b></div>
          <div class="kv"><span>分流识别</span><b id="ov-groups" style="font-size:13px">-</b></div>
          <div class="kv"><span>TUN 接口</span><b id="ov-tun">opensingbox0</b></div>
          <div class="kv"><span>本机代理入口</span><b style="font-size:14px">127.0.0.1:7890</b></div>
          <div class="kv"><span>订阅更新</span><b style="font-size:13px" id="ov-subtime">-</b></div>
        </div>
        <p class="hint" style="margin:10px 0 0">实时流量、连接、日志明细在 zashboard 里看；这里只管安装、订阅和内核启停。</p>
      </div>
    </section>

    <!-- 订阅 -->
    <section class="page" id="page-sub">
      <div class="card">
        <h2>订阅导入</h2>
        <label class="f">订阅链接（机场 Clash / 通用订阅都行）</label>
        <div class="row">
          <input class="i grow" id="sub-url" placeholder="https://example.com/api/v1/client/subscribe?token=...">
          <button class="btn primary" id="sub-fetch">拉取并应用</button>
          <button class="btn" id="sub-update">用上次链接更新</button>
        </div>
        <label class="f">或者直接粘贴分享链接（每行一条，也可整段 base64）</label>
        <textarea class="i" id="sub-text" placeholder="ss://...&#10;vmess://...&#10;vless://...&#10;naive+https://..."></textarea>
        <div class="row" style="margin-top:10px">
          <button class="btn" id="sub-paste">解析粘贴内容</button>
          <span class="hint" id="sub-info">支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic / naive（含 http2://）/ anytls</span>
        </div>
      </div>
      <div class="card">
        <h2>当前订阅</h2>
        <div class="grid">
          <div class="kv"><span>订阅地址</span><b style="font-size:12.5px;word-break:break-all" id="sub-cur">未设置</b></div>
          <div class="kv"><span>上次更新</span><b style="font-size:13px" id="sub-time">-</b></div>
          <div class="kv"><span>节点数</span><b id="sub-nodes">0</b></div>
        </div>
      </div>

      <div class="card">
        <h2>订阅源合并 <span class="tag" id="src-count">0 条</span>
          <span class="right"><button class="btn primary" id="src-merge">全部拉取并合并</button></span></h2>
        <div id="src-list"></div>
        <p class="hint" id="src-empty" style="margin:8px 0">还没有订阅源。下面加一条，或者用上面的「拉取并应用」导入（会自动登记成订阅源）。</p>
        <div class="row" style="margin-top:10px">
          <input class="i" id="src-name" placeholder="名称（可空，默认用域名）" style="flex:0 1 190px">
          <input class="i grow" id="src-url" placeholder="https://example.com/api/v1/client/subscribe?token=...">
          <button class="btn" id="src-add">添加订阅源</button>
        </div>
        <p class="hint" style="margin:8px 0 0">合并规则：各源节点加「源名-」前缀，同协议同服务器同端口同凭据的重复节点只留一条。</p>
      </div>

      <div class="card">
        <h2>对外订阅地址 <span class="tag">给别的设备用</span></h2>
        <p class="hint" style="margin:0">把合并后的节点当成一个订阅发布出去，手机 / 电脑 / 电视盒子都能订阅，不需要登录面板。地址里的 IP 取自本机网卡，如果显示的不是局域网地址（如 169.254.*），换成本机实际 IP 即可。</p>
        <label class="f">通用订阅（base64 链接列表，v2rayN / Shadowrocket 等）</label>
        <div class="feed">
          <input class="i" id="feed-plain" readonly>
          <button class="btn" data-copy="#feed-plain">复制</button>
        </div>
        <label class="f">Clash / mihomo 订阅（proxies + 策略组）</label>
        <div class="feed">
          <input class="i" id="feed-clash" readonly>
          <button class="btn" data-copy="#feed-clash">复制</button>
        </div>
        <div class="row" style="margin-top:12px">
          <button class="btn" id="feed-reset">重置订阅口令</button>
          <span class="hint">重置后旧地址立即失效，订阅过旧地址的设备要换新地址</span>
        </div>
      </div>
    </section>

    <!-- 节点 -->
    <section class="page" id="page-nodes">
      <div class="card">
        <h2>节点列表 <span class="tag" id="nodes-count">0</span>
          <span class="right">
            <select class="i" id="node-select" style="width:200px"><option value="auto">自动优选（auto）</option></select>
            <button class="btn primary" id="node-apply">切换</button>
            <button class="btn" id="lat-tcp">测速</button>
            <button class="btn" id="lat-real">真连接测速</button>
          </span></h2>
        <table><thead><tr><th style="width:26px"></th><th>名称</th><th>协议</th><th>服务器</th><th style="width:74px">TCP</th><th style="width:74px">真连</th></tr></thead>
        <tbody id="node-body"></tbody></table>
        <p class="hint" id="node-empty" style="display:none;margin:10px 0 0">还没有节点，先去「订阅」导入。</p>
        <p class="hint" style="margin:10px 0 0">绿点表示当前策略组正在使用该节点；切换优先走 Clash API 热切换，不重启内核。标「需 mihomo/cronet」的是 naive 节点：mihomo 要 1.19.36 以上（旧版会整个内核起不来），sing-box 要换成带 cronet 库的构建。</p>
        <p class="hint" style="margin:6px 0 0"><b>测速</b>：TCP = 只握手测连通性，不占流量；真连 = 经内核真发一次请求（只有当前内核在跑时才有数）。带「优选池」标记的节点是负载均衡组里的成员——选「负载均衡（balance）」后会在池子里按连接轮询，不会一直压在一个节点上（sing-box 没有 load-balance 出站，它那边按自动优选走）。</p>
        <div id="traffic-box" style="margin-top:12px"></div>
      </div>
    </section>

    <!-- 设置 -->
    <section class="page" id="page-settings">
      <div class="card">
        <h2>基础设置</h2>
        <div class="grid">
          <div><label class="f">当前内核</label><select class="i" id="set-core">
            <option value="sing-box">sing-box</option>
            <option value="mihomo">mihomo</option>
          </select></div>
          <div><label class="f">代理模式</label><select class="i" id="set-mode">
            <option value="rule">规则代理（国内直连）</option>
            <option value="global">全局代理（全走代理）</option>
            <option value="direct">直连（不代理）</option>
          </select></div>
          <div><label class="f">面板名称</label><input class="i" id="set-name" maxlength="24" placeholder="opensingbox"></div>
          <div><label class="f">面板端口</label><input class="i" id="set-port" type="number" min="1" max="65535"></div>
          <div><label class="f">直连 DNS</label><input class="i" id="set-dns-direct"></div>
          <div><label class="f">代理 DNS</label><input class="i" id="set-dns-proxy"></div>
          <div><label class="f">TUN 网段</label><input class="i" id="set-tun-addr"></div>
        </div>
        <div class="row" style="margin-top:12px">
          <button class="btn primary" id="set-save">保存设置</button>
          <span class="hint">改端口后面板会重启一次，要用新端口重新打开；换内核会自动重启内核</span>
        </div>
      </div>
      <div class="card">
        <h2>黑白名单（域名 / IP / 进程） <span class="tag" id="lists-count">0 条</span></h2>
        <p class="hint" style="margin:0 0 4px">按域名或 IP 强制走代理 / 强制直连，优先级高于代理模式（直连模式下全部直连，名单不生效）。
          局域网段（127/8、10/8、172.16/12、192.168/16、100.64/10、fe80::/10）已经内置直连，不用再写。</p>
        <div class="grid">
          <div><label class="f">强制走代理的域名</label>
            <textarea class="i" id="list-proxy-dom" rows="5" placeholder="google.com&#10;*.openai.com&#10;github.com"></textarea></div>
          <div><label class="f">强制直连的域名</label>
            <textarea class="i" id="list-direct-dom" rows="5" placeholder="taobao.com&#10;bilibili.com&#10;company.internal"></textarea></div>
          <div><label class="f">强制走代理的 IP / 网段</label>
            <textarea class="i" id="list-proxy-cidr" rows="4" placeholder="8.8.8.8&#10;1.1.1.0/24"></textarea></div>
          <div><label class="f">强制直连的 IP / 网段</label>
            <textarea class="i" id="list-direct-cidr" rows="4" placeholder="192.168.31.0/24&#10;203.0.113.9"></textarea></div>
          <div><label class="f">强制走代理的进程</label>
            <textarea class="i" id="list-proxy-proc" rows="4" placeholder="telegram&#10;/usr/bin/curl"></textarea></div>
          <div><label class="f">强制直连的进程</label>
            <textarea class="i" id="list-direct-proc" rows="4" placeholder="qbit-torrent&#10;steam"></textarea></div>
        </div>
        <p class="hint" style="margin:8px 0 0">每行一条。域名写成 <code>example.com</code> 会连子域名一起匹配（等于 *.example.com），IP 可以写单个地址或 CIDR。
          进程写名字（<code>telegram</code>）或完整路径（<code>/usr/bin/curl</code>），进程规则最优先；只有经过 TUN 的连接才认得出进程，UDP 可能识别不到。</p>
        <div class="row" style="margin-top:10px">
          <button class="btn primary" id="lists-save">保存名单并生效</button>
          <span class="hint">保存后重新生成配置并重启内核</span>
        </div>
      </div>
      <div class="card">
        <h2>IP 段限速 <span class="tag" id="limit-count">0 条</span></h2>
        <p class="hint" style="margin:0 0 4px">按局域网里设备的 IP 限速，走系统 tc（htb），和用哪个内核无关；换内核不影响，改完立刻下发。
          下行 = 路由器发给这台设备，上行 = 这台设备发给路由器（上行借助 ifb0）。</p>
        <div class="grid">
          <div><label class="f">限速网卡（留空＝默认路由网卡，当前 <span id="limit-dev">-</span>）</label>
            <input class="i" id="limit-device" placeholder="br-lan / eth1"></div>
          <div><label class="f">每行：IP或网段 下行kbps 上行kbps（0 表示不限）</label>
            <textarea class="i" id="limit-rules" rows="5" placeholder="192.168.1.50 2000 500&#10;192.168.1.0/24 20000 0"></textarea></div>
        </div>
        <p class="hint" style="margin:8px 0 0">只用走 LAN 的流量限速，TUN 内部流量不参与；需要 root 与 <code>ifb</code> 模块（OpenWrt 一般自带）。</p>
        <div class="row" style="margin-top:10px">
          <button class="btn primary" id="limit-save">保存并下发限速</button>
          <button class="btn" id="limit-clear">全部撤掉</button>
          <span class="hint">撤掉只清理 tc 规则，配置里的条目保留</span>
        </div>
      </div>
      <div class="card">
        <h2>版本更新 <span class="tag" id="upd-badge">-</span>
          <span class="right"><button class="btn" id="upd-check">检查更新</button></span></h2>
        <div class="grid">
          <div class="kv"><span>面板版本</span><b style="font-size:14px" id="upd-panel">-</b></div>
          <div class="kv"><span>sing-box</span><b style="font-size:14px" id="upd-sb">-</b></div>
          <div class="kv"><span>mihomo</span><b style="font-size:14px" id="upd-mh">-</b></div>
          <div class="kv"><span>最新面板</span><b style="font-size:14px" id="upd-latest">-</b></div>
        </div>
        <div class="row" style="margin-top:12px">
          <span class="hint">更新通道</span>
          <select class="i" id="upd-mirror" style="width:220px"></select>
          <input class="i" id="upd-version" placeholder="指定版本（可空，如 v0.1.2）" style="width:200px">
          <button class="btn primary" id="upd-run">一键更新（面板 + 内核）</button>
          <button class="btn" id="upd-panel-only">只更新面板</button>
          <button class="btn" id="upd-core-only">只更新内核</button>
        </div>
        <p class="hint" id="upd-hint" style="margin:10px 0 0">更新会替换 bin/opensingbox（旧文件备份成 .bak）并自动重启面板；内核更新到本面板配套的 sing-box / mihomo 版本。国内直连 GitHub 往往被重置，默认走 gh-proxy.com 镜像。</p>
        <pre id="upd-log" style="display:none;margin:10px 0 0">-</pre>
        <p class="hint" id="upd-notes" style="display:none;white-space:pre-wrap;margin:10px 0 0"></p>
      </div>
      <div class="card">
        <h2>面板密码</h2>
        <div class="row">
          <input class="i grow" id="set-pass" type="password" autocomplete="new-password" placeholder="至少 6 位">
          <button class="btn" id="pass-save">修改密码</button>
        </div>
        <p class="hint" style="margin:10px 0 0">改密码后所有已登录会话立即失效。</p>
      </div>
    </section>

    <!-- 日志 -->
    <section class="page" id="page-logs">
      <div class="card">
        <h2>内核日志
          <span class="right"><span class="hint" id="log-info"></span><button class="btn" id="log-refresh">刷新</button></span></h2>
        <pre id="log">点「刷新」读取</pre>
      </div>
    </section>
  </main>
</div>
<div class="toast" id="toast"></div>
<script>
const $=s=>document.querySelector(s);
const $$=s=>Array.from(document.querySelectorAll(s));
const toast=(m,err)=>{const t=$('#toast');t.textContent=m;t.className='toast show'+(err?' err':'');setTimeout(()=>t.className='toast',2600)};

async function api(path,opt={}){
  opt.headers=Object.assign({'Content-Type':'application/json'},opt.headers||{});
  const r=await fetch(path,opt);
  if(r.status===401){location.href='/login';throw new Error('未登录')}
  if(r.status===409){location.href='/login';throw new Error('需要初始化')}
  const ct=r.headers.get('content-type')||'';
  const body=ct.includes('json')?await r.json():await r.text();
  if(!r.ok){const e=(body&&body.error)||('HTTP '+r.status);toast(e,true);throw new Error(e)}
  return body;
}

/* ---------- 路由 ---------- */
const PAGES=['overview','sub','nodes','settings','logs'];
function go(page){
  if(PAGES.indexOf(page)<0)page='overview';
  $$('.page').forEach(p=>p.classList.toggle('on',p.id==='page-'+page));
  $$('.nav').forEach(n=>n.classList.toggle('on',n.dataset.page===page));
  $$('.tab').forEach(t=>t.classList.toggle('on',t.dataset.page===page));
  if(location.hash!=='#/'+page)history.replaceState(null,'','#/'+page);
  if(page==='logs')loadLogs().catch(()=>{});
}
$$('.nav,.tab').forEach(el=>el.onclick=()=>go(el.dataset.page));
window.addEventListener('hashchange',()=>go((location.hash||'').replace('#/','')));

/* ---------- 状态 ---------- */
async function loadStatus(){
  const s=await api('/api/status');
  const state=s.running?'运行中':'已停止';
  $('#f-state').textContent=state;
  $('#f-dot').className='dot '+(s.running?'on':'off');
  $('#f-core').textContent=s.core||'sing-box';
  $('#f-ver').textContent=s.core_version||'-';
  $('#f-init').textContent=s.init||'-';
  $('#f-port').textContent=s.panel_port;
  $('#f-nodes').textContent=s.nodes;
  $('#ov-core').textContent=s.core_version||'未运行';
  $('#ov-nodes').textContent=s.nodes;
  $('#ov-port').textContent=s.panel_port;
  $('#ov-init').textContent=s.init||'-';
  $('#ov-badge').textContent=s.running?'内核运行中':'内核已停止';
  const pol=s.selected||'auto';
  const polName=pol==='auto'?'自动优选（auto）':(pol==='balance'?'负载均衡（balance）':pol);
  $('#ov-policy').textContent=polName;
  const gs=(s.groups||[]).map(g=>g.name).join(' / ');
  $('#ov-groups').textContent=gs?gs+'（统一走当前策略）':'-';
  $('#ov-subtime').textContent=s.sub_updated||'未更新';
  $('#ov-selected').textContent='当前选择：'+polName+(pol==='balance'?'（优选池 '+((s.balance_pool)||0)+' 个节点轮询）':'');
  $('#tab-nodes').textContent=s.nodes;
  $('#nav-nodes').textContent=s.nodes;
  $('#nodes-count').textContent=s.nodes;
  $('#sub-cur').textContent=s.sub_url||((s.subs||0)>0?('多源合并（'+s.subs+' 个源）'):'未设置');
  $('#sub-time').textContent=s.sub_updated||'-';
  $('#sub-nodes').textContent=s.nodes;
  if(!$('#sub-url').value)$('#sub-url').value=s.sub_url||'';
  // 内核选择：不可用的内核标灰，naive 节点数量提示
  store_core=s.core||'sing-box';
  $('#core-select').value=s.core||'sing-box';
  $('#set-core').value=s.core||'sing-box';
  $('#ov-coret').textContent=(s.core||'sing-box')+' 运行时';
  (s.cores||[]).forEach(c=>{
    ['#core-select','#set-core'].forEach(id=>{
      const o=$(id).querySelector('option[value="'+c.name+'"]');
      if(o){o.disabled=!c.installed;o.textContent=c.name+(c.installed?'':'（未安装）')}
    });
  });
  if(s.core==='mihomo'&&!s.naive_mihomo){
    $('#core-hint').textContent=s.nodes_mihomo>0?'有 '+s.nodes_mihomo+' 个 naive 节点跑不了：当前 mihomo 低于 1.19.36，升级后即可用':'当前 mihomo 低于 1.19.36，naive 节点会被跳过';
  }else if(s.core!=='mihomo'&&!s.naive_singbox){
    $('#core-hint').textContent=s.nodes_mihomo>0?'有 '+s.nodes_mihomo+' 个 naive 节点当前内核跑不了：换成带 cronet 的 sing-box，或升级 mihomo 后切过去':'当前 sing-box 缺 cronet 库，naive 节点会被跳过';
  }else if(s.core==='mihomo'&&s.naive_mihomo){
    $('#core-hint').textContent='当前 mihomo 原生支持 naive（1.19.36+）';
  }else if(s.core!=='mihomo'&&s.naive_singbox){
    $('#core-hint').textContent='当前 sing-box 支持 naive（cronet 可用）';
  }else{
    $('#core-hint').textContent='naive 节点：mihomo 1.19.36+ 原生支持；sing-box 需要带 naive 出站的构建';
  }
  // 代理模式：侧栏 + 概览分段按钮 + 设置页下拉
  store_mode=s.mode||'rule';
  $('#f-mode').textContent=s.mode_label||'规则代理';
  $('#set-mode').value=store_mode;
  $$('#mode-seg button').forEach(b=>b.classList.toggle('on',b.dataset.mode===store_mode));
  return s;
}

async function loadSettings(){
  const s=await api('/api/settings');
  $('#set-core').value=s.core||'sing-box';
  $('#set-mode').value=s.mode||'rule';
  $('#set-name').value=s.panel_name||'';
  $('#set-port').value=s.panel_port;
  $('#set-dns-direct').value=s.dns.direct;
  $('#set-dns-proxy').value=s.dns.proxy;
  $('#set-tun-addr').value=s.tun.address;
  const L=s.lists||{};
  $('#list-proxy-dom').value=(L.proxy_domains||[]).join('\n');
  $('#list-direct-dom').value=(L.direct_domains||[]).join('\n');
  $('#list-proxy-cidr').value=(L.proxy_cidrs||[]).join('\n');
  $('#list-direct-cidr').value=(L.direct_cidrs||[]).join('\n');
  $('#list-proxy-proc').value=(L.proxy_procs||[]).join('\n');
  $('#list-direct-proc').value=(L.direct_procs||[]).join('\n');
  const n=(L.proxy_domains||[]).length+(L.direct_domains||[]).length
    +(L.proxy_cidrs||[]).length+(L.direct_cidrs||[]).length
    +(L.proxy_procs||[]).length+(L.direct_procs||[]).length;
  $('#lists-count').textContent=n+' 条';
  const lim=s.limits||{};
  $('#limit-device').value=lim.device||'';
  $('#limit-dev').textContent=s.rate_dev||'-';
  const rs=lim.rules||[];
  $('#limit-rules').value=rs.map(r=>r.cidr+' '+(r.down||0)+' '+(r.up||0)).join('\n');
  $('#limit-count').textContent=rs.length+' 条';
}

/* ---------- 订阅源与对外订阅 ---------- */
async function loadSubs(){
  const d=await api('/api/subs');
  const list=$('#src-list');list.innerHTML='';
  (d.sources||[]).forEach(src=>{
    const row=document.createElement('div');row.className='src'+(src.disabled?' off':'');
    const nm=document.createElement('span');nm.className='nm';nm.textContent=src.name||'未命名';
    const u=document.createElement('span');u.className='u';u.textContent=src.url;
    const c=document.createElement('span');c.className='c';c.textContent=(src.count||0)+' 个节点';
    const t=document.createElement('button');t.className='btn';t.textContent=src.disabled?'启用':'停用';
    t.onclick=()=>subsAction({action:'toggle',id:src.id}).then(loadSubs).catch(()=>{});
    const del=document.createElement('button');del.className='btn danger';del.textContent='删除';
    del.onclick=()=>{if(confirm('删除订阅源「'+(src.name||'')+'」？已合并的节点不会被删，直到下次合并'))subsAction({action:'del',id:src.id}).then(loadSubs).catch(()=>{})};
    row.append(nm,u,c,t,del);list.appendChild(row);
  });
  $('#src-empty').style.display=(d.sources||[]).length?'none':'block';
  $('#src-count').textContent=(d.sources||[]).length+' 条';
  const h=location.hostname;
  const origin=(h==='localhost'||h==='127.0.0.1'||h==='::1')&&d.lan?d.lan:location.origin;
  const base=origin+(d.path||'/sub/');
  $('#feed-plain').value=base;
  $('#feed-clash').value=base+'?target=clash';
}

async function subsAction(payload){
  const r=await api('/api/subs',{method:'POST',body:JSON.stringify(payload)});
  if(payload.action==='merge'){
    toast('合并完成，共 '+r.added+' 个节点');
    if((r.errors||[]).length)setTimeout(()=>toast(r.errors.join('；'),true),1400);
    if(r.warn)setTimeout(()=>toast(r.warn,true),2600);
    loadStatus().catch(()=>{});loadNodes().catch(()=>{});
  }
  return r;
}

function latCell(ms,err){
  const td=document.createElement('td');
  td.className='mono';
  if(ms>0){
    td.textContent=ms+' ms';
    td.style.color=ms<200?'#0a8f3c':(ms<500?'#b8860b':'#c0392b');
  }else if(err){
    td.textContent='超时';
    td.style.color='#c0392b';
  }else{
    td.textContent='—';td.style.color='#999';
  }
  return td;
}

let lastNodes=[];
async function loadNodes(){
  const d=await api('/api/nodes');
  lastNodes=d.nodes||[];
  const sel=$('#node-select');
  sel.innerHTML='<option value="auto">自动优选（auto）</option><option value="balance">负载均衡（balance）</option>';
  const tb=$('#node-body');tb.innerHTML='';
  d.nodes.forEach(n=>{
    const o=document.createElement('option');o.value=n.tag;o.textContent=n.tag+(n.usable===false?'（需 mihomo/cronet）':'');if(n.selected)o.selected=true;sel.appendChild(o);
    const tr=document.createElement('tr');if(n.selected)tr.className='sel';
    const td0=document.createElement('td');
    const dot=document.createElement('span');dot.className='dot '+(n.selected?'on':'');td0.appendChild(dot);
    const nm=document.createElement('div');nm.className='nm';
    const sp=document.createElement('span');sp.textContent=n.tag;
    nm.appendChild(sp);
    if(n.usable===false){
      const w=document.createElement('span');w.className='tag';w.textContent='需 mihomo 或 cronet';nm.appendChild(w);
    }
    if(n.pool){
      const w=document.createElement('span');w.className='tag';w.textContent='优选池';nm.appendChild(w);
    }
    const td1=document.createElement('td');td1.appendChild(nm);
    const td2=document.createElement('td');td2.className='mono';td2.textContent=n.type;
    const td3=document.createElement('td');td3.className='mono';td3.textContent=n.server;
    tr.append(td0,td1,td2,td3,latCell(n.tcp||0,n.lat_err),latCell(n.real||0,n.lat_err));tb.appendChild(tr);
  });
  if(d.selected==='auto'||!d.selected)sel.value='auto';
  else sel.value=d.selected;
  renderTraffic(d.groups||[]);
  $('#node-empty').style.display=d.nodes.length?'none':'block';
  $('#nodes-count').textContent=d.nodes.length;
  $('#tab-nodes').textContent=d.nodes.length;
  $('#nav-nodes').textContent=d.nodes.length;
}

async function loadLogs(){
  const d=await api('/api/logs?lines=300');
  $('#log').textContent=d.log||'（暂无日志）';
  $('#log-info').textContent='更新于 '+new Date().toLocaleTimeString();
}

/* ---------- 交互 ---------- */
$('#refresh').onclick=()=>{loadStatus().catch(()=>{});loadNodes().catch(()=>{});toast('已刷新')};
$('#f-restart').onclick=async()=>{await api('/api/core/restart',{method:'POST'});toast('内核已重启');loadStatus().catch(()=>{})};
$('#c-start').onclick=async()=>{await api('/api/core/start',{method:'POST'});toast('内核已启动');loadStatus().catch(()=>{})};
$('#c-restart').onclick=async()=>{await api('/api/core/restart',{method:'POST'});toast('内核已重启');loadStatus().catch(()=>{})};
$('#c-stop').onclick=async()=>{if(!confirm('停止内核后整机代理会中断，继续？'))return;await api('/api/core/stop',{method:'POST'});toast('内核已停止');loadStatus().catch(()=>{})};
const switchCore=async(next)=>{
  if(next===store_core)return toast('已经是 '+next+' 内核');
  toast('正在切换到 '+next+' 内核…');
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({core:next})});
  if(r.warn)toast(r.warn,true);else toast('已切换到 '+next);
  await loadStatus().catch(()=>{});loadNodes().catch(()=>{});
};
let store_core='';
let store_mode='';
$('#core-apply').onclick=()=>switchCore($('#core-select').value);
const switchMode=async(next)=>{
  if(next===store_mode)return toast('已经是'+({rule:'规则代理',global:'全局代理',direct:'直连'})[next]);
  toast('正在切换到'+({rule:'规则代理',global:'全局代理',direct:'直连'})[next]+'…');
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({mode:next})});
  if(r.warn)toast(r.warn,true);else toast('代理模式：'+r.mode_label);
  loadStatus().catch(()=>{});
};
$$('#mode-seg button').forEach(b=>b.onclick=()=>switchMode(b.dataset.mode));
$('#src-add').onclick=async()=>{
  const url=$('#src-url').value.trim();if(!url)return toast('先填订阅链接',true);
  await subsAction({action:'add',name:$('#src-name').value.trim(),url});
  $('#src-url').value='';$('#src-name').value='';
  toast('已添加订阅源');loadSubs().catch(()=>{});
};
$('#src-merge').onclick=async()=>{
  if(!confirm('会重新拉取全部启用的订阅源并覆盖当前节点，继续？'))return;
  toast('正在拉取并合并…');
  await subsAction({action:'merge'});
  loadSubs().catch(()=>{});
};
$('#feed-reset').onclick=async()=>{
  if(!confirm('重置后旧订阅地址立即失效，继续？'))return;
  await subsAction({action:'reset_token'});
  toast('订阅口令已重置');loadSubs().catch(()=>{});
};
$$('[data-copy]').forEach(b=>b.onclick=async()=>{
  const el=$(b.dataset.copy);if(!el||!el.value)return;
  try{await navigator.clipboard.writeText(el.value);toast('已复制')}catch(e){el.select();toast('请手动复制（浏览器不允许自动复制）',true)}
});
$('#sub-fetch').onclick=async()=>{
  const url=$('#sub-url').value.trim();if(!url)return toast('先填订阅链接',true);
  toast('正在拉取订阅…');
  const r=await api('/api/sub',{method:'POST',body:JSON.stringify({url})});
  toast('导入 '+r.added+' 个节点'+(r.skipped?'，跳过 '+r.skipped:''));
  if(r.warn)setTimeout(()=>toast(r.warn,true),1200);
  loadStatus().catch(()=>{});loadNodes().catch(()=>{});
};
$('#sub-update').onclick=async()=>{
  toast('正在更新订阅…');
  const r=await api('/api/sub',{method:'POST',body:JSON.stringify({update:true})});
  toast('已更新 '+r.added+' 个节点');
  if(r.warn)setTimeout(()=>toast(r.warn,true),1200);
  loadStatus().catch(()=>{});loadNodes().catch(()=>{});
};
$('#sub-paste').onclick=async()=>{
  const text=$('#sub-text').value.trim();if(!text)return toast('先粘贴内容',true);
  const r=await api('/api/sub',{method:'POST',body:JSON.stringify({text})});
  toast('导入 '+r.added+' 个节点'+(r.skipped?'，跳过 '+r.skipped:''));
  if(r.warn)setTimeout(()=>toast(r.warn,true),1200);
  loadStatus().catch(()=>{});loadNodes().catch(()=>{});
};
$('#node-apply').onclick=async()=>{
  const tag=$('#node-select').value;
  const r=await api('/api/nodes/select',{method:'POST',body:JSON.stringify({tag})});
  if(r.warn){toast(r.warn,true)}else{toast('已切换到 '+tag+(r.live?'（热切换）':'（已重启内核）'))}
  loadNodes().catch(()=>{});loadStatus().catch(()=>{});
};

/* 测速：tcp 只握手，real 经内核真发请求 */
async function runLatency(mode,btn){
  const old=btn.textContent;btn.disabled=true;btn.textContent='测速中…';
  try{
    const r=await api('/api/latency',{method:'POST',body:JSON.stringify({mode})});
    toast((mode==='tcp'?'TCP 测速':'真连接测速')+'完成：'+r.ok+' 个通 / '+r.fail+' 个没通');
  }catch(e){}
  btn.disabled=false;btn.textContent=old;
  await loadNodes();
}
$('#lat-tcp').onclick=()=>runLatency('tcp',$('#lat-tcp'));
$('#lat-real').onclick=()=>runLatency('real',$('#lat-real'));

/* 分流策略：每类流量一个下拉，可单独指定出口（跟随当前策略 / 直连 / 自动优选 / 负载均衡 / 指定节点） */
function outLabel(v){
  if(v==='follow')return '跟随当前策略';
  if(v==='direct')return '直连';
  if(v==='auto')return '自动优选（auto）';
  if(v==='balance')return '负载均衡（balance）';
  return v;
}

function renderTraffic(groups){
  const box=$('#traffic-box');if(!box)return;
  if(!groups.length){box.innerHTML='';return}
  const wrap=document.createElement('div');
  const head=document.createElement('div');
  head.className='hint';
  head.innerHTML='<b>分流策略</b>（每类可单独指定出口；「跟随当前策略」= 跟节点页上面选的策略走）';
  head.style.margin='0 0 8px';
  wrap.appendChild(head);
  const tb=document.createElement('table');
  tb.innerHTML='<thead><tr><th style="width:150px">流量类别</th><th style="width:230px">出口</th><th>当前生效</th></tr></thead>';
  const body=document.createElement('tbody');
  groups.forEach(g=>{
    const tr=document.createElement('tr');
    const td0=document.createElement('td');td0.textContent=g.name;
    const td1=document.createElement('td');
    const sel=document.createElement('select');sel.className='i';sel.style.width='220px';
    const opts=[['follow','跟随当前策略'],['direct','直连'],['auto','自动优选（auto）'],['balance','负载均衡（balance）']];
    opts.forEach(([v,t])=>{const o=document.createElement('option');o.value=v;o.textContent=t;sel.appendChild(o)});
    const grp=document.createElement('optgroup');grp.label='指定节点';
    (lastNodes||[]).forEach(n=>{const o=document.createElement('option');o.value=n.tag;o.textContent=n.tag;grp.appendChild(o)});
    sel.appendChild(grp);
    sel.value=g.route||'follow';
    sel.onchange=async()=>{
      const r=await api('/api/traffic',{method:'POST',body:JSON.stringify({group:g.name,out:sel.value})});
      if(r.warn){toast(r.warn,true)}else{toast(g.name+' 出口已改为 '+outLabel(sel.value))}
      loadNodes().catch(()=>{});
    };
    td1.appendChild(sel);
    const td2=document.createElement('td');td2.className='mono';td2.textContent=outLabel(g.out||'auto');
    tr.append(td0,td1,td2);body.appendChild(tr);
  });
  tb.appendChild(body);
  wrap.appendChild(tb);
  box.innerHTML='';box.appendChild(wrap);
}
const linesOf=id=>$(id).value.split('\n').map(x=>x.trim()).filter(Boolean);
$('#lists-save').onclick=async()=>{
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({
    lists:{
      proxy_domains:linesOf('#list-proxy-dom'),
      direct_domains:linesOf('#list-direct-dom'),
      proxy_cidrs:linesOf('#list-proxy-cidr'),
      direct_cidrs:linesOf('#list-direct-cidr'),
      proxy_procs:linesOf('#list-proxy-proc'),
      direct_procs:linesOf('#list-direct-proc')
    }
  })});
  toast('名单已保存并生效');
  if(r.warn)toast(r.warn,true);
  loadSettings().catch(()=>{});loadStatus().catch(()=>{});
};
$('#limit-save').onclick=async()=>{
  const rules=[];
  for(const ln of linesOf('#limit-rules')){
    const f=ln.split(/[\s,]+/).filter(Boolean);
    if(f.length<2)return toast('这一行看不懂：'+ln,true);
    rules.push({cidr:f[0],down:parseInt(f[1],10)||0,up:parseInt(f[2],10)||0});
  }
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({
    limits:{device:$('#limit-device').value.trim(),rules}
  })});
  if(r.limits_error){toast('配置已存，但下发失败：'+r.limits_error,true);}
  else{toast('限速已下发');}
  loadSettings().catch(()=>{});
};
$('#limit-clear').onclick=async()=>{
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({limits:{device:$('#limit-device').value.trim(),rules:[]}})});
  if(r.limits_error)toast(r.limits_error,true);else toast('已撤掉限速');
  loadSettings().catch(()=>{});
};
$('#set-save').onclick=async()=>{
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({
    core:$('#set-core').value,
    mode:$('#set-mode').value,
    panel_name:$('#set-name').value.trim(),
    panel_port:parseInt($('#set-port').value,10),
    dns:{direct:$('#set-dns-direct').value.trim(),proxy:$('#set-dns-proxy').value.trim()},
    tun:{address:$('#set-tun-addr').value.trim()}
  })});
  toast('已保存');
  if(r.name_changed&&r.panel_name){applyName(r.panel_name);}
  if(r.core_changed)toast('内核已切换到 '+r.core);
  if(r.mode_changed)toast('代理模式：'+r.mode_label);
  if(r.warn)toast(r.warn,true);
  loadStatus().catch(()=>{});
  if(r.panel_restart){
    const p=parseInt($('#set-port').value,10);
    const url=location.protocol+'//'+location.hostname+':'+p+'/admin';
    alert('端口已改成 '+p+'，面板正在重启。确定后 2 秒自动跳到新地址；没跳成功就手动打开 '+url);
    setTimeout(()=>{location.href=url},2000);
  }
};
$('#pass-save').onclick=async()=>{
  const v=$('#set-pass').value;if(v.length<6)return toast('至少 6 位',true);
  await api('/api/password',{method:'POST',body:JSON.stringify({new:v})});
  toast('密码已更新');$('#set-pass').value='';
};
$('#log-refresh').onclick=()=>loadLogs().catch(()=>{});
$('#logout').onclick=async()=>{await api('/api/logout',{method:'POST'});location.href='/login'};
$('#collapse').onclick=()=>{const s=$('#side');s.classList.toggle('mini-mode');$('#collapse').textContent=s.classList.contains('mini-mode')?'›':'‹'};

/* ---------- 版本更新 ---------- */
async function loadUpdate(force){
  const d=await api('/api/update'+(force?'?force=1':''));
  $('#upd-panel').textContent=d.panel_version||'-';
  const sb=d.singbox||{},mh=d.mihomo||{};
  $('#upd-sb').textContent=(sb.installed||'未安装')+(sb.target?' → '+sb.target:'');
  $('#upd-mh').textContent=(mh.installed||'未安装')+(mh.target?' → '+mh.target:'');
  $('#upd-latest').textContent=d.latest||d.cached_latest||'-';
  const sel=$('#upd-mirror');
  if(!sel.options.length){
    ['',...(d.mirrors||[])].forEach(m=>{const o=document.createElement('option');o.value=m;o.textContent=m||'直连 GitHub';sel.appendChild(o)});
  }
  if(d.mirror!==undefined)sel.value=d.mirror||'';
  const badge=$('#upd-badge');
  if(d.error)badge.textContent='检查失败';
  else if(d.panel_has_update||d.core_has_update)badge.textContent='有新版本 '+(d.latest||'');
  else badge.textContent='已是最新';
  if(d.error)$('#upd-hint').textContent='检查更新失败：'+d.error+'（换镜像，或直接填「指定版本」再点更新）';
  if(d.notes){const n=$('#upd-notes');n.textContent=d.notes;n.style.display='block'}
  return d;
}
async function runUpdate(panel,core){
  if(panel&&!confirm('更新面板会替换当前二进制并重启面板服务，过程中页面会短暂断开，继续？'))return;
  const log=$('#upd-log');log.style.display='block';log.textContent='开始…';
  toast('正在更新，内核较大可能要几分钟');
  try{
    const r=await api('/api/update',{method:'POST',body:JSON.stringify({
      panel,core,version:$('#upd-version').value.trim(),mirror:$('#upd-mirror').value
    })});
    log.textContent=(r.log||[]).join('\n')||'（没有日志）';
    toast(r.ok?'更新完成':'部分失败，看下面日志',!r.ok);
    if(r.panel_updated)setTimeout(()=>{log.textContent+='\n\n面板正在重启，几秒后请刷新页面。'},900);
    else loadUpdate(true).catch(()=>{});
  }catch(e){log.textContent+='\n失败：'+e.message}
}
$('#upd-check').onclick=()=>loadUpdate(true).catch(()=>{});
$('#upd-run').onclick=()=>runUpdate(true,true);
$('#upd-panel-only').onclick=()=>runUpdate(true,false);
$('#upd-core-only').onclick=()=>runUpdate(false,true);

/* 面板名称改了即时生效，不用刷新页面 */
function applyName(name){
  if(!name)return;
  document.title=name+' 控制台';
  document.querySelectorAll('.bname').forEach(el=>el.textContent=name);
}

/* ---------- 启动 ---------- */
go((location.hash||'').replace('#/','')||'overview');
loadStatus().catch(()=>{});
loadUpdate().catch(()=>{});
loadSettings().catch(()=>{});
loadNodes().catch(()=>{});
loadSubs().catch(()=>{});
setInterval(()=>loadStatus().catch(()=>{}),10000);
</script></body></html>`
