package sub

// 把内部节点（sing-box 出站结构）反向编成分享链接。
// 对外订阅服务就是靠这个把合并后的节点吐给其它客户端。

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// Export 把节点编成分享链接，顺序与输入一致；字段不全编不出来的会被跳过。
func Export(nodes []store.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		if link := exportOne(n); link != "" {
			out = append(out, link)
		}
	}
	return out
}

// ExportText 生成通用订阅文本：每行一条链接，整体 base64。
// 这是 v2rayN / Shadowrocket / 各类机场客户端默认都认的格式。
func ExportText(nodes []store.Node) string {
	links := Export(nodes)
	return base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n")))
}

func exportOne(n store.Node) string {
	o := n.Outbound
	if o == nil {
		return ""
	}
	server, port := gStr(o, "server"), gInt(o, "server_port")
	if server == "" || port <= 0 {
		return ""
	}
	tag := url.PathEscape(n.Tag)
	hp := hostPort(server, port)
	tls := gMap(o, "tls")

	switch strings.ToLower(n.Type) {
	case "shadowsocks":
		method, pass := gStr(o, "method"), gStr(o, "password")
		if method == "" || pass == "" {
			return ""
		}
		q := url.Values{}
		if plugin := gStr(o, "plugin"); plugin != "" {
			v := plugin
			if opts := gStr(o, "plugin_opts"); opts != "" {
				v += ";" + opts
			}
			q.Set("plugin", v)
		}
		link := "ss://" + base64.RawURLEncoding.EncodeToString([]byte(method+":"+pass)) + "@" + hp
		if enc := q.Encode(); enc != "" {
			link += "/?" + enc
		}
		return link + "#" + tag

	case "vmess":
		return exportVmess(n, server, port, tls)

	case "vless":
		uuid := gStr(o, "uuid")
		if uuid == "" {
			return ""
		}
		q := url.Values{}
		q.Set("encryption", "none")
		applyTLSQuery(q, tls)
		if flow := gStr(o, "flow"); flow != "" {
			q.Set("flow", flow)
		}
		applyTransportQuery(q, gMap(o, "transport"))
		return "vless://" + url.User(uuid).String() + "@" + hp + "?" + q.Encode() + "#" + tag

	case "trojan":
		pass := gStr(o, "password")
		if pass == "" {
			return ""
		}
		q := url.Values{}
		if sni := tlsSNI(tls, server); sni != "" {
			q.Set("sni", sni)
		}
		if tlsInsecure(tls) {
			q.Set("allowInsecure", "1")
		}
		applyTransportQuery(q, gMap(o, "transport"))
		return "trojan://" + url.PathEscape(pass) + "@" + hp + "?" + q.Encode() + "#" + tag

	case "hysteria2":
		pass := gStr(o, "password")
		if pass == "" {
			return ""
		}
		q := url.Values{}
		if sni := tlsSNI(tls, server); sni != "" {
			q.Set("sni", sni)
		}
		if tlsInsecure(tls) {
			q.Set("insecure", "1")
		}
		if ob := gMap(o, "obfs"); ob != nil {
			q.Set("obfs", orDefault(gStr(ob, "type"), "salamander"))
			if p := gStr(ob, "password"); p != "" {
				q.Set("obfs-password", p)
			}
		}
		return "hysteria2://" + url.PathEscape(pass) + "@" + hp + "?" + q.Encode() + "#" + tag

	case "tuic":
		uuid, pass := gStr(o, "uuid"), gStr(o, "password")
		if uuid == "" {
			return ""
		}
		q := url.Values{}
		if sni := tlsSNI(tls, server); sni != "" {
			q.Set("sni", sni)
		}
		if alpn := gList(tls, "alpn"); len(alpn) > 0 {
			q.Set("alpn", strings.Join(alpn, ","))
		}
		q.Set("congestion_control", orDefault(gStr(o, "congestion_control"), "bbr"))
		q.Set("udp_relay_mode", orDefault(gStr(o, "udp_relay_mode"), "native"))
		return "tuic://" + url.UserPassword(uuid, pass).String() + "@" + hp + "?" + q.Encode() + "#" + tag

	case "naive":
		user, pass := gStr(o, "username"), gStr(o, "password")
		q := url.Values{}
		if sni := tlsSNI(tls, server); sni != "" && sni != server {
			q.Set("sni", sni)
		}
		if tlsInsecure(tls) {
			q.Set("insecure", "1")
		}
		scheme := "naive+https"
		if len(q) == 0 {
			return scheme + "://" + url.UserPassword(user, pass).String() + "@" + hp + "#" + tag
		}
		return scheme + "://" + url.UserPassword(user, pass).String() + "@" + hp + "?" + q.Encode() + "#" + tag

	case "socks":
		user, pass := gStr(o, "username"), gStr(o, "password")
		if user == "" {
			return "socks://" + hp + "#" + tag
		}
		return "socks://" + base64.RawURLEncoding.EncodeToString([]byte(user+":"+pass)) + "@" + hp + "#" + tag

	case "http":
		scheme := "http"
		if gBool(tls, "enabled") {
			scheme = "https"
		}
		user, pass := gStr(o, "username"), gStr(o, "password")
		if user == "" {
			return scheme + "://" + hp + "#" + tag
		}
		return scheme + "://" + url.UserPassword(user, pass).String() + "@" + hp + "#" + tag
	}
	return ""
}

