// opensingbox 命令行：sing-box 路由器端的一体化安装管理工具。
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/panel"
	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/sub"
	"github.com/qgao9957/opensingbox/internal/svc"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		return
	}
	cmd, rest := args[0], args[1:]
	var err error
	switch cmd {
	case "panel":
		err = runPanel(rest)
	case "version", "-v", "--version":
		fmt.Printf("opensingbox %s\n", panel.Version)
	case "status":
		err = cmdStatus()
	case "port":
		err = cmdPort(rest)
	case "password":
		err = cmdPassword(rest)
	case "config":
		err = cmdConfig(rest)
	case "sub":
		err = cmdSub(rest)
	case "core":
		err = cmdCore(rest)
	case "mode":
		err = cmdMode(rest)
	case "lists", "list":
		err = cmdLists(rest)
	case "limit", "limits", "rate":
		err = cmdLimit(rest)
	case "logs":
		err = cmdLogs(rest)
	case "update":
		err = cmdUpdate()
	case "uninstall":
		err = cmdUninstall(rest)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令：%s\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Printf(`opensingbox %s — sing-box 路由器端一体化工具

用法：opensingbox <命令> [参数]

  status                查看内核与面板状态
  port [端口]           查看或修改面板端口（不带参数=查看）
  password <新密码>     重设面板密码（忘记密码时用）
  config [render|show]  重新生成配置 / 查看当前配置
  mode [rule|global|direct]   查看或切换代理模式（规则 / 全局 / 直连）
  lists [set <表> 值...]      查看黑白名单；set 可改（proxy-dom / direct-dom / proxy-cidr / direct-cidr / proxy-proc / direct-proc）
  limit [show|dry-run|apply|clear|set <CIDR> <下行> <上行>|rm <CIDR>|dev <网卡>]   按 IP 段限速（tc）
  sub <链接|文件|-->    导入单条订阅（- 表示从标准输入读取）
  sub add [名称] <链接> 添加一条订阅源（用于多源合并）
  sub list              列出订阅源
  sub merge             拉取全部订阅源并合并、对外发布
  sub url               打印对外订阅地址
  core <start|stop|restart|status>
  core use <sing-box|mihomo>   切换内核
  core run              前台拉起当前内核（由服务管理器调用）
  logs [行数]           查看内核日志
  update                升级到最新发行版
  uninstall [--purge]   卸载（--purge 连数据一起删）
  panel                 前台运行面板服务（由服务管理器调用）
  version               版本号
`, panel.Version)
}

func runPanel(args []string) error {
	fs := flag.NewFlagSet("panel", flag.ContinueOnError)
	listen := fs.String("listen", "", "监听地址，默认 0.0.0.0:<面板端口>")
	if err := fs.Parse(args); err != nil {
		return err
	}
	s, err := store.Load()
	if err != nil {
		return err
	}
	addr := *listen
	if addr == "" {
		addr = fmt.Sprintf("0.0.0.0:%d", s.PanelPort)
	}
	srv, err := panel.New()
	if err != nil {
		return err
	}
	panel.StartSampler()
	panel.StartLogCollector()
	panel.StartDNSRelay()
	panel.StartScheduler()
	fmt.Printf("opensingbox 面板 %s 监听 %s\n", panel.Version, addr)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	// 平台停止/重启面板时，先把 DNS 公网端口交还内核，避免局域网解析断掉
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-quit
		panel.ShutdownDNSRelay()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()
	return httpSrv.ListenAndServe()
}

