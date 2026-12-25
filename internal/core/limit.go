package core

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"

	"github.com/qgao9957/opensingbox/internal/store"
)

// 限速走系统层的 tc，两个内核本身都没有带宽限制能力，所以这部分和内核无关：
// 换内核、重启内核都不会丢掉限速，只有换网卡或改配置时才需要重新 apply。
//
// 下行（路由器 → 设备）：在局域网网卡 egress 上建 htb，按目的地址分类。
// 上行（设备 → 路由器）：局域网网卡 ingress 只能做重定向，绕过 ifb 才能整形：
// 先把该网段重定向进 ifb0，再在 ifb0 的 egress 上按源地址分类。

const (
	limitDefaultRate = "1000mbit" // 未列入限速的设备的兜底类：不限制
	limitDefaultCls  = "999"
	downQdisc        = "1:"
	upQdisc          = "2:"
	ifbDev           = "ifb0"
)

// RatePlan 是一条已经展开成 tc 命令的限速计划。
type RatePlan struct {
	Device string
	Down   [][]string // egress on Device
	Up     [][]string // ingress on Device + egress on ifb0
	Notes  []string
}

// Lines 把计划渲染成可直接粘进终端的命令，dry-run 与日志都用它。
func (p RatePlan) Lines() []string {
	out := []string{"# 网卡 " + p.Device}
	for _, c := range p.Down {
		out = append(out, strings.Join(c, " "))
	}
	if len(p.Up) > 0 {
		out = append(out, "# 上行需要 ifb，先加载模块")
	}
	for _, c := range p.Up {
		out = append(out, strings.Join(c, " "))
	}
	return out
}

func tc(args ...string) []string { return append([]string{"tc"}, args...) }

func ipCmd(args ...string) []string { return append([]string{"ip"}, args...) }

// BuildRatePlan 把设置里的限速条目编成 tc 命令；不做任何系统调用，便于单测与 dry-run。
func BuildRatePlan(l store.Limits, dev string) RatePlan {
	l = l.Normalize()
	p := RatePlan{Device: dev}
	if len(l.Rules) == 0 {
		return p
	}

	// ---- 下行：Device egress ----
	p.Down = append(p.Down,
		tc("qdisc", "del", "dev", dev, "root"),
		tc("qdisc", "add", "dev", dev, "root", "handle", downQdisc, "htb", "default", limitDefaultCls),
		tc("class", "add", "dev", dev, "parent", downQdisc, "classid", downQdisc+limitDefaultCls,
			"htb", "rate", limitDefaultRate, "ceil", limitDefaultRate),
	)
	i := 0
	for _, r := range l.Rules {
		if r.Down <= 0 {
			continue
		}
		i++
		cls := downQdisc + strconv.Itoa(i)
		rate := strconv.Itoa(r.Down) + "kbit"
		p.Down = append(p.Down,
			tc("class", "add", "dev", dev, "parent", downQdisc, "classid", cls, "htb", "rate", rate, "ceil", rate),
			append(tc("filter", "add", "dev", dev, "parent", downQdisc, "protocol", protoOf(r.CIDR),
				"prio", strconv.Itoa(i), "u32"), matchArgs("dst", r.CIDR, cls)...),
		)
	}

	// ---- 上行：Device ingress → ifb0 egress ----
	up := []store.RateLimit{}
	for _, r := range l.Rules {
		if r.Up > 0 {
			up = append(up, r)
		}
	}
	if len(up) == 0 {
		return p
	}
	p.Up = append(p.Up,
		[]string{"modprobe", "ifb"},
		ipCmd("link", "add", ifbDev, "type", "ifb"),
		ipCmd("link", "set", ifbDev, "up"),
		tc("qdisc", "del", "dev", dev, "ingress"),
		tc("qdisc", "add", "dev", dev, "handle", "ffff:", "ingress"),
		tc("qdisc", "del", "dev", ifbDev, "root"),
		tc("qdisc", "add", "dev", ifbDev, "root", "handle", upQdisc, "htb", "default", limitDefaultCls),
		tc("class", "add", "dev", ifbDev, "parent", upQdisc, "classid", upQdisc+limitDefaultCls,
			"htb", "rate", limitDefaultRate, "ceil", limitDefaultRate),
	)
	j := 0
	for _, r := range up {
		j++
		cls := upQdisc + strconv.Itoa(j)
		rate := strconv.Itoa(r.Up) + "kbit"
		// 该网段的上行流量全部重定向进 ifb0
		redir := append(tc("filter", "add", "dev", dev, "parent", "ffff:", "protocol", protoOf(r.CIDR),
			"prio", strconv.Itoa(j), "u32"), matchArgs("src", r.CIDR, "")...)
		redir = append(redir, "action", "mirred", "egress", "redirect", "dev", ifbDev)
		clsFilter := append(tc("filter", "add", "dev", ifbDev, "parent", upQdisc, "protocol", protoOf(r.CIDR),
			"prio", strconv.Itoa(j), "u32"), matchArgs("src", r.CIDR, cls)...)
		p.Up = append(p.Up,
			redir,
			tc("class", "add", "dev", ifbDev, "parent", upQdisc, "classid", cls, "htb", "rate", rate, "ceil", rate),
			clsFilter,
		)
	}
	return p
}

