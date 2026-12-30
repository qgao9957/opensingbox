// Package sub 把订阅内容（分享链接列表）解析成出站节点。
//
// 支持：ss / vmess / vless / trojan / hysteria2 / tuic / naive 的常见分享链接
// （naive 另外认 http2:// 这个别名，等价于 naive+https://），
// 以及 Clash / mihomo 的 YAML 订阅和 sing-box 的 JSON 订阅。
// 订阅既可以是明文的多行链接，也可以是整段 base64（机场常见做法）。
//
// 注意 naive 要按内核分别判定：sing-box 需要带 with_naive_outbound 的构建（glibc 包还要 libcronet.so 同目录，
// musl 静态包已把 cronet 编进二进制），mihomo 需要 1.19.36+；满足不了的节点会被标记并跳过，避免内核起不来。
package sub

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// Result 是一次解析的结果。
type Result struct {
	Nodes   []store.Node
	Errs    []string
	Skipped int
}

// Decode 处理订阅原文：整段 base64 时先解码。
func Decode(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		return raw
	}
	if b, ok := decodeB64(raw); ok {
		if s := string(b); strings.Contains(s, "://") {
			return s
		}
	}
	return raw
}

func decodeB64(s string) ([]byte, bool) {
	s = strings.TrimSpace(s)
	s = strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(s)
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(s); err == nil {
			return b, true
		}
	}
	return nil, false
}

// Parse 解析订阅正文。
// 依次尝试：Clash / mihomo 的 YAML、sing-box 的 JSON、分享链接列表（明文或整段 base64）。
func Parse(raw string) *Result {
	body := Decode(raw)
	if isClash(body) {
		return parseClash(body)
	}
	if isSingBoxJSON(body) {
		return parseSingBox(body)
	}
	res := &Result{}
	seen := map[string]int{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		node, err := parseLink(line)
		if err != nil {
			res.Skipped++
			if len(res.Errs) < 8 {
				res.Errs = append(res.Errs, err.Error())
			}
			continue
		}
		appendNode(res, seen, node)
	}
	return res
}

func parseLink(link string) (store.Node, error) {
	i := strings.Index(link, "://")
	if i <= 0 {
		return store.Node{}, fmt.Errorf("不是可识别的分享链接")
	}
	scheme := strings.ToLower(link[:i])
	switch scheme {
	case "ss":
		return parseSS(link)
	case "vmess":
		return parseVmess(link)
	case "vless":
		return parseVless(link)
	case "trojan", "trojan-go":
		return parseTrojan(link)
	case "hysteria2", "hy2":
		return parseHysteria2(link)
	case "tuic":
		return parseTUIC(link)
	case "anytls":
		return parseAnytls(link)
	case "naive", "naive+https", "naive+quic", "naivehttps", "http2":
		// http2:// 是 naiveproxy 分享链接的别名（naive over HTTP/2 + TLS），和 naive+https 等价
		return parseNaive(link, scheme)
	default:
		return store.Node{}, fmt.Errorf("暂不支持的协议 %s", scheme)
	}
}

// splitLink 拆出 用户信息 / 主机端口 / 名称 / 查询参数。
func splitLink(link, scheme string) (user, hostport, name string, q url.Values, err error) {
	rest := link[len(scheme+"://"):]
	if i := strings.Index(rest, "#"); i >= 0 {
		name = rest[i+1:]
		if n, e := url.PathUnescape(name); e == nil {
			name = n
		}
		rest = rest[:i]
	}
	if i := strings.Index(rest, "?"); i >= 0 {
		if q, err = url.ParseQuery(rest[i+1:]); err != nil {
			q = url.Values{}
		}
		rest = rest[:i]
	} else {
		q = url.Values{}
	}
	rest = strings.TrimSuffix(rest, "/")
	if i := strings.LastIndex(rest, "@"); i >= 0 {
		user, hostport = rest[:i], rest[i+1:]
	} else {
		hostport = rest
	}
	if hostport == "" {
		err = fmt.Errorf("%s 链接缺少服务器地址", scheme)
	}
	return
}

func splitHostPort(hostport string) (string, int, error) {
	host, portStr, err := net.SplitHostPort(hostport)
	if err != nil {
		// 容错：没有端口时给默认端口由调用方处理
		if strings.Count(hostport, ":") == 1 {
			parts := strings.SplitN(hostport, ":", 2)
			p, e := strconv.Atoi(parts[1])
			if e != nil {
				return "", 0, fmt.Errorf("端口无效: %s", hostport)
			}
			return strings.Trim(parts[0], "[]"), p, nil
		}
		return "", 0, fmt.Errorf("地址无效: %s", hostport)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return "", 0, fmt.Errorf("端口无效: %s", hostport)
	}
	return strings.Trim(host, "[]"), port, nil
}

