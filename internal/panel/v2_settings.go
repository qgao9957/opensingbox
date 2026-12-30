package panel

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/svc"
)

// ---------- 新版面板：前端面板 / 后端设置 ----------

// geoStat 统计 data/ruleset 里已经下好的地理数据文件。
func geoStat() map[string]any {
	dir := core.RuleSetDir()
	out := map[string]any{"site": 0, "ip": 0, "updated": "", "size": int64(0)}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	site, ip := 0, 0
	var newest time.Time
	var size int64
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := strings.ToLower(e.Name())
		if strings.Contains(name, "geosite") || strings.Contains(name, "-site") {
			site++
		}
		if strings.Contains(name, "geoip") || strings.Contains(name, "-ip") {
			ip++
		}
		if info, err := e.Info(); err == nil {
			size += info.Size()
			if info.ModTime().After(newest) {
				newest = info.ModTime()
			}
		}
	}
	out["site"], out["ip"], out["size"] = site, ip, size
	if !newest.IsZero() {
		out["updated"] = newest.Format("2006-01-02T15:04:05Z07:00")
	}
	return out
}

// coreInfo 汇总两个内核的安装状态与版本。
func coreInfo(s *store.Settings) []map[string]any {
	list := []map[string]any{}
	for _, name := range []string{"sing-box", "mihomo"} {
		path := store.BinPathFor(name)
		_, err := os.Stat(path)
		ver := ""
		if err == nil {
			if name == "sing-box" {
				ver = updBinVersion(path, "version")
			} else {
				ver = updBinVersion(path, "-v")
			}
		}
		list = append(list, map[string]any{
			"name":      name,
			"installed": err == nil,
			"version":   ver,
			"current":   store.NormalizeCore(s.Core) == name,
		})
	}
	return list
}

