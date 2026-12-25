package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// fakeMihomo 在临时根下放一个「会报指定版本号」的 mihomo，用于 naive 能力探测。
func fakeMihomo(t *testing.T, ver string) {
	t.Helper()
	bin := filepath.Join(store.Root(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho 'Mihomo Meta v" + ver + " linux amd64'\n"
	if err := os.WriteFile(filepath.Join(bin, "mihomo"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func naiveNode() store.Node {
	return store.Node{
		Tag: "NA", Type: "naive", Server: "n.example.com",
		Outbound: map[string]any{
			"type": "naive", "server": "n.example.com", "server_port": 443,
			"username": "u", "password": "p",
			"tls": map[string]any{"enabled": true, "server_name": "n.example.com"},
		},
	}
}

func TestSingBoxSkipsNaiveNode(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Nodes = []store.Node{
		{Tag: "A", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x"}},
		naiveNode(),
	}
	cfg, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range cfg["outbounds"].([]any) {
		m := o.(map[string]any)
		if m["tag"] == "NA" {
			t.Fatal("naive 节点不该写进 sing-box 配置")
		}
	}
	for _, o := range cfg["outbounds"].([]any) {
		m := o.(map[string]any)
		if m["tag"] == "auto" {
			if members := m["outbounds"].([]string); len(members) != 1 || members[0] != "A" {
				t.Errorf("自动优选应只剩 trojan：%v", members)
			}
		}
	}
}

func TestBuildMihomoWithNaive(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	fakeMihomo(t, "1.19.36")
	s := store.Default()
	s.Core = store.CoreMihomo
	s.Nodes = []store.Node{
		{Tag: "A", Type: "trojan", Server: "1.1.1.1", Outbound: map[string]any{
			"type": "trojan", "server": "1.1.1.1", "server_port": 443, "password": "x",
			"tls": map[string]any{"enabled": true, "server_name": "a.example.com"},
		}},
		naiveNode(),
	}
	s.Selected = "NA"
	root, skipped, err := BuildMihomo(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 0 {
		t.Fatalf("mihomo 不该跳过任何节点：%v", skipped)
	}
	b := string(encodeYAML(root))
	for _, want := range []string{
		`"name": "NA"`, `"type": "naive"`, `"username": "u"`,
		`"type": "trojan"`, `"proxy-groups"`, `"MATCH,proxy"`,
		`"external-controller": "127.0.0.1:9090"`,
	} {
		if !strings.Contains(b, want) {
			t.Errorf("YAML 里缺 %s\n%s", want, b)
		}
	}
	// 选中的节点要排在手动选择组第一位，等于默认出口
	idxNA := strings.Index(b, `"proxies": ["NA", "auto", "A"]`)
	if idxNA < 0 {
		t.Errorf("手动选择组顺序不对（应 NA 优先）：\n%s", b)
	}
}

func TestBuildMihomoNoNodes(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	s.Core = store.CoreMihomo
	root, _, err := BuildMihomo(s)
	if err != nil {
		t.Fatal(err)
	}
	b := string(encodeYAML(root))
	if !strings.Contains(b, `"MATCH,DIRECT"`) {
		t.Errorf("没有节点时应兜底直连：\n%s", b)
	}
	if strings.Contains(b, `"proxy-groups"`) {
		t.Errorf("没有节点时不该生成策略组：\n%s", b)
	}
}

func TestRenderForDispatch(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	s := store.Default()
	if b, _ := RenderFor(s); !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
		t.Errorf("sing-box 应渲染 JSON：%s", b)
	}
	s.Core = store.CoreMihomo
	b, err := RenderFor(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"mixed-port": 7890`) {
		t.Errorf("mihomo 应渲染 YAML：%s", b)
	}
}

func TestYAMLEncoding(t *testing.T) {
	root := omap{
		kv("proxies", []any{
			omap{kv("name", "A"), kv("port", 443), kv("tls", true), kv("ws-opts", omap{kv("path", "/x")})},
		}),
		kv("rules", []any{"MATCH,DIRECT"}),
		kv("empty", []any{}),
		kv("blank", omap{}),
	}
	got := string(encodeYAML(root))
	want := `"proxies":
  - "name": "A"
    "port": 443
    "tls": true
    "ws-opts":
      "path": "/x"
"rules": ["MATCH,DIRECT"]
"empty": []
"blank": {}
`
	if got != want {
		t.Errorf("YAML 输出不符合预期\n得到：\n%s\n期望：\n%s", got, want)
	}
}

// 1.19.35 及更早没有 naive 出站，写进配置会让整个内核 fatal，所以必须跳过。
func TestBuildMihomoNaiveSkippedOnOldCore(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	fakeMihomo(t, "1.19.35")
	s := store.Default()
	s.Core = store.CoreMihomo
	s.Nodes = []store.Node{naiveNode()}
	s.Selected = "NA"
	root, skipped, err := BuildMihomo(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 1 || skipped[0] != "NA" {
		t.Fatalf("旧版 mihomo 应跳过 naive：%v", skipped)
	}
	if b := string(encodeYAML(root)); strings.Contains(b, `"type": "naive"`) {
		t.Errorf("旧版 mihomo 的配置里不该出现 naive：\n%s", b)
	}
}
