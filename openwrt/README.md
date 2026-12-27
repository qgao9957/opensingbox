# OpenWrt 软件包（.ipk / .apk）

OpenWrt 从 25.12 开始把包管理器从 opkg 换成了 apk，包格式也随之变了。所以这里有两代：

| 固件版本 | 包管理器 | 包格式 | 本仓库产出 |
| --- | --- | --- | --- |
| 21.02 ~ 24.10 | opkg | `.ipk` | `opensingbox_<版本>-1_<架构>.ipk` |
| 25.12 及以后 | apk (apk-tools 3) | `.apk` | `opensingbox-<版本>-r1-<架构>.apk` |

> `.apk` 不是 tar.gz，而是 apk-tools 3 的 ADB 容器（文件头是 `ADBd`），**手工拼不出来**，必须用 OpenWrt SDK 里的 `apk mkpkg` 打。`.ipk` 就是标准的 ar 归档，可以手工打。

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
