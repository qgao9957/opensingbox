package core

// naive 出站的可用性探测。
//
// 事实：sing-box 从 1.13.0 起有 naive 出站（编译标签 with_naive_outbound），
// 但它不是纯 Go 实现，要调用 Chromium 的 cronet 动态库：
//   - 官方 Linux 发行包编进了这个出站（version 的输出里有 with_naive_outbound），
//     但运行时找不到库，配置一加载就 FATAL: cronet: library not found，内核直接起不来；
//   - 只有装了 libcronet 的构建/平台（官方 Android、Windows 安装包，或自己带库编译的版本）才能真正拨号。
// mihomo 那边是原生实现，不存在这个问题。
//
// 所以这里不猜，直接拿当前 bin/sing-box 跑一份最小 naive 配置的 check，
// 结果按二进制的大小 + 修改时间缓存，避免每次渲染配置都探一遍。

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

var (
	cronetMu    sync.Mutex
	cronetCache = map[string]bool{}
)

// NaiveSupported 报告当前 sing-box 二进制能不能真正跑 naive 出站。
func NaiveSupported() bool {
	bin := store.CorePath()
	key := bin
	if st, err := os.Stat(bin); err == nil {
		key = bin + "|" + strconv.FormatInt(st.Size(), 10) + "|" + strconv.FormatInt(st.ModTime().Unix(), 10)
	}
	cronetMu.Lock()
	if v, ok := cronetCache[key]; ok {
		cronetMu.Unlock()
		return v
	}
	cronetMu.Unlock()

	ok := probeNaive(bin)
	cronetMu.Lock()
	cronetCache[key] = ok
	cronetMu.Unlock()
	return ok
}

// probeNaive 用一份只有 naive 出站的最小配置试跑 sing-box check。
func probeNaive(bin string) bool {
	if _, err := os.Stat(bin); err != nil {
		return false
	}
	dir, err := os.MkdirTemp("", "opensingbox-cronet-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)

	cfg := `{"log":{"level":"error"},"outbounds":[` +
		`{"type":"naive","tag":"probe","server":"127.0.0.1","server_port":443,` +
		`"username":"u","password":"p","tls":{"enabled":true,"server_name":"127.0.0.1"}}]}`
	path := filepath.Join(dir, "probe.json")
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_, err = exec.CommandContext(ctx, bin, "check", "-c", path).CombinedOutput()
	if err == nil {
		return true
	}
	// check 没过就一律按「不支持」处理：naive 节点一旦写进 sing-box 配置，
	// 内核是 FATAL 退出而不是跳过该节点，保守一点宁可少放一个节点，也别让整机断网。
	return false
}
