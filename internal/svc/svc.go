// Package svc 屏蔽 openwrt（procd）与 systemd 两种服务管理的差异。
package svc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
)

// 服务名，安装脚本按这个名字铺装服务。
const (
	CoreService  = "opensingbox"
	PanelService = "opensingbox-panel"
)

// Kind 返回 init 系统类型：openwrt / systemd / unknown。
func Kind() string {
	if _, err := os.Stat("/etc/init.d/" + CoreService); err == nil {
		if _, err := os.Stat("/etc/openwrt_release"); err == nil {
			return "openwrt"
		}
		if _, err := exec.LookPath("systemctl"); err != nil {
			return "openwrt"
		}
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		if _, err := os.Stat("/run/systemd/system"); err == nil {
			return "systemd"
		}
	}
	if _, err := os.Stat("/etc/init.d/" + CoreService); err == nil {
		return "openwrt"
	}
	return "unknown"
}

func control(service, action string) error {
	switch Kind() {
	case "systemd":
		out, err := exec.Command("systemctl", action, service).CombinedOutput()
		if err != nil {
			return fmt.Errorf("systemctl %s %s 失败：%s", action, service, strings.TrimSpace(string(out)))
		}
		return nil
	case "openwrt":
		script := filepath.Join("/etc/init.d", service)
		out, err := exec.Command(script, action).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s %s 失败：%s", script, action, strings.TrimSpace(string(out)))
		}
		return nil
	default:
		return fmt.Errorf("当前系统没有可用的服务管理（既不是 systemd 也不是 openwrt procd）")
	}
}

// CoreStart / CoreStop / CoreRestart 控制内核服务。
func CoreStart() error   { return control(CoreService, "start") }
func CoreStop() error    { return control(CoreService, "stop") }
func CoreRestart() error { return control(CoreService, "restart") }

// PanelRestart 重启面板服务（改端口后需要）。
func PanelRestart() error { return control(PanelService, "restart") }

// PID 读取内核 pid 文件。
func PID() int {
	b, err := os.ReadFile(filepath.Join(store.DataDir(), "core.pid"))
	if err != nil {
		return 0
	}
	var pid int
	fmt.Sscanf(strings.TrimSpace(string(b)), "%d", &pid)
	return pid
}

// CoreVersion 通过 Clash API 取内核版本，同时用于探活。
func CoreVersion() (string, bool) {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get("http://" + core.ClashAPI + "/version")
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	var v struct {
		Version string `json:"version"`
		Meta    bool   `json:"meta"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return "", false
	}
	if v.Version == "" {
		return "", false
	}
	return v.Version, true
}

// CoreRunning 判断内核是否在跑。
func CoreRunning() bool {
	if _, ok := CoreVersion(); ok {
		return true
	}
	if pid := PID(); pid > 0 {
		if p, err := os.FindProcess(pid); err == nil {
			_ = p
			return true
		}
	}
	return false
}
