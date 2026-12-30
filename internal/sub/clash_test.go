package sub

import "testing"

const clashSample = `port: 7890
mode: rule
proxies:
  - name: "香港-01"
    type: ss
    server: 1.1.1.1
    port: 8388
    cipher: aes-256-gcm
    password: pass
    udp: true
  - name: "OBFS-02"
    type: ss
    server: 1.1.1.2
    port: 8389
    cipher: chacha20-ietf-poly1305
    password: pw2
    plugin: obfs
    plugin-opts:
      mode: http
      host: bing.com
  - name: "VM-东京"
    type: vmess
    server: 2.2.2.2
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    alterId: 0
    cipher: auto
    tls: true
    servername: a.b.c
    client-fingerprint: chrome
    network: ws
    ws-opts:
      path: /ws
      headers:
        Host: a.b.c
  - name: "VL-REALITY"
    type: vless
    server: 3.3.3.3
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    flow: xtls-rprx-vision
    tls: true
    servername: a.b.c
    client-fingerprint: chrome
    reality-opts:
      public-key: pubkey
      short-id: ab
    network: grpc
    grpc-opts:
      grpc-service-name: GunService
  - name: "TR-节点"
    type: trojan
    server: 4.4.4.4
    port: 443
    password: tpass
    sni: t.example.com
    skip-cert-verify: true
    network: ws
    ws-opts:
      path: /tr
      headers:
        Host: t.example.com
  - name: "HY2-节点"
    type: hysteria2
    server: 5.5.5.5
    port: 8443
    password: hpass
    sni: h.example.com
    obfs: salamander
    obfs-password: ob
  - name: "TUIC-节点"
    type: tuic
    server: 6.6.6.6
    port: 443
    uuid: uuid-x
    password: tpass
    sni: t.example.com
    congestion-controller: bbr
  - name: "NA-节点"
    type: naive
    server: 7.7.7.7
    port: 443
    username: u
    password: p
    sni: n.example.com
  - name: "SSR-不支持"
    type: ssr
    server: 8.8.8.8
    port: 8388
proxy-groups:
  - name: 自动
    type: url-test
    proxies: ["香港-01", "OBFS-02"]
rules:
  - GEOIP,CN,DIRECT
`

func TestParseClash(t *testing.T) {
	res := Parse(clashSample)
	if len(res.Nodes) != 8 {
		t.Fatalf("期望 8 个节点，实际 %d（跳过 %d，错误 %v）", len(res.Nodes), res.Skipped, res.Errs)
	}
	if res.Skipped != 1 {
		t.Errorf("期望跳过 1 个（ssr），实际 %d", res.Skipped)
	}
	byTag := map[string]map[string]any{}
	for _, n := range res.Nodes {
		byTag[n.Tag] = n.Outbound
		if n.Outbound["tag"] != n.Tag {
			t.Errorf("%s 的出站 tag 没同步", n.Tag)
		}
	}

	if o := byTag["香港-01"]; o["type"] != "shadowsocks" || o["method"] != "aes-256-gcm" || o["password"] != "pass" {
		t.Errorf("ss 字段不对：%v", o)
	}
	if o := byTag["OBFS-02"]; o["plugin"] != "obfs-local" || o["plugin_opts"] != "obfs=http;obfs-host=bing.com" {
		t.Errorf("obfs 插件字段不对：%v", o)
	}

	vm := byTag["VM-东京"]
	if vm["uuid"] != "11111111-2222-3333-4444-555555555555" || vm["security"] != "auto" {
		t.Errorf("vmess 基础字段不对：%v", vm)
	}
	tlsObj, _ := vm["tls"].(map[string]any)
	if tlsObj == nil || tlsObj["server_name"] != "a.b.c" {
		t.Errorf("vmess tls 不对：%v", tlsObj)
	}
	if u, _ := tlsObj["utls"].(map[string]any); u == nil || u["fingerprint"] != "chrome" {
		t.Errorf("vmess utls 不对：%v", tlsObj)
	}
	tr, _ := vm["transport"].(map[string]any)
	if tr == nil || tr["type"] != "ws" || tr["path"] != "/ws" {
		t.Errorf("vmess transport 不对：%v", tr)
	}
	if h, _ := tr["headers"].(map[string]any); h == nil || h["Host"] != "a.b.c" {
		t.Errorf("vmess ws Host 不对：%v", tr)
	}

	vl := byTag["VL-REALITY"]
	vtls, _ := vl["tls"].(map[string]any)
	if vtls == nil {
		t.Fatalf("vless 没有 tls：%v", vl)
	}
	if r, _ := vtls["reality"].(map[string]any); r == nil || r["public_key"] != "pubkey" || r["short_id"] != "ab" {
		t.Errorf("vless reality 不对：%v", vtls)
	}
	if vl["flow"] != "xtls-rprx-vision" {
		t.Errorf("vless flow 不对：%v", vl)
	}
	if g, _ := vl["transport"].(map[string]any); g == nil || g["service_name"] != "GunService" {
		t.Errorf("vless grpc 不对：%v", vl["transport"])
	}

	trj := byTag["TR-节点"]
	if trj["password"] != "tpass" {
		t.Errorf("trojan 密码不对：%v", trj)
	}
	ttls, _ := trj["tls"].(map[string]any)
	if ttls == nil || ttls["server_name"] != "t.example.com" || ttls["insecure"] != true {
		t.Errorf("trojan tls 不对：%v", ttls)
	}

	hy := byTag["HY2-节点"]
	if o, _ := hy["obfs"].(map[string]any); o == nil || o["type"] != "salamander" || o["password"] != "ob" {
		t.Errorf("hysteria2 obfs 不对：%v", hy)
	}

	tu := byTag["TUIC-节点"]
	if tu["congestion_control"] != "bbr" || tu["udp_relay_mode"] != "native" {
		t.Errorf("tuic 字段不对：%v", tu)
	}

	na := byTag["NA-节点"]
	ntls, _ := na["tls"].(map[string]any)
	if na["username"] != "u" || ntls == nil || ntls["server_name"] != "n.example.com" {
		t.Errorf("naive 字段不对：%v", na)
	}
}

