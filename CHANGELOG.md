# 变更记录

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
