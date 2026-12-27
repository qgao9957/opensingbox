# OpenWrt 软件包（.ipk / .apk）

OpenWrt 从 25.12 开始把包管理器从 opkg 换成了 apk，包格式也随之变了。所以这里有两代：

| 固件版本 | 包管理器 | 包格式 | 本仓库产出 |
| --- | --- | --- | --- |
| 21.02 ~ 24.10 | opkg | `.ipk` | `opensingbox_<版本>-1_<架构>.ipk` |
| 25.12 及以后 | apk (apk-tools 3) | `.apk` | `opensingbox-<版本>-r1-<架构>.apk` |

> `.apk` 不是 tar.gz，而是 apk-tools 3 的 ADB 容器（文件头是 `ADBd`），**手工拼不出来**，必须用 OpenWrt SDK 里的 `apk mkpkg` 打。`.ipk` 是外层 gzip 的 tar（里面有 `debian-binary` + `data.tar.gz` + `control.tar.gz`，不是 Debian 那种 ar 归档），纯脚本就能打。

## 包里面有什么

```
/opt/opensingbox/bin/opensingbox        面板 + 命令行（静态二进制，约 10MB）
/usr/bin/opensingbox                    软链，方便直接敲命令
/etc/init.d/opensingbox                 内核服务（procd）
/etc/init.d/opensingbox-panel           面板服务（procd，默认 3323）
/etc/config/opensingbox                 uci 配置
/etc/uci-defaults/90-opensingbox        首次安装初始化
/usr/share/opensingbox/fetch-core.sh    后台下载内核的脚本
```

**sing-box / mihomo 内核（合计约 150MB）不打进包里**，原因：

- 包体积从 3MB 涨到 60MB+，小 flash 设备直接装不下；
- 内核更新比面板频繁，绑在一起每次都得重下整个包；
- 只装需要的那个内核更省空间（单内核 68~85MB）。

装完第一次启动时，`/etc/init.d/opensingbox` 会发现内核缺失，自动在后台跑 `opensingbox fetch-core` 下载（日志 `/var/log/opensingbox-fetch.log`），下完自动拉起内核服务。也可以手动：

```sh
opensingbox fetch-core --core sing-box     # 只下 sing-box
opensingbox fetch-core --core both --all   # 两个内核 + 前端 + 规则集
opensingbox fetch-core --mirror https://ghfast.top   # 走加速
```

## 装包

### 24.10 及更早（opkg）

```sh
# 传到路由器上，比如 /tmp/
opkg update
opkg install /tmp/opensingbox_0.1.0-1_x86_64.ipk
```

架构名要和设备对上，用 `opkg print-architecture` 看，常见 `x86_64` / `aarch64_generic` / `aarch64_cortex-a53`。
SDK 打出来的包架构名是目标级的（`x86_64`、`aarch64_generic`），一般能直接用。

### 25.12 及以后（apk）

```sh
apk add --allow-untrusted /tmp/opensingbox-0.1.0-r1-x86_64.apk
```

`--allow-untrusted` 是必须的：OpenWrt 官方包用官方私钥签名，我们这个是自建包，没有官方信任链，apk 默认会拒装。

想省掉这个参数，可以自己给包签名再把公钥导进去：

```sh
# 本机（有 apk-tools 3 的 Linux）：
openssl genpkey -algorithm ed25519 -out opensingbox.key
openssl pkey -in opensingbox.key -pubout -out opensingbox.pem
apk adbsign --sign-key opensingbox.key --output opensingbox-signed.apk opensingbox-0.1.0-r1-x86_64.apk

# 路由器上：
scp opensingbox.pem root@192.168.1.1:/etc/apk/keys/
apk add /tmp/opensingbox-signed.apk
```

### 装完

```sh
/etc/init.d/opensingbox-panel restart
/etc/init.d/opensingbox restart     # 内核没下完时它会先去下
```

浏览器打开 `http://<路由器IP>:3323`，首次进入设面板密码。

依赖（`ca-bundle kmod-tun ip-full nftables tc kmod-ifb kmod-sched-core`）由包管理器自动装；
其中 `nftables` 给 sing-box 的 `auto_route` 用，`tc` 和两个 kmod 给按 IP 段限速用。

## 离线依赖包（zip）

路由器连不上外网、或者不想让它自己出去拉包时，用离线包：一个 zip 里装着 opensingbox 本体
加它全部依赖（含 `kmod-tun` / `kmod-ifb` / `kmod-sched-core` / `tc-full` / `nftables-json`
这些内核模块和工具）。