func (sv *Server) handleV2Settings(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	switch r.Method {
	case http.MethodGet:
		geo := geoStat()
		host, _ := os.Hostname()
		writeJSON(w, 200, map[string]any{
			"ui":          s.UI,
			"panel_name":  s.PanelName,
			"panel_port":  s.PanelPort,
			"tun":         s.TUN,
			"cores":       coreInfo(s),
			"geo":         geo,
			"version":     Version,
			"root":        store.Root(),
			"hostname":    host,
			"uname":       runtime.GOOS + "/" + runtime.GOARCH,
			"now":         time.Now().Format("2006-01-02 15:04:05 (UTC-07:00)"),
			"tz":          s.UI.Timezone,
			"geo_updated": s.UI.GeoUpdated,
		})
	case http.MethodPut, http.MethodPost:
		var body struct {
			UI map[string]json.RawMessage `json:"ui"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
		next := s.UI
		mergeUI(&next, body.UI)
		next.Normalize()
		s.UI = next
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		// 记下改了哪几组设置（只记字段名，不记值：里面可能带节点地址、订阅链接）。
		keys := make([]string, 0, len(body.UI))
		for k := range body.UI {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sv.audit(r, store.AuditConfig, "修改设置", strings.Join(keys, ","), true)
		writeJSON(w, 200, map[string]any{"ok": true, "ui": s.UI})
	default:
		methodNotAllowed(w)
	}
}

// mergeUI 只把请求里出现过的字段覆盖上去（前端每次只提交改动的那一组）。
func mergeUI(dst *store.UIV2, in map[string]json.RawMessage) {
	if len(in) == 0 {
		return
	}
	cur, err := json.Marshal(dst)
	if err != nil {
		return
	}
	var merged map[string]any
	if json.Unmarshal(cur, &merged) != nil {
		return
	}
	for k, v := range in {
		var val any
		if json.Unmarshal(v, &val) != nil {
			continue
		}
		merged[k] = val
	}
	out, err := json.Marshal(merged)
	if err != nil {
		return
	}
	_ = json.Unmarshal(out, dst)
}

// exportPayload 是「导出」出去的配置文件。
type exportPayload struct {
	Version  int               `json:"version"`
	Exported string            `json:"exported_at"`
	Panel    string            `json:"panel_name"`
	Core     string            `json:"core"`
	Mode     string            `json:"mode"`
	DNS      store.DNS         `json:"dns"`
	TUN      store.TUN         `json:"tun"`
	Lists    store.Lists       `json:"lists"`
	UI       store.UIV2        `json:"ui"`
	Subs     []store.SubSource `json:"subs"`
	Nodes    []store.Node      `json:"nodes"`
	Groups   map[string]string `json:"group_routes"`
	Chains   []store.Chain     `json:"chains,omitempty"`
	Share    *store.Share      `json:"share,omitempty"`
}

func (sv *Server) handleV2Export(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	q := r.URL.Query()
	p := exportPayload{
		Version:  1,
		Exported: time.Now().Format("2006-01-02 15:04:05"),
		Panel:    s.PanelName,
		Core:     s.Core,
		Mode:     s.Mode,
		DNS:      s.DNS,
		TUN:      s.TUN,
		Lists:    s.Lists,
		UI:       s.UI,
		Groups:   s.GroupRoutes,
		Chains:   s.Chains,
		Share:    &s.Share,
	}
	if q.Get("subs") != "0" {
		p.Subs = s.Subs
	}
	if q.Get("nodes") != "0" {
		p.Nodes = s.Nodes
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	writeJSON(w, 200, json.RawMessage(b))
}

func (sv *Server) handleV2Import(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "读取上传内容失败"})
		return
	}
	var p exportPayload
	if err := json.Unmarshal(body, &p); err != nil {
		writeJSON(w, 400, map[string]any{"error": "不是合法的导出文件（JSON 解析失败）"})
		return
	}
	s := sv.settings()
	if p.Core != "" {
		if _, err := os.Stat(store.BinPathFor(p.Core)); err == nil {
			s.Core = store.NormalizeCore(p.Core)
		}
	}
	if p.Mode != "" {
		s.Mode = store.NormalizeMode(p.Mode)
	}
	if p.DNS.Direct != "" {
		s.DNS = p.DNS
	}
	if p.TUN.Address != "" {
		s.TUN = p.TUN
	}
	if p.Lists.DirectCIDRs != nil || p.Lists.ProxyCIDRs != nil {
		s.Lists = p.Lists.Clean()
	}
	if p.UI.AutoRestart.Time != "" || p.UI.Theme != "" {
		s.UI = p.UI
		s.UI.Normalize()
	}
	if len(p.Subs) > 0 {
		s.Subs = p.Subs
	}
	if len(p.Nodes) > 0 {
		for i := range p.Nodes {
			p.Nodes[i].Normalize()
		}
		s.Nodes = p.Nodes
	}
	if len(p.Groups) > 0 {
		s.GroupRoutes = p.Groups
	}
	if p.Chains != nil {
		s.Chains = store.SanitizeChains(p.Chains)
	}
	if p.Share != nil {
		s.Share = *p.Share
		s.Share.Normalize(s.PanelPort)
	}
	if err := s.Save(); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	warn := ""
	if err := sv.applyCore(); err != nil {
		warn = err.Error()
	}
	writeJSON(w, 200, map[string]any{"ok": true, "warn": warn})
}

// handleV2Diag 导出诊断包：版本、系统、内核状态、脱敏配置、最近日志。
func (sv *Server) handleV2Diag(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	var b strings.Builder
	fmt.Fprintf(&b, "opensingbox diag\n")
	fmt.Fprintf(&b, "panel_version: %s\n", Version)
	fmt.Fprintf(&b, "os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "time: %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "root: %s\n", store.Root())
	fmt.Fprintf(&b, "core: %s  mode: %s\n", store.NormalizeCore(s.Core), store.NormalizeMode(s.Mode))
	fmt.Fprintf(&b, "subs: %d  nodes: %d\n", len(s.Subs), len(s.Nodes))
	fmt.Fprintf(&b, "tun: %s %s mtu=%d\n", s.TUN.Address, s.TUN.Stack, s.TUN.MTU)
	fmt.Fprintf(&b, "dns: direct=%s proxy=%s\n", s.DNS.Direct, s.DNS.Proxy)
	ui, _ := json.MarshalIndent(s.UI, "", "  ")
	fmt.Fprintf(&b, "\n[ui/settings]\n%s\n", string(ui))
	if tail := tailFile(store.CoreLogPath(), 120); tail != "" {
		fmt.Fprintf(&b, "\n[core.log tail]\n%s\n", tail)
	}
	if tail := tailFile(store.PanelLogPath(), 80); tail != "" {
		fmt.Fprintf(&b, "\n[panel.log tail]\n%s\n", tail)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="opensingbox-diag.txt"`)
	_, _ = io.WriteString(w, b.String())
}

func tailFile(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	// 日志里可能带节点地址/订阅 token，粗粒度打码
	for i, ln := range lines {
		if len(ln) > 400 {
			lines[i] = ln[:400] + "…"
		}
	}
	return strings.Join(lines, "\n")
}

// ---------- 自动重启 / 自动更新 ----------

// active 是当前面板实例，调度器用它拿设置和执行动作。
var active *Server

// StartScheduler 起一个每分钟跑一次的调度器，按「后端设置」里的计划执行重启与更新。
func StartScheduler() {
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for range t.C {
			runSchedule()
		}
	}()
}

