package panel

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ---------- 新版面板：DNS ----------

// dnsFilterDir 返回过滤名单落盘目录（内核配置里写的是相对 data 的 ./dns/）。
func dnsFilterDir() string { return filepath.Join(store.DataDir(), "dns") }

// dnsFilterPath 返回某个名单的本地文件路径。
func dnsFilterPath(id string) string { return filepath.Join(dnsFilterDir(), "flt-"+id+".txt") }

// dnsFilterSourcePath 是给 sing-box 用的 source 格式规则集（JSON）。
func dnsFilterSourcePath(id string) string {
	return filepath.Join(dnsFilterDir(), "flt-"+id+".json")
}

// handleV2DNS 是 DNS 页的唯一入口：GET 读配置，PUT 存配置，POST 跑动作。
func (sv *Server) handleV2DNS(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	switch r.Method {
	case http.MethodGet:
		d := s.DNS
		out := map[string]any{
			"dns":   d,
			"core":  s.Core,
			"dir":   d.DirURLs(),
			"proxy": d.ProxyURLs(),
			"files": dnsFilterFiles(d),
			"now":   time.Now().Format("2006-01-02T15:04:05Z07:00"),
		}
		writeJSON(w, 200, out)
	case http.MethodPut, http.MethodPost:
		var body struct {
			DNS   json.RawMessage `json:"dns"`
			Apply bool            `json:"apply"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
			return
		}
		next := s.DNS
		if len(body.DNS) > 0 {
			if err := json.Unmarshal(body.DNS, &next); err != nil {
				writeJSON(w, 400, map[string]any{"error": "DNS 设置格式错误"})
				return
			}
		}
		next.Normalize()
		s.DNS = next
		if err := s.Save(); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		sv.audit(r, store.AuditConfig, "修改 DNS 设置", "", true)
		resp := map[string]any{"ok": true, "dns": s.DNS}
		if body.Apply {
			// DNS 端口/采集开关可能变了，中继要跟着重启
			StartDNSRelay()
			// 中继起不来时会把采集开关自动关掉并回写设置，这里要重新读一遍，
			// 否则 applyCore 会拿旧缓存把「交还内核」的配置又改回 127.0.0.1
			_ = sv.reload()
			s = sv.settings()
			resp["dns"] = s.DNS
			if err := sv.applyCore(); err != nil {
				// 配置已经存下来了，只是内核没重启成功（容器里没有服务管理会走到这）
				resp["ok"] = true
				resp["warn"] = "设置已保存，内核重载失败：" + err.Error()
			}
		}
		writeJSON(w, 200, resp)
	default:
		writeJSON(w, 405, map[string]any{"error": "方法不允许"})
	}
}

// handleV2DNSAction 处理 DNS 页上的小动作：测试上游、抓名单、预览名单、查解析记录。
func (sv *Server) handleV2DNSAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]any{"error": "方法不允许"})
		return
	}
	var body struct {
		Action string `json:"action"`
		ID     string `json:"id"`
		URL    string `json:"url"`
		Name   string `json:"name"`
		Limit  int    `json:"limit"`
		Up     struct {
			Proto string `json:"proto"`
			Addr  string `json:"addr"`
			Port  int    `json:"port"`
		} `json:"up"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	s := sv.settings()
	switch body.Action {
	case "up_test":
		up := store.DNSUp{Proto: body.Up.Proto, Addr: body.Up.Addr, Port: body.Up.Port}
		ip, ms, err := dnsProbe(up)
		if err != nil {
			writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "ip": ip, "ms": ms})
	case "filter_fetch":
		f, err := refreshDNSFilter(s, body.ID, body.URL, body.Name)
		if err != nil {
			writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "filter": f})
	case "filter_preview":
		lines, err := previewDNSFilter(body.ID, body.Limit)
		if err != nil {
			writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "lines": lines})
	case "filter_files":
		writeJSON(w, 200, map[string]any{"ok": true, "files": dnsFilterFiles(s.DNS)})
	case "query_log":
		// 内核只在 info 及以上级别输出日志，不产生逐条解析流水；
		// 这里如实返回空集，前端据此显示"当前内核日志不采集解析流水"。
		writeJSON(w, 200, map[string]any{
			"ok":    true,
			"items": []any{},
			"note":  "内核日志不输出逐条 DNS 查询记录，需要完整流水请在 mihomo 打开 debug 级别",
		})
	default:
		writeJSON(w, 400, map[string]any{"error": "未知动作"})
	}
}

// dnsFilterFiles 汇总已经在本地落盘的名单文件信息。
func dnsFilterFiles(d store.DNS) map[string]any {
	out := map[string]any{}
	for _, f := range d.Filters {
		path := dnsFilterPath(f.ID)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		out[f.ID] = map[string]any{
			"size":    info.Size(),
			"updated": info.ModTime().Format("2006-01-02T15:04:05Z07:00"),
		}
	}
	return out
}

