#!/usr/bin/env python3
"""让 naive 链接支持把账号段整段 base64 的写法（146.gqqt 这类站点导出的格式）：

    http2://<base64(user:pass@host:port)>?alp=<h2/1.1&padding=1&peer=host&tfo=0#name

顺带把 peer/alp 参数映射到 TLS 的 server_name/alpn，没写端口时按 443 处理。
幂等：已经打过的文件再跑一次不会重复插入。
"""
import io
import os
import sys

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')
SUB = 'internal/sub/sub.go'
SUB_TEST = 'internal/sub/sub_test.go'
LOG = 'CHANGELOG.md'


def read(rel):
    return io.open(os.path.join(ROOT, rel), encoding='utf-8').read()


def write(rel, s):
    io.open(os.path.join(ROOT, rel), 'w', encoding='utf-8', newline='').write(s)


def sub(s, old, new, tag, done=None):
    if done and done in s:
        return s
    if old not in s:
        raise SystemExit('patch-naive-b64: 找不到锚点 -> ' + tag)
    return s.replace(old, new, 1)


HEAD_OLD = '''\thost, port, err := splitHostPort(hostport)
\tif err != nil {
\t\treturn store.Node{}, err
\t}
\tcreds := strings.SplitN(user, ":", 2)
\tif len(creds) != 2 || creds[0] == "" {
\t\treturn store.Node{}, fmt.Errorf("%s 链接缺少用户名或密码（naive 必须要账号密码）", scheme)
\t}
\tusername, password := creds[0], creds[1]'''

HEAD_NEW = '''\t// 有的客户端会把 userinfo@host:port 整段（甚至两层）base64 掉：
\t//   http2://<base64>?alp=h2%2F1.1&padding=1&peer=host&tfo=0#name
\t// 也有只把 userinfo 做 base64 的（ss 那种写法）。
\tuser, hostport, extra := unpackNaiveAuth(user, hostport)
\tfor k, vs := range extra {
\t\tif q.Get(k) == "" {
\t\t\tfor _, v := range vs {
\t\t\t\tq.Add(k, v)
\t\t\t}
\t\t}
\t}

\thost, port, err := splitHostPort(hostport)
\tif err != nil {
\t\t// naive 默认走 443，链接里省掉端口时按 443 处理
\t\tif h := strings.TrimSpace(hostport); h != "" && !strings.Contains(h, ":") {
\t\t\thost, port, err = h, 443, nil
\t\t} else {
\t\t\treturn store.Node{}, fmt.Errorf("%s 链接地址段无法解析：%s", scheme, hostport)
\t\t}
\t}

\tusername, password := "", ""
\tif creds := strings.SplitN(user, ":", 2); len(creds) == 2 && creds[0] != "" {
\t\tusername, password = creds[0], creds[1]
\t}
\tif username == "" {
\t\t// 少数订阅把账号直接放进查询参数
\t\tusername, password = q.Get("username"), q.Get("password")
\t}
\tif username == "" {
\t\treturn store.Node{}, fmt.Errorf("%s 链接缺少用户名或密码（naive 必须要账号密码）", scheme)
\t}'''

OUT_OLD = '''\tout := map[string]any{
\t\t"type":        "naive",
\t\t"server":      host,
\t\t"server_port": port,
\t\t"username":    username,
\t\t"password":    password,
\t\t"tls": map[string]any{
\t\t\t"enabled":     true,
\t\t\t"server_name": orDefault(q.Get("sni"), host),
\t\t\t"insecure":    isTrue(q.Get("insecure")) || isTrue(q.Get("allowInsecure")),
\t\t},
\t}'''

OUT_NEW = '''\n\ttls := map[string]any{
\t\t"enabled":     true,
\t\t"server_name": firstNonEmpty(q.Get("sni"), q.Get("servername"), q.Get("peer"), host),
\t\t"insecure":    isTrue(q.Get("insecure")) || isTrue(q.Get("allowInsecure")) || isTrue(q.Get("allow_insecure")),
\t}
\tif alpn := naiveALPN(firstNonEmpty(q.Get("alpn"), q.Get("alp"))); len(alpn) > 0 {
\t\ttls["alpn"] = alpn
\t}
\tout := map[string]any{
\t\t"type":        "naive",
\t\t"server":      host,
\t\t"server_port": port,
\t\t"username":    username,
\t\t"password":    password,
\t\t"tls":         tls,
\t}'''