func cmdStatus() error {
	s, err := store.Load()
	if err != nil {
		return err
	}
	ver, running := svc.CoreVersion()
	state := "已停止"
	if running {
		state = "运行中"
	}
	fmt.Printf("根目录    : %s\n", store.Root())
	fmt.Printf("服务管理  : %s\n", svc.Kind())
	fmt.Printf("内核      : %s（%s，Clash API %s）\n", store.NormalizeCore(s.Core), state, core.ClashAPI)
	fmt.Printf("内核版本  : %s\n", or(ver, "-"))
	fmt.Printf("代理模式  : %s（%s）\n", store.ModeLabel(s.Mode), store.NormalizeMode(s.Mode))
	fmt.Printf("面板端口  : %d\n", s.PanelPort)
	fmt.Printf("节点数    : %d（其中 %d 个 naive：mihomo 1.19.36+ 原生支持，sing-box 需带 naive 出站的构建）\n", len(s.Nodes), countMihomoOnly(s))
	fmt.Printf("订阅更新  : %s\n", or(s.SubUpdated, "-"))
	fmt.Printf("当前选择  : %s\n", or(s.Selected, "auto"))
	return nil
}

func cmdPort(args []string) error {
	s, err := store.Load()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		fmt.Printf("%d\n", s.PanelPort)
		return nil
	}
	port, err := strconv.Atoi(args[0])
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("端口无效：%s", args[0])
	}
	s.PanelPort = port
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Printf("面板端口已改为 %d，正在重启面板…\n", port)
	_ = svc.PanelRestart()
	return nil
}

func cmdPassword(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法：opensingbox password <新密码>（至少 6 位）")
	}
	s, err := store.Load()
	if err != nil {
		return err
	}
	if err := s.SetPassword(args[0]); err != nil {
		return err
	}
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Println("面板密码已更新，之前登录的会话全部失效。")
	return nil
}

func cmdConfig(args []string) error {
	sub := "render"
	if len(args) > 0 {
		sub = args[0]
	}
	s, err := store.Load()
	if err != nil {
		return err
	}
	switch sub {
	case "render":
		if err := core.WriteConfig(s); err != nil {
			return err
		}
		path := store.ConfigPathFor(s.Core)
		fmt.Printf("当前内核 %s，已生成 %s\n", store.NormalizeCore(s.Core), path)
		if err := core.Check(path); err == nil {
			fmt.Println("配置校验通过")
		} else {
			fmt.Printf("校验未通过：%v\n", err)
		}
	case "show":
		b, err := os.ReadFile(store.ConfigPathFor(s.Core))
		if err != nil {
			return fmt.Errorf("还没有配置文件，先运行 opensingbox config render")
		}
		os.Stdout.Write(b)
	default:
		return fmt.Errorf("用法：opensingbox config [render|show]")
	}
	return nil
}

func countMihomoOnly(s *store.Settings) int {
	n := 0
	for _, node := range s.Nodes {
		if node.NeedsMihomo() {
			n++
		}
	}
	return n
}

func cmdSub(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法：opensingbox sub <链接|文件|-> 或 sub add|list|merge|url")
	}
	switch args[0] {
	case "add":
		return cmdSubAdd(args[1:])
	case "list":
		return cmdSubList()
	case "merge":
		return cmdSubMerge(args[1:])
	case "url":
		return cmdSubURL()
	}
	src := args[0]
	var raw string
	switch {
	case src == "-":
		b, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return err
		}
		raw = string(b)
	case strings.HasPrefix(src, "http://"), strings.HasPrefix(src, "https://"):
		body, err := panel.FetchSubscriptionForCLI(src, panel.Version)
		if err != nil {
			return err
		}
		raw = body
	default:
		b, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		raw = string(b)
	}
	res := sub.Parse(raw)
	if len(res.Nodes) == 0 {
		if len(res.Errs) > 0 {
			return fmt.Errorf("没有解析到节点：%s", strings.Join(res.Errs, "；"))
		}
		return fmt.Errorf("没有解析到节点")
	}
	s, err := store.Load()
	if err != nil {
		return err
	}
	s.Nodes = res.Nodes
	s.SubUpdated = time.Now().Format("2006-01-02 15:04:05")
	if strings.HasPrefix(src, "http") {
		s.SubURL = src
	}
	if err := s.Save(); err != nil {
		return err
	}
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	fmt.Printf("导入 %d 个节点（跳过 %d 行）\n", len(res.Nodes), res.Skipped)
	if n := countMihomoOnly(s); n > 0 {
		if store.NormalizeCore(s.Core) == store.CoreSingBox && !core.NaiveSupported() {
			fmt.Printf("提示：当前 sing-box 缺 cronet 库，%d 个 naive 节点会被跳过\n", n)
			fmt.Println("      要立刻用它们：换成 1.19.36+ 的 mihomo，再 opensingbox core use mihomo")
		}
		if store.NormalizeCore(s.Core) == store.CoreMihomo && !core.MihomoNaiveSupported() {
			fmt.Printf("提示：当前 mihomo 低于 %s，%d 个 naive 节点会被跳过\n", core.MihomoNaiveVer, n)
			fmt.Println("      换 1.19.36+ 的 mihomo 二进制后会自动生效（旧版遇到 naive 是内核直接起不来，所以先跳过）")
		}
	}
	if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
		fmt.Printf("警告：%v\n", err)
		return nil
	}
	if err := svc.CoreRestart(); err != nil {
		return err
	}
	fmt.Println("内核已重启，新订阅生效")
	return nil
}

