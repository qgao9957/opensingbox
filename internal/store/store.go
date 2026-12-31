// Package store 负责 opensingbox 的目录布局与设置持久化。
package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DefaultRoot 是安装后的默认根目录，可用环境变量 OPENSINGBOX_ROOT 覆盖（便于测试与自定义部署）。
const DefaultRoot = "/opt/opensingbox"

// DefaultPanelPort 是新装时的默认面板端口。
const DefaultPanelPort = 3323

// DefaultPanelName 是新装时的默认面板名称。
const DefaultPanelName = "opensingbox"

// PanelNameMaxRunes 限制面板名称长度，太长的名字会把侧栏标题挤坏。
const PanelNameMaxRunes = 24

// NormalizePanelName 清洗面板名称：控制字符变空格、去掉首尾空白、超长截断，
// 空名字回落到默认值（面板抬头总得有个字）。
func NormalizePanelName(v string) string {
	v = strings.Map(func(r rune) rune {
		switch r {
		case 10, 13, 9: // 换行、回车、制表符都当空格
			return ' '
		}
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, v)
	v = strings.TrimSpace(v)
	if v == "" {
		return DefaultPanelName
	}
	if rs := []rune(v); len(rs) > PanelNameMaxRunes {
		v = strings.TrimSpace(string(rs[:PanelNameMaxRunes]))
	}
	return v
}

// 支持的内核。
const (
	CoreSingBox = "sing-box"
	CoreMihomo  = "mihomo"
)

// Cores 是面板里可以选的内核，顺序即下拉框顺序。
var Cores = []string{CoreSingBox, CoreMihomo}

// NormalizeCore 把设置里的内核名规整成合法值，未知值回落到 sing-box。
func NormalizeCore(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case CoreMihomo:
		return CoreMihomo
	default:
		return CoreSingBox
	}
}

// 代理模式。
const (
	ModeRule   = "rule"   // 规则：国内直连，其余走代理
	ModeGlobal = "global" // 全局：除局域网外全走代理
	ModeDirect = "direct" // 直连：不代理
)

// Modes 是面板里可以选的代理模式，顺序即界面顺序。
var Modes = []string{ModeRule, ModeGlobal, ModeDirect}

// ModeLabel 返回模式的中文名。
func ModeLabel(v string) string {
	switch NormalizeMode(v) {
	case ModeGlobal:
		return "全局代理"
	case ModeDirect:
		return "直连"
	default:
		return "规则代理"
	}
}

// NormalizeMode 把设置里的模式规整成合法值，未知值回落到规则代理。
func NormalizeMode(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ModeGlobal, "global-proxy", "globalproxy", "all":
		return ModeGlobal
	case ModeDirect, "none", "off", "bypass":
		return ModeDirect
	default:
		return ModeRule
	}
}

// LanIP 取本机对外出口地址，用来拼给其它设备用的访问地址。
func LanIP() string {
	conn, err := net.Dial("udp", "1.1.1.1:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP != nil {
		return addr.IP.String()
	}
	return "127.0.0.1"
}

// ValidMode 判断输入是不是可识别的模式名（用于命令行报错，避免拼错就静默变回规则）。
func ValidMode(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case ModeRule, ModeGlobal, ModeDirect,
		"global-proxy", "globalproxy", "all", "none", "off", "bypass",
		"规则", "全局", "直连":
		return true
	}
	return false
}

// Nodes 目录结构。
func Root() string {
	if v := os.Getenv("OPENSINGBOX_ROOT"); v != "" {
		return v
	}
	return DefaultRoot
}

func BinDir() string       { return filepath.Join(Root(), "bin") }
func DataDir() string      { return filepath.Join(Root(), "data") }
func LogDir() string       { return filepath.Join(Root(), "logs") }
func WebDir() string       { return filepath.Join(Root(), "panel", "web") }
func CorePath() string     { return filepath.Join(BinDir(), "sing-box") }
func ConfigPath() string   { return filepath.Join(DataDir(), "sing-box.json") }
func SettingsPath() string { return filepath.Join(DataDir(), "settings.json") }
func CoreLogPath() string  { return filepath.Join(LogDir(), "core.log") }
func PanelLogPath() string { return filepath.Join(LogDir(), "panel.log") }

// MihomoPath 是 mihomo 内核二进制。
func MihomoPath() string { return filepath.Join(BinDir(), "mihomo") }

// MihomoConfigPath 是 mihomo 的 YAML 配置。
func MihomoConfigPath() string { return filepath.Join(DataDir(), "mihomo.yaml") }

// MihomoDataDir 是 mihomo 的工作目录（缓存、GeoIP 数据库、订阅提供者）。
func MihomoDataDir() string { return filepath.Join(DataDir(), "mihomo") }

