package panel

// 面板自己当 DNS 转发器：sing-box 内核没有「拿一个端口当 DNS 服务」的能力，
// 局域网把 DNS 指向路由器 7853 时没人应答。这里让面板按「设置 → DNS」里的
// 上游、指定域名、重写、过滤名单自己把查询答掉，mihomo 下仍然转发给内核。
//
// 口径：FakeIP 依赖内核侧的假地址还原，面板这里给真实地址（页面上会注明）。

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// panelServing 判断当前内核是否需要面板自己应答 DNS。
func panelServing(s *store.Settings) bool {
	return store.NormalizeCore(s.Core) == store.CoreSingBox
}

// dnsUpTimeout 是单个上游的超时；列表里会依次尝试。
const dnsUpTimeout = 2500 * time.Millisecond

// dnsBudget 是一次解析的总预算，超了就先回 SERVFAIL，别让客户端干等。
const dnsBudget = 6 * time.Second

// socksProxy 是内核 mixed 入站地址：代理侧上游从这里出去，跟内核口径一致。
var socksProxy = "127.0.0.1:7890"

// panelResolve 处理一条查询，返回应答报文。
func panelResolve(pkt []byte) ([]byte, error) {
	s, err := store.Load()
	if err != nil {
		return nil, err
	}
	name, qtype, qend, ok := dnsParseQuestionFull(pkt)
	if !ok {
		return nil, errors.New("报文解析失败")
	}
	qname := strings.TrimSuffix(strings.ToLower(name), ".")
	d := s.DNS

	// 1) 重写：固定 IP 直接给；域名改写换成目标域名再去解析
	var fixed net.IP
	target := ""
	if d.RewritesOn && (qtype == 1 || qtype == 28) {
		for _, w := range d.Rewrites {
			if !w.On || strings.TrimSpace(w.From) == "" {
				continue
			}
			if !dnsGlobMatch(w.From, qname) {
				continue
			}
			if w.Mode == "ip" {
				if ip := net.ParseIP(strings.TrimSpace(w.To)); ip != nil {
					fixed = ip
					break
				}
				continue
			}
			if t := dnsRewriteTarget(w, qname); t != "" {
				target = t
				break
			}
		}
	}
	if fixed != nil {
		return dnsAnswerIP(pkt, qend, fixed, 60), nil
	}

	// 2) 过滤名单：命中就回 0.0.0.0 / ::（放行域名除外）
	if d.FilterOn && !dnsAllowHit(d.Allow, qname) && dnsFilterHit(d.Filters, qname) {
		block := net.IPv4zero
		if qtype == 28 {
			block = net.IPv6zero
		}
		if qtype != 1 && qtype != 28 {
			return dnsEmptyAnswer(pkt, qend), nil
		}
		return dnsAnswerIP(pkt, qend, block, 60), nil
	}

	// 3) 选上游：指定域名优先，其次按名单/模式分直连与代理
	ups, proxy := dnsPickUpstream(s, qname)
	query := pkt
	rewritten := false
	if target != "" {
		query = dnsWireFor(target, qtype)
		rewritten = true
	}
	// 两波一起起跑：第一波是选中的上游（可能是代理侧 DoH，卡住也不该拖死），
	// 第二波是「直连 + 公共 DNS」兜底。第一波先给它 dnsPref 的优先期，
	// 兜底先回来就等这 800ms，期内第一波成功就用第一波的，避免绕过代理导致污染。
	fallback := make([]store.DNSUp, 0, 6)
	for _, u := range d.DirUps {
		fallback = append(fallback, u)
	}
	for _, a := range []string{"223.5.5.5", "119.29.29.29"} {
		fallback = append(fallback, store.DNSUp{Addr: a})
	}
	resp, ok := racePriority(ups, proxy, fallback, query)
	if ok {
		if rewritten {
			return dnsRestore(pkt, qend, resp), nil
		}
		return resp, nil
	}
	return dnsServFail(pkt, qend), errors.New("DNS 上游全部不可用")
}

