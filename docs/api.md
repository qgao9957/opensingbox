# 面板 HTTP 接口

面板默认监听 `0.0.0.0:3323`。除了 `/login`、`/api/setup`、`/api/login`，其余接口都要求会话 Cookie
（`opensingbox_session`）。未登录返回 `401`，未初始化返回 `409`。

## 认证

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/setup` | 首次设置密码 `{"password":"..."}`，可选带 `port` |
| POST | `/api/login` | `{"password":"..."}`，成功后 Set-Cookie |
| POST | `/api/logout` | 清 Cookie |
| POST | `/api/password` | 改密码 `{"new":"..."}`（需已登录） |

## 状态与设置

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/status` | 内核是否在跑、内核版本、面板端口、节点数、订阅时间、服务管理类型；另有 `core`（当前内核）、`cores`（每个内核的 `{name,installed}`）、`nodes_mihomo`（naive 类节点数）、`naive_singbox`（当前 sing-box 能否跑 naive，即 cronet 是否可用）、`naive_mihomo`（当前 mihomo 是否 ≥1.19.36，naive 出站从该版本加入）、`mode` / `mode_label` / `modes`（代理模式）、`subs`（订阅源数量）、`sub_path` |
| GET | `/api/settings` | 当前内核 `core`、代理模式 `mode`、端口、订阅链接、DNS、TUN、黑白名单 `lists`、限速 `limits`，以及 `rate_dev`（限速实际使用的网卡，按默认路由探测） |
| PUT | `/api/settings` | 改 `core` / `mode` / 端口 / DNS / TUN / `lists` / `limits`；改 `mode` 会重新渲染、校验并重启内核，响应带 `mode`、`mode_label`、`mode_changed`；改内核会重新渲染配置、校验并重启内核，响应带 `core`、`core_changed`、`warn`；目标内核二进制不存在返回 `400`；改端口会在 600ms 后重启面板服务；改了 `limits` 会立刻下发 `tc`，响应带 `limits_applied`，失败时另带 `limits_error`（配置照常保存，不影响代理） |

`lists` 是黑白名单，六个字符串数组（传进来会统一清洗：域名去 `*.`/前导点/转小写并按后缀匹配子域，
IP 统一成 CIDR，重复项去掉，域名表里写 IP 会被忽略；进程表去空白与引号，含 `/` 的按完整路径匹配）：

```json
{
  "lists": {
    "proxy_domains": ["google.com", "openai.com"],
    "direct_domains": ["taobao.com", "company.internal"],
    "proxy_cidrs": ["8.8.8.8", "1.1.1.0/24"],
    "direct_cidrs": ["203.0.113.0/24", "192.168.31.7"],
    "proxy_procs": ["telegram", "/usr/bin/curl"],
    "direct_procs": ["steam"]
  }
}
```

规则顺序（两个内核相同）：强制直连进程 → 强制代理进程 → 强制直连域名 → 强制代理域名 → 强制直连 IP →
强制代理 IP → 私网直连 → 国内直连（规则模式）→ 模式默认落点；代理模式为 `direct` 时名单不生效。
改完 `lists` 同样会重渲染、校验、重启内核。

`limits` 是按局域网 IP 段的限速（`down` / `up` 单位 kbps，0 表示该方向不限；`device` 留空则用默认路由网卡）：

```json
{
  "limits": {
    "device": "br-lan",
    "rules": [
      { "cidr": "192.168.1.50", "down": 2000, "up": 500 },
      { "cidr": "192.168.1.0/24", "down": 20000, "up": 0 }
    ]
  }
}
```

限速走系统 `tc`（htb + `ifb` 做上行），与内核无关，需要 root 与 `NET_ADMIN`；下发失败时
`limits_applied` 为 `false`、`limits_error` 给出失败的命令与原因。

## 订阅与节点

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/sub` | `{"url":"..."}` 拉取并应用；或 `{"text":"<分享链接>"}` 直接解析；`update:true` 复用已存链接；`no_restart:true` 只落库不重启 |
| GET | `/api/nodes` | 节点列表与当前选择；每项含 `usable`（当前内核能否用）与 `requires`（例如 `"naive"`），响应含 `core` |
| POST | `/api/nodes/select` | `{"tag":"..."}`；先走 Clash API 热切换，失败再改配置重启。选择已落库但生效失败时返回 `200` + `warn` |

`/api/sub` 返回 `{"ok":true,"added":N,"skipped":M,"errors":[...]}`（`added` 是本次新增的节点数）；
一个节点都解析不出来时返回 `400`，不会覆盖已有订阅。

## 订阅源与对外订阅

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/subs` | 订阅源列表 `sources[{id,name,url,count,updated,disabled}]`、`token`、`path`（`/sub/<token>`）、`lan`（拼好的局域网基址）、`nodes`、`updated`、`rule`（当前命名规则）；首次调用会自动生成 `sub_token` 并保存 |
| POST | `/api/subs` | `{"action":"add","name":"机场A","url":"https://..."}` 加源；`{"action":"del","id":"..."}` 删源；`{"action":"toggle","id":"..."}` 启停；`{"action":"merge"}` 拉取全部启用源并合并；`{"action":"reset_token"}` 重置订阅口令 |
| POST | `/api/subs` | `{"action":"rule","rule":{"on":true,"prefix":true,"sep":"｜","renames":[{"from":"专线","to":"IPLC","on":true}],"regions":[{"kw":"香港","label":"HK","on":true}],"order":["<订阅id>"]}}` 保存命名规则并立刻重新合并（没节点时只保存）；`{"action":"reorder","ids":["<订阅id>",...]}` 只调顺序，没提到的接在后面 |
| GET | `/api/subs/regions` | 默认地区关键词表 `regions[{kw,label,on}]`，面板「填充常用地区」用它 |
| GET | `/sub/<token>` | 公开订阅入口，不需要登录。默认输出整体 base64 的链接列表；`?target=clash` 输出 Clash / mihomo 片段（`proxies` + `proxy-groups`）；`?target=links` 输出明文分享链接。口令不匹配返回 404 |

