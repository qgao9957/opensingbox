package store

import (
	"net"
	"strconv"
	"strings"
)

// DNSUp 是一条 DNS 上游。
//
//	Proto  udp / tcp / doh / dot
//	Addr   主机或地址（DoH 可以写完整 URL）
//	Port   端口，0 表示按协议默认（udp/tcp/dot 53，doh 443）
type DNSUp struct {
	Proto string `json:"proto"`
	Addr  string `json:"addr"`
	Port  int    `json:"port"`
}

// DefaultPort 返回协议的默认端口。
func (u DNSUp) DefaultPort() int {
	switch strings.ToLower(u.Proto) {
	case "doh":
		return 443
	default:
		return 53
	}
}

// PortOr 返回实际端口。
func (u DNSUp) PortOr() int {
	if u.Port > 0 {
		return u.Port
	}
	return u.DefaultPort()
}

// HostPort 返回 host:port（去掉协议前缀与路径）。
func (u DNSUp) HostPort() string {
	host := u.Addr
	if i := strings.Index(host, "://"); i > 0 {
		host = host[i+3:]
	}
	if i := strings.Index(host, "/"); i >= 0 {
		host = host[:i]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(u.PortOr()))
}

// IsPlainIP 报告这条上游是不是纯 IP + UDP/TCP，可以塞进 default-nameserver。
func (u DNSUp) IsPlainIP() bool {
	p := strings.ToLower(u.Proto)
	if p != "" && p != "udp" && p != "tcp" {
		return false
	}
	return net.ParseIP(strings.Trim(u.Addr, "[]")) != nil
}

// PlainIP 返回裸 IP，非 IP 返回空串。
func (u DNSUp) PlainIP() string {
	if ip := net.ParseIP(strings.Trim(u.Addr, "[]")); ip != nil {
		return ip.String()
	}
	return ""
}

// URL 把上游转成内核认识的写法（mihomo 的 nameserver 直接吃这种串）。
func (u DNSUp) URL() string {
	host := u.Addr
	if i := strings.Index(host, "://"); i > 0 {
		host = host[i+3:]
	}
	host = strings.TrimSpace(host)
	switch strings.ToLower(u.Proto) {
	case "doh":
		if strings.HasPrefix(strings.ToLower(host), "https://") {
			return host
		}
		if strings.HasPrefix(strings.ToLower(host), "h3://") {
			return host
		}
		if !strings.Contains(host, "/") {
			host += "/dns-query"
		}
		if u.Port > 0 {
			return "https://" + net.JoinHostPort(strings.TrimSuffix(host, "/"+strings.TrimPrefix(host[strings.LastIndex(host, "/"):], "/")), strconv.Itoa(u.Port)) + host[strings.LastIndex(host, "/"):]
		}
		return "https://" + host
	case "dot":
		return "tls://" + u.HostPort()
	case "tcp":
		return "tcp://" + u.HostPort()
	default:
		return u.HostPort()
	}
}

// DNSDomainRule 是「指定域名 DNS」：命中这些域名的查询改用指定上游解析。
type DNSDomainRule struct {
	ID     string   `json:"id"`
	Match  string   `json:"match"` // domain（精确）/ suffix（含子域）/ keyword
	Values []string `json:"values"`
	Ups    []DNSUp  `json:"ups"`
	Note   string   `json:"note"`
	On     bool     `json:"on"`
}

// DNSRewrite 是「DNS 重写」：把查询域名改成另一个域名或固定 IP。
type DNSRewrite struct {
	From string `json:"from"`
	To   string `json:"to"`
	Mode string `json:"mode"` // domain / ip
	On   bool   `json:"on"`
}

// DNSFilter 是一条域名过滤名单（广告拦截之类）。
type DNSFilter struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	On      bool   `json:"on"`
	Count   int    `json:"count"`
	Updated string `json:"updated"`
	Err     string `json:"err,omitempty"`
}

