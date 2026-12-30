package core

// 链式代理与共享网络的内核侧生成。
//
// 链式代理在两个内核里都是「复制落地节点的出站，再挂上前置」：
//
//	sing-box  出站对象加 "detour": <前置 tag>
//	mihomo    代理对象加 "dialer-proxy": <前置名>
//
// 这样生成出来的链和普通节点完全同构，默认出口、13 类分流、测速、
// 订阅导出都能直接选中它，不需要为链路再单独造一套路由。

import (
	"sort"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ChainShareTag 是共享入口在 sing-box 里的 tag。
const ChainShareTag = "share-in"

// chainPlan 是一条能在当前内核下真正跑起来的链。
type chainPlan struct {
	Chain store.Chain
	Tag   string
	Node  store.Node
	Front string
}

// planChains 把设置里的链筛成可用的链：
// 落地必须是当前内核能跑的节点，前置必须是节点 / auto / proxy，其余（缺节点、被跳过、自指）直接忽略。
func planChains(s *store.Settings, usable func(store.Node) bool) []chainPlan {
	byTag := make(map[string]store.Node, len(s.Nodes))
	for _, n := range s.Nodes {
		if n.Tag != "" && n.Outbound != nil {
			byTag[n.Tag] = n
		}
	}
	out := make([]chainPlan, 0, len(s.Chains))
	seen := make(map[string]bool, len(s.Chains))
	for _, c := range s.Chains {
		c.Normalize()
		if !c.Enabled || c.Name == "" {
			continue
		}
		n, ok := byTag[c.Back]
		if !ok || !usable(n) {
			continue
		}
		front := c.Front
		if front == "" || front == c.Back {
			continue
		}
		if front != "auto" && front != "proxy" {
			if _, ok := byTag[front]; !ok {
				continue
			}
		}
		tag := c.Tag()
		if seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, chainPlan{Chain: c, Tag: tag, Node: n, Front: front})
	}
	return out
}

// singBoxUsable 判断某个节点在 sing-box 下能不能生成。
func singBoxUsable(n store.Node) bool {
	if n.Tag == "" || n.Outbound == nil {
		return false
	}
	return !(n.NeedsMihomo() && !NaiveSupported())
}

// singBoxNode 复制一份节点的出站对象（类型别名归一、去掉 sing-box 不认的 TLS 字段）。
func singBoxNode(n store.Node) map[string]any {
	obj := make(map[string]any, len(n.Outbound)+2)
	for k, v := range n.Outbound {
		obj[k] = v
	}
	if t, ok := obj["type"].(string); ok {
		obj["type"] = store.NormalizeNodeType(t)
	}
	stripNaiveUnsupportedTLS(obj)
	obj["tag"] = n.Tag
	return obj
}

// singBoxChains 生成链式代理的出站：落地出站复制一份，tag 换成链名，detour 指向前置。
func singBoxChains(s *store.Settings) []any {
	plans := planChains(s, singBoxUsable)
	out := make([]any, 0, len(plans))
	for _, p := range plans {
		obj := singBoxNode(p.Node)
		obj["tag"] = p.Tag
		obj["detour"] = p.Front
		out = append(out, obj)
	}
	return out
}

// mihomoChains 生成链式代理的代理对象：落地代理复制一份，名字换成链名，dialer-proxy 指向前置。
func mihomoChains(s *store.Settings) ([]any, []string, []string) {
	plans := planChains(s, func(n store.Node) bool {
		return !(n.NeedsMihomo() && !MihomoNaiveSupported())
	})
	proxies := make([]any, 0, len(plans))
	names := make([]string, 0, len(plans))
	var skipped []string
	for _, p := range plans {
		base, ok := toMihomoProxy(p.Node)
		if !ok {
			skipped = append(skipped, p.Tag)
			continue
		}
		// 名字换成链名，再挂上前置
		obj := make(omap, 0, len(base)+2)
		replaced := false
		for _, e := range base {
			if e.K == "name" {
				obj = append(obj, kv("name", p.Tag))
				replaced = true
				continue
			}
			obj = append(obj, e)
		}
		if !replaced {
			obj = append(omap{kv("name", p.Tag)}, obj...)
		}
		obj = append(obj, kv("dialer-proxy", p.Front))
		proxies = append(proxies, obj)
		names = append(names, p.Tag)
	}
	return proxies, names, skipped
}

