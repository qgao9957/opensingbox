package core

// DNS 配置生成：把「设置 → DNS」里的上游列表、指定域名规则、重写、过滤名单
// 编成两个内核各自认识的写法。
//
//	mihomo   dns: 段 + hosts: + rule-providers:
//	sing-box dns.servers / dns.rules + 过滤名单走 route 的 rule_set
//
// 两个内核都支持的：上游、指定域名、过滤名单、域名→固定 IP 重写、FakeIP。
// sing-box 侧域名→域名的 CNAME 改写没有对应能力（没有 rewrite 动作），
// 通配（*.x）→固定 IP 也不行：predefined 应答里的名字是写死的，和查询名对不上。

import (
	"net"
	"path/filepath"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// mihomoDNS 生成 mihomo 的 dns 段。
func mihomoDNS(s *store.Settings, lists store.Lists) omap {
	d := s.DNS
	policy := omap{}

	// 1) 指定域名 DNS 规则排最前：这些域名必须按用户指定的上游解析
	if d.RulesOn {
		for _, r := range d.Rules {
			if !r.On || len(r.Values) == 0 {
				continue
			}
			ups := make([]any, 0, len(r.Ups))
			for _, u := range r.Ups {
				ups = append(ups, u.URL())
			}
			switch r.Match {
			case "domain":
				for _, v := range r.Values {
					policy = append(policy, kv(v, ups))
				}
			case "keyword":
				// mihomo 的 nameserver-policy 不认关键字，退成后缀匹配
				for _, v := range r.Values {
					policy = append(policy, kv("+."+v, ups))
				}
			default:
				// 后缀模式：通配 + 精确各写一条，避免只写通配时裸域名漏掉
				for _, v := range r.Values {
					policy = append(policy, kv("+."+v, ups), kv(v, ups))
				}
			}
		}
	}

	// 2) 名单里的域名用对应 DNS 解析，排在 geosite:cn 之前
	if len(lists.DirectDomains) > 0 {
		policy = append(policy, kv(domainPolicyKey(lists.DirectDomains), toAny(d.DirURLs())))
	}
	if len(lists.ProxyDomains) > 0 {
		policy = append(policy, kv(domainPolicyKey(lists.ProxyDomains), toAny(d.ProxyURLs())))
	}
	policy = append(policy, kv("geosite:cn", toAny(d.DirURLs())))
	for _, suf := range []string{"+.lan", "+.local", "+.home.arpa", "+.arpa", "+.internal"} {
		policy = append(policy, kv(suf, toAny(d.DirURLs())))
	}

	defaultNS := d.PlainDirectIPs()
	if len(defaultNS) == 0 {
		// 直连侧全是 DoH/DoT 时内核没法启动解析链，兜一个公共 DNS
		defaultNS = []string{"223.5.5.5"}
	}

	block := omap{
		kv("enable", true),
		kv("ipv6", false),
		kv("respect-rules", true),
		kv("default-nameserver", toAny(defaultNS)),
		kv("nameserver", toAny(d.ProxyURLs())),
		kv("proxy-server-nameserver", toAny(d.DirURLs())),
		kv("nameserver-policy", policy),
	}
	if d.FakeIP {
		block = append(block,
			kv("enhanced-mode", "fake-ip"),
			kv("fake-ip-range", fakeIPRange(d.FakeCIDR)),
		)
		if len(d.Allow) > 0 {
			// 放行域名：这些域名不走 fake-ip，直接拿真实地址
			block = append(block, kv("fake-ip-filter", toAny(d.Allow)))
		}
	} else {
		block = append(block, kv("enhanced-mode", "redir-host"))
	}
	// 劫持 / 监听 53：mihomo 的 dns.listen 就是「自己开一个 DNS 端口」
	if d.Hijack || d.Listen53 {
		// 开了解析流水采集时，内核只监听回环，公网端口交给面板中继：
		// mihomo 本身不输出逐条解析日志，只有这样才拿得到真实的查询流水。
		if d.Capture {
			block = append(block, kv("listen", "127.0.0.1:"+itoa(d.CorePort())))
		} else {
			block = append(block, kv("listen", "0.0.0.0:"+itoa(d.Port)))
		}
	}
	return block
}

// mihomoHosts 把 DNS 重写编成 hosts: 段。
// IP 重写直接给地址；域名重写给目标域名（mihomo 支持 hosts 里写另一个域名，按别名解析）。
func mihomoHosts(s *store.Settings) omap {
	d := s.DNS
	if !d.RewritesOn || len(d.Rewrites) == 0 {
		return nil
	}
	hosts := omap{}
	n := 0
	for _, w := range d.Rewrites {
		if !w.On {
			continue
		}
		hosts = append(hosts, kv(w.From, w.To))
		n++
	}
	if n == 0 {
		return nil
	}
	return hosts
}

// mihomoRuleProviders 给启用的过滤名单建 rule-providers。
func mihomoRuleProviders(s *store.Settings) omap {
	d := s.DNS
	if !d.FilterOn {
		return nil
	}
	out := omap{}
	n := 0
	for _, f := range d.Filters {
		if !f.On {
			continue
		}
		out = append(out, kv(filterTag(f.ID), omap{
			kv("type", "http"),
			kv("behavior", "domain"),
			kv("format", "text"),
			kv("url", f.URL),
			kv("path", "./dns/"+filterTag(f.ID)+".txt"),
			kv("interval", 86400),
		}))
		n++
	}
	if n == 0 {
		return nil
	}
	return out
}

// filterRejectRules 生成前置的拒绝规则（广告 / 追踪名单）。
func filterRejectRules(s *store.Settings) []string {
	d := s.DNS
	if !d.FilterOn {
		return nil
	}
	out := []string{}
	for _, f := range d.Filters {
		if f.On {
			out = append(out, "RULE-SET,"+filterTag(f.ID)+",REJECT")
		}
	}
	return out
}

// filterAllowRules 生成放行规则：命中放行域名的走直连，不被名单挡住。
func filterAllowRules(s *store.Settings) []string {
	d := s.DNS
	if !d.FilterOn || len(d.Allow) == 0 {
		return nil
	}
	out := make([]string, 0, len(d.Allow))
	for _, v := range d.Allow {
		out = append(out, "DOMAIN-SUFFIX,"+v+",DIRECT")
	}
	return out
}

func filterTag(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		id = "list"
	}
	return "flt-" + id
}

