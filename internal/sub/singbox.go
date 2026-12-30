package sub

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// singboxDoc 是 sing-box 订阅里我们关心的部分。
type singboxDoc struct {
	Outbounds []map[string]any `json:"outbounds"`
}

// singboxSkipTypes 是 sing-box 配置里「不是节点」的出站类型，遇到直接跳过、不报错、也不计跳过数。
var singboxSkipTypes = map[string]bool{
	"direct": true, "block": true, "dns": true,
	"selector": true, "urltest": true, "loadbalance": true,
}

// singboxOKTypes 是能当节点用、且本项目两个内核都渲染得了的出站类型。
var singboxOKTypes = map[string]bool{
	"shadowsocks": true, "vmess": true, "vless": true, "trojan": true,
	"hysteria2": true, "tuic": true, "naive": true, "anytls": true, "socks": true, "http": true,
}

// isSingBoxJSON 判断订阅正文是不是 sing-box 的 JSON（带 outbounds 数组）。
func isSingBoxJSON(raw string) bool {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "{") {
		return false
	}
	var doc singboxDoc
	if err := json.Unmarshal([]byte(s), &doc); err != nil {
		return false
	}
	return len(doc.Outbounds) > 0
}

// parseSingBox 解析 sing-box 的 JSON 订阅。
// 出站本身就是 sing-box 结构，原样保留即可，只需要挑出能当节点的那些。
func parseSingBox(raw string) *Result {
	res := &Result{}
	var doc singboxDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		res.Errs = append(res.Errs, "sing-box 订阅不是合法 JSON："+err.Error())
		return res
	}
	if len(doc.Outbounds) == 0 {
		res.Errs = append(res.Errs, "sing-box 订阅里没有 outbounds")
		return res
	}
	seen := map[string]int{}
	for _, o := range doc.Outbounds {
		// 出站类型里的别名统一成规范名：http2 / naive+https 都是 naive
		typ := store.NormalizeNodeType(cStr(o["type"]))
		tag := strings.TrimSpace(cStr(o["tag"]))
		if typ == "" {
			res.Skipped++
			continue
		}
		if singboxSkipTypes[typ] {
			continue
		}
		if !singboxOKTypes[typ] {
			res.Skipped++
			if len(res.Errs) < 8 {
				res.Errs = append(res.Errs, fmt.Sprintf("暂不支持的 sing-box 出站类型：%s（「%s」）", typ, orDefault(tag, "未命名")))
			}
			continue
		}
		server := strings.TrimSpace(cStr(o["server"]))
		port := cInt(o["server_port"])
		if server == "" || port <= 0 {
			res.Skipped++
			if len(res.Errs) < 8 {
				res.Errs = append(res.Errs, fmt.Sprintf("sing-box 出站「%s」缺少 server 或 server_port", orDefault(tag, "未命名")))
			}
			continue
		}
		if tag == "" {
			tag = fmt.Sprintf("%s:%d", server, port)
		}
		o["type"] = typ
		node := store.Node{Tag: tag, Type: typ, Server: server, Outbound: o}
		appendNode(res, seen, node)
	}
	return res
}

// appendNode 把节点放进结果，重名时追加序号（各格式解析共用）。
func appendNode(res *Result, seen map[string]int, node store.Node) {
	node.Normalize() // http2 等别名统一成 naive
	base := node.Tag
	if n := seen[base]; n > 0 {
		seen[base] = n + 1
		node.Tag = fmt.Sprintf("%s-%d", base, n+1)
	} else {
		seen[base] = 1
	}
	node.Outbound["tag"] = node.Tag
	res.Nodes = append(res.Nodes, node)
}
