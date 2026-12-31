package panel

// 概览页与连接页要用的实时数据：硬件负载、连接/流量统计、网络健康探测、连接明细、订阅分组评分。
// 统计数据自己采样落盘（data/stats.json），不依赖内核重启保留。

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// ---------- 采样 ----------

type statPoint struct {
	T  int64 `json:"t"`  // unix 秒
	Up int64 `json:"up"` // 累计上传字节
	Dn int64 `json:"dn"` // 累计下载字节
	Cn int64 `json:"cn"` // 累计连接数
}

type statDay struct {
	Up int64 `json:"up"`
	Dn int64 `json:"dn"`
	Cn int64 `json:"cn"`
}

// aggDay 是「流量洞察」用的当日聚合：按终端 / 出站节点 / 访问目标分别累计。
type aggDay struct {
	Terms map[string]statDay `json:"terms"`
	Nodes map[string]statDay `json:"nodes"`
	Hosts map[string]statDay `json:"hosts"`
}

func newAggDay() *aggDay {
	return &aggDay{Terms: map[string]statDay{}, Nodes: map[string]statDay{}, Hosts: map[string]statDay{}}
}

type statStore struct {
	Samples []statPoint        `json:"samples"` // 最近 24 小时，1 分钟一个点
	Days    map[string]statDay `json:"days"`    // 最近 31 天
	Agg     map[string]*aggDay `json:"agg"`     // 日期 → 终端/节点/目标聚合
}

var (
	statMu    sync.Mutex
	statCache *statStore
	// 上一次采样的累计值，用来算日增量
	lastStat statPoint
)

func statPath() string { return filepath.Join(store.DataDir(), "stats.json") }

func loadStats() *statStore {
	if statCache != nil {
		return statCache
	}
	st := &statStore{Days: map[string]statDay{}, Agg: map[string]*aggDay{}}
	if b, err := os.ReadFile(statPath()); err == nil {
		_ = json.Unmarshal(b, st)
	}
	if st.Days == nil {
		st.Days = map[string]statDay{}
	}
	if st.Agg == nil {
		st.Agg = map[string]*aggDay{}
	}
	statCache = st
	return st
}

func saveStats(st *statStore) {
	statMu.Lock()
	defer statMu.Unlock()
	if len(st.Samples) > 1500 {
		st.Samples = st.Samples[len(st.Samples)-1500:]
	}
	b, err := json.Marshal(st)
	if err != nil {
		return
	}
	tmp := statPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, statPath())
}

// StartSampler 每分钟记一次内核的连接与流量累计值，顺手滚成日统计。
func StartSampler() {
	go func() {
		t := time.NewTicker(time.Minute)
		for {
			sampleOnce()
			<-t.C
		}
	}()
}