// dnsPref 是「第一波优先期」：代理侧慢一点也别立刻改用直连。
const dnsPref = 800 * time.Millisecond

// racePriority 两波并发，第一波在优先期内成功则优先采用。
func racePriority(first []store.DNSUp, proxy bool, second []store.DNSUp, query []byte) ([]byte, bool) {
	type res struct {
		wave int
		raw  []byte
	}
	ch := make(chan res, len(first)+len(second))
	fire := func(ups []store.DNSUp, proxy bool, wave int) {
		for _, up := range ups {
			go func(u store.DNSUp) {
				raw, err := dnsUpQuery(u, proxy, query)
				if err == nil && len(raw) >= 12 {
					ch <- res{wave, raw}
				}
			}(up)
		}
	}
	fire(first, proxy, 0)
	fire(second, false, 1)
	total := len(first) + len(second)
	if total == 0 {
		return nil, false
	}
	pref := time.After(dnsPref)
	overall := time.After(dnsBudget)
	var backup []byte
	for i := 0; i < total; i++ {
		select {
		case r := <-ch:
			if r.wave == 0 {
				return r.raw, true
			}
			if backup == nil {
				backup = r.raw
			}
		case <-pref:
			if backup != nil {
				return backup, true
			}
			pref = nil
		case <-overall:
			if backup != nil {
				return backup, true
			}
			return nil, false
		}
	}
	if backup != nil {
		return backup, true
	}
	return nil, false
}

// raceUps 并发问一组上游，先回来的成功应答胜出。
func raceUps(ups []store.DNSUp, proxy bool, query []byte) ([]byte, bool) {
	if len(ups) == 0 {
		return nil, false
	}
	type res struct {
		raw []byte
		err error
	}
	ch := make(chan res, len(ups))
	for _, up := range ups {
		go func(u store.DNSUp) {
			raw, err := dnsUpQuery(u, proxy, query)
			if err == nil && len(raw) < 12 {
				err = errors.New("应答为空")
			}
			ch <- res{raw, err}
		}(up)
	}
	deadline := time.After(dnsBudget)
	for i := 0; i < len(ups); i++ {
		select {
		case r := <-ch:
			if r.err == nil {
				return r.raw, true
			}
		case <-deadline:
			return nil, false
		}
	}
	return nil, false
}

// dnsRestore 把改写域名拿到的应答换成用户原本查的名字。
func dnsRestore(req []byte, qend int, resp []byte) []byte {
	ips := dnsParseAnswers(resp)
	if len(ips) == 0 {
		return dnsEmptyAnswer(req, qend)
	}
	ip := net.ParseIP(ips[0])
	if ip == nil {
		return dnsEmptyAnswer(req, qend)
	}
	return dnsAnswerIP(req, qend, ip, 60)
}

// ---------- 选路 ----------

func dnsPickUpstream(s *store.Settings, qname string) ([]store.DNSUp, bool) {
	d := s.DNS
	// 指定域名规则：按条目指定的上游走
	if d.RulesOn {
		for _, r := range d.Rules {
			if !r.On || len(r.Values) == 0 {
				continue
			}
			if !dnsRuleHit(r, qname) {
				continue
			}
			if len(r.Ups) > 0 {
				return r.Ups, dnsUpsAreProxy(d, r.Ups)
			}
			break
		}
	}
	for _, v := range s.Lists.ProxyDomains {
		if dnsSuffixHit(v, qname) {
			return d.ProxyUps, true
		}
	}
	for _, v := range s.Lists.DirectDomains {
		if dnsSuffixHit(v, qname) {
			return d.DirUps, false
		}
	}
	// 内网/局域网后缀一律走直连，免得把路由器自己的名字送去代理
	for _, suf := range []string{"lan", "local", "home", "home.arpa", "internal", "arpa"} {
		if dnsSuffixHit(suf, qname) {
			return d.DirUps, false
		}
	}
	if strings.TrimSpace(d.Direct) == "cn" || store.NormalizeMode(s.Mode) == store.ModeDirect {
		return d.DirUps, false
	}
	proxy := d.ProxyUps
	if len(proxy) == 0 {
		return d.DirUps, false
	}
	return proxy, true
}

