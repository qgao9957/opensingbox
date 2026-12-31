package panel

// 终端名称映射：把连接里那串 IP 换成「客厅电视」这种好认的名字。
//
// 匹配优先级（命中即停）：MAC > 精确 IP > eui64（IPv6 精确）> CIDR（前缀越长越优先）> 正则（按配置顺序）。
// MAC 最优先是因为 DHCP 重新分配地址后名字不会错乱；没配映射的设备原样显示 IP。

import (
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// ResolveTermName 按地址返回显示名与 MAC（没有就返回空串）。
func ResolveTermName(list []store.TermName, ip string) (string, string) {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return "", ""
	}
	mac := arpMacLookup(ip)
	if len(list) == 0 {
		return "", mac
	}
	if mac != "" {
		for _, t := range list {
			if t.Type == "mac" && strings.EqualFold(t.Value, mac) {
				return t.Name, mac
			}
		}
	}
	for _, t := range list {
		if t.Type == "ip" && t.Value == ip {
			return t.Name, mac
		}
	}
	if strings.Contains(ip, ":") {
		for _, t := range list {
			if t.Type == "eui64" && strings.EqualFold(t.Value, ip) {
				return t.Name, mac
			}
		}
	}
	best, bestName := -1, ""
	addr := net.ParseIP(ip)
	if addr != nil {
		for _, t := range list {
			if t.Type != "cidr" {
				continue
			}
			_, n, err := net.ParseCIDR(t.Value)
			if err != nil || !n.Contains(addr) {
				continue
			}
			pref, _ := n.Mask.Size()
			if pref > best {
				best, bestName = pref, t.Name
			}
		}
	}
	if bestName != "" {
		return bestName, mac
	}
	for _, t := range list {
		if t.Type != "regex" {
			continue
		}
		re, err := regexp.Compile(t.Value)
		if err != nil {
			continue
		}
		if re.MatchString(ip) {
			return t.Name, mac
		}
	}
	return "", mac
}

var (
	arpMu   sync.Mutex
	arpAt   time.Time
	arpMap  map[string]string
	arpOnce sync.Once
)

// arpMacLookup 读 /proc/net/arp 拿 IP→MAC，缓存 30 秒（每次刷新连接列表都会问一遍）。
func arpMacLookup(ip string) string {
	arpOnce.Do(func() { arpMap = map[string]string{} })
	arpMu.Lock()
	defer arpMu.Unlock()
	if time.Since(arpAt) > 30*time.Second {
		arpAt = time.Now()
		arpMap = map[string]string{}
		if b, err := os.ReadFile("/proc/net/arp"); err == nil {
			lines := strings.Split(string(b), "\n")
			for i, ln := range lines {
				if i == 0 {
					continue
				}
				f := strings.Fields(ln)
				if len(f) >= 4 && f[3] != "00:00:00:00:00:00" {
					arpMap[f[0]] = strings.ToLower(f[3])
				}
			}
		}
	}
	return arpMap[ip]
}