// BinPathFor 返回指定内核的二进制路径。
func BinPathFor(kind string) string {
	if NormalizeCore(kind) == CoreMihomo {
		return MihomoPath()
	}
	return CorePath()
}

// ConfigPathFor 返回指定内核的配置文件路径。
func ConfigPathFor(kind string) string {
	if NormalizeCore(kind) == CoreMihomo {
		return MihomoConfigPath()
	}
	return ConfigPath()
}

// TUN 是 TUN 入站的参数。
type TUN struct {
	Address string `json:"address"`
	Stack   string `json:"stack"`
	MTU     int    `json:"mtu"`
}

// Node 是一个出站节点，Outbound 为 sing-box 出站对象的原始 JSON。
type Node struct {
	Tag      string         `json:"tag"`
	Type     string         `json:"type"`
	Server   string         `json:"server"`
	Source   string         `json:"source,omitempty"` // 来自哪个订阅（面板按订阅分组用）
	Outbound map[string]any `json:"outbound"`
}

// SelectedAuto / SelectedBalance 是两个特殊策略：自动优选、负载均衡。
const (
	SelectedAuto    = "auto"
	SelectedBalance = "balance"

	// DefaultBalancePool 是负载均衡组默认参与的节点数：只在最快的几个里轮询，
	// 比把全池子（几十上百个）都塞进去稳，切换也不会跳到不可用的节点上。
	DefaultBalancePool = 5
)

// NodeTypeNaive 是 naive 节点的规范类型名。
const NodeTypeNaive = "naive"

// NormalizeNodeType 把节点类型的别名归一。
// naiveproxy 的分享链接除了 naive://，还常见 naive+https://、http2:// 这两种写法，
// 机场订阅里也有直接写 http2 的；它们指的都是同一个 naive 出站，统一归到 naive。
func NormalizeNodeType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "naive", "naive+https", "naive+quic", "naivehttps", "http2", "https2":
		return NodeTypeNaive
	}
	return strings.ToLower(strings.TrimSpace(t))
}

// Normalize 把节点类型别名（http2 等）统一成规范名，Type 与 Outbound["type"] 一起改，
// 免得老配置里存着 http2 被内核当成非法出站类型。
func (n *Node) Normalize() {
	if n == nil {
		return
	}
	n.Type = NormalizeNodeType(n.Type)
	if n.Outbound == nil {
		return
	}
	if t, ok := n.Outbound["type"].(string); ok {
		if want := NormalizeNodeType(t); want != t {
			n.Outbound["type"] = want
		}
	}
}

// NeedsMihomo 标记「naive 这类节点」：mihomo 1.19.36+ 原生支持，sing-box 要带 naive 出站的构建（glibc 包需 libcronet.so，musl 包已静态编入）。
// 真正放不放行由 core.NaiveSupported() 探测当前二进制决定，这里只标类型。
func (n Node) NeedsMihomo() bool {
	return NormalizeNodeType(n.Type) == NodeTypeNaive
}

// Lists 是黑白名单：按域名、IP 或进程名强制走代理、强制直连。
// 私网直连（127/8、10/8、172.16/12、192.168/16、100.64/10、fe80::/10）是内置行为，不在这里重复。
type Lists struct {
	DirectDomains []string `json:"direct_domains"` // 强制直连的域名（含子域名）
	ProxyDomains  []string `json:"proxy_domains"`  // 强制走代理的域名（含子域名）
	DirectCIDRs   []string `json:"direct_cidrs"`   // 强制直连的 IP / CIDR
	ProxyCIDRs    []string `json:"proxy_cidrs"`    // 强制走代理的 IP / CIDR
	DirectProcs   []string `json:"direct_procs"`   // 强制直连的进程（名字或完整路径）
	ProxyProcs    []string `json:"proxy_procs"`    // 强制走代理的进程（名字或完整路径）
}

// Clean 把名单洗成可用形式：域名统一小写、去掉 *. 与前导点，IP 统一成 CIDR，去重保序。
func (l Lists) Clean() Lists {
	return Lists{
		DirectDomains: cleanDomains(l.DirectDomains),
		ProxyDomains:  cleanDomains(l.ProxyDomains),
		DirectCIDRs:   cleanCIDRs(l.DirectCIDRs),
		ProxyCIDRs:    cleanCIDRs(l.ProxyCIDRs),
		DirectProcs:   cleanProcs(l.DirectProcs),
		ProxyProcs:    cleanProcs(l.ProxyProcs),
	}
}

