# 安装、升级与卸载

适用于 Debian / Ubuntu（systemd）与 OpenWrt 22.03 及以上（procd），架构 `x86_64` / `aarch64`。
全程需要 root（Debian 系用 `sudo`，OpenWrt 直接用 root）。

安装会把三类东西放进 `/opt/opensingbox`（可用环境变量 `OPENSINGBOX_ROOT` 改）：

```
/opt/opensingbox
├── bin/       opensingbox 面板、sing-box（含 libcronet.so）、mihomo
├── panel/     zashboard 前端
└── data/      订阅、设置、面板密码、分流规则集
```

面板默认端口 **3323**。

---

## 1. 一键安装（能直连 GitHub）

Debian / Ubuntu：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sudo sh
```

OpenWrt（root，去掉 sudo）：

```sh
curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh
```

装完打开 `http://<设备IP>:3323`，设置面板密码即可用。

---

## 2. 国内一键安装（GitHub 打不开或很慢）

安装脚本本身在 `raw.githubusercontent.com`、二进制在 `github.com/.../releases`，这两处国内经常直连不通。
用「脚本走 jsDelivr + 二进制走镜像前缀」的组合最省事。

### 2.1 推荐：一条命令（脚本 jsDelivr，二进制镜像）

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/install.sh \
  | sudo sh -s -- --mirror https://gh-proxy.com --version v0.1.0
```

OpenWrt 去掉 `sudo`：

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/install.sh \
  | sh -s -- --mirror https://gh-proxy.com --version v0.1.0
```

三个要点：

- **必须写 `sh -s --`**。管道后面的命令要拿到参数，只能这样传；直接写 `| sudo sh --mirror ...`
  会把参数当成 sh 自己的选项。
- **建议带上 `--version v0.1.0`**。不带时脚本要先访问 `github.com/.../releases/latest` 探测最新版本，
  国内常常探不到（探不到会退回 `v0.1.0`）。指定后直接按这个版本下载，少一次跨境请求。
- `--mirror` 是**前缀式**镜像：脚本会把地址拼成 `https://gh-proxy.com/https://github.com/...`。
  可换的常用前缀：`https://gh-proxy.com`、`https://ghproxy.net`、`https://mirror.ghproxy.com`，
  以及 `https://ghfast.top`（部分网络已失效，作备选）。某个不通就换一个。
- jsDelivr 也可换域名：`https://fastly.jsdelivr.net/gh/...`、`https://gcore.jsdelivr.net/gh/...`。

### 2.2 更稳：先把脚本存下来再跑

网络抖动时管道安装容易半个脚本就跑起来，先存再跑更安全：

```sh
curl -fsSL -o install.sh https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/install.sh
sudo sh install.sh --mirror https://gh-proxy.com --version v0.1.0
```

想先看看脚本做了什么，就 `cat install.sh`，只有 460 行。

### 2.3 全离线（设备完全上不了外网）

在能上网的电脑上下载，用 U 盘/`scp` 拷到设备：

- 面板：Release 里的 `opensingbox-linux-amd64`（x86_64）或 `opensingbox-linux-arm64`
- sing-box：`sing-box-<版本>-linux-<amd64|arm64>[-musl].tar.gz`
- mihomo：`mihomo-linux-<amd64|arm64>-<版本>.gz`
- 安装脚本：`install.sh`

```sh
sudo sh install.sh \
  --panel-file ./opensingbox-linux-amd64 \
  --singbox-file ./sing-box \
  --mihomo-file ./mihomo \
  --skip-ruleset
```

OpenWrt 更推荐直接用离线 zip（本体 + 全部依赖打在一起），见第 4 节。

---

## 3. 常用参数

| 参数 | 作用 |
|---|---|
| `--port N` | 面板端口，默认 3323；已装过则沿用原端口 |
| `--version vX.Y.Z` | 指定面板版本，默认取最新发行版 |
| `--mirror URL` | GitHub 加速前缀，如 `https://gh-proxy.com` |
| `--core sing-box\|mihomo` | 装完默认用哪个内核，默认 `sing-box`，之后面板里也能切 |
| `--panel-file F` | 用本地面板二进制（离线安装） |
| `--singbox-file F` / `--mihomo-file F` | 用本地内核二进制（离线安装） |
| `--skip-deps` | 跳过系统依赖安装 |
| `--skip-ruleset` | 跳过 GeoSite/GeoIP 规则集下载 |
| `--no-service` | 只铺文件，不装服务（调试用） |

环境变量：`OPENSINGBOX_ROOT`（安装根）、`OPENSINGBOX_MIRROR`（等同 `--mirror`）、
`OPENSINGBOX_WITH_MIHOMO=0`（只装 sing-box，不装 mihomo）。

---

## 4. OpenWrt 用软件包装（.ipk / .apk）

