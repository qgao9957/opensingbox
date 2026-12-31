package panel

// 连接页 → 日志页签的数据来源。
//
// 内核（sing-box / mihomo）通过 Clash API 的 /logs 流式吐日志，这里把它读进一个
// 纯内存的环形缓冲，只留最近 3 分钟——不落盘、重启即清空（用户在面板口径里定的）。
// 每条尽量拆成「终端 / 出站链路 / 目标 / 消息」几列，前端就不用再自己砍字符串。

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// LogLine 是一条内核日志。
type LogLine struct {
	T      int64  `json:"t"`      // unix 秒
	Level  string `json:"level"`  // info / warning / error / debug
	Module string `json:"module"` // tun / dns / inbound / outbound（从消息里猜的）
	Term   string `json:"term"`   // 来源地址（终端）
	Target string `json:"target"` // 目标域名或 IP:端口
	Chain  string `json:"chain"`  // 出站链路（命中的节点/组）
	Rule   string `json:"rule"`   // 命中的规则
	Msg    string `json:"msg"`
	Name   string `json:"name,omitempty"` // 终端名称映射后的显示名
}

// LogKeep 是内存里保留多久的日志。
const LogKeep = 3 * time.Minute

// logCap 是硬上限，防止内核疯狂刷日志把内存吃掉。
const logCap = 2000

var (
	logMu   sync.Mutex
	logBuf  []LogLine
	logSeen = map[string]int64{} // 去重：同一条日志可能同时来自日志流和日志文件
)

// StartLogCollector 起一个常驻协程读内核日志流，断了就退避重连。
func StartLogCollector() {
	go func() {
		backoff := time.Second
		for {
			err := logStream()
			if err != nil {
				time.Sleep(backoff)
				if backoff < 15*time.Second {
					backoff *= 2
				}
				continue
			}
			backoff = time.Second
			time.Sleep(500 * time.Millisecond)
		}
	}()
	// 两个家的内核在 info 级别都不一定吐连接日志（mihomo 1.19 起连接日志挪到了 debug），
	// 所以再补一路「连接事件」：轮询 /connections，把新出现的连接合成一条日志。
	// 这样日志页永远有内容，而且终端 / 目标 / 出站链路天然是结构化的。
	go connLogLoop()

	// 再补一路内核自己的日志文件（安装脚本把内核 stdout 落到 data/logs/core.log）。
	go fileLogLoop()

	// 顺带定时清掉过期条目，日志停了也不会一直留着。
	go func() {
		t := time.NewTicker(30 * time.Second)
		for range t.C {
			logMu.Lock()
			pruneLogs()
			logMu.Unlock()
		}
	}()
}

// logStream 连上 Clash API 的 /logs，一直读到流断为止。
func logStream() error {
	req, err := http.NewRequest(http.MethodGet, "http://"+core.ClashAPI+"/logs?level=info", nil)
	if err != nil {
		return err
	}
	c := &http.Client{}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return errBadStream
	}
	dec := json.NewDecoder(resp.Body)
	for {
		var ev struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		if err := dec.Decode(&ev); err != nil {
			return err
		}
		if ev.Payload == "" {
			continue
		}
		pushLog(parseLogLine(ev.Payload))
	}
}

type streamErr string

func (e streamErr) Error() string { return string(e) }

const errBadStream = streamErr("内核日志流不可用（内核没在运行，或 Clash API 没开）")

func pushLog(l LogLine) {
	if l.Msg == "" {
		return
	}
	k := l.Msg + "|" + l.Term + "|" + l.Target
	logMu.Lock()
	defer logMu.Unlock()
	if t, ok := logSeen[k]; ok && l.T-l.T < 3 && l.T-t >= 0 && l.T-t < 3 {
		return
	}
	logSeen[k] = l.T
	if len(logSeen) > 4000 {
		logSeen = map[string]int64{}
	}
	logBuf = append(logBuf, l)
	if len(logBuf) > logCap {
		logBuf = logBuf[len(logBuf)-logCap:]
	}
	pruneLogs()
}

// pruneLogs 丢掉超过 LogKeep 的条目（调用方自己加锁）。
func pruneLogs() {
	cut := time.Now().Add(-LogKeep).Unix()
	i := 0
	for i < len(logBuf) && logBuf[i].T < cut {
		i++
	}
	if i > 0 {
		logBuf = append(logBuf[:0], logBuf[i:]...)
	}
}