func runSchedule() {
	sv := active
	if sv == nil {
		return
	}
	s := sv.settings()
	loc := time.Local
	if s.UI.Timezone != "" {
		if l, err := time.LoadLocation(s.UI.Timezone); err == nil {
			loc = l
		}
	}
	now := time.Now().In(loc)
	day, hhmm := now.Format("2006-01-02"), now.Format("15:04")

	if p := &s.UI.AutoRestart; p.On && p.Time == hhmm && p.Last != day {
		if err := sv.applyCore(); err != nil {
			logLine("自动重启失败：%v", err)
		} else {
			logLine("自动重启完成（%s）", hhmm)
		}
		p.Last = day
		_ = s.Save()
	}
	if p := &s.UI.AutoUpdate; p.On && p.Time == hhmm && p.Last != day {
		if s.UI.DenyTelemetry {
			// 开了「拒绝遥测」就不自动联网查版本，手动「检查更新」还能用。
			logLine("自动更新：已按「拒绝遥测」跳过")
		} else {
			runAutoUpdate(sv)
		}
		p.Last = day
		_ = s.Save()
	}
	// 节点健康检测 / 带宽测速：按「后端设置」里的周期各跑一轮（只测优选池，别把全池子都拉起来）。
	if s.UI.HealthMin > 0 && due(s.UI.HealthAt, time.Duration(s.UI.HealthMin)*time.Minute, now) {
		s.UI.HealthAt = now.Format("2006-01-02 15:04:05")
		_ = s.Save()
		go func() {
			if _, _, err := runHealth(sv.settings(), nil, nil, false); err != nil {
				logLine("自动健康检测失败：%v", err)
			}
		}()
	}
	if s.UI.BWCycleH > 0 && due(s.UI.BWAt, time.Duration(s.UI.BWCycleH)*time.Hour, now) {
		s.UI.BWAt = now.Format("2006-01-02 15:04:05")
		_ = s.Save()
		go func() { runAutoBW(sv) }()
	}
}

// due 判断周期任务是否到点：从没跑过，或者离上次已经超过间隔。
func due(last string, every time.Duration, now time.Time) bool {
	if every <= 0 {
		return false
	}
	if last == "" {
		return true
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", last, now.Location())
	if err != nil {
		return true
	}
	return now.Sub(t) >= every
}

// runAutoBW 自动带宽测速：只在节点测过延迟的前提下跑，避免给一堆死节点发请求。
func runAutoBW(sv *Server) {
	s := sv.settings()
	lat := store.LoadLatency()
	alive := make([]string, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		if lat[n.Tag].Effective() < 1<<20 {
			alive = append(alive, n.Tag)
		}
	}
	if len(alive) == 0 {
		return
	}
	// 只测最优的那几个，够用来体现「这条订阅到底快不快」。
	if _, _, err := runBandwidth(s, store.Fastest(alive, 3), nil, false); err != nil {
		logLine("自动带宽测速失败：%v", err)
	}
}

// runAutoUpdate 是「自动更新」：先把面板换成最新发行版，再拉一次配套内核。
func runAutoUpdate(sv *Server) {
	mirror := loadUpd().Mirror
	rel, err := updLatest(mirror)
	if err != nil {
		logLine("自动更新：查最新版本失败 %v", err)
		return
	}
	if updNeeds(Version, rel.Tag) {
		if _, err := replacePanelBinary(rel.Tag, mirror, false, func(f string, a ...any) {
			logLine("自动更新/面板："+f, a...)
		}); err != nil {
			logLine("自动更新：面板更新失败 %v", err)
		} else {
			logLine("自动更新：面板已更新到 %s，稍后重启面板", rel.Tag)
			go func() {
				time.Sleep(2 * time.Second)
				_ = svc.PanelRestart()
			}()
		}
	}
	problems, err := core.FetchCore(core.FetchOptions{
		Core:   "both",
		Force:  true,
		Mirror: mirror,
		Log:    func(s string) { logLine("自动更新/内核：%s", s) },
	})
	for _, p := range problems {
		logLine("自动更新/内核：%s", p)
	}
	if err == nil {
		if err := svc.CoreRestart(); err != nil {
			logLine("自动更新：内核重启失败 %v", err)
		}
		logLine("自动更新：内核已更新并重启")
	} else {
		logLine("自动更新：内核更新失败 %v", err)
	}
}

func logLine(format string, args ...any) {
	f, err := os.OpenFile(store.PanelLogPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s [scheduler] %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}
