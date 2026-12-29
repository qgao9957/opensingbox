package core

import (
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/sub"
)

// 一段真实机场会给出的 Clash 订阅，用来确认「导入 → 两个内核都能渲染」这条链没断。
const clashForRender = `proxies:
  - name: "SS-1"
    type: ss
    server: 1.1.1.1
    port: 8388
    cipher: aes-256-gcm
    password: pass
  - name: "SS-OBFS"
    type: ss
    server: 1.1.1.2
    port: 8389
    cipher: chacha20-ietf-poly1305
    password: pw2
    plugin: obfs
    plugin-opts:
      mode: http
      host: bing.com
  - name: "VM-WS"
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
    reality-opts:
      public-key: pubkey
      short-id: ab
    network: grpc
    grpc-opts:
      grpc-service-name: GunService
  - name: "TR-1"
    type: trojan
    server: 4.4.4.4
    port: 443
    password: tpass
    sni: t.example.com
    skip-cert-verify: true
  - name: "HY2-1"
    type: hysteria2
    server: 5.5.5.5
    port: 8443
    password: hpass
    sni: h.example.com
  - name: "TUIC-1"
    type: tuic
    server: 6.6.6.6
    port: 443
    uuid: uuid-x
    password: tpass
    sni: t.example.com
  - name: "NA-1"
    type: naive
    server: 7.7.7.7
    port: 443
    username: u
    password: p
    sni: n.example.com
`

func TestClashNodesConvertToMihomo(t *testing.T) {
	res := sub.Parse(clashForRender)
	if len(res.Nodes) != 8 {
		t.Fatalf("解析出 %d 个节点，期望 8：%v", len(res.Nodes), res.Errs)
	}
	for _, n := range res.Nodes {
		p, ok := toMihomoProxy(n)
		if !ok {
			t.Errorf("%s（%s）转不成 mihomo proxy", n.Tag, n.Type)
			continue
		}
		if len(p) == 0 {
			t.Errorf("%s 生成的 proxy 是空的", n.Tag)
		}
	}
}

func TestClashNodesRenderSingBox(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	res := sub.Parse(clashForRender)
	if len(res.Nodes) == 0 {
		t.Fatalf("没解析出节点：%v", res.Errs)
	}
	s := store.Default()
	s.Core = store.CoreSingBox
	s.Nodes = res.Nodes

	cfg, err := Build(s)
	if err != nil {
		t.Fatalf("sing-box 配置生成失败：%v", err)
	}
	tags := map[string]bool{}
	for _, o := range cfg["outbounds"].([]any) {
		if m, ok := o.(map[string]any); ok {
			if tag, ok := m["tag"].(string); ok {
				tags[tag] = true
			}
		}
	}
	// naive 是否落地取决于当前二进制能力探测，其余必须都在。
	for _, n := range res.Nodes {
		if strings.EqualFold(n.Type, "naive") {
			continue
		}
		if !tags[n.Tag] {
			t.Errorf("sing-box 配置里缺少节点 %s", n.Tag)
		}
	}
	if !tags["proxy"] && !tags["auto"] {
		t.Errorf("缺少策略组出站：%v", tags)
	}
}