func sampleOnce() {
	tot, ok := clashTotals()
	if !ok {
		return
	}
	now := time.Now()
	p := statPoint{T: now.Unix(), Up: tot.Up, Dn: tot.Dn, Cn: tot.Cn}
	st := loadStats()
	st.Samples = append(st.Samples, p)
	// 日增量：累计值只会增长，回退（内核重启清零）就按当前值算
	day := now.Format("2006-01-02")
	d := st.Days[day]
	if lastStat.T > 0 && p.Up >= lastStat.Up {
		d.Up += p.Up - lastStat.Up
	}
	if lastStat.T > 0 && p.Dn >= lastStat.Dn {
		d.Dn += p.Dn - lastStat.Dn
	}
	d.Cn = p.Cn
	// 只保留 31 天，按日期排序截断
	if len(st.Days) > 40 {
		keys := make([]string, 0, len(st.Days))
		for k := range st.Days {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys[:len(keys)-31] {
			delete(st.Days, k)
		}
	}
	st.Days[day] = d
	lastStat = p
	aggSample(st, day)
	saveStats(st)
}

// ---------- 按终端 / 节点 / 目标的当日聚合 ----------

type connSeen struct{ up, dn int64 }

var (
	aggMu   sync.Mutex
	aggSeen = map[string]connSeen{}
)

// countDirectTraffic 读「统计直连流量」开关（前端面板里的设置）。
func countDirectTraffic() bool {
	s, err := store.Load()
	if err != nil || s == nil {
		return false
	}
	return s.UI.CountDirect
}

func addDay(m map[string]statDay, key string, up, dn, cn int64) {
	if key == "" {
		return
	}
	d := m[key]
	d.Up += up
	d.Dn += dn
	d.Cn += cn
	m[key] = d
}

// aggSample 把每条连接「新长出来的字节」累加到当天的终端 / 节点 / 目标表里。
// /connections 给的是每条连接的累计值，所以要用上一次读到的字节数求差。
func aggSample(st *statStore, day string) {
	var out struct {
		Connections []struct {
			ID       string         `json:"id"`
			Metadata map[string]any `json:"metadata"`
			Upload   int64          `json:"upload"`
			Download int64          `json:"download"`
			Chains   []string       `json:"chains"`
		} `json:"connections"`
	}
	if err := clashGetJSON("/connections", &out); err != nil {
		return
	}
	aggMu.Lock()
	defer aggMu.Unlock()
	a := st.Agg[day]
	if a == nil {
		a = newAggDay()
		st.Agg[day] = a
	}
	seen := make(map[string]connSeen, len(out.Connections))
	direct := countDirectTraffic()
	for _, c := range out.Connections {
		prev, known := aggSeen[c.ID]
		seen[c.ID] = connSeen{up: c.Upload, dn: c.Download}
		du, dd := c.Upload-prev.up, c.Download-prev.dn
		if !known {
			du, dd = c.Upload, c.Download
		}
		if du < 0 {
			du = 0
		}
		if dd < 0 {
			dd = 0
		}
		if du == 0 && dd == 0 && known {
			continue
		}
		node := ""
		if len(c.Chains) > 0 {
			node = c.Chains[len(c.Chains)-1]
		}
		// 直连 / 拒绝的流量默认不计入洞察（可在设置里打开「统计直连流量」）。
		if !direct && isDirectName(node) {
			continue
		}
		str := func(k string) string {
			if v, ok := c.Metadata[k].(string); ok {
				return v
			}
			return ""
		}
		term := firstNonEmpty(str("sourceIP"), "本机")
		host := firstNonEmpty(str("host"), str("destinationIP"), str("destinationHost"))
		var newConn int64
		if !known {
			newConn = 1
		}
		addDay(a.Terms, term, du, dd, newConn)
		addDay(a.Nodes, node, du, dd, newConn)
		addDay(a.Hosts, host, du, dd, newConn)
	}
	aggSeen = seen
}

func isDirectName(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "", "DIRECT", "直连", "REJECT", "拒绝", "BLOCK":
		return true
	}
	return false
}

type totals struct {
	Up, Dn, Cn int64
	Terms      int // 当前有活动连接的终端数（按源 IP 去重）
}

// clashTotals 从 Clash API 的 /connections 里读累计流量、当前连接数与活跃终端数（两个内核都实现了这个接口）。
func clashTotals() (totals, bool) {
	var out struct {
		DownloadTotal int64 `json:"downloadTotal"`
		UploadTotal   int64 `json:"uploadTotal"`
		Connections   []struct {
			Metadata map[string]any `json:"metadata"`
		} `json:"connections"`
	}
	if err := clashGetJSON("/connections", &out); err != nil {
		return totals{}, false
	}
	terms := map[string]bool{}
	for _, c := range out.Connections {
		if v, ok := c.Metadata["sourceIP"].(string); ok && v != "" {
			terms[v] = true
		}
	}
	return totals{Up: out.UploadTotal, Dn: out.DownloadTotal, Cn: int64(len(out.Connections)), Terms: len(terms)}, true
}

func clashGetJSON(path string, out any) error {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://" + core.ClashAPI + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

// ---------- 硬件 ----------

type cpuTimes struct{ idle, total uint64 }

func readCPU() cpuTimes {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuTimes{}
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		var total, idle uint64
		for i, v := range fields {
			n, _ := strconv.ParseUint(v, 10, 64)
			total += n
			if i == 3 || i == 4 { // idle + iowait
				idle += n
			}
		}
		return cpuTimes{idle: idle, total: total}
	}
	return cpuTimes{}
}

// readCPUAll 读每个逻辑核的累计时间（cpu0、cpu1…），用于侧栏与概览的「CPU0-3」小卡。
func readCPUAll() []cpuTimes {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []cpuTimes
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu") || strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		var total, idle uint64
		for i, v := range fields[1:] {
			n, _ := strconv.ParseUint(v, 10, 64)
			total += n
			if i == 3 || i == 4 {
				idle += n
			}
		}
		out = append(out, cpuTimes{idle: idle, total: total})
	}
	return out
}

var (
	pcMu     sync.Mutex
	pcPrev   []cpuTimes
	pcPrevAt time.Time
	pcPct    []float64
)

