package panel

// DNS 解析流水：面板自己当一层 DNS 中继（UDP + TCP）。
//
// 为什么这么做：mihomo / sing-box 在 info 级日志里不输出逐条解析记录，
// 想看到「谁查了什么、解析成什么、花了多久」只能自己过一遍流量。
// 所以内核只监听 127.0.0.1:<端口+100>，公网端口由面板中继接管：
// 中继把原始报文转给内核，同时在内存里记一条流水（3 分钟、最多 2000 条，不落盘）。

import (
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/svc"
)

// DNSQuery 是一条解析流水。
type DNSQuery struct {
	At      string `json:"at"`
	Domain  string `json:"domain"`
	Type    string `json:"type"`
	Result  string `json:"result"`
	Client  string `json:"client"`
	Term    string `json:"term"`
	Hit     string `json:"hit"`
	Ms      int64  `json:"ms"`
	Blocked bool   `json:"blocked"`
	Rcode   int    `json:"rcode"`
}

var (
	dnsQMu   sync.Mutex
	dnsQList []DNSQuery

	relayMu     sync.Mutex
	relayUDP    *net.UDPConn
	relayTCP    net.Listener
	relayTarget string
	relayOn     bool
	relayErr    string
	relayGen    int // 中继代次：老一轮 goroutine 退出时不误判新一轮
)

const (
	dnsQueryTTL = 3 * time.Minute
	dnsQueryMax = 2000
)

// pushDNSQuery 把一条流水塞进环形缓冲，顺手丢掉超时和超量的旧记录。
func pushDNSQuery(q DNSQuery) {
	dnsQMu.Lock()
	dnsQList = append(dnsQList, q)
	cut := time.Now().Add(-dnsQueryTTL)
	keep := dnsQList[:0]
	for _, it := range dnsQList {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", it.At, time.Local)
		if err != nil || t.After(cut) {
			keep = append(keep, it)
		}
	}
	if len(keep) > dnsQueryMax {
		keep = keep[len(keep)-dnsQueryMax:]
	}
	dnsQList = keep
	dnsQMu.Unlock()
}

// snapshotDNSQueries 返回倒序（最新在前）的流水快照。
func snapshotDNSQueries() []DNSQuery {
	dnsQMu.Lock()
	out := make([]DNSQuery, 0, len(dnsQList))
	cut := time.Now().Add(-dnsQueryTTL)
	for _, it := range dnsQList {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", it.At, time.Local)
		if err == nil && !t.After(cut) {
			continue
		}
		out = append(out, it)
	}
	dnsQMu.Unlock()
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// StartDNSRelay 按当前设置启动（或停掉）DNS 中继。面板启动时调一次，
// 每次保存 DNS 设置后也会调，让端口 / 开关改动立即生效。
func StartDNSRelay() {
	relayMu.Lock()
	defer relayMu.Unlock()
	startRelayLocked()
}

func startRelayLocked() {
	s, err := store.Load()
	if err != nil {
		return
	}
	d := s.DNS
	closeRelayLocked()
	if !d.Capture || !(d.Hijack || d.Listen53) {
		relayOn = false
		relayErr = ""
		return
	}
	// sing-box 不提供「拿一个端口当 DNS 服务」的能力（DNS 只服务经 tun/重定向进来的查询），
	// 面板要是把 7853 抢过去，转发目标上没人听，局域网解析会直接黑洞 —— 所以直接不接管。
	if store.NormalizeCore(s.Core) == store.CoreSingBox {
		relayOn = false
		relayErr = "当前内核是 sing-box：它只在 tun/重定向链路里处理 DNS，没有独立监听端口可用，解析流水不可用（不影响上网）"
		return
	}
	port := d.Port
	target := "127.0.0.1:" + strconv.Itoa(d.CorePort())
	udp, err := listenUDP(port)
	if err != nil {
		// 自愈第一步：端口可能被内核自己占着（上次面板退出时把公网端口交还过内核），
		// 先把内核改回只听 127.0.0.1:<端口+100>，再抢回公网端口。
		if reclaimKernelPort(s) {
			udp, err = listenUDP(port)
		}
	}
	if err != nil {
		// 自愈：中继占不到端口就回落成「不采集」，把公网端口交回内核自己听，
		// 否则内核还盯着 127.0.0.1:<端口+100>，局域网解析会直接断。
		fallbackToCoreLocked("UDP " + strconv.Itoa(port) + " 端口占用：" + err.Error())
		return
	}
	tcp, terr := net.Listen("tcp", ":"+strconv.Itoa(port))
	relayUDP, relayTCP, relayTarget = udp, tcp, target
	relayOn = true
	relayErr = ""
	relayGen++
	gen := relayGen
	// 中继抢到公网端口后，把内核配置落成「只听 127.0.0.1:<端口+100>」，
	// 这样内核下次重启也不会跟中继抢 7853。
	_ = core.WriteConfig(s)
	go relayUDPLoop(udp, target, gen)
	if terr == nil {
		go relayTCPLoop(tcp, target, gen)
	} else {
		relayErr = "TCP 端口未监听（" + terr.Error() + "），只影响走 TCP 的 DNS"
	}
	startWatchdog()
}

func listenUDP(port int) (*net.UDPConn, error) {
	return net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4zero, Port: port})
}

