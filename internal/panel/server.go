// Package panel 提供 opensingbox 的 Web 面板：鉴权、状态、订阅导入、配置管理、
// 内核控制，并把内核的 Clash API 同源反代给 zashboard 前端。
package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/sub"
	"github.com/qgao9957/opensingbox/internal/svc"
)

// Version 是面板版本，发布时由构建脚本注入：-ldflags "-X ...panel.Version=v0.1.0"
var Version = "dev"

const (
	sessionCookie = "opensingbox_session"
	sessionTTL    = 7 * 24 * time.Hour
)

// Server 是面板的运行时状态。
type Server struct {
	mu sync.Mutex
	s  *store.Settings
}

// New 加载设置并返回面板实例。
func New() (*Server, error) {
	s, err := store.Load()
	if err != nil {
		return nil, err
	}
	sv := &Server{s: s}
	active = sv
	return sv, nil
}

// clashPaths 是反代给内核 Clash API 的路径前缀（与 zashboard 需要的一致）。
var clashPaths = []string{
	"/version", "/configs", "/proxies", "/connections", "/traffic", "/logs",
	"/memory", "/rules", "/group", "/providers", "/cache", "/restart", "/dns",
	"/script", "/profile", "/upgrade",
}

func (sv *Server) settings() *store.Settings {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	return sv.s
}

func (sv *Server) reload() error {
	s, err := store.Load()
	if err != nil {
		return err
	}
	sv.mu.Lock()
	sv.s = s
	sv.mu.Unlock()
	return nil
}

// Handler 返回挂好中间件的 http.Handler。
func (sv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/setup", sv.handleSetup)
	mux.HandleFunc("/api/login", sv.handleLogin)
	mux.HandleFunc("/api/logout", sv.handleLogout)
	mux.HandleFunc("/login", sv.handleAuthPage)
	mux.HandleFunc("/admin", sv.handleAdmin)
	mux.HandleFunc("/api/status", sv.auth(sv.handleStatus))
	mux.HandleFunc("/api/settings", sv.auth(sv.handleSettings))
	mux.HandleFunc("/api/password", sv.auth(sv.handlePassword))
	mux.HandleFunc("/api/sub", sv.auth(sv.handleSub))
	mux.HandleFunc("/api/subs", sv.auth(sv.handleSubs))
	mux.HandleFunc("/api/subs/regions", sv.auth(sv.handleSubRegions))
	mux.HandleFunc("/sub/", sv.handleSubFeed)
	mux.HandleFunc("/api/nodes", sv.auth(sv.handleNodes))
	mux.HandleFunc("/api/nodes/select", sv.auth(sv.handleSelect))
	mux.HandleFunc("/api/latency", sv.auth(sv.handleLatency))
	mux.HandleFunc("/api/traffic", sv.auth(sv.handleTraffic))
	mux.HandleFunc("/api/traffic/prefs", sv.auth(sv.handleTrafficPrefs))
	mux.HandleFunc("/api/overview", sv.auth(sv.handleOverview))
	mux.HandleFunc("/api/probes", sv.auth(sv.handleProbes))
	mux.HandleFunc("/api/conns", sv.auth(sv.handleConns))
	mux.HandleFunc("/api/groups", sv.auth(sv.handleGroups))
	mux.HandleFunc("/api/v2/settings", sv.auth(sv.handleV2Settings))
	mux.HandleFunc("/api/v2/score", sv.auth(sv.handleScore))
	mux.HandleFunc("/api/v2/export", sv.auth(sv.handleV2Export))
	mux.HandleFunc("/api/v2/import", sv.auth(sv.handleV2Import))
	mux.HandleFunc("/api/v2/diag", sv.auth(sv.handleV2Diag))
	mux.HandleFunc("/api/v2/apikeys", sv.auth(sv.handleAPIKeys))
	mux.HandleFunc("/api/v2/audit", sv.auth(sv.handleAudit))
	mux.HandleFunc("/api/v2/logs", sv.auth(sv.handleV2Logs))
	mux.HandleFunc("/api/v2/dns", sv.auth(sv.handleV2DNS))
	mux.HandleFunc("/api/v2/dns/queries", sv.auth(sv.handleDNSQueries))
	mux.HandleFunc("/api/v2/agent/help", sv.auth(sv.handleAgentHelp))
	mux.HandleFunc("/api/v2/dns/action", sv.auth(sv.handleV2DNSAction))
	mux.HandleFunc("/api/v2/chain", sv.auth(sv.handleV2Chain))
	mux.HandleFunc("/api/v2/share", sv.auth(sv.handleV2Share))
	mux.HandleFunc("/api/v2/subshare", sv.auth(sv.handleV2SubShare))
	mux.HandleFunc("/admin/v2", sv.handleAdmin)
	mux.HandleFunc("/admin/classic", sv.handleClassic)
	mux.HandleFunc("/api/config", sv.auth(sv.handleConfig))
	mux.HandleFunc("/api/logs", sv.auth(sv.handleLogs))
	mux.HandleFunc("/api/core/", sv.auth(sv.handleCore))
	mux.HandleFunc("/api/update", sv.auth(sv.handleUpdate))
	mux.HandleFunc("/", sv.handleRoot)
	return mux
}

