package panel

// 面板自带的最小 HTML 界面：未使用 zashboard 的部分（登录、订阅、节点、设置、日志）。

const authStyle = `
<style>
:root{--bg:#0e1116;--card:#161b22;--line:#232a35;--fg:#e6edf3;--dim:#8b949e;--acc:#3fb950;--warn:#d29922;--err:#f85149}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);font:14px/1.6 -apple-system,"Segoe UI","Noto Sans SC",system-ui,sans-serif}
.wrap{max-width:420px;margin:12vh auto;padding:0 20px}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:24px}
h1{font-size:18px;margin:0 0 4px}
p.sub{color:var(--dim);margin:0 0 20px;font-size:13px}
label{display:block;font-size:13px;color:var(--dim);margin:14px 0 6px}
input{width:100%;padding:10px 12px;border-radius:8px;border:1px solid var(--line);background:#0d1117;color:var(--fg);font-size:14px;outline:none}
input:focus{border-color:#388bfd}
button{width:100%;margin-top:18px;padding:10px;border:0;border-radius:8px;background:#238636;color:#fff;font-size:14px;cursor:pointer}
button:hover{background:#2ea043}
button:disabled{opacity:.6;cursor:default}
.msg{margin-top:12px;font-size:13px;min-height:20px;color:var(--err)}
.msg.ok{color:var(--acc)}
</style>`

const setupPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>opensingbox 初始化</title>` + authStyle + `</head>
<body><div class="wrap"><div class="card">
<h1>opensingbox 初始化</h1>
<p class="sub">第一次打开面板，先设置一个管理密码（至少 6 位）。</p>
<label>面板密码</label><input id="p1" type="password" autocomplete="new-password">
<label>再输一次</label><input id="p2" type="password" autocomplete="new-password">
<button id="go">设置密码并进入</button>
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
</script></body></html>`

const loginPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>opensingbox 登录</title>` + authStyle + `</head>
<body><div class="wrap"><div class="card">
<h1>opensingbox</h1>
<p class="sub">sing-box 路由器端面板</p>
<label>面板密码</label><input id="p" type="password" autocomplete="current-password">
<button id="go">登录</button>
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
<title>opensingbox</title>` + authStyle + `</head><body><div class="wrap"><div class="card">
<h1>前端还没装好</h1>
<p class="sub">面板服务已经在跑，但 <code>panel/web</code> 目录里没有 zashboard 静态文件。
重新跑一次安装脚本（或 update.sh）会把前端补上。管理接口可以直接访问 <a href="/admin" style="color:#58a6ff">/admin</a>。</p>
</div></div></body></html>`

const adminPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>opensingbox 控制台</title>
<style>
:root{--bg:#0e1116;--card:#161b22;--line:#232a35;--fg:#e6edf3;--dim:#8b949e;--acc:#3fb950;--warn:#d29922;--err:#f85149}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);font:14px/1.6 -apple-system,"Segoe UI","Noto Sans SC",system-ui,sans-serif}
header{display:flex;align-items:center;gap:12px;padding:14px 20px;border-bottom:1px solid var(--line);position:sticky;top:0;background:rgba(14,17,22,.92);backdrop-filter:blur(8px);z-index:5}
.logo{font-weight:600;letter-spacing:.3px}
.pill{font-size:12px;padding:2px 10px;border-radius:999px;border:1px solid var(--line);color:var(--dim)}
.pill.on{color:#0e1116;background:var(--acc);border-color:var(--acc)}
.pill.off{color:#fff;background:#8b3a3a;border-color:#8b3a3a}
header .sp{flex:1}
a.btn,button.btn{display:inline-block;padding:6px 12px;border-radius:8px;border:1px solid var(--line);background:#21262d;color:var(--fg);font-size:13px;cursor:pointer;text-decoration:none}
button.btn:hover,a.btn:hover{border-color:#388bfd}
button.btn.primary{background:#238636;border-color:#238636;color:#fff}
button.btn.danger{background:#8b2f2f;border-color:#8b2f2f;color:#fff}
main{max-width:1000px;margin:0 auto;padding:20px;display:grid;gap:16px}
.card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:18px}
.card h2{font-size:14px;margin:0 0 12px;color:var(--dim);font-weight:600;text-transform:uppercase;letter-spacing:.6px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.kv{background:#0d1117;border:1px solid var(--line);border-radius:10px;padding:12px}
.kv b{display:block;font-size:18px;font-weight:600}
.kv span{color:var(--dim);font-size:12px}
label{display:block;font-size:12px;color:var(--dim);margin:10px 0 6px}
input,textarea,select{width:100%;padding:9px 11px;border-radius:8px;border:1px solid var(--line);background:#0d1117;color:var(--fg);font-size:13px;outline:none;font-family:inherit}
textarea{min-height:110px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px}
input:focus,textarea:focus{border-color:#388bfd}
.row{display:flex;gap:10px;flex-wrap:wrap;align-items:center}
.row>*{flex:0 0 auto}
.row .grow{flex:1 1 240px}
table{width:100%;border-collapse:collapse;font-size:13px}
th,td{text-align:left;padding:8px 6px;border-bottom:1px solid var(--line)}
th{color:var(--dim);font-weight:500;font-size:12px}
td.mono{font-family:ui-monospace,Menlo,monospace;font-size:12px;color:var(--dim)}
tr.sel td{color:var(--acc)}
pre#log{background:#0d1117;border:1px solid var(--line);border-radius:10px;padding:12px;max-height:320px;overflow:auto;font-size:12px;margin:0;white-space:pre-wrap;word-break:break-all}
.hint{color:var(--dim);font-size:12px}
.toast{position:fixed;right:16px;bottom:16px;background:#21262d;border:1px solid var(--line);border-radius:10px;padding:10px 14px;font-size:13px;opacity:0;transition:.2s;max-width:360px}
.toast.show{opacity:1}
.toast.err{border-color:var(--err)}
</style></head><body>
<header>
  <span class="logo">opensingbox</span>
  <span class="pill" id="state">读取中…</span>
  <span class="sp"></span>
  <a class="btn" href="/ui/" target="_blank" rel="noreferrer">zashboard</a>
  <button class="btn" id="logout">退出</button>
</header>
<main>
  <section class="card">
    <h2>运行状态</h2>
    <div class="grid">
      <div class="kv"><b id="k-core">-</b><span>内核版本</span></div>
      <div class="kv"><b id="k-nodes">-</b><span>节点数</span></div>
      <div class="kv"><b id="k-port">-</b><span>面板端口</span></div>
      <div class="kv"><b id="k-init">-</b><span>服务管理</span></div>
    </div>
    <div class="row" style="margin-top:14px">
      <button class="btn" id="c-start">启动内核</button>
      <button class="btn" id="c-restart">重启内核</button>
      <button class="btn danger" id="c-stop">停止内核</button>
    </div>
  </section>

  <section class="card">
    <h2>订阅导入</h2>
    <label>订阅链接（机场 Clash / 通用订阅均可，支持 ss / vmess / vless / trojan / hysteria2 / tuic）</label>
    <div class="row">
      <input class="grow" id="sub-url" placeholder="https://example.com/api/v1/client/subscribe?token=...">
      <button class="btn primary" id="sub-fetch">拉取并应用</button>
    </div>
    <label>或者直接粘贴分享链接（每行一条，也可以整段 base64）</label>
    <textarea id="sub-text" placeholder="ss://...&#10;vmess://..."></textarea>
    <div class="row" style="margin-top:10px">
      <button class="btn" id="sub-paste">解析粘贴内容</button>
      <span class="hint" id="sub-info"></span>
    </div>
  </section>

  <section class="card">
    <h2>节点</h2>
    <div class="row">
      <select class="grow" id="node-select"><option value="auto">自动优选（auto）</option></select>
      <button class="btn" id="node-apply">切换</button>
    </div>
    <table style="margin-top:14px"><thead><tr><th>名称</th><th>协议</th><th>服务器</th></tr></thead><tbody id="node-body"></tbody></table>
    <p class="hint" id="node-empty" style="display:none">还没有节点，先在上面导入订阅。</p>
  </section>

  <section class="card">
    <h2>设置</h2>
    <div class="grid">
      <div>
        <label>面板端口</label>
        <input id="set-port" type="number" min="1" max="65535">
      </div>
      <div>
        <label>直连 DNS</label>
        <input id="set-dns-direct">
      </div>
      <div>
        <label>代理 DNS</label>
        <input id="set-dns-proxy">
      </div>
      <div>
        <label>TUN 网段</label>
        <input id="set-tun-addr">
      </div>
    </div>
    <label class="hint" style="margin-top:8px">改端口后面板会自动重启一次，需要重新打开新地址。</label>
    <div class="row" style="margin-top:10px"><button class="btn primary" id="set-save">保存设置</button></div>
    <hr style="border:0;border-top:1px solid var(--line);margin:18px 0">
    <label>修改面板密码（至少 6 位）</label>
    <div class="row"><input class="grow" id="set-pass" type="password" autocomplete="new-password"><button class="btn" id="pass-save">改密码</button></div>
  </section>

  <section class="card">
    <h2>内核日志</h2>
    <div class="row"><button class="btn" id="log-refresh">刷新</button><span class="hint" id="log-info"></span></div>
    <pre id="log" style="margin-top:10px">点刷新读取</pre>
  </section>
</main>
<div class="toast" id="toast"></div>
<script>
const $=s=>document.querySelector(s);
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
async function loadStatus(){
  const s=await api('/api/status');
  const st=$('#state');st.textContent=s.running?'运行中':'已停止';st.className='pill '+(s.running?'on':'off');
  $('#k-core').textContent=s.core_version||'-';
  $('#k-nodes').textContent=s.nodes;
  $('#k-port').textContent=s.panel_port;
  $('#k-init').textContent=s.init;
  if(!$('#sub-url').value)$('#sub-url').value=s.sub_url||'';
  if(s.sub_updated)$('#sub-info').textContent='上次更新：'+s.sub_updated;
  return s;
}
async function loadSettings(){
  const s=await api('/api/settings');
  $('#set-port').value=s.panel_port;
  $('#set-dns-direct').value=s.dns.direct;
  $('#set-dns-proxy').value=s.dns.proxy;
  $('#set-tun-addr').value=s.tun.address;
}
async function loadNodes(){
  const d=await api('/api/nodes');
  const sel=$('#node-select');sel.innerHTML='<option value="auto">自动优选（auto）</option>';
  const tb=$('#node-body');tb.innerHTML='';
  d.nodes.forEach(n=>{
    const o=document.createElement('option');o.value=n.tag;o.textContent=n.tag;if(n.selected)o.selected=true;sel.appendChild(o);
    const tr=document.createElement('tr');if(n.selected)tr.className='sel';
    tr.innerHTML='<td></td><td class="mono"></td><td class="mono"></td>';
    tr.children[0].textContent=n.tag;tr.children[1].textContent=n.type;tr.children[2].textContent=n.server;
    tb.appendChild(tr);
  });
  if(d.selected==='auto')sel.value='auto';
  $('#node-empty').style.display=d.nodes.length?'none':'block';
}
$('#c-start').onclick=async()=>{await api('/api/core/start',{method:'POST'});toast('内核已启动');loadStatus()};
$('#c-restart').onclick=async()=>{await api('/api/core/restart',{method:'POST'});toast('内核已重启');loadStatus()};
$('#c-stop').onclick=async()=>{if(!confirm('停止内核后整机代理会中断，继续？'))return;await api('/api/core/stop',{method:'POST'});toast('内核已停止');loadStatus()};
$('#sub-fetch').onclick=async()=>{
  const url=$('#sub-url').value.trim();if(!url)return toast('先填订阅链接',true);
  toast('正在拉取订阅…');
  const r=await api('/api/sub',{method:'POST',body:JSON.stringify({url})});
  toast('导入 '+r.added+' 个节点'+(r.skipped?'，跳过 '+r.skipped:''));
  if(r.warn)setTimeout(()=>toast(r.warn,true),1200);
  loadStatus();loadNodes();
};
$('#sub-paste').onclick=async()=>{
  const text=$('#sub-text').value.trim();if(!text)return toast('先粘贴内容',true);
  const r=await api('/api/sub',{method:'POST',body:JSON.stringify({text})});
  toast('导入 '+r.added+' 个节点'+(r.skipped?'，跳过 '+r.skipped:''));
  if(r.warn)setTimeout(()=>toast(r.warn,true),1200);
  loadStatus();loadNodes();
};
$('#node-apply').onclick=async()=>{
  const tag=$('#node-select').value;
  await api('/api/nodes/select',{method:'POST',body:JSON.stringify({tag})});
  toast('已切换到 '+tag);loadNodes();loadStatus();
};
$('#set-save').onclick=async()=>{
  const r=await api('/api/settings',{method:'PUT',body:JSON.stringify({
    panel_port:parseInt($('#set-port').value,10),
    dns:{direct:$('#set-dns-direct').value.trim(),proxy:$('#set-dns-proxy').value.trim()},
    tun:{address:$('#set-tun-addr').value.trim()}
  })});
  toast('已保存');
  if(r.warn)toast(r.warn,true);
  if(r.panel_restart){alert('端口已改，面板正在重启，请用新端口重新打开');}
};
$('#pass-save').onclick=async()=>{
  const v=$('#set-pass').value;if(v.length<6)return toast('至少 6 位',true);
  await api('/api/password',{method:'POST',body:JSON.stringify({new:v})});
  toast('密码已更新');$('#set-pass').value='';
};
$('#log-refresh').onclick=async()=>{
  const d=await api('/api/logs?lines=200');
  $('#log').textContent=d.log||'（暂无日志）';
  $('#log-info').textContent='更新于 '+new Date().toLocaleTimeString();
};
$('#logout').onclick=async()=>{await api('/api/logout',{method:'POST'});location.href='/login'};
loadStatus().catch(()=>{});loadSettings().catch(()=>{});loadNodes().catch(()=>{});
setInterval(()=>loadStatus().catch(()=>{}),10000);
</script></body></html>`
