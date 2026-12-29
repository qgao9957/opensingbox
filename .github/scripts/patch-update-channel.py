#!/usr/bin/env python3
"""给 opensingbox 面板补上「版本更新」通道：注册 /api/update、设置页加卡片与前端逻辑。

幂等：已经打过的文件再跑一次不会重复插入。由 .github/workflows/patch-update-channel.yml
在 push 后自动执行，也可手动 `python3 .github/scripts/patch-update-channel.py .`。
"""
import io
import os
import sys

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')

ROUTE_ANCHOR = '\tmux.HandleFunc("/api/core/", sv.auth(sv.handleCore))\n'
ROUTE_LINE = '\tmux.HandleFunc("/api/update", sv.auth(sv.handleUpdate))\n'
CARD_MARKER = '      <div class="card">\n        <h2>面板密码</h2>\n'
BOOT_MARKER = '/* ---------- 启动 ---------- */\n'
BOOT_LINE = 'loadStatus().catch(()=>{});\n'

CARD = r"""      <div class="card">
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
"""
JS = r"""/* ---------- 版本更新 ---------- */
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

"""


def read(p):
    return io.open(p, encoding='utf-8').read()


def write(p, s):
    io.open(p, 'w', encoding='utf-8', newline='').write(s)


def do_server(s):
    if ROUTE_LINE.strip() in s:
        return s
    if ROUTE_ANCHOR not in s:
        raise SystemExit('server.go 里找不到 /api/core/ 注册锚点，可能已经改过路由写法')
    return s.replace(ROUTE_ANCHOR, ROUTE_ANCHOR + ROUTE_LINE, 1)


def do_ui(s):
    if 'id="upd-badge"' not in s:
        if CARD_MARKER not in s:
            raise SystemExit('ui.go 里找不到「面板密码」卡片锚点')
        s = s.replace(CARD_MARKER, CARD + CARD_MARKER, 1)
    if 'function loadUpdate(' not in s:
        if BOOT_MARKER not in s:
            raise SystemExit('ui.go 里找不到「启动」段锚点')
        s = s.replace(BOOT_MARKER, JS + BOOT_MARKER, 1)
    if 'loadUpdate().catch' not in s:
        i = s.index(BOOT_MARKER) + len(BOOT_MARKER)
        head, tail = s[:i], s[i:]
        if BOOT_LINE not in tail:
            raise SystemExit('ui.go 启动段里找不到 loadStatus 调用')
        s = head + tail.replace(BOOT_LINE, BOOT_LINE + 'loadUpdate().catch(()=>{});\n', 1)
    return s


def patch(rel, fn):
    p = os.path.join(ROOT, rel)
    old = read(p)
    new = fn(old)
    if new != old:
        write(p, new)
        print('已修改', rel)
    else:
        print('无需修改', rel)


patch('internal/panel/server.go', do_server)
patch('internal/panel/ui.go', do_ui)
