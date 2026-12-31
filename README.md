# opensingbox

[![release](https://github.com/qgao9957/opensingbox/actions/workflows/release.yml/badge.svg)](https://github.com/qgao9957/opensingbox/actions/workflows/release.yml)

把 **sing-box / mihomo** 变成「装完就能用」的路由器 / 旁路由透明代理：一条命令装完内核、面板、网页前端和分流规则，
开箱就是 TUN 全局代理 + 国内外分流，网页上管订阅、切节点、切内核、看日志。

两个内核都装进 `bin/`，用哪个由设置决定，面板里点一下就能换，不用改 service 文件、不用重装。

> 界面长什么样：左侧是导航（概览 / 订阅 / 节点 / 设置 / 日志）和常驻的内核信息，右边顶部是页签，
> 内容都是浅色圆角卡片。装完打开默认端口就能看到。

## 为什么会有这个项目

市面上很多路由器代理面板很好用，但安装脚本跟面板是紧耦合的：想改个服务名、换个目录、拿自己的名字发布，
就得改人家一堆东西。opensingbox 把两层拆开：

- **内核层**：直接用 SagerNet 官方发行的 sing-box 和 MetaCubeX 官方发行的 mihomo，不魔改、不分叉，升级就是换个二进制。
- **前端层**：直接用 zashboard 官方发行的前端，不魔改。
- **胶水层**（这个仓库）：Go 写的面板 + 安装脚本 + 服务定义，全部自写，MIT 许可，改名就能发行。

所以它天生就是可改名、可重打包的：把 `opensingbox` 换成你的名字，构建出来就是你自己的项目。

## 功能

- **一条命令安装**：`curl ... | sh`，自动识别 OpenWrt / Debian / Ubuntu，x86_64 / aarch64。
- **双内核可选**：sing-box 与 mihomo 同时装，面板或命令行一键切换；`opensingbox core run` 按当前设置拉起对应内核。
- **支持 naive 协议**：订阅里的 `naive+https://` / `naive+quic://` / `naive://` 节点会被识别，`http2://` 作为 naive 的别名同样认（Clash 的 `type: http2`、sing-box 出站的 `"type": "http2"` 也会归一成 `naive`）。mihomo 侧是纯 Go 原生实现（`naiveproxy-go` + utls，不依赖 cronet），但要 **1.19.36 及以上**——1.19.35 及更早没有这个出站，配置里出现 `type: naive` 会让整个内核 fatal 起不来；sing-box 从 1.13.0 起也有 naive 出站（`with_naive_outbound`），但它要加载 Chromium 的 `libcronet.so`——官方 Linux 包里带了这个 so，但只有和 sing-box 二进制放在同一目录才会被加载，只拷二进制就会 `cronet: library not found` 后 FATAL（本项目安装脚本会把两者一起装到 `bin/`）。OpenWrt（musl）上安装脚本会改用官方 `-musl` 静态包，cronet 被静态编进二进制，不需要 `libcronet.so`（实测 `naive` 配置 `check` 通过）。所以面板按内核分别探测（mihomo 读版本号，sing-box 试跑一份最小 naive 配置），探到能用才把节点写进配置，否则跳过并提示。
- **TUN 全局代理**：建 `opensingbox0` TUN 接口接管整机流量，不依赖客户端设置代理。
- **三种代理模式**：规则代理 / 全局代理 / 直连，面板点一下就切，也可以 `opensingbox mode global`。
- **多订阅合并 + 对外订阅**：把几条机场订阅合成一份，再发布一个订阅地址，手机 / 电脑 / 电视盒子都能订，不用登录面板。
- **国内外分流**：GeoSite-CN / GeoIP-CN 直连，其余走代理；局域网与 DHCP 自动绕过。
- **自带面板**：左侧导航 + 卡片式控制台，概览 / 订阅 / 节点 / 设置 / 日志五页，默认端口 `3323`。
- **黑白名单**：按域名、IP 或进程强制走代理、强制直连（含子域名），优先级高于代理模式；面板「设置 → 黑白名单」或 `opensingbox lists` 管理，局域网段已内置直连。
- **IP 段限速**：按局域网设备的 IP 单独限速（上下行可分别设），走系统 `tc`，与用哪个内核无关；面板「设置 → IP 段限速」或 `opensingbox limit` 管理。
- **订阅管理**：粘贴机场订阅链接或分享链接就能导入，支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic / naive（含 `http2://` 别名）/ socks / http。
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

### 国内网络装不上（GitHub 打不开 / 很慢）

脚本在 `raw.githubusercontent.com`、二进制在 `github.com/.../releases`，这两处国内经常直连不通。
一条命令走「脚本 jsDelivr + 二进制镜像前缀」：

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/install.sh \
  | sudo sh -s -- --mirror https://gh-proxy.com --version v0.1.0
```

- 必须写 `sh -s --`，管道后面的命令才能拿到参数；直接写 `| sudo sh --mirror ...` 会把参数当成 sh 自己的选项。
- 建议带 `--version`：不带时脚本要先访问 `github.com/.../releases/latest` 探测最新版本，国内常常探不到。
- `--mirror` 是前缀式镜像（拼成 `https://gh-proxy.com/https://github.com/...`），可换 `https://ghproxy.net`、
  `https://mirror.ghproxy.com`，`https://ghfast.top` 部分网络已失效、作备选；jsDelivr 也可换 `https://fastly.jsdelivr.net/gh/...`。

卸载（默认只删程序、保留订阅与设置；换成 `--purge` 连数据一起删）：

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/uninstall.sh | sudo sh
```

完整的安装 / 国内加速 / 升级 / 卸载 / 离线安装 / 常见问题：[`docs/install.md`](docs/install.md)

常用参数：

```sh
sudo sh install.sh --port 8080              # 换面板端口
sudo sh install.sh --mirror https://gh-proxy.com   # GitHub 下载慢时加加速前缀
sudo sh install.sh --panel-file ./opensingbox    # 离线：用本地编译的面板
sudo sh install.sh --singbox-file ./sing-box    # 离线：用本地 sing-box
sudo sh install.sh --mihomo-file ./mihomo       # 离线：用本地 mihomo
sudo sh install.sh --core mihomo                # 装完默认用 mihomo 内核（默认是 sing-box）
```

安装时会把 sing-box 和 mihomo 两个内核都下下来；只想装 sing-box 可以加环境变量 `OPENSINGBOX_WITH_MIHOMO=0`。

### 用 OpenWrt 软件包装（.ipk / .apk）

不想跑脚本，可以直接装包。包名带固件版本，按自己的 OpenWrt 版本和架构选文件：

```sh
# 24.10 及更早（opkg）
opkg install opensingbox_0.1.0-1_x86_64_openwrt-24.10.5.ipk

# 25.12 及以后（apk）
apk add --allow-untrusted opensingbox-0.1.0-r1-x86_64_openwrt-25.12.7.apk
```

包里只有面板+服务脚本（约 3MB），内核装完自动下载；也可以手动 `opensingbox fetch-core --core both --all`。
每个包还配了一个「本体 + 全部依赖」的离线 zip（`opensingbox-deps-openwrt-*.zip`），路由器断网也能装。
包的产出方式、架构对照、签名与自打包见 [`openwrt/README.md`](openwrt/README.md)。

## 面板

自带控制台是一个单页应用，左侧导航分五页：

| 页面 | 内容 |
| --- | --- |
| 概览 | 当前内核与版本、节点数、面板端口、启停重启、**内核切换**、**代理模式**、当前策略、TUN 与入口地址 |
| 订阅 | 订阅链接拉取、粘贴分享链接解析、**订阅源合并**、**对外订阅地址** |
| 节点 | 节点表格与当前选择，一键热切换；当前内核跑不了的节点会标「需 mihomo」 |
| 设置 | 内核选择、**代理模式**、面板端口、DNS 上游、TUN 网段、修改密码 |
| 日志 | 内核日志末尾若干行 |

需要看实时流量、连接、规则命中明细，就点右上角进 `/ui/`（zashboard）。

## 它到底装了什么

安装脚本会把三类东西组装到一个目录里，彼此不混改：

```
/opt/opensingbox/
├── bin/
│   ├── sing-box          # SagerNet 官方发行版二进制（GPL-3.0）
│   ├── libcronet.so      # glibc 包才需要：sing-box 的 naive 出站加载的同目录动态库（OpenWrt 用 musl 静态包，没有这个文件）
│   ├── mihomo            # MetaCubeX 官方发行版二进制（GPL-3.0）
│   └── opensingbox       # 本仓库构建的面板 + CLI（MIT）
├── data/
│   ├── sing-box.json     # sing-box 内核的自动生成配置（JSON）
│   ├── mihomo.yaml       # mihomo 内核的自动生成配置（YAML）
│   ├── mihomo/           # mihomo 的工作目录（GeoSite / MMDB 缓存）
│   ├── settings.json     # 面板设置：内核、模式、端口、密码散列、订阅源、节点、DNS、TUN、黑白名单、限速
│   └── ruleset/          # geosite-cn.srs / geoip-cn.srs（sing-box 用，安装时下载到本地）
├── logs/
│   ├── core.log
│   └── panel.log
└── panel/
    └── web/              # zashboard 官方前端（MIT）
```

服务（OpenWrt 用 procd，Debian/Ubuntu 用 systemd，名字一样）：

| 服务 | 作用 |
| --- | --- |
| `opensingbox` | 跑 `opensingbox core run`：按设置渲染配置并拉起 sing-box 或 mihomo，切内核不用改这个单元 |
| `opensingbox-panel` | 跑 `opensingbox panel`，监听面板端口 |

命令行：

```sh
opensingbox status          # 内核状态、模式、版本、面板端口
opensingbox port            # 当前面板端口
opensingbox password        # 重设面板密码
opensingbox sub <url>       # 命令行导入订阅
opensingbox sub add <名称> <链接>   # 添加订阅源
opensingbox sub list        # 列出订阅源
opensingbox sub merge       # 多源拉取合并
opensingbox sub url         # 打印对外订阅地址
opensingbox mode global     # 切代理模式（rule / global / direct）
opensingbox core status     # 当前内核、节点数、其中 naive 类节点的数量
opensingbox core use mihomo # 切到 mihomo（配置自动重生成并重启内核）
opensingbox core restart    # 重启内核
opensingbox config render   # 只生成并校验配置
opensingbox fetch-core      # 下载内核/前端/规则集（软件包装完第一次要跑）
opensingbox logs            # 看内核日志末尾
```

## 网络模型

```
                 ┌──────────────────────────────┐
   局域网 / 本机  │  TUN opensingbox0 172.19.0.1/30 │
                 └──────────────┬───────────────┘
                                │ 内核路由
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
- Clash API：只监听 `127.0.0.1:9090`，不对外；面板反代它给前端用。两个内核都提供这套接口，所以节点热切换、zashboard 在切换内核后照旧能用。
- 换内核时生成的配置内容是对齐的：同样的节点、同样的分流，只是写法一个 JSON 一个 YAML。
- 代理模式也是写进配置里的，不依赖内核自己的 global 开关，所以两个内核行为一致。

## 双内核：sing-box 与 mihomo

| | sing-box | mihomo |
| --- | --- | --- |
| 默认 | ✅ 装完即用 | 需切换 |
| 配置 | `data/sing-box.json` | `data/mihomo.yaml` |
| 分流规则 | GeoSite-CN / GeoIP-CN 规则集 | `GEOSITE,cn` / `GEOIP,CN` |
| ss / vmess / vless / trojan / hysteria2 / tuic | ✅ | ✅ |
| naive（`naive+https` / `naive+quic` / `http2` 别名） | ⚠️ 有 naive 出站（1.13.0+）；glibc 包需要 `libcronet.so` 与二进制同目录，OpenWrt 的 musl 静态包已把 cronet 静态编入；探测不通过时这些节点会被跳过 | ✅ 1.19.36+ 原生实现，不依赖 cronet（更低版本会跳过这些节点） |

切换方式两种，效果一样：

```sh
opensingbox core use mihomo     # 命令行
```

面板「概览 → 内核」下拉选 mihomo 再点「切换内核」，或者「设置 → 当前内核」里改，保存后自动重启内核。

切换前会先校验目标二进制在不在、新配置能不能过 `-t` 校验，校验不过就不切，避免把好好的网络弄断。
导入订阅时如果发现 naive 节点、而当前内核跑不了它们（sing-box 缺 cronet，或 mihomo 低于 1.19.36），命令行和面板都会提示有几个节点被跳过。

## 代理模式：规则 / 全局 / 直连

面板「概览 → 代理模式」三个按钮，或命令行：

```sh
opensingbox mode rule      # 规则代理：国内直连，其余走代理（默认）
opensingbox mode global    # 全局代理：除局域网、本机私网外全部走代理
opensingbox mode direct    # 直连：不代理，只保留 TUN 接管与 DNS
opensingbox mode           # 查看当前模式
```

三种模式都由配置文件表达，不依赖内核自带的 global 开关，所以 sing-box 和 mihomo 行为一致：

| 模式 | sing-box | mihomo |
| --- | --- | --- |
| rule | `route.final=proxy` + `rule_set: geosite-cn / geoip-cn` 直连规则 | `GEOSITE,cn,DIRECT` + `GEOIP,CN,DIRECT` + `MATCH,proxy` |
| global | `route.final=proxy`，不加载国内规则集 | 私网直连后 `MATCH,proxy` |
| direct | `route.final=direct`，DNS 也全走直连 | `MATCH,DIRECT` |

切模式会重新渲染配置、跑一次内核自带的校验（`sing-box check` / `mihomo -t`），通过才重启内核；
校验不过只报错不重启，避免把网络弄断。想只改配置不重启，加 `--no-restart`。

## 黑白名单：强制代理 / 强制直连

除了「国内直连、其余走代理」，有些地址需要单独开口子：公司内网要直连，某个被墙的域名即使在国内也要走代理。
面板「设置 → 黑白名单」六张表，每行一条，保存即重渲染配置并重启内核：

| 表 | 作用 | 写法 |
| --- | --- | --- |
| 强制走代理的域名 | 命中就走代理，不管是不是国内域名 | `google.com`（等于 `*.google.com`）、`*.openai.com` |
| 强制直连的域名 | 命中就直连，不走代理 | `taobao.com`、`company.internal` |
| 强制走代理的 IP / 网段 | 命中目标 IP 就走代理 | `8.8.8.8`、`1.1.1.0/24` |
| 强制直连的 IP / 网段 | 命中目标 IP 就直连 | `203.0.113.9`、`192.168.31.0/24` |
| 强制走代理的进程 | 这个程序发起的连接走代理 | `telegram`、`/usr/bin/curl` |
| 强制直连的进程 | 这个程序发起的连接直连 | `qbit-torrent`、`steam` |

命令行同样的六张表：

```sh
opensingbox lists                                      # 查看（不传参数）
opensingbox lists set proxy-dom google.com,openai.com   # 强制代理域名（逗号或空格分隔，重复调用=覆盖）
opensingbox lists set direct-dom taobao.com             # 强制直连域名
opensingbox lists set proxy-cidr 8.8.8.8,1.1.1.0/24     # 强制代理 IP
opensingbox lists set direct-cidr 203.0.113.9           # 强制直连 IP
opensingbox lists set proxy-proc telegram,/usr/bin/curl # 强制代理进程
opensingbox lists set direct-proc steam                 # 强制直连进程
opensingbox lists set direct-dom                         # 不给值 = 清空这张表
```

规则顺序（两个内核一致，靠顺序表达优先级）：

1. 强制直连进程 → 2. 强制走代理进程 → 3. 强制直连域名 → 4. 强制走代理域名 → 5. 强制直连 IP → 6. 强制走代理 IP → 7. 局域网/私网直连 → 8. 国内直连（规则模式）→ 9. 剩下的按模式走

几个细节：

- 域名会连子域名一起匹配，写 `example.com` 就等于 `*.example.com`；大小写、前导点、`*.` 都会被规整掉。
- 域名条目里写成 IP 会被忽略（IP 请写到 IP 那两张表），IP 既可以写单个地址（按 /32、/128 处理）也可以写 CIDR。
- 名单里的域名同时改了 DNS 策略：强制直连域名用直连 DNS 解析，强制代理域名用代理 DNS 解析，避免拿 fake-ip 去判断。
- 代理模式是 `direct` 时名单不生效（整体不代理，名单没有意义）；`rule` 和 `global` 下都生效。
- 局域网段（127/8、10/8、172.16/12、192.168/16、100.64/10、fe80::/10 和 `.lan/.local/.arpa` 等后缀）是内置直连，不用另写。

### 按进程分流

进程写名字（`telegram`）或完整路径（`/usr/bin/curl`），含 `/` 的按路径精确匹配：

- sing-box：翻译成 route rule 的 `process_name` / `process_path`（本项目使用的 1.14 实测可用）。
- mihomo：翻译成 `PROCESS-NAME` / `PROCESS-PATH` 规则，并自动把 `find-process-mode` 从 `off` 切成 `strict`
  （没有进程规则时保持 `off`，省掉每次连接的 `/proc` 查询）。

两个限制要知道：只有经过 TUN 的连接才认得出进程（其它机器连面板的 mixed 端口也能识别本机进程，但跨机器不行），
UDP 在部分平台上可能取不到进程；识别进程需要 root 读 `/proc`，本项目的服务本来就以 root 运行。

## IP 段限速

按局域网里设备的 IP 限速，走系统 `tc`（htb），**和用哪个内核无关**：换内核、重启内核都不会丢，改完立刻下发。

面板「设置 → IP 段限速」一张表，每行 `IP或网段 下行kbps 上行kbps`（0 表示该方向不限）：

```
192.168.1.50 2000 500        # 这台设备：下行 2Mbps、上行 500kbps
192.168.1.0/24 20000 0       # 整段限下行 20Mbps，上行不限
```

```sh
opensingbox limit                             # 看当前条目与限速网卡
opensingbox limit set 192.168.1.50 2000 500   # 加/改一台设备（0 = 该方向不限）
opensingbox limit rm 192.168.1.50             # 删一条
opensingbox limit dev br-lan                  # 指定网卡（不写就用默认路由网卡）
opensingbox limit dry-run                     # 只打印将要执行的 tc 命令
opensingbox limit apply                       # 重新下发
opensingbox limit clear                        # 撤掉全部限速
```

实现方式：

- 下行（路由器 → 设备）：局域网网卡 egress 上建 `htb`，按目的地址分类；没列入的设备走兜底类，不限速。
- 上行（设备 → 路由器）：网卡 ingress 不能直接整形，先把该网段 `mirred` 重定向进 `ifb0`，再在 `ifb0` 的 egress 上按源地址分类。
- 只影响经 LAN 网卡的流量，TUN 内部流量不参与整形。
- 开机时随内核一起下发（`opensingbox core run` 启动阶段执行），失败只记日志、不影响代理启动。

三点注意：

- 需要 root 和 `NET_ADMIN`；容器里通常拿不到，会如实报 `Operation not permitted`。
- OpenWrt 上要装完整版 `tc`（`opkg install tc`）和内核模块 `kmod-sched-core`（htb 队列）、
  `kmod-ifb`（上行重定向）；缺了会在 `limit apply` 时直接报出来。
- `tc qdisc ... root` 是替换该网卡的根队列，所以**如果这台机器上已经跑着 SQM / cake 之类的整形，会被这套限速覆盖**，两者选一个用。

## 订阅合并与对外订阅

一个面板管多条订阅，合并成一份，再作为一个订阅地址发出去，其它设备（手机、平板、电视盒子、另一台路由）
直接订阅这个地址即可，不需要登录面板。

面板「订阅 → 订阅源合并」里加源、停用、删除、点「全部拉取并合并」；命令行等价：

```sh
opensingbox sub add 机场A https://example.com/api/v1/client/subscribe?token=xxx
opensingbox sub add 机场B https://another.example.com/sub/yyy
opensingbox sub list          # 看每条源的节点数、更新时间、启用状态
opensingbox sub merge         # 全部拉取、合并、去重、重新渲染并重启内核
opensingbox sub url           # 打印对外订阅地址
```

合并规则：

- 同协议、同服务器、同端口、同凭据的节点只留一条（重复的机场、同一条订阅加两遍都不会翻倍）；
- 重名但不同节点自动加 `-2`、`-3`；
- 合并后策略回 `auto`（url-test 自动选最快），想固定节点在「节点」页选。

节点名可以在「设置 → 订阅管理 → 节点命名规则」里统一改（存 `settings.json` 的 `sub_rule`）：

- **加订阅名前缀**：默认开着，`机场A-HK 01`，多机场混在一起时一眼看出节点来自哪家；分隔符可换。
- **批量替换**：按顺序做字符串替换，例如把「专线」换成「IPLC」、把机场代号去掉。
- **地区关键词**：`香港 / Hong Kong / 深港` → `HK`，`日本 / 东京` → `JP`，共 60 条常用词，也能自己加；
  相邻重复标签自动折叠，所以「美国 洛杉矶 04」会变成 `US 04`。
- **订阅顺序**：决定节点进池子的先后（测速列表、失败重试的默认次序都跟着它），桌面可直接拖动，手机点 ▲▼。
- 规则关掉时回到老口径（只加「源名-」前缀）。注意改名会换掉节点标签，链式代理、出口组里写死的旧名要重新选。

对外订阅地址形如 `http://<面板IP>:3323/sub/<口令>`，三种格式：

| 地址 | 内容 | 给谁用 |
| --- | --- | --- |
| `/sub/<口令>` | 链接列表整体 base64 | v2rayN、Shadowrocket、NekoBox 等通用客户端 |
| `/sub/<口令>?target=clash` | Clash / mihomo 配置片段（`proxies` + `proxy-groups`） | Clash Verge、mihomo party、OpenClash、ShellCrash |
| `/sub/<口令>?target=links` | 明文分享链接，一行一条 | 手工导入、检查合并结果 |

- 口令是 16 字节随机串，面板「重置订阅口令」可让旧地址立即失效；口令不对一律 404。
- 响应带 `Profile-Update-Interval: 24`、`Cache-Control: no-store`，客户端按 24 小时刷新。
- 地址里的 IP 取自本机网卡；如果显示成 `169.254.*` 之类，换成本机实际局域网 IP 即可。
- 订阅地址只暴露节点，不含面板密码，但仍然建议只在内网 / VPN 里用，别映射到公网。

## 系统与架构

| 系统 | 状态 | 说明 |
| --- | --- | --- |
| Debian / Ubuntu | ✅ | systemd，自动补 nftables、iproute2、ca-certificates |
| OpenWrt 21.02 ~ 24.10（opkg） | ✅ | procd 服务，自动补 kmod-tun、ip-full；内核自动换成官方 **musl 静态包**（glibc 包在 musl 上起不来） |
| OpenWrt 25.12 及以后（apk） | ✅ | 包管理器换成 apk-tools 3，脚本兼容；也可以直接装 `.apk` 软件包 |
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
| 面板 | 3323 | 面板自带的控制台，可改；对外订阅地址也用这个端口 |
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

出 OpenWrt 软件包（.ipk / .apk）见 [`openwrt/README.md`](openwrt/README.md)：`scripts/mkipk.sh` 不打 SDK 就能出 ipk，
`.github/workflows/openwrt-package.yml` 用官方 SDK 一次出 23.05 / 24.10 的 ipk 与 25.12 的 apk（x86_64 + aarch64）。

## 改成你自己的名字发行

这个仓库的设计目标就是可 fork 后重命名发行。步骤：

1. 全局替换 `opensingbox` → 你的名字（涉及目录名、服务名、命令名、TUN 接口名、日志前缀）。
2. 改 `go.mod` 的 module 路径和 `.github/workflows/release.yml` 里的仓库名。
3. 构建、发版，安装脚本会自动从你的仓库拉二进制。

sing-box、mihomo（GPL-3.0）和 zashboard（MIT）都是原样分发的第三方发行版，不是本项目的衍生作品，
你换名字不需要动它们；只需要保留 `NOTICE.md` 里的归因。

## 常见问题

**装完面板打不开？**

`opensingbox status` 看内核状态，面板服务叫 `opensingbox-panel`；端口不对就用 `opensingbox port` 确认。

**内核起不来？**

先看 `logs/core.log`。最常见的是 TUN 建不起来：容器里缺 `--privileged`，或者 OpenWrt 没装 `kmod-tun`。

**订阅里有 naive 节点，导入后连不上？**

先确认节点到底有没有被认出来：`http2://` 是 naive 的别名，本项目三种订阅格式（分享链接、Clash YAML、sing-box JSON）都按 naive 处理，`opensingbox sub list` / 面板节点页能看到就是认出来了。
认出来但连不上，是内核能力问题——两个内核的情况不一样，面板对每个内核分别探测：

- **mihomo（推荐）**：1.19.36 起原生支持基于 naive 的出站，纯 Go 实现，不用 cronet。
  1.19.35 及更早没有这个出站，配置里出现 `type: naive` 会让内核直接
  `fatal Parse config error: unsupport proxy type: naive`——整个内核起不来，不是跳过该节点。
  所以面板会先读 `mihomo -v` 判版本，低于 1.19.36 就跳过这些节点并提示。
  注意 `mihomo -t` 对旧版也会报 `test is successful`，不能拿它当判据。
- **sing-box**：1.13.0 起编进了 `with_naive_outbound`，运行时按 `$ORIGIN` 找 `libcronet.so`——
  官方 Linux 包把这个 so 一起发了，但只拷二进制就找不到，配置一加载就 `cronet: library not found` 然后 FATAL。
  本项目安装脚本会把 `libcronet.so` 和二进制一起装进 `bin/`；手工替换内核时记得把 so 也放到同一目录。
  OpenWrt 是 musl，安装脚本自动下载官方 `-musl` 静态包（cronet 已静态编入、没有 so 文件），
  glibc 包在 OpenWrt 上会因为缺 `libc.so.6` / `ld-linux` 直接起不来。
  面板会拿当前 `bin/sing-box` 试跑一份最小 naive 配置来判定，探不过就在 sing-box 下跳过这些节点。

把 `bin/mihomo` 换成 1.19.36+，或把 `bin/sing-box` 连同官方包里的 `libcronet.so` 一起放进 `bin/`，
探测会自动通过，naive 节点就会进对应内核的策略组，不用改配置。

**切到 mihomo 报「mihomo 内核没有安装」？**

说明当时下载 mihomo 失败了（常见于网络抖动），重跑一次安装脚本就会补上；也可以 `--mihomo-file` 指定本地二进制。

**订阅导入 0 个节点？**

面板会返回解析失败的原因。很多机场的订阅需要 `User-Agent` 伪装，脚本已经带了 clash UA，
如果仍然为 0，把订阅链接里的节点手动粘到「粘贴内容」里试一下，能定位是链接问题还是解析问题。

**规则集下不下来？**

安装时下不下来会告警并继续，内核启动时改从远程拉；也可以手动把 `geosite-cn.srs` 丢到 `data/ruleset/`。

**会不会自动更新？**

不会。跑 `scripts/update.sh` 手动升级，订阅、节点、密码都保留。

**怎么卸载？**

```sh
# 国内（默认保留订阅与设置）
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/uninstall.sh | sudo sh
# 连数据一起删
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/uninstall.sh | sudo sh -s -- --purge
```

细节（含手动兜底）见 [`docs/install.md`](docs/install.md)。

## 许可

- 本仓库代码：MIT，见 `LICENSE`。
- 第三方组件归因：见 `NOTICE.md`。
- sing-box、mihomo 均以 GPL-3.0 原样分发；zashboard 以 MIT 原样分发。

本项目与 SagerNet、MetaCubeX、zashboard、Open-Box 等项目无隶属关系，也不包含任何第三方项目的代码。
