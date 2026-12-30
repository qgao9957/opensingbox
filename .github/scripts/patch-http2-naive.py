#!/usr/bin/env python3
"""把 http2:// 当成 naive 的别名：订阅链接 / Clash YAML / sing-box JSON 三条入口都认，
并把节点类型的别名归一（store.NormalizeNodeType），老配置里残留的 http2 也不会再让内核起不来。

幂等：已经打过的文件再跑一次不会重复插入。由 .github/workflows/patch-http2-naive.yml
在 push 后自动执行，也可手动 `python3 .github/scripts/patch-http2-naive.py .`。
"""
import io
import os
import sys

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')
STORE = 'internal/store/store.go'
SUB = 'internal/sub/sub.go'
CLASH = 'internal/sub/clash.go'
SBJSON = 'internal/sub/singbox.go'
MIHOMO = 'internal/core/mihomo.go'
CONFIG = 'internal/core/config.go'
SUB_TEST = 'internal/sub/sub_test.go'
CLASH_TEST = 'internal/sub/clash_test.go'
STORE_TEST = 'internal/store/node_type_test.go'
LOG = 'CHANGELOG.md'
README = 'README.md'


def read(rel):
    return io.open(os.path.join(ROOT, rel), encoding='utf-8').read()


def write(rel, s):
    path = os.path.join(ROOT, rel)
    d = os.path.dirname(path)
    if d and not os.path.isdir(d):
        os.makedirs(d)
    io.open(path, 'w', encoding='utf-8', newline='').write(s)


def sub(s, old, new, tag, done=None):
    """替换一次；done 命中说明已经打过补丁，直接跳过。"""
    if done and done in s:
        return s
    if old not in s:
        raise SystemExit('patch-http2-naive: 找不到锚点 -> ' + tag)
    return s.replace(old, new, 1)


# ---------------- store.go ----------------

STORE_BLOCK = '''// NodeTypeNaive 是 naive 节点的规范类型名。
const NodeTypeNaive = "naive"

// NormalizeNodeType 把节点类型的别名归一。
// naiveproxy 的分享链接除了 naive://，还常见 naive+https://、http2:// 这两种写法，
// 机场订阅里也有直接写 http2 的；它们指的都是同一个 naive 出站，统一归到 naive。
func NormalizeNodeType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "naive", "naive+https", "naive+quic", "naivehttps", "http2", "https2":
		return NodeTypeNaive
	}
	return strings.ToLower(strings.TrimSpace(t))
}

// Normalize 把节点类型别名（http2 等）统一成规范名，Type 与 Outbound["type"] 一起改，
// 免得老配置里存着 http2 被内核当成非法出站类型。
func (n *Node) Normalize() {
	if n == nil {
		return
	}
	n.Type = NormalizeNodeType(n.Type)
	if n.Outbound == nil {
		return
	}
	if t, ok := n.Outbound["type"].(string); ok {
		if want := NormalizeNodeType(t); want != t {
			n.Outbound["type"] = want
		}
	}
}

// NeedsMihomo 标记「naive 这类节点」：mihomo 1.19.36+ 原生支持，sing-box 要带 naive 出站的构建（glibc 包需 libcronet.so，musl 包已静态编入）。
// 真正放不放行由 core.NaiveSupported() 探测当前二进制决定，这里只标类型。
func (n Node) NeedsMihomo() bool {
	return NormalizeNodeType(n.Type) == NodeTypeNaive
}'''

STORE_OLD = '''// NeedsMihomo 标记「naive 这类节点」：mihomo 1.19.36+ 原生支持，sing-box 要带 naive 出站的构建（glibc 包需 libcronet.so，musl 包已静态编入）。
// 真正放不放行由 core.NaiveSupported() 探测当前二进制决定，这里只标类型。
func (n Node) NeedsMihomo() bool {
	return strings.EqualFold(n.Type, "naive")
}'''


def do_store(s):
    s = sub(s, STORE_OLD, STORE_BLOCK, 'NeedsMihomo', done='func NormalizeNodeType(')
    s = sub(s, '\ts.Core = NormalizeCore(s.Core)\n\ts.Mode = NormalizeMode(s.Mode)',
            '\ts.Core = NormalizeCore(s.Core)\n\ts.Mode = NormalizeMode(s.Mode)\n'
            '\t// 老版本订阅里 naive 可能被存成 http2 之类的别名，加载时统一成规范名\n'
            '\tfor i := range s.Nodes {\n\t\ts.Nodes[i].Normalize()\n\t}',
            'Load 归一节点类型', done='s.Nodes[i].Normalize()')
    return s


