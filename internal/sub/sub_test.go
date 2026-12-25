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