func exportVmess(n store.Node, server string, port int, tls map[string]any) string {
	o := n.Outbound
	uuid := gStr(o, "uuid")
	if uuid == "" {
		return ""
	}
	v := map[string]any{
		"v":    "2",
		"ps":   n.Tag,
		"add":  server,
		"port": strconv.Itoa(port),
		"id":   uuid,
		"aid":  strconv.Itoa(gInt(o, "alter_id")),
		"scy":  orDefault(gStr(o, "security"), "auto"),
	}
	net, host, path := "tcp", "", ""
	if t := gMap(o, "transport"); t != nil {
		switch strings.ToLower(gStr(t, "type")) {
		case "ws":
			net, path = "ws", orDefault(gStr(t, "path"), "/")
			if h := gMap(t, "headers"); h != nil {
				host = gStr(h, "Host")
			}
		case "grpc":
			net, path = "grpc", gStr(t, "service_name")
		case "http":
			net, path = "h2", orDefault(gStr(t, "path"), "/")
			if hs := gList(t, "host"); len(hs) > 0 {
				host = hs[0]
			}
		case "httpupgrade":
			net, path = "httpupgrade", orDefault(gStr(t, "path"), "/")
			host = gStr(t, "host")
		}
	}
	v["net"], v["host"], v["path"], v["type"] = net, host, path, "none"
	if gBool(tls, "enabled") {
		v["tls"] = "tls"
		v["sni"] = tlsSNI(tls, server)
		if alpn := gList(tls, "alpn"); len(alpn) > 0 {
			v["alpn"] = strings.Join(alpn, ",")
		}
		if u := gMap(tls, "utls"); u != nil {
			v["fp"] = gStr(u, "fingerprint")
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return "vmess://" + base64.StdEncoding.EncodeToString(b)
}

// applyTLSQuery 把 tls 块写成 vless 的 security / sni / fp / reality 参数。
func applyTLSQuery(q url.Values, tls map[string]any) {
	if tls == nil || !gBool(tls, "enabled") {
		q.Set("security", "none")
		return
	}
	if r := gMap(tls, "reality"); r != nil && gBool(r, "enabled") {
		q.Set("security", "reality")
		q.Set("pbk", gStr(r, "public_key"))
		if sid := gStr(r, "short_id"); sid != "" {
			q.Set("sid", sid)
		}
	} else {
		q.Set("security", "tls")
	}
	if sni := gStr(tls, "server_name"); sni != "" {
		q.Set("sni", sni)
	}
	if gBool(tls, "insecure") {
		q.Set("allowInsecure", "1")
	}
	if alpn := gList(tls, "alpn"); len(alpn) > 0 {
		q.Set("alpn", strings.Join(alpn, ","))
	}
	if u := gMap(tls, "utls"); u != nil {
		if fp := gStr(u, "fingerprint"); fp != "" {
			q.Set("fp", fp)
		}
	}
}

// applyTransportQuery 把 transport 块写成 type / path / host / serviceName。
func applyTransportQuery(q url.Values, t map[string]any) {
	if t == nil {
		return
	}
	switch strings.ToLower(gStr(t, "type")) {
	case "ws":
		q.Set("type", "ws")
		q.Set("path", orDefault(gStr(t, "path"), "/"))
		if h := gMap(t, "headers"); h != nil {
			if host := gStr(h, "Host"); host != "" {
				q.Set("host", host)
			}
		}
	case "grpc":
		q.Set("type", "grpc")
		q.Set("serviceName", gStr(t, "service_name"))
	case "http":
		q.Set("type", "http")
		q.Set("path", orDefault(gStr(t, "path"), "/"))
		if hs := gList(t, "host"); len(hs) > 0 {
			q.Set("host", hs[0])
		}
	case "httpupgrade":
		q.Set("type", "httpupgrade")
		q.Set("path", orDefault(gStr(t, "path"), "/"))
		q.Set("host", gStr(t, "host"))
	}
}

func tlsSNI(tls map[string]any, server string) string {
	if tls == nil {
		return ""
	}
	return orDefault(gStr(tls, "server_name"), server)
}

func tlsInsecure(tls map[string]any) bool { return gBool(tls, "insecure") }

// hostPort 拼 host:port，IPv6 地址补中括号。
func hostPort(host string, port int) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return host + ":" + strconv.Itoa(port)
}

// ---------- 取值小工具（导出用，与 core 包同名函数互不影响） ----------

func gStr(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func gInt(m map[string]any, k string) int {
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

func gBool(m map[string]any, k string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[k].(bool); ok {
		return v
	}
	return false
}

func gMap(m map[string]any, k string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	return nil
}

func gList(m map[string]any, k string) []string {
	if m == nil {
		return nil
	}
	switch v := m[k].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, it := range v {
			if s, ok := it.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// Merge 把多条订阅的节点合成一份：
//   - 标签加上源名前缀，避免不同机场同名；
//   - 同协议 + 同服务器 + 同端口 + 同凭据视为重复，只保留第一个；
//   - 标签重名时自动加 -2、-3。
func Merge(groups []NamedNodes) []store.Node {
	out := make([]store.Node, 0)
	seenKey := map[string]bool{}
	seenTag := map[string]bool{}
	for _, g := range groups {
		for _, n := range g.Nodes {
			key := nodeKey(n)
			if key != "" && seenKey[key] {
				continue
			}
			if key != "" {
				seenKey[key] = true
			}
			tag := n.Tag
			if g.Name != "" {
				tag = g.Name + "-" + tag
			}
			tag = uniqueTag(tag, seenTag)
			n.Tag = tag
			n.Source = g.Name
			if n.Outbound != nil {
				n.Outbound["tag"] = tag
			}
			out = append(out, n)
		}
	}
	return out
}

// NamedNodes 是一组带来源名的节点（一个订阅拉下来的结果）。
type NamedNodes struct {
	Name  string
	Nodes []store.Node
}

func nodeKey(n store.Node) string {
	o := n.Outbound
	if o == nil {
		return ""
	}
	cred := gStr(o, "password") + gStr(o, "uuid") + gStr(o, "username")
	return fmt.Sprintf("%s|%s|%d|%s", strings.ToLower(n.Type), gStr(o, "server"), gInt(o, "server_port"), cred)
}

func uniqueTag(want string, seen map[string]bool) string {
	if want == "" {
		want = "node"
	}
	tag := want
	for i := 2; seen[tag]; i++ {
		tag = fmt.Sprintf("%s-%d", want, i)
	}
	seen[tag] = true
	return tag
}