// perCorePct 返回每个逻辑核最近一次采样算出的使用率（两次读取之间求差）。
func perCorePct() []float64 {
	pcMu.Lock()
	defer pcMu.Unlock()
	cur := readCPUAll()
	now := time.Now()
	if len(cur) == len(pcPrev) && now.Sub(pcPrevAt) > 400*time.Millisecond {
		pct := make([]float64, len(cur))
		for i := range cur {
			dt := float64(cur[i].total - pcPrev[i].total)
			di := float64(cur[i].idle - pcPrev[i].idle)
			if dt > 0 {
				pct[i] = (dt - di) / dt * 100
				if pct[i] < 0 {
					pct[i] = 0
				}
			} else if i < len(pcPct) {
				pct[i] = pcPct[i]
			}
		}
		pcPct = pct
	} else if len(pcPct) != len(cur) {
		pcPct = make([]float64, len(cur))
	}
	pcPrev, pcPrevAt = cur, now
	out := make([]float64, len(pcPct))
	copy(out, pcPct)
	return out
}

func memInfo() (total, avail uint64) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			total = v * 1024
		case "MemAvailable:":
			avail = v * 1024
		}
	}
	return total, avail
}

// coreRSS 找当前内核进程的常驻内存（读 /proc，不 exec，路由器上开销小）。
func coreRSS(kind string) uint64 {
	name := "sing-box"
	if kind == store.CoreMihomo {
		name = "mihomo"
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		cmd, err := os.ReadFile(filepath.Join("/proc", e.Name(), "cmdline"))
		if err != nil || !strings.Contains(string(cmd), name) {
			continue
		}
		st, err := os.ReadFile(filepath.Join("/proc", e.Name(), "status"))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(st), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					kb, _ := strconv.ParseUint(f[1], 10, 64)
					return kb * 1024
				}
			}
		}
	}
	return 0
}

func uptimeSec() int64 {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(b))
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(f[0], 64)
	return int64(v)
}

var (
	cpuPrev   cpuTimes
	cpuPrevAt time.Time
	cpuMu     sync.Mutex
	cpuPct    float64
)

// cpuPercent 返回最近一次采样算出来的 CPU 使用率（两次读取之间求差）。
func cpuPercent() float64 {
	cpuMu.Lock()
	defer cpuMu.Unlock()
	cur := readCPU()
	now := time.Now()
	if cpuPrev.total > 0 && cur.total > cpuPrev.total && now.Sub(cpuPrevAt) > 300*time.Millisecond {
		dt := float64(cur.total - cpuPrev.total)
		di := float64(cur.idle - cpuPrev.idle)
		if dt > 0 {
			cpuPct = (dt - di) / dt * 100
		}
	}
	cpuPrev, cpuPrevAt = cur, now
	return cpuPct
}

// ---------- HTTP ----------

func (sv *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	kind := store.NormalizeCore(s.Core)
	tot, running := clashTotals()

	statMu.Lock()
	st := loadStats()
	samples := make([]statPoint, len(st.Samples))
	copy(samples, st.Samples)
	days := make(map[string]statDay, len(st.Days))
	for k, v := range st.Days {
		days[k] = v
	}
	statMu.Unlock()

	// 31 天柱状图：补齐没有记录的日期
	dayList := make([]map[string]any, 0, 31)
	for i := 30; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		v := days[d]
		dayList = append(dayList, map[string]any{"date": d, "up": v.Up, "dn": v.Dn})
	}
	// 24 小时曲线
	series := make([]map[string]any, 0, len(samples))
	for _, p := range samples {
		series = append(series, map[string]any{"t": p.T, "up": p.Up, "dn": p.Dn})
	}

	rates := sv.rateSnapshot()
	total, avail := memInfo()
	pct := cpuPercent()
	// 当日按小时的进出流量（用最近 24 小时的采样点差值算，只保留今天的）
	hours := make([]map[string]any, 24)
	for i := range hours {
		hours[i] = map[string]any{"h": i, "up": int64(0), "dn": int64(0)}
	}
	todayKey := time.Now().Format("2006-01-02")
	for i := 1; i < len(samples); i++ {
		a, b := samples[i-1], samples[i]
		if b.Up < a.Up || b.Dn < a.Dn {
			continue
		}
		at := time.Unix(b.T, 0)
		if at.Format("2006-01-02") != todayKey {
			continue
		}
		h := at.Hour()
		hours[h]["up"] = hours[h]["up"].(int64) + (b.Up - a.Up)
		hours[h]["dn"] = hours[h]["dn"].(int64) + (b.Dn - a.Dn)
	}
	// 当日按终端 / 节点 / 目标的聚合表
	agg := newAggDay()
	statMu.Lock()
	if v := loadStats().Agg[todayKey]; v != nil {
		agg = v
	}
	statMu.Unlock()
	resp := map[string]any{
		"running": running,
		"core":    kind,
		"cpu":     map[string]any{"pct": pct, "cores": runtimeCores(), "per": perCorePct()},
		"mem": map[string]any{
			"total": total, "free": avail, "used": total - avail,
			"core": coreRSS(kind), "pct": pct,
		},
		"uptime":  uptimeSec(),
		"conn":    map[string]any{"now": tot.Cn, "total": tot.Cn, "terms": tot.Terms},
		"traffic": map[string]any{"up": tot.Up, "dn": tot.Dn, "rate_up": rates.Up, "rate_dn": rates.Dn},
		"days":    dayList,
		"daymap":  days,
		"series":  series,
		"hours":   hours,
		"agg":     agg,
		"today":   days[todayKey],
		"nodes":   len(s.Nodes),
	}
	writeJSON(w, 200, resp)
}

