package panel

// 设置 → 链式代理 / 共享网络。
//
// 链式代理：前置线路 → 落地节点。生成内核配置时会复制落地节点的出站、挂上前置，
// 得到的链和普通节点同构，可以直接当默认出口，也可以在「目标分流」里单独指派。
//
// 共享网络：把代理端口开给局域网里的其它设备（手机、电视、另一台电脑），
// 可选账号密码；面板上给出 http / socks 地址与订阅链接，并列出正在用的设备。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// chainView 是前端要的一条链：解析结果 + 前后置的显示名。
func chainView(s *store.Settings, info core.ChainInfo) map[string]any {
	label := func(tag string) string {
		switch tag {
		case "auto":
			return "自动优选（auto）"
		case "proxy":
			return "当前策略组（proxy）"
		case "":
			return "未选择"
		}
		return tag
	}
	kind := ""
	for _, n := range s.Nodes {
		if n.Tag == info.Chain.Back {
			kind = store.NormalizeNodeType(n.Type)
		}
	}
	return map[string]any{
		"id":          info.Chain.ID,
		"name":        info.Chain.Name,
		"front":       info.Chain.Front,
		"back":        info.Chain.Back,
		"note":        info.Chain.Note,
		"enabled":     info.Chain.Enabled,
		"tag":         info.Tag,
		"active":      info.Active,
		"reason":      info.Reason,
		"front_label": label(info.Chain.Front),
		"back_label":  label(info.Chain.Back),
		"back_type":   kind,
	}
}

// chainPayload 是 GET / POST 都返回的整页数据。
func chainPayload(s *store.Settings) map[string]any {
	infos := core.ChainInfos(s)
	chains := make([]map[string]any, 0, len(infos))
	active := 0
	for _, info := range infos {
		v := chainView(s, info)
		if info.Active {
			active++
		}
		chains = append(chains, v)
	}
	nodes := make([]map[string]any, 0, len(s.Nodes))
	mihomo := store.NormalizeCore(s.Core) == store.CoreMihomo
	for _, n := range s.Nodes {
		usable := true
		if n.NeedsMihomo() {
			if mihomo {
				usable = core.MihomoNaiveSupported()
			} else {
				usable = core.NaiveSupported()
			}
		}
		nodes = append(nodes, map[string]any{
			"tag":    n.Tag,
			"source": n.Source,
			"type":   store.NormalizeNodeType(n.Type),
			"usable": usable,
		})
	}
	return map[string]any{
		"chains": chains,
		"nodes":  nodes,
		"fronts": []map[string]any{
			{"value": "auto", "label": "自动优选（延迟最低的节点当跳板）"},
			{"value": "proxy", "label": "当前策略组（跟着代理页选中的节点走）"},
		},
		"core":  store.NormalizeCore(s.Core),
		"total": len(chains),
		"live":  active,
		"max":   store.ChainMax,
	}
}