// dnsUpsAreProxy 判断一组自定义上游里第一条是不是代理侧的。
func dnsUpsAreProxy(d store.DNS, ups []store.DNSUp) bool {
	if len(ups) == 0 {
		return false
	}
	want := ups[0].URL()
	for _, u := range d.ProxyUps {
		if u.URL() == want {
			return true
		}
	}
	return false
}

func dnsRuleHit(r store.DNSDomainRule, qname string) bool {
	for _, v := range r.Values {
		v = strings.ToLower(strings.TrimSpace(v))
		v = strings.TrimPrefix(v, "*.")
		v = strings.TrimPrefix(v, ".")
		if v == "" {
			continue
		}
		switch r.Match {
		case "domain":
			if qname == v {
				return true
			}
		case "keyword":
			if strings.Contains(qname, v) {
				return true
			}
		default:
			if dnsSuffixHit(v, qname) {
				return true
			}
		}
	}
	return false
}

// dnsSuffixHit 判断 qname 是否等于 v 或是 v 的子域名。
func dnsSuffixHit(v, qname string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.TrimPrefix(v, "+.")
	v = strings.TrimPrefix(v, "*.")
	v = strings.TrimPrefix(v, ".")
	if v == "" {
		return false
	}
	return qname == v || strings.HasSuffix(qname, "."+v)
}

func dnsAllowHit(allow []string, qname string) bool {
	for _, a := range allow {
		if dnsSuffixHit(a, qname) {
			return true
		}
	}
	return false
}

// dnsRewriteTarget 把 qname 按重写规则换成目标域名（支持 *.a → *.b 的前缀替换）。
func dnsRewriteTarget(w store.DNSRewrite, qname string) string {
	from := strings.ToLower(strings.TrimSpace(w.From))
	to := strings.TrimSpace(w.To)
	to = strings.TrimPrefix(strings.TrimPrefix(to, "*."), ".")
	if to == "" {
		return ""
	}
	if strings.HasPrefix(from, "*.") {
		base := strings.TrimPrefix(from, "*.")
		if qname == base {
			return to
		}
		if strings.HasSuffix(qname, "."+base) {
			return qname[:len(qname)-len(base)] + to
		}
		return ""
	}
	return to
}

// ---------- 过滤名单 ----------

var (
	filterMu    sync.Mutex
	filterSets  = map[string]map[string]bool{}
	filterStamp = map[string]string{}
)

// dnsFilterHit 判断域名是否命中任一启用名单（名单文件在 data/dns/flt-<id>.txt）。
func dnsFilterHit(filters []store.DNSFilter, qname string) bool {
	for _, f := range filters {
		if !f.On {
			continue
		}
		set := loadFilterSet(f.ID)
		for n := qname; ; {
			if set[n] {
				return true
			}
			i := strings.IndexByte(n, '.')
			if i < 0 {
				break
			}
			n = n[i+1:]
		}
	}
	return false
}

func loadFilterSet(id string) map[string]bool {
	path := filepath.Join(store.DataDir(), "dns", "flt-"+id+".txt")
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	stamp := strconv.FormatInt(st.ModTime().UnixNano(), 10) + ":" + strconv.FormatInt(st.Size(), 10)
	filterMu.Lock()
	defer filterMu.Unlock()
	if filterStamp[id] == stamp {
		return filterSets[id]
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	set := make(map[string]bool, 4096)
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.ToLower(strings.TrimSpace(line))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "*.")
		line = strings.TrimPrefix(line, ".")
		if line != "" {
			set[line] = true
		}
	}
	filterSets[id] = set
	filterStamp[id] = stamp
	return set
}

