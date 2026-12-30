package core

import (
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// chainFixture 造一份「两个节点 + 一条链 + 共享网络」的设置。
func chainFixture(t *testing.T) *store.Settings {
	t.Helper()
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Nodes = []store.Node{
		{Tag: "中转-HK", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x"}},
		{Tag: "落地-JP", Type: "shadowsocks", Server: "2.2.2.2", Outbound: map[string]any{"type": "shadowsocks", "server": "2.2.2.2", "server_port": 8388, "method": "aes-128-gcm", "password": "y"}},
	}
	s.Chains = store.SanitizeChains([]store.Chain{
		{Name: "中转→落地", Front: "中转-HK", Back: "落地-JP", Enabled: true},
	})
	s.Share = store.Share{On: true, Port: 7891, Auth: true, User: "home", Pass: "pass1234"}
	return s
}

func TestBuildChainSingBox(t *testing.T) {
	s := chainFixture(t)
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	tag := store.ChainPrefix + "中转→落地"
	var chain map[string]any
	var selector map[string]any
	for _, o := range cfg["outbounds"].([]any) {
		m := o.(map[string]any)
		if m["tag"] == tag {
			chain = m
		}
		if m["tag"] == "proxy" {
			selector = m
		}
	}
	if chain == nil {
		t.Fatalf("没有生成链式代理出站 %q", tag)
	}
	if chain["detour"] != "中转-HK" {
		t.Errorf("前置应指向前置节点，实际 %v", chain["detour"])
	}
	if chain["type"] != "shadowsocks" || chain["server"] != "2.2.2.2" {
		t.Errorf("链应该复制落地节点的出站，实际 %v", chain)
	}
	// 链必须能像普通节点一样被选中
	if selector == nil {
		t.Fatal("缺少 proxy 策略组")
	}
	found := false
	for _, v := range selector["outbounds"].([]string) {
		if v == tag {
			found = true
		}
	}
	if !found {
		t.Errorf("proxy 组的可选出口里应该有链：%v", selector["outbounds"])
	}
}

func TestBuildShareInbound(t *testing.T) {
	s := chainFixture(t)
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	var share map[string]any
	for _, in := range cfg["inbounds"].([]any) {
		m := in.(map[string]any)
		if m["tag"] == ChainShareTag {
			share = m
		}
	}
	if share == nil {
		t.Fatal("开了共享网络却没有生成共享入站")
	}
	if share["listen"] != "0.0.0.0" || share["listen_port"] != 7891 {
		t.Errorf("共享入站监听不对：%v", share)
	}
	users, ok := share["users"].([]any)
	if !ok || len(users) != 1 {
		t.Fatalf("开了认证却没带 users：%v", share["users"])
	}
	u := users[0].(map[string]any)
	if u["username"] != "home" || u["password"] != "pass1234" {
		t.Errorf("账号密码不对：%v", u)
	}

	// 关掉共享就不该有入站
	s.Share.On = false
	cfg, err = Build(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range cfg["inbounds"].([]any) {
		if in.(map[string]any)["tag"] == ChainShareTag {
			t.Fatal("关了共享网络还生成了共享入站")
		}
	}
}

func TestBuildMihomoChainAndShare(t *testing.T) {
	s := chainFixture(t)
	root, _, err := BuildMihomo(s)
	if err != nil {
		t.Fatal(err)
	}
	yaml := string(encodeYAML(root))
	tag := store.ChainPrefix + "中转→落地"
	if !strings.Contains(yaml, tag) {
		t.Fatalf("没有生成链式代理\n%s", yaml)
	}
	if !strings.Contains(yaml, `"dialer-proxy": "中转-HK"`) {
		t.Errorf("链缺 dialer-proxy\n%s", yaml)
	}
	if !strings.Contains(yaml, `"allow-lan": true`) || !strings.Contains(yaml, `"bind-address": "*"`) {
		t.Errorf("共享网络没开 allow-lan\n%s", yaml)
	}
	if !strings.Contains(yaml, `"listeners":`) || !strings.Contains(yaml, `"port": 7891`) {
		t.Errorf("共享网络没生成 listeners\n%s", yaml)
	}
	if !strings.Contains(yaml, `"username": "home"`) {
		t.Errorf("共享网络没带账号\n%s", yaml)
	}
}

// 缺口节点 / 指向自己的链都不该生成，避免内核校验不过。
func TestChainSkippedWhenIncomplete(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Nodes = []store.Node{
		{Tag: "A", Type: "trojan", Outbound: map[string]any{"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x"}},
	}
	s.Chains = []store.Chain{
		{ID: "1", Name: "缺落地", Front: "A", Back: "不存在", Enabled: true},
		{ID: "2", Name: "自指", Front: "A", Back: "A", Enabled: true},
		{ID: "3", Name: "停用", Front: "A", Back: "A", Enabled: false},
	}
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range cfg["outbounds"].([]any) {
		tag, _ := o.(map[string]any)["tag"].(string)
		if strings.HasPrefix(tag, store.ChainPrefix) {
			t.Fatalf("不该生成链 %q", tag)
		}
	}
}
