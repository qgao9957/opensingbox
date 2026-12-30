// Package core 负责把面板设置编译成 sing-box 配置并管理内核进程。
package core

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ClashAPI 是内核 Clash API 的监听地址（只监听回环，由面板反代给前端）。
const ClashAPI = "127.0.0.1:9090"

// RuleSet 是内置的分流规则集来源（sing-box 官方 rule-set 仓库）。
var RuleSet = struct {
	GeoSiteCN string
	GeoIPCN   string
}{
	GeoSiteCN: "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs",
	GeoIPCN:   "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs",
}

// Build 生成完整的 sing-box 配置。
// naive 节点只在当前 sing-box 真能跑时写进去（NaiveSupported）：官方 Linux 包缺 cronet 库，写进去是内核 FATAL 退出。
// naiveTLSSupported 是 sing-box 的 naive 出站唯一认的几个 tls 字段。
//
// 别的（alpn / utls / insecure / disable_sni / min_version / max_version / cipher_suites /
// curve_preferences / fragment / record_fragment / client_certificate / reality / kernel_tls）
// 一带上就是 FATAL，例如：
//
//	alpn is not supported on naive outbound
//	insecure is not supported on naive outbound
//	uTLS is not supported on naive outbound
//
// naive 协议本身固定走 HTTP/2 + 系统信任链，这些设置留着也没用。
var naiveTLSSupported = map[string]bool{
	"enabled":          true,
	"server_name":      true,
	"certificate":      true,
	"certificate_path": true,
	"ech":              true,
}

// stripNaiveUnsupportedTLS 把 naive 出站的 tls 收窄到 sing-box 认的字段。
// 订阅里带过来的（机场 JSON 常常塞 alpn + insecure + utls.fingerprint）和旧配置里
// 已经存下的都会在这里被剔掉；只改输出，不动 store 里的原始节点（面板照旧显示）。
func stripNaiveUnsupportedTLS(obj map[string]any) {
	if t, ok := obj["type"].(string); !ok || store.NormalizeNodeType(t) != store.NodeTypeNaive {
		return
	}
	tls, ok := obj["tls"].(map[string]any)
	if !ok || len(tls) == 0 {
		return
	}
	clean := make(map[string]any, len(tls))
	for k, v := range tls {
		if naiveTLSSupported[k] {
			clean[k] = v
		}
	}
	if len(clean) == len(tls) {
		return
	}
	if len(clean) == 0 {
		clean["enabled"] = true
	}
	obj["tls"] = clean
}

