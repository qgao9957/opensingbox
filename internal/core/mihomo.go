package core

// mihomo 配置生成：同样的设置、同样的节点，编成 mihomo 的 YAML。
// 存在的意义：策略组与规则写法不同；另外 naive 在 mihomo 是原生实现（1.19.36+），不依赖 cronet。
// （sing-box 从 1.13 起也有 naive 出站，但运行时要有 cronet 动态库，见 cronet.go）

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// BuildMihomo 把设置编成 mihomo 配置结构；skipped 是因为内核能力/字段不全被跳过的节点名。
func BuildMihomo(s *store.Settings) (omap, []string, error) {
	proxies, names, skipped := mihomoProxies(s)
	// 链式代理：落地代理复制一份、挂上 dialer-proxy，和普通节点一样能被选中
	chainProxies, chainNames, chainSkipped := mihomoChains(s)
	proxies = append(proxies, chainProxies...)
	skipped = append(skipped, chainSkipped...)
	allNames := make([]string, 0, len(names)+len(chainNames))
	allNames = append(allNames, names...)
	allNames = append(allNames, chainNames...)

	tunAddrStack := strings.TrimSpace(strings.ToLower(s.TUN.Stack))
	switch tunAddrStack {
	case "system", "mixed", "gvisor":
	default:
		tunAddrStack = "gvisor"
	}
	mtu := s.TUN.MTU
	if mtu <= 0 {
		mtu = 9000
	}
	dnsDirect := orElse(strings.TrimSpace(s.DNS.Direct), "223.5.5.5")
	dnsProxy := orElse(strings.TrimSpace(s.DNS.Proxy), "https://1.1.1.1/dns-query")

	tun := omap{
		kv("enable", true),
		kv("stack", tunAddrStack),
		kv("device", "opensingbox0"),
		kv("mtu", mtu),
		kv("auto-route", true),
		kv("strict-route", false),
		kv("auto-detect-interface", true),
		kv("dns-hijack", []any{"any:53"}),
	}

	lists := s.Lists.Clean()

	dnsPolicy := omap{}
	// 名单里的域名用对应 DNS 解析，排在 geosite:cn 之前，避免国内 DNS 先命中。
	if len(lists.DirectDomains) > 0 {
		dnsPolicy = append(dnsPolicy, kv(domainPolicyKey(lists.DirectDomains), []any{dnsDirect}))
	}
	if len(lists.ProxyDomains) > 0 {
		dnsPolicy = append(dnsPolicy, kv(domainPolicyKey(lists.ProxyDomains), []any{dnsProxy}))
	}
	dnsPolicy = append(dnsPolicy, kv("geosite:cn", []any{dnsDirect}))
	for _, suf := range []string{"+.lan", "+.local", "+.home.arpa", "+.arpa", "+.internal"} {
		dnsPolicy = append(dnsPolicy, kv(suf, []any{dnsDirect}))
	}
	dnsBlock := omap{
		kv("enable", true),
		kv("ipv6", false),
		kv("respect-rules", true),
		kv("enhanced-mode", "fake-ip"),
		kv("fake-ip-range", "198.18.0.1/16"),
		kv("default-nameserver", []any{plainIP(dnsDirect)}),
		kv("nameserver", []any{dnsProxy}),
		kv("proxy-server-nameserver", []any{dnsDirect}),
		kv("nameserver-policy", dnsPolicy),
	}

	root := omap{
		kv("mixed-port", 7890),
		kv("allow-lan", s.Share.On),
		kv("bind-address", "*"),
		kv("mode", "rule"),
		kv("log-level", "info"),
		kv("ipv6", false),
		kv("external-controller", ClashAPI),
		kv("unified-delay", true),
		kv("tcp-concurrent", true),
		kv("find-process-mode", findProcessMode(lists)),
		kv("geo-auto-update", true),
		kv("geo-update-interval", 24),
		kv("profile", omap{kv("store-selected", true), kv("store-fake-ip", true)}),
		kv("tun", tun),
		kv("dns", dnsBlock),
	}

	if len(allNames) > 0 {
		root = append(root,
			kv("proxies", proxies),
			kv("proxy-groups", proxyGroups(allNames, s.Selected, balanceMembers(names, s), chainNames)),
		)
	} else {
		root = append(root, kv("proxies", []any{}))
	}
	// 共享网络：再开一个 mixed 监听给局域网设备用，日志里能看出是谁在用（listeners 名字固定 share-in）
	if s.Share.On {
		root = append(root, kv("listeners", []any{shareListener(s)}))
	}

	// 名单优先于模式默认：直连模式不代理，名单也就不必再生效。
	forceProxy := "DIRECT"
	if len(allNames) > 0 {
		forceProxy = "proxy"
	}
	// 选了负载均衡，所有「该走代理」的规则直接打到 balance 组，
	// 不然默认还是 proxy 组里那个固定节点，等于没轮询。
	if len(allNames) > 0 && s.Selected == store.SelectedBalance {
		forceProxy = "balance"
	}
	rules := []any{}
	if store.NormalizeMode(s.Mode) != store.ModeDirect && !lists.Empty() {
		// 进程最精确，排在最前面（需要 find-process-mode: strict 才生效）
		for _, p := range lists.DirectProcs {
			rules = append(rules, procRuleLine(p, "DIRECT"))
		}
		for _, p := range lists.ProxyProcs {
			rules = append(rules, procRuleLine(p, forceProxy))
		}
		for _, d := range lists.DirectDomains {
			rules = append(rules, "DOMAIN-SUFFIX,"+d+",DIRECT")
		}
		for _, d := range lists.ProxyDomains {
			rules = append(rules, "DOMAIN-SUFFIX,"+d+","+forceProxy)
		}
		for _, c := range lists.DirectCIDRs {
			rules = append(rules, "IP-CIDR,"+c+",DIRECT,no-resolve")
		}
		for _, c := range lists.ProxyCIDRs {
			rules = append(rules, "IP-CIDR,"+c+","+forceProxy+",no-resolve")
		}
	}
	rules = append(rules,
		"IP-CIDR,127.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,10.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,172.16.0.0/12,DIRECT,no-resolve",
		"IP-CIDR,192.168.0.0/16,DIRECT,no-resolve",
		"IP-CIDR,100.64.0.0/10,DIRECT,no-resolve",
		"IP-CIDR6,fe80::/10,DIRECT,no-resolve",
	)
	for _, suf := range []string{"lan", "local", "localdomain", "home.arpa", "arpa", "internal"} {
		rules = append(rules, "DOMAIN-SUFFIX,"+suf+",DIRECT")
	}
	// 代理模式靠规则表达：global 去掉国内直连、direct 全部直连，
	// 这样「选中节点」始终由 proxy 组决定，不会被 clash 的 GLOBAL 组抢走。
	switch store.NormalizeMode(s.Mode) {
	case store.ModeGlobal:
		if len(allNames) > 0 {
			rules = append(rules, "MATCH,proxy")
		} else {
			rules = append(rules, "MATCH,DIRECT")
		}
	case store.ModeDirect:
		rules = append(rules, "MATCH,DIRECT")
	default:
		// 按类别识别分流放在国内直连之前：YouTube / Telegram / Netflix 这些
		// 明确走自己的出口，不会被 GEOSITE,cn / GEOIP,CN 抢走。
		// 顺序来自「策略设置」里的命中顺序；「国内」也按它在列表里的位置插入，「其他」永远垫底。
		outOf := func(g TrafficGroup) string {
			out := GroupOutbound(s.GroupRoutes, g, forceProxy, allNames, true)
			if out == "direct" {
				// mihomo 的内置直连策略要大写，写 direct 会报 proxy not found
				return "DIRECT"
			}
			return out
		}
		cnOut := "DIRECT"
		if len(allNames) > 0 {
			if g, ok := FindGroup("国内"); ok {
				cnOut = outOf(g)
			}
		}
		cnDone := false
		for _, g := range OrderedGroups(s.UI.Strategy.RuleOrder) {
			if g.Kind == GroupFinal {
				continue
			}
			if g.Kind == GroupCN {
				if !cnDone {
					rules = append(rules, "GEOSITE,cn,"+cnOut, "GEOIP,CN,"+cnOut)
					cnDone = true
				}
				continue
			}
			out := outOf(g)
			if out == "DIRECT" {
				continue
			}
			for _, d := range g.Domains {
				rules = append(rules, "DOMAIN-SUFFIX,"+d+","+out)
			}
			for _, c := range g.CIDRs {
				rules = append(rules, "IP-CIDR,"+c+","+out+",no-resolve")
			}
			// 其余境外域名：mihomo 自带 geosite 库，直接写规则即可
			if g.Kind == GroupGlobal {
				rules = append(rules, "GEOSITE,geolocation-!cn,"+out)
			}
		}
		if !cnDone {
			rules = append(rules, "GEOSITE,cn,"+cnOut, "GEOIP,CN,"+cnOut)
		}
		finalOut := "DIRECT"
		if len(allNames) > 0 {
			finalOut = forceProxy
			if g, ok := FindGroup("其他"); ok {
				finalOut = outOf(g)
			}
		}
		rules = append(rules, "MATCH,"+finalOut)
	}
	root = append(root, kv("rules", rules))
	return root, skipped, nil
}