Release 页里对应两个文件：

| 文件 | 给谁用 |
| --- | --- |
| `opensingbox-deps-ipk-<架构>.zip` | 21.02 ~ 24.10（opkg） |
| `opensingbox-deps-apk-<架构>.zip` | 25.12 及以后（apk） |

两种格式的 zip 结构一样：

```
install.sh                        ← 在路由器上直接跑
manifest.txt                      ← 清单：包名 / 版本 / 说明
opensingbox_0.1.0-1_x86_64.ipk    ← 本体
deps/*.ipk                        ← 依赖闭包（27 个，含传递依赖）
```

用法：

```sh
scp opensingbox-deps-ipk-x86_64.zip root@192.168.1.1:/tmp/
ssh root@192.168.1.1
cd /tmp && unzip opensingbox-deps-ipk-x86_64.zip -d osb && cd osb && sh install.sh
```

`install.sh` 就是先装依赖再装本体，两句等价命令：

```sh
opkg install --force-reinstall deps/*.ipk && opkg install --force-reinstall opensingbox_*.ipk
apk  add    --allow-untrusted            deps/*.apk && apk add --allow-untrusted opensingbox-*.apk
```

自己打一个：

```sh
# ipk：不需要任何 OpenWrt 工具，直接读官方 Packages 索引算闭包
python3 scripts/mkdeps.py --fmt ipk --release 24.10.5 --target x86 --subtarget 64 \
  --arch x86_64 --out out --pkg out/opensingbox_0.1.0-1_x86_64.ipk

# apk：索引是二进制 ADB，只能用 apk-tools 3 算闭包（SDK 里的 host apk 就行）
export PATH=$SDK/staging_dir/host/bin:$PATH
python3 scripts/mkdeps.py --fmt apk --release 25.12.7 --target x86 --subtarget 64 \
  --arch x86_64 --out out --pkg out/opensingbox-0.1.0-r1.apk
```

几个要点：

- **依赖包和固件版本严格绑定**。`kmod-*` 依赖 `kernel (= 6.6.119~...)` 这种精确版本，
  24.10.5 的 zip 只能装 24.10.5 的固件；连小版本升级（24.10.4 → 24.10.5）都要重新下。
- 默认不带 `kernel` / `libc` / `libgcc1`：这些是固件自带的，塞进去反而会撞版本。
- 虚拟包钉成完整版：`tc` → `tc-full`（`tc-tiny` / `tc-bpf` 没有 htb 队列，限速会失效），
  `nftables` → `nftables-json`。apk 的 solver 默认会挑 `tc-tiny`，所以必须显式点名。
- 内核模块在 `kmods/<内核版本-1-哈希>/` 子目录里，脚本自己抓目录列表找版本号，换固件不用改代码。
- 实测：24.10.5 的 27 个 ipk 在官方 rootfs 的 chroot 里一次 `opkg install` 全部装完（含 opensingbox），
  `S95opensingbox-panel` / `S96opensingbox` 自启就位；25.12.7 的 26 个 apk 同样一次装完，
  `opensingbox version` 正常输出。两种都产出了 4MB 左右的 zip。

## 卸载

```sh
# opkg
opkg remove opensingbox
# apk
apk del opensingbox

# 数据不自动删（订阅、设置、内核都在 /opt/opensingbox），要清干净：
rm -rf /opt/opensingbox
```

## 自己打包

### 1. 没有 SDK，只打 .ipk（最快）

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" \
  -o dist/opensingbox-linux-amd64 ./cmd/opensingbox
sh scripts/mkipk.sh dist/opensingbox-linux-amd64 x86_64 0.1.0
# → dist/opensingbox_0.1.0-1_x86_64.ipk
```

### 2. 用 OpenWrt SDK（.ipk 和 .apk 都能打）

```sh
# 以 25.12.7 / x86-64 为例
BASE=https://downloads.openwrt.org/releases/25.12.7/targets/x86/64/
FILE=$(curl -s $BASE | grep -o 'openwrt-sdk-[^"]*Linux-x86_64\.tar\.zst' | head -1)
curl -fsSLO "$BASE$FILE" && tar --zstd -xf "$FILE"
cd openwrt-sdk-25.12.7-*

# 容器/精简系统里缺 ncurses 时，make 会卡在 prereq 检查，跳过它
mkdir -p staging_dir/host && touch staging_dir/host/.prereq-build