// ---------- 鉴权 ----------

func (sv *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 带 API Key 的请求走 Key 的权限组，和面板密码的 session 互不干扰。
		if tok := apiToken(r); tok != "" {
			sv.authByKey(w, r, next, tok)
			return
		}
		s := sv.settings()
		if !s.HasPassword() {
			writeJSON(w, 409, map[string]any{"error": "面板还没有设置密码", "setup": true})
			return
		}
		c, err := r.Cookie(sessionCookie)
		if err != nil || !s.ValidSession(c.Value) {
			writeJSON(w, 401, map[string]any{"error": "未登录"})
			return
		}
		next(w, withActor(r, "面板密码", "admin"))
	}
}

// authByKey 用 API Key 鉴权，并按权限组判断这次请求能不能做。
func (sv *Server) authByKey(w http.ResponseWriter, r *http.Request, next http.HandlerFunc, tok string) {
	persist := sv.auditOn()
	ks := store.LoadAPIKeys()
	k, ok := ks.Verify(tok)
	if !ok {
		store.AppendAudit(store.AuditEntry{
			Actor:  "未知 Key",
			Type:   store.AuditAuth,
			Action: r.Method + " " + r.URL.Path + "（Key 无效、已停用或已过期）",
			Result: "fail",
			IP:     clientIP(r),
		}, persist)
		writeJSON(w, 401, map[string]any{"error": "API Key 无效、已停用或已过期"})
		return
	}
	scope := scopeFor(r)
	mod := moduleFor(r.URL.Path)
	denied := ""
	switch {
	case mod == "":
		// 没归到模块的接口按作用域粗判，避免漏网的路径被越权调用
		if !store.KeyCan(k.Group, scope) {
			denied = "需要 " + scope + " 作用域"
		}
	case mod == "apikey":
		// 密钥管理接口（含列表、回显、重发）始终拒绝 Key 调用，防止一把 Key 给自己提权或看别人的明文
		denied = "API 密钥管理接口不允许用 Key 调用"
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		if !k.CanRead(mod) {
			denied = "没有「" + store.ModuleLabel(mod) + "」的读权限"
		}
	default:
		if !k.CanWrite(mod) {
			denied = "没有「" + store.ModuleLabel(mod) + "」的写权限"
		}
	}
	if denied != "" {
		store.AppendAudit(store.AuditEntry{
			Actor:  "key:" + k.Name,
			Group:  k.Group,
			Type:   store.AuditAuth,
			Action: r.Method + " " + r.URL.Path + "（" + denied + "）",
			Result: "fail",
			IP:     clientIP(r),
		}, persist)
		writeJSON(w, 403, map[string]any{"error": "这把 Key（" + k.Name + "）" + denied})
		return
	}
	ks.Touch(k.ID)
	_ = store.SaveAPIKeys(ks)
	typ := store.AuditRead
	switch scope {
	case store.ScopeConfig:
		typ = store.AuditConfig
	case store.ScopeControl:
		typ = store.AuditControl
	}
	store.AppendAudit(store.AuditEntry{
		Actor:  "key:" + k.Name,
		Group:  k.Group,
		Type:   typ,
		Action: r.Method + " " + r.URL.Path,
		Result: "ok",
		IP:     clientIP(r),
	}, persist)
	next(w, withActor(r, "key:"+k.Name, k.Group))
}

