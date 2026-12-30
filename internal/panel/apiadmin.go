package panel

// 设置 → API：权限组、API Key、操作审计。
//
// 三层关系：权限组决定「能干什么」，API Key 挂在一个组上，操作审计把每一次
// 带 Key 的调用和面板里的关键改动记下来。Key 走 X-API-Key 头（也接受 ?key=），
// 和面板密码的 session 并行，谁有效算谁。

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ctxKey 是往 request 里塞调用者信息的私有 key。
type ctxKey int

const ctxActor ctxKey = 0

// withActor 把调用者（面板密码 / key:名称）和权限组塞进 request。
func withActor(r *http.Request, actor, group string) *http.Request {
	ctx := context.WithValue(r.Context(), ctxActor, [2]string{actor, group})
	return r.WithContext(ctx)
}

// actorOf 取出调用者信息，取不到时按面板密码（管理员）算。
func actorOf(r *http.Request) (string, string) {
	if v, ok := r.Context().Value(ctxActor).([2]string); ok {
		return v[0], v[1]
	}
	return "面板密码", "admin"
}

// apiToken 从请求里取 API Key：优先 X-API-Key 头，其次 ?key= 查询参数。
func apiToken(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-API-Key")); v != "" {
		return v
	}
	return strings.TrimSpace(r.URL.Query().Get("key"))
}

// scopeFor 判断这次请求需要哪个作用域。
func scopeFor(r *http.Request) string {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return store.ScopeRead
	}
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/api/v2/apikeys"),
		strings.HasPrefix(p, "/api/v2/settings"),
		strings.HasPrefix(p, "/api/v2/import"),
		strings.HasPrefix(p, "/api/v2/audit"),
		strings.HasPrefix(p, "/api/password"),
		strings.HasPrefix(p, "/api/sub"):
		return store.ScopeConfig
	}
	return store.ScopeControl
}

// auditOn 读「审计持久化」开关（默认开）。
func (sv *Server) auditOn() bool { return !sv.settings().UI.AuditOff }

// audit 记一条审计；actor 取自 request。
func (sv *Server) audit(r *http.Request, typ, action, target string, ok bool) {
	actor, group := actorOf(r)
	res := "ok"
	if !ok {
		res = "fail"
	}
	store.AppendAudit(store.AuditEntry{
		Actor:  actor,
		Group:  group,
		Type:   typ,
		Action: action,
		Target: target,
		Result: res,
		IP:     clientIP(r),
	}, sv.auditOn())
}

// clientIP 取真实来源 IP（面板一般只在局域网里用，XFF 够用）。
func clientIP(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); v != "" {
		if i := strings.IndexByte(v, ','); i > 0 {
			return strings.TrimSpace(v[:i])
		}
		return v
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// keyView 是给前端的密钥视图（不含哈希）。
type keyView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Group    string `json:"group"`
	GroupLab string `json:"group_label"`
	Prefix   string `json:"prefix"`
	Created  string `json:"created"`
	LastUsed string `json:"last_used"`
	ExpireAt string `json:"expire_at"`
	Uses     int    `json:"uses"`
	Enabled  bool   `json:"enabled"`
	Expired  bool   `json:"expired"`
}

