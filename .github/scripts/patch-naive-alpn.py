#!/usr/bin/env python3
"""sing-box 的 naive 出站不认 tls.alpn / tls.utls：

    FATAL initialize outbound[N]: alpn is not supported on naive outbound
    FATAL initialize outbound[N]: uTLS is not supported on naive outbound

订阅里带过来的（http2://...?alp=..、机场 JSON 的 utls.fingerprint）和旧配置里已经
存下的都要在渲染 sing-box 配置时剔掉。幂等。
"""
import io
import os
import sys

ROOT = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')
CFG = 'internal/core/config.go'
CFG_TEST = 'internal/core/config_test.go'
LOG = 'CHANGELOG.md'


def read(rel):
    return io.open(os.path.join(ROOT, rel), encoding='utf-8').read()


def write(rel, s):
    io.open(os.path.join(ROOT, rel), 'w', encoding='utf-8', newline='').write(s)


HELPER = '''// stripNaiveUnsupportedTLS 去掉 naive 出站里 sing-box 不认的 tls 字段。
// sing-box 的 naive 出站带了 tls.alpn 或 tls.utls 会直接报 FATAL：
//
//\talpn is not supported on naive outbound
//\tuTLS is not supported on naive outbound
//
// naive 固定走 HTTP/2，这两项留着也没用。来自订阅（http2://...?alp=、机场 JSON 里的
// utls.fingerprint）和旧配置里已经存下的都会在这里被剔掉；只改输出，不动 store 里的原始节点。
func stripNaiveUnsupportedTLS(obj map[string]any) {
\tif t, ok := obj["type"].(string); !ok || store.NormalizeNodeType(t) != store.NodeTypeNaive {
\t\treturn
\t}
\ttls, ok := obj["tls"].(map[string]any)
\tif !ok || (tls["alpn"] == nil && tls["utls"] == nil) {
\t\treturn
\t}
\tclean := make(map[string]any, len(tls))
\tfor k, v := range tls {
\t\tclean[k] = v
\t}
\tdelete(clean, "alpn")
\tdelete(clean, "utls")
\tobj["tls"] = clean
}

'''

ANCHOR_FUNC = 'func Build(s *store.Settings) (map[string]any, error) {'

CALL_OLD = '''\t\tobj["tag"] = n.Tag
\t\tnodes = append(nodes, obj)'''
CALL_NEW = '''\t\tstripNaiveUnsupportedTLS(obj)
\t\tobj["tag"] = n.Tag
\t\tnodes = append(nodes, obj)'''

TEST_BLOCK = '''
// sing-box 的 naive 出站不认 tls.alpn / tls.utls，带上就 FATAL。
// 订阅里带过来的（http2://...?alp=..、机场 JSON 的 utls.fingerprint）必须被剔掉。
func TestStripNaiveUnsupportedTLS(t *testing.T) {
\tobj := map[string]any{
\t\t"type": "naive", "server": "n.example.com", "server_port": 15744,
\t\t"username": "u", "password": "p",
\t\t"tls": map[string]any{
\t\t\t"enabled":     true,
\t\t\t"server_name": "n.example.com",
\t\t\t"alpn":        []string{"h2", "http/1.1"},
\t\t\t"utls":        map[string]any{"enabled": true, "fingerprint": "chrome"},
\t\t},
\t}
\tstripNaiveUnsupportedTLS(obj)
\ttls, _ := obj["tls"].(map[string]any)
\tif tls["alpn"] != nil {
\t\tt.Errorf("naive 出站不该带 alpn：%v", tls["alpn"])
\t}
\tif tls["utls"] != nil {
\t\tt.Errorf("naive 出站不该带 utls：%v", tls["utls"])
\t}
\tif tls["server_name"] != "n.example.com" || tls["enabled"] != true {
\t\tt.Errorf("其他 tls 字段被误删：%v", tls)
\t}

\t// 别名类型（http2）同样要处理；别的协议不能动
\tobj2 := map[string]any{"type": "http2", "tls": map[string]any{"enabled": true, "alpn": []string{"h2"}}}
\tstripNaiveUnsupportedTLS(obj2)
\tif obj2["tls"].(map[string]any)["alpn"] != nil {
\t\tt.Error("http2 别名没被当成 naive 处理")
\t}
\tobj3 := map[string]any{"type": "trojan", "tls": map[string]any{"enabled": true, "alpn": []string{"h2"}}}
\tstripNaiveUnsupportedTLS(obj3)
\tif obj3["tls"].(map[string]any)["alpn"] == nil {
\t\tt.Error("trojan 的 alpn 被误删了")
\t}
}
'''

LOG_BLOCK = '''- 修 sing-box 下 naive 节点的配置校验失败：`alpn is not supported on naive outbound`
  / `uTLS is not supported on naive outbound`。naive 出站固定走 HTTP/2，渲染 sing-box 配置时
  自动剔掉 `tls.alpn` 与 `tls.utls`（订阅里的 `?alp=`、机场 JSON 里的 `utls.fingerprint`、
  以及旧配置里已经存下的都算），面板里照旧显示，mihomo 侧不受影响。

'''

s = read(CFG)
changed = False

if 'func stripNaiveUnsupportedTLS(' not in s:
    if ANCHOR_FUNC not in s:
        raise SystemExit('patch-naive-alpn: config.go 里找不到 func Build')
    s = s.replace(ANCHOR_FUNC, HELPER + ANCHOR_FUNC, 1)
    changed = True

if 'stripNaiveUnsupportedTLS(obj)' not in s:
    if CALL_OLD not in s:
        raise SystemExit('patch-naive-alpn: config.go 里找不到节点循环锚点')
    s = s.replace(CALL_OLD, CALL_NEW, 1)
    changed = True

if changed:
    write(CFG, s)
    print('已修改', CFG)
else:
    print('无需修改', CFG)

t = read(CFG_TEST)
if 'TestStripNaiveUnsupportedTLS' not in t:
    write(CFG_TEST, t.rstrip('\n') + '\n' + TEST_BLOCK)
    print('已修改', CFG_TEST)
else:
    print('无需修改', CFG_TEST)

c = read(LOG)
if 'alpn is not supported on naive outbound' not in c:
    anchor = '## 未发布\n\n'
    if anchor not in c:
        raise SystemExit('patch-naive-alpn: CHANGELOG 里找不到「## 未发布」')
    write(LOG, c.replace(anchor, anchor + LOG_BLOCK, 1))
    print('已修改', LOG)
else:
    print('无需修改', LOG)