func (sv *Server) setSession(w http.ResponseWriter) {
	s := sv.settings()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    s.SessionToken(sessionTTL),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (sv *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	s := sv.settings()
	if s.HasPassword() {
		writeJSON(w, 409, map[string]any{"error": "面板密码已经设置过了"})
		return
	}
	var req struct {
		Password string `json:"password"`
		Port     int    `json:"port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	if err := s.SetPassword(req.Password); err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	if req.Port > 0 {
		s.PanelPort = req.Port
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	sv.setSession(w)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (sv *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	s := sv.settings()
	if !s.CheckPassword(req.Password) {
		store.AppendAudit(store.AuditEntry{
			Actor:  "面板密码",
			Group:  "admin",
			Type:   store.AuditAuth,
			Action: "登录（密码不正确）",
			Result: "fail",
			IP:     clientIP(r),
		}, sv.auditOn())
		time.Sleep(400 * time.Millisecond)
		writeJSON(w, 401, map[string]any{"error": "密码不正确"})
		return
	}
	sv.audit(r, store.AuditAuth, "登录面板", "", true)
	sv.setSession(w)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (sv *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (sv *Server) handleAuthPage(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	name := store.NormalizePanelName(s.PanelName)
	if !s.HasPassword() {
		_, _ = io.WriteString(w, renderPage(setupPage, name))
		return
	}
	_, _ = io.WriteString(w, renderPage(loginPage, name))
}

// renderPage 把模板里的 {{NAME}} 换成面板名称（HTML 转义，名字里带 < > 也不会把页面搞坏）。
func renderPage(tpl, name string) string {
	if strings.TrimSpace(name) == "" {
		name = store.DefaultPanelName
	}
	return strings.ReplaceAll(tpl, "{{NAME}}", html.EscapeString(name))
}

// panelName 返回当前面板名称。
func (sv *Server) panelName() string {
	return store.NormalizePanelName(sv.settings().PanelName)
}

// ---------- 状态 ----------

func (sv *Server) status() map[string]any {
	s := sv.settings()
	ver, running := svc.CoreVersion()
	kind := store.NormalizeCore(s.Core)
	mihomoOnly := 0
	for _, n := range s.Nodes {
		if n.NeedsMihomo() {
			mihomoOnly++
		}
	}
	cores := make([]map[string]any, 0, len(store.Cores))
	for _, c := range store.Cores {
		_, err := os.Stat(store.BinPathFor(c))
		cores = append(cores, map[string]any{"name": c, "installed": err == nil})
	}
	return map[string]any{
		"running":      running,
		"core":         kind,
		"cores":        cores,
		"core_version": ver,
		"mode":         store.NormalizeMode(s.Mode),
		"mode_label":   store.ModeLabel(s.Mode),
		"modes":        store.Modes,
		"panel_port":   s.PanelPort,
		"nodes":        len(s.Nodes),
		"nodes_mihomo": mihomoOnly,
		// 当前 bin/sing-box 是否带得动 naive（带 with_naive_outbound 即可；glibc 包还要 cronet 库）。false 时 sing-box 下 naive 节点会被跳过。
		"naive_singbox": core.NaiveSupported(),
		// 当前 bin/mihomo 是否 >= 1.19.36（naive 出站从该版本才加入）。false 时 mihomo 下 naive 节点会被跳过。
		"naive_mihomo": core.MihomoNaiveSupported(),
		"subs":         len(s.Subs),
		"sub_token":    s.SubToken != "",
		"sub_path":     s.SubPath(),
		"sub_url":      s.SubURL,
		"sub_updated":  s.SubUpdated,
		"selected":     s.Selected,
		"groups":       groupRouteJSON(s, store.NormalizeCore(s.Core)),
		"balance_pool": len(balancePool(s)),
		"init":         svc.Kind(),
		"root":         store.Root(),
		"version":      Version,
	}
}

func (sv *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, sv.status())
}

// ---------- 设置 ----------

func (sv *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	if r.Method == http.MethodGet {
		writeJSON(w, 200, map[string]any{
			"panel_name": s.PanelName,
			"panel_port": s.PanelPort,
			"sub_url":    s.SubURL,
			"dns":        s.DNS,
			"tun":        s.TUN,
			"core":       store.NormalizeCore(s.Core),
			"mode":       store.NormalizeMode(s.Mode),
			"lists":      s.Lists.Clean(),
			"limits":     s.Limits.Normalize(),
			"rate_dev":   core.RateDevice(s.Limits),
		})
		return
	}
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		PanelName *string       `json:"panel_name"`
		PanelPort *int          `json:"panel_port"`
		SubURL    *string       `json:"sub_url"`
		DNS       *store.DNS    `json:"dns"`
		TUN       *store.TUN    `json:"tun"`
		Core      *string       `json:"core"`
		Mode      *string       `json:"mode"`
		Lists     *store.Lists  `json:"lists"`
		Limits    *store.Limits `json:"limits"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	portChanged := false
	coreChanged := false
	modeChanged := false
	if req.Core != nil {
		next := store.NormalizeCore(*req.Core)
		if next != store.NormalizeCore(s.Core) {
			if _, err := os.Stat(store.BinPathFor(next)); err != nil {
				writeJSON(w, 400, map[string]any{"error": next + " 内核没有安装，先跑一次安装脚本"})
				return
			}
			s.Core = next
			coreChanged = true
		}
	}
	if req.Mode != nil {
		next := store.NormalizeMode(*req.Mode)
		if next != store.NormalizeMode(s.Mode) {
			s.Mode = next
			modeChanged = true
		}
	}
	nameChanged := false
	if req.PanelName != nil {
		next := store.NormalizePanelName(*req.PanelName)
		if next != s.PanelName {
			s.PanelName = next
			nameChanged = true
		}
	}
	if req.PanelPort != nil && *req.PanelPort != s.PanelPort {
		if *req.PanelPort < 1 || *req.PanelPort > 65535 {
			writeJSON(w, 400, map[string]any{"error": "端口必须在 1-65535 之间"})
			return
		}
		s.PanelPort = *req.PanelPort
		portChanged = true
	}
	if req.Lists != nil {
		s.Lists = req.Lists.Clean()
	}
	limitsChanged := false
	if req.Limits != nil {
		next := req.Limits.Normalize()
		if !limitsEqual(next, s.Limits.Normalize()) {
			s.Limits = next
			limitsChanged = true
		}
	}
	if req.SubURL != nil {
		s.SubURL = strings.TrimSpace(*req.SubURL)
	}
	if req.DNS != nil {
		if strings.TrimSpace(req.DNS.Direct) != "" {
			s.DNS.Direct = strings.TrimSpace(req.DNS.Direct)
		}
		if strings.TrimSpace(req.DNS.Proxy) != "" {
			s.DNS.Proxy = strings.TrimSpace(req.DNS.Proxy)
		}
	}
	if req.TUN != nil {
		if req.TUN.Address != "" {
			s.TUN.Address = req.TUN.Address
		}
		if req.TUN.Stack != "" {
			s.TUN.Stack = req.TUN.Stack
		}
		if req.TUN.MTU > 0 {
			s.TUN.MTU = req.TUN.MTU
		}
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	resp := map[string]any{
		"ok":            true,
		"panel_name":    s.PanelName,
		"name_changed":  nameChanged,
		"panel_restart": portChanged,
		"core":          store.NormalizeCore(s.Core),
		"core_changed":  coreChanged,
		"mode":          store.NormalizeMode(s.Mode),
		"mode_changed":  modeChanged,
		"mode_label":    store.ModeLabel(s.Mode),
	}
	configChanged := coreChanged || modeChanged || req.Lists != nil || req.DNS != nil ||
		req.TUN != nil || req.SubURL != nil
	if !portChanged && configChanged {
		if err := sv.applyCore(); err != nil {
			resp["warn"] = err.Error()
		}
	}
	if limitsChanged {
		// 限速是系统层的 tc，和内核无关：保存就立刻重新下发，失败不阻断保存但要说清楚。
		resp["limits_applied"] = true
		if err := core.ApplyLimits(s.Limits); err != nil {
			resp["limits_applied"] = false
			resp["limits_error"] = err.Error()
		}
	}
	writeJSON(w, 200, resp)
	if portChanged {
		go func() {
			time.Sleep(600 * time.Millisecond)
			if err := svc.PanelRestart(); err != nil {
				log.Printf("端口已改，但自动重启面板失败：%v；请手动重启 opensingbox-panel 服务", err)
			}
		}()
	}
}

func (sv *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		New string `json:"new"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	s := sv.settings()
	if err := s.SetPassword(req.New); err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	sv.setSession(w)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- 订阅 ----------

// FetchSubscriptionForCLI 让命令行复用订阅拉取逻辑（带同样的 UA 与超时）。
func FetchSubscriptionForCLI(rawURL, ua string) (string, error) {
	return fetchSubscription(rawURL)
}

func fetchSubscription(rawURL string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "opensingbox/"+Version)
	client := http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("拉取订阅失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("拉取订阅失败：HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (sv *Server) handleSub(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		URL       string `json:"url"`
		Text      string `json:"text"`
		Update    bool   `json:"update"`
		NoRestart bool   `json:"no_restart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	s := sv.settings()
	raw := req.Text
	target := strings.TrimSpace(req.URL)
	if target == "" && req.Update {
		target = s.SubURL
	}
	if raw == "" {
		if target == "" {
			writeJSON(w, 400, map[string]any{"error": "请填写订阅链接或粘贴节点内容"})
			return
		}
		body, err := fetchSubscription(target)
		if err != nil {
			writeJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		raw = body
	}
	res := sub.Parse(raw)
	if len(res.Nodes) == 0 {
		msg := "没有解析到可用节点"
		if len(res.Errs) > 0 {
			msg += "：" + strings.Join(res.Errs, "；")
		}
		writeJSON(w, 400, map[string]any{"error": msg, "skipped": res.Skipped})
		return
	}
	srcName := ""
	if target != "" {
		srcName = subNameFromURL(target)
		for i := range res.Nodes {
			res.Nodes[i].Source = srcName
		}
	}
	s.Nodes = res.Nodes
	if target != "" {
		s.SubURL = target
		s.SubUpdated = time.Now().Format("2006-01-02 15:04:05")
		// 顺手登记成订阅源：以后在面板里加几条源就能一键合并
		known := false
		for _, src := range s.Subs {
			if src.URL == target {
				known = true
				break
			}
		}
		if !known {
			src := s.AddSub(subNameFromURL(target), target)
			if p := s.FindSub(src.ID); p != nil {
				p.Count = len(res.Nodes)
				p.Updated = s.SubUpdated
			}
		}
	} else {
		s.SubUpdated = time.Now().Format("2006-01-02 15:04:05")
	}
	// 选中的节点如果在新订阅里不存在，回到自动优选
	found := s.Selected == "auto" || s.Selected == ""
	for _, n := range s.Nodes {
		if n.Tag == s.Selected {
			found = true
			break
		}
	}
	if !found {
		s.Selected = "auto"
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	resp := map[string]any{"ok": true, "added": len(res.Nodes), "skipped": res.Skipped, "errors": res.Errs}
	if !req.NoRestart {
		if err := sv.applyCore(); err != nil {
			resp["warn"] = err.Error()
		}
	}
	writeJSON(w, 200, resp)
}

// ---------- 订阅源合并与对外订阅服务 ----------

// subNameFromURL 用域名当默认源名，避免列表里全是“订阅 1”。
func subNameFromURL(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return strings.TrimPrefix(u.Host, "www.")
	}
	return ""
}

// mergeSubs 依次拉取启用的订阅源、合并去重、写回节点，并按需重启内核。
func (sv *Server) mergeSubs(s *store.Settings, noRestart bool) (map[string]any, error) {
	if len(s.EnabledSubs()) == 0 {
		return nil, fmt.Errorf("没有启用的订阅源，先在「订阅源」里加一条")
	}
	rule := s.SubRule
	rule.Normalize()
	groups := make([]sub.NamedNodes, 0, len(s.Subs))
	details := make([]map[string]any, 0, len(s.Subs))
	errs := make([]string, 0)
	now := time.Now().Format("2006-01-02 15:04:05")
	// 按规则里的订阅顺序拉取，节点进池子的先后就跟着这个顺序走
	for _, i := range subOrderIndex(s.Subs, rule.Order) {
		src := &s.Subs[i]
		if src.Disabled || strings.TrimSpace(src.URL) == "" {
			continue
		}
		body, err := fetchSubscription(src.URL)
		if err != nil {
			details = append(details, map[string]any{"id": src.ID, "name": src.Name, "error": err.Error()})
			errs = append(errs, src.Name+"："+err.Error())
			continue
		}
		res := sub.Parse(body)
		src.Count = len(res.Nodes)
		src.Updated = now
		if len(res.Nodes) == 0 {
			msg := "没有可用节点"
			if len(res.Errs) > 0 {
				msg += "：" + strings.Join(res.Errs, "；")
			}
			details = append(details, map[string]any{"id": src.ID, "name": src.Name, "error": msg})
			errs = append(errs, src.Name+"："+msg)
			continue
		}
		mihomoOnly := 0
		for _, n := range res.Nodes {
			if n.NeedsMihomo() {
				mihomoOnly++
			}
		}
		details = append(details, map[string]any{
			"id": src.ID, "name": src.Name, "count": len(res.Nodes), "naive": mihomoOnly, "updated": now,
		})
		groups = append(groups, sub.NamedNodes{Name: src.Name, Nodes: res.Nodes})
	}
	if len(groups) == 0 {
		return nil, fmt.Errorf("所有订阅源都没拉到节点：%s", strings.Join(errs, "；"))
	}
	merged := sub.MergeWith(groups, rule)
	s.Nodes = merged
	s.SubUpdated = now
	// 合并后标签带源名前缀，原来的选择多半已经不存在，回到自动优选
	s.Selected = "auto"
	if err := s.Save(); err != nil {
		return nil, err
	}
	resp := map[string]any{
		"ok":      true,
		"added":   len(merged),
		"sources": details,
		"errors":  errs,
		"nodes":   len(merged),
		"updated": now,
	}
	if !noRestart {
		if err := sv.applyCore(); err != nil {
			resp["warn"] = err.Error()
		}
	}
	return resp, nil
}

// subOrderIndex 按规则里的订阅顺序给出下标；没写进 order 的按原顺序接在后面。
func subOrderIndex(subs []store.SubSource, order []string) []int {
	idx := make([]int, 0, len(subs))
	rank := make(map[string]int, len(order))
	for i, id := range order {
		rank[id] = i
	}
	pick := func(want bool) {
		for i := range subs {
			if _, ok := rank[subs[i].ID]; ok == want {
				idx = append(idx, i)
			}
		}
	}
	// 有序的那批按 order 排
	type pair struct {
		i, r int
	}
	list := make([]pair, 0, len(order))
	for i := range subs {
		if r, ok := rank[subs[i].ID]; ok {
			list = append(list, pair{i, r})
		}
	}
	for a := 1; a < len(list); a++ {
		for b := a; b > 0 && list[b].r < list[b-1].r; b-- {
			list[b], list[b-1] = list[b-1], list[b]
		}
	}
	for _, p := range list {
		idx = append(idx, p.i)
	}
	pick(false)
	return idx
}

// handleSubRegions 给面板「填充常用地区」用的默认词表。
func (sv *Server) handleSubRegions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"regions": store.DefaultRegions()})
}

func (sv *Server) handleSubs(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	switch r.Method {
	case http.MethodGet:
		if s.SubToken == "" {
			s.EnsureSubToken()
			_ = s.Save()
		}
		list := make([]map[string]any, 0, len(s.Subs))
		for _, src := range s.Subs {
			list = append(list, map[string]any{
				"id": src.ID, "name": src.Name, "url": src.URL,
				"count": src.Count, "updated": src.Updated, "disabled": src.Disabled,
			})
		}
		writeJSON(w, 200, map[string]any{
			"sources": list,
			"token":   s.SubToken,
			"path":    s.SubPath(),
			"lan":     fmt.Sprintf("http://%s:%d", store.LanIP(), s.PanelPort),
			"nodes":   len(s.Nodes),
			"updated": s.SubUpdated,
			"rule":    s.SubRule,
		})
		return
	case http.MethodPost:
	default:
		methodNotAllowed(w)
		return
	}

	var req struct {
		Action    string         `json:"action"`
		ID        string         `json:"id"`
		Name      string         `json:"name"`
		URL       string         `json:"url"`
		Text      string         `json:"text"`
		NoRestart bool           `json:"no_restart"`
		Rule      *store.SubRule `json:"rule"`
		IDs       []string       `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	switch req.Action {
	case "add":
		link := strings.TrimSpace(req.URL)
		if !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
			writeJSON(w, 400, map[string]any{"error": "订阅源要是 http(s) 链接"})
			return
		}
		for _, src := range s.Subs {
			if src.URL == link {
				writeJSON(w, 400, map[string]any{"error": "这条订阅已经在列表里了"})
				return
			}
		}
		src := s.AddSub(orDefaultStr(req.Name, subNameFromURL(link)), link)
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "id": src.ID, "sources": len(s.Subs)})

	case "del":
		if !s.RemoveSub(req.ID) {
			writeJSON(w, 404, map[string]any{"error": "没有这条订阅源"})
			return
		}
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "sources": len(s.Subs)})

	case "toggle":
		src := s.FindSub(req.ID)
		if src == nil {
			writeJSON(w, 404, map[string]any{"error": "没有这条订阅源"})
			return
		}
		src.Disabled = !src.Disabled
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "id": src.ID, "disabled": src.Disabled})

	case "rule":
		if req.Rule != nil {
			r := *req.Rule
			r.Normalize()
			s.SubRule = r
		}
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		sv.audit(r, store.AuditConfig, "修改订阅命名规则", "", true)
		if len(s.Nodes) == 0 {
			writeJSON(w, 200, map[string]any{"ok": true, "rule": s.SubRule, "merged": 0})
			return
		}
		// 规则一变，标签就变，得重新拉一遍才有意义
		resp, err := sv.mergeSubs(s, req.NoRestart)
		if err != nil {
			writeJSON(w, 200, map[string]any{"ok": true, "rule": s.SubRule, "warn": err.Error()})
			return
		}
		resp["rule"] = s.SubRule
		writeJSON(w, 200, resp)

	case "reorder":
		ids := req.IDs
		if len(ids) == 0 {
			writeJSON(w, 400, map[string]any{"error": "顺序为空"})
			return
		}
		// 只保留真实存在的 id，再把没提到的接在后面
		have := map[string]bool{}
		for _, src := range s.Subs {
			have[src.ID] = true
		}
		order := make([]string, 0, len(s.Subs))
		seen := map[string]bool{}
		for _, id := range ids {
			if have[id] && !seen[id] {
				order = append(order, id)
				seen[id] = true
			}
		}
		for _, src := range s.Subs {
			if !seen[src.ID] {
				order = append(order, src.ID)
			}
		}
		s.SubRule.Order = order
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "order": order})

	case "merge":
		resp, err := sv.mergeSubs(s, req.NoRestart)
		if err != nil {
			writeJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, resp)

	case "links":
		raw := strings.TrimSpace(req.Text)
		if raw == "" {
			writeJSON(w, 400, map[string]any{"error": "先粘贴节点或整段配置"})
			return
		}
		res := sub.Parse(raw)
		if res == nil || len(res.Nodes) == 0 {
			writeJSON(w, 400, map[string]any{"error": "没解析出节点，检查一下格式"})
			return
		}
		name := orDefaultStr(strings.TrimSpace(req.Name), "手动节点")
		have := map[string]bool{}
		for _, n := range s.Nodes {
			have[n.Tag] = true
		}
		added := 0
		for _, n := range res.Nodes {
			n.Source = name
			if have[n.Tag] {
				continue
			}
			have[n.Tag] = true
			s.Nodes = append(s.Nodes, n)
			added++
		}
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		resp := map[string]any{"ok": true, "added": added, "nodes": len(s.Nodes)}
		if err := sv.applyCore(); err != nil {
			resp["warn"] = "已保存，但立即生效失败：" + err.Error()
			resp["live"] = false
		} else {
			resp["live"] = true
		}
		writeJSON(w, 200, resp)

	case "reset_token":
		s.ResetSubToken()
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "token": s.SubToken, "path": s.SubPath()})

	default:
		writeJSON(w, 400, map[string]any{"error": "action 只支持 add / del / toggle / merge / reset_token"})
	}
}

// handleSubFeed 是对外订阅地址：不要求登录，靠 /sub/<token> 里的随机口令保护。
//   - 默认输出通用订阅（base64 分享链接列表），v2rayN / Shadowrocket 这类客户端直接吃；
//   - ?target=clash 输出精简 Clash 配置（proxies + proxy-groups），给 Clash/mihomo 客户端或 proxy-provider 用；
//   - ?target=links 输出明文链接，方便人肉看。
func (sv *Server) handleSubFeed(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	token := strings.Trim(strings.TrimPrefix(r.URL.Path, "/sub/"), "/")
	var share *store.SubShare
	if token == "" || s.SubToken == "" || token != s.SubToken {
		share = s.ShareByToken(token)
		if share == nil {
			http.NotFound(w, r)
			return
		}
		// 分享地址只放出被选中的那几条订阅的节点
		cp := *s
		cp.Nodes = shareNodes(s, share)
		s = &cp
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Profile-Update-Interval", "24")
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("target"))) {
	case "clash", "mihomo", "yaml":
		b, _, err := core.RenderClashProvider(s)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
		w.Header().Set("Content-Disposition", `inline; filename="opensingbox.yaml"`)
		_, _ = w.Write(b)
	case "links":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, strings.Join(sub.Export(s.Nodes), "\n"))
	default:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, sub.ExportText(s.Nodes))
	}
}

func orDefaultStr(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// nodeUsable 判断节点在当前内核下能不能用：naive 类要看内核自身有没有这个能力，
// mihomo 要 1.19.36+，sing-box 要有 cronet 库。
func nodeUsable(kind string, n store.Node) bool {
	if !n.NeedsMihomo() {
		return true
	}
	if kind == store.CoreMihomo {
		return core.MihomoNaiveSupported()
	}
	return core.NaiveSupported()
}

func (sv *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	kind := store.NormalizeCore(s.Core)
	lat := store.LoadLatency()
	pool := map[string]bool{}
	for _, t := range balancePool(s) {
		pool[t] = true
	}
	list := make([]map[string]any, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		l := lat[n.Tag]
		item := map[string]any{
			"tag": n.Tag, "type": n.Type, "server": n.Server, "source": n.Source,
			"selected": n.Tag == s.Selected,
			"usable":   nodeUsable(kind, n),
			"tcp":      l.TCP, "real": l.Real, "lat_at": l.At, "lat_err": l.Err,
			"pool": pool[n.Tag],
		}
		if n.NeedsMihomo() {
			item["requires"] = "naive"
		}
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i]["tag"].(string) < list[j]["tag"].(string)
	})
	writeJSON(w, 200, map[string]any{
		"nodes": list, "selected": s.Selected, "count": len(list), "core": kind,
		"balance_pool": len(pool),
		"groups":       groupRouteJSON(s, kind),
	})
}

func (sv *Server) handleSelect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Tag string `json:"tag"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	// 先从磁盘重读一遍：CLI（比如 opensingbox core use mihomo）可能刚改过设置，
	// 用内存里的旧副本保存会把那次改动悄悄覆盖掉。
	_ = sv.reload()
	s := sv.settings()
	if req.Tag == "" {
		writeJSON(w, 400, map[string]any{"error": "缺少节点名"})
		return
	}
	kind := store.NormalizeCore(s.Core)
	switch req.Tag {
	case store.SelectedAuto, store.SelectedBalance:
		// 策略组切换：auto = 自动优选，balance = 负载均衡。
		// sing-box 没有 load-balance 出站，balance 在它那边等价于 auto。
		if req.Tag == store.SelectedBalance && kind != store.CoreMihomo {
			s.Selected = store.SelectedBalance
			if err := s.Save(); err != nil {
				writeJSON(w, 500, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"ok": true, "live": false, "warn": "已切到负载均衡；sing-box 没有 load-balance 出站，实际按自动优选走，要轮询请切 mihomo 内核"})
			return
		}
		live := clashPut("/proxies/proxy", map[string]any{"name": req.Tag}) == nil
		s.Selected = req.Tag
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		if !live {
			if err := sv.applyCore(); err != nil {
				writeJSON(w, 200, map[string]any{"ok": true, "live": false, "warn": "选择已保存，但立即生效失败：" + err.Error()})
				return
			}
		}
		writeJSON(w, 200, map[string]any{"ok": true, "live": live})
		return
	}
	// 先在运行中的内核里就地切换（不重启、不断连接），失败再落到配置文件
	live := clashPut("/proxies/proxy", map[string]any{"name": req.Tag}) == nil
	s.Selected = req.Tag
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if !live {
		if err := sv.applyCore(); err != nil {
			// 选择已经存下来了，只是没能立刻让内核生效（比如服务没装），提示用户即可
			writeJSON(w, 200, map[string]any{"ok": true, "live": false, "warn": "选择已保存，但立即生效失败：" + err.Error()})
			return
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "live": live})
}

// ---------- 配置 ----------

func (sv *Server) applyCore() error {
	s := sv.settings()
	if err := core.WriteConfig(s); err != nil {
		return fmt.Errorf("生成配置失败：%w", err)
	}
	if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
		return err
	}
	if err := svc.CoreRestart(); err != nil {
		return err
	}
	return nil
}

func (sv *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	path := core.ConfigPathFor(sv.settings())
	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(path)
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "还没有生成配置文件，先导入订阅或点一次重启内核"})
			return
		}
		if strings.HasSuffix(path, ".yaml") {
			w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
		} else {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
		_, _ = w.Write(b)
	case http.MethodPut, http.MethodPost:
		b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		ext := ".json"
		if strings.HasSuffix(path, ".yaml") {
			ext = ".yaml"
		}
		tmp := filepath.Join(store.DataDir(), "config.check"+ext)
		if err := os.WriteFile(tmp, b, 0o600); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		defer os.Remove(tmp)
		if err := core.Check(tmp); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		if err := svc.CoreRestart(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		methodNotAllowed(w)
	}
}