// singboxDNS 生成 sing-box 的 dns 段：上游按列表展开，指定域名规则变成 dns.rules。
func singboxDNS(s *store.Settings, lists store.Lists, proxyDetour string) map[string]any {
	d := s.DNS
	// 先按上游列表建好 tag，最后只把规则真正引用到的服务器写进配置：
	// sing-box 对没被引用的 DNS 服务器会报"未被使用"，不能一股脑全塞。
	all := []map[string]any{}
	dirTags := []string{}
	for i, u := range d.DirUps {
		tag := "dns-direct"
		if i > 0 {
			tag = "dns-direct-" + itoa(i+1)
		}
		all = append(all, dnsServer(tag, u.URL(), "direct"))
		dirTags = append(dirTags, tag)
	}
	proxyTags := []string{}
	for i, u := range d.ProxyUps {
		tag := "dns-proxy"
		if i > 0 {
			tag = "dns-proxy-" + itoa(i+1)
		}
		all = append(all, dnsServer(tag, u.URL(), proxyDetour))
		proxyTags = append(proxyTags, tag)
	}
	if len(dirTags) == 0 {
		all = append(all, dnsServer("dns-direct", "223.5.5.5:53", "direct"))
		dirTags = []string{"dns-direct"}
	}
	if len(proxyTags) == 0 {
		all = append(all, dnsServer("dns-proxy", "https://1.1.1.1/dns-query", proxyDetour))
		proxyTags = []string{"dns-proxy"}
	}

	fakeTag := ""
	if d.FakeIP {
		fake := map[string]any{"tag": "dns-fakeip", "type": "fakeip", "inet4_range": fakeIPRange(d.FakeCIDR)}
		all = append(all, fake)
		fakeTag = "dns-fakeip"
	}

	rules := []any{}
	// 重写：固定 IP 用 predefined 直接给出应答（sing-box 没有 hosts 段，也没有 rewrite 动作）
	if d.RewritesOn {
		for _, rw := range d.Rewrites {
			if !rw.On || strings.TrimSpace(rw.From) == "" || rw.Mode != "ip" {
				continue
			}
			from := strings.TrimSpace(rw.From)
			if strings.HasPrefix(from, "*.") {
				// 通配改写成固定 IP：predefined 的应答名是写死的，对不上子域名，跳过
				continue
			}
			to := strings.TrimSpace(rw.To)
			if net.ParseIP(to) == nil {
				continue
			}
			typ := "A"
			if strings.Contains(to, ":") {
				typ = "AAAA"
			}
			rules = append(rules, map[string]any{
				"domain": []string{from},
				"action": "predefined",
				"answer": []string{from + ". 60 IN " + typ + " " + to},
			})
		}
	}

	// 指定域名规则优先
	if d.RulesOn {
		for _, r := range d.Rules {
			if !r.On || len(r.Values) == 0 {
				continue
			}
			// sing-box 侧按列表里的第一条上游取服务器 tag
			tag := dirTags[0]
			if len(r.Ups) > 0 {
				for i, u := range d.DirUps {
					if u.URL() == r.Ups[0].URL() {
						tag = dirTags[i]
						break
					}
				}
				for i, u := range d.ProxyUps {
					if u.URL() == r.Ups[0].URL() {
						tag = proxyTags[i]
						break
					}
				}
			}
			rule := map[string]any{"server": tag}
			switch r.Match {
			case "domain":
				rule["domain"] = r.Values
			case "keyword":
				rule["domain_keyword"] = r.Values
			default:
				rule["domain_suffix"] = r.Values
			}
			rules = append(rules, rule)
		}
	}
	if len(lists.DirectDomains) > 0 {
		rules = append(rules, map[string]any{"domain_suffix": lists.DirectDomains, "server": dirTags[0]})
	}
	if len(lists.ProxyDomains) > 0 {
		rules = append(rules, map[string]any{"domain_suffix": lists.ProxyDomains, "server": proxyTags[0]})
	}
	rules = append(rules, map[string]any{"rule_set": []string{"geosite-cn"}, "server": dirTags[0]})
	rules = append(rules, map[string]any{
		"domain_suffix": []string{"lan", "local", "home.arpa", "arpa", "internal"},
		"server":        dirTags[0],
	})
	// 放行域名：这些域名不走 FakeIP，直接给真实地址
	if d.FakeIP && len(d.Allow) > 0 {
		rules = append(rules, map[string]any{"domain_suffix": d.Allow, "server": dirTags[0]})
	}
	if fakeTag != "" {
		// A/AAAA 交给 FakeIP，其余类型（TXT/MX 等）走 final
		rules = append(rules, map[string]any{"query_type": []string{"A", "AAAA"}, "server": fakeTag})
	}

	final := proxyTags[0]
	if store.NormalizeMode(s.Mode) == store.ModeDirect {
		final = dirTags[0]
	}
	used := map[string]bool{final: true}
	for _, r := range rules {
		if m, ok := r.(map[string]any); ok {
			if v, has := m["server"]; has {
				if tag, ok2 := v.(string); ok2 {
					used[tag] = true
				}
			}
		}
	}
	servers := []any{}
	for _, srv := range all {
		if tag, ok := srv["tag"].(string); ok && used[tag] {
			servers = append(servers, srv)
		}
	}
	return map[string]any{
		"servers": servers,
		"rules":   rules,
		"final":   final,
	}
}