func cmdCore(args []string) error {
	action := "status"
	if len(args) > 0 {
		action = args[0]
	}
	switch action {
	case "start":
		if err := core.WriteConfig(mustLoad()); err != nil {
			return err
		}
		return svc.CoreStart()
	case "stop":
		return svc.CoreStop()
	case "restart":
		s := mustLoad()
		if err := core.WriteConfig(s); err != nil {
			return err
		}
		if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
			return err
		}
		return svc.CoreRestart()
	case "run":
		return runCore()
	case "use", "switch":
		if len(args) < 2 {
			return fmt.Errorf("用法：opensingbox core use <sing-box|mihomo>")
		}
		return switchCore(args[1])
	case "status":
		s, err := store.Load()
		if err != nil {
			return err
		}
		fmt.Printf("当前内核：%s（%s）\n", store.NormalizeCore(s.Core), coreStatusLine(store.NormalizeCore(s.Core)))
		if ver, ok := svc.CoreVersion(); ok {
			fmt.Printf("运行中，内核版本 %s\n", ver)
			return nil
		}
		fmt.Println("已停止")
		return nil
	default:
		return fmt.Errorf("用法：opensingbox core <start|stop|restart|status|use|run>")
	}
}

// coreStatusLine 说明某个内核二进制在不在。
func coreStatusLine(kind string) string {
	bin := store.BinPathFor(kind)
	if _, err := os.Stat(bin); err != nil {
		return "未安装"
	}
	return bin
}

// switchCore 切换内核：写设置 → 生成对应配置 → 校验 → 重启内核服务。
func switchCore(name string) error {
	kind := store.NormalizeCore(name)
	if _, err := os.Stat(store.BinPathFor(kind)); err != nil {
		return fmt.Errorf("%s 内核没有安装（%s 不存在），先跑一次安装脚本或手动放入二进制", kind, store.BinPathFor(kind))
	}
	s := mustLoad()
	s.Core = kind
	if err := s.Save(); err != nil {
		return err
	}
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	if err := core.Check(store.ConfigPathFor(kind)); err != nil {
		return err
	}
	if err := svc.CoreRestart(); err != nil {
		fmt.Printf("内核已切换为 %s（%s 已生成），但重启服务失败：%v\n", kind, store.ConfigPathFor(kind), err)
		fmt.Println("如果内核是以其他方式拉起的，重启对应进程或重新执行本命令即可生效")
		return nil
	}
	fmt.Printf("内核已切换为 %s，配置已生成并重启\n", kind)
	return nil
}

