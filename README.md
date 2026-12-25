# opensingbox

[![release](https://github.com/qgao9957/opensingbox/actions/workflows/release.yml/badge.svg)](https://github.com/qgao9957/opensingbox/actions/workflows/release.yml)

把 **sing-box** 变成「装完就能用」的路由器 / 旁路由透明代理：一条命令装完内核、面板、网页前端和分流规则，
开箱就是 TUN 全局代理 + 国内外分流，网页上管订阅、切节点、看日志。

![opensingbox 概览](https://raw.githubusercontent.com/qgao9957/opensingbox/main/docs/pic/panel-overview.png)

> 截图取自脚本装完后的真实的默认状态。

## 为什么会有这个项目

市面上很多路由器代理面板很好用，但安装脚本跟面板是紧耦合的：想改个服务名、换个目录、拿自己的名字发布，
就得改人家一堆东西。opensingbox 把两层拆开：

- **内核层**：直接用 SagerNet 官方发行的 sing-box，不魔改、不分叉，升级就是换个二进制。
- **前端层**：直接用 zashboard 官方发行的前端，不魔改。
- **胶水层**（这个仓库）：Go 写的面板 + 安装脚本 + 服务定义，全部自写，MIT 许可，改名就能发行。

所以它天生就是可改名、可重打包的：把 `opensingbox` 换成你的名字，构建出来就是你自己的项目。

## 功能

- **一条命令安装**：`curl ... | sh`，自动识别 OpenWrt / Debian / Ubuntu，x86_64 / aarch64。
- **TUN 全局代理**：建 `opensingbox0` TUN 接口接管整机流量，不依赖客户端设置代理。
- **国内外分流**：GeoSite-CN / GeoIP-CN 直连，其余走代理；局域网与 DHCP 自动绕过。
- **自带面板**：左侧导航 + 卡片式控制台，概览 / 订阅 / 节点 / 设置 / 日志五页，默认端口 `3323`。
- **订阅管理**：粘贴机场订阅链接或分享链接就能导入，支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic。
- **节点热切换**：走 Clash API 切策略组，不重启内核、不断已建立连接。
- **zashboard 前端**：`/ui/` 直接托管官方前端，同源反代 Clash API，登录态共享。
- **可改名发行**：目录、服务名、命令、TUN 接口名全部带 `opensingbox` 前缀，改一处就能换成你的名字。

## 快速开始

> 先发一版 Release：Actions 需要先有 `v0.1.0` 标签才会构建出面板二进制，安装脚本默认从最新发行版下载。
> 还没发版就想装，可以本地 `go build -o opensingbox ./cmd/opensingbox`，然后用 `--panel-file` 指定。

Debian / Ubuntu（root 或 sudo）：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sudo sh
```

OpenWrt（root）：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh
```

装完打开 `http://<路由器IP>:3323`，设置面板密码就能用。

常用参数：

```sh
sudo sh install.sh --port 8080              # 换面板端口
sudo sh install.sh --mirror https://ghfast.top   # GitHub 下载慢时加加速前缀
sudo sh install.sh --panel-file ./opensingbox    # 离线：用本地编译的面板
sudo sh install.sh --singbox-file ./sing-box    # 离线：用本地 sing-box
```

## 面板

自带控制台是一个单页应用，左侧导航分五页：

| 页面 | 内容 |
| --- | --- |
| 概览 | 内核状态 / 版本、节点数、面板端口、启停重启、当前策略、TUN 与入口地址 |
| 订阅 | 订阅链接拉取、粘贴分享链接解析、当前订阅信息 |
| 节点 | 节点表格与当前选择，一键热切换 |
| 设置 | 面板端口、DNS 上游、TUN 网段、修改密码 |
| 日志 | 内核日志末尾若干行 |

需要看实时流量、连接、规则命中明细，就点右上角进 `/ui/`（zashboard）。

## 它到底装了什么

安装脚本会把三类东西组装到一个目录里，彼此不混改：

```
/opt/opensingbox/
├── bin/
│   ├── sing-box          # SagerNet 官方发行版二进制（GPL-3.0）
│   └── opensingbox       # 本仓库构建的面板 + CLI（MIT）
├── data/
│   ├── sing-box.json     # 自动生成的运行配置
│   ├── settings.json     # 面板设置：端口、密码散列、订阅、节点、DNS、TUN
│   └── ruleset/          # geosite-cn.srs / geoip-cn.srs（安装时下载到本地）
├── logs/
│   ├── core.log
│   └── panel.log
└── panel/
    └── web/              # zashboard 官方前端（MIT）
```

服务（OpenWrt 用 procd，Debian/Ubuntu 用 systemd，名字一样）：

| 服务 | 作用 |
| --- | --- |
| `opensingbox` | 跑 `sing-box run -c data/sing-box.json` |
| `opensingbox-panel` | 跑 `opensingbox panel`，监听面板端口 |

命令行：

```sh
opensingbox status          # 内核状态、版本、面板端口
opensingbox port            # 当前面板端口
opensingbox password        # 重设面板密码
opensingbox sub <url>       # 命令行导入订阅
opensingbox core restart    # 重启内核
opensingbox config render   # 只生成并校验配置
opensingbox logs            # 看内核日志末尾
```

## 网络模型

```
                 ┌──────────────────────────────┐
   局域网 / 本机  │  TUN opensingbox0 172.19.0.1/30 │
                 └──────────────┬───────────────┘
                                │ sing-box 路由
            ┌───────────────────┼───────────────────┐
      geosite-cn / geoip-cn   私网 / .lan 后缀      其他流量
            │                   │                   │
         直连出站             直连出站         策略组 proxy
                                                    │
                                            auto（自动优选）
                                             或手动指定节点
```

- 入口：TUN 接口接管整机流量；另开 `127.0.0.1:7890` mixed 入口，方便本机程序单独指向。
- DNS：直连 DNS（默认 `223.5.5.5`）与代理 DNS（默认 DoH `https://1.1.1.1/dns-query`）分开，
  国内域名用直连 DNS 解析，避免 CDN 被解析到海外节点。
- Clash API：只监听 `127.0.0.1:9090`，不对外；面板反代它给前端用。

## 系统与架构

| 系统 | 状态 | 说明 |
| --- | --- | --- |
| Debian / Ubuntu | ✅ | systemd，自动补 nftables、iproute2、ca-certificates |
| OpenWrt（opkg） | ✅ | procd 服务，自动补 kmod-tun、ip-full |
| OpenWrt 衍生（apk） | ✅ | 如 OpenWrt 24.10+ / ImmortalWrt，用 apk 装依赖 |
| Alpine 等其它 Linux | ⚠️ | 有 systemd 或 procd 才能装服务；否则用 `--no-service` 手动起 |
| 容器 / WSL | ⚠️ | 无 systemd 时用 `OPENSINGBOX_INIT=systemd --no-service` 调试，TUN 需要 `--privileged` |
| macOS / Windows | ❌ | 不做支持，直接跑 sing-box 官方客户端 |

| 架构 | 状态 |
| --- | --- |
| x86_64 / amd64 | ✅ |
| aarch64 / arm64 | ✅ |
| armv7 / armv6 | ❌ | sing-box 官方有，但本项目未验证，不建议 |
| mips / mipsle | ❌ | 同上 |

## 端口

| 用途 | 默认 | 说明 |
| --- | --- | --- |
| 面板 | 3323 | 面板自带的控制台，可改 |
| Clash API | 9090 | 只监听 `127.0.0.1`，不对外 |
| 本机代理 | 7890 | mixed 入口，只监听 `127.0.0.1` |

> 面板是 HTTP 且以 root 运行，不要直接把面板端口映射到公网；远程访问请走 VPN 或 SSH 隧道。

## 从源码构建

```sh
git clone https://github.com/qgao9957/opensingbox.git
cd opensingbox
go build -trimpath -ldflags "-s -w" -o opensingbox ./cmd/opensingbox
```

Go 1.21+，纯标准库，没有第三方依赖。

## 改成你自己的名字发行

这个仓库的设计目标就是可 fork 后重命名发行。步骤：

1. 全局替换 `opensingbox` → 你的名字（涉及目录名、服务名、命令名、TUN 接口名、日志前缀）。
2. 改 `go.mod` 的 module 路径和 `.github/workflows/release.yml` 里的仓库名。
3. 构建、发版，安装脚本会自动从你的仓库拉二进制。

sing-box（GPL-3.0）和 zashboard（MIT）都是原样分发的第三方发行版，不是本项目的衍生作品，
你换名字不需要动它们；只需要保留 `NOTICE.md` 里的归因。

## 常见问题

**装完面板打不开？**

`opensingbox status` 看内核状态，面板服务叫 `opensingbox-panel`；端口不对就用 `opensingbox port` 确认。

**内核起不来？**

先看 `logs/core.log`。最常见的是 TUN 建不起来：容器里缺 `--privileged`，或者 OpenWrt 没装 `kmod-tun`。

**订阅导入 0 个节点？**

面板会返回解析失败的原因。很多机场的订阅需要 `User-Agent` 伪装，脚本已经带了 clash UA，
如果仍然为 0，把订阅链接里的节点手动粘到「粘贴内容」里试一下，能定位是链接问题还是解析问题。

**规则集下不下来？**

安装时下不下来会告警并继续，内核启动时改从远程拉；也可以手动把 `geosite-cn.srs` 丢到 `data/ruleset/`。

**会不会自动更新？**

不会。跑 `scripts/update.sh` 手动升级，订阅、节点、密码都保留。

## 许可

- 本仓库代码：MIT，见 `LICENSE`。
- 第三方组件归因：见 `NOTICE.md`。
- sing-box 以 GPL-3.0 原样分发；zashboard 以 MIT 原样分发。

本项目与 SagerNet、zashboard、Open-Box 等项目无隶属关系，也不包含任何第三方项目的代码。