// handleAPIKeys 处理 /api/v2/apikeys：GET 列表，POST 增删与启停。
func (sv *Server) handleAPIKeys(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, apiKeyPayload())
	case http.MethodPost:
		var req struct {
			Action string `json:"action"`
			ID     string `json:"id"`
			Name   string `json:"name"`
			Group  string `json:"group"`
			Days   int    `json:"days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
		switch req.Action {
		case "create":
			_, k, token, err := store.NewAPIKey(req.Name, req.Group, req.Days)
			if err != nil {
				sv.audit(r, store.AuditKey, "创建 API Key", req.Name, false)
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			sv.audit(r, store.AuditKey, "创建 API Key（"+store.GroupBy(k.Group).Label+"）", k.Name, true)
			out := apiKeyPayload()
			out["token"] = token
			out["created_key"] = keyOf(k, time.Now())
			writeJSON(w, 200, out)
		case "remove":
			ks := store.LoadAPIKeys()
			name := ""
			for _, k := range ks.Keys {
				if k.ID == req.ID {
					name = k.Name
				}
			}
			ok := ks.Remove(req.ID)
			if ok {
				if err := store.SaveAPIKeys(ks); err != nil {
					writeJSON(w, 500, map[string]any{"error": err.Error()})
					return
				}
			}
			sv.audit(r, store.AuditKey, "删除 API Key", name, ok)
			writeJSON(w, 200, apiKeyPayload())
		case "toggle":
			ks := store.LoadAPIKeys()
			k, ok := ks.Toggle(req.ID)
			if ok {
				if err := store.SaveAPIKeys(ks); err != nil {
					writeJSON(w, 500, map[string]any{"error": err.Error()})
					return
				}
			}
			act := "启用 API Key"
			if ok && !k.Enabled {
				act = "停用 API Key"
			}
			sv.audit(r, store.AuditKey, act, k.Name, ok)
			writeJSON(w, 200, apiKeyPayload())
		default:
			writeJSON(w, 400, map[string]any{"error": "未知操作"})
		}
	default:
		methodNotAllowed(w)
	}
}

// keyOf 把存储结构转成前端视图。
func keyOf(k store.APIKey, now time.Time) keyView {
	return keyView{
		ID:       k.ID,
		Name:     k.Name,
		Group:    k.Group,
		GroupLab: store.GroupBy(k.Group).Label,
		Prefix:   k.Prefix,
		Created:  k.Created,
		LastUsed: k.LastUsed,
		ExpireAt: k.ExpireAt,
		Uses:     k.Uses,
		Enabled:  k.Enabled,
		Expired:  k.Expired(now),
	}
}

// apiKeyPayload 组出「权限组 + 密钥」的响应体。
func apiKeyPayload() map[string]any {
	ks := store.LoadAPIKeys()
	now := time.Now()
	counts := map[string]int{}
	views := make([]keyView, 0, len(ks.Keys))
	active := 0
	for _, k := range ks.Keys {
		counts[k.Group]++
		v := keyOf(k, now)
		if v.Enabled && !v.Expired {
			active++
		}
		views = append(views, v)
	}
	groups := make([]map[string]any, 0, 3)
	for _, g := range store.APIGroups() {
		groups = append(groups, map[string]any{
			"name":   g.Name,
			"label":  g.Label,
			"desc":   g.Desc,
			"scopes": g.Scopes,
			"keys":   counts[g.Name],
		})
	}
	return map[string]any{
		"groups": groups,
		"keys":   views,
		"total":  len(views),
		"active": active,
		"now":    now.Format("2006-01-02 15:04:05"),
	}
}

// handleAudit 处理 /api/v2/audit：按关键词 / 类型 / 权限组分页查审计。
func (sv *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	q := r.URL.Query().Get("q")
	typ := r.URL.Query().Get("type")
	group := r.URL.Query().Get("group")
	size := 10
	if v, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil && v >= 5 && v <= 100 {
		size = v
	}
	page := 1
	if v, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && v > 0 {
		page = v
	}
	all := store.QueryAudit(q, typ, group)
	total := len(all)
	pages := (total + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * size
	end := start + size
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	items := all[start:end]
	if items == nil {
		items = []store.AuditEntry{}
	}
	writeJSON(w, 200, map[string]any{
		"items":   items,
		"total":   total,
		"page":    page,
		"pages":   pages,
		"size":    size,
		"types":   store.AuditTypes(),
		"groups":  store.APIGroups(),
		"persist": !sv.settings().UI.AuditOff,
		"now":     time.Now().Format("2006-01-02 15:04:05"),
	})
}
