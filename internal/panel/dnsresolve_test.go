package panel

import (
	"net"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

func TestDNSSuffixHit(t *testing.T) {
	cases := []struct {
		v, q string
		want bool
	}{
		{"google.com", "google.com", true},
		{"google.com", "www.google.com", true},
		{"google.com", "notgoogle.com", false},
		{"*.google.com", "a.b.google.com", true},
		{".google.com", "google.com", true},
		{"", "a.com", false},
	}
	for _, c := range cases {
		if got := dnsSuffixHit(c.v, c.q); got != c.want {
			t.Fatalf("dnsSuffixHit(%q,%q)=%v want %v", c.v, c.q, got, c.want)
		}
	}
}

func TestDNSRewriteTarget(t *testing.T) {
	w := store.DNSRewrite{From: "*.googleapis.cn", To: "*.googleapis.com", Mode: "domain"}
	if got := dnsRewriteTarget(w, "dns.googleapis.cn"); got != "dns.googleapis.com" {
		t.Fatalf("子域名改写=%q", got)
	}
	if got := dnsRewriteTarget(w, "googleapis.cn"); got != "googleapis.com" {
		t.Fatalf("裸域改写=%q", got)
	}
	if got := dnsRewriteTarget(w, "www.baidu.com"); got != "" {
		t.Fatalf("不匹配应返回空，得到 %q", got)
	}
	plain := store.DNSRewrite{From: "nas.home", To: "10.0.0.2", Mode: "ip"}
	if got := dnsRewriteTarget(plain, "nas.home"); got != "10.0.0.2" {
		t.Fatalf("ip 模式的目标=%q", got)
	}
}

func TestDNSAnswerRoundTrip(t *testing.T) {
	req := dnsWireFor("nas.home", 1)
	name, qtype, qend, ok := dnsParseQuestionFull(req)
	if !ok || name != "nas.home" || qtype != 1 {
		t.Fatalf("解析问题失败 name=%q type=%d ok=%v", name, qtype, ok)
	}
	resp := dnsAnswerIP(req, qend, net.ParseIP("10.0.0.2"), 60)
	if got := dnsParseAnswers(resp); len(got) != 1 || got[0] != "10.0.0.2" {
		t.Fatalf("应答地址=%v", got)
	}
	v6 := dnsAnswerIP(dnsWireFor("nas.home", 28), qend, net.ParseIP("fd00::1"), 60)
	if got := dnsParseAnswers(v6); len(got) != 1 || got[0] != "fd00::1" {
		t.Fatalf("AAAA 应答=%v", got)
	}
	empty := dnsEmptyAnswer(req, qend)
	if len(dnsParseAnswers(empty)) != 0 {
		t.Fatal("空应答不该带地址")
	}
	sf := dnsServFail(req, qend)
	if len(sf) < 12 || sf[3]&0x0f != 2 {
		t.Fatalf("SERVFAIL rcode=%d", sf[3]&0x0f)
	}
}

func TestDNSAllowAndRule(t *testing.T) {
	if !dnsAllowHit([]string{"apple.com"}, "www.apple.com") {
		t.Fatal("放行域名子域应命中")
	}
	if dnsAllowHit([]string{"apple.com"}, "apple.com.cn") {
		t.Fatal("相似域名不该命中")
	}
	suffix := store.DNSDomainRule{Match: "suffix", On: true, Values: []string{"+.bilibili.com"}}
	if !dnsRuleHit(suffix, "api.bilibili.com") {
		t.Fatal("后缀规则应命中")
	}
	exact := store.DNSDomainRule{Match: "domain", On: true, Values: []string{"bilibili.com"}}
	if dnsRuleHit(exact, "api.bilibili.com") {
		t.Fatal("精确规则不该命中子域")
	}
	kw := store.DNSDomainRule{Match: "keyword", On: true, Values: []string{"bili"}}
	if !dnsRuleHit(kw, "upos-hz.bilivideo.com") {
		t.Fatal("关键词规则应命中")
	}
}

func TestDNSPickUpstreamDirectDefaults(t *testing.T) {
	s := &store.Settings{}
	s.DNS.DirUps = []store.DNSUp{{Addr: "223.5.5.5"}}
	s.DNS.ProxyUps = []store.DNSUp{{Proto: "doh", Addr: "https://1.1.1.1/dns-query"}}
	s.Lists.ProxyDomains = []string{"google.com"}
	ups, proxy := dnsPickUpstream(s, "www.google.com")
	if !proxy || len(ups) == 0 {
		t.Fatalf("代理域名应走代理侧，proxy=%v ups=%d", proxy, len(ups))
	}
	ups, proxy = dnsPickUpstream(s, "nas.home")
	if proxy || len(ups) != 1 {
		t.Fatalf("内网域名应走直连，proxy=%v ups=%d", proxy, len(ups))
	}
}
