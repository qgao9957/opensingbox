// Package panel 提供 opensingbox 的 Web 面板：鉴权、状态、订阅导入、配置管理、
// 内核控制，并把内核的 Clash API 同源反代给 zashboard 前端。
package panel

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	return &Server{s: s}, nil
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
	mux.HandleFunc("/api/nodes", sv.auth(sv.handleNodes))
	mux.HandleFunc("/api/nodes/select", sv.auth(sv.handleSelect))
	mux.HandleFunc("/api/config", sv.auth(sv.handleConfig))
	mux.HandleFunc("/api/logs", sv.auth(sv.handleLogs))
	mux.HandleFunc("/api/core/", sv.auth(sv.handleCore))
	mux.HandleFunc("/", sv.handleRoot)
	return mux
}

// ---------- 鉴权 ----------

func (sv *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		next(w, r)
	}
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
		time.Sleep(400 * time.Millisecond)
		writeJSON(w, 401, map[string]any{"error": "密码不正确"})
		return
	}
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
	if !s.HasPassword() {
		_, _ = io.WriteString(w, setupPage)
		return
	}
	_, _ = io.WriteString(w, loginPage)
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
		"panel_port":   s.PanelPort,
		"nodes":        len(s.Nodes),
		"nodes_mihomo": mihomoOnly,
		"sub_url":      s.SubURL,
		"sub_updated":  s.SubUpdated,
		"selected":     s.Selected,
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
			"panel_port": s.PanelPort,
			"sub_url":    s.SubURL,
			"dns":        s.DNS,
			"tun":        s.TUN,
			"core":       store.NormalizeCore(s.Core),
		})
		return
	}
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		PanelPort *int       `json:"panel_port"`
		SubURL    *string    `json:"sub_url"`
		DNS       *store.DNS `json:"dns"`
		TUN       *store.TUN `json:"tun"`
		Core      *string    `json:"core"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	portChanged := false
	coreChanged := false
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
	if req.PanelPort != nil && *req.PanelPort != s.PanelPort {
		if *req.PanelPort < 1 || *req.PanelPort > 65535 {
			writeJSON(w, 400, map[string]any{"error": "端口必须在 1-65535 之间"})
			return
		}
		s.PanelPort = *req.PanelPort
		portChanged = true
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
	resp := map[string]any{"ok": true, "panel_restart": portChanged, "core": store.NormalizeCore(s.Core), "core_changed": coreChanged}
	if !portChanged {
		if err := sv.applyCore(); err != nil {
			resp["warn"] = err.Error()
		}
	}
	writeJSON(w, 200, resp)
	if portChanged {
		go func() {
			time.Sleep(600 * time.Millisecond)
			_ = svc.PanelRestart()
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
	s.Nodes = res.Nodes
	if target != "" {
		s.SubURL = target
		s.SubUpdated = time.Now().Format("2006-01-02 15:04:05")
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

func (sv *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	kind := store.NormalizeCore(s.Core)
	list := make([]map[string]any, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		item := map[string]any{
			"tag": n.Tag, "type": n.Type, "server": n.Server,
			"selected": n.Tag == s.Selected,
			"usable":   !(n.NeedsMihomo() && kind != store.CoreMihomo),
		}
		if n.NeedsMihomo() {
			item["requires"] = store.CoreMihomo
		}
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i]["tag"].(string) < list[j]["tag"].(string)
	})
	writeJSON(w, 200, map[string]any{"nodes": list, "selected": s.Selected, "count": len(list), "core": kind})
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
	s := sv.settings()
	if req.Tag == "" {
		writeJSON(w, 400, map[string]any{"error": "缺少节点名"})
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
	_, _ = io.WriteString(w, adminPage)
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
		_, _ = io.WriteString(w, noFrontendPage)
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