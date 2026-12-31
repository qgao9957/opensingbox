package panel

// 面板与内核的一键更新。
//
// 面板本身就是一个可执行文件（bin/opensingbox），所以面板更新 = 下载新版本、
// 校验 sha256、替换自身、重启服务；内核更新复用 core.FetchCore（会重新下载
// 与当前面板配套的 sing-box / mihomo）。
//
// 国内直连 GitHub 常被重置，所有请求都支持镜像前缀，默认 https://gh-proxy.com
// （实测能拿到 release 的 JSON 与资产，见 docs/install.md 的镜像表）。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/core"
	"github.com/qgao9957/opensingbox/internal/store"
	"github.com/qgao9957/opensingbox/internal/svc"
)

const (
	updRepo     = "qgao9957/opensingbox"
	updAPIURL   = "https://api.github.com/repos/" + updRepo + "/releases/latest"
	updDLPrefix = "https://github.com/" + updRepo + "/releases/download"
)

// updBuiltinMirrors 是内置的 GitHub 加速前缀，第一个也是默认值。
var updBuiltinMirrors = []string{"https://gh-proxy.com", "https://ghproxy.net"}

// updState 存在 data/update.json，记住镜像与上次查到的版本。
type updState struct {
	Mirror    string `json:"mirror"`
	Latest    string `json:"latest"`
	Notes     string `json:"notes"`
	CheckedAt string `json:"checked_at"`
}

func updStatePath() string { return filepath.Join(store.DataDir(), "update.json") }

func loadUpd() updState {
	var st updState
	if b, err := os.ReadFile(updStatePath()); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if strings.TrimSpace(st.Mirror) == "" {
		st.Mirror = updBuiltinMirrors[0]
	}
	return st
}

func saveUpd(st updState) {
	if err := os.MkdirAll(store.DataDir(), 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(updStatePath(), append(b, '\n'), 0o600)
}

// updCandidates 按「用户设置的镜像 → 直连 → 其它内置镜像」给出候选地址。
func updCandidates(raw, mirror string) []string {
	raw = strings.TrimSpace(raw)
	m := strings.TrimRight(strings.TrimSpace(mirror), "/")
	var out []string
	seen := map[string]bool{}
	add := func(u string) {
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		out = append(out, u)
	}
	if m != "" {
		add(m + "/" + raw)
	}
	add(raw)
	for _, b := range updBuiltinMirrors {
		if strings.TrimRight(b, "/") == m {
			continue
		}
		add(b + "/" + raw)
	}
	return out
}

// updFetchText 取一小段文本（release JSON、sha256），依次试候选地址。
func updFetchText(raw, mirror string, timeout time.Duration) ([]byte, string, error) {
	c := &http.Client{Timeout: timeout}
	var lastErr error
	for _, u := range updCandidates(raw, mirror) {
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "opensingbox/"+Version)
		req.Header.Set("Accept", "application/vnd.github+json, */*")
		resp, err := c.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("%s：%w", u, err)
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("%s：%w", u, err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("%s：HTTP %d", u, resp.StatusCode)
			continue
		}
		return body, u, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("没有可用地址")
	}
	return nil, "", lastErr
}

// updFetchFile 流式下载到 dst，成功返回实际用的地址。
func updFetchFile(raw, mirror, dst string, timeout time.Duration, logf func(string, ...any)) (string, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	c := &http.Client{Timeout: timeout}
	var lastErr error
	for _, u := range updCandidates(raw, mirror) {
		logf("下载 %s", u)
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "opensingbox/"+Version)
		resp, err := c.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("%s：%w", u, err)
			logf("失败：%v", err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("%s：HTTP %d", u, resp.StatusCode)
			logf("失败：HTTP %d", resp.StatusCode)
			continue
		}
		f, err := os.Create(dst)
		if err != nil {
			resp.Body.Close()
			return "", err
		}
		n, err := io.Copy(f, resp.Body)
		f.Close()
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("%s：%w", u, err)
			logf("写入失败：%v", err)
			_ = os.Remove(dst)
			continue
		}
		if n < 512<<10 {
			lastErr = fmt.Errorf("%s：文件过小（%d 字节）", u, n)
			logf("内容异常：%d 字节", n)
			_ = os.Remove(dst)
			continue
		}
		return u, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("没有可用地址")
	}
	return "", lastErr
}

type ghAsset struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	URL  string `json:"browser_download_url"`
}

type ghRelease struct {
	Tag        string    `json:"tag_name"`
	Name       string    `json:"name"`
	Body       string    `json:"body"`
	HTMLURL    string    `json:"html_url"`
	Prerelease bool      `json:"prerelease"`
	Assets     []ghAsset `json:"assets"`
}

func updLatest(mirror string) (*ghRelease, error) {
	b, u, err := updFetchText(updAPIURL, mirror, 20*time.Second)
	if err != nil {
		return nil, err
	}
	var rel ghRelease
	if err := json.Unmarshal(b, &rel); err != nil {
		return nil, fmt.Errorf("解析 release 失败（%s）：%w", u, err)
	}
	if strings.TrimSpace(rel.Tag) == "" {
		return nil, fmt.Errorf("release 里没有 tag（%s）", u)
	}
	return &rel, nil
}