// handleV2Chain 处理 /api/v2/chain。
//
//	GET   列出所有链 + 可选节点 + 前置候选
//	POST  {"action":"add|update|remove|toggle","id":…,"name":…,"front":…,"back":…,"note":…,"enabled":true}
func (sv *Server) handleV2Chain(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	if r.Method == http.MethodGet {
		writeJSON(w, 200, chainPayload(s))
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Action  string `json:"action"`
		ID      string `json:"id"`
		Name    string `json:"name"`
		Front   string `json:"front"`
		Back    string `json:"back"`
		Note    string `json:"note"`
		Enabled *bool  `json:"enabled"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "add"
	}
	list := append([]store.Chain(nil), s.Chains...)
	idx, found := store.FindChain(list, req.ID)

	switch action {
	case "add":
		if len(list) >= store.ChainMax {
			writeJSON(w, 400, map[string]any{"error": fmt.Sprintf("最多只能建 %d 条链", store.ChainMax)})
			return
		}
		c := store.Chain{Name: req.Name, Front: req.Front, Back: req.Back, Note: req.Note, Enabled: true}
		if req.Enabled != nil {
			c.Enabled = *req.Enabled
		}
		c.Normalize()
		if msg := checkChain(s, c, 0, list); msg != "" {
			writeJSON(w, 400, map[string]any{"error": msg})
			return
		}
		list = append(list, c)
	case "update":
		if !found {
			writeJSON(w, 404, map[string]any{"error": "找不到这条链"})
			return
		}
		c := list[idx]
		if strings.TrimSpace(req.Name) != "" {
			c.Name = req.Name
		}
		c.Front = req.Front
		c.Back = req.Back
		c.Note = req.Note
		if req.Enabled != nil {
			c.Enabled = *req.Enabled
		}
		c.Normalize()
		if msg := checkChain(s, c, idx, list); msg != "" {
			writeJSON(w, 400, map[string]any{"error": msg})
			return
		}
		list[idx] = c
	case "toggle":
		if !found {
			writeJSON(w, 404, map[string]any{"error": "找不到这条链"})
			return
		}
		list[idx].Enabled = !list[idx].Enabled
	case "remove":
		if !found {
			writeJSON(w, 404, map[string]any{"error": "找不到这条链"})
			return
		}
		list = append(list[:idx], list[idx+1:]...)
	case "clear":
		list = nil
	default:
		writeJSON(w, 400, map[string]any{"error": "不认识的操作：" + action})
		return
	}

	s.Chains = store.SanitizeChains(list)
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	sv.audit(r, store.AuditConfig, "链式代理 "+action, chainTarget(s, req.ID), true)
	resp := chainPayload(s)
	resp["ok"] = true
	if err := sv.applyCore(); err != nil {
		resp["warn"] = "已保存，但立即生效失败：" + err.Error()
		resp["live_apply"] = false
	} else {
		resp["live_apply"] = true
	}
	writeJSON(w, 200, resp)
}

// chainTarget 给审计用的对象名：优先取链名。
func chainTarget(s *store.Settings, id string) string {
	if i, ok := store.FindChain(s.Chains, id); ok {
		return s.Chains[i].Name
	}
	return "全部"
}

// checkChain 校验一条链：名字不重复、落地节点存在、前置可解析。
func checkChain(s *store.Settings, c store.Chain, self int, list []store.Chain) string {
	name := strings.ToLower(strings.TrimSpace(c.Name))
	if name == "" {
		return "链的名字不能为空"
	}
	for i, other := range list {
		if i == self {
			continue
		}
		if strings.ToLower(strings.TrimSpace(other.Name)) == name {
			return "已经有同名的链了：" + other.Name
		}
	}
	if strings.TrimSpace(c.Back) == "" {
		return "请选择落地节点"
	}
	ok := false
	for _, n := range s.Nodes {
		if n.Tag == c.Back {
			ok = true
			break
		}
	}
	if !ok {
		return "落地节点不在当前节点列表里：" + c.Back
	}
	front := strings.TrimSpace(c.Front)
	if front == "" {
		return "请选择前置线路"
	}
	if front == c.Back {
		return "前置和落地不能是同一个节点"
	}
	if front == "auto" || front == "proxy" {
		return ""
	}
	for _, n := range s.Nodes {
		if n.Tag == front {
			return ""
		}
	}
	return "前置节点不在当前节点列表里：" + front
}

// shareView 拼「共享网络」这一页要显示的所有地址。
func shareView(s *store.Settings) map[string]any {
	lan := store.LanIP()
	sh := s.Share
	host := fmt.Sprintf("%s:%d", lan, sh.Port)
	entry := sh.Entry()
	userinfo := ""
	if entry != "" {
		userinfo = url.UserPassword(sh.User, sh.Pass).String() + "@"
	}
	httpURL := "http://" + userinfo + host
	socksURL := "socks5://" + userinfo + host

	subURL := ""
	panelURL := fmt.Sprintf("http://%s:%d", lan, s.PanelPort)
	if s.SubToken != "" {
		subURL = fmt.Sprintf("%s/sub/%s", panelURL, s.SubToken)
	}
	clash := ""
	if subURL != "" {
		clash = "clash://install-config?url=" + url.QueryEscape(subURL) + "&name=opensingbox"
	}
	return map[string]any{
		"share":      sh,
		"lan_ip":     lan,
		"panel_port": s.PanelPort,
		"panel_url":  panelURL,
		"http":       httpURL,
		"socks":      socksURL,
		"sub":        subURL,
		"clash":      clash,
		"admin":      panelURL + "/admin",
		"core":       store.NormalizeCore(s.Core),
	}
}

// handleV2Share 处理 /api/v2/share。
//
//	GET  返回共享开关、地址与订阅链接
//	POST {"on":true,"port":7891,"auth":true,"user":"…","pass":"…","regen":true}
func (sv *Server) handleV2Share(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	if r.Method == http.MethodGet {
		writeJSON(w, 200, shareView(s))
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		On    *bool  `json:"on"`
		Port  int    `json:"port"`
		Auth  *bool  `json:"auth"`
		User  string `json:"user"`
		Pass  string `json:"pass"`
		Regen bool   `json:"regen"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
	}
	sh := s.Share
	if req.On != nil {
		sh.On = *req.On
	}
	if req.Port > 0 {
		if req.Port < 1024 || req.Port > 65535 {
			writeJSON(w, 400, map[string]any{"error": "共享端口只能填 1024~65535"})
			return
		}
		sh.Port = req.Port
	}
	if req.Auth != nil {
		sh.Auth = *req.Auth
	}
	if strings.TrimSpace(req.User) != "" {
		sh.User = req.User
	}
	if strings.TrimSpace(req.Pass) != "" {
		sh.Pass = req.Pass
	}
	if req.Regen {
		sh.Pass = ""
	}
	before := s.Share
	sh.Normalize(s.PanelPort)
	if sh.Port == 7890 {
		writeJSON(w, 400, map[string]any{"error": "7890 是本机代理入口占用的端口，换一个（比如 7891）"})
		return
	}
	if sh.Port == s.PanelPort {
		writeJSON(w, 400, map[string]any{"error": "共享端口不能和面板端口相同"})
		return
	}
	s.Share = sh
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if before.On != sh.On || before.Port != sh.Port {
		sv.audit(r, store.AuditConfig, fmt.Sprintf("共享网络 %v/%d", sh.On, sh.Port), "局域网共享", true)
	}
	resp := shareView(s)
	resp["ok"] = true
	if err := sv.applyCore(); err != nil {
		resp["warn"] = "已保存，但立即生效失败：" + err.Error()
		resp["live_apply"] = false
	} else {
		resp["live_apply"] = true
	}
	writeJSON(w, 200, resp)
}
