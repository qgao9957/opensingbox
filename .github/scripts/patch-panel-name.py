#!/usr/bin/env python3
"""给面板补上「面板名称可改」：settings 增 panel_name、页面品牌名改成服务端注入、端口切换体验优化。

幂等：已经打过的文件再跑一次不会重复插入。由 .github/workflows/patch-panel-name.yml
在 push 后自动执行，也可手动 `python3 .github/scripts/patch-panel-name.py .`。
"""
import io
import os
import sys

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')
STORE = 'internal/store/store.go'
SERVER = 'internal/panel/server.go'
UI = 'internal/panel/ui.go'
LOG = 'CHANGELOG.md'


def read(rel):
    return io.open(os.path.join(ROOT, rel), encoding='utf-8').read()


def write(rel, s):
    io.open(os.path.join(ROOT, rel), 'w', encoding='utf-8', newline='').write(s)


def sub(s, old, new, tag, done=None):
    """替换一次；done 命中说明已经打过补丁，直接跳过。"""
    if done and done in s:
        return s
    if old not in s:
        raise SystemExit('patch-panel-name: 找不到锚点 -> ' + tag)
    return s.replace(old, new, 1)


# ---------------- store.go ----------------

STORE_CONST = '''// DefaultPanelPort 是新装时的默认面板端口。
const DefaultPanelPort = 3323

// DefaultPanelName 是新装时的默认面板名称。
const DefaultPanelName = "opensingbox"

// PanelNameMaxRunes 限制面板名称长度，太长的名字会把侧栏标题挤坏。
const PanelNameMaxRunes = 24

// NormalizePanelName 清洗面板名称：控制字符变空格、去掉首尾空白、超长截断，
// 空名字回落到默认值（面板抬头总得有个字）。
func NormalizePanelName(v string) string {
	v = strings.Map(func(r rune) rune {
		switch r {
		case 10, 13, 9: // 换行、回车、制表符都当空格
			return ' '
		}
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, v)
	v = strings.TrimSpace(v)
	if v == "" {
		return DefaultPanelName
	}
	if rs := []rune(v); len(rs) > PanelNameMaxRunes {
		v = strings.TrimSpace(string(rs[:PanelNameMaxRunes]))
	}
	return v
}'''


def do_store(s):
    s = sub(s, '// DefaultPanelPort 是新装时的默认面板端口。\nconst DefaultPanelPort = 3323',
            STORE_CONST, 'DefaultPanelPort 常量', done='func NormalizePanelName')
    s = sub(s, 'type Settings struct {\n\tVersion      int         `json:"version"`\n\tPanelPort    int         `json:"panel_port"`',
            'type Settings struct {\n\tVersion      int         `json:"version"`\n\tPanelName    string      `json:"panel_name"`\n\tPanelPort    int         `json:"panel_port"`',
            'Settings 结构', done='PanelName    string      `json:"panel_name"`')
    s = sub(s, '\treturn &Settings{\n\t\tVersion:   1,\n\t\tPanelPort: DefaultPanelPort,',
            '\treturn &Settings{\n\t\tVersion:   1,\n\t\tPanelName: DefaultPanelName,\n\t\tPanelPort: DefaultPanelPort,',
            'Default()', done='PanelName: DefaultPanelName')
    s = sub(s, '\tif s.PanelPort == 0 {\n\t\ts.PanelPort = DefaultPanelPort\n\t}',
            '\tif s.PanelPort == 0 {\n\t\ts.PanelPort = DefaultPanelPort\n\t}\n\ts.PanelName = NormalizePanelName(s.PanelName)',
            'Load() 归一化', done='s.PanelName = NormalizePanelName(s.PanelName)')
    return s


# ---------------- server.go ----------------

AUTH_PAGE = '''func (sv *Server) handleAuthPage(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	name := store.NormalizePanelName(s.PanelName)
	if !s.HasPassword() {
		_, _ = io.WriteString(w, renderPage(setupPage, name))
		return
	}
	_, _ = io.WriteString(w, renderPage(loginPage, name))
}

// renderPage 把模板里的 {{NAME}} 换成面板名称（HTML 转义，名字里带 < > 也不会把页面搞坏）。
func renderPage(tpl, name string) string {
	if strings.TrimSpace(name) == "" {
		name = store.DefaultPanelName
	}
	return strings.ReplaceAll(tpl, "{{NAME}}", html.EscapeString(name))
}

// panelName 返回当前面板名称。
func (sv *Server) panelName() string {
	return store.NormalizePanelName(sv.settings().PanelName)
}'''