// mihomoProxies 把节点转成 mihomo 的 proxies 列表，顺带返回节点名与被跳过的节点名。
func mihomoProxies(s *store.Settings) ([]any, []string, []string) {
	proxies := make([]any, 0, len(s.Nodes))
	names := make([]string, 0, len(s.Nodes))
	var skipped []string
	for _, n := range s.Nodes {
		if n.Tag == "" || n.Outbound == nil {
			continue
		}
		// naive 要 mihomo 1.19.36+ 才认识；旧版写进配置是整个内核 fatal 起不来。
		if n.NeedsMihomo() && !MihomoNaiveSupported() {
			skipped = append(skipped, n.Tag)
			continue
		}
		p, ok := toMihomoProxy(n)
		if !ok {
			skipped = append(skipped, n.Tag)
			continue
		}
		proxies = append(proxies, p)
		names = append(names, n.Tag)
	}
	return proxies, names, skipped
}

// proxyGroups 生成两个策略组：proxy 手动选择（第一个成员即默认出口）、auto 自动优选。
// procRuleLine 生成一条按进程匹配的规则：含 / 的用 PROCESS-PATH，其余用 PROCESS-NAME。
func procRuleLine(p, target string) string {
	if store.IsPath(p) {
		return "PROCESS-PATH," + p + "," + target
	}
	return "PROCESS-NAME," + p + "," + target
}

