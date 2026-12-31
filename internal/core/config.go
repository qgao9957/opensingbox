// Package core 负责把面板设置编译成 sing-box 配置并管理内核进程。
package core

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ClashAPI 是内核 Clash API 的监听地址（只监听回环，由面板反代给前端）。
const ClashAPI = "127.0.0.1:9090"

// RuleSet 是内置的分流规则集来源（sing-box 官方 rule-set 仓库）。
var RuleSet = struct {
	GeoSiteCN     string
	GeoIPCN       string
	GeoSiteGlobal string
}{
	GeoSiteCN:     "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs",
	GeoIPCN:       "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs",
	GeoSiteGlobal: "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-geolocation-!cn.srs",
}

// globalRuleSetFile 是「国外」那一类用的境外规则集文件名（放在 RuleSetDir 下）。
const globalRuleSetFile = "geosite-global.srs"

// hasLocalRuleSet 判断规则集是否已经下载到本地。
// 「国外」这条规则只在本地有文件时才挂上，避免内核启动时去远端拉、拉不到就起不来。
func hasLocalRuleSet(name string) bool {
	fi, err := os.Stat(filepath.Join(RuleSetDir(), name))
	return err == nil && fi.Size() > 0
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

	// 链式代理：落地节点复制一份、挂上前置，选出口时可以像普通节点一样直接选中
	chainPlans := planChains(s, singBoxUsable)
	chainOutbounds := singBoxChains(s)
	chainTags := chainNames(chainPlans)
	// allTags 是「可以当出口用」的全部 tag：节点 + 链
	allTags := make([]string, 0, len(nodeTags)+len(chainTags))
	allTags = append(allTags, nodeTags...)
	allTags = append(allTags, chainTags...)

	outbounds := make([]any, 0, len(nodes)+len(chainOutbounds)+4)
	final := "direct"
	if len(nodeTags) > 0 {
		outbounds = append(outbounds, map[string]any{
			"type":      "selector",
			"tag":       "proxy",
			"outbounds": append([]string{"auto"}, allTags...),
			"default":   pickDefault(s.Selected, allTags),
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
		outbounds = append(outbounds, chainOutbounds...)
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

	lists := s.Lists.Clean()

	// DNS 上游 / 指定域名规则 / 过滤名单都交给 dnsconf.go 统一生成
	dnsObj := singboxDNS(s, lists, proxyDetour(final))
	dnsObj["strategy"] = "prefer_ipv4"
	dnsRules, _ := dnsObj["rules"].([]any)
	// 直连模式的兜底 DNS 跟着模式走（singboxDNS 已经处理，这里只保证 geosite 规则位置）
	if mode != store.ModeRule {
		kept := make([]any, 0, len(dnsRules))
		for _, r := range dnsRules {
			if m, ok := r.(map[string]any); ok {
				if rs, has := m["rule_set"]; has {
					if arr, ok2 := rs.([]string); ok2 && len(arr) == 1 && arr[0] == "geosite-cn" {
						continue
					}
				}
			}
			kept = append(kept, r)
		}
		dnsRules = kept
		dnsObj["rules"] = kept
	}

	routeRules := []any{
		map[string]any{"action": "sniff"},
		map[string]any{"protocol": "dns", "action": "hijack-dns"},
	}
	// 广告 / 追踪名单直接拒绝，判断顺序排在所有分流之前
	for _, tag := range filterTags(s) {
		routeRules = append(routeRules, map[string]any{"rule_set": []string{tag}, "action": "reject"})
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
	needGlobal := false
	if mode == store.ModeRule {
		// 按类别识别分流：Speed / AI / YouTube / TikTok … 明确走各自的出口，
		// 免得被后面的 geosite-cn / geoip-cn 误判成直连（Telegram 的 IP 段尤其容易）。
		// 顺序来自「策略设置」里的命中顺序；「国内」的规则集规则也按它在列表里的位置插入，
		// 「其他」是兜底，永远放在最后。
		cnOut := "direct"
		if final != "direct" {
			if g, ok := FindGroup("国内"); ok {
				cnOut = GroupOutbound(s.GroupRoutes, g, final, allTags, false)
			}
		}
		cnRules := func() []any {
			return []any{
				map[string]any{"rule_set": []string{"geosite-cn"}, "outbound": cnOut},
				map[string]any{"rule_set": []string{"geoip-cn"}, "outbound": cnOut},
			}
		}
		cnDone := false
		for _, g := range OrderedGroups(s.UI.Strategy.RuleOrder) {
			if g.Kind == GroupFinal {
				continue
			}
			if g.Kind == GroupCN {
				if !cnDone {
					routeRules = append(routeRules, cnRules()...)
					cnDone = true
				}
				continue
			}
			out := GroupOutbound(s.GroupRoutes, g, final, allTags, false)
			if out == "direct" {
				continue
			}
			if len(g.Domains) > 0 {
				routeRules = append(routeRules, map[string]any{"domain_suffix": g.Domains, "outbound": out})
			}
			if len(g.CIDRs) > 0 {
				routeRules = append(routeRules, map[string]any{"ip_cidr": g.CIDRs, "outbound": out})
			}
			// 境外兜底规则集只在本地有文件时才挂上：远端规则集拉不到会让内核起不来
			if g.Kind == GroupGlobal && hasLocalRuleSet(globalRuleSetFile) {
				needGlobal = true
				routeRules = append(routeRules, map[string]any{"rule_set": []string{"geosite-global"}, "outbound": out})
			}
		}
		if !cnDone {
			routeRules = append(routeRules, cnRules()...)
		}
		// 其他 = 兜底：没被上面任何一类命中的流量
		if final != "direct" {
			if g, ok := FindGroup("其他"); ok {
				routeFinal = GroupOutbound(s.GroupRoutes, g, final, allTags, false)
			}
		}
	}

	// 共享网络：局域网其它设备直接连这个 mixed 入口（可选账号密码）
	inbounds := []any{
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
	}
	if in := shareInbound(s); in != nil {
		inbounds = append(inbounds, in)
	}

	cfg := map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
			"output":    store.CoreLogPath(),
		},
		"dns":       dnsObj,
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":                   routeRules,
			"rule_set":                routeRuleSets(s, mode, needGlobal),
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

// GroupRoute 返回某一类流量在面板上该显示的取值（没设置时用类别的默认值）。
func GroupRoute(routes map[string]string, g TrafficGroup) string {
	if r := strings.TrimSpace(routes[g.Name]); r != "" {
		return r
	}
	if g.Default == "direct" {
		return "direct"
	}
	return RouteFollow
}

// GroupOutbound 决定某一类流量最终走哪个出口。
//
// 取值：follow（跟随当前策略）/ direct（直连）/ auto（自动优选）/ balance（负载均衡）/
// 某个节点 tag。单条规则直接指向节点 tag 在两个内核里都合法（节点本身就是出站），
// 所以「Netflix 固定走某个节点」不需要额外造一个策略组。
// 指定的节点被跳过（比如 sing-box 跑不了 naive）时退回跟随当前策略，避免配置校验不过。
func GroupOutbound(routes map[string]string, g TrafficGroup, fallback string, names []string, withBalance bool) string {
	r := strings.TrimSpace(routes[g.Name])
	if r == "" {
		if g.Default == "direct" {
			r = "direct"
		} else {
			r = RouteFollow
		}
	}
	switch r {
	case "", RouteFollow:
		return fallback
	case "direct":
		return "direct"
	case "reject":
		// 拒绝：mihomo 用内置 REJECT 策略，sing-box 用配置里的 block 出站
		if withBalance {
			return "REJECT"
		}
		return "block"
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
//
// Kind 决定这一类怎么落到规则里：
//
//	""        普通类别，只按 Domains / CIDRs 匹配
//	"global"  其余境外流量：先按 Domains / CIDRs 匹配，再挂 geosite-geolocation-!cn 规则集
//	"cn"      国内流量：geosite-cn + geoip-cn 两条规则集的出口（默认直连）
//	"final"   兜底：没被上面任何一类命中的流量（默认跟随当前策略）
type TrafficGroup struct {
	Name    string   // 面板里显示的名字
	Domains []string // 命中的域名后缀
	CIDRs   []string // 少数只有 IP 段的（如 Telegram）
	Kind    string
	Default string // 没单独指定时的出口：direct / ""（跟随当前策略）
}

const (
	GroupNormal = ""
	GroupGlobal = "global"
	GroupCN     = "cn"
	GroupFinal  = "final"
)

// TrafficGroups 是内置的分流识别表：面板上会把这几类流量各自走哪个出口显示出来。
// 顺序就是默认的规则命中顺序（越靠前越先匹配），用户可以在「策略设置」里调整。
// 只用域名/IP 后缀，不依赖在线规则集，断网/机场被墙也能正常启动。
var TrafficGroups = []TrafficGroup{
	{Name: "Speed", Domains: []string{"speedtest.net", "fast.com", "speed.cloudflare.com", "openspeedtest.com", "librespeed.org", "nperf.com"}},
	{Name: "AI", Domains: []string{"openai.com", "chatgpt.com", "oaistatic.com", "oaiusercontent.com", "sora.com", "anthropic.com", "claude.ai", "perplexity.ai", "copilot.microsoft.com", "generativelanguage.googleapis.com", "huggingface.co", "midjourney.com", "poe.com"}},
	{Name: "YouTube", Domains: []string{"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "youtube-nocookie.com"}},
	{Name: "TikTok", Domains: []string{"tiktok.com", "tiktokv.com", "tiktokcdn.com", "ibytedapm.com", "byteoversea.com", "muscdn.com", "musical.ly"}},
	{Name: "Netflix", Domains: []string{"netflix.com", "netflix.net", "nflxext.com", "nflximg.com", "nflximg.net", "nflxso.net", "nflxvideo.net"}},
	{Name: "GitHub", Domains: []string{"github.com", "githubusercontent.com", "githubassets.com", "ghcr.io"}},
	{Name: "Google", Domains: []string{"google.com", "googleapis.com", "gstatic.com", "googleusercontent.com", "ggpht.com", "gmail.com"}},
	{Name: "Microsoft", Domains: []string{"microsoft.com", "microsoftonline.com", "live.com", "office.com", "windowsupdate.com", "msftconnecttest.com", "msftncsi.com", "bing.com", "azure.com", "xboxlive.com"}},
	{Name: "Apple", Domains: []string{"apple.com", "icloud.com", "mzstatic.com", "cdn-apple.com", "appstore.com", "itunes.com", "me.com"}},
	{Name: "Games", Domains: []string{"steampowered.com", "steamstatic.com", "steamcommunity.com", "epicgames.com", "unrealengine.com", "ea.com", "blizzard.com", "battlenet.com", "playstation.com", "playstation.net", "nintendo.com", "riotgames.com", "leagueoflegends.com", "ubisoft.com", "rockstargames.com"}},
	// 国外：Telegram 这类只有 IP 段的境外服务归到这里，再加 geosite-geolocation-!cn 兜住其余境外域名
	{Name: "国外", Kind: GroupGlobal,
		Domains: []string{"telegram.org", "telegram.me", "t.me", "tdesktop.com", "telesco.pe"},
		CIDRs:   []string{"91.108.4.0/22", "91.108.8.0/22", "91.108.12.0/22", "91.108.16.0/22", "91.108.20.0/22", "91.108.56.0/22", "149.154.160.0/20", "95.161.64.0/20"}},
	{Name: "国内", Kind: GroupCN, Default: "direct"},
	{Name: "其他", Kind: GroupFinal},
}

// FindGroup 按名字找类别。
func FindGroup(name string) (TrafficGroup, bool) {
	for _, g := range TrafficGroups {
		if g.Name == name {
			return g, true
		}
	}
	return TrafficGroup{}, false
}

// OrderedGroups 按给定的名字顺序返回类别表：表里没有的名字忽略，
// 没出现在 order 里的类别按内置顺序补在后面（保证一类都不会漏）。
func OrderedGroups(order []string) []TrafficGroup {
	if len(order) == 0 {
		return append([]TrafficGroup(nil), TrafficGroups...)
	}
	out := make([]TrafficGroup, 0, len(TrafficGroups))
	seen := make(map[string]bool, len(order))
	for _, name := range order {
		if seen[name] {
			continue
		}
		if g, ok := FindGroup(name); ok {
			seen[name] = true
			out = append(out, g)
		}
	}
	for _, g := range TrafficGroups {
		if !seen[g.Name] {
			out = append(out, g)
		}
	}
	return out
}

func routeRuleSets(s *store.Settings, mode string, withGlobal bool) []any {
	out := []any{}
	if store.NormalizeMode(mode) == store.ModeRule {
		out = append(out, ruleSets(withGlobal)...)
	}
	// 广告 / 追踪名单是本地文件，规则集要单独挂上
	return append(out, singboxFilterRuleSets(s)...)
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
	// sing-box 的 server 字段只放主机名，端口单独用 server_port 给
	port := 0
	if h, p2, err := net.SplitHostPort(host); err == nil {
		host = h
		if n, err2 := strconv.Atoi(p2); err2 == nil {
			port = n
		}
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
	if port > 0 {
		obj["server_port"] = port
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
func ruleSets(withGlobal bool) []any {
	items := []struct {
		tag  string
		url  string
		file string
	}{
		{"geosite-cn", RuleSet.GeoSiteCN, "geosite-cn.srs"},
		{"geoip-cn", RuleSet.GeoIPCN, "geoip-cn.srs"},
	}
	if withGlobal {
		items = append(items, struct {
			tag  string
			url  string
			file string
		}{"geosite-global", RuleSet.GeoSiteGlobal, globalRuleSetFile})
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
// WriteConfigNoCapture 生成一份「内核自己监听 DNS 公网端口」的配置，
// 不读也不改设置里的采集开关 —— 面板退出时用它把 DNS 交还内核。
func WriteConfigNoCapture(s *store.Settings) error {
	cp := *s
	cp.DNS = s.DNS
	if cp.DNS.Capture {
		cp.DNS.Capture = false
		return WriteConfig(&cp)
	}
	return WriteConfig(s)
}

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