// singboxFilterRuleSets 把启用的过滤名单变成本地 rule_set（面板负责下载到 data/dns/）。
func singboxFilterRuleSets(s *store.Settings) []any {
	d := s.DNS
	if !d.FilterOn {
		return nil
	}
	out := []any{}
	for _, f := range d.Filters {
		if !f.On {
			continue
		}
		out = append(out, map[string]any{
			"tag":    filterTag(f.ID),
			"type":   "local",
			"format": "source",
			"path":   filterSourcePath(f.ID),
		})
	}
	return out
}

// ---------- 小工具 ----------

func toAny(in []string) []any {
	out := make([]any, 0, len(in))
	for _, v := range in {
		out = append(out, v)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// fakeIPRange 把 198.18.0.0/16 这类网段转成 mihomo 认的 198.18.0.1/16 形式。
func fakeIPRange(cidr string) string {
	c := strings.TrimSpace(cidr)
	if c == "" {
		return "198.18.0.1/16"
	}
	ip, ipnet, err := net.ParseCIDR(c)
	if err != nil {
		return "198.18.0.1/16"
	}
	ones, _ := ipnet.Mask.Size()
	if ones <= 0 || ones > 32 {
		return "198.18.0.1/16"
	}
	// 用网段里第一个可用地址，mihomo 要求是主机地址
	first := ip.To4()
	if first == nil {
		return "198.18.0.1/16"
	}
	first[3]++
	return first.String() + "/" + itoa(ones)
}

// filterTags 返回所有已启用过滤名单的规则集标签，供路由侧直接 reject。
func filterTags(s *store.Settings) []string {
	if s == nil || !s.DNS.FilterOn {
		return nil
	}
	out := []string{}
	for _, f := range s.DNS.Filters {
		if f.On && f.URL != "" {
			out = append(out, filterTag(f.ID))
		}
	}
	return out
}

// filterPath 返回名单文件的绝对路径。
// 内核的相对路径按「启动工作目录」解析，sing-box 与 mihomo 的 cwd 不一定相同，
// 统一写绝对路径最稳（面板下载时也写到同一个位置）。
func filterPath(id string) string {
	return filepath.Join(store.DataDir(), "dns", filterTag(id)+".txt")
}

// filterSourcePath 返回 sing-box 用的 source 格式规则集路径。
// sing-box 的 local rule-set 只认自己的 source(JSON)/binary 格式，不认纯域名文本，
// 所以面板下载名单时同时写一份 .json 给它，mihomo 那边直接读原始网址。
func filterSourcePath(id string) string {
	return filepath.Join(store.DataDir(), "dns", filterTag(id)+".json")
}