func runtimeCores() int {
	n := 0
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "processor") {
				n++
			}
		}
	}
	if n == 0 {
		n = 1
	}
	return n
}

// rateSnapshot 用两次 /connections 的差值算进/出速率（面板自己缓存上一次读数）。
var (
	rateMu   sync.Mutex
	ratePrev totals
	rateAt   time.Time
	rateUp   float64
	rateDn   float64
)

func (sv *Server) rateSnapshot() struct{ Up, Dn float64 } {
	tot, ok := clashTotals()
	rateMu.Lock()
	defer rateMu.Unlock()
	now := time.Now()
	if ok && ratePrev.Cn >= 0 && now.Sub(rateAt) > 200*time.Millisecond && tot.Dn >= ratePrev.Dn {
		dt := now.Sub(rateAt).Seconds()
		rateDn = float64(tot.Dn-ratePrev.Dn) / dt
		rateUp = float64(tot.Up-ratePrev.Up) / dt
	}
	if ok {
		ratePrev, rateAt = tot, now
	}
	return struct{ Up, Dn float64 }{rateUp, rateDn}
}

// probeTargets 是概览页「网络状态」那一排探测目标。
var probeTargets = []struct {
	Name string
	URL  string
}{
	{"百度", "http://www.baidu.com/generate_204"},
	{"Google", "http://www.gstatic.com/generate_204"},
	{"OpenAI", "https://api.openai.com"},
	{"Telegram", "https://telegram.org"},
}

// handleProbes 经当前策略组真发一次请求，拿每个目标的延迟（内核没跑就返回 -1）。
func (sv *Server) handleProbes(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	items := make([]map[string]any, len(probeTargets))
	var wg sync.WaitGroup
	for i, t := range probeTargets {
		wg.Add(1)
		go func(i int, name, target string) {
			defer wg.Done()
			u := "http://" + core.ClashAPI + "/proxies/proxy/delay?timeout=5000&url=" + urlEscape(target)
			c := http.Client{Timeout: 8 * time.Second}
			ms := -1
			if resp, err := c.Get(u); err == nil {
				var out struct {
					Delay int `json:"delay"`
				}
				b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
				resp.Body.Close()
				if resp.StatusCode < 300 && json.Unmarshal(b, &out) == nil && out.Delay > 0 {
					ms = out.Delay
				}
			}
			items[i] = map[string]any{"name": name, "ms": ms}
		}(i, t.Name, t.URL)
	}
	wg.Wait()
	writeJSON(w, 200, map[string]any{"items": items})
}

func urlEscape(s string) string {
	r := strings.NewReplacer(":", "%3A", "/", "%2F", "?", "%3F", "&", "%26", "=", "%3D")
	return r.Replace(s)
}