func protoOf(cidr string) string {
	if strings.Contains(cidr, ":") {
		return "ip6"
	}
	return "ip"
}

// matchArgs 生成 u32 匹配段：match ip dst 192.168.1.50/32 [flowid 1:1]。
func matchArgs(dir, cidr, cls string) []string {
	selector := "ip"
	if strings.Contains(cidr, ":") {
		selector = "ip6"
	}
	out := []string{"match", selector, dir, cidr}
	if cls != "" {
		out = append(out, "flowid", cls)
	}
	return out
}

// DefaultDevice 取默认路由所在网卡，作为限速网卡的缺省值。
func DefaultDevice() string {
	out, err := exec.Command("ip", "route", "show", "default").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		for i := 0; i+1 < len(f); i++ {
			if f[i] == "dev" {
				return f[i+1]
			}
		}
	}
	return ""
}

// RateDevice 决定用哪张网卡：设置里写了就用写的，否则用默认路由网卡。
func RateDevice(l store.Limits) string {
	if d := strings.TrimSpace(l.Device); d != "" {
		return d
	}
	return DefaultDevice()
}

// ApplyLimits 真正执行 tc。返回每一处的错误，全部成功返回 nil。
// 容器/非 root 环境下 tc 会 Operation not permitted，这里如实报错，不假装成功。
func ApplyLimits(l store.Limits) error {
	l = l.Normalize()
	if len(l.Rules) == 0 {
		return nil
	}
	dev := RateDevice(l)
	if dev == "" {
		return errors.New("没有可用的网卡：设置里指定限速网卡，或先确认默认路由存在")
	}
	if _, err := net.InterfaceByName(dev); err != nil {
		return fmt.Errorf("网卡 %s 不存在：%w", dev, err)
	}
	plan := BuildRatePlan(l, dev)
	var errs []string
	run := func(cmds [][]string) {
		for _, c := range cmds {
			// 清空旧规则失败很正常（本来就没有），其余失败要记账
			if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
				if strings.HasPrefix(strings.Join(c, " "), "tc qdisc del") {
					continue
				}
				errs = append(errs, fmt.Sprintf("%s: %v %s", strings.Join(c, " "), err, strings.TrimSpace(string(out))))
			}
		}
	}
	run(plan.Down)
	run(plan.Up)
	if len(errs) > 0 {
		return fmt.Errorf("下发失败（需要 root 和 NET_ADMIN；容器里通常没有 tc 权限）：\n%s", strings.Join(errs, "\n"))
	}
	return nil
}

// ClearLimits 撤掉 root/ingress 上的整形，恢复不限速。
func ClearLimits() error {
	dev := DefaultDevice()
	var errs []string
	if dev != "" {
		for _, c := range [][]string{
			tc("qdisc", "del", "dev", dev, "root"),
			tc("qdisc", "del", "dev", dev, "ingress"),
		} {
			_ = exec.Command(c[0], c[1:]...).Run()
		}
	}
	for _, c := range [][]string{
		tc("qdisc", "del", "dev", ifbDev, "root"),
		ipCmd("link", "del", ifbDev),
	} {
		if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v %s", strings.Join(c, " "), err, strings.TrimSpace(string(out))))
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
}
