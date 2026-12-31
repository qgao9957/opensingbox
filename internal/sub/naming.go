package sub

// 合并订阅后的节点统一改名：加订阅名前缀、批量替换、地区关键词归一。
// 规则来自面板「设置 → 订阅管理 → 节点命名规则」。

import (
	"sort"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// MergeWith 按规则合并多条订阅的节点：
//   - 同一订阅内同名节点自动加 -2、-3；
//   - 同协议 + 同服务器 + 同端口 + 同凭据视为重复，只保留第一个；
//   - 规则开启时按「替换 → 地区归一 → 加前缀」的顺序改标签，否则只加「订阅名-」前缀。
func MergeWith(groups []NamedNodes, rule store.SubRule) []store.Node {
	rule.Normalize()
	out := make([]store.Node, 0)
	seenKey := map[string]bool{}
	seenTag := map[string]bool{}
	for _, g := range groups {
		for _, n := range g.Nodes {
			key := nodeKey(n)
			if key != "" && seenKey[key] {
				continue
			}
			if key != "" {
				seenKey[key] = true
			}
			tag := n.Tag
			if rule.On {
				tag = applyRenames(tag, rule.Renames)
				tag = applyRegions(tag, rule.Regions)
			}
			prefix := g.Name
			if rule.On && !rule.Prefix {
				prefix = ""
			}
			if prefix != "" {
				sep := rule.Sep
				if sep == "" {
					sep = "-"
				}
				tag = prefix + sep + tag
			}
			tag = uniqueTag(tag, seenTag)
			n.Tag = tag
			n.Source = g.Name
			if n.Outbound != nil {
				n.Outbound["tag"] = tag
			}
			out = append(out, n)
		}
	}
	return out
}

// SortGroups 按规则里的订阅顺序排组，没写进 order 的排在后面（保持原顺序）。
func SortGroups(groups []NamedNodes, order []string) []NamedNodes {
	if len(order) == 0 {
		return groups
	}
	rank := make(map[string]int, len(order))
	for i, name := range order {
		rank[name] = i
	}
	out := make([]NamedNodes, len(groups))
	copy(out, groups)
	sort.SliceStable(out, func(i, j int) bool {
		ri, oki := rank[out[i].Name]
		rj, okj := rank[out[j].Name]
		if oki != okj {
			return oki
		}
		if oki && okj {
			return ri < rj
		}
		return false
	})
	return out
}

// SortIDs 把订阅 id 列表按规则里的顺序排好，用于面板列表展示。
func SortIDs(ids []string, order []string) []string {
	if len(order) == 0 {
		return ids
	}
	rank := make(map[string]int, len(order))
	for i, id := range order {
		rank[id] = i
	}
	out := make([]string, len(ids))
	copy(out, ids)
	sort.SliceStable(out, func(i, j int) bool {
		ri, oki := rank[out[i]]
		rj, okj := rank[out[j]]
		if oki != okj {
			return oki
		}
		if oki && okj {
			return ri < rj
		}
		return false
	})
	return out
}

// applyRenames 按顺序做字符串替换，跳过关闭或空的条目。
func applyRenames(tag string, list []store.SubRename) string {
	for _, r := range list {
		if !r.On || strings.TrimSpace(r.From) == "" {
			continue
		}
		tag = strings.ReplaceAll(tag, r.From, r.To)
	}
	return tag
}

// applyRegions 把「香港」「Hong Kong」这类关键词换成短标签。
// 「美国 洛杉矶 04」这种连写两个同行标签的，折完会把重复的标签去掉 →「US 04」。
func applyRegions(tag string, list []store.SubRegion) string {
	for _, r := range list {
		if !r.On || strings.TrimSpace(r.Kw) == "" {
			continue
		}
		tag = strings.ReplaceAll(tag, r.Kw, r.Label)
	}
	return dedupeWords(tag)
}

// dedupeWords 只去掉相邻重复的词（空格分隔），不动别的。
func dedupeWords(tag string) string {
	parts := strings.Fields(tag)
	if len(parts) < 2 {
		return tag
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if len(out) > 0 && out[len(out)-1] == p {
			continue
		}
		out = append(out, p)
	}
	res := strings.Join(out, " ")
	// 保留原本的中文/无空格写法
	if !strings.Contains(tag, " ") {
		return tag
	}
	return res
}