// dnsProbe 用一条真实查询测试上游可用性，返回解析结果与毫秒耗时。
func dnsProbe(up store.DNSUp) (string, int64, error) {
	if strings.TrimSpace(up.Addr) == "" {
		return "", 0, fmt.Errorf("上游地址为空")
	}
	const q = "www.cloudflare.com"
	start := time.Now()
	switch strings.ToLower(up.Proto) {
	case "doh":
		host := dohHost(up)
		url := up.URL()
		if i := strings.Index(url, "?"); i > 0 {
			url = url[:i]
		}
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(dnsWireQuery(q)))
		if err != nil {
			return "", 0, err
		}
		// RFC 8484：POST + application/dns-message 兼容性最好，各家 DoH 都支持
		req.Header.Set("content-type", "application/dns-message")
		req.Header.Set("accept", "application/dns-message")
		resp, err := dohClient(host).Do(req)
		if err != nil {
			return "", 0, err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return "", 0, fmt.Errorf("DoH 返回 %d", resp.StatusCode)
		}
		ips := dnsParseAnswers(raw)
		if len(ips) == 0 {
			return "", 0, fmt.Errorf("没有解析结果")
		}
		return ips[0], time.Since(start).Milliseconds(), nil
	case "dot":
		// DoT 需要完整的 TLS DNS 报文，这里退化成对 853 端口握手，能连上就算通
		host := up.HostPort()
		conn, err := net.DialTimeout("tcp", host, 5*time.Second)
		if err != nil {
			return "", 0, err
		}
		conn.Close()
		return host, time.Since(start).Milliseconds(), nil
	default:
		proto := "udp"
		if strings.EqualFold(up.Proto, "tcp") {
			proto = "tcp"
		}
		r := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: 5 * time.Second}
				return d.DialContext(ctx, proto, up.HostPort())
			},
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ips, err := r.LookupHost(ctx, q)
		if err != nil {
			return "", 0, err
		}
		for _, v := range ips {
			if ip := net.ParseIP(v); ip != nil {
				return ip.String(), time.Since(start).Milliseconds(), nil
			}
		}
		return ips[0], time.Since(start).Milliseconds(), nil
	}
}

// refreshDNSFilter 下载一份名单，落盘成内核能读的纯域名文本，并回写条数与时间。
func refreshDNSFilter(s *store.Settings, id, url, name string) (store.DNSFilter, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return store.DNSFilter{}, fmt.Errorf("名单网址为空")
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return store.DNSFilter{}, fmt.Errorf("只支持 http/https 网址")
	}
	cli := &http.Client{Timeout: 30 * time.Second}
	resp, err := cli.Get(url)
	if err != nil {
		return store.DNSFilter{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return store.DNSFilter{}, fmt.Errorf("下载失败：HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return store.DNSFilter{}, err
	}
	lines := parseFilterList(string(raw))

	idx := -1
	for i, f := range s.DNS.Filters {
		if f.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		id = store.NewFilterID()
		s.DNS.Filters = append(s.DNS.Filters, store.DNSFilter{ID: id, On: true})
		idx = len(s.DNS.Filters) - 1
	}
	if strings.TrimSpace(name) != "" {
		s.DNS.Filters[idx].Name = name
	}
	s.DNS.Filters[idx].URL = url
	s.DNS.Filters[idx].Count = len(lines)
	s.DNS.Filters[idx].Updated = time.Now().Format("2006-01-02T15:04:05Z07:00")
	s.DNS.Filters[idx].Err = ""

	if err := os.MkdirAll(dnsFilterDir(), 0o755); err != nil {
		return s.DNS.Filters[idx], err
	}
	body := strings.Join(lines, "\n")
	if body != "" {
		body += "\n"
	}
	if err := os.WriteFile(dnsFilterPath(id), []byte(body), 0o644); err != nil {
		return s.DNS.Filters[idx], err
	}
	// sing-box 只认自己的 source(JSON) 规则集格式，另存一份给它用
	src, err := json.Marshal(map[string]any{
		"version": 1,
		"rules":   []any{map[string]any{"domain_suffix": lines}},
	})
	if err != nil {
		return s.DNS.Filters[idx], err
	}
	if err := os.WriteFile(dnsFilterSourcePath(id), src, 0o644); err != nil {
		return s.DNS.Filters[idx], err
	}
	if err := s.Save(); err != nil {
		return s.DNS.Filters[idx], err
	}
	return s.DNS.Filters[idx], nil
}

// parseFilterList 把各种写法的规则列表统一成纯域名 / 纯 IP 文本行。
func parseFilterList(raw string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") || strings.HasPrefix(line, "//") {
			continue
		}
		// dnsmasq / hosts / adblock 常见写法都折成裸域名
		if i := strings.Index(line, "#"); i > 0 {
			line = strings.TrimSpace(line[:i])
		}
		fields := strings.Fields(line)
		switch {
		case len(fields) >= 2 && (fields[0] == "address" || strings.Contains(line, "/")):
			if !strings.Contains(line, "/") {
				continue
			}
			for _, seg := range strings.Split(line, "/") {
				seg = strings.TrimSpace(seg)
				if seg == "" || seg == "." || seg == "#" || net.ParseIP(seg) != nil {
					continue
				}
				if strings.Contains(seg, ".") && !seen[seg] {
					seen[seg] = true
					out = append(out, seg)
				}
			}
		case len(fields) == 2 && net.ParseIP(fields[0]) != nil:
			if !seen[fields[1]] {
				seen[fields[1]] = true
				out = append(out, fields[1])
			}
		case strings.HasPrefix(line, "||"):
			host := strings.TrimPrefix(line, "||")
			host = strings.TrimSuffix(host, "^")
			host = strings.TrimSuffix(host, "^$")
			if strings.Contains(host, ".") && !seen[host] {
				seen[host] = true
				out = append(out, host)
			}
		default:
			if net.ParseIP(line) != nil || strings.Contains(line, ".") {
				if !seen[line] {
					seen[line] = true
					out = append(out, line)
				}
			}
		}
	}
	return out
}