`merge` 返回 `{"ok":true,"added":N,"sources":[{id,name,count,naive,updated}],"errors":[...],"nodes":N,"updated":"...","warn":"..."}`；
合并后节点写入 `settings.json` 的 `nodes`、`selected` 回 `auto`，随后重新渲染配置、校验并重启内核
（无服务管理时 `warn` 里说明原因，节点与配置仍然落盘）。

合并规则：同协议 + 同服务器 + 同端口 + 同凭据的重复节点只留一条；重名不同节点加 `-2`、`-3`。
命名规则（`sub_rule`）`on` 关闭时只加「源名-」前缀（老行为）；开启后按 `renames` 替换 → `regions` 折地区词
（相邻重复标签折叠，「美国 洛杉矶 04」→「US 04」）→ `prefix` + `sep` 加前缀；`order` 决定各订阅节点的先后。

对外订阅响应头固定带 `Cache-Control: no-store` 与 `Profile-Update-Interval: 24`。

## 内核

`core` 取值 `sing-box`（默认）或 `mihomo`。切内核的完整流程是：校验目标二进制存在 → 写设置 →
按新内核渲染配置 → 用对应内核校验（`sing-box check` / `mihomo -t`）→ 重启 `opensingbox` 服务。
服务本身跑的是 `opensingbox core run`，所以切内核不需要改 systemd / procd 单元。

naive 节点（`naive` / `naive+https` / `naive+quic`）按内核分别判定：

- mihomo：1.19.36 起原生支持（纯 Go，不依赖 cronet）；1.19.35 及更早没有该出站，配置含 naive 会
  `fatal: unsupport proxy type: naive`。面板读 `mihomo -v` 判版本，结果放在 `/api/status` 的 `naive_mihomo`。
- sing-box：1.13.0 起有 naive 出站（`with_naive_outbound`），运行时要在二进制同目录找到 `libcronet.so`；
  缺这个库会 `cronet: library not found` 后 FATAL。安装脚本会把它和二进制一起装进 `bin/`。
  面板拿当前 `bin/sing-box` 试跑一份最小 naive 配置判定，结果放在 `naive_singbox`。

对应内核的字段为 `false` 时，该内核渲染会跳过 naive 节点，`/api/nodes` 里它们 `usable=false`、`requires="naive"`；
换用满足条件的二进制后字段变 `true`，naive 就会进策略组。注意 `mihomo -t` 对旧版也会报 `test is successful`，
不能用它判断 naive 是否可用。

## 代理模式

`mode` 取值 `rule`（默认）/ `global` / `direct`，也接受别名 `global-proxy`、`all`、`none`、`off`、`bypass`
和中文「规则 / 全局 / 直连」。

| 模式 | sing-box | mihomo |
| --- | --- | --- |
| rule | `route.final=proxy`，加载 `geosite-cn` / `geoip-cn` 规则集走直连 | `GEOSITE,cn,DIRECT` + `GEOIP,CN,DIRECT` + `MATCH,proxy` |
| global | `route.final=proxy`，不加载规则集 | 私网直连后 `MATCH,proxy` |
| direct | `route.final=direct`，DNS 全走 `dns-direct` | `MATCH,DIRECT` |

## 配置与内核

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/config` | 当前内核的配置原文：sing-box 是 `data/sing-box.json`（`application/json`），mihomo 是 `data/mihomo.yaml`（`text/yaml`） |
| PUT | `/api/config` | 覆盖配置：按当前内核做 `sing-box check` 或 `mihomo -t`，通过才落盘并重启 |
| POST | `/api/core/start` | 生成配置并启动 |
| POST | `/api/core/stop` | 停止内核 |
| POST | `/api/core/restart` | 生成 → 校验 → 重启 |
| GET | `/api/logs?lines=200` | 内核日志末尾若干行 |

## Clash API 反代

面板把下列路径反代到 `127.0.0.1:9090`，用于 zashboard：

```
/version /configs /proxies /connections /traffic /logs /memory /rules
/group /providers /cache /restart /dns /script /profile /upgrade
```

## 页面

| 路径 | 说明 |
| --- | --- |
| `/admin` | 自带控制台（左侧导航：概览 / 订阅 / 节点 / 设置 / 日志） |
| `/ui/` | zashboard 官方前端（静态文件在 `/opt/opensingbox/panel/web`） |
| `/login` | 登录 / 首次设置密码 |
| `/sub/<token>` | 对外的订阅地址（不需要登录，给其它客户端用） |

## 为什么用 Cookie 而不是 Token

面板同源托管前端，Cookie 让 zashboard 的所有 `fetch` 自动带登录态，不需要把密钥写进
前端 localStorage；改密码时签名密钥随之失效，所有已登录会话自动下线。