# ---------------- sub.go ----------------

DOC_OLD = '''// 支持：ss / vmess / vless / trojan / hysteria2 / tuic / naive 的常见分享链接，
// 以及 Clash / mihomo 的 YAML 订阅和 sing-box 的 JSON 订阅。'''

DOC_NEW = '''// 支持：ss / vmess / vless / trojan / hysteria2 / tuic / naive 的常见分享链接
// （naive 另外认 http2:// 这个别名，等价于 naive+https://），
// 以及 Clash / mihomo 的 YAML 订阅和 sing-box 的 JSON 订阅。'''

SCHEME_OLD = '''\tcase "naive", "naive+https", "naive+quic":
\t\treturn parseNaive(link, scheme)'''

SCHEME_NEW = '''\tcase "naive", "naive+https", "naive+quic", "naivehttps", "http2":
\t\t// http2:// 是 naiveproxy 分享链接的别名（naive over HTTP/2 + TLS），和 naive+https 等价
\t\treturn parseNaive(link, scheme)'''

AUTH_OLD = '''\t\treturn store.Node{}, fmt.Errorf("naive 链接缺少用户名或密码")'''

AUTH_NEW = '''\t\treturn store.Node{}, fmt.Errorf("%s 链接缺少用户名或密码（naive 必须要账号密码）", scheme)'''


def do_sub(s):
    s = sub(s, DOC_OLD, DOC_NEW, 'sub.go 包注释', done='naive 另外认 http2://')
    s = sub(s, SCHEME_OLD, SCHEME_NEW, 'parseLink 协议分派', done='"naivehttps", "http2"')
    s = sub(s, AUTH_OLD, AUTH_NEW, 'parseNaive 账号校验', done='naive 必须要账号密码')
    return s


# ---------------- clash.go ----------------

CLASH_OLD = '''\tcase "naive":
\t\tout["type"] = "naive"'''

CLASH_NEW = '''\tcase "naive", "http2", "naive+https", "naivehttps":
\t\t// http2 是 naive 的别名（有的订阅直接写 type: http2）
\t\tout["type"] = "naive"'''


def do_clash(s):
    return sub(s, CLASH_OLD, CLASH_NEW, 'Clash 节点类型', done='有的订阅直接写 type: http2')


# ---------------- singbox.go ----------------

def do_sbjson(s):
    s = sub(s, '\t\ttyp := strings.ToLower(cStr(o["type"]))',
            '\t\t// 出站类型里的别名统一成规范名：http2 / naive+https 都是 naive\n'
            '\t\ttyp := store.NormalizeNodeType(cStr(o["type"]))',
            'singbox 出站类型', done='store.NormalizeNodeType(cStr(o["type"]))')
    s = sub(s, '\t\tnode := store.Node{Tag: tag, Type: typ, Server: server, Outbound: o}',
            '\t\to["type"] = typ\n'
            '\t\tnode := store.Node{Tag: tag, Type: typ, Server: server, Outbound: o}',
            'singbox 出站类型回写', done='\t\to["type"] = typ\n')
    s = sub(s, 'func appendNode(res *Result, seen map[string]int, node store.Node) {\n\tbase := node.Tag',
            'func appendNode(res *Result, seen map[string]int, node store.Node) {\n'
            '\tnode.Normalize() // http2 等别名统一成 naive\n\tbase := node.Tag',
            'appendNode 归一', done='node.Normalize() // http2 等别名统一成 naive')
    return s


# ---------------- mihomo.go ----------------

def do_mihomo(s):
    return sub(s, '\tcase "naive":\n\t\tp := base("naive")',
               '\tcase "naive", "http2":\n\t\t// http2 是 naive 的别名（订阅里可能残留这种写法）\n\t\tp := base("naive")',
               'mihomo naive 分支', done='\tcase "naive", "http2":')


# ---------------- config.go ----------------

CONFIG_OLD = '''\t\tobj := map[string]any{}
\t\tfor k, v := range n.Outbound {
\t\t\tobj[k] = v
\t\t}
\t\tobj["tag"] = n.Tag'''

CONFIG_NEW = '''\t\tobj := map[string]any{}
\t\tfor k, v := range n.Outbound {
\t\t\tobj[k] = v
\t\t}
\t\t// 兜底：出站类型里的别名（http2 等）统一成内核认的 naive
\t\tif t, ok := obj["type"].(string); ok {
\t\t\tobj["type"] = store.NormalizeNodeType(t)
\t\t}
\t\tobj["tag"] = n.Tag'''


