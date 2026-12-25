package core

import (
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// procSettings 造一份带进程表的设置：一个 trojan 节点 + 域名表，用来核对顺序。
func procSettings(mode string) *store.Settings {
	s := listsSettings(mode)
	s.Lists.ProxyProcs = []string{"telegram", "/usr/bin/curl"}
	s.Lists.DirectProcs = []string{"steam"}
	return s
}

func TestSingBoxProcRulesOrder(t *testing.T) {
	cfg, err := Build(procSettings(store.ModeRule))
	if err != nil {
		t.Fatal(err)
	}
	rules := cfg["route"].(map[string]any)["rules"]
	all := mustJSON(rules)

	direct := ruleIndex(t, rules, `"steam"`)
	name := ruleIndex(t, rules, `"telegram"`)
	path := ruleIndex(t, rules, `"/usr/bin/curl"`)
	dom := ruleIndex(t, rules, `"taobao.com"`)
	if direct < 0 || name < 0 || path < 0 {
		t.Fatalf("进程规则没写进配置：%s", all)
	}
	// 进程比域名精确：进程规则一律排在域名名单前面
	if !(direct < name && name < dom && path < dom) {
		t.Errorf("进程规则顺序不对：direct=%d name=%d path=%d dom=%d\n%s", direct, name, path, dom, all)
	}
	// 含 / 的走 process_path，纯名字走 process_name
	var sawPath, sawName bool
	for _, r := range rules.([]any) {
		m := r.(map[string]any)
		if p, ok := m["process_path"].([]string); ok && len(p) == 1 && p[0] == "/usr/bin/curl" {
			sawPath = true
		}
		if n, ok := m["process_name"].([]string); ok {
			for _, v := range n {
				if v == "telegram" {
					sawName = true
				}
			}
		}
	}
	if !sawPath {
		t.Errorf("路径进程应生成 process_path：%s", all)
	}
	if !sawName {
		t.Errorf("名字进程应生成 process_name：%s", all)
	}
}

func TestSingBoxProcIgnoredInDirectMode(t *testing.T) {
	cfg, err := Build(procSettings(store.ModeDirect))
	if err != nil {
		t.Fatal(err)
	}
	rules := cfg["route"].(map[string]any)["rules"]
	if ruleIndex(t, rules, `"telegram"`) >= 0 {
		t.Error("直连模式下不该出现进程规则")
	}
}

func TestMihomoProcRules(t *testing.T) {
	root, _, err := BuildMihomo(procSettings(store.ModeRule))
	if err != nil {
		t.Fatal(err)
	}
	y := string(encodeYAML(root))
	for _, want := range []string{
		`"find-process-mode": "strict"`,
		"PROCESS-NAME,steam,DIRECT",
		"PROCESS-NAME,telegram,proxy",
		"PROCESS-PATH,/usr/bin/curl,proxy",
	} {
		if !strings.Contains(y, want) {
			t.Errorf("缺少 %q\n%s", want, y)
		}
	}
	// 进程规则要排在域名规则之前
	if strings.Index(y, "PROCESS-NAME,steam") > strings.Index(y, "DOMAIN-SUFFIX,taobao.com") {
		t.Error("进程规则应排在域名规则之前")
	}

	// 没有进程规则时保持 off，避免每次连接都查 /proc
	s := listsSettings(store.ModeRule)
	root, _, err = BuildMihomo(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encodeYAML(root)), `"find-process-mode": "off"`) {
		t.Error("无进程规则时应保持 off")
	}
}

func TestLimitsNormalize(t *testing.T) {
	l := store.Limits{
		Device: " br-lan ",
		Rules: []store.RateLimit{
			{CIDR: "192.168.1.50", Down: 2000, Up: 500},
			{CIDR: "192.168.1.50/32", Down: 3000, Up: 0}, // 与上一条重复（归一化后同网段）
			{CIDR: "not-an-ip", Down: 100, Up: 100},      // 非法
			{CIDR: "10.0.0.0/8", Down: 0, Up: 0},         // 两个方向都不限
			{CIDR: " 192.168.2.0/24 ", Down: 20000, Up: 0},
		},
	}
	got := l.Normalize()
	if got.Device != "br-lan" {
		t.Errorf("网卡未 trim：%q", got.Device)
	}
	if len(got.Rules) != 2 {
		t.Fatalf("应剩 2 条，得到 %d：%+v", len(got.Rules), got.Rules)
	}
	if got.Rules[0].CIDR != "192.168.1.50/32" || got.Rules[0].Down != 2000 {
		t.Errorf("首条应归一化为 /32 并保留原带宽：%+v", got.Rules[0])
	}
	if got.Rules[1].CIDR != "192.168.2.0/24" {
		t.Errorf("次条不对：%+v", got.Rules[1])
	}
}

func TestBuildRatePlan(t *testing.T) {
	l := store.Limits{Rules: []store.RateLimit{
		{CIDR: "192.168.1.50", Down: 2000, Up: 500},
		{CIDR: "192.168.1.0/24", Down: 20000, Up: 0},
	}}
	lines := strings.Join(BuildRatePlan(l, "br-lan").Lines(), "\n")
	for _, want := range []string{
		"tc qdisc add dev br-lan root handle 1: htb default 999",
		"htb rate 2000kbit ceil 2000kbit",
		"u32 match ip dst 192.168.1.50/32 flowid 1:1",
		"u32 match ip dst 192.168.1.0/24 flowid 1:2",
		"tc filter add dev br-lan parent ffff: protocol ip prio 1 u32 match ip src 192.168.1.50/32 action mirred egress redirect dev ifb0",
		"tc class add dev ifb0",
		"htb rate 500kbit ceil 500kbit",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("缺少 %q\n%s", want, lines)
		}
	}
	// 只配了下行的网段不该出现在上行重定向里
	if strings.Contains(lines, "match ip src 192.168.1.0/24 action mirred") {
		t.Error("上行未配置的网段不该被重定向进 ifb0")
	}
}

func TestBuildRatePlanIPv6(t *testing.T) {
	l := store.Limits{Rules: []store.RateLimit{{CIDR: "2001:db8::1", Down: 1000}}}
	lines := strings.Join(BuildRatePlan(l, "br-lan").Lines(), "\n")
	if !strings.Contains(lines, "protocol ip6 prio 1 u32 match ip6 dst 2001:db8::1/128 flowid 1:1") {
		t.Errorf("IPv6 应使用 ip6 选择器：\n%s", lines)
	}
}

func TestBuildRatePlanEmpty(t *testing.T) {
	p := BuildRatePlan(store.Limits{}, "br-lan")
	if len(p.Down) != 0 || len(p.Up) != 0 {
		t.Errorf("没有条目时不该生成命令：%+v", p)
	}
}
