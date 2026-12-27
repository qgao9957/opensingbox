// fetch-core 命令：把内核 / 前端 / 规则集拉下来。
//
// 之所以用 init 分发而不是在 main.go 的 switch 里加一个 case：
// 这是包安装（IPK / APK）之后唯一必须补的动作，单独一个文件好维护，
// 也不动主程序的命令表。init 在 main 之前跑，命中就执行完退出。
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/qgao9957/opensingbox/internal/core"
)

func init() {
	if len(os.Args) < 2 {
		return
	}
	switch os.Args[1] {
	case "fetch-core", "fetch", "core-fetch", "download":
	default:
		return
	}
	if err := cmdFetchCore(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func cmdFetchCore(args []string) error {
	fs := flag.NewFlagSet("fetch-core", flag.ContinueOnError)
	coreArg := fs.String("core", "", "要下的内核：sing-box / mihomo / both，默认跟随当前设置")
	web := fs.Bool("web", false, "同时下载 zashboard 前端")
	ruleset := fs.Bool("ruleset", false, "同时下载规则集（geosite-cn / geoip-cn）")
	all := fs.Bool("all", false, "内核 + 前端 + 规则集全下")
	force := fs.Bool("force", false, "已存在也重新下载")
	mirror := fs.String("mirror", os.Getenv("OPENSINGBOX_MIRROR"), "下载加速前缀，例如 https://ghfast.top")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !*web && !*ruleset && !*all {
		// 不带开关时按「首次安装」处理：内核必下，前端和规则集缺了就补
		*all = true
	}
	o := core.FetchOptions{
		Core:    *coreArg,
		Web:     *web || *all,
		Ruleset: *ruleset || *all,
		Force:   *force,
		Mirror:  *mirror,
		Log:     func(s string) { fmt.Println(s) },
	}
	problems, err := core.FetchCore(o)
	if err != nil {
		return err
	}
	for _, p := range problems {
		fmt.Fprintf(os.Stderr, "⚠ %s\n", p)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d 项没下成功，检查网络后重试（可用 --mirror 加速）", len(problems))
	}
	fmt.Println("全部就绪")
	return nil
}
