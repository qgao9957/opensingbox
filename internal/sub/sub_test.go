package sub

import (
	"encoding/base64"
	"testing"
)

const sample = `ss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8388#香港-01
vmess://eyJ2IjoiMiIsInBzIjoi5rWLSzEiLCJhZGQiOiIyLjIuMi4yIiwicG9ydCI6IjQ0MyIsImlkIjoiMTExMTExMTEtMjIyMi0zMzMzLTQ0NDQtNTU1NTU1NTU1NTU1IiwiYWlkIjoiMCIsInNjeSI6ImF1dG8iLCJuZXQiOiJ3cyIsInBhdGgiOiIvd3MiLCJob3N0IjoiYS5iLmMiLCJ0bHMiOiJ0bHMifQ==
vless://11111111-2222-3333-4444-555555555555@3.3.3.3:443?security=reality&sni=a.b.c&pbk=pubkey&sid=ab&type=grpc&path=%2Fsvc#REALITY-01
trojan://pass@4.4.4.4:443?sni=t.example.com#Trojan-01
hysteria2://pw@5.5.5.5:8443?sni=h.example.com&insecure=1&obfs=salamander&obfs-password=x#HY2-01
tuic://uuid-x:pw@6.6.6.6:443?sni=t.example.com#TUIC-01`

func TestParseLinks(t *testing.T) {
	res := Parse(sample)
	if len(res.Nodes) != 6 {
		t.Fatalf("期望 6 个节点，实际 %d（跳过 %d，错误 %v）", len(res.Nodes), res.Skipped, res.Errs)
	}
	want := map[string]string{
		"香港-01": "shadowsocks", "K1": "vmess", "REALITY-01": "vless",
		"Trojan-01": "trojan", "HY2-01": "hysteria2", "TUIC-01": "tuic",
	}
	for _, n := range res.Nodes {
		if typ, ok := want[n.Tag]; ok && typ != n.Type {
			t.Errorf("%s 类型应为 %s，实际 %s", n.Tag, typ, n.Type)
		}
		if n.Outbound["tag"] != n.Tag {
			t.Errorf("%s 的出站 tag 没同步：%v", n.Tag, n.Outbound["tag"])
		}
		if n.Server == "" {
			t.Errorf("%s 缺少服务器地址", n.Tag)
		}
	}
}

func TestParseRealityAndTransport(t *testing.T) {
	res := Parse("vless://11111111-2222-3333-4444-555555555555@3.3.3.3:443?security=reality&sni=a.b.c&pbk=pubkey&sid=ab&type=grpc&path=%2Fsvc&flow=xtls-rprx-vision#R")
	if len(res.Nodes) != 1 {
		t.Fatalf("解析失败：%v", res.Errs)
	}
	out := res.Nodes[0].Outbound
	tlsObj, ok := out["tls"].(map[string]any)
	if !ok {
		t.Fatalf("没有 tls 对象：%v", out)
	}
	if reality, ok := tlsObj["reality"].(map[string]any); !ok || reality["public_key"] != "pubkey" {
		t.Errorf("REALITY 参数不对：%v", tlsObj)
	}
	tr, ok := out["transport"].(map[string]any)
	if !ok || tr["type"] != "grpc" || tr["service_name"] != "svc" {
		t.Errorf("grpc 传输参数不对：%v", tr)
	}
	if out["flow"] != "xtls-rprx-vision" {
		t.Errorf("flow 丢失：%v", out["flow"])
	}
}

func TestDecodeBase64Subscription(t *testing.T) {
	raw := base64.StdEncoding.EncodeToString([]byte("ss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8388#A\nss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8389#B"))
	res := Parse(raw)
	if len(res.Nodes) != 2 {
		t.Fatalf("整段 base64 订阅应解出 2 个节点，实际 %d", len(res.Nodes))
	}
}