// handleConns 返回连接明细（按进站速率排序），并支持关闭单条连接。
func (sv *Server) handleConns(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete || r.Method == http.MethodPost {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			var req struct {
				ID string `json:"id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			id = req.ID
		}
		if id == "" {
			writeJSON(w, 400, map[string]any{"error": "缺少连接 ID"})
			return
		}
		req, _ := http.NewRequest(http.MethodDelete, "http://"+core.ClashAPI+"/connections/"+id, nil)
		c := http.Client{Timeout: 3 * time.Second}
		if resp, err := c.Do(req); err != nil {
			writeJSON(w, 502, map[string]any{"error": "关闭失败：" + err.Error()})
			return
		} else {
			resp.Body.Close()
		}
		writeJSON(w, 200, map[string]any{"ok": true})
		return
	}

	var out struct {
		DownloadTotal int64 `json:"downloadTotal"`
		UploadTotal   int64 `json:"uploadTotal"`
		Connections   []struct {
			ID       string            `json:"id"`
			Metadata map[string]any    `json:"metadata"`
			Upload   int64             `json:"upload"`
			Download int64             `json:"download"`
			Start    string            `json:"start"`
			Chains   []string          `json:"chains"`
			Rule     string            `json:"rule"`
			RulePay  string            `json:"rulePayload"`
			Extra    map[string]string `json:"extra"`
		} `json:"connections"`
	}
	if err := clashGetJSON("/connections", &out); err != nil {
		writeJSON(w, 200, map[string]any{"conns": []any{}, "running": false, "error": "内核没在运行"})
		return
	}
	_ = sv.reload()
	termNames := sv.settings().UI.TermNames

	list := make([]map[string]any, 0, len(out.Connections))
	for _, c := range out.Connections {
		md := c.Metadata
		str := func(k string) string {
			if v, ok := md[k].(string); ok {
				return v
			}
			return ""
		}
		chain := ""
		if len(c.Chains) > 0 {
			// 链尾是实际出站（节点名），比链头的组名有用
			chain = c.Chains[len(c.Chains)-1]
		}
		list = append(list, map[string]any{
			"id":      c.ID,
			"host":    firstNonEmpty(str("host"), str("destinationIP")),
			"ip":      str("destinationIP"),
			"port":    str("destinationPort"),
			"network": str("network"),
			"type":    str("type"),
			"source":  str("sourceIP"),
			"sname":   termNameOf(termNames, str("sourceIP")),
			"mac":     termMacOf(str("sourceIP")),
			"process": str("processPath"),
			"chain":   chain,
			"rule":    c.Rule,
			"payload": c.RulePay,
			"up":      c.Upload,
			"down":    c.Download,
			"start":   c.Start,
			"inbound": str("inboundName"),
		})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i]["down"].(int64) > list[j]["down"].(int64)
	})
	writeJSON(w, 200, map[string]any{
		"conns": list, "running": true,
		"up": out.UploadTotal, "down": out.DownloadTotal,
	})
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// handleGroups 按订阅分组统计节点：可用数、平均延迟、评分。
func (sv *Server) handleGroups(w http.ResponseWriter, r *http.Request) {
	_ = sv.reload()
	s := sv.settings()
	lat := store.LoadLatency()
	type agg struct {
		name              string
		total, ok         int
		sum               int64
		cnt               int
		updated, disabled bool
	}
	order := []string{}
	m := map[string]*agg{}
	for _, n := range s.Nodes {
		src := n.Source
		if src == "" {
			src = "未分组"
		}
		a := m[src]
		if a == nil {
			a = &agg{name: src}
			m[src] = a
			order = append(order, src)
		}
		a.total++
		l := lat[n.Tag]
		if l.Effective() < 1<<20 {
			a.ok++
			a.sum += int64(l.Effective())
			a.cnt++
		}
	}
	list := make([]map[string]any, 0, len(order))
	for _, name := range order {
		a := m[name]
		avg := 0
		if a.cnt > 0 {
			avg = int(a.sum / int64(a.cnt))
		}
		// 评分：可用率 70 分 + 延迟 30 分（<=100ms 满分，>800ms 归零）
		score := 0
		if a.total > 0 {
			score = int(float64(a.ok) / float64(a.total) * 70)
		}
		if avg > 0 && avg <= 800 {
			score += int((800 - float64(avg)) / 700 * 30)
		}
		if score > 100 {
			score = 100
		}
		list = append(list, map[string]any{
			"name": name, "total": a.total, "ok": a.ok, "avg_ms": avg, "score": score,
		})
	}
	sort.SliceStable(list, func(i, j int) bool {
		return list[i]["score"].(int) > list[j]["score"].(int)
	})
	writeJSON(w, 200, map[string]any{"groups": list, "count": len(s.Nodes)})
}

// termNameOf / termMacOf 是 ResolveTermName 的薄封装，供连接列表与日志复用。
func termNameOf(list []store.TermName, ip string) string {
	n, _ := ResolveTermName(list, ip)
	return n
}

func termMacOf(ip string) string {
	_, m := ResolveTermName(nil, ip)
	return m
}
