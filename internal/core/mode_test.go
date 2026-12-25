package core

import (
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

func modeSettings(t *testing.T, mode string) *store.Settings {
	t.Helper()
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Mode = mode
	s.Nodes = []store.Node{{
		Tag: "T", Type: "trojan", Server: "1.1.1.1",
		Outbound: map[string]any{
			"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x",
			"tls": map[string]any{"enabled": true, "server_name": "a.example.com"},
		},
	}}
	return s
}

func TestSingBoxModeRule(t *testing.T) {
	s := modeSettings(t, store.ModeRule)
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	route := cfg["route"].(map[string]any)
	if route["final"] != "proxy" {
		t.Errorf("规则模式应走 proxy：%v", route["final"])
	}
	if n := len(route["rule_set"].([]any)); n != 2 {
		t.Errorf("规则模式应加载两个国内规则集，实际 %d", n)
	}
	if cfg["dns"].(map[string]any)["final"] != "dns-proxy" {
		t.Errorf("规则模式 DNS 应走代理")
	}
}

func TestSingBoxModeGlobal(t *testing.T) {
	s := modeSettings(t, store.ModeGlobal)
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	route := cfg["route"].(map[string]any)
	if route["final"] != "proxy" {
		t.Errorf("全局模式应走 proxy：%v", route["final"])
	}
	if n := len(route["rule_set"].([]any)); n != 0 {
		t.Errorf("全局模式不该加载国内规则集，实际 %d", n)
	}
	if n := len(route["rules"].([]any)); n != 3 {
		t.Errorf("全局模式只留嗅探/劫持 DNS/私网直连三条，实际 %d", n)
	}
}

func TestSingBoxModeDirect(t *testing.T) {
	s := modeSettings(t, store.ModeDirect)
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	route := cfg["route"].(map[string]any)
	if route["final"] != "direct" {
		t.Errorf("直连模式 final 应为 direct：%v", route["final"])
	}
	if cfg["dns"].(map[string]any)["final"] != "dns-direct" {
		t.Errorf("直连模式 DNS 应走直连")
	}
}

func TestMihomoModeRules(t *testing.T) {
	cases := []struct {
		mode     string
		want     string
		notWant  string
		hasGeoCN bool
	}{
		{store.ModeRule, "MATCH,proxy", "MATCH,DIRECT", true},
		{store.ModeGlobal, "MATCH,proxy", "GEOSITE,cn,DIRECT", false},
		{store.ModeDirect, "MATCH,DIRECT", "GEOSITE,cn,DIRECT", false},
	}
	for _, c := range cases {
		s := modeSettings(t, c.mode)
		root, _, err := BuildMihomo(s)
		if err != nil {
			t.Fatal(err)
		}
		b := string(encodeYAML(root))
		if !strings.Contains(b, c.want) {
			t.Errorf("%s 模式缺少 %s\n%s", c.mode, c.want, b)
		}
		if c.notWant == "MATCH,DIRECT" {
			// 规则模式必须能命中 proxy，不能兜底直连
			if strings.Contains(b, "MATCH,DIRECT") {
				t.Errorf("%s 模式不该兜底直连\n%s", c.mode, b)
			}
		} else if strings.Contains(b, c.notWant) {
			t.Errorf("%s 模式不该出现 %s\n%s", c.mode, c.notWant, b)
		}
		hasGeo := strings.Contains(b, "GEOSITE,cn,DIRECT")
		if hasGeo != c.hasGeoCN {
			t.Errorf("%s 模式 GEOSITE,cn 出现情况不对：%v", c.mode, hasGeo)
		}
	}
}

func TestClashProvider(t *testing.T) {
	s := modeSettings(t, store.ModeRule)
	s.Selected = "T"
	b, skipped, err := RenderClashProvider(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 0 {
		t.Errorf("不该跳过节点：%v", skipped)
	}
	text := string(b)
	for _, want := range []string{`"proxies"`, `"proxy-groups"`, `"name": "T"`, `"proxy"`} {
		if !strings.Contains(text, want) {
			t.Errorf("provider 里缺 %s\n%s", want, text)
		}
	}
	for _, notWant := range []string{`"tun"`, `"dns"`, `"rules"`} {
		if strings.Contains(text, notWant) {
			t.Errorf("provider 不该带 %s\n%s", notWant, text)
		}
	}
}