// previewDNSFilter 返回本地名单的前若干行，供弹窗预览。
func previewDNSFilter(id string, limit int) ([]string, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	raw, err := os.ReadFile(dnsFilterPath(id))
	if err != nil {
		return nil, fmt.Errorf("还没有下载过这份名单")
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) > limit {
		lines = lines[:limit]
	}
	return lines, nil
}

// dnsPortText 是给前端回显监听端口用的小工具。
func dnsPortText(p int) string { return strconv.Itoa(p) }

// dohSNI 是常见公共 DoH 的 IP → 证书域名对照。
// 直接拿 IP 拼 https://1.1.1.1/dns-query 时 Go 会因证书里没有 IP SAN 而报错，
// 探测时按这张表补 SNI；表里没有的 IP 就只跳过校验（仅探测用，不影响内核配置）。
var dohSNI = map[string]string{
	"1.1.1.1":         "cloudflare-dns.com",
	"1.0.0.1":         "cloudflare-dns.com",
	"8.8.8.8":         "dns.google",
	"8.8.4.4":         "dns.google",
	"9.9.9.9":         "dns.quad9.net",
	"149.112.112.112": "dns.quad9.net",
	"223.5.5.5":       "dns.alidns.com",
	"223.6.6.6":       "dns.alidns.com",
	"119.29.29.29":    "doh.pub",
	"1.12.12.12":      "doh.pub",
}

// dohHost 返回探测时该用的证书域名。
func dohHost(u store.DNSUp) string {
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
	host = strings.Trim(host, "[]")
	if net.ParseIP(host) != nil {
		return dohSNI[host]
	}
	return host
}

// dohClient 给 DoH 探测单独造一个客户端：带得上 SNI 就正常校验，带不上就跳过校验。
func dohClient(sni string) *http.Client {
	// 探测走直连：内核解析 DNS 也是直连出去的，套系统代理会把结果带偏
	tr := &http.Transport{}
	if sni != "" {
		tr.TLSClientConfig = &tls.Config{ServerName: sni}
	} else {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &http.Client{Timeout: 6 * time.Second, Transport: tr}
}

// dnsWireQuery 拼一条 A 记录的查询报文（给 DoH 的 RFC 8484 用）。
func dnsWireQuery(name string) []byte {
	buf := []byte{0x12, 0x34, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	for _, part := range strings.Split(name, ".") {
		if part == "" {
			continue
		}
		buf = append(buf, byte(len(part)))
		buf = append(buf, part...)
	}
	buf = append(buf, 0x00, 0x00, 0x01, 0x00, 0x01)
	return buf
}

// dnsParseAnswers 从响应报文里挑出全部 A / AAAA 记录。
func dnsParseAnswers(raw []byte) []string {
	if len(raw) < 12 {
		return nil
	}
	an := int(raw[6])<<8 | int(raw[7])
	i := 12
	skip := func() bool {
		for i < len(raw) {
			if raw[i] == 0 {
				i++
				return true
			}
			if raw[i]&0xc0 == 0xc0 {
				i += 2
				return true
			}
			i += 1 + int(raw[i])
		}
		return false
	}
	if !skip() {
		return nil
	}
	i += 4 // qtype + qclass
	out := []string{}
	for n := 0; n < an && i+10 <= len(raw); n++ {
		if !skip() {
			break
		}
		if i+10 > len(raw) {
			break
		}
		typ := int(raw[i])<<8 | int(raw[i+1])
		rdlen := int(raw[i+8])<<8 | int(raw[i+9])
		i += 10
		if i+rdlen > len(raw) {
			break
		}
		switch {
		case typ == 1 && rdlen == 4:
			out = append(out, net.IP(raw[i:i+4]).String())
		case typ == 28 && rdlen == 16:
			out = append(out, net.IP(raw[i:i+16]).String())
		}
		i += rdlen
	}
	return out
}