// DNS 是设置 → DNS 页的全部配置。
//
// Direct / Proxy 是老版本的两个字段，保留做兼容：升级后如果 DirUps / ProxyUps 是空的，
// 会用它们各造一条上游，之后一切以列表为准。
type DNS struct {
	Direct string `json:"direct"`
	Proxy  string `json:"proxy"`

	Hijack     bool            `json:"hijack"`    // 防火墙把 53 端口劫持给内核
	FakeIP     bool            `json:"fake_ip"`   // 启用 FakeIP
	FakeCIDR   string          `json:"fake_cidr"` // FakeIP 网段
	Listen53   bool            `json:"listen_53"` // 额外监听 53
	Capture    bool            `json:"capture"`   // 面板接管 DNS 端口，记录解析流水
	Port       int             `json:"port"`      // 面板侧 DNS 端口（默认 7853）
	DirUps     []DNSUp         `json:"dir_ups"`
	ProxyUps   []DNSUp         `json:"proxy_ups"`
	Rules      []DNSDomainRule `json:"rules"`
	RulesOn    bool            `json:"rules_on"`
	Rewrites   []DNSRewrite    `json:"rewrites"`
	RewritesOn bool            `json:"rewrites_on"`
	Filters    []DNSFilter     `json:"filters"`
	FilterOn   bool            `json:"filter_on"`
	FilterAuto bool            `json:"filter_auto"`
	FilterDays int             `json:"filter_days"`
	FilterTime string          `json:"filter_time"`
	Allow      []string        `json:"allow"` // 过滤名单的放行域名
}

// DefaultDNS 返回默认的 DNS 配置：直连用运营商/公共 DNS，代理侧用 Cloudflare DoH。
func DefaultDNS() DNS {
	return DNS{
		Direct:     "223.5.5.5",
		Proxy:      "https://1.1.1.1/dns-query",
		Hijack:     true,
		FakeIP:     true,
		FakeCIDR:   "198.18.0.0/16",
		Port:       7853,
		Capture:    true,
		DirUps:     []DNSUp{{Proto: "udp", Addr: "223.5.5.5"}},
		ProxyUps:   []DNSUp{{Proto: "doh", Addr: "https://1.1.1.1/dns-query"}},
		FilterDays: 1,
		FilterTime: "04:00",
	}
}

// CorePort 是内核自身监听 DNS 的端口（面板中继把它挡在后面）。
func (d DNS) CorePort() int { return d.Port + 100 }

// Normalize 补齐缺省值、丢掉非法条目，并把老字段迁移成上游列表。
func (d *DNS) Normalize() {
	def := DefaultDNS()
	if d.Port <= 0 || d.Port > 65535 {
		d.Port = def.Port
	}
	if strings.TrimSpace(d.FakeCIDR) == "" {
		d.FakeCIDR = def.FakeCIDR
	}
	if d.FilterDays <= 0 {
		d.FilterDays = def.FilterDays
	}
	if strings.TrimSpace(d.FilterTime) == "" {
		d.FilterTime = def.FilterTime
	}
	// 老版本只有 direct / proxy 两条字符串
	if len(d.DirUps) == 0 {
		if up, ok := parseDNSAddr(orDefault(d.Direct, def.Direct)); ok {
			d.DirUps = []DNSUp{up}
		} else {
			d.DirUps = def.DirUps
		}
	}
	if len(d.ProxyUps) == 0 {
		if up, ok := parseDNSAddr(orDefault(d.Proxy, def.Proxy)); ok {
			d.ProxyUps = []DNSUp{up}
		} else {
			d.ProxyUps = def.ProxyUps
		}
	}
	d.DirUps = cleanUps(d.DirUps)
	d.ProxyUps = cleanUps(d.ProxyUps)
	if len(d.DirUps) == 0 {
		d.DirUps = def.DirUps
	}
	if len(d.ProxyUps) == 0 {
		d.ProxyUps = def.ProxyUps
	}
	// 第一条同步回老字段，别的模块（导出、诊断包）还在读它
	d.Direct = d.DirUps[0].URL()
	d.Proxy = d.ProxyUps[0].URL()

	rules := make([]DNSDomainRule, 0, len(d.Rules))
	for _, r := range d.Rules {
		r.Values = cleanDomains(r.Values)
		if len(r.Values) == 0 {
			continue
		}
		switch r.Match {
		case "", "domain":
			r.Match = "domain"
		case "suffix", "keyword":
		default:
			r.Match = "suffix"
		}
		r.Ups = cleanUps(r.Ups)
		if len(r.Ups) == 0 {
			r.Ups = d.DirUps[:1]
		}
		if r.ID == "" {
			r.ID = newID()
		}
		rules = append(rules, r)
	}
	d.Rules = rules

	rws := make([]DNSRewrite, 0, len(d.Rewrites))
	for _, w := range d.Rewrites {
		w.From = strings.TrimSpace(w.From)
		w.To = strings.TrimSpace(w.To)
		if w.From == "" || w.To == "" {
			continue
		}
		if w.Mode != "ip" {
			w.Mode = "domain"
		}
		rws = append(rws, w)
	}
	d.Rewrites = rws

	filters := make([]DNSFilter, 0, len(d.Filters))
	for _, f := range d.Filters {
		f.URL = strings.TrimSpace(f.URL)
		if f.URL == "" {
			continue
		}
		if f.ID == "" {
			f.ID = newID()
		}
		if strings.TrimSpace(f.Name) == "" {
			f.Name = "名单"
		}
		filters = append(filters, f)
	}
	d.Filters = filters
	d.Allow = cleanDNSDomains(d.Allow)
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}