不想跑脚本就直接装包。包名里带固件版本，按自己的 OpenWrt 版本和架构选文件：

```sh
# 24.10 及更早：opkg
opkg install opensingbox_0.1.0-1_x86_64_openwrt-24.10.5.ipk

# 25.12 及以后：apk，没签名所以要 --allow-untrusted
apk add --allow-untrusted opensingbox-0.1.0-r1-x86_64_openwrt-25.12.7.apk
```

架构对照：`x86_64`（x86/64 软路由）、`aarch64_generic`（ARM64 路由、armsr/armv8）。

**离线安装（路由器断网也能装）**：每个包都配了一个 zip，里面是本体 + 全部依赖闭包：

```sh
unzip opensingbox-deps-openwrt-24.10.5-ipk-x86_64.zip -d /tmp/osb
cd /tmp/osb && sh install.sh
```

zip 名里的 `openwrt-24.10.5` 是固件版本，`ipk`/`apk` 是包格式，最后是架构——三者都要和自己的设备对上。

装完内核不会自动下（路由器上一般也下不动），可以在面板里点「下载内核」，或者手动：

```sh
opensingbox fetch-core --core both --all
```

---

## 5. 装完先做这几件事

1. 浏览器打开 `http://<设备IP>:3323`，设置面板密码（首次访问会要求设置）。
2. 看服务状态：

```sh
# Debian / Ubuntu
systemctl status opensingbox opensingbox-panel
journalctl -u opensingbox -f

# OpenWrt
/etc/init.d/opensingbox status
logread -f | grep opensingbox
```

3. 需要从其他网段访问面板时放行端口（**不要**直接暴露到公网）：

```sh
# OpenWrt（只放行 LAN 进来）
uci add firewall rule
uci set firewall.@rule[-1].name='opensingbox'
uci set firewall.@rule[-1].src='lan'
uci set firewall.@rule[-1].proto='tcp'
uci set firewall.@rule[-1].dest_port='3323'
uci set firewall.@rule[-1].target='ACCEPT'
uci commit firewall && /etc/init.d/firewall reload

# Debian / Ubuntu（ufw）
ufw allow 3323/tcp
```

---

## 6. 升级

重跑安装脚本即可，`data/` 里的订阅、密码、设置都会保留：

```sh
# 国内
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/update.sh | sudo sh
```

它做的事就是拉一份最新 `install.sh` 再执行一遍，参数可以跟在后面（同样用 `sh -s --` 传）：

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/update.sh | sudo sh -s -- --mirror https://gh-proxy.com
```

用 OpenWrt 软件包装的，升级就是装新版包；离线用户把新 zip 解压后 `sh install.sh` 覆盖一遍。

### 6.1 从旧版本升上来要注意什么

`data/settings.json` 里缺的字段一律按默认值补齐，**不用删配置重来**；服务名、安装目录（`/opt/opensingbox`）、
面板端口（`3323`）都没变。下面几处是新版本的行为变化，升级后按下面对一遍：

**① DNS 页与解析流水（本轮变化最大）**

- `sing-box` 内核下没有独立 DNS 监听端口，所以 `7853` 现在由**面板自己应答**（上游、指定域名、过滤名单、
  重写含通配与 CNAME 改写都在面板侧生效），内核只在 tun / 重定向链路里处理 DNS。
  - 升级后要在「设置 → DNS」点一次**保存并生效**，面板才会把端口接过来；页面顶部会显示「面板应答」。
  - 这条链路上 **FakeIP 不参与**（假地址还原在内核里做），局域网拿到真实 IP；想看 FakeIP 就继续走 tun。
  - 中继自带四层自愈：抢不到端口 → 回落内核直听 → 每 30 秒重试 3 次 → 端口空了自动恢复采集；
    面板收到 SIGTERM 会先把公网端口交还再退出。
- 「域名解析查询」的流水**只留最近 3 分钟、最多 2000 条，全在内存里**，不再写 `data/logs/`，重启即清空。
  mihomo 内核即使把日志开到 debug 也不打逐条 DNS，所以这一页的数据来自面板中继，而不是内核日志。
- 旧版本里 `data/logs/` 下如果有 DNS 相关文件，可以直接删掉，新版本不会再写。

**② API 密钥（设置 → API）**

- 新密钥的明文用 `data/apikey.key`（32 字节，`0600`）做 AES-GCM 加密后另存一份，列表里点小眼睛就能随时查看、
  复制，手机端在名字下方给「👁 查看密钥」按钮。
- **升级前建的老密钥没有这份加密副本**，列表里显示「重发」：点一下会换发新 token 并显示一次，
  旧 token 立即 401。要用就给老密钥点一次「重发」，或直接删掉重建。
- `/api/v2/apikeys` 现在对**任何 API Key 一律 403**（连读都不许），只能登录面板密码操作，避免密钥自己给自己提权。

**③ 订阅命名规则（设置 → 订阅管理）**

- 新字段 `sub_rule` **默认关闭**，升级后合并结果和以前完全一样（仍是「订阅名-节点名」）。
- 开启后可以加前缀 / 批量替换 / 把「香港、日本」折成 `HK`、`JP`，并调整订阅顺序；
  但**改名会换掉节点标签**——链式代理、目标分流里写死的旧节点名会失效，改完记得回去重选一次。

**④ 其它**

- 连接页「日志」页签同样是 3 分钟内存环形（`/api/v2/logs`），不落盘；要留档请用「排错 → 导出诊断包」。
- 双内核照旧：`naive` 在 mihomo 需 ≥ 1.19.36，sing-box 需带 cronet；切换内核会自动按新内核重渲染配置。

升级后建议照这个顺序过一遍：

```sh
# 1) 确认版本与服务
opensingbox version
systemctl status opensingbox-panel     # OpenWrt: /etc/init.d/opensingbox-panel status

