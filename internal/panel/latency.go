package panel

// 节点测速：TCP 握手延迟 + 经内核的真实请求延迟（走 Clash API 的 /proxies/<tag>/delay，
// sing-box 与 mihomo 都实现了这个接口，所以两种内核同一套代码）。
// 结果落盘到 data/latency.json，节点列表与负载均衡组都会用到。

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// latencyProbeURL 是真连接延迟的探测地址（204 最省流量）。
const latencyProbeURL = "http://cp.cloudflare.com/generate_204"

// latencyWorkers 控制并发，路由器上别把 CPU 打满。
const latencyWorkers = 16

// handleLatency 处理 /api/latency：
//
//	GET  ?mode=tcp|real&tags=a,b   查（不带 tags = 全部节点）
//	POST {"mode":"tcp|real","tags":[..]}  测速并把结果写进 data/latency.json
func (sv *Server) handleLatency(w http.ResponseWriter, r *http.Request) {
	s := sv.settings()
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, map[string]any{
			"items":   latencyItems(s, store.LoadLatency()),
			"probe":   latencyProbeURL,
			"workers": latencyWorkers,
		})
		return
	case http.MethodPost:
	default:
		methodNotAllowed(w)
		return
	}

	var req struct {
		Mode string   `json:"mode"`
		Tags []string `json:"tags"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "tcp"
	}
	if mode != "tcp" && mode != "real" && mode != "all" {
		writeJSON(w, 400, map[string]any{"error": "mode 只能是 tcp / real / all"})
		return
	}

	want := map[string]bool{}
	for _, t := range req.Tags {
		want[strings.TrimSpace(t)] = true
	}
	targets := make([]store.Node, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		if len(want) == 0 || want[n.Tag] {
			targets = append(targets, n)
		}
	}
	if len(targets) == 0 {
		writeJSON(w, 400, map[string]any{"error": "没有要测的节点"})
		return
	}

	old := store.LoadLatency()
	res := make(map[string]store.Latency, len(targets))
	var mu sync.Mutex
	sem := make(chan struct{}, latencyWorkers)
	var wg sync.WaitGroup

	now := time.Now().Format("2006-01-02 15:04:05")
	for _, n := range targets {
		n := n
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			item := old[n.Tag]
			item.At = now
			item.Err = ""
			if mode == "tcp" || mode == "all" {
				if ms, err := tcpDelay(n); err != nil {
					item.TCP, item.Err = 0, err.Error()
				} else {
					item.TCP = ms
				}
			}
			if mode == "real" || mode == "all" {
				if ms, err := realDelay(n.Tag); err != nil {
					item.Real, item.Err = 0, err.Error()
				} else {
					item.Real = ms
				}
			}
			mu.Lock()
			res[n.Tag] = item
			mu.Unlock()
		}()
	}
	wg.Wait()

	merged := old
	for k, v := range res {
		merged[k] = v
	}
	if err := store.SaveLatency(merged); err != nil {
		writeJSON(w, 500, map[string]any{"error": "测速结果落盘失败：" + err.Error()})
		return
	}

	// 顺手记一份健康历史：评分页的可用率、健康检测次数、抖动都从这里算，
	// 这样在「代理 → 节点」里点测速也能喂数据，不必非去评分页点。
	hl := store.LoadHealth()
	for tag, v := range res {
		h := hl[tag]
		h.Add(store.HealthSample{At: now, TCP: v.TCP, Real: v.Real, OK: v.TCP > 0 || v.Real > 0}, store.HealthKeep)
		hl[tag] = h
	}
	if err := store.SaveHealth(hl); err != nil {
		logLine("健康历史落盘失败：%v", err)
	}

	// 只按本次测的那个维度判成败（否则会拿上一次另一维度的旧结果混淆）。
	ok, fail := 0, 0
	for _, v := range res {
		got := v.TCP
		if mode == "real" || (mode == "all" && v.Real > 0) {
			got = v.Real
		}
		if got > 0 {
			ok++
		} else {
			fail++
		}
	}
	writeJSON(w, 200, map[string]any{
		"mode":   mode,
		"tested": len(res),
		"ok":     ok,
		"fail":   fail,
		"at":     now,
		"items":  latencyItems(s, merged),
	})
}

// latencyItems 拼出给前端的列表：节点 + 测速结果 + 是否在负载均衡池里。
func latencyItems(s *store.Settings, lat map[string]store.Latency) []map[string]any {
	pool := map[string]bool{}
	for _, t := range balancePool(s) {
		pool[t] = true
	}
	out := make([]map[string]any, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		l := lat[n.Tag]
		out = append(out, map[string]any{
			"tag":    n.Tag,
			"type":   n.Type,
			"server": n.Server,
			"tcp":    l.TCP,
			"real":   l.Real,
			"at":     l.At,
			"err":    l.Err,
			"pool":   pool[n.Tag],
			"eff":    l.Effective(),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i]["eff"].(int) < out[j]["eff"].(int)
	})
	return out
}

// tcpDelay 只做 TCP 握手，不经过内核，能在节点没选中时也测。
func tcpDelay(n store.Node) (int, error) {
	host, port := n.Server, 0
	if n.Outbound != nil {
		if v, ok := n.Outbound["server_port"].(float64); ok {
			port = int(v)
		}
		if v, ok := n.Outbound["server_port"].(int); ok {
			port = v
		}
	}
	if host == "" || port <= 0 || port > 65535 {
		return 0, errors.New("地址或端口无效")
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 3*time.Second)
	if err != nil {
		return 0, errors.New("连不上")
	}
	_ = conn.Close()
	ms := int(time.Since(start).Milliseconds())
	if ms < 1 {
		ms = 1 // 局域网里可能 <1ms，0 在面板里代表「没测」，这里抬到 1
	}
	return ms, nil
}

// realDelay 通过内核的 Clash API 真发一次请求，拿到的是「节点实际能不能用 + 延迟」。
func realDelay(tag string) (int, error) {
	u := "http://" + core.ClashAPI + "/proxies/" + url.PathEscape(tag) +
		"/delay?timeout=5000&url=" + url.QueryEscape(latencyProbeURL)
	client := http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return 0, errors.New("内核没在运行")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode >= 300 {
		return 0, errors.New("节点不可用")
	}
	var out struct {
		Delay int    `json:"delay"`
		Msg   string `json:"message"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Delay <= 0 {
		if out.Msg != "" {
			return 0, errors.New("节点不可用")
		}
		return 0, errors.New("没拿到延迟")
	}
	return out.Delay, nil
}

// balancePool 是负载均衡组实际会用到的节点：有测速结果就取最快的若干个，没测过就全用。
func balancePool(s *store.Settings) []string {
	tags := make([]string, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		tags = append(tags, n.Tag)
	}
	n := s.BalancePool
	if n <= 0 {
		n = store.DefaultBalancePool
	}
	fast := store.Fastest(tags, n)
	if len(fast) == 0 {
		return tags
	}
	return fast
}

// trafficGroupsJSON 把内置的分流类别暴露给前端（面板上显示「哪些流量被单独识别」）。
func trafficGroupsJSON() []map[string]any {
	out := make([]map[string]any, 0, len(core.TrafficGroups))
	for _, g := range core.TrafficGroups {
		out = append(out, map[string]any{
			"name": g.Name, "domains": len(g.Domains), "cidrs": len(g.CIDRs),
		})
	}
	return out
}