// reclaimKernelPort 让内核退回只监听 127.0.0.1:<端口+100>，把公网端口让给中继。
func reclaimKernelPort(s *store.Settings) bool {
	if err := core.WriteConfig(s); err != nil {
		return false
	}
	_ = svc.CoreRestart()
	time.Sleep(600 * time.Millisecond) // 等内核让出端口
	return true
}

// ShutdownDNSRelay 面板退出前调用：把公网 DNS 端口交还内核。
// 不改设置里的采集开关，下次面板起来会自己再抢回来。
func ShutdownDNSRelay() {
	relayMu.Lock()
	wasOn := relayOn
	closeRelayLocked()
	relayOn = false
	relayMu.Unlock()
	if !wasOn {
		return
	}
	s, err := store.Load()
	if err != nil || !s.DNS.Capture {
		return
	}
	if err := core.WriteConfigNoCapture(s); err != nil {
		return
	}
	_ = svc.CoreRestart()
}

// fallbackToCoreLocked 把设置里的采集开关关掉，并让内核重新监听公网端口。
// 调用方必须已持有 relayMu。
func fallbackToCoreLocked(reason string) {
	relayOn = false
	relayErr = reason
	s, err := store.Load()
	if err != nil || !s.DNS.Capture {
		return
	}
	s.DNS.Capture = false
	if err := s.Save(); err != nil {
		relayErr = reason + "；回落失败（回写设置出错：" + err.Error() + "）"
		return
	}
	if err := core.WriteConfig(s); err != nil {
		relayErr = reason + "；回落失败（生成配置出错：" + err.Error() + "）"
		return
	}
	relayErr = reason + "；已自动关闭解析采集，公网端口交回内核，DNS 不会中断。"
	scheduleRecover()
	// 重启内核放在锁外，避免和 svc 内部状态互相等待
	go func() { _ = svc.CoreRestart() }()
}

var (
	recoverMu  sync.Mutex
	recovering bool
)

// scheduleRecover 回落之后在后台再试三次（间隔 30 秒），端口一空出来就自己恢复采集。
func scheduleRecover() {
	recoverMu.Lock()
	if recovering {
		recoverMu.Unlock()
		return
	}
	recovering = true
	recoverMu.Unlock()
	go func() {
		defer func() {
			recoverMu.Lock()
			recovering = false
			recoverMu.Unlock()
		}()
		for i := 0; i < 3; i++ {
			time.Sleep(30 * time.Second)
			s, err := store.Load()
			if err != nil || s.DNS.Capture || !(s.DNS.Hijack || s.DNS.Listen53) {
				return // 用户自己开回来了或者干脆关了，不再插手
			}
			s.DNS.Capture = true
			if err := s.Save(); err != nil {
				return
			}
			StartDNSRelay() // 还是起不来会再次回落，重试次数用完就停
			relayMu.Lock()
			on := relayOn
			relayMu.Unlock()
			if on {
				return
			}
		}
	}()
}

// markDead 记录某一代中继退出，交给看门狗重试。
func markDead(gen int, why string) {
	relayMu.Lock()
	if gen == relayGen {
		relayOn = false
		if relayErr == "" {
			relayErr = why
		}
	}
	relayMu.Unlock()
}

var watchOnce sync.Once