// findProcessMode 只在真有进程规则时才开 strict：默认关掉，省掉每次连接的 /proc 查询。
func findProcessMode(l store.Lists) string {
	if len(l.DirectProcs) > 0 || len(l.ProxyProcs) > 0 {
		return "strict"
	}
	return "off"
}

// domainPolicyKey 把域名列表拼成 mihomo nameserver-policy 的 key：+.example.com 表示含子域。
func domainPolicyKey(list []string) string {
	keys := make([]string, 0, len(list))
	for _, d := range list {
		keys = append(keys, "+."+d)
	}
	return strings.Join(keys, ",")
}

func proxyGroups(names []string, selected string, pool []string, chains []string) []any {
	members := make([]any, 0, len(names)+1)
	picked := ""
	if selected != "" && selected != "auto" && containsStr(names, selected) {
		picked = selected
		members = append(members, selected)
	}
	members = append(members, "auto")
	for _, n := range names {
		if n != picked {
			members = append(members, n)
		}
	}
	// auto（urltest）只放真实节点：链本身是「节点 + 前置」，塞进去等于同一个落地点测两次
	nodeCount := len(names) - len(chains)
	auto := make([]any, 0, nodeCount)
	for i, n := range names {
		if i >= nodeCount {
			break
		}
		auto = append(auto, n)
	}
	// 负载均衡组：只在测速最快的那几个里轮询，避免每几个包就跳到一个不可用的节点上。
	bal := make([]any, 0, len(pool))
	for _, t := range pool {
		bal = append(bal, t)
	}
	if len(bal) > 0 && len(bal) < len(names) {
		members = append(members, "balance")
	}
	groups := []any{
		omap{
			kv("name", "proxy"),
			kv("type", "select"),
			kv("proxies", members),
		},
		omap{
			kv("name", "auto"),
			kv("type", "url-test"),
			kv("proxies", auto),
			kv("url", "https://www.gstatic.com/generate_204"),
			kv("interval", 600),
			kv("tolerance", 50),
			kv("lazy", true),
		},
	}
	if len(bal) > 0 {
		// round-robin：按连接轮流换节点，不会一直压在同一个节点上。
		groups = append(groups, omap{
			kv("name", "balance"),
			kv("type", "load-balance"),
			kv("proxies", bal),
			kv("strategy", "round-robin"),
			kv("url", "https://www.gstatic.com/generate_204"),
			kv("interval", 300),
		})
	}
	return groups
}

