package sub

import (
	"strings"
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// 导出必须能被自己的解析器读回去，否则对外订阅就是废的。
func TestExportRoundTrip(t *testing.T) {
	res := Parse(sample)
	links := Export(res.Nodes)
	if len(links) != len(res.Nodes) {
		t.Fatalf("有节点没导出：%d / %d -> %v", len(links), len(res.Nodes), links)
	}
	back := Parse(strings.Join(links, "\n"))
	if len(back.Nodes) != len(res.Nodes) {
		t.Fatalf("导出再解析节点数不一致：%d -> %d（%v）", len(res.Nodes), len(back.Nodes), back.Errs)
	}
	want := map[string]string{}
	for _, n := range res.Nodes {
		want[n.Tag] = n.Type
	}
	for _, n := range back.Nodes {
		if typ, ok := want[n.Tag]; ok && typ != n.Type {
			t.Errorf("%s 协议变了：%s -> %s", n.Tag, typ, n.Type)
		}
	}
}

func TestExportNaiveAndTuic(t *testing.T) {
	res := Parse("naive+https://u:p@n.example.com:443?sni=n.example.com#NA\n" +
		"tuic://uuid-x:pw@6.6.6.6:443?sni=t.example.com#TUIC")
	if len(res.Nodes) != 2 {
		t.Fatalf("解析失败：%v", res.Errs)
	}
	links := Export(res.Nodes)
	if len(links) != 2 {
		t.Fatalf("应导出 2 条：%v", links)
	}
	if !strings.HasPrefix(links[0], "naive+https://") {
		t.Errorf("naive 链接前缀不对：%s", links[0])
	}
	if !strings.HasPrefix(links[1], "tuic://") {
		t.Errorf("tuic 链接前缀不对：%s", links[1])
	}
}

func TestExportTextIsBase64(t *testing.T) {
	res := Parse(sample)
	text := ExportText(res.Nodes)
	if strings.Contains(text, "://") {
		t.Errorf("通用订阅应该整体 base64，不该含明文链接：%s", text)
	}
	back := Parse(text)
	if len(back.Nodes) != len(res.Nodes) {
		t.Errorf("base64 订阅解不回来：%d -> %d", len(res.Nodes), len(back.Nodes))
	}
}

func trojanNode(tag, server string, port int) store.Node {
	return store.Node{
		Tag: tag, Type: "trojan", Server: server,
		Outbound: map[string]any{
			"type": "trojan", "server": server, "server_port": port, "password": "p",
			"tls": map[string]any{"enabled": true, "server_name": server},
		},
	}
}

func TestMergePrefixAndDedup(t *testing.T) {
	a := trojanNode("HK", "1.1.1.1", 443)
	b := trojanNode("HK", "1.1.1.1", 443) // 和 a 完全相同
	c := trojanNode("HK", "2.2.2.2", 443) // 同标签，不同服务器
	merged := Merge([]NamedNodes{
		{Name: "机场A", Nodes: []store.Node{a}},
		{Name: "机场B", Nodes: []store.Node{b, c}},
	})
	if len(merged) != 2 {
		t.Fatalf("重复节点应去掉，期望 2 个，实际 %d：%v", len(merged), tags(merged))
	}
	if merged[0].Tag != "机场A-HK" || merged[1].Tag != "机场B-HK" {
		t.Errorf("源名前缀不对：%v", tags(merged))
	}
	if merged[0].Outbound["tag"] != merged[0].Tag {
		t.Errorf("出站 tag 没同步：%v", merged[0].Outbound["tag"])
	}
}

func TestMergeSameNameDifferentNodes(t *testing.T) {
	a := trojanNode("HK", "1.1.1.1", 443)
	b := trojanNode("HK", "2.2.2.2", 443)
	merged := Merge([]NamedNodes{{Name: "A", Nodes: []store.Node{a, b}}})
	if len(merged) != 2 {
		t.Fatalf("应是 2 个节点：%v", tags(merged))
	}
	if merged[1].Tag != "A-HK-2" {
		t.Errorf("重名应加序号，实际 %s", merged[1].Tag)
	}
}

func tags(nodes []store.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Tag)
	}
	return out
}
