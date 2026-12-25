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
| GET | `/api/status` | 内核是否在跑、内核版本、面板端口、节点数、订阅时间、服务管理类型 |
| GET | `/api/settings` | 当前端口、订阅链接、DNS、TUN |
| PUT | `/api/settings` | 改端口 / DNS / TUN；改端口会在 600ms 后重启面板服务 |

## 订阅与节点

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/sub` | `{"url":"..."}` 拉取并应用；或 `{"text":"<分享链接>"}` 直接解析；`update:true` 复用已存链接；`no_restart:true` 只落库不重启 |
| GET | `/api/nodes` | 节点列表与当前选择 |
| POST | `/api/nodes/select` | `{"tag":"..."}`；先走 Clash API 热切换，失败再改配置重启 |

`/api/sub` 返回 `{"ok":true,"added":N,"skipped":M,"errors":[...]}`；一个节点都解析不出来时返回 `400`，
不会覆盖已有订阅。

## 配置与内核

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/config` | 当前 `sing-box.json` 原文 |
| PUT | `/api/config` | 覆盖配置：先 `sing-box check` 校验，通过才落盘并重启 |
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