// runCore 是服务管理器调用的前端：按设置渲染配置、选二进制，再把自己变成内核进程的看护者。
// 这样切内核不用改 service 文件，重启服务自然换内核。
func runCore() error {
	s, err := store.Load()
	if err != nil {
		return err
	}
	kind := store.NormalizeCore(s.Core)
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	if err := os.MkdirAll(store.LogDir(), 0o755); err != nil {
		return err
	}
	// 限速是系统层的事，开机随内核一起下发；失败只记日志，不影响代理启动。
	if err := core.ApplyLimits(s.Limits); err != nil {
		fmt.Fprintf(os.Stderr, "限速下发失败（不影响代理）：%v\n", err)
	}

	var bin string
	var argv []string
	switch kind {
	case store.CoreMihomo:
		bin = store.MihomoPath()
		if err := os.MkdirAll(store.MihomoDataDir(), 0o755); err != nil {
			return err
		}
		argv = []string{"-d", store.MihomoDataDir(), "-f", store.MihomoConfigPath()}
	default:
		bin = store.CorePath()
		argv = []string{"run", "-c", store.ConfigPath()}
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("%s 内核不存在：%s", kind, bin)
	}

	logFile, err := os.OpenFile(store.CoreLogPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.Command(bin, argv...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 %s 失败：%w", kind, err)
	}
	pidPath := filepath.Join(store.DataDir(), "core.pid")
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644)

	sigCh := make(chan os.Signal, 4)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGHUP)
	go func() {
		for sg := range sigCh {
			// 转给内核，让 sing-box / mihomo 自己优雅退出
			_ = cmd.Process.Signal(sg)
		}
	}()

	err = cmd.Wait()
	_ = os.Remove(pidPath)
	if err != nil {
		// 被信号结束属于正常停止，不当作失败往上抛
		if ee, ok := err.(*exec.ExitError); ok && !ee.Success() {
			if status, ok := ee.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return nil
			}
		}
	}
	return err
}

func cmdLogs(args []string) error {
	n := 100
	if len(args) > 0 {
		if v, err := strconv.Atoi(args[0]); err == nil && v > 0 {
			n = v
		}
	}
	b, err := os.ReadFile(store.CoreLogPath())
	if err != nil {
		return fmt.Errorf("读不到内核日志 %s", store.CoreLogPath())
	}
	lines := strings.Split(string(b), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	fmt.Println(strings.Join(lines, "\n"))
	return nil
}

func cmdUpdate() error {
	script := filepath.Join(store.Root(), "update.sh")
	if _, err := os.Stat(script); err != nil {
		fmt.Println("没有找到本地升级脚本，改为重新执行官方安装命令：")
		fmt.Println("  curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh")
		return nil
	}
	c := exec.Command("sh", script)
	c.Stdout, c.Stderr, c.Stdin = os.Stdout, os.Stderr, os.Stdin
	return c.Run()
}

func cmdUninstall(args []string) error {
	script := filepath.Join(store.Root(), "uninstall.sh")
	purge := len(args) > 0 && args[0] == "--purge"
	if _, err := os.Stat(script); err != nil {
		return fmt.Errorf("找不到卸载脚本 %s", script)
	}
	argv := []string{script}
	if purge {
		argv = append(argv, "--purge")
	}
	c := exec.Command("sh", argv...)
	c.Stdout, c.Stderr, c.Stdin = os.Stdout, os.Stderr, os.Stdin
	return c.Run()
}

func mustLoad() *store.Settings {
	s, err := store.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}
	return s
}