AUTH_OLD = '''func (sv *Server) handleAuthPage(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !s.HasPassword() {
		_, _ = io.WriteString(w, setupPage)
		return
	}
	_, _ = io.WriteString(w, loginPage)
}'''

PORT_RESTART_OLD = '''	if portChanged {
		go func() {
			time.Sleep(600 * time.Millisecond)
			_ = svc.PanelRestart()
		}()
	}'''

PORT_RESTART_NEW = '''	if portChanged {
		go func() {
			time.Sleep(600 * time.Millisecond)
			if err := svc.PanelRestart(); err != nil {
				log.Printf("端口已改，但自动重启面板失败：%v；请手动重启 opensingbox-panel 服务", err)
			}
		}()
	}'''


def do_server(s):
    s = sub(s, '\t"fmt"\n\t"io"\n', '\t"fmt"\n\t"html"\n\t"io"\n\t"log"\n', 'import', done='\t"html"\n')
    s = sub(s, AUTH_OLD, AUTH_PAGE, 'handleAuthPage', done='func renderPage')
    s = sub(s, '\t_, _ = io.WriteString(w, adminPage)',
            '\t_, _ = io.WriteString(w, renderPage(adminPage, sv.panelName()))', 'adminPage 输出',
            done='renderPage(adminPage,')
    s = sub(s, '\t\t_, _ = io.WriteString(w, noFrontendPage)',
            '\t\t_, _ = io.WriteString(w, renderPage(noFrontendPage, sv.panelName()))', 'noFrontendPage 输出',
            done='renderPage(noFrontendPage,')
    s = sub(s, '\t\twriteJSON(w, 200, map[string]any{\n\t\t\t"panel_port": s.PanelPort,',
            '\t\twriteJSON(w, 200, map[string]any{\n\t\t\t"panel_name": s.PanelName,\n\t\t\t"panel_port": s.PanelPort,',
            'settings GET', done='"panel_name": s.PanelName,\n\t\t\t"panel_port"')
    s = sub(s, '\tvar req struct {\n\t\tPanelPort *int          `json:"panel_port"`',
            '\tvar req struct {\n\t\tPanelName *string       `json:"panel_name"`\n\t\tPanelPort *int          `json:"panel_port"`',
            'settings PUT 请求体', done='PanelName *string       `json:"panel_name"`')
    s = sub(s, '\tif req.PanelPort != nil && *req.PanelPort != s.PanelPort {',
            '''\tnameChanged := false
	if req.PanelName != nil {
		next := store.NormalizePanelName(*req.PanelName)
		if next != s.PanelName {
			s.PanelName = next
			nameChanged = true
		}
	}
	if req.PanelPort != nil && *req.PanelPort != s.PanelPort {''',
            'nameChanged 处理', done='nameChanged := false')
    s = sub(s, '\tresp := map[string]any{\n\t\t"ok":            true,\n\t\t"panel_restart": portChanged,',
            '\tresp := map[string]any{\n\t\t"ok":            true,\n\t\t"panel_name":    s.PanelName,\n\t\t"name_changed":  nameChanged,\n\t\t"panel_restart": portChanged,',
            'settings 响应体', done='"name_changed":  nameChanged,')
    s = sub(s, '\tif !portChanged {\n\t\tif err := sv.applyCore(); err != nil {',
            '''\tconfigChanged := coreChanged || modeChanged || req.Lists != nil || req.DNS != nil ||
		req.TUN != nil || req.SubURL != nil
	if !portChanged && configChanged {
		if err := sv.applyCore(); err != nil {''',
            'applyCore 条件', done='configChanged := coreChanged')
    s = sub(s, PORT_RESTART_OLD, PORT_RESTART_NEW, '端口重启日志', done='端口已改，但自动重启面板失败')
    return s


# ---------------- ui.go ----------------

NAME_INPUT_OLD = '          <div><label class="f">面板端口</label><input class="i" id="set-port" type="number" min="1" max="65535"></div>'

NAME_INPUT_NEW = '''          <div><label class="f">面板名称</label><input class="i" id="set-name" maxlength="24" placeholder="opensingbox"></div>
          <div><label class="f">面板端口</label><input class="i" id="set-port" type="number" min="1" max="65535"></div>'''