HELPERS = '''// unpackNaiveAuth 处理 naive 链接里被 base64 过的账号段，兼容三种写法：
//
//\thttp2://<base64(user:pass@host:port)>?padding=1&peer=host&tfo=0#name
//\thttp2://<两层 base64>#name
//\thttp2://<base64(user:pass)>@host:port#name
//
// 解出来的查询串会一并带回（有的客户端把它一起编进了 base64）。
func unpackNaiveAuth(user, hostport string) (string, string, url.Values) {
\tvar extra url.Values
\tfor i := 0; i < 3; i++ {
\t\tif strings.Contains(hostport, "@") {
\t\t\tif user == "" {
\t\t\t\tj := strings.LastIndex(hostport, "@")
\t\t\t\tuser, hostport = hostport[:j], hostport[j+1:]
\t\t\t}
\t\t\tbreak
\t\t}
\t\tdec, ok := b64Plain(hostport)
\t\tif !ok {
\t\t\tbreak
\t\t}
\t\tif k := strings.Index(dec, "://"); k >= 0 {
\t\t\tdec = dec[k+3:]
\t\t}
\t\tif k := strings.Index(dec, "?"); k >= 0 {
\t\t\tif v, e := url.ParseQuery(dec[k+1:]); e == nil && extra == nil {
\t\t\t\textra = v
\t\t\t}
\t\t\tdec = dec[:k]
\t\t}
\t\tif j := strings.LastIndex(dec, "@"); j >= 0 {
\t\t\tuser, hostport = dec[:j], dec[j+1:]
\t\t\tbreak
\t\t}
\t\tif !isB64Token(dec) {
\t\t\tbreak
\t\t}
\t\thostport = dec
\t}
\tif k := strings.Index(hostport, "?"); k >= 0 {
\t\thostport = hostport[:k]
\t}
\tif user != "" && !strings.Contains(user, ":") {
\t\tif dec, ok := b64Plain(user); ok && strings.Contains(dec, ":") {
\t\t\tuser = dec
\t\t}
\t}
\treturn user, hostport, extra
}

// b64Plain 解码 base64（标准 / URL 安全、带不带填充都试），只有解出可打印 ASCII 才算数。
func b64Plain(s string) (string, bool) {
\ts = strings.TrimSpace(s)
\tif s == "" {
\t\treturn "", false
\t}
\tb, ok := decodeB64(s)
\tif !ok {
\t\treturn "", false
\t}
\tfor _, r := range string(b) {
\t\tif r < 32 || r > 126 {
\t\t\treturn "", false
\t\t}
\t}
\treturn string(b), true
}

// isB64Token 判断字符串是否像 base64 文本（用来决定要不要再解一层）。
func isB64Token(s string) bool {
\tif len(s) < 8 || len(s)%4 == 1 {
\t\treturn false
\t}
\tfor _, r := range s {
\t\tswitch {
\t\tcase r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
\t\tcase r == '+', r == '/', r == '=', r == '-', r == '_':
\t\tdefault:
\t\t\treturn false
\t\t}
\t}
\treturn true
}

// naiveALPN 解析 alpn 参数，兼容 "h2,http/1.1"、"h2/1.1"、"<h2/1.1" 这些写法。
func naiveALPN(v string) []string {
\tv = strings.TrimSpace(v)
\tv = strings.TrimPrefix(v, "<")
\tif v == "" {
\t\treturn nil
\t}
\tout := make([]string, 0, 2)
\tfor _, p := range strings.FieldsFunc(v, func(r rune) bool {
\t\tswitch r {
\t\tcase ',', '/', ';', ' ', '|':
\t\t\treturn true
\t\t}
\t\treturn false
\t}) {
\t\tp = strings.TrimSpace(p)
\t\tif p == "" {
\t\t\tcontinue
\t\t}
\t\tswitch strings.ToLower(p) {
\t\tcase "h2":
\t\t\tout = append(out, "h2")
\t\tcase "1", "1.1", "http":
\t\t\tout = append(out, "http/1.1")
\t\tdefault:
\t\t\tif strings.Contains(p, "/") {
\t\t\t\tout = append(out, strings.ToLower(p))
\t\t\t}
\t\t}
\t}
\treturn out
}

'''

ANCHOR_TRANSPORT = '// transport 把 net 类型转成 sing-box 的 transport 对象。'


def do_sub(s):
    s = sub(s, HEAD_OLD, HEAD_NEW, 'parseNaive 头部', done='unpackNaiveAuth(user, hostport)')
    s = sub(s, OUT_OLD, OUT_NEW, 'parseNaive 出站', done='naiveALPN(firstNonEmpty(')
    s = sub(s, ANCHOR_TRANSPORT, HELPERS + ANCHOR_TRANSPORT, 'parseNaive 辅助函数',
            done='func unpackNaiveAuth(')
    return s