func or(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// cmdMode 查看或切换代理模式：规则 / 全局 / 直连。
// cmdLists 查看或修改黑白名单；改完立即重渲染配置并重启内核。
func cmdLists(args []string) error {
	s := mustLoad()
	lists := s.Lists.Clean()

	if len(args) == 0 || args[0] != "set" {
		printList := func(name string, v []string) {
			if len(v) == 0 {
				fmt.Printf("%-10s（空）\n", name)
				return
			}
			fmt.Printf("%-10s%v\n", name, v)
		}
		fmt.Println("黑白名单（强制走代理 / 强制直连，优先级高于代理模式）")
		printList("代理域名", lists.ProxyDomains)
		printList("直连域名", lists.DirectDomains)
		printList("代理 IP", lists.ProxyCIDRs)
		printList("直连 IP", lists.DirectCIDRs)
		printList("代理进程", lists.ProxyProcs)
		printList("直连进程", lists.DirectProcs)
		fmt.Println("局域网段（127/8、10/8、172.16/12、192.168/16、100.64/10、fe80::/10）内置直连，不用写进来")
		fmt.Println("进程写名字（telegram）或完整路径（/usr/bin/curl），只有走 TUN 的流量能识别进程")
		return nil
	}

	noRestart := false
	vals := make([]string, 0, len(args))
	for _, a := range args[1:] {
		if a == "--no-restart" {
			noRestart = true
			continue
		}
		vals = append(vals, a)
	}
	if len(vals) == 0 {
		return fmt.Errorf("用法：opensingbox lists set <proxy-dom|direct-dom|proxy-cidr|direct-cidr|proxy-proc|direct-proc> 值...（不给值等于清空）")
	}
	table, items := vals[0], vals[1:]
	// 支持逗号分隔一次写多条
	flat := make([]string, 0, len(items))
	for _, it := range items {
		for _, part := range strings.Split(it, ",") {
			if p := strings.TrimSpace(part); p != "" {
				flat = append(flat, p)
			}
		}
	}
	switch table {
	case "proxy-dom", "proxy-domain", "proxydom":
		s.Lists.ProxyDomains = flat
	case "direct-dom", "direct-domain", "directdom":
		s.Lists.DirectDomains = flat
	case "proxy-cidr", "proxy-ip", "proxyip":
		s.Lists.ProxyCIDRs = flat
	case "direct-cidr", "direct-ip", "directip":
		s.Lists.DirectCIDRs = flat
	case "proxy-proc", "proxy-process", "proxyproc":
		s.Lists.ProxyProcs = flat
	case "direct-proc", "direct-process", "directproc":
		s.Lists.DirectProcs = flat
	default:
		return fmt.Errorf("未知的表名：%s（可用 proxy-dom / direct-dom / proxy-cidr / direct-cidr / proxy-proc / direct-proc）", table)
	}
	s.Lists = s.Lists.Clean()
	if err := s.Save(); err != nil {
		return err
	}
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
		return err
	}
	if noRestart {
		fmt.Println("名单已保存，配置已重新生成（按 --no-restart 跳过重启）")
		return nil
	}
	if err := svc.CoreRestart(); err != nil {
		fmt.Printf("名单已保存，配置已重生成，但重启服务失败：%v\n", err)
		return nil
	}
	fmt.Println("名单已保存并生效")
	return nil
}

func cmdMode(args []string) error {
	noRestart := false
	if len(args) > 1 && args[1] == "--no-restart" {
		noRestart = true
	}
	s := mustLoad()
	if len(args) == 0 {
		fmt.Printf("%s（%s）\n", store.ModeLabel(s.Mode), store.NormalizeMode(s.Mode))
		return nil
	}
	if !store.ValidMode(args[0]) {
		return fmt.Errorf("用法：opensingbox mode <rule|global|direct>")
	}
	next := store.NormalizeMode(args[0])
	s.Mode = next
	if err := s.Save(); err != nil {
		return err
	}
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
		return err
	}
	if noRestart {
		fmt.Printf("代理模式已改为 %s，配置已生成（按 --no-restart 跳过重启）\n", store.ModeLabel(next))
		return nil
	}
	if err := svc.CoreRestart(); err != nil {
		fmt.Printf("代理模式已改为 %s，配置已重生成，但重启服务失败：%v\n", store.ModeLabel(next), err)
		return nil
	}
	fmt.Printf("代理模式已切换为 %s，配置已重生成并重启\n", store.ModeLabel(next))
	return nil
}

// ---------- 多订阅源 ----------