// shareInbound 生成 sing-box 的共享入口（mixed 入站，开了认证就带 users）。
func shareInbound(s *store.Settings) map[string]any {
	if !s.Share.On {
		return nil
	}
	port := s.Share.Port
	if port <= 0 {
		port = store.DefaultSharePort
	}
	in := map[string]any{
		"type":        "mixed",
		"tag":         ChainShareTag,
		"listen":      "0.0.0.0",
		"listen_port": port,
	}
	if s.Share.Auth {
		in["users"] = []any{map[string]any{
			"username": s.Share.User,
			"password": s.Share.Pass,
		}}
	}
	return in
}

// shareListener 生成 mihomo 的共享入口（listeners 里的 mixed 监听）。
func shareListener(s *store.Settings) omap {
	port := s.Share.Port
	if port <= 0 {
		port = store.DefaultSharePort
	}
	l := omap{
		kv("name", ChainShareTag),
		kv("type", "mixed"),
		kv("port", port),
		kv("listen", "0.0.0.0"),
	}
	if s.Share.Auth {
		l = append(l, kv("users", []any{
			omap{kv("username", s.Share.User), kv("password", s.Share.Pass)},
		}))
	}
	return l
}

// chainNames 返回可用链的 tag 列表（保持设置里的顺序）。
func chainNames(plans []chainPlan) []string {
	out := make([]string, 0, len(plans))
	for _, p := range plans {
		out = append(out, p.Tag)
	}
	return out
}

// SortChains 按名字排序（导出/诊断里用，输出稳定）。
func SortChains(list []store.Chain) {
	sort.SliceStable(list, func(i, j int) bool {
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
}

// ChainInfo 是面板要显示的一条链的解析结果（包括为什么没生效）。
type ChainInfo struct {
	Chain  store.Chain `json:"chain"`
	Tag    string      `json:"tag"`
	Active bool        `json:"active"`
	Reason string      `json:"reason"`
}

// ChainInfos 逐条解释设置里的链：能不能在当前内核下跑，不能跑是缺什么。
func ChainInfos(s *store.Settings) []ChainInfo {
	byTag := make(map[string]store.Node, len(s.Nodes))
	for _, n := range s.Nodes {
		if n.Tag != "" && n.Outbound != nil {
			byTag[n.Tag] = n
		}
	}
	mihomo := store.NormalizeCore(s.Core) == store.CoreMihomo
	usable := func(n store.Node) bool {
		if !n.NeedsMihomo() {
			return true
		}
		if mihomo {
			return MihomoNaiveSupported()
		}
		return NaiveSupported()
	}
	out := make([]ChainInfo, 0, len(s.Chains))
	for _, c := range s.Chains {
		c.Normalize()
		info := ChainInfo{Chain: c, Tag: c.Tag()}
		switch {
		case !c.Enabled:
			info.Reason = "已停用"
		case c.Name == "":
			info.Reason = "还没起名字"
		case c.Back == "":
			info.Reason = "还没选落地节点"
		case c.Front == "":
			info.Reason = "还没选前置线路"
		default:
			n, ok := byTag[c.Back]
			switch {
			case !ok:
				info.Reason = "落地节点不存在（订阅更新后节点可能改名了）"
			case !usable(n):
				info.Reason = "落地节点在当前内核下不可用（naive 需要 mihomo 1.19.36+，或带 cronet 的 sing-box）"
			case c.Front == c.Back:
				info.Reason = "前置和落地不能是同一个节点"
			case c.Front != "auto" && c.Front != "proxy":
				if _, ok := byTag[c.Front]; !ok {
					info.Reason = "前置节点不存在"
				} else {
					info.Active = true
				}
			default:
				info.Active = true
			}
		}
		out = append(out, info)
	}
	return out
}
