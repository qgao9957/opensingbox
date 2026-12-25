# opensingbox

用 **sing-box** 内核加一个自带的面板，把一台路由器 / 小主机变成透明代理网关。
面板、安装脚本、目录布局、服务名全部按 `opensingbox` 这套命名从零写的。

- **内核**：[sing-box](https://github.com/SagerNet/sing-box)（GPL-3.0），直接用官方发行版，不魔改
- **前端**：[zashboard](https://github.com/Zephyruso/zashboard)（MIT），直接用官方发行版静态文件
- **面板 / CLI / 安装脚本**：本仓库自己写的（MIT）

安装路径 `/opt/opensingbox`、系统服务 `opensingbox` 与 `opensingbox-panel`、命令 `opensingbox`、默认面板端口 **2080**。

> 这个项目**不是**任何闭源项目的改名版本，也不含任何闭源二进制。
> 全部组件要么取官方开源发行版，要么是本仓库自己写的 MIT 代码，可以自由 fork、改名、二次发布。

## 它做什么

```
 局域网设备 ──► TUN(tun-in / opensingbox0) ──► sing-box 路由 ──► 节点（订阅导入）
                        │                          │
                        └── DNS(dns-direct/dns-proxy) ── 规则集分流：GeoSite-CN / GeoIP-CN 直连
                                                   │
              Clash API(127.0.0.1:9090) ◄──── 面板(2080) ────► zashboard 前端 /ui/
```

- **一条命令装完**：自动识别 OpenWrt / Debian / Ubuntu、x86_64 / aarch64，自动装依赖、拉内核、拉前端、写配置、起服务。
- **订阅导入**：面板里填订阅链接或直接粘分享链接，支持 `ss` / `vmess` / `vless`（含 REALITY）/ `trojan` / `hysteria2` / `tuic`，整段 base64 订阅也能解析。
- **分流**：内置 sing-box 官方 `rule_set`（GeoSite-CN / GeoIP-CN 直连，其余走策略组），DNS 也按同一套规则分直连 / 代理。
- **两套界面**：`/admin` 是自带的轻量控制台（状态、订阅、节点切换、端口、DNS、改密码、日志）；`/ui/` 是 zashboard，走面板反代的 Clash API。
- **命令行**：`opensingbox status / port / sub / core / config / logs / update / uninstall`。

## 支持的平台

| 系统 | 架构 | 服务管理 | 说明 |
| --- | --- | --- | --- |
| OpenWrt / iStoreOS 24+ | x86_64、aarch64 | procd | 主路由、旁路由都行；旁路由要关掉 LAN 口的 DHCP，终端网关指向本机 |
| Debian 12 / Ubuntu 22.04、24.04 | x86_64、aarch64 | systemd | 旁路由或只给本机用；没有 LuCI 页面 |

最低要求：**256 MB 内存、约 250 MB 可用存储**（内核 + 前端 + 日志）。

## 安装

> **前提：仓库里得先有一个 Release**（比如 `v0.1.0`）。安装脚本的面板二进制是从
> `releases/latest/download/opensingbox-linux-<arch>` 取的，打一次标签才有。
> 还没发布时，先 `go build` 出二进制，再用下面的 `--panel-file` 离线安装。

SSH 以 root 登录后执行：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh
```

第一次发布 Release（打 `v*` 标签即触发 Actions 自动构建并上传二进制）：

```sh
git clone https://github.com/qgao9957/opensingbox.git
cd opensingbox
git tag v0.1.0 && git push origin v0.1.0
```

指定端口（默认 2080）：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh -s -- --port 3080
```

GitHub 直连不畅时加镜像前缀：

```sh
curl -fsSL https://ghfast.top/https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh
```

或者先下载脚本再跑，参数更清楚：

```sh
curl -fsSLO https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh
sh install.sh --port 2080 --mirror https://ghfast.top
```

装完打开 `http://<路由器地址>:2080`，**第一次打开设置面板密码**（至少 6 位），然后进「订阅导入」填机场订阅链接。

### 离线 / 内网安装

```sh
# 面板二进制和 sing-box 二进制已经在本地时
sh install.sh --panel-file ./opensingbox-linux-arm64 \
              --singbox-file ./sing-box --skip-deps
```

## 使用

### 面板

| 地址 | 用途 |
| --- | --- |
| `http://<地址>:2080/admin` | 自带控制台：状态、订阅、节点、端口、DNS、密码、日志 |
| `http://<地址>:2080/ui/` | zashboard（走面板反代的 Clash API，同源、登录态共享） |
| `http://<地址>:2080/version` 等 | Clash API 反代路径，供仪表盘使用 |

面板用会话 Cookie 鉴权，密码以 PBKDF2-HMAC-SHA256 加盐存本机，不明文保存。
**面板是 HTTP 且以 root 运行，不要把端口暴露到公网**；远程访问走 VPN 或 SSH 隧道。

### 命令行

```sh
opensingbox status              # 内核在不在跑、版本、节点数、当前选择
opensingbox sub <订阅链接>       # 导入订阅并重启内核
opensingbox sub ./nodes.txt     # 从文件导入（每行一条分享链接）
opensingbox core restart        # 重启内核
opensingbox port 3080           # 改面板端口并重启面板
opensingbox password 'NewPass'  # 忘记面板密码时重置
opensingbox config show         # 看当前生成的 sing-box 配置
opensingbox logs 200            # 内核日志末尾 200 行
```

### 升级 / 卸载

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/update.sh | sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/uninstall.sh | sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/uninstall.sh | sh -s -- --purge
```

升级会保留订阅、节点、面板密码；`--purge` 才删数据。

## 目录与服务

```
/opt/opensingbox
├── bin/sing-box            内核（官方发行版）
├── bin/opensingbox         面板 + CLI（本仓库构建）
├── panel/web/              zashboard 静态文件（官方发行版）
├── data/settings.json      面板设置、订阅节点、密码散列（0600）
├── data/sing-box.json      生成的内核配置（0600）
└── logs/core.log           内核日志
```

| 项 | 名字 |
| --- | --- |
| 系统服务（内核） | `opensingbox.service` / `/etc/init.d/opensingbox` |
| 系统服务（面板） | `opensingbox-panel.service` / `/etc/init.d/opensingbox-panel` |
| 命令 | `/usr/local/bin/opensingbox` |
| 面板端口 | `2080`（可改） |
| Clash API | `127.0.0.1:9090`（只监听回环） |
| TUN 接口 | `opensingbox0`，默认 `172.19.0.1/30` |
| 本地代理入口 | `127.0.0.1:7890`（mixed，给本机用） |

## 开发

```sh
git clone https://github.com/qgao9957/opensingbox.git
cd opensingbox
go build ./...                       # 需要 Go 1.21+
go vet ./...
go build -o /tmp/opensingbox ./cmd/opensingbox

# 用临时目录跑一份，不动系统
export OPENSINGBOX_ROOT=/tmp/osb
mkdir -p $OPENSINGBOX_ROOT/{bin,data,logs,panel/web}
/tmp/opensingbox config render
/tmp/opensingbox panel --listen 127.0.0.1:2081
```

发布：打 `v*` 标签，GitHub Actions 会构建 `opensingbox-linux-amd64` / `opensingbox-linux-arm64` 并建 Release。安装脚本从 `releases/latest` 取这两个二进制。

```
cmd/opensingbox         CLI 入口与子命令
internal/store          目录布局、设置持久化、密码散列、会话令牌
internal/sub            分享链接 / base64 订阅 → sing-box 出站
internal/core           设置 → sing-box 配置、配置校验、内核进程
internal/panel          面板 HTTP 服务、鉴权、Clash API 反代、自带控制台页面
internal/svc            OpenWrt procd / systemd 服务控制与内核探活
scripts/                install.sh / update.sh / uninstall.sh
```

## 许可

- 本仓库自有代码（面板、CLI、脚本、文档）：**MIT**，见 [LICENSE](LICENSE)。
- `sing-box`：GPL-3.0，从官方 Releases 下载使用，本仓库不分发其二进制，也不修改其源码。
- `zashboard`：MIT，从官方 Releases 下载 `dist.zip` 静态文件；前端里保留其原始版权与许可声明。
- 其他依赖（Go 标准库、GeoSite / GeoIP 规则集等）按各自许可。

第三方组件的许可与来源汇总见 [NOTICE.md](NOTICE.md)。