// startWatchdog 起一个轻量看门狗：采集中但中继没在听，就重试一次；再失败就回落。
func startWatchdog() {
	watchOnce.Do(func() {
		go func() {
			fails := 0
			for range time.Tick(20 * time.Second) {
				s, err := store.Load()
				if err != nil || !s.DNS.Capture {
					fails = 0
					continue
				}
				relayMu.Lock()
				alive := relayOn
				relayMu.Unlock()
				if alive {
					fails = 0
					continue
				}
				StartDNSRelay() // 内部失败会自动回落并停掉采集
				relayMu.Lock()
				up := relayOn
				relayMu.Unlock()
				if up {
					fails = 0
					continue
				}
				if fails++; fails >= 3 {
					// 连续三次起不来，说明端口一直被占，别再空转了
					relayMu.Lock()
					if reason := relayErr; reason == "" {
						relayErr = "中继多次启动失败，已停止重试"
					}
					relayMu.Unlock()
					return
				}
			}
		}()
	})
}

func closeRelayLocked() {
	if relayUDP != nil {
		_ = relayUDP.Close()
		relayUDP = nil
	}
	if relayTCP != nil {
		_ = relayTCP.Close()
		relayTCP = nil
	}
}

// RelayStatus 给前端看中继状态。
func RelayStatus() map[string]any {
	relayMu.Lock()
	defer relayMu.Unlock()
	return map[string]any{"on": relayOn, "error": relayErr, "target": relayTarget}
}

func relayUDPLoop(conn *net.UDPConn, target string, gen int) {
	buf := make([]byte, 4096)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			markDead(gen, "DNS 中继 UDP 监听已退出，正在重试…")
			return
		}
		pkt := make([]byte, n)
		copy(pkt, buf[:n])
		go func(pkt []byte, addr *net.UDPAddr) {
			start := time.Now()
			resp, err := dnsForward(pkt, target)
			if err == nil {
				_, _ = conn.WriteToUDP(resp, addr)
			}
			recordDNSQuery(pkt, resp, err, addr.IP.String(), start)
		}(pkt, addr)
	}
}

func relayTCPLoop(ln net.Listener, target string, gen int) {
	for {
		c, err := ln.Accept()
		if err != nil {
			markDead(gen, "DNS 中继 TCP 监听已退出，正在重试…")
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			host, _, _ := net.SplitHostPort(c.RemoteAddr().String())
			for {
				_ = c.SetReadDeadline(time.Now().Add(30 * time.Second))
				var hdr [2]byte
				if _, err := readFull(c, hdr[:]); err != nil {
					return
				}
				size := int(binary.BigEndian.Uint16(hdr[:]))
				if size <= 0 || size > 4096 {
					return
				}
				msg := make([]byte, size)
				if _, err := readFull(c, msg); err != nil {
					return
				}
				start := time.Now()
				resp, err := dnsForward(msg, target)
				if err != nil {
					return
				}
				out := make([]byte, 2+len(resp))
				binary.BigEndian.PutUint16(out[:2], uint16(len(resp)))
				copy(out[2:], resp)
				_ = c.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if _, err := c.Write(out); err != nil {
					return
				}
				recordDNSQuery(msg, resp, nil, host, start)
			}
		}(c)
	}
}

func readFull(c net.Conn, b []byte) (int, error) {
	got := 0
	for got < len(b) {
		n, err := c.Read(b[got:])
		got += n
		if err != nil {
			return got, err
		}
	}
	return got, nil
}