SAVE_OLD = '''  toast('已保存');
  if(r.core_changed)toast('内核已切换到 '+r.core);
  if(r.mode_changed)toast('代理模式：'+r.mode_label);
  if(r.warn)toast(r.warn,true);
  loadStatus().catch(()=>{});
  if(r.panel_restart){alert('端口已改，面板正在重启，请用新端口重新打开');}'''

SAVE_NEW = '''  toast('已保存');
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
  }'''

APPLY_NAME = '''/* 面板名称改了即时生效，不用刷新页面 */
function applyName(name){
  if(!name)return;
  document.title=name+' 控制台';
  document.querySelectorAll('.bname').forEach(el=>el.textContent=name);
}

/* ---------- 启动 ---------- */'''


def do_ui(s):
    for old, new, tag in [
        ('opensingbox 初始化</title>', '{{NAME}} 初始化</title>', 'init title'),
        ('opensingbox 登录</title>', '{{NAME}} 登录</title>', 'login title'),
        ('<title>opensingbox</title>', '<title>{{NAME}}</title>', 'blank title'),
        ('opensingbox 控制台</title>', '{{NAME}} 控制台</title>', 'admin title'),
        ('<span class="bname">opensingbox</span>', '<span class="bname">{{NAME}}</span>', 'side brand'),
    ]:
        if new not in s:
            if old not in s:
                raise SystemExit('patch-panel-name: 找不到锚点 -> ui.go ' + tag)
            s = s.replace(old, new, 1)
    # <b>opensingbox</b> 在三张认证页各出现一次
    if s.count('<b>opensingbox</b>'):
        s = s.replace('<b>opensingbox</b>', '<b>{{NAME}}</b>')
    s = sub(s, NAME_INPUT_OLD, NAME_INPUT_NEW, 'ui 名称输入框', done='id="set-name"')
    s = sub(s, "  $('#set-port').value=s.panel_port;",
            "  $('#set-name').value=s.panel_name||'';\n  $('#set-port').value=s.panel_port;",
            'ui 回填名称', done="$('#set-name').value=s.panel_name")
    s = sub(s, "    panel_port:parseInt($('#set-port').value,10),",
            "    panel_name:$('#set-name').value.trim(),\n    panel_port:parseInt($('#set-port').value,10),",
            'ui 保存带名称', done="panel_name:$('#set-name')")
    s = sub(s, SAVE_OLD, SAVE_NEW, 'ui 保存后处理', done='applyName(r.panel_name)')
    s = sub(s, '/* ---------- 启动 ---------- */', APPLY_NAME, 'ui applyName', done='function applyName')
    return s


# ---------------- CHANGELOG ----------------

LOG_BLOCK = '''**面板名称与端口：设置页里可以直接改**

- 新增 `panel_name` 设置项（默认 `opensingbox`，最长 24 字）：面板标题、侧栏品牌名、登录页与初始化页抬头都跟着变；
  名称里的 `<` `>` `&` 会转义，留空自动回落默认名，超长按 24 个字符截断。
- 登录页、初始化页、控制台页里写死的品牌名改成 `{{NAME}}` 占位，由服务端按设置注入，不再硬编码。
- `GET/PUT /api/settings` 增加 `panel_name`，返回 `name_changed`；只改名字不再触发 `applyCore`（原实现每次保存都会重启内核，改个名也会断代理）。
- 端口沿用 `panel_port`（1–65535 校验），保存后 600ms 自动重启面板；前端由「弹窗提示」改成「弹窗 + 2 秒后自动跳到新端口地址」，
  自动重启失败会写日志提示手动 `systemctl restart opensingbox-panel`。
- `uninstall.sh` 保留数据模式补删 `$ROOT/logs`（之前只删 bin/panel/tmp，日志目录会残留）。

'''


def do_log(s):
    if 'panel_name' in s:
        return s
    anchor = '## 未发布\n\n'
    if anchor not in s:
        raise SystemExit('patch-panel-name: CHANGELOG 里找不到「## 未发布」')
    return s.replace(anchor, anchor + LOG_BLOCK, 1)


for rel, fn in [(STORE, do_store), (SERVER, do_server), (UI, do_ui), (LOG, do_log)]:
    old = read(rel)
    new = fn(old)
    if new != old:
        write(rel, new)
        print('已修改', rel)
    else:
        print('无需修改', rel)