# 2) 重新合并一次订阅（节点命名规则改过的话这步必须做）
opensingbox sub merge

# 3) 内核配置自检（重渲染当前内核配置并跑一遍 check；也可以用原生命令，见下）
opensingbox config render
sing-box check -c /opt/opensingbox/data/sing-box.json
# 用 mihomo 时换成：
/opt/opensingbox/bin/mihomo -t -d /opt/opensingbox/data/mihomo -f /opt/opensingbox/data/mihomo.yaml
```

然后在面板里：设置 → DNS 保存一次（接管 7853）→ 设置 → API 检查老密钥是否要「重发」→
发起一次解析看「域名解析查询」是否有流水。

---

## 7. 卸载

**默认卸载：删程序，保留订阅和设置**（方便以后重装）

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/uninstall.sh | sudo sh
```

**连数据一起删干净**

```sh
curl -fsSL https://cdn.jsdelivr.net/gh/qgao9957/opensingbox@main/scripts/uninstall.sh \
  | sudo sh -s -- --purge
```

OpenWrt 把 `sudo` 去掉即可。卸载脚本不下载任何东西，所以用 jsDelivr 域名就够，不需要镜像参数。

脚本做的具体动作：停用并删除 `opensingbox` / `opensingbox-panel` 两个服务（systemd 或 init.d）、
删除 `/usr/local/bin/opensingbox`，然后删掉 `bin/`、`panel/`、`tmp/`，`--purge` 时连 `data/` 一起删。

**脚本删不干净时的手动兜底**

```sh
# Debian / Ubuntu
systemctl disable --now opensingbox opensingbox-panel
rm -f /etc/systemd/system/opensingbox.service /etc/systemd/system/opensingbox-panel.service
systemctl daemon-reload
rm -rf /opt/opensingbox

# OpenWrt（脚本装的）
/etc/init.d/opensingbox stop; /etc/init.d/opensingbox-panel stop
/etc/init.d/opensingbox disable; /etc/init.d/opensingbox-panel disable
rm -f /etc/init.d/opensingbox /etc/init.d/opensingbox-panel
rm -rf /opt/opensingbox

# OpenWrt（装的是 .ipk / .apk）
opkg remove opensingbox        # 24.10 及更早
apk del opensingbox            # 25.12 及以后
```

卸载后如果网络还不正常（之前开过 TUN 或 nftables 分流），重启一次网络或设备即可恢复：
`/etc/init.d/network restart`（OpenWrt）或 `systemctl restart systemd-networkd`。

---

## 8. 常见问题

**3323 打不开？**
先确认服务在跑（第 5 节），再看是否只监听 `0.0.0.0`、防火墙是否放行；容器里跑要映射端口。

**内核下载失败 / 面板提示「内核没有安装」？**
重跑安装脚本并带 `--mirror`，或在面板设置页点重新下载。也可以离线下载内核后用
`--singbox-file` / `--mihomo-file` 指过去。

**订阅里有 naive 节点但用不了？**
mihomo 需要 **1.19.36 及以上**才有 naive 出站（1.19.35 及更早遇到 `type: naive` 会直接起不来）；
sing-box 需要带 `with_naive_outbound` 的构建，且 `libcronet.so` 要和二进制在同一目录。
OpenWrt 上用 `-musl` 静态包（cronet 已编进二进制）。面板会按实际内核能力探测，探不到就跳过该节点。

**OpenWrt 装完提示空间不足？**
内核两个加起来约 60–80MB，`/overlay` 小于 100MB 就会紧张，可以只装一个内核
（`OPENSINGBOX_WITH_MIHOMO=0`）或先把 `/opt/opensingbox` 挪到大分区再装。

**端口被占用？**
`--port 8080` 换端口重装，或在面板设置页改。

**提示「没有 curl 也没有 wget」？**
先装一个：`opkg update && opkg install curl`，或 `apt install curl`。