func Build(s *store.Settings) (map[string]any, error) {
	nodes := make([]any, 0, len(s.Nodes))
	nodeTags := make([]string, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		if n.Tag == "" || n.Outbound == nil || (n.NeedsMihomo() && !NaiveSupported()) {
			continue
		}
		obj := map[string]any{}
		for k, v := range n.Outbound {
			obj[k] = v
		}
		// 兜底：出站类型里的别名（http2 等）统一成内核认的 naive
		if t, ok := obj["type"].(string); ok {
			obj["type"] = store.NormalizeNodeType(t)
		}
		stripNaiveUnsupportedTLS(obj)
		obj["tag"] = n.Tag
		nodes = append(nodes, obj)
		nodeTags = append(nodeTags, n.Tag)
	}

	outbounds := make([]any, 0, len(nodes)+4)
	final := "direct"
	if len(nodeTags) > 0 {
		outbounds = append(outbounds, map[string]any{
			"type":      "selector",
			"tag":       "proxy",
			"outbounds": append([]string{"auto"}, nodeTags...),
			"default":   pickDefault(s.Selected, nodeTags),
		})
		outbounds = append(outbounds, map[string]any{
			"type":      "urltest",
			"tag":       "auto",
			"outbounds": nodeTags,
			"url":       "https://www.gstatic.com/generate_204",
			"interval":  "10m",
			"tolerance": 50,
		})
		outbounds = append(outbounds, nodes...)
		final = "proxy"
	}
	outbounds = append(outbounds,
		map[string]any{"type": "direct", "tag": "direct"},
		map[string]any{"type": "block", "tag": "block"},
	)

	// 代理模式：直接决定路由的落点与是否启用国内直连规则
	mode := store.NormalizeMode(s.Mode)
	routeFinal := final
	if mode == store.ModeDirect {
		routeFinal = "direct"
	}

	tunAddress := s.TUN.Address
	if tunAddress == "" {
		tunAddress = "172.19.0.1/30"
	}
	stack := s.TUN.Stack
	if stack == "" {
		stack = "gvisor"
	}
	mtu := s.TUN.MTU
	if mtu <= 0 {
		mtu = 9000
	}

	dnsDirect := s.DNS.Direct
	if dnsDirect == "" {
		dnsDirect = "223.5.5.5"
	}
	dnsProxy := s.DNS.Proxy
	if dnsProxy == "" {
		dnsProxy = "https://1.1.1.1/dns-query"
	}

	lists := s.Lists.Clean()

	dnsRules := make([]any, 0, 4)
	// 名单里的域名先用对应 DNS 解析，别让 fake-ip/国内 DNS 把判断带偏；
	// 强制直连域名排在 geosite-cn 之前，保证它的解析也走直连 DNS。
	if len(lists.DirectDomains) > 0 {
		dnsRules = append(dnsRules, map[string]any{"domain_suffix": lists.DirectDomains, "server": "dns-direct"})
	}
	if len(lists.ProxyDomains) > 0 {
		dnsRules = append(dnsRules, map[string]any{"domain_suffix": lists.ProxyDomains, "server": "dns-proxy"})
	}
	if mode == store.ModeRule {
		dnsRules = append(dnsRules, map[string]any{"rule_set": []string{"geosite-cn"}, "server": "dns-direct"})
	}
	// 局域网名字和反向解析交给直连 DNS，不要送去代理 DNS
	dnsRules = append(dnsRules, map[string]any{
		"domain_suffix": []string{".lan", ".local", ".home.arpa", ".arpa", ".internal"},
		"server":        "dns-direct",
	})
	dnsFinal := "dns-proxy"
	if mode == store.ModeDirect {
		dnsFinal = "dns-direct"
	}

	routeRules := []any{
		map[string]any{"action": "sniff"},
		map[string]any{"protocol": "dns", "action": "hijack-dns"},
	}
	// 名单优先于模式默认：直连模式不代理，名单也就不必再生效。
	if mode != store.ModeDirect && !lists.Empty() {
		// final 已经按「过滤后还剩几个可用节点」算过，没节点时是 direct。
		forceProxy := final
		// 进程最精确，排在最前面：某个程序强制直连，就别被域名名单抢走。
		if r := procRule(lists.DirectProcs, "direct"); r != nil {
			routeRules = append(routeRules, r)
		}
		if r := procRule(lists.ProxyProcs, forceProxy); r != nil {
			routeRules = append(routeRules, r)
		}
		if len(lists.DirectDomains) > 0 {
			routeRules = append(routeRules, map[string]any{"domain_suffix": lists.DirectDomains, "outbound": "direct"})
		}
		if len(lists.ProxyDomains) > 0 {
			routeRules = append(routeRules, map[string]any{"domain_suffix": lists.ProxyDomains, "outbound": forceProxy})
		}
		if len(lists.DirectCIDRs) > 0 {
			routeRules = append(routeRules, map[string]any{"ip_cidr": lists.DirectCIDRs, "outbound": "direct"})
		}
		if len(lists.ProxyCIDRs) > 0 {
			routeRules = append(routeRules, map[string]any{"ip_cidr": lists.ProxyCIDRs, "outbound": forceProxy})
		}
	}
	routeRules = append(routeRules, map[string]any{"ip_is_private": true, "outbound": "direct"})
	if mode == store.ModeRule {
		// 先按类别识别分流：YouTube / Telegram / Netflix … 明确走代理组，
		// 免得被后面的 geosite-cn / geoip-cn 误判成直连（Telegram 的 IP 段尤其容易）。
		if final != "direct" {
			for _, g := range TrafficGroups {
				// 每类可以单独指定出口（面板「分流策略」里改），没指定就跟随当前策略
				out := GroupOutbound(s.GroupRoutes, g.Name, final, nodeTags, false)
				if out == "direct" {
					continue
				}
				if len(g.Domains) > 0 {
					routeRules = append(routeRules, map[string]any{"domain_suffix": g.Domains, "outbound": out})
				}
				if len(g.CIDRs) > 0 {
					routeRules = append(routeRules, map[string]any{"ip_cidr": g.CIDRs, "outbound": out})
				}
			}
		}
		routeRules = append(routeRules,
			map[string]any{"rule_set": []string{"geosite-cn"}, "outbound": "direct"},
			map[string]any{"rule_set": []string{"geoip-cn"}, "outbound": "direct"},
		)
	}

	cfg := map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
			"output":    store.CoreLogPath(),
		},
		"dns": map[string]any{
			"servers": []any{
				dnsServer("dns-direct", dnsDirect, "direct"),
				dnsServer("dns-proxy", dnsProxy, proxyDetour(final)),
			},
			"rules":    dnsRules,
			"final":    dnsFinal,
			"strategy": "prefer_ipv4",
		},
		"inbounds": []any{
			map[string]any{
				"type":           "tun",
				"tag":            "tun-in",
				"interface_name": "opensingbox0",
				"address":        []string{tunAddress},
				"mtu":            mtu,
				"auto_route":     true,
				"strict_route":   false,
				"stack":          stack,
			},
			map[string]any{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": 7890,
			},
		},
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":                   routeRules,
			"rule_set":                routeRuleSets(mode),
			"final":                   routeFinal,
			"auto_detect_interface":   true,
			"default_domain_resolver": "dns-direct",
		},
		"experimental": map[string]any{
			"clash_api": map[string]any{
				"external_controller": ClashAPI,
				// 恒为 rule：三种代理模式都用规则表达，避免 clash 的 global 模式绕开 proxy 组
				"default_mode": "rule",
			},
			"cache_file": map[string]any{
				"enabled": true,
				"path":    filepath.Join(store.DataDir(), "cache.db"),
			},
		},
	}
	return cfg, nil
}