func cmdSubAdd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法：opensingbox sub add [名称] <订阅链接>")
	}
	link := args[len(args)-1]
	name := strings.TrimSpace(strings.Join(args[:len(args)-1], " "))
	if !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
		return fmt.Errorf("订阅源要是 http(s) 链接")
	}
	s := mustLoad()
	for _, src := range s.Subs {
		if src.URL == link {
			return fmt.Errorf("这条订阅已经在列表里了")
		}
	}
	if name == "" {
		name = hostOf(link)
	}
	src := s.AddSub(name, link)
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Printf("已添加订阅源：%s（%s）\n", src.Name, src.URL)
	fmt.Println("接着执行：opensingbox sub merge")
	return nil
}

func cmdSubList() error {
	s := mustLoad()
	if len(s.Subs) == 0 {
		fmt.Println("还没有订阅源，用 opensingbox sub add [名称] <链接> 添加")
		return nil
	}
	fmt.Printf("%-12s %-8s %-20s %s\n", "名称", "状态", "节点数 / 更新时间", "链接")
	for _, src := range s.Subs {
		state := "启用"
		if src.Disabled {
			state = "停用"
		}
		note := fmt.Sprintf("%d 个", src.Count)
		if src.Updated != "" {
			note += " / " + src.Updated
		}
		fmt.Printf("%-12s %-8s %-20s %s\n", src.Name, state, note, src.URL)
	}
	fmt.Printf("\n合并后当前节点数：%d\n", len(s.Nodes))
	return nil
}

func cmdSubMerge(args []string) error {
	noRestart := len(args) > 0 && args[0] == "--no-restart"
	s := mustLoad()
	groups := make([]sub.NamedNodes, 0, len(s.Subs))
	now := time.Now().Format("2006-01-02 15:04:05")
	okCount := 0
	for i := range s.Subs {
		src := &s.Subs[i]
		if src.Disabled || strings.TrimSpace(src.URL) == "" {
			continue
		}
		body, err := panel.FetchSubscriptionForCLI(src.URL, panel.Version)
		if err != nil {
			fmt.Printf("[!] %s 拉取失败：%v\n", src.Name, err)
			continue
		}
		res := sub.Parse(body)
		src.Count = len(res.Nodes)
		src.Updated = now
		if len(res.Nodes) == 0 {
			fmt.Printf("[!] %s 没解析出节点\n", src.Name)
			continue
		}
		okCount++
		fmt.Printf("==> %s：%d 个节点\n", src.Name, len(res.Nodes))
		groups = append(groups, sub.NamedNodes{Name: src.Name, Nodes: res.Nodes})
	}
	if len(groups) == 0 {
		return fmt.Errorf("所有订阅源都没拉到节点")
	}
	groups = sub.SortGroups(groups, s.SubRule.Order)
	s.Nodes = sub.MergeWith(groups, s.SubRule)
	s.SubUpdated = now
	s.Selected = "auto"
	if err := s.Save(); err != nil {
		return err
	}
	fmt.Printf("合并完成：%d 个源，去重后 %d 个节点\n", okCount, len(s.Nodes))
	if err := core.WriteConfig(s); err != nil {
		return err
	}
	if err := core.Check(store.ConfigPathFor(s.Core)); err != nil {
		fmt.Printf("警告：%v\n", err)
		return nil
	}
	if noRestart {
		fmt.Println("按 --no-restart 跳过重启，配置已生成")
		return nil
	}
	if err := svc.CoreRestart(); err != nil {
		fmt.Printf("配置已生成，但重启服务失败：%v\n", err)
		return nil
	}
	fmt.Println("内核已重启，合并结果已生效")
	return nil
}

func cmdSubURL() error {
	s := mustLoad()
	if s.SubToken == "" {
		s.EnsureSubToken()
		if err := s.Save(); err != nil {
			return err
		}
	}
	ip := lanIP()
	base := fmt.Sprintf("http://%s:%d%s", ip, s.PanelPort, s.SubPath())
	fmt.Printf("通用订阅（base64）：%s\n", base)
	fmt.Printf("Clash 订阅        ：%s?target=clash\n", base)
	fmt.Printf("明文链接          ：%s?target=links\n", base)
	return nil
}

