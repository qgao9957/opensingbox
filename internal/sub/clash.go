package sub

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/qgao9957/opensingbox/internal/store"
)

// clashDoc 是 Clash / mihomo 订阅里我们关心的部分。
// 只取 proxies，proxy-providers / proxy-groups / rules 一律忽略。
type clashDoc struct {
	Proxies []map[string]any `yaml:"proxies"`
}

// isClash 判断订阅正文是不是 Clash / mihomo 的 YAML。
// 判据：有一行顶格（或缩进后）以 proxies: 开头，且整体能被 YAML 解析。
func isClash(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		return false
	}
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "proxies:") {
			return true
		}
	}
	return false
}

// parseClash 解析 Clash / mihomo 的 YAML 订阅。
func parseClash(raw string) *Result {
	res := &Result{}
	var doc clashDoc
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		res.Errs = append(res.Errs, "Clash 订阅不是合法 YAML："+err.Error())
		return res
	}
	if len(doc.Proxies) == 0 {
		res.Errs = append(res.Errs, "Clash 订阅里没有 proxies 列表（可能是 proxy-providers 形式，这种暂时读不了）")
		return res
	}
	seen := map[string]int{}
	for _, p := range doc.Proxies {
		node, err := clashNode(p)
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

// clashNode 把一条 Clash proxy 转成 store.Node，出站结构用 sing-box 的字段命名
// （和 parseSS / parseVmess 等一致），渲染 mihomo 时由 core 统一转回去。
func clashNode(p map[string]any) (store.Node, error) {
	typ := strings.ToLower(cStr(p["type"]))
	name := strings.TrimSpace(cStr(p["name"]))
	server := strings.TrimSpace(cStr(p["server"]))
	port := cInt(p["port"])
	if server == "" || port <= 0 {
		return store.Node{}, fmt.Errorf("Clash 节点「%s」缺少 server 或 port", orDefault(name, "未命名"))
	}
	if name == "" {
		name = fmt.Sprintf("%s:%d", server, port)
	}
	insecure := cBool(p["skip-cert-verify"])
	fp := cStr(p["client-fingerprint"])

	out := map[string]any{
		"server":      server,
		"server_port": port,
	}

	switch typ {
	case "ss", "shadowsocks":
		out["type"] = "shadowsocks"
		out["method"] = orDefault(cStr(p["cipher"]), "aes-128-gcm")
		out["password"] = cStr(p["password"])
		if plugin, opts := clashSSPlugin(p); plugin != "" {
			out["plugin"] = plugin
			out["plugin_opts"] = opts
		}

	case "vmess":
		out["type"] = "vmess"
		out["uuid"] = cStr(p["uuid"])
		out["alter_id"] = cInt(p["alterId"])
		out["security"] = orDefault(cStr(p["cipher"]), "auto")
		if out["uuid"] == "" {
			return store.Node{}, fmt.Errorf("Clash 节点「%s」缺少 uuid", name)
		}
		if cBool(p["tls"]) {
			sni := firstNonEmpty(cStr(p["servername"]), cStr(p["sni"]), server)
			out["tls"] = tlsBlock(sni, fp, cStr(p["alpn"]), insecure)
		}
		if t := clashTransport(p); t != nil {
			out["transport"] = t
		}

	case "vless":
		out["type"] = "vless"
		out["uuid"] = cStr(p["uuid"])
		if out["uuid"] == "" {
			return store.Node{}, fmt.Errorf("Clash 节点「%s」缺少 uuid", name)
		}
		if flow := cStr(p["flow"]); flow != "" {
			out["flow"] = flow
		}
		sni := firstNonEmpty(cStr(p["servername"]), cStr(p["sni"]), server)
		tls := tlsBlock(sni, fp, cStr(p["alpn"]), insecure)
		if ro := cMap(p["reality-opts"]); ro != nil {
			tls["reality"] = map[string]any{
				"enabled":    true,
				"public_key": cStr(ro["public-key"]),
				"short_id":   cStr(ro["short-id"]),
			}
		}
		// VLESS 没写 tls 字段时，只要给了 reality / sni 也当作要 TLS
		if cBool(p["tls"]) || tls["reality"] != nil {
			out["tls"] = tls
		}
		if t := clashTransport(p); t != nil {
			out["transport"] = t
		}

	case "trojan":
		out["type"] = "trojan"
		out["password"] = cStr(p["password"])
		sni := firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server)
		out["tls"] = tlsBlock(sni, fp, cStr(p["alpn"]), insecure)
		if t := clashTransport(p); t != nil {
			out["transport"] = t
		}

	case "hysteria2", "hy2":
		out["type"] = "hysteria2"
		out["password"] = cStr(p["password"])
		sni := firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server)
		out["tls"] = tlsBlock(sni, fp, cStr(p["alpn"]), insecure)
		if ob := cStr(p["obfs"]); ob != "" {
			out["obfs"] = map[string]any{
				"type":     orDefault(ob, "salamander"),
				"password": cStr(p["obfs-password"]),
			}
		}

	case "tuic":
		out["type"] = "tuic"
		out["uuid"] = cStr(p["uuid"])
		out["password"] = cStr(p["password"])
		out["congestion_control"] = orDefault(cStr(p["congestion-controller"]), "bbr")
		out["udp_relay_mode"] = orDefault(cStr(p["udp-relay-mode"]), "native")
		sni := firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server)
		out["tls"] = tlsBlock(sni, fp, cStr(p["alpn"]), insecure)

	case "naive", "http2", "naive+https", "naivehttps":
		// http2 是 naive 的别名（有的订阅直接写 type: http2）
		out["type"] = "naive"
		out["username"] = cStr(p["username"])
		out["password"] = cStr(p["password"])
		sni := firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server)
		out["tls"] = tlsBlock(sni, "", cStr(p["alpn"]), insecure)

	case "anytls":
		out["type"] = "anytls"
		out["password"] = cStr(p["password"])
		sni := firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server)
		tls := tlsBlock(sni, fp, cStr(p["alpn"]), insecure)
		if ro := cMap(p["reality-opts"]); ro != nil {
			tls["reality"] = map[string]any{
				"enabled":    true,
				"public_key": cStr(ro["public-key"]),
				"short_id":   cStr(ro["short-id"]),
			}
		}
		out["tls"] = tls

	case "socks5", "socks":
		out["type"] = "socks"
		out["username"] = cStr(p["username"])
		out["password"] = cStr(p["password"])

	case "http":
		out["type"] = "http"
		out["username"] = cStr(p["username"])
		out["password"] = cStr(p["password"])
		if cBool(p["tls"]) {
			out["tls"] = tlsBlock(firstNonEmpty(cStr(p["sni"]), cStr(p["servername"]), server), fp, cStr(p["alpn"]), insecure)
		}

	default:
		return store.Node{}, fmt.Errorf("暂不支持的 Clash 节点类型：%s（「%s」）", typ, name)
	}

	return store.Node{Tag: name, Type: cStr(out["type"]), Server: server, Outbound: out}, nil
}