// procRule 把进程表编成一条 sing-box 规则：含 / 的按完整路径匹配，其余按进程名匹配。
// 进程匹配需要内核有权限读 /proc（本项目以 root 运行），否则这条规则不会命中。
func procRule(procs []string, outbound string) map[string]any {
	if len(procs) == 0 {
		return nil
	}
	names := make([]string, 0, len(procs))
	paths := make([]string, 0, len(procs))
	for _, p := range procs {
		if store.IsPath(p) {
			paths = append(paths, p)
		} else {
			names = append(names, p)
		}
	}
	r := map[string]any{"outbound": outbound}
	if len(names) > 0 {
		r["process_name"] = names
	}
	if len(paths) > 0 {
		r["process_path"] = paths
	}
	return r
}

// routeRuleSets 只在规则模式下加载国内规则集，全局/直连模式不必白下载。
// RouteFollow 表示「这类流量跟随当前代理策略」（等价于没单独指定）。
const RouteFollow = "follow"

// GroupOutbound 决定某一类流量最终走哪个出口。
//
// 取值：follow（跟随当前策略）/ direct（直连）/ auto（自动优选）/ balance（负载均衡）/
// 某个节点 tag。单条规则直接指向节点 tag 在两个内核里都合法（节点本身就是出站），
// 所以「Netflix 固定走某个节点」不需要额外造一个策略组。
// 指定的节点被跳过（比如 sing-box 跑不了 naive）时退回跟随当前策略，避免配置校验不过。
func GroupOutbound(routes map[string]string, group, fallback string, names []string, withBalance bool) string {
	r := strings.TrimSpace(routes[group])
	switch r {
	case "", RouteFollow:
		return fallback
	case "direct":
		return "direct"
	case "auto":
		return "auto"
	case "balance":
		if withBalance {
			return "balance"
		}
		// sing-box 没有 load-balance 出站，退成自动优选
		return "auto"
	}
	for _, n := range names {
		if n == r {
			return r
		}
	}
	return fallback
}