func TestDuplicateTagsGetSuffix(t *testing.T) {
	res := Parse("ss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8388#同名\nss://YWVzLTI1Ni1nY206cGFzcw@1.1.1.1:8389#同名")
	if len(res.Nodes) != 2 {
		t.Fatalf("应有 2 个节点")
	}
	if res.Nodes[0].Tag == res.Nodes[1].Tag {
		t.Errorf("重名节点没有自动去重：%s / %s", res.Nodes[0].Tag, res.Nodes[1].Tag)
	}
}

func TestParseNaive(t *testing.T) {
	link := "naive+https://user1:p%40ss@naive.example.com:443?sni=naive.example.com#Naive-01"
	res := Parse(link)
	if len(res.Nodes) != 1 {
		t.Fatalf("naive 链接应能解析：跳过 %d，错误 %v", res.Skipped, res.Errs)
	}
	n := res.Nodes[0]
	if n.Type != "naive" {
		t.Errorf("类型应为 naive，实际 %s", n.Type)
	}
	if !n.NeedsMihomo() {
		t.Errorf("naive 节点应标记为只有 mihomo 能用")
	}
	if n.Outbound["username"] != "user1" {
		t.Errorf("用户名解析不对：%v", n.Outbound["username"])
	}
	if n.Outbound["password"] != "p@ss" {
		t.Errorf("密码没做 URL 解码：%v", n.Outbound["password"])
	}
	tlsObj, ok := n.Outbound["tls"].(map[string]any)
	if !ok || tlsObj["server_name"] != "naive.example.com" {
		t.Errorf("tls 参数不对：%v", n.Outbound["tls"])
	}
}

func TestParseNaiveQuicAndBare(t *testing.T) {
	res := Parse("naive+quic://u:p@1.2.3.4:8443#Q\nnaive://u2:p2@5.6.7.8:443#B")
	if len(res.Nodes) != 2 {
		t.Fatalf("应解析出 2 个 naive 节点，实际 %d（%v）", len(res.Nodes), res.Errs)
	}
	for _, n := range res.Nodes {
		if n.Type != "naive" {
			t.Errorf("%s 类型不对：%s", n.Tag, n.Type)
		}
	}
}

func TestUnsupportedAndBadLines(t *testing.T) {
	res := Parse("http://example.com/x\n这不是链接\nss://bad")
	if len(res.Nodes) != 0 {
		t.Errorf("不该解析出节点：%v", res.Nodes)
	}
	if res.Skipped == 0 {
		t.Errorf("应该记录跳过的行数")
	}
}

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

// 146.gqqt 这类站点导出的 naive 链接会把 user:pass@host:port 整段 base64 掉
// （http2://<b64>?alp=<h2/1.1&padding=1&peer=host&tfo=0#name），以前会被当成「地址无效」。
func TestParseNaiveBase64Authority(t *testing.T) {
	auth := "u:secret@n.example.com:157447"
	one := base64.RawURLEncoding.EncodeToString([]byte(auth))
	two := base64.StdEncoding.EncodeToString([]byte(one))
	userB64 := base64.StdEncoding.EncodeToString([]byte("u:secret"))

	cases := []struct {
		link string
		port int
	}{
		{"http2://" + one + "?alp=%3Ch2%2F1.1&padding=1&peer=n.example.com&tfo=0#B1", 157447},
		{"http2://" + two + "#B2", 157447},
		{"naive+https://" + userB64 + "@n.example.com:157447#B3", 157447},
		{"http2://n.example.com:157447?username=u&password=secret#B4", 157447},
		{"http2://" + base64.StdEncoding.EncodeToString([]byte("naive+https://u:secret@n.example.com:443")) + "#B5", 443},
		{"http2://" + base64.RawURLEncoding.EncodeToString([]byte("u:secret@n.example.com")) + "?peer=n.example.com#B6", 443},
	}
	for _, c := range cases {
		link := c.link
		res := Parse(link)
		if len(res.Nodes) != 1 {
			t.Fatalf("%s 没解析出来：跳过 %d，错误 %v", link, res.Skipped, res.Errs)
		}
		n := res.Nodes[0]
		if n.Type != "naive" || n.Outbound["type"] != "naive" {
			t.Errorf("%s 类型不对：%s / %v", link, n.Type, n.Outbound["type"])
		}
		if n.Server != "n.example.com" || n.Outbound["server_port"] != c.port {
			t.Errorf("%s 地址端口不对：%s:%v", link, n.Server, n.Outbound["server_port"])
		}
		if n.Outbound["username"] != "u" || n.Outbound["password"] != "secret" {
			t.Errorf("%s 账号密码不对：%v / %v", link, n.Outbound["username"], n.Outbound["password"])
		}
	}

	// 带 alp / peer 的那条要落到 tls 上
	res := Parse("http2://" + one + "?alp=%3Ch2%2F1.1&peer=peer.example.com#B5")
	tls, ok := res.Nodes[0].Outbound["tls"].(map[string]any)
	if !ok {
		t.Fatal("没有 tls 对象")
	}
	if tls["server_name"] != "peer.example.com" {
		t.Errorf("peer 没映射成 server_name：%v", tls["server_name"])
	}
	alpn, _ := tls["alpn"].([]string)
	if len(alpn) != 2 || alpn[0] != "h2" || alpn[1] != "http/1.1" {
		t.Errorf("alp 解析不对：%v", tls["alpn"])
	}
}