// ---------- 日志与内核控制 ----------

func (sv *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	lines := 200
	if v := r.URL.Query().Get("lines"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 2000 {
			lines = n
		}
	}
	b, err := os.ReadFile(store.CoreLogPath())
	if err != nil {
		writeJSON(w, 200, map[string]any{"log": ""})
		return
	}
	all := strings.Split(string(b), "\n")
	if len(all) > lines {
		all = all[len(all)-lines:]
	}
	writeJSON(w, 200, map[string]any{"log": strings.Join(all, "\n")})
}

func (sv *Server) handleCore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, "/api/core/")
	var err error
	switch action {
	case "start":
		if err = core.WriteConfig(sv.settings()); err == nil {
			err = svc.CoreStart()
		}
	case "stop":
		err = svc.CoreStop()
	case "restart":
		err = sv.applyCore()
	default:
		writeJSON(w, 404, map[string]any{"error": "未知操作"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	time.Sleep(500 * time.Millisecond)
	writeJSON(w, 200, map[string]any{"ok": true, "status": sv.status()})
}

func (sv *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	if !s.HasPassword() {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if c, err := r.Cookie(sessionCookie); err != nil || !s.ValidSession(c.Value) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, renderPage(adminPageV2, sv.panelName()))
}

// handleClassic 保留原来的单页面板，新面板哪里不顺手可以退回去用。
func (sv *Server) handleClassic(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	if !s.HasPassword() {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if c, err := r.Cookie(sessionCookie); err != nil || !s.ValidSession(c.Value) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, renderPage(adminPage, sv.panelName()))
}

// ---------- 根路径：静态前端 + Clash API 反代 ----------

func (sv *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	if !s.HasPassword() {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil || !s.ValidSession(c.Value) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	path := r.URL.Path
	if path == "/" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	// zashboard 前端挂在 /ui/，静态资源按前缀剥离后取。
	if path == "/ui" {
		http.Redirect(w, r, "/ui/", http.StatusMovedPermanently)
		return
	}
	if strings.HasPrefix(path, "/ui/") {
		sv.serveStatic(w, r, strings.TrimPrefix(path, "/ui"))
		return
	}
	// Clash API 同源反代，zashboard 直接用当前域名访问
	for _, p := range clashPaths {
		if path == p || strings.HasPrefix(path, p+"/") {
			sv.proxyClash(w, r)
			return
		}
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (sv *Server) proxyClash(w http.ResponseWriter, r *http.Request) {
	target, _ := url.Parse("http://" + core.ClashAPI)
	rp := httputil.NewSingleHostReverseProxy(target)
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		writeJSON(w, 502, map[string]any{"error": "内核没有在运行（Clash API 不可达）"})
	}
	rp.ServeHTTP(w, r)
}

func (sv *Server) serveStatic(w http.ResponseWriter, r *http.Request, rel string) {
	root := store.WebDir()
	p := filepath.Clean("/" + rel)
	file := filepath.Join(root, p)
	if fi, err := os.Stat(file); err == nil && !fi.IsDir() {
		http.ServeFile(w, r, file)
		return
	}
	idx := filepath.Join(root, "index.html")
	if _, err := os.Stat(idx); err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, renderPage(noFrontendPage, sv.panelName()))
		return
	}
	http.ServeFile(w, r, idx)
}

// ---------- 工具 ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, 405, map[string]any{"error": "方法不支持"})
}

func clashPut(path string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPut, "http://"+core.ClashAPI+path, strings.NewReader(string(b)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return errors.New("clash api 返回 " + resp.Status)
	}
	return nil
}

// limitsEqual 用来判断限速配置是否真的变了（变了才重新下发 tc）。
func limitsEqual(a, b store.Limits) bool {
	if a.Device != b.Device || len(a.Rules) != len(b.Rules) {
		return false
	}
	for i := range a.Rules {
		if a.Rules[i] != b.Rules[i] {
			return false
		}
	}
	return true
}