// balanceMembers 取负载均衡组的成员：有测速结果就取最快的 N 个，没测过就全用。
func balanceMembers(names []string, s *store.Settings) []string {
	n := s.BalancePool
	if n <= 0 {
		n = store.DefaultBalancePool
	}
	fast := store.Fastest(names, n)
	if len(fast) == 0 {
		return names
	}
	return fast
}

// RenderMihomo 生成 mihomo 的 YAML 文本。
func RenderMihomo(s *store.Settings) ([]byte, []string, error) {
	root, skipped, err := BuildMihomo(s)
	if err != nil {
		return nil, nil, err
	}
	return encodeYAML(root), skipped, nil
}

// CheckMihomo 用 mihomo 自己的 -t 校验配置。
func CheckMihomo(path string) error {
	bin := store.MihomoPath()
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("找不到 mihomo 内核 %s，请先运行安装脚本或下载内核", bin)
	}
	if err := os.MkdirAll(store.MihomoDataDir(), 0o755); err != nil {
		return err
	}
	out, err := exec.Command(bin, "-t", "-d", store.MihomoDataDir(), "-f", path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("配置校验失败：%s", strings.TrimSpace(string(out)))
	}
	return nil
}

// ---------- 节点转换：sing-box 出站 → mihomo proxy ----------

