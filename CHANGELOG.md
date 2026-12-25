# 变更记录

## 未发布

**双内核**

- 新增 mihomo 内核支持（MetaCubeX 官方发行版，v1.19.x）。安装脚本同时下载 `bin/sing-box` 与 `bin/mihomo`，
  `--core mihomo` 可指定默认内核，`--mihomo-file` 支持离线，`OPENSINGBOX_WITH_MIHOMO=0` 可只装 sing-box。
- 服务不再直接 exec 内核，改为 `opensingbox core run`：按 `settings.json` 的 `core` 渲染配置、选二进制、
  看护子进程（日志追加 `logs/core.log`，PID 写 `data/core.pid`，转发 SIGTERM/INT/QUIT/HUP）。切内核不用改 service 文件。
- 新增 `opensingbox core use|switch <sing-box|mihomo>`、`opensingbox core status`；`status` 会显示当前内核、
  节点总数与"只有 mihomo 能用"的节点数。
- mihomo 配置自动生成到 `data/mihomo.yaml`：TUN + fake-ip + `respect-rules`、混合端口 7890、
  外部控制器 `127.0.0.1:9090`、`proxy`（select）+ `auto`（url-test）策略组，
  局域网 / `.lan` / `.local` / `.home.arpa` 直连，`GEOSITE,cn` + `GEOIP,CN` 直连，其余走代理。
- 新增极简 YAML 输出器（纯标准库，保序），不引入第三方依赖。
- 节点转换覆盖 ss（含 obfs / v2ray-plugin）、vmess（ws/grpc/h2/httpupgrade + tls）、vless（含 REALITY / flow）、
  trojan、hysteria2（含 obfs）、tuic、socks5、http、naive。

**naive 协议**

- 订阅解析新增 `naive://` / `naive+https://` / `naive+quic://`，支持 `user:pass@host:port`、`sni`、`insecure`。
- naive 只有 mihomo 内核能跑（sing-box 官方二进制缺 libcronet，`type: naive` 出站会 FATAL）；
  sing-box 渲染时自动跳过这些节点并在导入/状态里提示，mihomo 渲染时保留并参与策略组。
- 面板 `/api/nodes` 每项新增 `usable` 与 `requires:"mihomo"`，节点表显示「需 mihomo」标记。

**面板**

- 概览「运行状态」卡片新增内核下拉 + 「切换内核」按钮；设置页新增「当前内核」；侧栏标题改为 `sing-box / mihomo 内核`。
- `/api/status` 新增 `core`、`cores[]`（实测二进制是否存在）、`nodes_mihomo`；`/api/settings` 支持读写的 `core` 字段，
  切换前校验目标二进制存在，切换后自动重新生成配置、校验并重启内核。
- `/api/config`、`/api/nodes/select`、`/api/core/*` 全部按当前内核分派（配置路径、内容类型、校验方式）。
- 选节点时如果只有保存成功、内核没重启（比如服务没装），从 500 改成 200 + 提示，不再当成失败。

**测试**

- 新增 `internal/core/mihomo_test.go`：sing-box 跳过 naive、mihomo 保留 naive 与策略组顺序、无节点兜底直连、
  内核分派渲染、YAML 编码器输出。
- `internal/sub/sub_test.go` 补 `naive+https` / `naive+quic` / 账号密码 URL 解码用例。

## v0.1.0

首个可用版本：把 sing-box 变成「装完就能用」的路由器端透明代理。

**安装**

- `scripts/install.sh`：自动识别 OpenWrt（procd）/ Debian / Ubuntu（systemd）与 x86_64 / aarch64，
  自动补系统依赖，下载 sing-box 与 zashboard 官方发行版、本仓库面板二进制，
  下载 GeoSite / GeoIP 规则集，生成配置并启动服务。
- 面板默认端口 **3323**（`install.sh --port` 可改，已装过的保留原端口）。
- 支持 `--port`、`--mirror`、`--panel-file`、`--singbox-file`、`--skip-deps`、`--skip-ruleset`、`--no-service`。
- `scripts/update.sh` 复用安装流程，升级保留订阅、节点与面板密码。
- `scripts/uninstall.sh`，`--purge` 连数据一起删。

**面板**

- 版式：左侧竖排导航（概览 / 订阅 / 节点 / 设置 / 日志）+ 顶部页签 + 卡片式内容区，
  侧栏底部常驻内核状态；窄屏自动收起侧栏。
- 首次访问设置密码，PBKDF2-HMAC-SHA256 加盐存储，会话用 HMAC 签名 Cookie，改密码即全端下线。
- 订阅导入：订阅链接或粘贴分享链接，支持 ss / vmess / vless（含 REALITY）/ trojan / hysteria2 / tuic，
  整段 base64 订阅自动解码，重名节点自动去重。
- 节点切换优先走 Clash API 热切换，不重启内核、不断已建立连接。
- 配置编辑：保存前用 `sing-box check` 校验，通过才落盘并重启。
- 内核启停 / 重启、日志查看、面板端口修改、DNS 与 TUN 参数调整。
- `/ui/` 托管 zashboard 官方前端，同源反代 Clash API（`127.0.0.1:9090`），登录态共享。

**内核配置**

- TUN（`opensingbox0`，默认 `172.19.0.1/30`，gvisor 栈）+ 本机 mixed 入口 `127.0.0.1:7890`。
- DNS：直连 DNS / 代理 DNS 分开，GeoSite-CN 与局域网后缀走直连，其余走代理。
- 分流：`geosite-cn`、`geoip-cn` 直连，私网直连，其余按策略组（自动优选 / 手动选择）出站。
- 规则集优先用安装时下载的本地 `.srs`，缺失时自动退回远程，启动更快也更稳。

**命令**

- `opensingbox status / port / password / config / sub / core / logs / update / uninstall`。
