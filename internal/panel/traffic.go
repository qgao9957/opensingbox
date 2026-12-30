package panel

// 分流策略：给内置的每一类流量单独指定出口（跟随当前策略 / 直连 / 自动优选 / 负载均衡 / 某个节点）。
// 配置会写进 settings.json 的 group_routes，内核配置重新生成后生效。

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// flowOut 是「跟随当前策略」时那一类流量实际会走的出口。
func flowOut(s *store.Settings) string {
	kind := store.NormalizeCore(s.Core)
	tags := nodeTags(s)
	switch s.Selected {
	case "", store.SelectedAuto:
		return store.SelectedAuto
	case store.SelectedBalance:
		if kind == store.CoreMihomo {
			return store.SelectedBalance
		}
		return store.SelectedAuto
	}
	for _, t := range tags {
		if t == s.Selected {
			return t
		}
	}
	return store.SelectedAuto
}

func nodeTags(s *store.Settings) []string {
	out := make([]string, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		out = append(out, n.Tag)
	}
	return out
}

// groupRouteJSON 给前端：每类流量的当前设置与生效出口。
func groupRouteJSON(s *store.Settings, kind string) []map[string]any {
	tags := nodeTags(s)
	fallback := flowOut(s)
	out := make([]map[string]any, 0, len(core.TrafficGroups))
	for _, g := range core.TrafficGroups {
		route := s.GroupRoutes[g.Name]
		if route == "" {
			route = core.RouteFollow
		}
		out = append(out, map[string]any{
			"name":    g.Name,
			"domains": len(g.Domains),
			"cidrs":   len(g.CIDRs),
			"route":   route,
			"out":     core.GroupOutbound(s.GroupRoutes, g.Name, fallback, tags, kind == store.CoreMihomo),
		})
	}
	return out
}

// handleTraffic 处理 /api/traffic：
//
//	GET  列出每一类流量的出口
//	POST {"group":"Netflix","out":"direct|follow|auto|balance|<节点 tag>"}  改一类
func (sv *Server) handleTraffic(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	kind := store.NormalizeCore(s.Core)
	if r.Method == http.MethodGet {
		writeJSON(w, 200, map[string]any{"groups": groupRouteJSON(s, kind), "fallback": flowOut(s)})
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Group string `json:"group"`
		Out   string `json:"out"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	group := strings.TrimSpace(req.Group)
	out := strings.TrimSpace(req.Out)
	if group == "" {
		writeJSON(w, 400, map[string]any{"error": "缺少类别名"})
		return
	}
	known := false
	for _, g := range core.TrafficGroups {
		if g.Name == group {
			known = true
			break
		}
	}
	if !known {
		writeJSON(w, 400, map[string]any{"error": "未知的流量类别：" + group})
		return
	}
	if out != core.RouteFollow && out != "direct" && out != "auto" && out != "balance" {
		ok := false
		for _, t := range nodeTags(s) {
			if t == out {
				ok = true
				break
			}
		}
		if !ok {
			writeJSON(w, 400, map[string]any{"error": "出口只能是 follow / direct / auto / balance 或某个节点"})
			return
		}
	}
	if s.GroupRoutes == nil {
		s.GroupRoutes = map[string]string{}
	}
	if out == core.RouteFollow {
		delete(s.GroupRoutes, group)
	} else {
		s.GroupRoutes[group] = out
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	resp := map[string]any{"ok": true, "group": group, "out": out}
	if err := sv.applyCore(); err != nil {
		resp["warn"] = "已保存，但立即生效失败：" + err.Error()
		resp["live"] = false
	} else {
		resp["live"] = true
	}
	writeJSON(w, 200, resp)
}
