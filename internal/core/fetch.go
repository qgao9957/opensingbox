package core

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/qgao9957/opensingbox/internal/store"
)

// 做 IPK / APK 包时，内核（150MB+）和前端不进包：装完由 `opensingbox fetch-core`
// 或服务首次启动时拉取。这样包只有面板本身（几 MB），flashtore 小的机器也装得下。

const (
	SingBoxVersion = "v1.14.11"
	MihomoVersion  = "v1.19.36"

	geositeURL = "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs"
	geoipURL   = "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs"
	// 「国外」那一类用的境外规则集（geolocation-!cn），拉不到只会让「国外」这条规则不生效
	geositeGlobalURL = "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-geolocation-!cn.srs"
	webURL           = "https://github.com/Zephyruso/zashboard/releases/latest/download/dist.zip"
)

// FetchOptions 控制 fetch-core 拉什么。
type FetchOptions struct {
	Core    string // sing-box / mihomo / both / ""（跟随当前设置）
	Web     bool
	Ruleset bool
	Force   bool   // 已存在也重新下载
	Mirror  string // 加速前缀，如 https://ghfast.top
	Log     func(string)
}

func (o FetchOptions) log(format string, a ...any) {
	if o.Log != nil {
		o.Log(fmt.Sprintf(format, a...))
	}
}

func (o FetchOptions) url(u string) string {
	if m := strings.TrimRight(strings.TrimSpace(o.Mirror), "/"); m != "" {
		return m + "/" + u
	}
	return u
}

// Arch 把 GOARCH 映射成内核发行包里的架构名。
func Arch() (string, error) {
	switch runtime.GOARCH {
	case "amd64":
		return "amd64", nil
	case "arm64":
		return "arm64", nil
	case "arm":
		return "armv7", nil
	case "mipsle":
		return "mipsle-softfloat", nil
	}
	return "", fmt.Errorf("暂不支持的架构：%s（只支持 amd64 / arm64）", runtime.GOARCH)
}

// UseMusl 判断该下 musl 静态包：OpenWrt 就是 musl，glibc 包在上面缺 libc.so.6 起不来。
func UseMusl() bool {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("OPENSINGBOX_INIT"))); v != "" {
		return v == "openwrt"
	}
	if _, err := os.Stat("/etc/openwrt_release"); err == nil {
		return true
	}
	return false
}

func httpGet(u string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "opensingbox")
	c := &http.Client{Timeout: 30 * time.Minute}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, u)
	}
	return resp, nil
}

// downloadTo 把 url 落到临时文件，返回路径。
func downloadTo(u, dir string) (string, error) {
	resp, err := httpGet(u)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	f, err := os.CreateTemp(dir, "dl-*")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), f.Close()
}

// tarGzFind 从 tar.gz 里挑出需要的文件写到 outDir。
// names 是要匹配的文件名（精确或前缀，如 libcronet.so）。
func tarGzFind(archive, outDir string, names []string) (map[string]string, error) {
	f, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	found := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(h.Name)
		key := ""
		for _, n := range names {
			if base == n || strings.HasPrefix(base, n) {
				key = n
				break
			}
		}
		if key == "" || found[key] != "" {
			continue
		}
		dest := filepath.Join(outDir, base)
		out, err := os.Create(dest)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return nil, err
		}
		if err := out.Close(); err != nil {
			return nil, err
		}
		found[key] = dest
	}
	return found, nil
}