// ---------- 上游查询 ----------

func dnsUpQuery(up store.DNSUp, viaProxy bool, pkt []byte) ([]byte, error) {
	addr := strings.TrimSpace(up.Addr)
	if addr == "" {
		return nil, errors.New("上游地址为空")
	}
	switch strings.ToLower(up.Proto) {
	case "doh":
		return dnsQueryDoH(up, viaProxy, pkt)
	case "dot":
		return dnsQueryTLS(up, viaProxy, pkt)
	case "tcp":
		return dnsQueryStream(up, viaProxy, pkt, false)
	default:
		return dnsQueryUDP(up, viaProxy, pkt)
	}
}

func dnsQueryUDP(up store.DNSUp, viaProxy bool, pkt []byte) ([]byte, error) {
	host := up.HostPort()
	if viaProxy {
		return socksUDPExchange(socksProxy, host, pkt, dnsUpTimeout)
	}
	conn, err := net.DialTimeout("udp", host, dnsUpTimeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(dnsUpTimeout))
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

// dnsQueryStream 走 TCP（DNS over TCP，前面加两字节长度）。
func dnsQueryStream(up store.DNSUp, viaProxy bool, pkt []byte, tlsOn bool) ([]byte, error) {
	host := up.HostPort()
	var conn net.Conn
	var err error
	if viaProxy {
		conn, err = socksConnect(socksProxy, host, dnsUpTimeout)
	} else {
		conn, err = net.DialTimeout("tcp", host, dnsUpTimeout)
	}
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if tlsOn {
		server := host
		if h, _, e := net.SplitHostPort(host); e == nil {
			server = h
		}
		tc := tls.Client(conn, &tls.Config{ServerName: strings.Trim(server, "[]")})
		_ = tc.SetDeadline(time.Now().Add(dnsUpTimeout))
		if err := tc.Handshake(); err != nil {
			return nil, err
		}
		conn = tc
	}
	_ = conn.SetDeadline(time.Now().Add(dnsUpTimeout))
	out := make([]byte, 2+len(pkt))
	binary.BigEndian.PutUint16(out[:2], uint16(len(pkt)))
	copy(out[2:], pkt)
	if _, err := conn.Write(out); err != nil {
		return nil, err
	}
	var hdr [2]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(hdr[:]))
	if n <= 0 || n > 4096 {
		return nil, errors.New("上游应答长度异常")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func dnsQueryTLS(up store.DNSUp, viaProxy bool, pkt []byte) ([]byte, error) {
	if up.PortOr() == 0 {
		up.Port = 853
	}
	return dnsQueryStream(up, viaProxy, pkt, true)
}

func dnsQueryDoH(up store.DNSUp, viaProxy bool, pkt []byte) ([]byte, error) {
	url := up.URL()
	if i := strings.Index(url, "?"); i > 0 {
		url = url[:i]
	}
	sni := dohHost(up)
	tr := &http.Transport{}
	if sni != "" {
		tr.TLSClientConfig = &tls.Config{ServerName: sni}
	} else {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	if viaProxy {
		tr.Proxy = http.ProxyURL(urlProxy)
	}
	cli := &http.Client{Timeout: dnsUpTimeout, Transport: tr}
	ctx, cancel := context.WithTimeout(context.Background(), dnsUpTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(pkt))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/dns-message")
	req.Header.Set("accept", "application/dns-message")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, errors.New("DoH 返回 " + strconv.Itoa(resp.StatusCode))
	}
	if len(raw) < 12 {
		return nil, errors.New("DoH 应答为空")
	}
	return raw, nil
}

var urlProxy = mustURL("http://" + socksProxy)

func mustURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	return u
}

// ---------- SOCKS5：把代理侧上游送进内核 ----------

func socksConnect(proxyAddr, target string, timeout time.Duration) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", proxyAddr, timeout)
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		conn.Close()
		return nil, err
	}
	ack := make([]byte, 2)
	if _, err := io.ReadFull(conn, ack); err != nil || ack[1] != 0 {
		conn.Close()
		return nil, errors.New("SOCKS5 握手失败")
	}
	host, portText, err := net.SplitHostPort(target)
	if err != nil {
		conn.Close()
		return nil, err
	}
	port, _ := strconv.Atoi(portText)
	req := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			req = append(req, 0x01)
			req = append(req, v4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	req = append(req, byte(port>>8), byte(port))
	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, err
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		conn.Close()
		return nil, err
	}
	if head[1] != 0 {
		conn.Close()
		return nil, errors.New("SOCKS5 连接被拒绝")
	}
	skip := 0
	switch head[3] {
	case 0x01:
		skip = 4
	case 0x04:
		skip = 16
	case 0x03:
		b := make([]byte, 1)
		if _, err := io.ReadFull(conn, b); err != nil {
			conn.Close()
			return nil, err
		}
		skip = int(b[0])
	}
	if _, err := io.ReadFull(conn, make([]byte, skip+2)); err != nil {
		conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}