// anytls：三条导入入口（分享链接 / Clash YAML / sing-box JSON）都要认。
func TestParseAnyTLS(t *testing.T) {
	// 分享链接：带 REALITY
	link := "anytls://pass123@1.2.3.4:22145?sni=a.example.com&fp=chrome&pbk=PUBKEY&sid=8a3d&type=tcp#AT"
	res := Parse(link)
	if len(res.Nodes) != 1 {
		t.Fatalf("链接没解析出来：%v %v", res.Errs, res.Skipped)
	}
	n := res.Nodes[0]
	if n.Type != "anytls" || n.Outbound["type"] != "anytls" {
		t.Fatalf("类型不对：%s / %v", n.Type, n.Outbound["type"])
	}
	if n.Outbound["password"] != "pass123" || n.Outbound["server_port"] != 22145 {
		t.Errorf("账号端口不对：%v %v", n.Outbound["password"], n.Outbound["server_port"])
	}
	tls, _ := n.Outbound["tls"].(map[string]any)
	if tls["server_name"] != "a.example.com" {
		t.Errorf("sni 没落到 server_name：%v", tls["server_name"])
	}
	r, _ := tls["reality"].(map[string]any)
	if r["public_key"] != "PUBKEY" || r["short_id"] != "8a3d" {
		t.Errorf("reality 没解出来：%v", r)
	}

	// Clash YAML
	yaml := "proxies:\n" +
		"  - name: AT2\n    type: anytls\n    server: 5.6.7.8\n    port: 8443\n    password: pw\n" +
		"    sni: b.example.com\n    reality-opts:\n      public-key: PK2\n      short-id: ab12\n"
	res2 := Parse(yaml)
	if len(res2.Nodes) != 1 || res2.Nodes[0].Type != "anytls" {
		t.Fatalf("Clash anytls 没解析出来：%v %v", res2.Errs, res2.Nodes)
	}
	tls2, _ := res2.Nodes[0].Outbound["tls"].(map[string]any)
	if r2, _ := tls2["reality"].(map[string]any); r2["public_key"] != "PK2" {
		t.Errorf("Clash reality 没解出来：%v", tls2)
	}

	// sing-box JSON
	doc := `{"outbounds":[{"type":"anytls","tag":"AT3","server":"9.9.9.9","server_port":443,"password":"p3","tls":{"enabled":true,"server_name":"c.example.com"}}]}`
	res3 := Parse(doc)
	if len(res3.Nodes) != 1 || res3.Nodes[0].Tag != "AT3" {
		t.Fatalf("sing-box JSON 的 anytls 没解析出来：%v %v", res3.Errs, res3.Skipped)
	}
}