cp -r /path/to/opensingbox/openwrt package/opensingbox
make defconfig
make package/opensingbox/compile V=s \
  PKG_VERSION=0.1.0 \
  OPENSINGBOX_BIN=/path/to/opensingbox-linux-amd64

# 产物
ls bin/packages/x86_64/base/opensingbox*
```

`OPENSINGBOX_BIN` 必须是 **CGO_ENABLED=0 的静态二进制**。如果是动态链接的（`libc.so.6`），
SDK 打包时会报 `Package opensingbox is missing dependencies for the following libraries: libc.so.6`。

### 3. GitHub Actions 一把出六个包

`.github/workflows/openwrt-package.yml`，手动 Run workflow 填版本号，产出：

| Artifact | 内容 |
| --- | --- |
| `pkg-ipk-x86-64` | 23.05.5 与 24.10.5 的 x86_64 ipk |
| `pkg-ipk-armsr-armv8` | 23.05.5 与 24.10.5 的 aarch64 ipk |
| `pkg-apk-x86-64` | 25.12.7 的 x86_64 apk |
| `pkg-apk-armsr-armv8` | 25.12.7 的 aarch64 apk |

每个 artifact 里除了包本体，还有一个 `opensingbox-deps-<fmt>-<架构>.zip`（本体 + 全部依赖）。
打 `v*` 标签触发时，这些包和 zip 会一起上传到这次 Release（`attach` job）。

## 已验证

拿 OpenWrt 官方 rootfs 在 chroot 里跑（真 musl + busybox + uci + procd 环境）：

**24.10.5 / x86-64（opkg）**

- `opensingbox_0.1.0-1_x86_64.ipk` 用 `opkg install` 真装成功，输出 `Installing opensingbox (0.1.0-1) to root... Configuring opensingbox.`；
- postinst 跑通，`/etc/rc.d/` 里自动生成 `S95opensingbox-panel`、`S96opensingbox`、`K10/K11`，开机自启就位；
- `/opt/opensingbox/bin/opensingbox version` 正常（静态二进制），`status` 正确识别 `服务管理: openwrt`。

**25.12.7 / x86-64（apk）**

- `opensingbox-0.1.0-r1.apk` 结构、依赖、conffiles 正确，`apk verify --allow-untrusted` OK，`apk adbdump` 能列出全部 15 条路径；
- 包内容解到真 rootfs 后二进制直接跑起来，面板监听 `0.0.0.0:3323`，`/login` 返回 200；
- `/etc/uci-defaults/90-opensingbox` 执行后 rc.d 接线正确。

**离线依赖 zip**

- 24.10.5：`opensingbox-deps-ipk-x86_64.zip`（4.5MB，27 个依赖）解到 rootfs 后一次 `opkg install *.ipk` 全装完，
  `Configuring opensingbox.` 有输出，`S95/S96` 就位，`opensingbox status` 认出 `服务管理: openwrt`；
- 25.12.7：`opensingbox-deps-apk-x86_64.zip`（4.5MB，26 个依赖）一次 `apk add --allow-untrusted *.apk` 全装完，
  `OK: 19.8 MiB in 145 packages`，`opensingbox version` 正常；
- 闭包里 `tc` 落到 `tc-full`、`nftables` 落到 `nftables-json`（apk 的 solver 默认给 `tc-tiny` / `nftables-nojson`，
  那两个缺 htb 队列和 json 支持，限速/规则会残废，所以脚本里显式点名）。

**fetch-core 全流程**（本机实跑，下到 `/tmp/fc`）

- sing-box 1.14.11 musl：`statically linked`，naive 配置 `sing-box check` 退出码 0；
- mihomo v1.19.36：`-v` 输出正常；
- zashboard 前端 index.html、`geosite-cn.srs` / `geoip-cn.srs` 都到位。

### 踩过的两个坑（已修，留个记录）

1. **`.ipk` 不是 ar 归档**。OpenWrt 的 ipk 是「外层 gzip 的 tar，内含 `debian-binary` + `data.tar.gz` + `control.tar.gz`」。
   按 Debian 习惯用 `ar rc` 打出来的包，opkg 直接报 `Malformed package file`。
2. **缺依赖时报的错会误导**。依赖解析不到时 opkg 会报 `incompatible with the architectures configured`，
   看着像架构写错了，其实是依赖源里没有对应包。清掉 Depends 单独试装一次就能区分。

未在真机路由器上跑过，`kmod-tun` 建 TUN、`tc` 限速这类需要内核模块的动作请在自己设备上确认。