// socksUDPExchange 走 SOCKS5 UDP ASSOCIATE 发一次请求，拿第一个应答。
func socksUDPExchange(proxyAddr, target string, pkt []byte, timeout time.Duration) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", proxyAddr, timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		return nil, err
	}
	ack := make([]byte, 2)
	if _, err := io.ReadFull(conn, ack); err != nil || ack[1] != 0 {
		return nil, errors.New("SOCKS5 握手失败")
	}
	if _, err := conn.Write([]byte{0x05, 0x03, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return nil, err
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return nil, err
	}
	if head[1] != 0 {
		return nil, errors.New("SOCKS5 UDP 关联被拒绝")
	}
	var relayHost string
	switch head[3] {
	case 0x01:
		b := make([]byte, 4+2)
		if _, err := io.ReadFull(conn, b); err != nil {
			return nil, err
		}
		relayHost = net.IP(b[:4]).String() + ":" + strconv.Itoa(int(binary.BigEndian.Uint16(b[4:])))
	case 0x04:
		b := make([]byte, 16+2)
		if _, err := io.ReadFull(conn, b); err != nil {
			return nil, err
		}
		relayHost = net.IP(b[:16]).String() + ":" + strconv.Itoa(int(binary.BigEndian.Uint16(b[16:])))
	case 0x03:
		lb := make([]byte, 1)
		if _, err := io.ReadFull(conn, lb); err != nil {
			return nil, err
		}
		b := make([]byte, int(lb[0])+2)
		if _, err := io.ReadFull(conn, b); err != nil {
			return nil, err
		}
		relayHost = string(b[:len(b)-2]) + ":" + strconv.Itoa(int(binary.BigEndian.Uint16(b[len(b)-2:])))
	default:
		return nil, errors.New("SOCKS5 UDP 应答地址类型未知")
	}
	host, portText, err := net.SplitHostPort(target)
	if err != nil {
		return nil, err
	}
	port, _ := strconv.Atoi(portText)
	req := []byte{0x00, 0x00, 0x00}
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil {
		req = append(req, 0x01)
		req = append(req, ip.To4()...)
	} else {
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	req = append(req, byte(port>>8), byte(port))
	req = append(req, pkt...)

	udp, err := net.DialTimeout("udp", relayHost, timeout)
	if err != nil {
		return nil, err
	}
	defer udp.Close()
	_ = udp.SetDeadline(time.Now().Add(timeout))
	if _, err := udp.Write(req); err != nil {
		return nil, err
	}
	buf := make([]byte, 4096)
	n, err := udp.Read(buf)
	if err != nil {
		return nil, err
	}
	resp := buf[:n]
	if len(resp) < 5 {
		return nil, errors.New("SOCKS5 UDP 应答过短")
	}
	// 去掉 RSV(2) FRAG(1) ATYP(1) ADDR PORT 头
	off := 4
	switch resp[3] {
	case 0x01:
		off += 4
	case 0x04:
		off += 16
	case 0x03:
		off += 1 + int(resp[4])
	}
	off += 2
	if off >= len(resp) {
		return nil, errors.New("SOCKS5 UDP 应答异常")
	}
	return resp[off:], nil
}

// ---------- 报文构造 ----------

// dnsParseQuestionFull 解析问题段，返回问题结束偏移，方便原样回填。
func dnsParseQuestionFull(msg []byte) (string, int, int, bool) {
	if len(msg) < 12 {
		return "", 0, 0, false
	}
	i := 12
	var sb strings.Builder
	for {
		if i >= len(msg) {
			return "", 0, 0, false
		}
		l := int(msg[i])
		if l == 0 {
			i++
			break
		}
		if l&0xc0 == 0xc0 {
			return "", 0, 0, false
		}
		if i+1+l > len(msg) {
			return "", 0, 0, false
		}
		if sb.Len() > 0 {
			sb.WriteByte('.')
		}
		sb.Write(msg[i+1 : i+1+l])
		i += 1 + l
	}
	if i+4 > len(msg) {
		return "", 0, 0, false
	}
	qtype := int(binary.BigEndian.Uint16(msg[i : i+2]))
	return sb.String(), qtype, i + 4, true
}

// dnsAnswerIP 用原始问题段拼一条只有一条 A/AAAA 的应答。
func dnsAnswerIP(req []byte, qend int, ip net.IP, ttl uint32) []byte {
	out := make([]byte, 0, qend+32)
	out = append(out, req[0], req[1], 0x81, 0x80, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
	out = append(out, req[12:qend]...)
	out = append(out, 0xc0, 0x0c)
	if v4 := ip.To4(); v4 != nil {
		out = append(out, 0x00, 0x01, 0x00, 0x01)
		out = append(out, byte(ttl>>24), byte(ttl>>16)&0xff, byte(ttl>>8)&0xff, byte(ttl)&0xff)
		out = append(out, 0x00, 0x04)
		out = append(out, v4...)
		return out
	}
	v6 := ip.To16()
	if v6 == nil {
		v6 = net.IPv6zero
	}
	out = append(out, 0x00, 0x1c, 0x00, 0x01)
	out = append(out, byte(ttl>>24), byte(ttl>>16)&0xff, byte(ttl>>8)&0xff, byte(ttl)&0xff)
	out = append(out, 0x00, 0x10)
	out = append(out, v6...)
	return out
}

// dnsEmptyAnswer 回一条「成功但没有记录」的应答。
func dnsEmptyAnswer(req []byte, qend int) []byte {
	out := make([]byte, 0, qend+16)
	out = append(out, req[0], req[1], 0x81, 0x80, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00)
	out = append(out, req[12:qend]...)
	return out
}

// dnsServFail 回一条 SERVFAIL，让客户端尽快重试而不是干等超时。
func dnsServFail(req []byte, qend int) []byte {
	out := make([]byte, 0, qend+16)
	out = append(out, req[0], req[1], 0x81, 0x82, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00)
	out = append(out, req[12:qend]...)
	return out
}

// dnsWireFor 拼一条指定类型的查询报文（重写后用）。
func dnsWireFor(name string, qtype int) []byte {
	buf := []byte{0x12, 0x34, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	for _, part := range strings.Split(strings.Trim(name, "."), ".") {
		if part == "" {
			continue
		}
		if len(part) > 63 {
			part = part[:63]
		}
		buf = append(buf, byte(len(part)))
		buf = append(buf, part...)
	}
	buf = append(buf, 0x00, byte(qtype>>8), byte(qtype), 0x00, 0x01)
	return buf
}
