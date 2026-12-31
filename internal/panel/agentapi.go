package panel

// 给外部智能体（豆包、千问、WordBuy 之类）用的自描述接口。
//
// 智能体拿到一把 API Key 后，先 GET /api/v2/agent/help 就知道自己能用哪些接口、
// 每个接口属于哪个权限模块、要传什么参数；照着 list 里的 curl 例子调即可。

import (
	"net/http"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// agentEndpoint 描述一个可被外部调用的接口。
type agentEndpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Module string `json:"module"`
	Label  string `json:"label"`
	Desc   string `json:"desc"`
	Body   string `json:"body,omitempty"` // 请求体示例
}

// agentEndpoints 是给智能体看的接口清单（只列稳定、常用的）。
func agentEndpoints() []agentEndpoint {
	return []agentEndpoint{
		{"GET", "/api/status", "overview", "运行状态", "内核名、版本、运行时长、模式、内存", ""},
		{"GET", "/api/overview", "overview", "概览数据", "CPU/内存/连接数/实时速率/流量累计", ""},
		{"GET", "/api/nodes", "proxy", "节点列表", "全部节点与延迟、当前选中项", ""},
		{"POST", "/api/nodes/select", "proxy", "切换默认出口", "把默认出口切到某个节点 tag", `{"tag":"节点名"}`},
		{"POST", "/api/latency", "proxy", "测速", "对指定 tag 或全部节点测速", `{"mode":"tcp","tags":[]}`},
		{"GET", "/api/groups", "proxy", "策略组", "分流类别与其当前出口", ""},
		{"GET", "/api/conns", "conn", "活跃连接", "当前连接明细", ""},
		{"DELETE", "/api/conns?id=", "conn", "断开连接", "关掉某条连接", ""},
		{"GET", "/api/v2/logs", "logs", "日志", "近 3 分钟内核/面板日志", ""},
		{"GET", "/api/settings", "settings", "读取设置", "全部设置项", ""},
		{"GET", "/api/v2/dns", "dns", "读取 DNS", "DNS 劫持/上游/规则/名单", ""},
		{"PUT", "/api/v2/dns", "dns", "保存 DNS", "传 dns 整体对象；apply=true 立刻重载内核", `{"dns":{},"apply":true}`},
		{"GET", "/api/v2/dns/queries", "dns", "DNS 解析流水", "近 3 分钟查询记录，支持 q/page/filter", ""},
		{"GET", "/api/subs", "subs", "订阅列表", "订阅源与合并状态", ""},
		{"POST", "/api/subs", "subs", "订阅操作", "action=add/del/toggle/merge/links", `{"action":"merge"}`},
		{"GET", "/api/v2/chain", "chain", "链式代理", "链路列表", ""},
		{"GET", "/api/v2/share", "share", "共享网络", "局域网共享状态与地址", ""},
		{"GET", "/api/v2/audit", "apikey", "操作审计", "按 q/type/group/page 查询", ""},
		{"POST", "/api/update", "core", "内核更新", "更新内核或面板，可只更新某一个内核", `{"core":true,"core_name":"mihomo","force":false}`},
		{"POST", "/api/core/restart", "core", "重启内核", "重启当前内核", ""},
	}
}

// handleAgentHelp 返回接口清单、鉴权方式与示例。
func (sv *Server) handleAgentHelp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	actor, group := actorOf(r)
	host := r.Host
	base := "http://" + host
	writeJSON(w, 200, map[string]any{
		"name":      "opensingbox",
		"version":   Version,
		"base_url":  base,
		"auth":      "请求头带 X-API-Key: <你的 Key>，或 Authorization: Bearer <你的 Key>；也支持 ?key=<Key>",
		"caller":    actor,
		"group":     group,
		"modules":   store.APIModules(),
		"endpoints": agentEndpoints(),
		"examples": []string{
			`curl -H "X-API-Key: $KEY" ` + base + `/api/status`,
			`curl -X POST -H "X-API-Key: $KEY" -H "Content-Type: application/json" -d '{"tag":"香港01"}' ` + base + `/api/nodes/select`,
			`curl -X POST -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" -d '{"action":"merge"}' ` + base + `/api/subs`,
			`curl -H "X-API-Key: $KEY" "` + base + `/api/v2/dns/queries?q=google&page=1"`,
		},
		"notes": []string{
			"只读接口用 GET；写接口的权限按「模块」单独授权，没授权的模块会返回 403。",
			"API 密钥管理接口（/api/v2/apikeys）始终拒绝用 Key 调用，只能用面板密码操作。",
			"每个请求都会记进操作审计，成功与越权都会留痕。",
		},
		"now": time.Now().Format("2006-01-02 15:04:05"),
	})
}