// unzipTo 把 zip 解到 dir（扁平化 dist/ 一层）。
func unzipTo(archive, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, zf := range zr.File {
		name := strings.TrimPrefix(zf.Name, "dist/")
		if name == "" || strings.HasSuffix(name, "/") {
			continue
		}
		if strings.Contains(name, "..") {
			continue
		}
		dest := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(dest)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// FetchCore 拉取内核 / 前端 / 规则集。返回逐项失败的说明，成功项不出现在里面。
func FetchCore(o FetchOptions) ([]string, error) {
	arch, err := Arch()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(store.BinDir(), 0o755); err != nil {
		return nil, err
	}
	tmp := filepath.Join(store.Root(), "tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	want := o.Core
	if want == "" {
		if s, err := store.Load(); err == nil {
			want = store.NormalizeCore(s.Core)
		}
	}
	if want == "" {
		want = store.CoreSingBox
	}

	var problems []string
	needSB := want == "both" || want == store.CoreSingBox || want == ""
	needMH := want == "both" || want == store.CoreMihomo

	// ---- sing-box ----
	if needSB {
		dst := store.BinPathFor(store.CoreSingBox)
		if _, err := os.Stat(dst); err != nil || o.Force {
			num := strings.TrimPrefix(SingBoxVersion, "v")
			flavor := ""
			if UseMusl() {
				flavor = "-musl"
			}
			u := fmt.Sprintf("https://github.com/SagerNet/sing-box/releases/download/%s/sing-box-%s-linux-%s%s.tar.gz",
				SingBoxVersion, num, arch, flavor)
			o.log("下载 sing-box %s（linux-%s%s）：%s", num, arch, flavor, o.url(u))
			file, err := downloadTo(o.url(u), tmp)
			if err != nil {
				problems = append(problems, "sing-box 下载失败："+err.Error())
			} else {
				found, err := tarGzFind(file, tmp, []string{"sing-box", "libcronet.so"})
				if err != nil || found["sing-box"] == "" {
					problems = append(problems, "sing-box 解包失败")
				} else {
					if err := installFile(found["sing-box"], dst, 0o755); err != nil {
						problems = append(problems, "sing-box 安装失败："+err.Error())
					} else {
						o.log("sing-box 就绪：%s", dst)
					}
					if so := found["libcronet.so"]; so != "" {
						_ = installFile(so, filepath.Join(store.BinDir(), "libcronet.so"), 0o644)
					}
				}
			}
		} else {
			o.log("sing-box 已存在，跳过（--force 可重下）")
		}
	}

	// ---- mihomo ----
	if needMH {
		dst := store.MihomoPath()
		if _, err := os.Stat(dst); err != nil || o.Force {
			u := fmt.Sprintf("https://github.com/MetaCubeX/mihomo/releases/download/%s/mihomo-linux-%s-%s.gz",
				MihomoVersion, arch, MihomoVersion)
			o.log("下载 mihomo %s（linux-%s）", MihomoVersion, arch)
			file, err := downloadTo(o.url(u), tmp)
			if err != nil {
				problems = append(problems, "mihomo 下载失败："+err.Error())
			} else if err := gunzipFile(file, dst); err != nil {
				problems = append(problems, "mihomo 解压失败："+err.Error())
			} else {
				o.log("mihomo 就绪：%s", dst)
			}
		} else {
			o.log("mihomo 已存在，跳过（--force 可重下）")
		}
	}

	// ---- 前端 ----
	if o.Web {
		idx := filepath.Join(store.WebDir(), "index.html")
		if _, err := os.Stat(idx); err != nil || o.Force {
			o.log("下载 zashboard 前端")
			file, err := downloadTo(o.url(webURL), tmp)
			if err != nil {
				problems = append(problems, "前端下载失败："+err.Error())
			} else if err := os.MkdirAll(store.WebDir(), 0o755); err != nil {
				problems = append(problems, "前端目录创建失败："+err.Error())
			} else if err := unzipTo(file, store.WebDir()); err != nil {
				problems = append(problems, "前端解压失败："+err.Error())
			} else if _, err := os.Stat(idx); err != nil {
				problems = append(problems, "前端包里没有 index.html")
			} else {
				o.log("前端就绪：%s", store.WebDir())
			}
		} else {
			o.log("前端已存在，跳过（--force 可重下）")
		}
	}

	// ---- 规则集 ----
	if o.Ruleset {
		if err := os.MkdirAll(RuleSetDir(), 0o755); err != nil {
			return problems, err
		}
		for _, item := range []struct{ name, url string }{
			{"geosite-cn.srs", geositeURL},
			{"geoip-cn.srs", geoipURL},
			{globalRuleSetFile, geositeGlobalURL},
		} {
			dst := filepath.Join(RuleSetDir(), item.name)
			if _, err := os.Stat(dst); err == nil && !o.Force {
				o.log("%s 已存在，跳过", item.name)
				continue
			}
			file, err := downloadTo(o.url(item.url), tmp)
			if err != nil {
				problems = append(problems, item.name+" 下载失败："+err.Error())
				continue
			}
			if err := installFile(file, dst, 0o644); err != nil {
				problems = append(problems, item.name+" 写入失败："+err.Error())
			}
		}
	}
	return problems, nil
}

func installFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	to := dst + ".tmp"
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(to)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(to)
		return err
	}
	if err := os.Chmod(to, mode); err != nil {
		return err
	}
	return os.Rename(to, dst)
}

func gunzipFile(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	to := dst + ".tmp"
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, gz); err != nil {
		out.Close()
		os.Remove(to)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(to)
		return err
	}
	return os.Rename(to, dst)
}