func normVer(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

func ensureV(v string) string {
	v = normVer(v)
	if v == "" {
		return ""
	}
	return "v" + v
}

// updNeeds 判断是否需要更新（版本号不同就算，允许主动回退到指定版本）。
func updNeeds(installed, target string) bool {
	t := normVer(target)
	if t == "" {
		return false
	}
	return normVer(installed) != t
}

// pickVersion 从 `sing-box version 1.14.11` / `Mihomo Meta v1.19.36 linux amd64`
// 这类输出里挑第一个版本号。
func pickVersion(s string) string {
	for _, f := range strings.Fields(s) {
		f = strings.TrimPrefix(f, "v")
		if len(f) < 3 || f[0] < '0' || f[0] > '9' {
			continue
		}
		if !strings.Contains(f, ".") {
			continue
		}
		ok := true
		for _, r := range f {
			if (r < '0' || r > '9') && r != '.' && r != '-' {
				ok = false
				break
			}
		}
		if ok {
			return f
		}
	}
	return ""
}

// updBinVersion 直接跑二进制取版本，取不到返回空串。
func updBinVersion(path string, args ...string) string {
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, path, args...).CombinedOutput()
	return pickVersion(string(out))
}

func sha256File(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// updRemoteSha 取 `<资产>.sha256` 里的第一个字段（发布流程写的是 "hash  文件名"）。
func updRemoteSha(raw, mirror string) string {
	b, _, err := updFetchText(raw, mirror, 20*time.Second)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) > 0 && len(f[0]) == 64 {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

func trimNotes(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// replacePanelBinary 下载并替换掉当前正在跑的可执行文件。
func replacePanelBinary(target, mirror string, force bool, logf func(string, ...any)) (bool, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if target == "" {
		rel, err := updLatest(mirror)
		if err != nil {
			return false, fmt.Errorf("查询最新版本失败：%w", err)
		}
		target = rel.Tag
	}
	if !updNeeds(Version, target) && !force {
		logf("面板已经是 %s，无需更新", ensureV(normVer(Version)))
		return false, nil
	}

	exe, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("拿不到当前可执行文件路径：%w", err)
	}
	if real, e := filepath.EvalSymlinks(exe); e == nil {
		exe = real
	}
	arch := runtime.GOARCH
	base := updDLPrefix + "/" + ensureV(normVer(target)) + "/opensingbox-linux-" + arch

	// 临时文件放在 exe 同目录，保证 rename 不跨文件系统。
	tmp := exe + ".new"
	_ = os.Remove(tmp)
	defer func() { _ = os.Remove(tmp) }()

	logf("面板更新：%s → %s（%s）", ensureV(normVer(Version)), ensureV(normVer(target)), "linux-"+arch)
	if _, err := updFetchFile(base, mirror, tmp, 15*time.Minute, logf); err != nil {
		return false, fmt.Errorf("面板下载失败：%w", err)
	}

	hdr := make([]byte, 4)
	if f, err := os.Open(tmp); err == nil {
		_, _ = io.ReadFull(f, hdr)
		f.Close()
	}
	if string(hdr) != "\x7fELF" {
		return false, fmt.Errorf("下载到的不是可执行文件（多半是被镜像返回了错误页）")
	}
	if want := updRemoteSha(base+".sha256", mirror); want != "" {
		got := sha256File(tmp)
		if !strings.EqualFold(want, got) {
			return false, fmt.Errorf("sha256 校验不通过（期望 %s，实际 %s）", want, got)
		}
		logf("sha256 校验通过")
	} else {
		logf("没取到 .sha256，跳过校验")
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return false, fmt.Errorf("设置可执行权限失败：%w", err)
	}
	bak := exe + ".bak"
	_ = os.Remove(bak)
	if err := copyFile(exe, bak); err != nil {
		logf("备份旧二进制失败（继续）：%v", err)
	} else {
		logf("旧二进制已备份：%s", bak)
	}
	if err := os.Rename(tmp, exe); err != nil {
		return false, fmt.Errorf("替换失败（常见原因：overlay 空间不足或文件系统只读）：%w", err)
	}
	logf("面板文件已替换为 %s", ensureV(normVer(target)))
	return true, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// handleUpdate 处理 /api/update：GET 查版本，POST 执行更新。
func (sv *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sv.handleUpdateStatus(w, r)
	case http.MethodPost:
		sv.handleUpdateRun(w, r)
	default:
		methodNotAllowed(w)
	}
}

func (sv *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	st := loadUpd()
	mirror := strings.TrimSpace(r.URL.Query().Get("mirror"))
	if mirror == "" {
		mirror = st.Mirror
	}
	sbInstalled := updBinVersion(store.CorePath(), "version")
	mhInstalled := updBinVersion(store.MihomoPath(), "-v")

	resp := map[string]any{
		"panel_version": Version,
		"mirror":        mirror,
		"mirrors":       updBuiltinMirrors,
		"singbox":       map[string]any{"installed": sbInstalled, "target": normVer(core.SingBoxVersion)},
		"mihomo":        map[string]any{"installed": mhInstalled, "target": normVer(core.MihomoVersion)},
		"checked_at":    st.CheckedAt,
		"cached_latest": st.Latest,
		"core_has_update": updNeeds(sbInstalled, core.SingBoxVersion) ||
			updNeeds(mhInstalled, core.MihomoVersion),
	}

	// 默认读缓存（打开面板不发请求、不耗 GitHub 匿名配额 60 次/小时）；
	// 点「检查更新」带 force=1 才真去查；缓存为空时也查一次。
	useCache := r.URL.Query().Get("force") == "" && st.Latest != ""
	if useCache {
		resp["latest"] = st.Latest
		resp["notes"] = trimNotes(st.Notes, 1200)
		resp["panel_has_update"] = updNeeds(Version, st.Latest)
		writeJSON(w, 200, resp)
		return
	}

	rel, err := updLatest(mirror)
	if err != nil {
		resp["error"] = err.Error()
		resp["latest"] = st.Latest
		resp["panel_has_update"] = updNeeds(Version, st.Latest)
		writeJSON(w, 200, resp)
		return
	}
	st.Mirror, st.Latest, st.Notes = mirror, rel.Tag, rel.Body
	st.CheckedAt = time.Now().Format("2006-01-02 15:04:05")
	saveUpd(st)
	resp["latest"] = rel.Tag
	resp["notes"] = trimNotes(rel.Body, 1200)
	resp["url"] = rel.HTMLURL
	resp["prerelease"] = rel.Prerelease
	resp["checked_at"] = st.CheckedAt
	resp["panel_has_update"] = updNeeds(Version, rel.Tag)
	writeJSON(w, 200, resp)
}

func (sv *Server) handleUpdateRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Panel    bool   `json:"panel"`
		Core     bool   `json:"core"`
		CoreName string `json:"core_name"`
		Version  string `json:"version"`
		Mirror   string `json:"mirror"`
		Force    bool   `json:"force"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "请求格式错误"})
		return
	}
	if !req.Panel && !req.Core {
		writeJSON(w, 400, map[string]any{"error": "至少选一项：面板 / 内核"})
		return
	}
	st := loadUpd()
	mirror := strings.TrimSpace(req.Mirror)
	if mirror == "" {
		mirror = st.Mirror
	}
	st.Mirror = mirror
	saveUpd(st)

	var logs []string
	logf := func(format string, a ...any) { logs = append(logs, fmt.Sprintf(format, a...)) }
	logf("开始更新：面板=%v 内核=%v 镜像=%s", req.Panel, req.Core, mirror)

	panelUpdated, coreUpdated := false, false
	var panelErr, coreErr error

	if req.Panel {
		panelUpdated, panelErr = replacePanelBinary(req.Version, mirror, req.Force, logf)
		if panelErr != nil {
			logf("面板更新失败：%v", panelErr)
		}
	}
	if req.Core {
		which := strings.TrimSpace(req.CoreName)
		// 前端传的是 singbox / mihomo，这里统一成内核常量名
		if which == "singbox" || which == store.CoreSingBox {
			which = store.CoreSingBox
		} else if which == store.CoreMihomo {
			which = store.CoreMihomo
		} else {
			which = "both"
		}
		if which == "both" {
			logf("内核更新到本面板配套版本：sing-box %s / mihomo %s", core.SingBoxVersion, core.MihomoVersion)
		} else {
			logf("只更新 %s 内核", which)
		}
		problems, err := core.FetchCore(core.FetchOptions{
			Core:   which,
			Force:  true,
			Mirror: mirror,
			Log:    func(s string) { logf("%s", s) },
		})
		coreErr = err
		for _, p := range problems {
			logf("内核：%s", p)
			if coreErr == nil {
				coreErr = fmt.Errorf("%s", p)
			}
		}
		if coreErr == nil {
			coreUpdated = true
			logf("内核文件已更新")
			if err := svc.CoreRestart(); err != nil {
				logf("内核重启失败（新内核已落盘，可手动重启）：%v", err)
			} else {
				logf("内核已重启")
			}
		}
	}

	out := map[string]any{
		"ok":            panelErr == nil && coreErr == nil,
		"panel_updated": panelUpdated,
		"core_updated":  coreUpdated,
		"log":           logs,
	}
	if panelErr != nil {
		out["panel_error"] = panelErr.Error()
	}
	if coreErr != nil {
		out["core_error"] = coreErr.Error()
	}
	if panelUpdated {
		out["restart_panel"] = true
		out["message"] = "面板已替换，正在重启面板服务，稍后刷新页面"
	}
	writeJSON(w, 200, out)

	// 面板二进制被换掉后必须重启才生效；延迟一下让上面的响应先写出去。
	if panelUpdated {
		go func() {
			time.Sleep(1200 * time.Millisecond)
			if err := svc.PanelRestart(); err != nil {
				// 没有服务管理器（比如手动 ./opensingbox panel）时只能提示用户
				log.Printf("面板已更新到新版本，但自动重启失败：%v；请手动重启 opensingbox-panel 服务", err)
			}
		}()
	}
}