func toMihomoProxy(n store.Node) (omap, bool) {
	o := n.Outbound
	server := sVal(o, "server")
	port := iVal(o, "server_port")
	if server == "" || port <= 0 {
		return nil, false
	}
	tls := mVal(o, "tls")
	base := func(typ string) omap {
		return omap{
			kv("name", n.Tag),
			kv("type", typ),
			kv("server", server),
			kv("port", port),
		}
	}

	switch strings.ToLower(sVal(o, "type")) {
	case "shadowsocks":
		p := base("ss")
		p = append(p,
			kv("cipher", sVal(o, "method")),
			kv("password", sVal(o, "password")),
			kv("udp", true),
		)
		if opts := shadowsocksPlugin(o); opts != nil {
			p = append(p, opts...)
		}
		return p, true

	case "vmess":
		p := base("vmess")
		p = append(p,
			kv("uuid", sVal(o, "uuid")),
			kv("alterId", iVal(o, "alter_id")),
			kv("cipher", orElse(sVal(o, "security"), "auto")),
			kv("udp", true),
		)
		p = append(p, tlsOpts(tls)...)
		p = append(p, transportOpts(mVal(o, "transport"))...)
		return p, true

	case "vless":
		p := base("vless")
		p = append(p, kv("uuid", sVal(o, "uuid")), kv("udp", true))
		if flow := sVal(o, "flow"); flow != "" {
			p = append(p, kv("flow", flow))
		}
		p = append(p, tlsOpts(tls)...)
		if r := mVal(tls, "reality"); r != nil {
			p = append(p, kv("reality-opts", omap{
				kv("public-key", sVal(r, "public_key")),
				kv("short-id", sVal(r, "short_id")),
			}))
		}
		p = append(p, transportOpts(mVal(o, "transport"))...)
		return p, true

	case "trojan":
		p := base("trojan")
		p = append(p, kv("password", sVal(o, "password")), kv("udp", true))
		p = append(p, tlsOpts(tls)...)
		p = append(p, transportOpts(mVal(o, "transport"))...)
		return p, true

	case "hysteria2":
		p := base("hysteria2")
		p = append(p, kv("password", sVal(o, "password")))
		p = append(p, tlsOpts(tls)...)
		if ob := mVal(o, "obfs"); ob != nil {
			p = append(p, kv("obfs", sVal(ob, "type")), kv("obfs-password", sVal(ob, "password")))
		}
		return p, true

	case "tuic":
		p := base("tuic")
		p = append(p,
			kv("uuid", sVal(o, "uuid")),
			kv("password", sVal(o, "password")),
			kv("congestion-controller", orElse(sVal(o, "congestion_control"), "bbr")),
			kv("udp-relay-mode", orElse(sVal(o, "udp_relay_mode"), "native")),
			kv("udp", true),
		)
		p = append(p, tlsOpts(tls)...)
		return p, true

	case "naive", "http2":
		// http2 是 naive 的别名（订阅里可能残留这种写法）
		p := base("naive")
		p = append(p,
			kv("username", sVal(o, "username")),
			kv("password", sVal(o, "password")),
			kv("tls", true),
			kv("sni", orElse(sVal(tls, "server_name"), server)),
			kv("skip-cert-verify", bVal(tls, "insecure")),
		)
		return p, true

	case "anytls":
		p := base("anytls")
		p = append(p, kv("password", sVal(o, "password")), kv("udp", true))
		p = append(p, tlsOpts(tls)...)
		if r := mVal(tls, "reality"); r != nil {
			if pbk := sVal(r, "public_key"); pbk != "" {
				p = append(p, kv("reality-opts", omap{
					kv("public-key", pbk),
					kv("short-id", sVal(r, "short_id")),
				}))
			}
		}
		return p, true

	case "socks":
		p := base("socks5")
		if u := sVal(o, "username"); u != "" {
			p = append(p, kv("username", u), kv("password", sVal(o, "password")))
		}
		return p, true

	case "http":
		p := base("http")
		if u := sVal(o, "username"); u != "" {
			p = append(p, kv("username", u), kv("password", sVal(o, "password")))
		}
		if bVal(tls, "enabled") {
			p = append(p, tlsOpts(tls)...)
		}
		return p, true
	}
	return nil, false
}

// shadowsocksPlugin 把 sing-box 的 plugin_opts 串转成 mihomo 的 plugin / plugin-opts。
func shadowsocksPlugin(o map[string]any) omap {
	plugin := strings.ToLower(sVal(o, "plugin"))
	opts := parseOpts(sVal(o, "plugin_opts"))
	switch plugin {
	case "obfs-local", "simple-obfs", "obfs":
		po := omap{kv("mode", orElse(opts["obfs"], "http"))}
		if h := opts["obfs-host"]; h != "" {
			po = append(po, kv("host", h))
		}
		return omap{kv("plugin", "obfs"), kv("plugin-opts", po)}
	case "v2ray-plugin":
		po := omap{kv("mode", "websocket")}
		if h := opts["host"]; h != "" {
			po = append(po, kv("host", h))
		}
		if p := opts["path"]; p != "" {
			po = append(po, kv("path", p))
		}
		if _, ok := opts["tls"]; ok {
			po = append(po, kv("tls", true))
		}
		return omap{kv("plugin", "v2ray-plugin"), kv("plugin-opts", po)}
	}
	return nil
}