// hostOf 取链接的域名，用作订阅源默认名称。
func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return strings.TrimPrefix(u.Host, "www.")
	}
	return "订阅"
}

// lanIP 取本机对外出口地址，用来拼给其它设备用的订阅链接。
func lanIP() string { return store.LanIP() }

// cmdLimit 管理按 IP 段的限速（系统层 tc，与内核无关）。
func cmdLimit(args []string) error {
	s := mustLoad()
	sub := "show"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "show":
		l := s.Limits.Normalize()
		dev := core.RateDevice(l)
		fmt.Printf("限速网卡：%s\n", orDash(dev))
		if len(l.Rules) == 0 {
			fmt.Println("限速条目：（空）")
			return nil
		}
		for _, r := range l.Rules {
			fmt.Printf("  %-20s 下行 %s / 上行 %s\n", r.CIDR, kbit(r.Down), kbit(r.Up))
		}
		return nil
	case "dry-run":
		l := s.Limits.Normalize()
		if len(l.Rules) == 0 {
			fmt.Println("没有限速条目")
			return nil
		}
		dev := core.RateDevice(l)
		for _, line := range core.BuildRatePlan(l, dev).Lines() {
			fmt.Println(line)
		}
		return nil
	case "apply":
		if err := core.ApplyLimits(s.Limits); err != nil {
			return err
		}
		fmt.Println("限速已下发")
		return nil
	case "clear":
		if err := core.ClearLimits(); err != nil {
			return fmt.Errorf("清理时出错（部分规则可能已撤掉）：%w", err)
		}
		fmt.Println("限速已撤掉")
		return nil
	case "set":
		// limit set <CIDR> <下行kbps> <上行kbps>... / limit dev <网卡>
		rest := args[1:]
		if len(rest) > 0 && rest[0] == "dev" {
			if len(rest) < 2 {
				return fmt.Errorf("用法：opensingbox limit dev <网卡名>")
			}
			s.Limits.Device = rest[1]
			if err := s.Save(); err != nil {
				return err
			}
			fmt.Printf("限速网卡改为 %s（重新 apply 生效）\n", rest[1])
			return nil
		}
		if len(rest) > 0 && rest[0] == "rm" {
			keep := make([]store.RateLimit, 0, len(s.Limits.Rules))
			for _, r := range s.Limits.Rules {
				if r.CIDR != rest[1] {
					keep = append(keep, r)
				}
			}
			s.Limits.Rules = keep
			if err := s.Save(); err != nil {
				return err
			}
			return core.ApplyLimits(s.Limits)
		}
		// 每 3 个一组：CIDR 下行 上行
		if len(rest) == 0 || len(rest)%3 != 0 {
			return fmt.Errorf("用法：opensingbox limit set <CIDR> <下行kbps> <上行kbps> [更多三元组...]（0 表示该方向不限）")
		}
		for i := 0; i+2 < len(rest); i += 3 {
			down, err1 := strconv.Atoi(rest[i+1])
			up, err2 := strconv.Atoi(rest[i+2])
			if err1 != nil || err2 != nil {
				return fmt.Errorf("带宽要写整数 kbps：%s %s %s", rest[i], rest[i+1], rest[i+2])
			}
			s.Limits.Rules = append(s.Limits.Rules, store.RateLimit{CIDR: rest[i], Down: down, Up: up})
		}
		s.Limits = s.Limits.Normalize()
		if err := s.Save(); err != nil {
			return err
		}
		if err := core.ApplyLimits(s.Limits); err != nil {
			return err
		}
		fmt.Println("限速已保存并下发")
		return nil
	default:
		return fmt.Errorf("用法：opensingbox limit [show|dry-run|apply|clear|set ...|dev <网卡>]")
	}
}

func orDash(s string) string {
	if s == "" {
		return "（自动探测失败，请在设置里指定）"
	}
	return s
}

func kbit(v int) string {
	if v <= 0 {
		return "不限"
	}
	return fmt.Sprintf("%d kbps", v)
}