// TrafficGroup 是一类需要单独识别分流的流量（机场套餐里最常被问的几类）。
type TrafficGroup struct {
	Name    string   // 面板里显示的名字
	Domains []string // 命中的域名后缀
	CIDRs   []string // 少数只有 IP 段的（如 Telegram）
}

// TrafficGroups 是内置的分流识别表：面板上会把这几类流量各自走哪个出口显示出来。
// 只用域名/IP 后缀，不依赖在线规则集，断网/机场被墙也能正常启动。
var TrafficGroups = []TrafficGroup{
	{Name: "YouTube", Domains: []string{"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "youtube-nocookie.com"}},
	{Name: "Telegram", Domains: []string{"telegram.org", "telegram.me", "t.me", "tdesktop.com", "telesco.pe"}, CIDRs: []string{"91.108.4.0/22", "91.108.8.0/22", "91.108.12.0/22", "91.108.16.0/22", "91.108.20.0/22", "91.108.56.0/22", "149.154.160.0/20", "95.161.64.0/20"}},
	{Name: "Netflix", Domains: []string{"netflix.com", "netflix.net", "nflxext.com", "nflximg.com", "nflximg.net", "nflxso.net", "nflxvideo.net"}},
	{Name: "Disney+", Domains: []string{"disneyplus.com", "disney-plus.net", "dssott.com", "bamgrid.com"}},
	{Name: "OpenAI / ChatGPT", Domains: []string{"openai.com", "chatgpt.com", "oaistatic.com", "oaiusercontent.com", "sora.com"}},
	{Name: "Google", Domains: []string{"google.com", "googleapis.com", "gstatic.com", "googleusercontent.com", "ggpht.com", "gmail.com"}},
	{Name: "GitHub", Domains: []string{"github.com", "githubusercontent.com", "githubassets.com", "ghcr.io"}},
}

func routeRuleSets(mode string) []any {
	if store.NormalizeMode(mode) != store.ModeRule {
		return []any{}
	}
	return ruleSets()
}

func proxyDetour(final string) string {
	if final == "proxy" {
		return "proxy"
	}
	return ""
}

func pickDefault(selected string, tags []string) string {
	// sing-box 没有 load-balance 出站，负载均衡策略落到「自动优选」；
	// 要真正轮询请切 mihomo（那边有 type: load-balance）。
	if selected == "" || selected == store.SelectedAuto || selected == store.SelectedBalance {
		return store.SelectedAuto
	}
	for _, t := range tags {
		if t == selected {
			return selected
		}
	}
	return "auto"
}

// dnsServer 生成 sing-box 1.12+ 的新式 DNS 服务器对象。
// 地址形如 223.5.5.5、https://1.1.1.1/dns-query、tls://8.8.8.8、quic://1.1.1.1。
func dnsServer(tag, addr, detour string) map[string]any {
	scheme := ""
	rest := addr
	if i := strings.Index(addr, "://"); i > 0 {
		scheme = strings.ToLower(addr[:i])
		rest = addr[i+3:]
	}
	host, path := rest, ""
	if i := strings.Index(rest, "/"); i >= 0 {
		host, path = rest[:i], rest[i:]
	}
	obj := map[string]any{"tag": tag}
	// detour 留空表示走默认出口；指向内置 direct 出站会被内核拒绝。
	if detour != "" && detour != "direct" {
		obj["detour"] = detour
	}
	switch scheme {
	case "https":
		obj["type"] = "https"
		obj["server"] = host
		if path != "" {
			obj["path"] = path
		}
	case "tls":
		obj["type"] = "tls"
		obj["server"] = host
	case "tcp":
		obj["type"] = "tcp"
		obj["server"] = host
	case "quic":
		obj["type"] = "quic"
		obj["server"] = host
	case "h3":
		obj["type"] = "h3"
		obj["server"] = host
		if path != "" {
			obj["path"] = path
		}
	default:
		obj["type"] = "udp"
		obj["server"] = host
	}
	return obj
}

func remoteRuleSet(tag, url string) map[string]any {
	return map[string]any{
		"tag":             tag,
		"type":            "remote",
		"format":          "binary",
		"url":             url,
		"update_interval": "1d",
		// 显式给一个 http_client，避免内核启动时依赖"默认出站"下载规则集
		"http_client": map[string]any{},
	}
}

// RuleSetDir 是安装脚本下载规则集的落盘目录。
func RuleSetDir() string { return filepath.Join(store.DataDir(), "ruleset") }

// ruleSets 优先用安装时下载到本地的规则集：启动更快，也不依赖任何出站能连通。
// 本地文件缺失时退回远程地址，保证面板改配置后仍能起来。
func ruleSets() []any {
	items := []struct {
		tag  string
		url  string
		file string
	}{
		{"geosite-cn", RuleSet.GeoSiteCN, "geosite-cn.srs"},
		{"geoip-cn", RuleSet.GeoIPCN, "geoip-cn.srs"},
	}
	out := make([]any, 0, len(items))
	for _, it := range items {
		p := filepath.Join(RuleSetDir(), it.file)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 0 {
			out = append(out, map[string]any{
				"tag":    it.tag,
				"type":   "local",
				"format": "binary",
				"path":   p,
			})
			continue
		}
		out = append(out, remoteRuleSet(it.tag, it.url))
	}
	return out
}

// Render 把 sing-box 配置序列化成带缩进的 JSON。
func Render(s *store.Settings) ([]byte, error) {
	cfg, err := Build(s)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(cfg, "", "  ")
}

// WriteConfig 按设置里选的内核生成并原子写入对应配置文件，
// 另一个内核的旧配置保留着，切回去不用重新生成。
func WriteConfig(s *store.Settings) error {
	kind := store.NormalizeCore(s.Core)
	if kind == store.CoreMihomo {
		b, _, err := RenderMihomo(s)
		if err != nil {
			return err
		}
		return writeFileAtomic(store.MihomoConfigPath(), b)
	}
	b, err := Render(s)
	if err != nil {
		return err
	}
	return writeFileAtomic(store.ConfigPath(), b)
}

func writeFileAtomic(path string, b []byte) error {
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Check 用内核自带的校验子命令检查配置文件；按扩展名判断文件属于哪个内核。
func Check(path string) error {
	if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		return CheckMihomo(path)
	}
	bin := store.CorePath()
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("找不到内核 %s，请先运行安装脚本", bin)
	}
	out, err := exec.Command(bin, "check", "-c", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("配置校验失败：%s", strings.TrimSpace(string(out)))
	}
	return nil
}

// ConfigPathFor 返回当前选中内核的配置文件路径。
func ConfigPathFor(s *store.Settings) string {
	return store.ConfigPathFor(s.Core)
}

// RenderFor 生成当前选中内核的配置文本（sing-box 是 JSON，mihomo 是 YAML）。
func RenderFor(s *store.Settings) ([]byte, error) {
	if store.NormalizeCore(s.Core) == store.CoreMihomo {
		b, _, err := RenderMihomo(s)
		return b, err
	}
	return Render(s)
}