// parseLogLine 把内核的一行长日志拆成结构化字段。
// 见过的两种形态：
//
//	time="..." level=info msg="[TCP] 192.168.8.42:51234 --> www.google.com:443 match GeoSite(google) using 所有-自动[香港-01]"
//	time="..." level=error msg="[TCP] dial proxy (match DomainSuffix/gstatic.com) 127.0.0.1:34640 --> www.gstatic.com:80 error: ..."
var reMatchParen = regexp.MustCompile(`\(match ([^)]*)\)`)

func parseLogLine(p string) LogLine {
	l := LogLine{T: time.Now().Unix(), Msg: p, Level: "info"}
	if v := kvOf(p, "level"); v != "" {
		l.Level = v
	}
	msg := kvOf(p, "msg")
	if msg == "" {
		msg = p
	} else {
		l.Msg = msg
	}
	body := msg
	for _, tag := range []string{"[TCP] ", "[UDP] ", "[TCP]", "[UDP]"} {
		body = strings.TrimPrefix(body, tag)
	}
	if k := strings.Index(body, " --> "); k > 0 {
		left, right := body[:k], body[k+5:]
		// 目标就是箭头后第一个 token
		if f := strings.Fields(right); len(f) > 0 {
			l.Target = f[0]
		}
		// 「match X using Y」形态：来源在最前面
		if u := strings.Index(right, " using "); u > 0 {
			l.Chain = strings.TrimSpace(strings.Trim(right[u+7:], "[]"))
			head := right[:u]
			if m := strings.Index(head, "match "); m >= 0 {
				l.Rule = strings.TrimSpace(head[m+6:])
			}
			l.Term = strings.TrimSpace(left)
		} else {
			// 「dial <链路> (match 规则) <来源>」形态
			l.Term = strings.TrimSpace(left)
			if strings.HasPrefix(left, "dial ") {
				rest := strings.TrimPrefix(left, "dial ")
				if f := strings.Fields(rest); len(f) > 0 {
					l.Chain = f[0]
				}
				if m := reMatchParen.FindStringSubmatch(rest); len(m) == 2 {
					l.Rule = m[1]
					l.Term = strings.TrimSpace(reMatchParen.ReplaceAllString(rest, ""))
					if f := strings.Fields(l.Term); len(f) > 0 {
						l.Term = f[len(f)-1]
					}
				}
			}
		}
	}
	switch {
	case strings.Contains(msg, "[DNS]"), strings.Contains(msg, "dns: "), strings.Contains(msg, "cached "):
		l.Module = "dns"
	case strings.Contains(msg, "tun["), strings.Contains(msg, "tun-in"):
		l.Module = "tun"
	case l.Chain != "":
		l.Module = "outbound"
	default:
		l.Module = "inbound"
	}
	return l
}

// kvOf 取 logfmt 风格里的某个字段（带引号的也能取）。
func kvOf(s, key string) string {
	k := key + "="
	i := strings.Index(s, k)
	if i < 0 {
		return ""
	}
	rest := s[i+len(k):]
	if strings.HasPrefix(rest, "\"") {
		rest = rest[1:]
		if j := strings.Index(rest, "\""); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	if j := strings.Index(rest, " "); j >= 0 {
		return rest[:j]
	}
	return rest
}

// logsSnapshot 取当前缓冲（可按等级 / 关键字过滤，倒序返回最新的在前）。
func logsSnapshot(level, q string, limit int) ([]LogLine, int, int64) {
	logMu.Lock()
	pruneLogs()
	all := make([]LogLine, len(logBuf))
	copy(all, logBuf)
	logMu.Unlock()

	if limit <= 0 || limit > 1000 {
		limit = 300
	}
	q = strings.TrimSpace(q)
	out := make([]LogLine, 0, len(all))
	for _, l := range all {
		if level != "" && level != "all" && !levelOK(l.Level, level) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(l.Msg+" "+l.Term+" "+l.Target+" "+l.Chain), strings.ToLower(q)) {
			continue
		}
		out = append(out, l)
	}
	total := len(out)
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	// 倒序：最新的在最上面
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	var since int64
	if len(all) > 0 {
		since = all[0].T
	}
	return out, total, since
}