TEST_BLOCK = '''
// 146.gqqt 这类站点导出的 naive 链接会把 user:pass@host:port 整段 base64 掉
// （http2://<b64>?alp=<h2/1.1&padding=1&peer=host&tfo=0#name），以前会被当成「地址无效」。
func TestParseNaiveBase64Authority(t *testing.T) {
\tauth := "u:secret@n.example.com:157447"
\tone := base64.RawURLEncoding.EncodeToString([]byte(auth))
\ttwo := base64.StdEncoding.EncodeToString([]byte(one))
\tuserB64 := base64.StdEncoding.EncodeToString([]byte("u:secret"))

\tcases := []struct {
\t\tlink string
\t\tport int
\t}{
\t\t{"http2://" + one + "?alp=%3Ch2%2F1.1&padding=1&peer=n.example.com&tfo=0#B1", 157447},
\t\t{"http2://" + two + "#B2", 157447},
\t\t{"naive+https://" + userB64 + "@n.example.com:157447#B3", 157447},
\t\t{"http2://n.example.com:157447?username=u&password=secret#B4", 157447},
\t\t{"http2://" + base64.StdEncoding.EncodeToString([]byte("naive+https://u:secret@n.example.com:443")) + "#B5", 443},
\t\t{"http2://" + base64.RawURLEncoding.EncodeToString([]byte("u:secret@n.example.com")) + "?peer=n.example.com#B6", 443},
\t}
\tfor _, c := range cases {
\t\tlink := c.link
\t\tres := Parse(link)
\t\tif len(res.Nodes) != 1 {
\t\t\tt.Fatalf("%s 没解析出来：跳过 %d，错误 %v", link, res.Skipped, res.Errs)
\t\t}
\t\tn := res.Nodes[0]
\t\tif n.Type != "naive" || n.Outbound["type"] != "naive" {
\t\t\tt.Errorf("%s 类型不对：%s / %v", link, n.Type, n.Outbound["type"])
\t\t}
\t\tif n.Server != "n.example.com" || n.Outbound["server_port"] != c.port {
\t\t\tt.Errorf("%s 地址端口不对：%s:%v", link, n.Server, n.Outbound["server_port"])
\t\t}
\t\tif n.Outbound["username"] != "u" || n.Outbound["password"] != "secret" {
\t\t\tt.Errorf("%s 账号密码不对：%v / %v", link, n.Outbound["username"], n.Outbound["password"])
\t\t}
\t}

\t// 带 alp / peer 的那条要落到 tls 上
\tres := Parse("http2://" + one + "?alp=%3Ch2%2F1.1&peer=peer.example.com#B5")
\ttls, ok := res.Nodes[0].Outbound["tls"].(map[string]any)
\tif !ok {
\t\tt.Fatal("没有 tls 对象")
\t}
\tif tls["server_name"] != "peer.example.com" {
\t\tt.Errorf("peer 没映射成 server_name：%v", tls["server_name"])
\t}
\talpn, _ := tls["alpn"].([]string)
\tif len(alpn) != 2 || alpn[0] != "h2" || alpn[1] != "http/1.1" {
\t\tt.Errorf("alp 解析不对：%v", tls["alpn"])
\t}
}
'''


def do_test(_unused=None):
    s = read(SUB_TEST)
    if 'TestParseNaiveBase64Authority' in s:
        print('无需修改', SUB_TEST)
        return
    write(SUB_TEST, s.rstrip('\n') + '\n' + TEST_BLOCK)


LOG_BLOCK = '''- naive 链接补上「账号段被整段 base64」的写法：`http2://<base64(user:pass@host:port)>?alp=<h2/1.1&padding=1&peer=host&tfo=0#name`
  （146.gqqt 这类免费节点站导出的就是这个格式，以前一律报「地址无效」）。现在会按 base64 解出账号与地址，
  两层 base64、整条 URL 被编码、只编码 userinfo、账号放在查询参数里这几种也都认；
  `peer` 映射成 TLS 的 `server_name`、`alp` 映射成 `alpn`（`<h2/1.1` → `h2` + `http/1.1`），没写端口按 443 处理。

'''


def do_log(s):
    if '账号段被整段 base64' in s:
        return s
    anchor = '## 未发布\n\n'
    if anchor not in s:
        raise SystemExit('patch-naive-b64: CHANGELOG 里找不到「## 未发布」')
    return s.replace(anchor, anchor + LOG_BLOCK, 1)


for rel, fn in [(SUB, do_sub), (LOG, do_log)]:
    old = read(rel)
    new = fn(old)
    if new != old:
        write(rel, new)
        print('已修改', rel)
    else:
        print('无需修改', rel)

do_test()
