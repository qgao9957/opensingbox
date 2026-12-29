# 面板内一键更新（更新通道）

v0.1.2 起，面板「设置」页多一张「版本更新」卡片，不用再进 SSH，点一下就能把面板和内核升到最新。

## 能做什么

| 按钮 | 做什么 |
| --- | --- |
| 检查更新 | 查最新 release（默认读 `data/update.json` 缓存，不浪费 GitHub 匿名配额 60 次/小时） |
| 一键更新（面板 + 内核） | 先换面板二进制，再重装内核 |
| 只更新面板 | 下载 `opensingbox-linux-<arch>`，校验 sha256 后替换 `bin/opensingbox` |
| 只更新内核 | 重装与本面板配套的 `sing-box` / `mihomo` |

卡片上会同时显示：当前面板版本、`sing-box` 已装/目标版本、`mihomo` 已装/目标版本、最新面板版本。

## 镜像与版本

- 更新通道下拉框：默认 `https://gh-proxy.com`，也可选直连或 `https://ghproxy.net`。候选顺序是「你选的镜像 → 直连 → 其它内置镜像」，一个不通自动试下一个。
- 「指定版本」留空 = 最新版；填 `v0.1.1` 这类版本号可以主动回退或跳到固定版本。

## 面板自更新是怎么做的

1. 下载到 `bin/opensingbox.new`（同目录，保证 rename 不跨文件系统）
2. 校验 ELF 头，再比对 release 里的 `.sha256`
3. 旧文件备份成 `bin/opensingbox.bak`，然后 `rename` 覆盖
4. 延迟 1.2 秒调 `svc.PanelRestart()`，让接口先返回结果再重启

重启失败（比如手动 `./opensingbox panel` 跑的、没有服务管理器）会在日志里提示，此时手动重启即可：

```sh
systemctl restart opensingbox-panel        # 飞牛 / Debian / systemd
/etc/init.d/opensingbox restart             # OpenWrt
```

## 内核更新是怎么做的

复用 `core.FetchCore`，把 `sing-box`、`mihomo` 重新装到 `bin/`，然后 `svc.CoreRestart()`。
两个内核的版本跟着面板版本走（当前面板配套 `sing-box v1.14.11` / `mihomo v1.19.36`），所以内核更新是“对齐到本面板配套版”，不是追上游最新。

## 接口（脚本也能用）

```sh
# 查版本（force=1 才真去查 GitHub）
curl -s -b cookie.txt 'http://127.0.0.1:3323/api/update?force=1'

# 只更新内核
curl -s -b cookie.txt -X POST http://127.0.0.1:3323/api/update \
  -H 'Content-Type: application/json' \
  -d '{"core":true,"panel":false,"mirror":"https://gh-proxy.com"}'
```

返回里 `log` 是逐步日志，`panel_updated` / `core_updated` 表示实际改了什么，`panel_error` / `core_error` 是失败原因。

## 常见问题

| 现象 | 原因与处理 |
| --- | --- |
| 检查更新失败，提 HTTP 403 | 直连 `api.github.com` 匿名限流，换 `gh-proxy.com` 镜像 |
| 下载到的不是可执行文件 | 镜像返回了错误页，换镜像重试 |
| 替换失败 | 多半是 overlay 空间不足或只读；先 `df -h /` 看看，或在 `--install-root` 换个目录 |
| 换了面板但界面没变 | 面板没重启成功，按上面的命令手动重启，再按 Ctrl+F5 强刷 |

## 旧版本怎么升上来

v0.1.2 之前的二进制没有这个卡片，也没法自己更新自己，先用安装脚本升一次：

```sh
curl -fsSL https://gh-proxy.com/https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh \
  | sh -s -- --mirror https://gh-proxy.com --version v0.1.2
```

之后就都在面板里点。
