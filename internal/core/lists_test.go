package core

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// listsSettings 造一份带黑白名单的设置：一个 trojan 节点，四张表都填了（含需要清洗的写法）。
func listsSettings(mode string) *store.Settings {
	s := store.Default()
	s.Mode = mode
	s.Nodes = []store.Node{
		{Tag: "A", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{
			"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x",
			"tls": map[string]any{"enabled": true, "server_name": "a.example.com"},
		}},
	}
	s.Selected = "A"
	s.Lists = store.Lists{
		ProxyDomains:  []string{"*.Google.com", "openai.com", "openai.com"},
		DirectDomains: []string{"taobao.com", ".bilibili.com"},
		ProxyCIDRs:    []string{"8.8.8.8"},
		DirectCIDRs:   []string{"203.0.113.0/24", "192.168.31.7"},
	}
	return s
}

func TestListsClean(t *testing.T) {
	l := store.Lists{
		ProxyDomains:  []string{"*.Google.com", " openai.com ", "openai.com", "1.1.1.1", "a.com/x", ""},
		DirectDomains: []string{".bilibili.com", "bilibili.com."},
		ProxyCIDRs:    []string{"8.8.8.8", "8.8.8.8/32", "nonsense"},
		DirectCIDRs:   []string{"203.0.113.9/24", "2001:db8::1"},
	}.Clean()

	if got := strings.Join(l.ProxyDomains, ","); got != "google.com,openai.com" {
		t.Errorf("代理域名清洗不对：%s", got)
	}
	if got := strings.Join(l.DirectDomains, ","); got != "bilibili.com" {
		t.Errorf("直连域名清洗不对：%s", got)
	}
	if got := strings.Join(l.ProxyCIDRs, ","); got != "8.8.8.8/32" {
		t.Errorf("代理 IP 清洗不对：%s", got)
	}
	if got := strings.Join(l.DirectCIDRs, ","); got != "203.0.113.0/24,2001:db8::1/128" {
		t.Errorf("直连 IP 清洗不对：%s", got)
	}
}

// ruleIndex 在规则序列的 JSON 里找片段位置，找不到返回 -1。
func ruleIndex(t *testing.T, rules any, want string) int {
	t.Helper()
	b, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Index(string(b), want)
}

func TestSingBoxListsOrder(t *testing.T) {
	cfg, err := Build(listsSettings(store.ModeRule))
	if err != nil {
		t.Fatal(err)
	}
	rules := cfg["route"].(map[string]any)["rules"]

	direct := ruleIndex(t, rules, `"taobao.com"`)
	proxy := ruleIndex(t, rules, `"google.com"`)
	priv := ruleIndex(t, rules, `"ip_is_private"`)
	cn := ruleIndex(t, rules, `"geosite-cn"`)
	if direct < 0 || proxy < 0 {
		t.Fatalf("名单规则没写进配置：%s", mustJSON(rules))
	}
	// 强制直连域名 → 强制代理域名 → 私网直连 → 国内直连：靠顺序表达优先级
	if !(direct < proxy && proxy < priv && proxy < cn) {
		t.Errorf("规则顺序不对：direct=%d proxy=%d priv=%d cn=%d\n%s", direct, proxy, priv, cn, mustJSON(rules))
	}
	if i := ruleIndex(t, rules, `"8.8.8.8/32"`); i < 0 || i > priv {
		t.Errorf("代理 IP 规则应在私网直连之前")
	}
	if i := ruleIndex(t, rules, `"192.168.31.7/32"`); i < 0 || i > priv {
		t.Errorf("直连 IP 规则应在私网直连之前")
	}
	// 强制直连域名也要用直连 DNS 解析
	dnsRules := cfg["dns"].(map[string]any)["rules"]
	dd := ruleIndex(t, dnsRules, `"taobao.com"`)
	pd := ruleIndex(t, dnsRules, `"google.com"`)
	if dd < 0 || pd < 0 || !(dd < pd) {
		t.Errorf("DNS 规则顺序不对：direct=%d proxy=%d\n%s", dd, pd, mustJSON(dnsRules))
	}
}

func TestSingBoxListsIgnoredInDirectMode(t *testing.T) {
	cfg, err := Build(listsSettings(store.ModeDirect))
	if err != nil {
		t.Fatal(err)
	}
	rules := cfg["route"].(map[string]any)["rules"]
	for _, want := range []string{`"taobao.com"`, `"google.com"`, `"8.8.8.8/32"`} {
		if ruleIndex(t, rules, want) >= 0 {
			t.Errorf("直连模式下不该出现名单规则 %s", want)
		}
	}
	if cfg["route"].(map[string]any)["final"] != "direct" {
		t.Errorf("直连模式的 final 应是 direct")
	}
}

func TestMihomoListsOrder(t *testing.T) {
	root, _, err := BuildMihomo(listsSettings(store.ModeRule))
	if err != nil {
		t.Fatal(err)
	}
	y := string(encodeYAML(root))
	idx := func(s string) int { return strings.Index(y, s) }
	direct := idx(`DOMAIN-SUFFIX,taobao.com,DIRECT`)
	proxy := idx(`DOMAIN-SUFFIX,google.com,proxy`)
	ipDirect := idx(`IP-CIDR,203.0.113.0/24,DIRECT,no-resolve`)
	ipProxy := idx(`IP-CIDR,8.8.8.8/32,proxy,no-resolve`)
	priv := idx(`IP-CIDR,127.0.0.0/8,DIRECT,no-resolve`)
	cn := idx(`GEOSITE,cn,DIRECT`)
	if direct < 0 || proxy < 0 || ipDirect < 0 || ipProxy < 0 {
		t.Fatalf("名单规则没写进 mihomo 配置：\n%s", y)
	}
	if !(direct < proxy && proxy < priv && priv < cn) {
		t.Errorf("规则顺序不对：direct=%d proxy=%d priv=%d cn=%d", direct, proxy, priv, cn)
	}
	if !(ipDirect < priv && ipProxy < priv) {
		t.Errorf("IP 名单规则应排在私网直连之前：ipDirect=%d ipProxy=%d priv=%d", ipDirect, ipProxy, priv)
	}
	if i := idx(`+.google.com`); i < 0 {
		t.Errorf("代理域名应进 nameserver-policy：\n%s", y)
	}
}

func mustJSON(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