// clashSSPlugin 把 Clash 的 plugin + plugin-opts 转成 sing-box 的 plugin / plugin_opts 串，
// 与 core.mihomo 的 shadowsocksPlugin 解析格式保持一致。
func clashSSPlugin(p map[string]any) (string, string) {
	plugin := strings.ToLower(cStr(p["plugin"]))
	opts := cMap(p["plugin-opts"])
	if plugin == "" || opts == nil {
		return "", ""
	}
	switch plugin {
	case "obfs":
		mode := orDefault(cStr(opts["mode"]), "http")
		s := "obfs=" + mode
		if h := cStr(opts["host"]); h != "" {
			s += ";obfs-host=" + h
		}
		return "obfs-local", s
	case "v2ray-plugin":
		parts := []string{"mode=" + orDefault(cStr(opts["mode"]), "websocket")}
		if h := cStr(opts["host"]); h != "" {
			parts = append(parts, "host="+h)
		}
		if path := cStr(opts["path"]); path != "" {
			parts = append(parts, "path="+path)
		}
		if cBool(opts["tls"]) {
			parts = append(parts, "tls")
		}
		return "v2ray-plugin", strings.Join(parts, ";")
	}
	return "", ""
}

// clashTransport 把 Clash 的 network + *-opts 转成 sing-box 的 transport。
func clashTransport(p map[string]any) map[string]any {
	network := strings.ToLower(cStr(p["network"]))
	ws := cMap(p["ws-opts"])
	grpc := cMap(p["grpc-opts"])
	h2 := cMap(p["h2-opts"])
	hu := cMap(p["http-upgrade-opts"])

	if network == "" {
		switch {
		case ws != nil:
			network = "ws"
		case grpc != nil:
			network = "grpc"
		case h2 != nil:
			network = "h2"
		case hu != nil:
			network = "httpupgrade"
		}
	}

	switch network {
	case "ws":
		t := map[string]any{"type": "ws", "path": "/"}
		if ws != nil {
			if path := cStr(ws["path"]); path != "" {
				t["path"] = path
			}
			if h := cMap(ws["headers"]); h != nil {
				if host := firstNonEmpty(cStr(h["Host"]), cStr(h["host"])); host != "" {
					t["headers"] = map[string]any{"Host": host}
				}
			}
		}
		return t
	case "grpc":
		name := ""
		if grpc != nil {
			name = strings.TrimPrefix(orDefault(cStr(grpc["grpc-service-name"]), cStr(grpc["serviceName"])), "/")
		}
		return map[string]any{"type": "grpc", "service_name": name}
	case "h2", "http":
		t := map[string]any{"type": "http", "path": "/"}
		if h2 != nil {
			if path := cStr(h2["path"]); path != "" {
				t["path"] = path
			}
			if hosts := cStrs(h2["host"]); len(hosts) > 0 {
				t["host"] = hosts
			}
		}
		return t
	case "httpupgrade":
		t := map[string]any{"type": "httpupgrade", "path": "/"}
		if hu != nil {
			if path := cStr(hu["path"]); path != "" {
				t["path"] = path
			}
			if host := cStr(hu["host"]); host != "" {
				t["host"] = host
			}
		}
		return t
	}
	return nil
}

// ---------- YAML 取值小工具 ----------

func cStr(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return strings.TrimSpace(fmt.Sprint(x))
	}
}

func cInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil {
			return n
		}
	}
	return 0
}

func cBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return isTrue(x)
	case int:
		return x != 0
	case float64:
		return x != 0
	}
	return false
}

func cMap(v any) map[string]any {
	if x, ok := v.(map[string]any); ok {
		return x
	}
	return nil
}

func cStrs(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			if s := cStr(e); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return x
	case string:
		return splitComma(x)
	}
	return nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