func parseOpts(s string) map[string]string {
	out := map[string]string{}
	for _, f := range strings.Split(s, ";") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		parts := strings.SplitN(f, "=", 2)
		if len(parts) == 1 {
			out[strings.ToLower(parts[0])] = ""
			continue
		}
		out[strings.ToLower(parts[0])] = parts[1]
	}
	return out
}

// tlsOpts 取出 sing-box tls 块里的公共字段。
func tlsOpts(tls map[string]any) omap {
	if tls == nil || !bVal(tls, "enabled") {
		return nil
	}
	out := omap{kv("tls", true)}
	if sni := sVal(tls, "server_name"); sni != "" {
		out = append(out, kv("servername", sni), kv("sni", sni))
	}
	if bVal(tls, "insecure") {
		out = append(out, kv("skip-cert-verify", true))
	}
	if alpn := strList(tls["alpn"]); len(alpn) > 0 {
		items := make([]any, 0, len(alpn))
		for _, a := range alpn {
			items = append(items, a)
		}
		out = append(out, kv("alpn", items))
	}
	if u := mVal(tls, "utls"); u != nil && bVal(u, "enabled") {
		if fp := sVal(u, "fingerprint"); fp != "" {
			out = append(out, kv("client-fingerprint", fp))
		}
	}
	return out
}

// transportOpts 把 sing-box 的 transport 转成 mihomo 的 network + *-opts。
func transportOpts(t map[string]any) omap {
	if t == nil {
		return nil
	}
	switch strings.ToLower(sVal(t, "type")) {
	case "ws":
		wo := omap{kv("path", orElse(sVal(t, "path"), "/"))}
		if h := mVal(t, "headers"); h != nil {
			if host := sVal(h, "Host"); host != "" {
				wo = append(wo, kv("headers", omap{kv("Host", host)}))
			}
		}
		return omap{kv("network", "ws"), kv("ws-opts", wo)}
	case "grpc":
		return omap{kv("network", "grpc"), kv("grpc-opts", omap{kv("grpc-service-name", sVal(t, "service_name"))})}
	case "http":
		ho := omap{kv("path", []any{orElse(sVal(t, "path"), "/")})}
		if hosts := strList(t["host"]); len(hosts) > 0 {
			items := make([]any, 0, len(hosts))
			for _, h := range hosts {
				items = append(items, h)
			}
			ho = append(ho, kv("host", items))
		}
		return omap{kv("network", "h2"), kv("h2-opts", ho)}
	case "httpupgrade":
		return omap{kv("network", "ws"), kv("ws-opts", omap{kv("path", orElse(sVal(t, "path"), "/")), kv("v2ray-http-upgrade", true)})}
	}
	return nil
}

// ---------- 小工具 ----------

func orElse(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func containsStr(list []string, v string) bool {
	for _, it := range list {
		if it == v {
			return true
		}
	}
	return false
}

// plainIP 给 default-nameserver 用：只接受 IP，其他形式回落到 223.5.5.5。
func plainIP(addr string) string {
	if isIPv4(addr) {
		return addr
	}
	return "223.5.5.5"
}

func isIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, p := range parts {
		if p == "" || len(p) > 3 {
			return false
		}
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				return false
			}
			n = n*10 + int(c-'0')
		}
		if n > 255 {
			return false
		}
	}
	return true
}

func mVal(m map[string]any, k string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	return nil
}

func sVal(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func iVal(m map[string]any, k string) int {
	if m == nil {
		return 0
	}
	switch v := m[k].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	}
	return 0
}

func bVal(m map[string]any, k string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[k].(bool); ok {
		return v
	}
	return false
}

func strList(v any) []string {
	list, ok := v.([]any)
	if !ok {
		if ss, ok2 := v.([]string); ok2 {
			return ss
		}
		return nil
	}
	out := make([]string, 0, len(list))
	for _, it := range list {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