// parseDNSAddr 把老式的地址串（223.5.5.5 / https://1.1.1.1/dns-query / tls://8.8.8.8:853）转成 DNSUp。
func parseDNSAddr(addr string) (DNSUp, bool) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return DNSUp{}, false
	}
	low := strings.ToLower(addr)
	switch {
	case strings.HasPrefix(low, "https://"), strings.HasPrefix(low, "h3://"):
		return DNSUp{Proto: "doh", Addr: addr}, true
	case strings.HasPrefix(low, "tls://"):
		u := DNSUp{Proto: "dot", Addr: strings.TrimPrefix(addr, addr[:6])}
		if h, p, err := net.SplitHostPort(u.Addr); err == nil {
			u.Addr = h
			if n, err := strconv.Atoi(p); err == nil {
				u.Port = n
			}
		}
		return u, true
	case strings.HasPrefix(low, "tcp://"):
		u := DNSUp{Proto: "tcp", Addr: strings.TrimPrefix(addr, addr[:6])}
		if h, p, err := net.SplitHostPort(u.Addr); err == nil {
			u.Addr = h
			if n, err := strconv.Atoi(p); err == nil {
				u.Port = n
			}
		}
		return u, true
	default:
		u := DNSUp{Proto: "udp", Addr: addr}
		if h, p, err := net.SplitHostPort(addr); err == nil {
			u.Addr = h
			if n, err := strconv.Atoi(p); err == nil {
				u.Port = n
			}
		}
		return u, true
	}
}

func cleanUps(in []DNSUp) []DNSUp {
	out := make([]DNSUp, 0, len(in))
	seen := map[string]bool{}
	for _, u := range in {
		u.Addr = strings.TrimSpace(u.Addr)
		if u.Addr == "" {
			continue
		}
		switch strings.ToLower(u.Proto) {
		case "udp", "tcp", "doh", "dot":
			u.Proto = strings.ToLower(u.Proto)
		case "":
			u.Proto = "udp"
		default:
			u.Proto = "udp"
		}
		key := u.Proto + "|" + u.Addr + "|" + strconv.Itoa(u.Port)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, u)
	}
	return out
}

func cleanDNSDomains(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, v := range in {
		for _, one := range strings.FieldsFunc(v, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\n' || r == '\r' || r == '\t' || r == ';'
		}) {
			d := strings.ToLower(strings.TrimSpace(one))
			d = strings.TrimPrefix(d, ".") // 去掉前导点
			if d == "" || seen[d] {
				continue
			}
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// PlainDirectIPs 返回直连上游里的裸 IP（给 default-nameserver 用）。
func (d DNS) PlainDirectIPs() []string {
	out := make([]string, 0, len(d.DirUps))
	for _, u := range d.DirUps {
		if ip := u.PlainIP(); ip != "" {
			out = append(out, ip)
		}
	}
	return out
}

// DirURLs / ProxyURLs 给内核用的上游字符串列表。
func (d DNS) DirURLs() []string {
	out := make([]string, 0, len(d.DirUps))
	for _, u := range d.DirUps {
		out = append(out, u.URL())
	}
	return out
}

// ProxyURLs 见 DirURLs。
func (d DNS) ProxyURLs() []string {
	out := make([]string, 0, len(d.ProxyUps))
	for _, u := range d.ProxyUps {
		out = append(out, u.URL())
	}
	return out
}

// NewFilterID 给面板新建名单时生成 ID。
func NewFilterID() string { return newID() }