func firstName(name, host string, port int) string {
	if name = strings.TrimSpace(name); name != "" {
		return name
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func parseSS(link string) (store.Node, error) {
	body := strings.TrimPrefix(link, "ss://")
	main := body
	name := ""
	if i := strings.Index(main, "#"); i >= 0 {
		if n, err := url.PathUnescape(main[i+1:]); err == nil {
			name = n
		} else {
			name = main[i+1:]
		}
		main = main[:i]
	}
	q := url.Values{}
	if i := strings.Index(main, "?"); i >= 0 {
		q, _ = url.ParseQuery(main[i+1:])
		main = main[:i]
	}
	var method, password, hostport string
	if i := strings.LastIndex(main, "@"); i >= 0 {
		cred := main[:i]
		hostport = main[i+1:]
		if b, ok := decodeB64(cred); ok && strings.Contains(string(b), ":") {
			cred = string(b)
		}
		parts := strings.SplitN(cred, ":", 2)
		if len(parts) != 2 {
			return store.Node{}, fmt.Errorf("ss 链接凭证无效")
		}
		method, password = parts[0], parts[1]
	} else {
		b, ok := decodeB64(main)
		if !ok {
			return store.Node{}, fmt.Errorf("ss 链接无法解码")
		}
		s := string(b)
		at := strings.LastIndex(s, "@")
		if at < 0 {
			return store.Node{}, fmt.Errorf("ss 链接格式不正确")
		}
		cred, hostport2 := s[:at], s[at+1:]
		hostport = hostport2
		parts := strings.SplitN(cred, ":", 2)
		if len(parts) != 2 {
			return store.Node{}, fmt.Errorf("ss 链接凭证无效")
		}
		method, password = parts[0], parts[1]
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	out := map[string]any{
		"type":        "shadowsocks",
		"server":      host,
		"server_port": port,
		"method":      method,
		"password":    password,
	}
	if plugin := q.Get("plugin"); plugin != "" {
		fields := strings.Split(plugin, ";")
		switch fields[0] {
		case "obfs-local", "simple-obfs":
			opts := map[string]string{}
			for _, f := range fields[1:] {
				if kv := strings.SplitN(f, "=", 2); len(kv) == 2 {
					opts[kv[0]] = kv[1]
				}
			}
			out["plugin"] = "obfs-local"
			out["plugin_opts"] = "obfs=" + opts["obfs"] + ";obfs-host=" + opts["obfs-host"]
		case "v2ray-plugin":
			out["plugin"] = "v2ray-plugin"
			out["plugin_opts"] = strings.Join(fields[1:], ";")
		}
	}
	return store.Node{Tag: firstName(name, host, port), Type: "shadowsocks", Server: host, Outbound: out}, nil
}

type vmessJSON struct {
	PS   string `json:"ps"`
	Add  string `json:"add"`
	Port any    `json:"port"`
	ID   string `json:"id"`
	Aid  any    `json:"aid"`
	Scy  string `json:"scy"`
	Net  string `json:"net"`
	Type string `json:"type"`
	Host string `json:"host"`
	Path string `json:"path"`
	TLS  string `json:"tls"`
	SNI  string `json:"sni"`
	ALPN string `json:"alpn"`
	FP   string `json:"fp"`
}

func toInt(v any, def int) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(t); err == nil {
			return n
		}
	}
	return def
}

func parseVmess(link string) (store.Node, error) {
	b, ok := decodeB64(strings.TrimPrefix(link, "vmess://"))
	if !ok {
		return store.Node{}, fmt.Errorf("vmess 链接无法解码")
	}
	var v vmessJSON
	if err := json.Unmarshal(b, &v); err != nil {
		return store.Node{}, fmt.Errorf("vmess 配置解析失败")
	}
	if v.Add == "" || v.ID == "" {
		return store.Node{}, fmt.Errorf("vmess 缺少地址或 UUID")
	}
	port := toInt(v.Port, 0)
	if port <= 0 {
		return store.Node{}, fmt.Errorf("vmess 端口无效")
	}
	out := map[string]any{
		"type":        "vmess",
		"server":      v.Add,
		"server_port": port,
		"uuid":        v.ID,
		"security":    orDefault(v.Scy, "auto"),
		"alter_id":    toInt(v.Aid, 0),
	}
	if t := transport(v.Net, v.Path, v.Host, v.Type); t != nil {
		out["transport"] = t
	}
	if strings.EqualFold(v.TLS, "tls") {
		out["tls"] = tlsBlock(orDefault(v.SNI, v.Host), v.FP, v.ALPN, false)
	}
	return store.Node{Tag: firstName(v.PS, v.Add, port), Type: "vmess", Server: v.Add, Outbound: out}, nil
}

func parseVless(link string) (store.Node, error) {
	user, hostport, name, q, err := splitLink(link, "vless")
	if err != nil {
		return store.Node{}, err
	}
	uuid := user
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	if uuid == "" {
		return store.Node{}, fmt.Errorf("vless 缺少 UUID")
	}
	out := map[string]any{
		"type":        "vless",
		"server":      host,
		"server_port": port,
		"uuid":        uuid,
	}
	if flow := q.Get("flow"); flow != "" {
		out["flow"] = flow
	}
	switch strings.ToLower(q.Get("security")) {
	case "tls":
		out["tls"] = tlsBlock(orDefault(q.Get("sni"), q.Get("host")), q.Get("fp"), q.Get("alpn"), isTrue(q.Get("allowInsecure")))
	case "reality":
		tls := tlsBlock(orDefault(q.Get("sni"), q.Get("host")), q.Get("fp"), q.Get("alpn"), false)
		tls["reality"] = map[string]any{
			"enabled":    true,
			"public_key": q.Get("pbk"),
			"short_id":   q.Get("sid"),
		}
		out["tls"] = tls
	}
	if t := transport(q.Get("type"), q.Get("path"), q.Get("host"), q.Get("headerType")); t != nil {
		out["transport"] = t
	}
	return store.Node{Tag: firstName(name, host, port), Type: "vless", Server: host, Outbound: out}, nil
}

// parseAnytls 解析 anytls://<password>@host:port?sni=..&alpn=..&fp=..&security=reality&pbk=..&sid=..#name
// （sing-box 官方的 anytls URI 规范；带 REALITY 时 server_name 不自动填成主机名）
func parseAnytls(link string) (store.Node, error) {
	user, hostport, name, q, err := splitLink(link, strings.SplitN(link, "://", 2)[0])
	if err != nil {
		return store.Node{}, err
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	pass := user
	if p, e := url.PathUnescape(pass); e == nil {
		pass = p
	}
	sni := firstNonEmpty(q.Get("sni"), q.Get("peer"))
	pbk := firstNonEmpty(q.Get("pbk"), q.Get("public_key"))
	if pbk == "" {
		sni = orDefault(sni, host)
	}
	tls := tlsBlock(sni, firstNonEmpty(q.Get("fp"), q.Get("fingerprint")), q.Get("alpn"),
		isTrue(q.Get("insecure")) || isTrue(q.Get("allowInsecure")))
	if pbk != "" {
		tls["reality"] = map[string]any{
			"enabled":    true,
			"public_key": pbk,
			"short_id":   firstNonEmpty(q.Get("sid"), q.Get("short_id")),
		}
	}
	out := map[string]any{
		"type":        "anytls",
		"server":      host,
		"server_port": port,
		"password":    pass,
		"tls":         tls,
	}
	return store.Node{Tag: firstName(name, host, port), Type: "anytls", Server: host, Outbound: out}, nil
}

func parseTrojan(link string) (store.Node, error) {
	user, hostport, name, q, err := splitLink(link, strings.SplitN(link, "://", 2)[0])
	if err != nil {
		return store.Node{}, err
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	pass := user
	if p, e := url.PathUnescape(pass); e == nil {
		pass = p
	}
	out := map[string]any{
		"type":        "trojan",
		"server":      host,
		"server_port": port,
		"password":    pass,
		"tls":         tlsBlock(orDefault(q.Get("sni"), q.Get("host")), q.Get("fp"), q.Get("alpn"), isTrue(q.Get("allowInsecure"))),
	}
	if t := transport(q.Get("type"), q.Get("path"), q.Get("host"), ""); t != nil {
		out["transport"] = t
	}
	return store.Node{Tag: firstName(name, host, port), Type: "trojan", Server: host, Outbound: out}, nil
}

func parseHysteria2(link string) (store.Node, error) {
	scheme := strings.SplitN(link, "://", 2)[0]
	user, hostport, name, q, err := splitLink(link, scheme)
	if err != nil {
		return store.Node{}, err
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	pass := user
	if p, e := url.PathUnescape(pass); e == nil {
		pass = p
	}
	tls := map[string]any{
		"enabled":     true,
		"server_name": orDefault(q.Get("sni"), host),
		"insecure":    isTrue(q.Get("insecure")),
	}
	if a := splitComma(q.Get("alpn")); len(a) > 0 {
		tls["alpn"] = a
	}
	out := map[string]any{
		"type":        "hysteria2",
		"server":      host,
		"server_port": port,
		"password":    pass,
		"tls":         tls,
	}
	if obfs := q.Get("obfs"); obfs != "" {
		out["obfs"] = map[string]any{"type": obfs, "password": q.Get("obfs-password")}
	}
	return store.Node{Tag: firstName(name, host, port), Type: "hysteria2", Server: host, Outbound: out}, nil
}

func parseTUIC(link string) (store.Node, error) {
	user, hostport, name, q, err := splitLink(link, "tuic")
	if err != nil {
		return store.Node{}, err
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return store.Node{}, err
	}
	creds := strings.SplitN(user, ":", 2)
	if len(creds) != 2 {
		return store.Node{}, fmt.Errorf("tuic 链接缺少 UUID 或密码")
	}
	tls := map[string]any{
		"enabled":     true,
		"server_name": orDefault(q.Get("sni"), host),
		"insecure":    isTrue(q.Get("allow_insecure")) || isTrue(q.Get("insecure")),
	}
	if a := splitComma(orDefault(q.Get("alpn"), "h3")); len(a) > 0 {
		tls["alpn"] = a
	}
	out := map[string]any{
		"type":               "tuic",
		"server":             host,
		"server_port":        port,
		"uuid":               creds[0],
		"password":           creds[1],
		"congestion_control": orDefault(q.Get("congestion_control"), "bbr"),
		"udp_relay_mode":     orDefault(q.Get("udp_relay_mode"), "native"),
		"tls":                tls,
	}
	return store.Node{Tag: firstName(name, host, port), Type: "tuic", Server: host, Outbound: out}, nil
}

// parseNaive 解析 naive+https:// / naive+quic:// / naive:// 链接。
// 出站结构按 sing-box 的字段命名保存，真正渲染时由 core 转成 mihomo 的 proxy。
func parseNaive(link, scheme string) (store.Node, error) {
	user, hostport, name, q, err := splitLink(link, scheme)
	if err != nil {
		return store.Node{}, err
	}
	// 有的客户端会把 userinfo@host:port 整段（甚至两层）base64 掉：
	//   http2://<base64>?alp=h2%2F1.1&padding=1&peer=host&tfo=0#name
	// 也有只把 userinfo 做 base64 的（ss 那种写法）。
	user, hostport, extra := unpackNaiveAuth(user, hostport)
	for k, vs := range extra {
		if q.Get(k) == "" {
			for _, v := range vs {
				q.Add(k, v)
			}
		}
	}

	host, port, err := splitHostPort(hostport)
	if err != nil {
		// naive 默认走 443，链接里省掉端口时按 443 处理
		if h := strings.TrimSpace(hostport); h != "" && !strings.Contains(h, ":") {
			host, port, err = h, 443, nil
		} else {
			return store.Node{}, fmt.Errorf("%s 链接地址段无法解析：%s", scheme, hostport)
		}
	}

	username, password := "", ""
	if creds := strings.SplitN(user, ":", 2); len(creds) == 2 && creds[0] != "" {
		username, password = creds[0], creds[1]
	}
	if username == "" {
		// 少数订阅把账号直接放进查询参数
		username, password = q.Get("username"), q.Get("password")
	}
	if username == "" {
		return store.Node{}, fmt.Errorf("%s 链接缺少用户名或密码（naive 必须要账号密码）", scheme)
	}
	if v, e := url.PathUnescape(username); e == nil {
		username = v
	}
	if v, e := url.PathUnescape(password); e == nil {
		password = v
	}

	tls := map[string]any{
		"enabled":     true,
		"server_name": firstNonEmpty(q.Get("sni"), q.Get("servername"), q.Get("peer"), host),
		"insecure":    isTrue(q.Get("insecure")) || isTrue(q.Get("allowInsecure")) || isTrue(q.Get("allow_insecure")),
	}
	if alpn := naiveALPN(firstNonEmpty(q.Get("alpn"), q.Get("alp"))); len(alpn) > 0 {
		tls["alpn"] = alpn
	}
	out := map[string]any{
		"type":        "naive",
		"server":      host,
		"server_port": port,
		"username":    username,
		"password":    password,
		"tls":         tls,
	}
	return store.Node{Tag: firstName(name, host, port), Type: "naive", Server: host, Outbound: out}, nil
}

// unpackNaiveAuth 处理 naive 链接里被 base64 过的账号段，兼容三种写法：
//
//	http2://<base64(user:pass@host:port)>?padding=1&peer=host&tfo=0#name
//	http2://<两层 base64>#name
//	http2://<base64(user:pass)>@host:port#name
//
// 解出来的查询串会一并带回（有的客户端把它一起编进了 base64）。
func unpackNaiveAuth(user, hostport string) (string, string, url.Values) {
	var extra url.Values
	for i := 0; i < 3; i++ {
		if strings.Contains(hostport, "@") {
			if user == "" {
				j := strings.LastIndex(hostport, "@")
				user, hostport = hostport[:j], hostport[j+1:]
			}
			break
		}
		dec, ok := b64Plain(hostport)
		if !ok {
			break
		}
		if k := strings.Index(dec, "://"); k >= 0 {
			dec = dec[k+3:]
		}
		if k := strings.Index(dec, "?"); k >= 0 {
			if v, e := url.ParseQuery(dec[k+1:]); e == nil && extra == nil {
				extra = v
			}
			dec = dec[:k]
		}
		if j := strings.LastIndex(dec, "@"); j >= 0 {
			user, hostport = dec[:j], dec[j+1:]
			break
		}
		if !isB64Token(dec) {
			break
		}
		hostport = dec
	}
	if k := strings.Index(hostport, "?"); k >= 0 {
		hostport = hostport[:k]
	}
	if user != "" && !strings.Contains(user, ":") {
		if dec, ok := b64Plain(user); ok && strings.Contains(dec, ":") {
			user = dec
		}
	}
	return user, hostport, extra
}

// b64Plain 解码 base64（标准 / URL 安全、带不带填充都试），只有解出可打印 ASCII 才算数。
func b64Plain(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}
	b, ok := decodeB64(s)
	if !ok {
		return "", false
	}
	for _, r := range string(b) {
		if r < 32 || r > 126 {
			return "", false
		}
	}
	return string(b), true
}

// isB64Token 判断字符串是否像 base64 文本（用来决定要不要再解一层）。
func isB64Token(s string) bool {
	if len(s) < 8 || len(s)%4 == 1 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '+', r == '/', r == '=', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// naiveALPN 解析 alpn 参数，兼容 "h2,http/1.1"、"h2/1.1"、"<h2/1.1" 这些写法。
func naiveALPN(v string) []string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "<")
	if v == "" {
		return nil
	}
	out := make([]string, 0, 2)
	for _, p := range strings.FieldsFunc(v, func(r rune) bool {
		switch r {
		case ',', '/', ';', ' ', '|':
			return true
		}
		return false
	}) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		switch strings.ToLower(p) {
		case "h2":
			out = append(out, "h2")
		case "1", "1.1", "http":
			out = append(out, "http/1.1")
		default:
			if strings.Contains(p, "/") {
				out = append(out, strings.ToLower(p))
			}
		}
	}
	return out
}

// transport 把 net 类型转成 sing-box 的 transport 对象。
func transport(kind, path, host, headerType string) map[string]any {
	switch strings.ToLower(kind) {
	case "ws", "websocket":
		t := map[string]any{"type": "ws", "path": orDefault(path, "/")}
		if host != "" {
			t["headers"] = map[string]any{"Host": host}
		}
		return t
	case "grpc":
		return map[string]any{"type": "grpc", "service_name": strings.TrimPrefix(path, "/")}
	case "http", "h2":
		t := map[string]any{"type": "http", "path": orDefault(path, "/")}
		if host != "" {
			t["host"] = splitComma(host)
		}
		return t
	case "httpupgrade":
		t := map[string]any{"type": "httpupgrade", "path": orDefault(path, "/")}
		if host != "" {
			t["host"] = host
		}
		return t
	case "tcp":
		if strings.EqualFold(headerType, "http") {
			return map[string]any{"type": "http", "path": orDefault(path, "/")}
		}
	}
	return nil
}

func tlsBlock(sni, fp, alpn string, insecure bool) map[string]any {
	t := map[string]any{
		"enabled":     true,
		"server_name": sni,
		"insecure":    insecure,
	}
	if a := splitComma(alpn); len(a) > 0 {
		t["alpn"] = a
	}
	if fp != "" {
		t["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
	}
	return t
}

func splitComma(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func isTrue(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