def do_config(s):
    return sub(s, CONFIG_OLD, CONFIG_NEW, 'sing-box Build 兜底', done='// 兜底：出站类型里的别名')


# ---------------- 测试 ----------------

SUB_TEST_BLOCK = '''
// http2:// 是 naiveproxy 分享链接的别名，机场订阅里常见；必须解析成 naive 出站，
// 否则面板导入后会报「暂不支持的协议 http2」，节点全被跳过。
func TestParseNaiveAliases(t *testing.T) {
	for _, link := range []string{
		"http2://user:pass@n.example.com:443#NA-1",
		"naive+https://user:pass@n.example.com:443?sni=n.example.com#NA-2",
		"HTTP2://user:pass@n.example.com:8443#NA-3",
	} {
		res := Parse(link)
		if len(res.Nodes) != 1 {
			t.Fatalf("%s 解析失败：跳过 %d，错误 %v", link, res.Skipped, res.Errs)
		}
		n := res.Nodes[0]
		if n.Type != "naive" || n.Outbound["type"] != "naive" {
			t.Errorf("%s 应解析成 naive，实际 Type=%s，出站 type=%v", link, n.Type, n.Outbound["type"])
		}
		if !n.NeedsMihomo() {
			t.Errorf("%s 应被标记为需要 mihomo 1.19.36+", link)
		}
		if n.Outbound["username"] != "user" || n.Outbound["password"] != "pass" {
			t.Errorf("%s 账号密码丢了：%v", link, n.Outbound)
		}
		if n.Server != "n.example.com" {
			t.Errorf("%s 服务器地址不对：%s", link, n.Server)
		}
	}
}

// 缺账号密码的 http2 链接要报错跳过，不能生成一个起不来的节点。
func TestParseNaiveAliasWithoutAuth(t *testing.T) {
	res := Parse("http2://n.example.com:443#NOAUTH")
	if len(res.Nodes) != 0 {
		t.Fatalf("没有账号密码不该生成节点：%v", res.Nodes)
	}
	if len(res.Errs) == 0 {
		t.Fatal("应当报错并提示缺少用户名或密码")
	}
}
'''

CLASH_TEST_BLOCK = '''
// 有的 Clash 订阅把 naive 节点写成 type: http2，也要认。
func TestParseClashHTTP2Alias(t *testing.T) {
	raw := `proxies:
  - name: "H2-01"
    type: http2
    server: n.example.com
    port: 443
    username: u
    password: p
    sni: n.example.com
`
	res := Parse(raw)
	if len(res.Nodes) != 1 {
		t.Fatalf("解析失败：跳过 %d，错误 %v", res.Skipped, res.Errs)
	}
	n := res.Nodes[0]
	if n.Type != "naive" || n.Outbound["type"] != "naive" {
		t.Errorf("type: http2 应变成 naive，实际 Type=%s，出站 type=%v", n.Type, n.Outbound["type"])
	}
	if n.Outbound["username"] != "u" || n.Outbound["password"] != "p" {
		t.Errorf("账号密码丢了：%v", n.Outbound)
	}
}
'''

STORE_TEST_BLOCK = '''package store

import "testing"

func TestNormalizeNodeType(t *testing.T) {
	cases := map[string]string{
		"naive":       NodeTypeNaive,
		"naive+https": NodeTypeNaive,
		"naive+quic":  NodeTypeNaive,
		"naivehttps":  NodeTypeNaive,
		"http2":       NodeTypeNaive,
		"HTTP2":       NodeTypeNaive,
		" https2 ":    NodeTypeNaive,
		"vmess":       "vmess",
		" Trojan ":    "trojan",
		"":            "",
	}
	for in, want := range cases {
		if got := NormalizeNodeType(in); got != want {
			t.Errorf("NormalizeNodeType(%q) = %q，期望 %q", in, got, want)
		}
	}
}

func TestNodeNormalize(t *testing.T) {
	n := Node{Tag: "H2", Type: "http2", Outbound: map[string]any{"type": "http2"}}
	n.Normalize()
	if n.Type != NodeTypeNaive || n.Outbound["type"] != NodeTypeNaive {
		t.Fatalf("别名没归一：Type=%s 出站 type=%v", n.Type, n.Outbound["type"])
	}
	if !n.NeedsMihomo() {
		t.Fatal("normalize 之后应当被认成 naive")
	}
	// 正常类型不许被改坏
	m := Node{Tag: "VM", Type: "vmess", Outbound: map[string]any{"type": "vmess"}}
	m.Normalize()
	if m.Type != "vmess" || m.Outbound["type"] != "vmess" {
		t.Fatalf("vmess 被改坏了：%s %v", m.Type, m.Outbound["type"])
	}
}
'''


