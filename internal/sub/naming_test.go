package sub

import (
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

func ssNode(tag, server, pass string) store.Node {
	return store.Node{
		Tag:    tag,
		Type:   "shadowsocks",
		Server: server,
		Outbound: map[string]any{
			"type": "shadowsocks", "tag": tag, "server": server, "server_port": 443,
			"method": "aes-128-gcm", "password": pass,
		},
	}
}

func tagsOf(nodes []store.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Tag)
	}
	return out
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMergeWithLegacyPrefix(t *testing.T) {
	groups := []NamedNodes{{Name: "机场A", Nodes: []store.Node{ssNode("HK 01", "1.1.1.1", "a")}}}
	got := tagsOf(MergeWith(groups, store.SubRule{}))
	if !same(got, []string{"机场A-HK 01"}) {
		t.Fatalf("默认前缀不对：%v", got)
	}
}

func TestMergeWithRenameAndRegion(t *testing.T) {
	rule := store.SubRule{
		On: true, Prefix: true, Sep: "｜",
		Renames: []store.SubRename{{From: "专线", To: "IPLC", On: true}},
		Regions: []store.SubRegion{{Kw: "香港", Label: "HK", On: true}, {Kw: "洛杉矶", Label: "US", On: true}},
	}
	groups := []NamedNodes{
		{Name: "机场A", Nodes: []store.Node{ssNode("香港 01 专线", "1.1.1.1", "a")}},
		{Name: "机场B", Nodes: []store.Node{ssNode("美国 洛杉矶 04", "2.2.2.2", "b")}},
	}
	got := tagsOf(MergeWith(groups, rule))
	if !same(got, []string{"机场A｜HK 01 IPLC", "机场B｜美国 US 04"}) {
		t.Fatalf("改名结果不对：%v", got)
	}
}

func TestMergeWithRegionDedupe(t *testing.T) {
	rule := store.SubRule{
		On: true, Prefix: false,
		Regions: []store.SubRegion{
			{Kw: "美国", Label: "US", On: true}, {Kw: "洛杉矶", Label: "US", On: true},
		},
	}
	groups := []NamedNodes{{Name: "机场B", Nodes: []store.Node{ssNode("美国 洛杉矶 04", "2.2.2.2", "b")}}}
	got := tagsOf(MergeWith(groups, rule))
	if !same(got, []string{"US 04"}) {
		t.Fatalf("相邻重复标签应折叠：%v", got)
	}
}

func TestMergeWithNoPrefix(t *testing.T) {
	rule := store.SubRule{On: true, Prefix: false, Sep: "-"}
	groups := []NamedNodes{{Name: "机场A", Nodes: []store.Node{ssNode("HK 01", "1.1.1.1", "a")}}}
	if got := tagsOf(MergeWith(groups, rule)); !same(got, []string{"HK 01"}) {
		t.Fatalf("关掉前缀后不该带订阅名：%v", got)
	}
}

func TestMergeWithDedupKeepsFirst(t *testing.T) {
	rule := store.SubRule{On: true, Prefix: false}
	a := ssNode("A-1", "9.9.9.9", "same")
	b := ssNode("B-1", "9.9.9.9", "same")
	got := tagsOf(MergeWith([]NamedNodes{{Name: "A", Nodes: []store.Node{a}}, {Name: "B", Nodes: []store.Node{b}}}, rule))
	if len(got) != 1 {
		t.Fatalf("同节点应去重，得到 %v", got)
	}
}

func TestMergeWithDuplicateNames(t *testing.T) {
	rule := store.SubRule{On: true, Prefix: false}
	groups := []NamedNodes{{Name: "A", Nodes: []store.Node{
		ssNode("HK", "1.1.1.1", "a"), ssNode("HK", "1.1.1.2", "b"),
	}}}
	got := tagsOf(MergeWith(groups, rule))
	if !same(got, []string{"HK", "HK-2"}) {
		t.Fatalf("重名应加序号：%v", got)
	}
}

func TestSortGroupsAndIDs(t *testing.T) {
	groups := []NamedNodes{{Name: "A"}, {Name: "B"}, {Name: "C"}}
	order := []string{"C-1", "A-1"}
	// SortGroups 按名字排（面板里 order 存的是 id，id→名字由调用方保证）
	got := make([]string, 0, 3)
	for _, g := range SortGroups(groups, []string{"C", "A"}) {
		got = append(got, g.Name)
	}
	if !same(got, []string{"C", "A", "B"}) {
		t.Fatalf("组顺序不对：%v", got)
	}
	_ = order
	ids := SortIDs([]string{"a", "b", "c"}, []string{"c", "a"})
	if !same(ids, []string{"c", "a", "b"}) {
		t.Fatalf("id 顺序不对：%v", ids)
	}
}

func TestSubRuleNormalize(t *testing.T) {
	r := store.SubRule{Sep: " ", Renames: []store.SubRename{{From: "", To: "x", On: true}, {From: "a", To: "b", On: true}}}
	r.Normalize()
	if r.Sep != "-" {
		t.Fatalf("空分隔符应回落为 -，得到 %q", r.Sep)
	}
	if len(r.Renames) != 1 || r.Renames[0].From != "a" {
		t.Fatalf("空 From 应被清掉：%v", r.Renames)
	}
	if len(store.DefaultRegions()) < 20 {
		t.Fatal("默认地区词表太少")
	}
}
