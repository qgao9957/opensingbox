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
| GET | `/api/status` | 内核是否在跑、内核版本、面板端口、节点数、订阅时间、服务管理类型；另有 `core`（当前内核）、`cores`（每个内核的 `{name,installed}`）、`nodes_mihomo`（只有 mihomo 能用的节点数） |
| GET | `/api/settings` | 当前内核 `core`、端口、订阅链接、DNS、TUN |
| PUT | `/api/settings` | 改 `core` / 端口 / DNS / TUN；改内核会重新渲染配置、校验并重启内核，响应带 `core`、`core_changed`、`warn`；目标内核二进制不存在返回 `400`；改端口会在 600ms 后重启面板服务 |

## 订阅与节点

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/sub` | `{"url":"..."}` 拉取并应用；或 `{"text":"<分享链接>"}` 直接解析；`update:true` 复用已存链接；`no_restart:true` 只落库不重启 |
| GET | `/api/nodes` | 节点列表与当前选择；每项含 `usable`（当前内核能否用）与 `requires`（例如 `"mihomo"`），响应含 `core` |
| POST | `/api/nodes/select` | `{"tag":"..."}`；先走 Clash API 热切换，失败再改配置重启。选择已落库但生效失败时返回 `200` + `warn` |

`/api/sub` 返回 `{"ok":true,"added":N,"skipped":M,"errors":[...]}`；一个节点都解析不出来时返回 `400`，
不会覆盖已有订阅。

## 内核

`core` 取值 `sing-box`（默认）或 `mihomo`。切内核的完整流程是：校验目标二进制存在 → 写设置 →
按新内核渲染配置 → 用对应内核校验（`sing-box check` / `mihomo -t`）→ 重启 `opensingbox` 服务。
服务本身跑的是 `opensingbox core run`，所以切内核不需要改 systemd / procd 单元。

naive 节点（`naive` / `naive+https` / `naive+quic`）只能跑在 mihomo 上；选 sing-box 时它们会被跳过，
`/api/nodes` 里 `usable=false`、`requires="mihomo"`。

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

## 为什么用 Cookie 而不是 Token

面板同源托管前端，Cookie 让 zashboard 的所有 `fetch` 自动带登录态，不需要把密钥写进
前端 localStorage；改密码时签名密钥随之失效，所有已登录会话自动下线。
