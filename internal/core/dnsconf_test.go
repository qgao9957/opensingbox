package core

import (
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

func dnsTestSettings() *store.Settings {
	s := store.Default()
	s.Core = store.CoreSingBox
	s.DNS = store.DefaultDNS()
	s.DNS.RewritesOn = true
	s.DNS.Rewrites = []store.DNSRewrite{
		{From: "nas.home", To: "10.0.0.2", Mode: "ip", On: true},
		{From: "*.googleapis.cn", To: "*.googleapis.com", Mode: "domain", On: true},
		{From: "*.wild.lan", To: "10.0.0.9", Mode: "ip", On: true},
	}
	s.DNS.FakeIP = true
	s.DNS.FakeCIDR = "198.18.0.0/16"
	s.DNS.Allow = []string{"apple.com"}
	return s
}

// sing-box 侧：精确域名→固定 IP 用 predefined 应答，通配和 CNAME 改写不能出规则。
func TestSingboxDNSRewritePredefined(t *testing.T) {
	s := dnsTestSettings()
	out := singboxDNS(s, store.Lists{}, "direct")
	rules, _ := out["rules"].([]any)
	var predefined, fakeip int
	for _, r := range rules {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		if m["action"] == "predefined" {
			predefined++
			dom, _ := m["domain"].([]string)
			if len(dom) != 1 || dom[0] != "nas.home" {
				t.Fatalf("predefined 只该对精确域名生效，实际 %v", m["domain"])
			}
			ans, _ := m["answer"].([]string)
			if len(ans) != 1 || ans[0] != "nas.home. 60 IN A 10.0.0.2" {
				t.Fatalf("应答记录不对：%v", m["answer"])
			}
		}
		if m["server"] == "dns-fakeip" {
			fakeip++
		}
	}
	if predefined != 1 {
		t.Fatalf("期望 1 条 predefined（只有精确 IP 重写），实际 %d", predefined)
	}
	if fakeip == 0 {
		t.Fatal("FakeIP 开启时应把 A/AAAA 路由到 dns-fakeip")
	}
	servers, _ := out["servers"].([]any)
	found := false
	for _, srv := range servers {
		m, _ := srv.(map[string]any)
		if m["tag"] == "dns-fakeip" {
			found = true
			if m["type"] != "fakeip" || m["inet4_range"] == "" {
				t.Fatalf("fakeip 服务器字段不对：%v", m)
			}
		}
	}
	if !found {
		t.Fatal("dns-fakeip 服务器没写进配置")
	}
}

// 放行域名必须排在 FakeIP 规则前面，否则放行等于没放。
func TestSingboxDNSAllowBeforeFakeip(t *testing.T) {
	s := dnsTestSettings()
	out := singboxDNS(s, store.Lists{}, "direct")
	rules, _ := out["rules"].([]any)
	allowIdx, fakeIdx := -1, -1
	for i, r := range rules {
		m, _ := r.(map[string]any)
		if m["server"] == "dns-fakeip" {
			fakeIdx = i
		}
		if suf, ok := m["domain_suffix"].([]string); ok && len(suf) == 1 && suf[0] == "apple.com" {
			allowIdx = i
		}
	}
	if allowIdx < 0 || fakeIdx < 0 || allowIdx > fakeIdx {
		t.Fatalf("放行域名应在 FakeIP 之前：allow=%d fake=%d", allowIdx, fakeIdx)
	}
}
