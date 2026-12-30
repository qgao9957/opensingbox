package store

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