// dnsForward 把一条查询原样转给内核的 DNS。
func dnsForward(pkt []byte, target string) ([]byte, error) {
	conn, err := net.DialTimeout("udp", target, 4*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(pkt); err != nil {
		return nil, err
	}
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

// recordDNSQuery 解析问答报文，写一条流水。
func recordDNSQuery(q, resp []byte, err error, client string, start time.Time) {
	name, qtype, _ := dnsParseQuestion(q)
	item := DNSQuery{
		At:     time.Now().Format("2006-01-02 15:04:05"),
		Domain: name,
		Type:   dnsTypeName(qtype),
		Client: client,
		Ms:     time.Since(start).Milliseconds(),
	}
	if err != nil {
		item.Result = "超时 / 无响应"
		item.Blocked = true
		item.Hit = "上游无应答"
	} else {
		item.Rcode = int(resp[3] & 0x0f)
		answers := dnsParseAnswers(resp)
		switch item.Rcode {
		case 0:
			if len(answers) == 0 {
				item.Result = "空结果"
			} else {
				item.Result = strings.Join(answers, ", ")
				for _, a := range answers {
					if a == "0.0.0.0" || a == "::" {
						item.Blocked = true
						item.Hit = "名单拦截"
					}
				}
			}
		case 3:
			item.Result = "NXDOMAIN"
			item.Blocked = true
			item.Hit = "名单拦截"
		case 5:
			item.Result = "拒绝"
			item.Blocked = true
			item.Hit = "上游拒绝"
		default:
			item.Result = "rcode " + strconv.Itoa(item.Rcode)
		}
	}
	// 命中原因：FakeIP / 重写 / 直连，按当前设置判断，不额外查名单文件
	if s, err2 := store.Load(); err2 == nil {
		d := s.DNS
		if name != "" {
			if _, ipnet, e := net.ParseCIDR(d.FakeCIDR); e == nil && !item.Blocked {
				for _, a := range strings.Split(item.Result, ", ") {
					if ip := net.ParseIP(a); ip != nil && ipnet.Contains(ip) {
						item.Hit = "FakeIP"
					}
				}
			}
			if d.RewritesOn {
				for _, w := range d.Rewrites {
					if dnsGlobMatch(w.From, name) {
						item.Hit = "重写"
					}
				}
			}
		}
		item.Term, _ = ResolveTermName(s.UI.TermNames, client)
	}
	pushDNSQuery(item)
}

// dnsGlobMatch 支持 *.example.com 这种通配匹配。
func dnsGlobMatch(pat, name string) bool {
	pat = strings.ToLower(strings.TrimSpace(pat))
	name = strings.ToLower(strings.TrimSpace(name))
	if pat == "" || name == "" {
		return false
	}
	if strings.HasPrefix(pat, "*.") {
		return strings.HasSuffix(name, pat[1:]) || name == pat[2:]
	}
	return pat == name
}

// dnsParseQuestion 取出查询域名与类型。
func dnsParseQuestion(msg []byte) (string, int, bool) {
	if len(msg) < 13 {
		return "", 0, false
	}
	if int(msg[4])<<8|int(msg[5]) < 1 {
		return "", 0, false
	}
	i := 12
	var sb strings.Builder
	for i < len(msg) {
		l := int(msg[i])
		if l == 0 {
			i++
			break
		}
		if l&0xc0 == 0xc0 || i+1+l > len(msg) {
			return sb.String(), 0, false
		}
		sb.Write(msg[i+1 : i+1+l])
		sb.WriteByte('.')
		i += 1 + l
	}
	if i+4 > len(msg) {
		return strings.TrimSuffix(sb.String(), "."), 0, false
	}
	return strings.TrimSuffix(sb.String(), "."), int(msg[i])<<8 | int(msg[i+1]), true
}

// dnsParseAnswers 已由 v2_dns.go 提供（A/AAAA 解析），这里只补类型名映射。
func dnsTypeName(t int) string {
	switch t {
	case 1:
		return "A"
	case 2:
		return "NS"
	case 5:
		return "CNAME"
	case 6:
		return "SOA"
	case 12:
		return "PTR"
	case 15:
		return "MX"
	case 16:
		return "TXT"
	case 28:
		return "AAAA"
	case 33:
		return "SRV"
	case 65:
		return "HTTPS"
	case 64:
		return "SVCB"
	}
	return "TYPE" + strconv.Itoa(t)
}

// handleDNSQueries 处理 /api/v2/dns/queries：关键词 + 结果筛选 + 分页。
func (sv *Server) handleDNSQueries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	filter := strings.TrimSpace(r.URL.Query().Get("filter"))
	size := 10
	if v, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil && v >= 5 && v <= 100 {
		size = v
	}
	page := 1
	if v, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && v > 0 {
		page = v
	}
	all := snapshotDNSQueries()
	matched := make([]DNSQuery, 0, len(all))
	for _, it := range all {
		if q != "" {
			hay := strings.ToLower(it.Domain + " " + it.Result + " " + it.Client + " " + it.Term + " " + it.Hit)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		switch filter {
		case "blocked":
			if !it.Blocked {
				continue
			}
		case "fakeip":
			if it.Hit != "FakeIP" {
				continue
			}
		case "rewrite":
			if it.Hit != "重写" {
				continue
			}
		}
		matched = append(matched, it)
	}
	total := len(matched)
	pages := (total + size - 1) / size
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * size
	end := start + size
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	items := matched[start:end]
	if items == nil {
		items = []DNSQuery{}
	}
	writeJSON(w, 200, map[string]any{
		"items":  items,
		"total":  total,
		"page":   page,
		"pages":  pages,
		"size":   size,
		"window": "3 分钟",
		"cap":    dnsQueryMax,
		"relay":  RelayStatus(),
		"now":    time.Now().Format("2006-01-02 15:04:05"),
	})
}

// 让 json 包被用到（DNSQuery 里没有自定义序列化时也要保留导入）
var _ = json.Marshal