def do_tests(_unused=None):
    s = read(SUB_TEST)
    if 'TestParseNaiveAliases' not in s:
        write(SUB_TEST, s.rstrip('\n') + '\n' + SUB_TEST_BLOCK)
    else:
        print('无需修改', SUB_TEST)
    s = read(CLASH_TEST)
    if 'TestParseClashHTTP2Alias' not in s:
        write(CLASH_TEST, s.rstrip('\n') + '\n' + CLASH_TEST_BLOCK)
    else:
        print('无需修改', CLASH_TEST)
    if os.path.exists(os.path.join(ROOT, STORE_TEST)):
        print('无需修改', STORE_TEST)
    else:
        write(STORE_TEST, STORE_TEST_BLOCK)


# ---------------- 文档 ----------------

LOG_BLOCK = '''**订阅导入：把 http2:// 当成 naive 的别名**

- naiveproxy 的分享链接除了 `naive://` / `naive+https://`，还常被写成 `http2://`；以前遇到这种链接一律
  「暂不支持的协议 http2」，节点被整条跳过，看起来就像订阅里 naive 全丢了。
- 现在三种入口都认这个别名：分享链接列表里的 `http2://`（大小写都认）走 `parseNaive`；
  Clash YAML 里 `type: http2` 按 naive 解析；sing-box JSON 里出站 `"type": "http2"` 归一成 `naive`。
- 新增 `store.NormalizeNodeType()`（`http2` / `naive+https` / `naive+quic` / `naivehttps` / `https2` → `naive`）：
  解析、`settings.json` 加载、sing-box 渲染、mihomo 渲染四处都做一次兜底，老配置里存着的 `http2` 也不会再让内核起不来。
- 缺账号密码的 `http2://` 链接会明确报「缺少用户名或密码（naive 必须要账号密码）」，不再生成坏节点。

'''


def do_log(s):
    if 'http2:// 当成 naive 的别名' in s:
        return s
    anchor = '## 未发布\n\n'
    if anchor not in s:
        raise SystemExit('patch-http2-naive: CHANGELOG 里找不到「## 未发布」')
    return s.replace(anchor, anchor + LOG_BLOCK, 1)


def do_readme(s):
    s = sub(s, '- **支持 naive 协议**：订阅里的 `naive+https://` / `naive+quic://` 节点会被识别。',
            '- **支持 naive 协议**：订阅里的 `naive+https://` / `naive+quic://` / `naive://` 节点会被识别，'
            '`http2://` 作为 naive 的别名同样认（Clash 的 `type: http2`、sing-box 出站的 `"type": "http2"` 也会归一成 `naive`）。',
            'README 功能列表', done='`http2://` 作为 naive 的别名同样认')
    s = sub(s, '- **订阅管理**：粘贴机场订阅链接或分享链接就能导入，支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic / naive / socks / http。',
            '- **订阅管理**：粘贴机场订阅链接或分享链接就能导入，支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic / naive（含 `http2://` 别名）/ socks / http。',
            'README 订阅管理', done='naive（含 `http2://` 别名）')
    s = sub(s, '| naive（`naive+https` / `naive+quic`） |',
            '| naive（`naive+https` / `naive+quic` / `http2` 别名） |',
            'README 兼容表', done='`http2` 别名')
    s = sub(s, '**订阅里有 naive 节点，导入后连不上？**\n\n两个内核的情况不一样，面板对每个内核分别探测：',
            '**订阅里有 naive 节点，导入后连不上？**\n\n'
            '先确认节点到底有没有被认出来：`http2://` 是 naive 的别名，本项目三种订阅格式（分享链接、Clash YAML、sing-box JSON）都按 naive 处理，'
            '`opensingbox sub list` / 面板节点页能看到就是认出来了。\n'
            '认出来但连不上，是内核能力问题——两个内核的情况不一样，面板对每个内核分别探测：',
            'README FAQ', done='`http2://` 是 naive 的别名，本项目三种订阅格式')
    return s


PATCHES = [
    (STORE, do_store),
    (SUB, do_sub),
    (CLASH, do_clash),
    (SBJSON, do_sbjson),
    (MIHOMO, do_mihomo),
    (CONFIG, do_config),
    (LOG, do_log),
    (README, do_readme),
]

for rel, fn in PATCHES:
    old = read(rel)
    new = fn(old)
    if new != old:
        write(rel, new)
        print('已修改', rel)
    else:
        print('无需修改', rel)

do_tests()
