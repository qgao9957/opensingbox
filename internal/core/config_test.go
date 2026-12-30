package core

import (
	"encoding/json"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

func TestBuildWithoutNodes(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	route := cfg["route"].(map[string]any)
	if route["final"] != "direct" {
		t.Errorf("无节点时应兜底直连，实际 %v", route["final"])
	}
	outs := cfg["outbounds"].([]any)
	for _, o := range outs {
		m := o.(map[string]any)
		if m["tag"] == "proxy" || m["tag"] == "auto" {
			t.Errorf("没有节点时不该生成策略组：%v", m["tag"])
		}
	}
	if _, err := json.Marshal(cfg); err != nil {
		t.Fatalf("配置不能序列化：%v", err)
	}
}

func TestBuildWithNodes(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Nodes = []store.Node{
		{Tag: "A", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x"}},
		{Tag: "B", Type: "vless", Server: "2.2.2.2", Outbound: map[string]any{"type": "vless", "server": "2.2.2.2", "server_port": 443, "uuid": "u"}},
	}
	s.Selected = "B"
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	route := cfg["route"].(map[string]any)
	if route["final"] != "proxy" {
		t.Errorf("有节点时兜底应为 proxy，实际 %v", route["final"])
	}
	var selector, urltest map[string]any
	for _, o := range cfg["outbounds"].([]any) {
		m := o.(map[string]any)
		switch m["tag"] {
		case "proxy":
			selector = m
		case "auto":
			urltest = m
		}
	}
	if selector == nil || urltest == nil {
		t.Fatal("缺少 proxy / auto 策略组")
	}
	if selector["default"] != "B" {
		t.Errorf("选中节点没生效：%v", selector["default"])
	}
	if members := urltest["outbounds"].([]string); len(members) != 2 {
		t.Errorf("自动优选成员数不对：%v", members)
	}
}

func TestBuildKeepsSelectedFallback(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Nodes = []store.Node{{Tag: "A", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x"}}}
	s.Selected = "已经不存在的节点"
	cfg, _ := Build(s)
	for _, o := range cfg["outbounds"].([]any) {
		m := o.(map[string]any)
		if m["tag"] == "proxy" && m["default"] != "auto" {
			t.Errorf("选中节点失效时应回落到 auto，实际 %v", m["default"])
		}
	}
}

func TestDNSServerParsing(t *testing.T) {
	cases := []struct{ in, typ, server, path string }{
		{"223.5.5.5", "udp", "223.5.5.5", ""},
		{"https://1.1.1.1/dns-query", "https", "1.1.1.1", "/dns-query"},
		{"tls://8.8.8.8", "tls", "8.8.8.8", ""},
		{"quic://1.1.1.1", "quic", "1.1.1.1", ""},
	}
	for _, c := range cases {
		obj := dnsServer("t", c.in, "")
		if obj["type"] != c.typ || obj["server"] != c.server {
			t.Errorf("%s 解析成 %v/%v", c.in, obj["type"], obj["server"])
		}
		if c.path != "" && obj["path"] != c.path {
			t.Errorf("%s 的 path 丢了：%v", c.in, obj["path"])
		}
		if _, ok := obj["detour"]; ok {
			t.Errorf("直连 DNS 不该带 detour：%v", obj)
		}
	}
	if obj := dnsServer("t", "1.1.1.1", "proxy"); obj["detour"] != "proxy" {
		t.Errorf("代理 DNS 应带 detour=proxy：%v", obj)
	}
}

// sing-box 的 naive 出站只认 tls 里的 enabled / server_name / certificate 等少数几项，
// alpn、insecure、utls、disable_sni 这些写上去直接 FATAL。机场订阅里恰好都是标配。
func TestStripNaiveUnsupportedTLS(t *testing.T) {
	obj := map[string]any{
		"type": "naive", "server": "n.example.com", "server_port": 15744,
		"username": "u", "password": "p",
		"tls": map[string]any{
			"enabled":     true,
			"server_name": "n.example.com",
			"insecure":    true,
			"alpn":        []string{"h3", "h2", "http/1.1"},
			"utls":        map[string]any{"enabled": true, "fingerprint": "chrome"},
			"disable_sni": true,
		},
	}
	stripNaiveUnsupportedTLS(obj)
	tls, _ := obj["tls"].(map[string]any)
	for _, k := range []string{"alpn", "insecure", "utls", "disable_sni"} {
		if tls[k] != nil {
			t.Errorf("naive 出站不该带 %s：%v", k, tls[k])
		}
	}
	if tls["server_name"] != "n.example.com" || tls["enabled"] != true {
		t.Errorf("白名单字段被误删：%v", tls)
	}

	// 别的协议一个字都不能动
	trojan := map[string]any{"type": "trojan", "tls": map[string]any{"enabled": true, "alpn": []string{"h2"}, "insecure": true}}
	stripNaiveUnsupportedTLS(trojan)
	if trojan["tls"].(map[string]any)["alpn"] == nil || trojan["tls"].(map[string]any)["insecure"] == nil {
		t.Error("trojan 的 tls 字段被误删了")
	}

	// http2 是 naive 的别名，同样过滤
	alias := map[string]any{"type": "http2", "tls": map[string]any{"enabled": true, "alpn": []string{"h2"}, "insecure": true}}
	stripNaiveUnsupportedTLS(alias)
	if alias["tls"].(map[string]any)["alpn"] != nil {
		t.Error("http2 别名没被当成 naive 处理")
	}

	// 全都不认识时至少留下 enabled，别让配置缺 tls 块
	only := map[string]any{"type": "naive", "tls": map[string]any{"alpn": []string{"h2"}}}
	stripNaiveUnsupportedTLS(only)
	if only["tls"].(map[string]any)["enabled"] != true {
		t.Errorf("tls 被清空后应补 enabled：%v", only["tls"])
	}
}
