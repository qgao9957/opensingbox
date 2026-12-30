package panel

// 节点评分：把「测速 / 健康检测历史」变成每个节点、每条订阅的质量分。
//
//	可用率   = 成功次数 / 健康检测次数
//	延迟     = 最近一次有效延迟（真连接优先，其次 TCP）
//	抖动     = 相邻两次延迟差的平均绝对值
//	带宽     = 经内核下载固定体积文件、按总耗时估算的 Mbps
//	综合质量 = 延迟分 × 权重 + 带宽分 × 权重 + 抖动分 × 权重（未知维度不参与，按剩余权重折算）
//	           最后乘可用率，掉线多的节点分数会被直接压下去
//
// 三个权重、带宽测速周期与体积来自「设置 → 后端设置」（w_delay / w_bw / w_jitter /
// bw_cycle_h / bw_max_mb / bw_site），评分页只负责展示与手动触发。

import (
	"encoding/json"
	"errors"
	"io"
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

// scoreMu 保证同一时刻只跑一轮检测（面板按钮 + 定时任务可能撞在一起）。
var scoreMu sync.Mutex

// scoreRunLimit 是一次请求最多检测的节点数，避免在路由器上把面板请求拖死。
const scoreRunLimit = 120

// bwProbe 返回带宽测速用的下载地址与文件体积（字节）。
func bwProbe(u store.UIV2) (string, int64) {
	mb := u.BWMaxMB
	if mb <= 0 {
		mb = 64
	}
	if mb > 256 {
		mb = 256
	}
	size := int64(mb) << 20
	switch strings.ToLower(strings.TrimSpace(u.BWSite)) {
	case "cachefly":
		return "http://cachefly.cachefly.net/10mb.test", 10 << 20
	case "hetzner":
		return "https://speed.hetzner.de/10MB.bin", 10 << 20
	case "custom":
		if strings.HasPrefix(u.BWCustom, "http") {
			return u.BWCustom, size
		}
	}
	return "https://speed.cloudflare.com/__down?bytes=" + strconv.FormatInt(size, 10), size
}

// handleScore 处理 /api/v2/score：
//
//	GET                      取评分总览（订阅 / 节点 / 失败 / 样本）
//	POST {"action":"health"}  对优选池（或 tags / subs 指定范围）做健康检测
//	POST {"action":"bandwidth"} 做带宽测速
//	POST {"action":"reset"}   清空健康历史（tags 为空 = 全部）
func (sv *Server) handleScore(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	run := map[string]any{}
	if r.Method == http.MethodPost {
		var req struct {
			Action string   `json:"action"`
			Tags   []string `json:"tags"`
			Subs   []string `json:"subs"`
			All    bool     `json:"all"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&req)
		}
		action := strings.ToLower(strings.TrimSpace(req.Action))
		switch action {
		case "health":
			ok, fail, err := runHealth(s, req.Tags, req.Subs, req.All)
			run = map[string]any{"action": action, "ok": ok, "fail": fail}
			if err != nil {
				run["error"] = err.Error()
			}
		case "bandwidth":
			ok, fail, err := runBandwidth(s, req.Tags, req.Subs, req.All)
			run = map[string]any{"action": action, "ok": ok, "fail": fail}
			if err != nil {
				run["error"] = err.Error()
			}
		case "reset":
			n, err := store.ResetHealth(req.Tags)
			run = map[string]any{"action": action, "cleared": n}
			if err != nil {
				run["error"] = err.Error()
			}
		default:
			writeJSON(w, 400, map[string]any{"error": "action 只能是 health / bandwidth / reset"})
			return
		}
	}
	out := scorePayload(s)
	if len(run) > 0 {
		out["run"] = run
	}
	writeJSON(w, 200, out)
}

// scorePayload 汇总评分页需要的全部数据。
func scorePayload(s *store.Settings) map[string]any {
	lat := store.LoadLatency()
	hl := store.LoadHealth()
	kind := store.NormalizeCore(s.Core)
	pool := map[string]bool{}
	for _, t := range balancePool(s) {
		pool[t] = true
	}

	type subAgg struct {
		name     string
		nodes    int
		alive    int
		failed   int
		tries    int
		ok       int
		sumScore int
		sumDelay int
		nDelay   int
		sumJit   int
		nJit     int
		sumBW    float64
		nBW      int
		lastAt   string
	}
	order := []string{}
	aggs := map[string]*subAgg{}

	nodes := make([]map[string]any, 0, len(s.Nodes))
	totalFailed, totalAlive, totalTries := 0, 0, 0
	for _, n := range s.Nodes {
		src := n.Source
		if src == "" {
			src = "未分组"
		}
		h := hl[n.Tag]
		st := h.Stat()
		l := lat[n.Tag]
		delay := st.Delay
		if delay <= 0 && l.Effective() < 1<<20 {
			delay = l.Effective()
		}
		alive := l.Effective() < 1<<20
		if st.Tries > 0 {
			alive = st.LastOK
		}
		failed := !alive && (st.Tries > 0 || l.At != "")
		score, grade := nodeScore(delay, st, s.UI)
		if !nodeUsable(kind, n) {
			grade = "unsupported"
		}
		at := st.At
		if at == "" {
			at = l.At
		}
		nodes = append(nodes, map[string]any{
			"tag": n.Tag, "type": n.Type, "server": n.Server, "sub": src,
			"tries": st.Tries, "ok": st.OK,
			"avail": int(st.Avail*100 + 0.5),
			"delay": delay, "jitter": st.Jitter, "avg": st.Avg,
			"bw": round1(st.BW), "bw_at": st.BWAt,
			"score": score, "grade": grade,
			"alive": alive, "failed": failed,
			"at": at, "pool": pool[n.Tag],
			"usable": nodeUsable(kind, n),
		})

		a := aggs[src]
		if a == nil {
			a = &subAgg{name: src}
			aggs[src] = a
			order = append(order, src)
		}
		a.nodes++
		if alive {
			a.alive++
			totalAlive++
		}
		if failed {
			a.failed++
			totalFailed++
		}
		a.tries += st.Tries
		a.ok += st.OK
		totalTries += st.Tries
		a.sumScore += score
		if delay > 0 {
			a.sumDelay += delay
			a.nDelay++
		}
		if st.Jitter > 0 {
			a.sumJit += st.Jitter
			a.nJit++
		}
		if st.BW > 0 {
			a.sumBW += st.BW
			a.nBW++
		}
		if at > a.lastAt {
			a.lastAt = at
		}
	}

	subs := make([]map[string]any, 0, len(order))
	for _, name := range order {
		a := aggs[name]
		avgDelay, avgJit, avgBW, score := 0, 0, 0.0, 0
		if a.nDelay > 0 {
			avgDelay = a.sumDelay / a.nDelay
		}
		if a.nJit > 0 {
			avgJit = a.sumJit / a.nJit
		}
		if a.nBW > 0 {
			avgBW = a.sumBW / float64(a.nBW)
		}
		if a.nodes > 0 {
			score = int(float64(a.sumScore)/float64(a.nodes) + 0.5)
		}
		avail := 0
		if a.tries > 0 {
			avail = int(float64(a.ok)/float64(a.tries)*100 + 0.5)
		}
		subs = append(subs, map[string]any{
			"name": name, "nodes": a.nodes, "alive": a.alive, "failed": a.failed,
			"tries": a.tries, "ok": a.ok, "avail": avail,
			"delay": avgDelay, "jitter": avgJit, "bw": round1(avgBW),
			"score": score, "grade": gradeOf(score, s.UI.ScoreTh),
			"at": a.lastAt,
		})
	}
	sort.SliceStable(subs, func(i, j int) bool {
		return subs[i]["score"].(int) > subs[j]["score"].(int)
	})
	sort.SliceStable(nodes, func(i, j int) bool {
		si, sj := nodes[i]["score"].(int), nodes[j]["score"].(int)
		if si != sj {
			return si > sj
		}
		di, dj := nodes[i]["delay"].(int), nodes[j]["delay"].(int)
		if di == 0 {
			di = 1 << 20
		}
		if dj == 0 {
			dj = 1 << 20
		}
		return di < dj
	})

	bwURL, bwSize := bwProbe(s.UI)
	return map[string]any{
		"summary": map[string]any{
			"subs": len(order), "nodes": len(s.Nodes), "alive": totalAlive,
			"failed": totalFailed, "samples": totalTries,
		},
		"weights": map[string]any{"delay": s.UI.WDelay, "bw": s.UI.WBW, "jitter": s.UI.WJitter},
		"th":      map[string]any{"bw": s.UI.BWTh, "score": s.UI.ScoreTh},
		"probe": map[string]any{
			"site": s.UI.BWSite, "url": bwURL, "size": bwSize,
			"cycle_h": s.UI.BWCycleH, "health_min": s.UI.HealthMin,
			"health_at": s.UI.HealthAt, "bw_at": s.UI.BWAt,
		},
		"subs": subs, "nodes": nodes,
	}
}

// nodeScore 按「延迟 / 带宽 / 抖动」三个维度加权，再乘可用率。
func nodeScore(delay int, st store.HealthStat, u store.UIV2) (int, string) {
	wd, wb, wj := u.WDelay, u.WBW, u.WJitter
	if wd+wb+wj == 0 {
		wd, wb, wj = 40, 30, 30
	}

	sum, weight := 0.0, 0
	if delay > 0 {
		sum += delayScore(delay) * float64(wd)
		weight += wd
	}
	if st.BW > 0 {
		sum += bwScore(st.BW, u.BWTh) * float64(wb)
		weight += wb
	}
	if st.Tries >= 2 {
		sum += jitterScore(st.Jitter) * float64(wj)
		weight += wj
	}
	if weight == 0 {
		return 0, gradeOf(0, u.ScoreTh)
	}
	base := sum / float64(weight)
	if st.Tries > 0 {
		base *= st.Avail
	}
	if base < 0 {
		base = 0
	}
	if base > 100 {
		base = 100
	}
	score := int(base + 0.5)
	return score, gradeOf(score, u.ScoreTh)
}

// delayScore 延迟分：<=80ms 满分，>=1200ms 归零，中间线性。
func delayScore(ms int) float64 {
	switch {
	case ms <= 80:
		return 100
	case ms >= 1200:
		return 0
	}
	return 100 * float64(1200-ms) / 1120
}

// jitterScore 抖动分：<=10ms 满分，>=200ms 归零。
func jitterScore(ms int) float64 {
	switch {
	case ms <= 10:
		return 100
	case ms >= 200:
		return 0
	}
	return 100 * float64(200-ms) / 190
}

// bwScore 带宽分：按「设置 → 后端设置」里的带宽阈值（默认 5 / 20 / 100 Mbps）分段。
func bwScore(mbps float64, th [3]int) float64 {
	t0, t1, t2 := float64(th[0]), float64(th[1]), float64(th[2])
	if t0 <= 0 {
		t0 = 5
	}
	if t1 <= t0 {
		t1 = t0 * 4
	}
	if t2 <= t1 {
		t2 = t1 * 5
	}
	switch {
	case mbps >= t2:
		return 100
	case mbps >= t1:
		return 70 + 30*(mbps-t1)/(t2-t1)
	case mbps >= t0:
		return 40 + 30*(mbps-t0)/(t1-t0)
	}
	if mbps <= 0 {
		return 0
	}
	return 40 * mbps / t0
}

// gradeOf 按「节点评分（分）」两个阈值分 A/B/C 三档，够不着就 D。
// 阈值没配（老设置文件）时回落到默认的 56 / 70。
func gradeOf(score int, th [2]int) string {
	good, ok := th[1], th[0]
	if good <= 0 || ok <= 0 || good <= ok {
		good, ok = 70, 56
	}
	switch {
	case score >= good:
		return "A"
	case score >= ok:
		return "B"
	case score > 0:
		return "C"
	}
	return "D"
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// pickTargets 挑出这次要检测的节点：显式 tags 优先，其次按订阅名，再次优选池
// （all=true 时才是全部节点）。
func pickTargets(s *store.Settings, tags, subs []string, all bool) []store.Node {
	wantTag := map[string]bool{}
	for _, t := range tags {
		if t = strings.TrimSpace(t); t != "" {
			wantTag[t] = true
		}
	}
	wantSub := map[string]bool{}
	for _, n := range subs {
		if n = strings.TrimSpace(n); n != "" {
			wantSub[n] = true
		}
	}
	pool := map[string]bool{}
	for _, t := range balancePool(s) {
		pool[t] = true
	}
	out := make([]store.Node, 0, len(s.Nodes))
	for _, n := range s.Nodes {
		src := n.Source
		if src == "" {
			src = "未分组"
		}
		switch {
		case len(wantTag) > 0:
			if wantTag[n.Tag] {
				out = append(out, n)
			}
		case len(wantSub) > 0:
			if wantSub[src] {
				out = append(out, n)
			}
		case all:
			out = append(out, n)
		default:
			if pool[n.Tag] {
				out = append(out, n)
			}
		}
		if len(out) >= scoreRunLimit {
			break
		}
	}
	return out
}

// runHealth 做一轮健康检测：经内核真连一次探测地址，同时写测速结果与健康历史。
func runHealth(s *store.Settings, tags, subs []string, all bool) (int, int, error) {
	targets := pickTargets(s, tags, subs, all)
	if len(targets) == 0 {
		return 0, 0, errors.New("没有要检测的节点")
	}
	scoreMu.Lock()
	defer scoreMu.Unlock()

	now := store.HealthNow()
	lat := store.LoadLatency()
	hl := store.LoadHealth()
	var mu sync.Mutex
	sem := make(chan struct{}, latencyWorkers)
	var wg sync.WaitGroup
	ok, fail := 0, 0
	for _, n := range targets {
		n := n
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ms, err := realDelay(n.Tag)
			item := lat[n.Tag]
			item.At = now
			item.Err = ""
			good := err == nil && ms > 0
			if good {
				item.Real = ms
			} else {
				item.Real = 0
				if err != nil {
					item.Err = err.Error()
				}
			}
			h := hl[n.Tag]
			h.Add(store.HealthSample{At: now, TCP: item.TCP, Real: item.Real, OK: good}, store.HealthKeep)
			mu.Lock()
			lat[n.Tag] = item
			hl[n.Tag] = h
			if good {
				ok++
			} else {
				fail++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if err := store.SaveLatency(lat); err != nil {
		return ok, fail, err
	}
	if err := store.SaveHealth(hl); err != nil {
		return ok, fail, err
	}
	s.UI.HealthAt = now
	_ = s.Save()
	logLine("健康检测：%d 个节点，成功 %d，失败 %d", len(targets), ok, fail)
	return ok, fail, nil
}

// runBandwidth 做一轮带宽测速：让内核下载固定体积文件，按总耗时估算 Mbps。
func runBandwidth(s *store.Settings, tags, subs []string, all bool) (int, int, error) {
	targets := pickTargets(s, tags, subs, all)
	if len(targets) == 0 {
		return 0, 0, errors.New("没有要测速的节点")
	}
	bwURL, size := bwProbe(s.UI)
	if size <= 0 {
		return 0, 0, errors.New("带宽测速体积无效")
	}
	scoreMu.Lock()
	defer scoreMu.Unlock()

	now := store.HealthNow()
	hl := store.LoadHealth()
	var mu sync.Mutex
	// 带宽测试很吃出口带宽，并发压到 4 个，免得把用户的网打满。
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	ok, fail := 0, 0
	for _, n := range targets {
		n := n
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ms, err := bwDelay(n.Tag, bwURL, 20000)
			mbps := 0.0
			if err == nil && ms > 0 {
				mbps = float64(size) * 8 / float64(ms) / 1000
			}
			mu.Lock()
			h := hl[n.Tag]
			if mbps > 0 {
				h.BW = mbps
				h.BWAt = now
				ok++
			} else {
				fail++
			}
			hl[n.Tag] = h
			mu.Unlock()
		}()
	}
	wg.Wait()
	if err := store.SaveHealth(hl); err != nil {
		return ok, fail, err
	}
	s.UI.BWAt = now
	_ = s.Save()
	logLine("带宽测速：%d 个节点，成功 %d，失败 %d", len(targets), ok, fail)
	return ok, fail, nil
}

// bwDelay 让内核按指定 URL 下载一次，返回耗时（毫秒）。
// 内核的 delay 接口本来就是「发一次请求、等响应结束」，配上固定大小的文件就能反推带宽。
func bwDelay(tag, target string, timeoutMs int) (int, error) {
	u := "http://" + core.ClashAPI + "/proxies/" + url.PathEscape(tag) +
		"/delay?timeout=" + strconv.Itoa(timeoutMs) + "&url=" + url.QueryEscape(target)
	client := http.Client{Timeout: time.Duration(timeoutMs)*time.Millisecond + 15*time.Second}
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
		Delay int `json:"delay"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Delay <= 0 {
		return 0, errors.New("没拿到耗时")
	}
	return out.Delay, nil
}
