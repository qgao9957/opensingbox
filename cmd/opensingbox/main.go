// opensingbox 命令行：sing-box 路由器端的一体化安装管理工具。
package main

import (
	"flag"
	"fmt"
	"net/http"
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
  sub <链接|文件|-->    导入订阅（- 表示从标准输入读取）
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
	fmt.Printf("opensingbox 面板 %s 监听 %s\n", panel.Version, addr)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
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
	fmt.Printf("面板端口  : %d\n", s.PanelPort)
	fmt.Printf("节点数    : %d（其中 %d 个只有 mihomo 能用）\n", len(s.Nodes), countMihomoOnly(s))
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
		return fmt.Errorf("用法：opensingbox sub <订阅链接|文件路径|->")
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
		if store.NormalizeCore(s.Core) == store.CoreSingBox {
			fmt.Printf("提示：其中 %d 个 naive 节点只有 mihomo 内核能用，当前 sing-box 内核会跳过它们\n", n)
			fmt.Println("      需要的话执行：opensingbox core use mihomo")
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