// handleV2Logs 返回内存里的最近日志（GET /api/v2/logs?level=&q=&lines=）。
func (sv *Server) handleV2Logs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("lines"))
	items, total, since := logsSnapshot(q.Get("level"), q.Get("q"), limit)
	// 顺手把终端地址换成用户起的名字（日志里的 Term 可能带端口，先剥掉）
	if names := sv.settings().UI.TermNames; len(names) > 0 {
		for i := range items {
			ip := items[i].Term
			if h, _, err := net.SplitHostPort(ip); err == nil {
				ip = h
			}
			if n, _ := ResolveTermName(names, ip); n != "" {
				items[i].Name = n
			}
		}
	}
	writeJSON(w, 200, map[string]any{
		"items": items, "total": total, "since": since,
		"keep_sec": int(LogKeep.Seconds()), "count": len(items),
	})
}

// connLogLoop 每 2 秒看一次连接列表，新连接就合成一行日志。
func connLogLoop() {
	seen := map[string]time.Time{}
	for {
		time.Sleep(time.Second)
		var out struct {
			Connections []struct {
				ID       string            `json:"id"`
				Metadata map[string]any    `json:"metadata"`
				Start    string            `json:"start"`
				Chains   []string          `json:"chains"`
				Rule     string            `json:"rule"`
				RulePay  string            `json:"rulePayload"`
				Extra    map[string]string `json:"extra"`
			} `json:"connections"`
		}
		if err := clashGetJSON("/connections", &out); err != nil {
			continue
		}
		now := time.Now()
		cut := now.Add(-LogKeep)
		for id, t := range seen {
			if t.Before(cut) {
				delete(seen, id)
			}
		}
		str := func(md map[string]any, k string) string {
			if v, ok := md[k].(string); ok {
				return v
			}
			return ""
		}
		for _, c := range out.Connections {
			if _, ok := seen[c.ID]; ok {
				continue
			}
			seen[c.ID] = now
			host := firstNonEmpty(str(c.Metadata, "host"), str(c.Metadata, "destinationIP"))
			if host == "" {
				continue
			}
			target := host + ":" + str(c.Metadata, "destinationPort")
			chain := ""
			if len(c.Chains) > 0 {
				chain = c.Chains[len(c.Chains)-1]
			}
			rule := c.Rule
			if c.RulePay != "" {
				rule += "(" + c.RulePay + ")"
			}
			proto := strings.ToUpper(str(c.Metadata, "network"))
			if proto == "" {
				proto = "TCP"
			}
			msg := "[" + proto + "] " + str(c.Metadata, "sourceIP") + " --> " + target
			if rule != "" {
				msg += " match " + rule
			}
			if chain != "" {
				msg += " using " + chain
			}
			stamp := now.Unix()
			if t, err := time.Parse(time.RFC3339, c.Start); err == nil {
				stamp = t.Unix()
			}
			pushLog(LogLine{
				T: stamp, Level: "info", Module: "inbound",
				Term: str(c.Metadata, "sourceIP"), Target: target,
				Chain: chain, Rule: rule, Msg: msg,
			})
		}
	}
}

// fileLogLoop 追 data/logs/core.log，把新增的行解析成结构化日志。
// 这条路径最完整：内核的连接日志、DNS、错误都会落到这里。
func fileLogLoop() {
	var off int64
	var lastSize int64
	for {
		time.Sleep(time.Second)
		path := store.CoreLogPath()
		fi, err := os.Stat(path)
		if err != nil {
			off, lastSize = 0, 0
			continue
		}
		// 日志被轮转/清空：从头再来
		if fi.Size() < lastSize {
			off = 0
		}
		lastSize = fi.Size()
		if fi.Size() == off {
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		if _, err := f.Seek(off, io.SeekStart); err != nil {
			f.Close()
			continue
		}
		buf := make([]byte, 256<<10)
		n, _ := f.Read(buf)
		f.Close()
		if n <= 0 {
			continue
		}
		chunk := buf[:n]
		// 只处理完整的行，半行留到下次
		if i := bytes.LastIndexByte(chunk, '\n'); i >= 0 {
			off += int64(i + 1)
			chunk = chunk[:i]
		} else {
			continue
		}
		for _, ln := range strings.Split(string(chunk), "\n") {
			ln = strings.TrimSpace(ln)
			if ln == "" {
				continue
			}
			pushLog(parseLogLine(ln))
		}
	}
}

// levelOK 按「至少这个等级」过滤：选 info 时只丢 debug，选 warning 时只留 warning/error。
func levelOK(actual, want string) bool {
	sev := func(v string) int {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "debug", "trace":
			return 0
		case "warning", "warn":
			return 2
		case "error", "fatal":
			return 3
		default:
			return 1 // info
		}
	}
	a, w := sev(actual), sev(want)
	if w == 0 {
		return true
	}
	return a >= w && a > 0
}