func TestParseClashNotYaml(t *testing.T) {
	res := Parse("proxies:\n  - name: x\n    type: ss\n")
	if len(res.Nodes) != 0 || len(res.Errs) == 0 {
		t.Fatalf("坏数据应该有错误提示，实际 nodes=%d errs=%v", len(res.Nodes), res.Errs)
	}
}

const singboxSample = `{
  "outbounds": [
    {"type": "selector", "tag": "proxy", "outbounds": ["vm-1", "ss-1"]},
    {"type": "direct", "tag": "direct"},
    {"type": "block", "tag": "block"},
    {"type": "vmess", "tag": "vm-1", "server": "1.2.3.4", "server_port": 443, "uuid": "11111111-2222-3333-4444-555555555555", "security": "auto"},
    {"type": "shadowsocks", "tag": "ss-1", "server": "5.6.7.8", "server_port": 8388, "method": "aes-256-gcm", "password": "pw"},
    {"type": "vless", "tag": "vl-1", "server": "9.9.9.9", "server_port": 443, "uuid": "11111111-2222-3333-4444-555555555555", "tls": {"enabled": true, "server_name": "x.y"}},
    {"type": "wireguard", "tag": "wg-1"},
    {"type": "hysteria2", "tag": "hy-1", "server": "10.0.0.1", "server_port": 8443, "password": "p"}
  ]
}`

func TestParseSingBox(t *testing.T) {
	res := Parse(singboxSample)
	if len(res.Nodes) != 4 {
		t.Fatalf("期望 4 个节点，实际 %d（跳过 %d，错误 %v）", len(res.Nodes), res.Skipped, res.Errs)
	}
	got := map[string]string{}
	for _, n := range res.Nodes {
		got[n.Tag] = n.Type
		if n.Outbound["tag"] != n.Tag {
			t.Errorf("%s 的出站 tag 没同步", n.Tag)
		}
	}
	want := map[string]string{"vm-1": "vmess", "ss-1": "shadowsocks", "vl-1": "vless", "hy-1": "hysteria2"}
	for tag, typ := range want {
		if got[tag] != typ {
			t.Errorf("%s 类型应为 %s，实际 %q", tag, typ, got[tag])
		}
	}
	if res.Skipped != 1 {
		t.Errorf("wireguard 应计 1 个跳过，实际 %d", res.Skipped)
	}
}

func TestParseMixedStillWorks(t *testing.T) {
	// 老格式不能被新分支抢走
	res := Parse(sample)
	if len(res.Nodes) != 6 {
		t.Fatalf("分享链接解析回归：%d 个节点，错误 %v", len(res.Nodes), res.Errs)
	}
}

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