// Empty 报告四张表是不是都空。
func (l Lists) Empty() bool {
	return len(l.DirectDomains) == 0 && len(l.ProxyDomains) == 0 &&
		len(l.DirectCIDRs) == 0 && len(l.ProxyCIDRs) == 0 &&
		len(l.DirectProcs) == 0 && len(l.ProxyProcs) == 0
}

func cleanDomains(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, v := range in {
		d := strings.ToLower(strings.TrimSpace(v))
		d = strings.TrimPrefix(d, "*.")
		d = strings.TrimPrefix(d, ".")
		d = strings.TrimSuffix(d, ".")
		// 域名条目里混进 IP 或带路径的，一律忽略：IP 请写到 IP 那两张表
		if d == "" || strings.ContainsAny(d, " \t/#") || net.ParseIP(d) != nil {
			continue
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

func cleanProcs(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, v := range in {
		p := strings.TrimSpace(v)
		p = strings.Trim(p, "\"'")
		if p == "" || strings.ContainsAny(p, " \t") {
			continue
		}
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// IsPath 报告进程条目是完整路径还是单纯的进程名。
func IsPath(p string) bool { return strings.Contains(p, "/") }

func cleanCIDRs(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, v := range in {
		c := strings.TrimSpace(v)
		if c == "" {
			continue
		}
		if _, n, err := net.ParseCIDR(c); err == nil {
			c = n.String()
		} else if ip := net.ParseIP(c); ip != nil {
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			c = fmt.Sprintf("%s/%d", ip.String(), bits)
		} else {
			continue
		}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// SubSource 是一条被合并的订阅源。
// 用 Disabled 而不是 Enabled，是为了让老设置文件里缺这个字段时默认是“启用”。
type SubSource struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Updated  string `json:"updated"`
	Count    int    `json:"count"`
	Disabled bool   `json:"disabled"`
}

// SubRename 是「节点名批量替换」的一条：把 From 换成 To。
type SubRename struct {
	From string `json:"from"`
	To   string `json:"to"`
	On   bool   `json:"on"`
}

// SubRegion 是「地区关键词 → 短标签」的一条：节点名里含 Kw 就换成 Label（如 香港 → HK）。
type SubRegion struct {
	Kw    string `json:"kw"`
	Label string `json:"label"`
	On    bool   `json:"on"`
}

// SubRule 是合并订阅时的统一改名规则。
// On 为 false 时保持老行为：只加「订阅名-」前缀，不做替换。
type SubRule struct {
	On      bool        `json:"on"`
	Prefix  bool        `json:"prefix"`  // 节点名前加订阅名
	Sep     string      `json:"sep"`     // 前缀分隔符，默认 -
	Renames []SubRename `json:"renames"` // 批量替换，按顺序生效
	Regions []SubRegion `json:"regions"` // 地区关键词归一
	Order   []string    `json:"order"`   // 订阅 id 的顺序，决定节点在池子里的先后
}

// DefaultRegions 是常用的地区关键词表，面板里点「填充常用地区」就是这一份。
func DefaultRegions() []SubRegion {
	pairs := [][2]string{
		{"香港", "HK"}, {"Hong Kong", "HK"}, {"深港", "HK"},
		{"台湾", "TW"}, {"台北", "TW"}, {"新北", "TW"}, {"彰化", "TW"},
		{"日本", "JP"}, {"东京", "JP"}, {"大阪", "JP"}, {"埼玉", "JP"}, {"沪日", "JP"},
		{"新加坡", "SG"}, {"狮城", "SG"}, {"Singapore", "SG"},
		{"美国", "US"}, {"洛杉矶", "US"}, {"圣何塞", "US"}, {"西雅图", "US"}, {"纽约", "US"}, {"达拉斯", "US"}, {"硅谷", "US"},
		{"韩国", "KR"}, {"首尔", "KR"}, {"春川", "KR"},
		{"英国", "UK"}, {"伦敦", "UK"}, {"德国", "DE"}, {"法兰克福", "DE"},
		{"法国", "FR"}, {"巴黎", "FR"}, {"荷兰", "NL"}, {"阿姆斯特丹", "NL"},
		{"俄罗斯", "RU"}, {"莫斯科", "RU"}, {"土耳其", "TR"}, {"伊斯坦布尔", "TR"},
		{"澳大利亚", "AU"}, {"悉尼", "AU"}, {"印度", "IN"}, {"巴西", "BR"}, {"阿根廷", "AR"},
		{"马来西亚", "MY"}, {"吉隆坡", "MY"}, {"泰国", "TH"}, {"越南", "VN"}, {"菲律宾", "PH"},
	}
	out := make([]SubRegion, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, SubRegion{Kw: p[0], Label: p[1], On: true})
	}
	return out
}

// Normalize 把规则补成能直接用的样子。
func (r *SubRule) Normalize() {
	if strings.TrimSpace(r.Sep) == "" {
		r.Sep = "-"
	}
	out := make([]SubRename, 0, len(r.Renames))
	for _, x := range r.Renames {
		if strings.TrimSpace(x.From) == "" {
			continue
		}
		out = append(out, x)
	}
	r.Renames = out
	regs := make([]SubRegion, 0, len(r.Regions))
	for _, x := range r.Regions {
		if strings.TrimSpace(x.Kw) == "" {
			continue
		}
		regs = append(regs, x)
	}
	r.Regions = regs
}

// RateLimit 是对某个源 IP 段（局域网里的一台或一批设备）的限速，单位 kbit/s，0 表示该方向不限。
type RateLimit struct {
	CIDR string `json:"cidr"`
	Down int    `json:"down"`
	Up   int    `json:"up"`
}

// Limits 是限速配置。Device 为空时按默认路由自动选网卡。
type Limits struct {
	Device string      `json:"device"`
	Rules  []RateLimit `json:"rules"`
}

// Normalize 丢掉非法 CIDR 与两个方向都不限的条目，并把 CIDR 归一化。
func (l Limits) Normalize() Limits {
	out := Limits{Device: strings.TrimSpace(l.Device)}
	out.Rules = make([]RateLimit, 0, len(l.Rules))
	seen := make(map[string]bool, len(l.Rules))
	for _, r := range l.Rules {
		c := cleanCIDRs([]string{r.CIDR})
		if len(c) == 0 || (r.Down <= 0 && r.Up <= 0) {
			continue
		}
		key := c[0]
		if seen[key] {
			continue
		}
		seen[key] = true
		out.Rules = append(out.Rules, RateLimit{CIDR: key, Down: r.Down, Up: r.Up})
	}
	return out
}

// Settings 是面板数据目录里的全部可管理状态。
type Settings struct {
	Version      int         `json:"version"`
	PanelName    string      `json:"panel_name"`
	PanelPort    int         `json:"panel_port"`
	PasswordHash string      `json:"password_hash"`
	PasswordSalt string      `json:"password_salt"`
	Core         string      `json:"core"`
	Mode         string      `json:"mode"`
	SubURL       string      `json:"sub_url"`
	Subs         []SubSource `json:"subs"`
	SubRule      SubRule     `json:"sub_rule"`
	SubToken     string      `json:"sub_token"`
	Shares       []SubShare  `json:"shares,omitempty"`
	SubUpdated   string      `json:"sub_updated"`
	Selected     string      `json:"selected"`
	BalancePool  int         `json:"balance_pool"` // 负载均衡组里参与轮询的节点数（按测速取最快的 N 个）
	// GroupRoutes 是「每类流量单独指定出口」：key = 类别名（YouTube / Telegram …），
	// value = follow（跟随当前策略）/ direct / auto / balance / 某个节点 tag。空或没写 = follow。
	GroupRoutes map[string]string `json:"group_routes"`
	Nodes       []Node            `json:"nodes"`
	DNS         DNS               `json:"dns"`
	TUN         TUN               `json:"tun"`
	Lists       Lists             `json:"lists"`
	Limits      Limits            `json:"limits"`
	UI          UIV2              `json:"ui"`
	// Chains 是链式代理：前置跳板 → 落地节点。
	Chains []Chain `json:"chains"`
	// Share 是「共享网络」：把代理端口开给局域网里的其它设备。
	Share Share `json:"share"`
}

// TestSite 是面板里可配置的测速／探测站点。
type TestSite struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Direct bool   `json:"direct,omitempty"`
}

// AutoPlan 是「自动重启 / 自动更新」的计划：多少天一次、几点整点。
type AutoPlan struct {
	On   bool   `json:"on"`
	Days int    `json:"days"`
	Time string `json:"time"` // HH:MM
	Last string `json:"last"` // 上次执行日期 YYYY-MM-DD
}

// Ident 是路由器标识（客户端、共享网络卡片上显示的图标/名称/地区）。
type Ident struct {
	Icon   string `json:"icon"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

// UIV2 是新版面板「前端面板 / 后端设置」两页的全部可持久化配置。
// SubShare 是一条「订阅分享」：对外暴露一个 /sub/<token>，只放出选中的那几条订阅的节点。
type SubShare struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Sources []string `json:"sources"` // 订阅名；空表示全部
	Token   string   `json:"token"`
	Enabled bool     `json:"enabled"`
	At      string   `json:"at"`
}

// AddShare 新建一条订阅分享，顺手生成口令。
func (s *Settings) AddShare(name string, sources []string) *SubShare {
	if strings.TrimSpace(name) == "" {
		name = "分享"
	}
	sh := SubShare{ID: newID(), Name: strings.TrimSpace(name), Sources: sources, Token: randHex(16), Enabled: true,
		At: time.Now().Format("2006-01-02 15:04")}
	s.Shares = append(s.Shares, sh)
	return &s.Shares[len(s.Shares)-1]
}

// FindShare 按 id 找一条分享（返回指针，改完记得 Save）。
func (s *Settings) FindShare(id string) *SubShare {
	for i := range s.Shares {
		if s.Shares[i].ID == id {
			return &s.Shares[i]
		}
	}
	return nil
}

// RemoveShare 删掉一条分享。
func (s *Settings) RemoveShare(id string) bool {
	for i := range s.Shares {
		if s.Shares[i].ID == id {
			s.Shares = append(s.Shares[:i], s.Shares[i+1:]...)
			return true
		}
	}
	return false
}

// ShareByToken 按对外口令找一条启用中的分享；没有就返回 nil。
func (s *Settings) ShareByToken(token string) *SubShare {
	for i := range s.Shares {
		if s.Shares[i].Token == token && s.Shares[i].Enabled {
			return &s.Shares[i]
		}
	}
	return nil
}

// TermName 是「终端名称映射」的一条：
// 把某种识别方式（MAC / 精确 IP / 网段 / eui64 / 正则）的地址映射成一个好认的名字。
type TermName struct {
	Type  string `json:"type"`  // mac / ip / cidr / eui64 / regex
	Value string `json:"value"` // 值，按类型分别校验
	Name  string `json:"name"`  // 显示名，如「客厅电视」
}

type UIV2 struct {
	// 前端面板
	Lang        string     `json:"lang"`
	Theme       string     `json:"theme"`
	Radius      int        `json:"radius"`
	BgURL       string     `json:"bg_url"`
	IPAPI       string     `json:"ip_api"`
	PCCols      string     `json:"pc_cols"`
	MobileCols  string     `json:"mobile_cols"`
	RailItems   string     `json:"rail_items"`
	RailOpen    bool       `json:"rail_open"` // 侧栏展开（false 时只留图标栏）
	HideDead    bool       `json:"hide_dead"`
	AutoProbe   bool       `json:"auto_probe"`   // 打开概览自动测速
	ProbeInt    int        `json:"probe_int"`    // 自动测速间隔（秒）
	CountDirect bool       `json:"count_direct"` // 流量洞察统计直连流量
	TermNames   []TermName `json:"term_names"`   // 终端名称映射（连接页/日志页/概览共用）
	DelayTh     [3]int     `json:"delay_th"`
	BWTh        [3]int     `json:"bw_th"`
	LoadTh      [2]int     `json:"load_th"`
	ScoreTh     [2]int     `json:"score_th"`
	IPv6Test    bool       `json:"ipv6_test"`
	Sites       []TestSite `json:"sites"`
	Strategy    StrategyUI `json:"strategy"`
	// 后端设置
	AutoStart    bool     `json:"auto_start"`
	AutoRestart  AutoPlan `json:"auto_restart"`
	AutoUpdate   AutoPlan `json:"auto_update"`
	Ident        Ident    `json:"ident"`
	DirectBypass bool     `json:"direct_bypass"`
	BlockQUIC    bool     `json:"block_quic"`
	PortMode     string   `json:"port_mode"` // black / white
	PortList     string   `json:"port_list"`
	IPv6         bool     `json:"ipv6"`
	IPv6Proxy    string   `json:"ipv6_proxy"` // node / direct
	SpeedURL     string   `json:"speed_url"`
	SpeedDirect  string   `json:"speed_direct"`
	SpeedCodes   string   `json:"speed_codes"`
	BWCycleH     int      `json:"bw_cycle_h"`
	BWMaxMB      int      `json:"bw_max_mb"`
	BWSite       string   `json:"bw_site"`
	BWCustom     string   `json:"bw_custom"`
	WDelay       int      `json:"w_delay"`
	WBW          int      `json:"w_bw"`
	WJitter      int      `json:"w_jitter"`
	DecayMin     int      `json:"decay_min"`
	TTLSec       int      `json:"ttl_sec"`
	RetentionMon int      `json:"retention_months"`
	HealthMin    int      `json:"health_min"` // 自动健康检测周期（分钟），0 = 关
	HealthAt     string   `json:"health_at"`  // 上次自动健康检测时间
	BWAt         string   `json:"bw_at"`      // 上次自动带宽测速时间
	// 设置 → API
	AuditOff      bool   `json:"audit_off"`      // 关掉操作审计的持久化（只留内存最近 500 条）
	DenyTelemetry bool   `json:"deny_telemetry"` // 拒绝遥测：不做自动更新检查，只留手动「检查更新」
	Timezone      string `json:"timezone"`
	GeoUpdated    string `json:"geo_updated"`
}

// StrategyUI 是「代理 → 策略」页的显示与命中顺序设置。
//
//	Sort       排序方式：default（内置顺序）/ name（按名称）/ rules（按规则条数）/ route（按当前出口）
//	GroupBySub 按订阅分组显示
//	CardWidth  卡片最小宽度（px），窄屏会自动退成单列
//	Order      显示顺序（不影响规则命中）
//	RuleOrder  规则命中顺序（排在前面的类别先匹配，会影响实际出口）
type StrategyUI struct {
	Sort       string   `json:"sort"`
	GroupBySub bool     `json:"group_by_sub"`
	CardWidth  int      `json:"card_width"`
	Order      []string `json:"order"`
	RuleOrder  []string `json:"rule_order"`
}

// DefaultUI 返回新版面板的默认配置。
func DefaultUI() UIV2 {
	return UIV2{
		Lang:       "zh-CN",
		Theme:      "auto",
		Radius:     16,
		IPAPI:      "Net.Coffee",
		PCCols:     "1",
		MobileCols: "1",
		RailItems:  "hw+net",
		RailOpen:   true,
		AutoProbe:  true,
		ProbeInt:   300,
		DelayTh:    [3]int{500, 1000, 5000},
		BWTh:       [3]int{5, 20, 100},
		LoadTh:     [2]int{50, 90},
		ScoreTh:    [2]int{56, 70},
		Sites: []TestSite{
			{Key: "baidu", Name: "百度", URL: "http://www.baidu.com/generate_204"},
			{Key: "google", Name: "Google", URL: "http://www.gstatic.com/generate_204"},
			{Key: "openai", Name: "OpenAI", URL: "https://api.openai.com"},
			{Key: "telegram", Name: "Telegram", URL: "https://telegram.org", Direct: true},
		},
		AutoStart:    true,
		Strategy:     StrategyUI{Sort: "default", CardWidth: 155},
		AutoRestart:  AutoPlan{On: false, Days: 1, Time: "04:00"},
		AutoUpdate:   AutoPlan{On: false, Days: 1, Time: "04:00"},
		Ident:        Ident{Icon: "router", Name: "opensingbox", Region: "auto"},
		PortMode:     "black",
		IPv6Proxy:    "node",
		SpeedURL:     "http://www.gstatic.com/generate_204",
		SpeedDirect:  "http://connectivitycheck.platform.hicloud.com/generate_204",
		BWCycleH:     12,
		BWMaxMB:      64,
		BWSite:       "cloudflare",
		WDelay:       40,
		WBW:          30,
		WJitter:      30,
		DecayMin:     60,
		TTLSec:       60,
		RetentionMon: 3,
		HealthMin:    30,
		Timezone:     "Asia/Shanghai",
	}
}

// NormalizeUI 补齐缺失项（老设置文件没有 ui 字段时回落到默认值）。
func (u *UIV2) Normalize() {
	d := DefaultUI()
	if u.Lang == "" {
		u.Lang = d.Lang
	}
	if u.Theme == "" {
		u.Theme = d.Theme
	}
	if u.Radius <= 0 || u.Radius > 40 {
		u.Radius = d.Radius
	}
	if u.PCCols == "" {
		u.PCCols = d.PCCols
	}
	if u.MobileCols == "" {
		u.MobileCols = d.MobileCols
	}
	if u.RailItems == "" {
		u.RailItems = d.RailItems
	}
	if u.ProbeInt < 30 || u.ProbeInt > 3600 {
		u.ProbeInt = d.ProbeInt
	}
	if u.IPAPI == "" {
		u.IPAPI = d.IPAPI
	}
	if len(u.Sites) == 0 {
		u.Sites = d.Sites
	}
	if u.PortMode != "black" && u.PortMode != "white" {
		u.PortMode = d.PortMode
	}
	if u.IPv6Proxy == "" {
		u.IPv6Proxy = d.IPv6Proxy
	}
	switch u.Strategy.Sort {
	case "default", "name", "rules", "route":
	default:
		u.Strategy.Sort = d.Strategy.Sort
	}
	if u.Strategy.CardWidth < 100 || u.Strategy.CardWidth > 400 {
		u.Strategy.CardWidth = d.Strategy.CardWidth
	}
	if u.SpeedURL == "" {
		u.SpeedURL = d.SpeedURL
	}
	if u.SpeedDirect == "" {
		u.SpeedDirect = d.SpeedDirect
	}
	if u.BWCycleH <= 0 {
		u.BWCycleH = d.BWCycleH
	}
	if u.BWMaxMB <= 0 {
		u.BWMaxMB = d.BWMaxMB
	}
	if u.BWSite == "" {
		u.BWSite = d.BWSite
	}
	if u.WDelay+u.WBW+u.WJitter == 0 {
		u.WDelay, u.WBW, u.WJitter = d.WDelay, d.WBW, d.WJitter
	}
	// 权重按百分比收口：每项限 0~100，三项加起来不为 100 时按比例折算，免得出现 300% 的怪值。
	if u.WDelay < 0 || u.WDelay > 100 {
		u.WDelay = d.WDelay
	}
	if u.WBW < 0 || u.WBW > 100 {
		u.WBW = d.WBW
	}
	if u.WJitter < 0 || u.WJitter > 100 {
		u.WJitter = d.WJitter
	}
	// 0 = 关闭自动健康检测（老设置文件没有这个字段时也落在关闭上，不偷偷跑测试）。
	if u.HealthMin < 0 || u.HealthMin > 1440 {
		u.HealthMin = 0
	}
	if u.DecayMin <= 0 {
		u.DecayMin = d.DecayMin
	}
	if u.TTLSec <= 0 {
		u.TTLSec = d.TTLSec
	}
	if u.RetentionMon <= 0 {
		u.RetentionMon = d.RetentionMon
	}
	if u.Timezone == "" {
		u.Timezone = d.Timezone
	}
	if u.Ident.Name == "" {
		u.Ident = d.Ident
	}
	if u.AutoRestart.Days <= 0 {
		u.AutoRestart.Days = 1
	}
	if u.AutoRestart.Time == "" {
		u.AutoRestart.Time = "04:00"
	}
	if u.AutoUpdate.Days <= 0 {
		u.AutoUpdate.Days = 1
	}
	if u.AutoUpdate.Time == "" {
		u.AutoUpdate.Time = "04:00"
	}
	// 终端名称映射：去空白、去重、丢非法项，最多 200 条
	if len(u.TermNames) > 0 {
		seen := map[string]bool{}
		out := make([]TermName, 0, len(u.TermNames))
		for _, t := range u.TermNames {
			t.Type = strings.ToLower(strings.TrimSpace(t.Type))
			t.Value = strings.TrimSpace(t.Value)
			t.Name = strings.TrimSpace(t.Name)
			if t.Name == "" || t.Value == "" {
				continue
			}
			switch t.Type {
			case "mac":
				t.Value = strings.ToLower(t.Value)
			case "ip", "cidr", "eui64", "regex":
			default:
				continue
			}
			k := t.Type + "|" + t.Value
			if seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, t)
			if len(out) >= 200 {
				break
			}
		}
		u.TermNames = out
	}

}

// Default 返回一份可以立即运行的默认设置。
func Default() *Settings {
	return &Settings{
		Version:   1,
		PanelName: DefaultPanelName,
		PanelPort: DefaultPanelPort,
		Core:      "sing-box",
		Mode:      ModeRule,
		Nodes:     []Node{},
		DNS:       DefaultDNS(),
		TUN:       TUN{Address: "172.19.0.1/30", Stack: "gvisor", MTU: 9000},
		UI:        DefaultUI(),
		Chains:    []Chain{},
		Share:     Share{Port: DefaultSharePort, User: "opensingbox", Pass: randHex(6)},
	}
}

// Load 读取设置文件，不存在时返回默认设置。
func Load() (*Settings, error) {
	b, err := os.ReadFile(SettingsPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return nil, err
	}
	s := Default()
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("设置文件损坏 %s: %w", SettingsPath(), err)
	}
	if s.PanelPort == 0 {
		s.PanelPort = DefaultPanelPort
	}
	s.PanelName = NormalizePanelName(s.PanelName)
	s.Core = NormalizeCore(s.Core)
	s.Mode = NormalizeMode(s.Mode)
	s.UI.Normalize()
	s.DNS.Normalize()
	s.Chains = SanitizeChains(s.Chains)
	s.Share.Normalize(s.PanelPort)
	// 老版本订阅里 naive 可能被存成 http2 之类的别名，加载时统一成规范名
	for i := range s.Nodes {
		s.Nodes[i].Normalize()
	}
	// 老版本只有一个 sub_url：升级后当成第一条订阅源，方便直接在面板里继续加源合并
	if len(s.Subs) == 0 && strings.TrimSpace(s.SubURL) != "" {
		s.Subs = []SubSource{{ID: "legacy", Name: "默认订阅", URL: strings.TrimSpace(s.SubURL), Updated: s.SubUpdated}}
	}
	return s, nil
}

// EnabledSubs 返回启用中的订阅源。
func (s *Settings) EnabledSubs() []SubSource {
	out := make([]SubSource, 0, len(s.Subs))
	for _, sub := range s.Subs {
		if !sub.Disabled && strings.TrimSpace(sub.URL) != "" {
			out = append(out, sub)
		}
	}
	return out
}

// FindSub 按 id 找订阅源。
func (s *Settings) FindSub(id string) *SubSource {
	for i := range s.Subs {
		if s.Subs[i].ID == id {
			return &s.Subs[i]
		}
	}
	return nil
}

// AddSub 追加一条订阅源，返回新条目（id 自动生成）。
func (s *Settings) AddSub(name, url string) SubSource {
	name = strings.TrimSpace(name)
	if name == "" {
		name = fmt.Sprintf("订阅 %d", len(s.Subs)+1)
	}
	src := SubSource{ID: newID(), Name: name, URL: strings.TrimSpace(url)}
	s.Subs = append(s.Subs, src)
	return src
}

// RemoveSub 删除一条订阅源。
func (s *Settings) RemoveSub(id string) bool {
	for i := range s.Subs {
		if s.Subs[i].ID == id {
			s.Subs = append(s.Subs[:i], s.Subs[i+1:]...)
			return true
		}
	}
	return false
}

// EnsureSubToken 保证对外订阅地址里有一个随机口令；返回当前口令。
func (s *Settings) EnsureSubToken() string {
	if s.SubToken == "" {
		s.SubToken = randHex(16)
	}
	return s.SubToken
}

// ResetSubToken 换一个对外订阅口令，旧地址立即失效。
func (s *Settings) ResetSubToken() string {
	s.SubToken = randHex(16)
	return s.SubToken
}

// SubPath 是对外订阅地址的路径部分。
func (s *Settings) SubPath() string { return "/sub/" + s.SubToken }

func newID() string { return randHex(4) }

// RandHex 生成 n 字节随机数的十六进制串（面板的分享口令用）。
func RandHex(n int) string { return randHex(n) }

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// rand 失败极罕见，退化成时间戳，保证不崩
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}

// Save 原子写入设置文件（权限 0600，因为里面有密码散列）。
func (s *Settings) Save() error {
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := SettingsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, SettingsPath())
}

// HasPassword 判断面板是否已经设置过密码。
func (s *Settings) HasPassword() bool { return s.PasswordHash != "" && s.PasswordSalt != "" }

func pbkdf2Key(password, salt []byte, iter, keyLen int) []byte {
	h := sha256.New
	prf := hmac.New(h, password)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen
	var out []byte
	buf := make([]byte, 4)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf)
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

const hashIter = 120000

// SetPassword 用 PBKDF2-HMAC-SHA256 加盐保存密码。
func (s *Settings) SetPassword(password string) error {
	if len(password) < 6 {
		return errors.New("密码至少 6 位")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	key := pbkdf2Key([]byte(password), salt, hashIter, 32)
	s.PasswordSalt = hex.EncodeToString(salt)
	s.PasswordHash = hex.EncodeToString(key)
	return nil
}

// CheckPassword 以恒定时间比较密码。
func (s *Settings) CheckPassword(password string) bool {
	if !s.HasPassword() {
		return false
	}
	salt, err := hex.DecodeString(s.PasswordSalt)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(s.PasswordHash)
	if err != nil {
		return false
	}
	got := pbkdf2Key([]byte(password), salt, hashIter, len(want))
	return subtle.ConstantTimeCompare(want, got) == 1
}

func (s *Settings) sessionKey() []byte {
	sum := sha256.Sum256([]byte("opensingbox|" + s.PasswordSalt + "|" + s.PasswordHash))
	return sum[:]
}

// SessionToken 生成一个带过期时间的无状态会话令牌：<过期Unix>.<HMAC>。
func (s *Settings) SessionToken(ttl time.Duration) string {
	exp := strconv.FormatInt(time.Now().Add(ttl).Unix(), 10)
	mac := hmac.New(sha256.New, s.sessionKey())
	mac.Write([]byte(exp))
	return exp + "." + hex.EncodeToString(mac.Sum(nil))
}

// ValidSession 校验会话令牌。
func (s *Settings) ValidSession(token string) bool {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	mac := hmac.New(sha256.New, s.sessionKey())
	mac.Write([]byte(parts[0]))
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(parts[1]))
}

// EnsureDirs 建立运行所需的目录。
func EnsureDirs() error {
	for _, d := range []string{BinDir(), DataDir(), LogDir(), WebDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
