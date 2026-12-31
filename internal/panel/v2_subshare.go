package panel

// 订阅分享：把已拉取的订阅单独对外暴露成一个 /sub/<token> 地址，方便发给别人用。
// 和「共享网络」不是一回事——那边是把本机代理端口开给局域网，这边是发布订阅链接。

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// shareNodes 返回这条分享应该放出去的节点；Sources 为空表示全部订阅。
func shareNodes(s *store.Settings, sh *store.SubShare) []store.Node {
	if sh == nil || len(sh.Sources) == 0 {
		return s.Nodes
	}
	keep := map[string]bool{}
	for _, n := range sh.Sources {
		keep[n] = true
	}
	out := make([]store.Node, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		if keep[n.Source] {
			out = append(out, n)
		}
	}
	return out
}

func subShareView(s *store.Settings) []map[string]any {
	list := make([]map[string]any, 0, len(s.Shares))
	for _, sh := range s.Shares {
		list = append(list, map[string]any{
			"id": sh.ID, "name": sh.Name, "sources": sh.Sources,
			"token": sh.Token, "link": "/sub/" + sh.Token,
			"enabled": sh.Enabled, "at": sh.At,
			"nodes": len(shareNodes(s, &sh)),
		})
	}
	return list
}

// handleV2SubShare 处理 /api/v2/subshare。
//
//	GET  列出所有分享
//	POST {"action":"create|update|toggle|del|regen","id":"","name":"","sources":["订阅名"]}
func (sv *Server) handleV2SubShare(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	if r.Method == http.MethodGet {
		writeJSON(w, 200, map[string]any{
			"shares": subShareView(s),
			"subs":   subNames(s),
			"path":   s.SubPath(),
		})
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Action  string   `json:"action"`
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Sources []string `json:"sources"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
	}
	switch strings.TrimSpace(req.Action) {
	case "create":
		sh := s.AddShare(req.Name, req.Sources)
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "id": sh.ID, "link": "/sub/" + sh.Token})
	case "update":
		sh := s.FindShare(req.ID)
		if sh == nil {
			writeJSON(w, 404, map[string]any{"error": "没有这条分享"})
			return
		}
		if strings.TrimSpace(req.Name) != "" {
			sh.Name = strings.TrimSpace(req.Name)
		}
		sh.Sources = req.Sources
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	case "toggle":
		sh := s.FindShare(req.ID)
		if sh == nil {
			writeJSON(w, 404, map[string]any{"error": "没有这条分享"})
			return
		}
		sh.Enabled = !sh.Enabled
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "enabled": sh.Enabled})
	case "regen":
		sh := s.FindShare(req.ID)
		if sh == nil {
			writeJSON(w, 404, map[string]any{"error": "没有这条分享"})
			return
		}
		sh.Token = store.RandHex(16)
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "link": "/sub/" + sh.Token})
	case "del":
		if !s.RemoveShare(req.ID) {
			writeJSON(w, 404, map[string]any{"error": "没有这条分享"})
			return
		}
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		writeJSON(w, 400, map[string]any{"error": "action 只支持 create / update / toggle / regen / del"})
	}
}

// subNames 列出当前所有订阅名，供「新增订阅分享」里勾选。
func subNames(s *store.Settings) []map[string]any {
	out := make([]map[string]any, 0, len(s.Subs))
	for _, src := range s.Subs {
		n := 0
		for _, node := range s.Nodes {
			if node.Source == src.Name {
				n++
			}
		}
		out = append(out, map[string]any{"name": src.Name, "nodes": n, "disabled": src.Disabled})
	}
	return out
}
