package store

// 链式代理与共享网络。
//
// 链式代理 = 前置跳板 + 落地节点：从「前置」那条线路出去，再由「落地」节点出网。
// 落地必须是真实节点（要复制它的出站配置），前置可以是节点、auto 或 proxy 组。
//
// 共享网络 = 把本机的代理端口开放给局域网里的其它设备用（手机、电视、另一台电脑），
// 可选开账号密码，面板上会给出 http/socks 地址与订阅链接。

import (
	"strings"
)

// ChainPrefix 是链式代理在出站列表里的前缀，方便和普通节点区分开。
const ChainPrefix = "🔗 "

// ChainNameMaxRunes 限制链名长度，太长会把下拉框和规则列表挤坏。
const ChainNameMaxRunes = 20

// ChainMax 是最多能建多少条链。
const ChainMax = 20

// Chain 是一条链式代理。
//
//	Front 前置：从哪条线路出去（节点 tag / auto / proxy）
//	Back  落地：由哪个节点出网（必须是已有节点）
type Chain struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Front   string `json:"front"`
	Back    string `json:"back"`
	Note    string `json:"note"`
	Enabled bool   `json:"enabled"`
}

// Tag 返回这条链作为出站时的 tag（带前缀，和节点名区分开）。
func (c Chain) Tag() string {
	return ChainPrefix + NormalizeChainName(c.Name)
}

// Complete 报告这条链的必填项是否齐全。
func (c Chain) Complete() bool {
	return strings.TrimSpace(c.Name) != "" && strings.TrimSpace(c.Back) != ""
}

// Normalize 规整一条链：补 ID、洗名字、去空白。
func (c *Chain) Normalize() {
	c.ID = strings.TrimSpace(c.ID)
	if c.ID == "" {
		c.ID = randHex(4)
	}
	c.Name = NormalizeChainName(c.Name)
	c.Front = strings.TrimSpace(c.Front)
	c.Back = strings.TrimSpace(c.Back)
	c.Note = trimRunes(strings.TrimSpace(c.Note), 60)
}

// NormalizeChainName 洗链名：去掉控制字符与首尾空白，超长截断。
func NormalizeChainName(v string) string {
	v = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, v)
	v = strings.TrimSpace(v)
	// 名字里已经带了前缀就不再重复加，避免「🔗 🔗 x」
	v = strings.TrimSpace(strings.TrimPrefix(v, ChainPrefix))
	return trimRunes(v, ChainNameMaxRunes)
}

// SanitizeChains 清洗整张链表：补默认值、去重（同名只留第一条）、丢掉没名字的、限条数。
func SanitizeChains(in []Chain) []Chain {
	out := make([]Chain, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, c := range in {
		c.Normalize()
		if c.Name == "" {
			continue
		}
		key := strings.ToLower(c.Name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
		if len(out) >= ChainMax {
			break
		}
	}
	return out
}

// FindChain 按 ID 找一条链。
func FindChain(list []Chain, id string) (int, bool) {
	id = strings.TrimSpace(id)
	for i, c := range list {
		if c.ID == id {
			return i, true
		}
	}
	return -1, false
}

// DefaultSharePort 是共享网络的默认端口（和本机 mixed 7890 错开，免得冲突）。
const DefaultSharePort = 7891

// Share 是「共享网络」的设置：把代理端口开给局域网里的其它设备。
type Share struct {
	On   bool   `json:"on"`   // 是否共享
	Port int    `json:"port"` // 共享端口
	Auth bool   `json:"auth"` // 是否要账号密码
	User string `json:"user"`
	Pass string `json:"pass"`
}

// Normalize 规整共享设置：端口避开 7890 / 面板端口，账号密码给默认值。
func (sh *Share) Normalize(panelPort int) {
	if sh.Port <= 0 {
		sh.Port = DefaultSharePort
	}
	// 7890 是本机 mixed 入口，面板端口也不能占，撞了就往后挪
	for sh.Port == 7890 || (panelPort > 0 && sh.Port == panelPort) || sh.Port < 1024 || sh.Port > 65535 {
		sh.Port++
		if sh.Port > 65535 {
			sh.Port = DefaultSharePort
			break
		}
	}
	sh.User = trimRunes(strings.TrimSpace(sh.User), 24)
	if sh.User == "" {
		sh.User = "opensingbox"
	}
	sh.Pass = strings.TrimSpace(sh.Pass)
	if sh.Pass == "" {
		sh.Pass = randHex(6) // 12 位十六进制，够长也够好输
	}
	if len([]rune(sh.Pass)) > 64 {
		sh.Pass = trimRunes(sh.Pass, 64)
	}
}

// Entry 返回「用户名:密码」，没开认证时为空。
func (sh Share) Entry() string {
	if !sh.Auth {
		return ""
	}
	return sh.User + ":" + sh.Pass
}

// trimRunes 按字符数截断，避免把多字节字符切坏。
func trimRunes(v string, n int) string {
	rs := []rune(v)
	if len(rs) <= n {
		return v
	}
	return string(rs[:n])
}
