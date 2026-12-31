# 变更记录

## 未发布

- **修复：设置页整页被反复重绘导致点不动**（PC / 手机同样受影响）：
  「订阅管理 / API / 后端设置」三个页签的加载器（`loadSubShares` / `loadAPI` / `loadUpd`）
  拿到数据后无条件整页重绘，而重绘又会再拉一次数据，于是自己转圈：页面每秒重建几十次，
  按钮刚渲染出来就被替换掉，点下去等于没反应，连接页的路由规则也一起被卷没。
  现在改成「数据真的变了才重绘」（新增 `sameData` / `rrSet` 两个小工具），加载一次就停。
- **修复：连接 → 路由规则一片空白**：`/api/config` 在 sing-box 下返回的是 JSON 对象，
  `paintRules` 只按字符串处理，`JSON.parse(对象)` 抛错后走到 `txt.split` 直接 TypeError。
  现在对象/字符串都吃：sing-box 读 `route.rules`，mihomo 顶层 `rules`，退化时再按行解析 YAML。
- **打包 CI：SDK 下载改成续传多轮重试 + 备用镜像**：`downloads.openwrt.org` 对大包常中途掐断
  （`curl: (18) transfer closed`），24.10.5 与 25.12.7 armsr 三个包因此一直失败、Release 里缺 ipk/apk；
  现在先取远端大小，再按 `-C -` 续传最多 8 轮，镜像不通自动换 `mirror.sjtu.edu.cn`，失败时打印已下字节数。

- **文档：补「6.1 从旧版本升上来要注意什么」**（`docs/install.md`）：DNS 由面板应答要保存一次、
  流水只留 3 分钟内存、老 API 密钥显示「重发」、命名规则默认关闭且改名会换标签，
  以及升级后三步核对命令（`opensingbox version` / `sub merge` / `config render`）。

- **订阅管理：节点命名规则**（PC / 手机自适应）：
  - 新增 `store.SubRule`（`sub_rule`）：`on` / `prefix` / `sep` / `renames[]` / `regions[]` / `order[]`，
    随设置一起落盘，老设置文件没有这一段时行为不变（仍然「订阅名-节点名」）。
  - 合并管线改成 `sub.MergeWith(groups, rule)`：先按 `renames` 做字符串替换，再按 `regions` 把
    「香港 / Hong Kong / 专线」这类词折成 `HK / JP / US` 短标签（相邻重复标签自动折叠，
    「美国 洛杉矶 04」→「US 04」），最后按 `prefix` + `sep` 加订阅名前缀。
  - 订阅顺序 `order`（存订阅 id）决定节点进池子的先后：`mergeSubs` 按它依次拉取，
    面板列表用 ▲▼ 或桌面拖拽调整，`POST /api/subs {"action":"reorder","ids":[...]}` 落库。
  - 新增 `POST /api/subs {"action":"rule","rule":{...}}`（保存规则并立刻重新合并+下发）、
    `GET /api/subs/regions`（默认地区词表，面板「填充常用地区」用），`GET /api/subs` 多返回 `rule`。
  - CLI `opensingbox sub merge` 同样走命名规则。

- **连接页：改分流就地弹窗 + 按终端展开**：
  - 每条连接行右侧加「改分流」按钮，点开就地弹窗：先列 13 类分流（带当前出口），选一类再选出口
    （直连 / 所有-自动 / 拒绝 / 指定节点），改完立刻生效，弹窗内可返回上一步，不用跳设置页。
  - 「按终端」视图的每一行可点开，内层再切 `不分组 / 按分流 / 按目标` 三种小视图，
    内层保留断开连接按钮，展开状态不影响其它行。
- **代理页按 Open-Box 截图重做**（含手机端自适应）：
  - 顶部三页签 `策略 (13) / 节点 (2) / 订阅 (N)` + 搜索框（按策略名或当前出口过滤）+ 策略设置入口。
  - 策略 tab：每类一张卡片（图标 + 名称 + 域名穿透 / 兜底徽章 + 当前出口 + 域名与网段数量 + 延迟色块）。
    点卡片就地展开详情——**直连 / 所有-自动（自动优选）/ 所有-手动（钉节点）/ 拒绝** 四个出口卡，
    下面按延迟每 100ms 分一组列节点卡，点节点直接把这一类固定到该节点；展开状态不弹窗、不影响其它卡片。
  - 节点 tab：`所有-自动 自动优选 (可用/总数)` 与 `所有-手动 手动选择` 两行圆点矩阵，
    下方标出检测间隔与延时容差，再跟一张按延迟排序的节点明细表。
  - 订阅 tab：沿用按订阅分组的可用率 / 评分 / 平均延迟卡片。
  - 新增「拒绝」出口：`GroupOutbound` 支持 `reject`——sing-box 落到配置里已有的 `block` 出站，
    mihomo 落到内置 `REJECT`；`POST /api/traffic` 也接受 `reject`。
- **连接页日志 + 终端名称映射**（日志只留内存 3 分钟）：
  - 新增 `internal/panel/v2_logs.go`：三路日志源合并进一个内存环形缓冲——
    内核 Clash API 的 `/logs` 流、`data/logs/core.log` 文件追尾（安装脚本把内核 stdout 落到这里）、
    以及轮询 `/connections` 把新出现的连接合成一条日志（两个内核在 info 级别都不一定吐连接日志，
    这一路保证日志页永远有内容）。超过 3 分钟、超过 2000 条或同一条重复到达都会被丢掉；
    **不落盘、重启即清空**。
  - 日志按 `终端 / 目标 / 出站链路 / 命中规则 / 消息` 拆好字段，不再是一坨字符串；
    `GET /api/v2/logs?levels=&q=&lines=` 支持「至少该等级」（info 只滤掉 debug）与关键字过滤，倒序返回。
  - 连接页「日志」页签换掉原来的纯文本，改成表格 + 等级筛选 + 关键字搜索，5 秒自动刷新。
  - 新增 `internal/panel/termname.go` 与 `store.UIV2.term_names`：终端名称映射。
    支持按 MAC / 精确 IP / eui64 / 网段（前缀长的优先）/ 正则配置，优先顺序 MAC ＞ IP ＞ IPv6 ＞ 网段 ＞ 正则；
    MAC 从 `/proc/net/arp` 读（缓存 30 秒），没配映射的终端照原样显示 IP。
    连接列表、按终端分组、日志页的终端列都用同一套解析，`/api/conns` 多返回 `sname` / `mac`。
  - 连接页右上角新增「终端名称」按钮，弹窗里按行编辑（类型下拉 + 值 + 名字），手机端每行自动折行。
  - 顺手修了字节格式化把速率显示成 `95.16918200387471 B/s` 的问题。
- **新面板外壳 + 概览页按 Open-Box 截图重做**（含手机端自适应）：
  - 侧栏换成「logo + 名称 + 版本号」，右上角小方框可收起成图标栏（状态记在 `ui.rail_open`）；
    菜单改成 概览 / 代理 / 连接 / 排错 / 设置（节点评分并入概览）。
  - 侧栏底部依次是：当前内核名（点开选 简体中文 / English）、半黑半白圆形主题按钮
    （跟随系统 / 亮色 / 深色，存 `ui.theme`，`auto` 跟系统深浅色）、硬件负载与内存两张迷你卡、
    连接数 / 活跃终端 / 进站速率 / 进站流量 / 出站速率 / 出站流量、运行时长 + 启动 / 停止 / 重启三个圆按钮。
  - 概览页：硬件负载（CPU 总负载折线 + CPU0-3 每核占用 + 空余 / 已用 / opensingbox 三张内存卡）、
    网络状态（`ui.auto_probe` 自动测速开关、百度 / Google / OpenAI / Telegram 四站信号条、闪电手动测速、
    六项实时统计）、四张实时小图、流量洞察（按月切换、每日进出堆叠柱 + 日均虚线、当日按小时曲线 + 峰值时段、
    终端设备 / 出站节点 / 访问目标三页签带搜索与占比条）、节点评分（按订阅打分，点开看节点）。
  - 新增「排错」页：运行状态、诊断包导出（`/api/v2/diag` 直接下载 json）、最近 200 行内核日志。
  - `/api/overview` 补了每核占用 `cpu.per`、活跃终端 `conn.terms`、按日汇总 `daymap`、
    当日分小时 `hours`、以及终端 / 节点 / 目标聚合 `agg`；采样器每分钟按「连接字节增量」累加到当天聚合里
    （`data/stats.json` 新增 `agg` 字段，老文件读进来会自动补空表）。
  - 聚合默认不计直连与拒绝的流量，可在「流量洞察」里打开「统计直连流量」（`ui.count_direct`）。
  - 手机端：侧栏变成抽屉（☰ 打开、点遮罩关闭），卡片全部单列，表格按需隐藏次要列并可横向滚动。

- **新增「设置 → 链式代理」页**（前置跳板 → 落地节点，多跳一次）：
  - 一条链 = 前置线路 + 落地节点。落地节点会被复制成一个新出站，再挂上前置：
    sing-box 写出站 `detour`，mihomo 写代理 `dialer-proxy`，所以链路和普通节点完全同构。
  - 链路可以直接当默认出口（设置 → 出站节点），也可以在「目标分流」里给某一类流量单独指派，
    订阅分享（`/sub/<token>`，含 `?target=clash`）里同样会导出这些链。
  - 前置可以是某个节点、`auto`（延迟最低的节点当跳板）或 `proxy`（跟着代理页选中的节点走）；
    最多 20 条，链名最长 20 字，名字前统一加 `🔗 ` 前缀方便和节点区分。
  - 面板会逐条解释为什么没生效：落地节点不存在（订阅更新后改名）、节点在当前内核下不可用
    （naive 需要 mihomo 1.19.36+ 或带 cronet 的 sing-box）、前置和落地是同一个节点等。
  - 生成结果用真内核校验过：`sing-box 1.14.11 check` 会把 `detour` 当地址依赖解析，
    `mihomo 1.19.36 -t` 通过 `dialer-proxy` 配置；单测见 `internal/core/chain_test.go`。
  - 新增接口 `/api/v2/chain`（GET 列表 + 可选节点；POST `add` / `update` / `toggle` / `remove` / `clear`），
    改完立即重新生成配置并重启内核，失败会回一条 `warn`。

- **新增「设置 → 共享网络」页**（把代理端口开给局域网设备）：
  - 开关 + 共享端口（默认 7891，避开本机 7890 与面板端口）+ 可选的账号密码（可一键随机生成）。
  - 内核侧：sing-box 多一个 `mixed` 入站 `share-in`（Listen 0.0.0.0，开了认证带 `users`）；
    mihomo 打开 `allow-lan`、`bind-address: "*"`，并在 `listeners` 里加同名 mixed 监听。
  - 页面上直接给出可复制的 `http://用户:密码@IP:端口`、`socks5://…`、主机 / 端口、订阅链接，
    以及 `clash://install-config` 一键导入链接；「正在使用的设备」按连接来源 IP 聚合连接数与上下行。
  - 「共享网络」的图标 / 名称 / 地区沿用「后端设置 → 路由器标识」。
  - 新增接口 `/api/v2/share`（GET 地址与开关；POST 改开关 / 端口 / 认证，`regen:true` 重生成密码）。
  - 导出 / 导入（`/api/v2/export`、`/api/v2/import`）现在也会带上链表与共享设置。
  - 新文件：`internal/store/chain.go`、`internal/core/chain.go`、`internal/panel/v2_chain.go`，含单测。

- **新增「设置 → API」页**（复刻 Open-Box 的权限组 / API Key / 操作审计）：
  - 权限组：内置三档 —— 只读（只能 GET）、运维（还能启停内核、切模式、测速、断连接）、管理员（含改设置、
    订阅、导入导出、管密钥）。作用域是 read / control / config，`store.KeyCan` 判断。
  - API Key：新建时选名称、权限组、有效期（永不过期 / 30 天 / 90 天 / 1 年），明文 token（`obx_` + 32 位）
    只在创建那一刻显示一次，文件 `data/apikeys.json` 里只存 sha256 和前缀；可以停用、启用、删除。
    列表显示创建时间、最近使用、调用次数、启用 / 已停用 / 已过期。
  - Key 的用法：`X-API-Key: obx_…` 请求头或 `?key=obx_…` 查询参数，和面板密码的 session 并行；权限不足
    返回 403 并写一条失败审计，Key 无效 / 停用 / 过期返回 401。
  - 操作审计：记录登录（含密码错误）、Key 的增删启停、Key 的每次调用（方法 + 路径）、设置变更（只记字段名，
    不记值，避免把订阅链接、节点地址写进日志）。字段：时间、来源（面板密码 / key:名称）、权限组、类型、
    操作、对象、来源 IP、结果。
  - 审计筛选与分页：关键词（操作 / 对象 / IP）、事件类型、权限组三个条件叠加，每页 10 条，接口
    `GET /api/v2/audit?q=&type=&group=&page=&size=`；`GET/POST /api/v2/apikeys` 管密钥。
  - 两个开关：「持久化」开着写入 `data/audit.jsonl`（关掉只留内存最近 500 条，重启即清空，默认开）；
    「拒绝遥测」打开后自动更新不再联网查版本，手动「检查更新」照旧可用。
  - 新文件：`internal/store/apikey.go`、`internal/store/audit.go`、`internal/panel/apiadmin.go`，含单测。

- **新增「节点评分」页**（复刻 Open-Box 的节点评分）：
  - 顶部四张总览卡：订阅数 / 节点数 / 可用 · 失败 / 健康检测样本总数。
  - 订阅卡片按综合质量分从高到低排：分数、A/B/C/D 档、可用率、健康检测次数、平均延迟、抖动、带宽；
    点任意订阅即把下方节点明细过滤到这条订阅，再点「看全部」恢复。
  - 节点明细按质量分排序，列：检测次数 / 可用率 / 延迟 / 抖动 / 带宽 / 评分，负载均衡池成员和当前内核
    不支持的节点都有标记。
  - 评分口径（可在「设置 → 后端设置」调）：综合质量分 = 延迟分 × 权重 + 带宽分 × 权重 + 抖动分 × 权重，
    没测过的维度不参与、按剩余权重折算，最后乘可用率；带宽分按带宽阈值（默认 5 / 20 / 100 Mbps）分档，
    A/B/C 的分数线用「节点评分（分）」的两个阈值（默认 56 / 70）。
  - 新增健康历史 `data/health.json`：每节点保留最近 40 次样本（时间、延迟、成败），算可用率与抖动；
    在「代理 → 节点」点测速也会自动记一条，不必非来评分页。带宽结果（Mbps + 时间）存在同一个文件里。
  - 新增接口 `/api/v2/score`：GET 取总览；POST `{"action":"health"}` 做一轮健康检测（默认只测优选池，
    `all:true` 或 `tags` / `subs` 指定范围，单次上限 120 个节点）、`{"action":"bandwidth"}` 做带宽测速、
    `{"action":"reset"}` 清空健康历史。
  - 自动任务：`health_min`（默认 30 分钟）到点自动健康检测优选池，`bw_cycle_h`（默认 12 小时）自动给最快的
    3 个节点做带宽测速；两项都在「设置 → 后端设置」里，健康检测填 0 即关闭。
  - 带宽按「让内核下载固定体积文件、用总耗时估算」计算，所以标注为估算；文件体积用「单次上限」，
    站点可选 Cloudflare / 自定义。
  - 顺带修：设置页里带宽周期、权重、保留时长等数字字段原来按字符串提交，后端会被当成类型错误丢掉；
    现在前端统一转成数字再提交。

- **策略页补齐 13 类分流 + 「策略设置」弹窗**（对齐 Open-Box 的策略页）：
  - 类别从 7 类扩到 13 类：Speed / AI / YouTube / TikTok / Netflix / GitHub / Google / Microsoft / Apple /
    Games / 国外 / 国内 / 其他，每类都能单独指定出口（跟随当前策略 / 直连 / 自动优选 / 负载均衡 / 某个节点）。
    Telegram 的域名与 IP 段并入「国外」，行为不变。
  - 「国外」除了已知境外服务，还会挂 `geosite-geolocation-!cn` 规则集兜住其余境外域名；规则集只在本地有
    `geosite-global.srs` 时才写进配置（拉不到不会让内核起不来），`fetch-core --ruleset` 会一起下载。
  - 「国内」控制 geosite-cn / geoip-cn 两条规则的出口（默认直连），「其他」控制兜底落点（默认跟随当前策略）。
  - 「策略设置」弹窗：排序方式（默认顺序 / 按名称 / 按规则条数 / 按当前出口）、按订阅分组（卡片里的节点圆点
    按订阅分开显示）、卡片最小宽度（100~400px），以及「显示排序」和「命中规则排序」两列可上下移动。
    显示排序只影响面板，命中排序会重新生成内核规则（排在前面的类别先匹配，国内规则也按它的位置插入）。
  - 新增接口 `/api/traffic/prefs`（GET/POST）；`group_routes` 的取值规则不变，老设置文件里的 7 类配置继续有效。
  - 顺带修：mihomo 的类别规则原先排在国内直连之后（会被 GEOSITE,cn 抢走），现在和 sing-box 一致放在前面。

- **设置页补齐「前端面板 / 后端设置」两页**（复刻 Open-Box 的设置结构）：
  - 前端面板：面板语言 / 背景图 / 全局圆角 / 主题（跟随系统、深色、浅色）/ 修改密码 / IP 信息 API；
    布局（PC 与移动端代理组单列或双列、左侧栏显示项、隐藏不可用节点）；延时、带宽、负载、评分四组
    检测阈值；四个测试站点可改名称与地址；IPv6 测试开关。
  - 后端设置：本机信息与内核切换（带版本）、GeoSite / GeoIP 份数与更新时间、内核与面板状态、开机自启、
    启动 / 停止 / 重启、自动重启（每 N 天 + 整点）、检查更新与自动更新（每 N 天 + 整点）、路由器标识、
    直连不进内核、屏蔽 QUIC、进内核前放行端口（黑 / 白名单）、IPv6 与走代理的 IPv6、TUN 参数、
    测速地址与可接受状态码、带宽测试（周期 / 单次上限 / 站点 / 自定义地址）、评分权重、业务优选、
    解锁检测、分析数据保留时长、时区、导出 / 导入配置、导出诊断包（脱敏）。
  - 新增接口：`/api/v2/settings`（GET/PUT，按字段局部合并）、`/api/v2/export`、`/api/v2/import`、
    `/api/v2/diag`；新增每分钟跑一次的调度器，按设置里的计划执行自动重启 / 自动更新，结果写 `logs/panel.log`。
  - 面板里不出现任何机场推荐 / 广告位（截图里的「安格超市」那排），也不计划加入。

- **新面板（复刻 Open-Box 布局）**：`/admin` 换成左侧图标导航 + 四页的结构，老的单页面板原样保留在
  `/admin/classic`。
  - 概览：硬件负载（CPU / 内存 / 内核占用 / 运行时长）、四条网络探测（百度 / Google / OpenAI / Telegram，
    走当前策略真发请求）、连接数与进出速率、24 小时流量曲线、近 30 天柱状图、终端设备表、订阅评分表。
  - 代理：策略（当前出口 + 七类分流各自选出口，卡片带延迟圆点）、节点（自动优选 / 负载均衡池的圆点矩阵
    + 节点明细表）、订阅（按订阅分组，带可用数、评分、更新于）。
  - 连接：连接列表（可过滤、按终端 / 按目标聚合、逐条断开）、路由规则（从当前内核配置渲染）、内核日志。
  - 设置：订阅管理、出站节点（默认出口 / 模式）、目标分流、终端分流（直连与代理的网段、域名名单）、
    DNS 上游、前端面板（名称 / 端口 / 密码）、后端与更新（内核切换、启停、检查更新、一键更新）。
  - 新接口：`/api/overview`（硬件与流量统计）、`/api/probes`（四站延迟，并发）、`/api/conns`
    （连接明细与断开）、`/api/groups`（按订阅聚合的可用数与评分）。面板启动后每分钟把内核累计流量
    采样到 `data/stats.json`，重启不丢。

- **每类流量可单独指定出口**：节点页的「分流策略」里，YouTube / Telegram / Netflix / Disney+ /
  OpenAI-ChatGPT / Google / GitHub 每一类都能各自选：跟随当前策略、直连、自动优选、负载均衡，
  或者直接固定走某个节点（单条规则直接指向节点 tag，两个内核都合法，不用多造策略组）。
  接口 `GET/POST /api/traffic`，配置存在 `settings.json` 的 `group_routes`；指定了不存在的节点、
  或节点被内核跳过（比如 sing-box 跑不了 naive）时自动退回「跟随当前策略」，不会把配置搞挂。
  mihomo 侧的直连是大写 `DIRECT`（写 `direct` 会报 `proxy [direct] not found`），已按内核分别渲染。

- **节点测速 + 延迟显示**：节点页新增「测速」与「真连接测速」两个按钮，列表多出 TCP / 真连两列。
  TCP 只做握手、不占流量；真连走内核 Clash API 的 `/proxies/<tag>/delay`，反映节点实际能不能用。
  结果落盘到 `data/latency.json`，重启不丢；接口是 `GET/POST /api/latency`。

- **节点大池子**：多个订阅的节点本来就合并在同一个列表里，现在列表上会标出哪些节点进了「优选池」，
  切换、测速、分流都在这个池子里进行，不再按订阅分家。

- **负载均衡（balance）**：策略下拉多一个「负载均衡（balance）」。mihomo 下渲染成
  `type: load-balance` + `strategy: round-robin`，成员是测速最快的 5 个（`balance_pool` 可调），
  所有代理规则默认打到这个组，按连接轮流换节点，不会一直压在同一个节点上。
  sing-box 没有 load-balance 出站，那边等价于「自动优选」，面板会明确提示要轮询就切 mihomo。

- **按类别识别分流**：内置 YouTube / Telegram / Netflix / Disney+ / OpenAI-ChatGPT / Google / GitHub
  七类域名与 IP 段，规则模式下在「国内直连」之前显式匹配并走当前代理策略（Telegram 的
  `149.154.160.0/20` 这类 IP 段不会再被误判成国内直连）。概览页与节点页会列出识别到的类别。

- 订阅导入与节点渲染支持 anytls：sing-box JSON / Clash YAML / `anytls://` 分享链接三条入口都认，
  两个内核都能用（sing-box 1.14 原生支持；mihomo 渲染成 `type: anytls` + `reality-opts`），
  对外订阅也会把 anytls 节点编回链接。

- 修 sing-box 下 naive 节点又一类校验失败：`insecure is not supported on naive outbound`。
  机场订阅里的 naive 节点几乎都带 `alpn` / `insecure: true` / `utls.fingerprint`，而 sing-box 的
  naive 出站走 cronet，tls 块只认 `enabled` / `server_name` / `certificate` / `certificate_path` / `ech`，
  其余一律 FATAL。渲染配置时改成白名单过滤，面板里仍按原样显示；自签证书的节点在 sing-box 下无法
  跳过校验，要用就切 mihomo 内核。

- 修 sing-box 下 naive 节点的配置校验失败：`alpn is not supported on naive outbound`
  / `uTLS is not supported on naive outbound`。naive 出站固定走 HTTP/2，渲染 sing-box 配置时
  自动剔掉 `tls.alpn` 与 `tls.utls`（订阅里的 `?alp=`、机场 JSON 里的 `utls.fingerprint`、
  以及旧配置里已经存下的都算），面板里照旧显示，mihomo 侧不受影响。

- naive 链接补上「账号段被整段 base64」的写法：`http2://<base64(user:pass@host:port)>?alp=<h2/1.1&padding=1&peer=host&tfo=0#name`
  （146.gqqt 这类免费节点站导出的就是这个格式，以前一律报「地址无效」）。现在会按 base64 解出账号与地址，
  两层 base64、整条 URL 被编码、只编码 userinfo、账号放在查询参数里这几种也都认；
  `peer` 映射成 TLS 的 `server_name`、`alp` 映射成 `alpn`（`<h2/1.1` → `h2` + `http/1.1`），没写端口按 443 处理。

**订阅导入：把 http2:// 当成 naive 的别名**

- naiveproxy 的分享链接除了 `naive://` / `naive+https://`，还常被写成 `http2://`；以前遇到这种链接一律
  「暂不支持的协议 http2」，节点被整条跳过，看起来就像订阅里 naive 全丢了。
- 现在三种入口都认这个别名：分享链接列表里的 `http2://`（大小写都认）走 `parseNaive`；
  Clash YAML 里 `type: http2` 按 naive 解析；sing-box JSON 里出站 `"type": "http2"` 归一成 `naive`。
- 新增 `store.NormalizeNodeType()`（`http2` / `naive+https` / `naive+quic` / `naivehttps` / `https2` → `naive`）：
  解析、`settings.json` 加载、sing-box 渲染、mihomo 渲染四处都做一次兜底，老配置里存着的 `http2` 也不会再让内核起不来。
- 缺账号密码的 `http2://` 链接会明确报「缺少用户名或密码（naive 必须要账号密码）」，不再生成坏节点。

**面板名称与端口：设置页里可以直接改**

- 新增 `panel_name` 设置项（默认 `opensingbox`，最长 24 字）：面板标题、侧栏品牌名、登录页与初始化页抬头都跟着变；
  名称里的 `<` `>` `&` 会转义，留空自动回落默认名，超长按 24 个字符截断。
- 登录页、初始化页、控制台页里写死的品牌名改成 `{{NAME}}` 占位，由服务端按设置注入，不再硬编码。
- `GET/PUT /api/settings` 增加 `panel_name`，返回 `name_changed`；只改名字不再触发 `applyCore`（原实现每次保存都会重启内核，改个名也会断代理）。
- 端口沿用 `panel_port`（1–65535 校验），保存后 600ms 自动重启面板；前端由「弹窗提示」改成「弹窗 + 2 秒后自动跳到新端口地址」，
  自动重启失败会写日志提示手动 `systemctl restart opensingbox-panel`。
- `uninstall.sh` 保留数据模式补删 `$ROOT/logs`（之前只删 bin/panel/tmp，日志目录会残留）。

**订阅导入：支持 Clash YAML 与 sing-box JSON**

- 修掉「填机场订阅链接提示无法获取订阅节点」的根因：原 `sub.Parse` 只认分享链接行，
  机场常见的 Clash 订阅（`proxies:` 的 YAML）与 sing-box 导出（`{"outbounds":[...]}`）整份喂进去全是认不出的行。
- `Parse` 现在先判格式再分发：命中 `proxies:` 走 `parseClash`，命中 JSON 且能解出非空 `outbounds` 走 `parseSingBox`，
  其余仍按分享链接列表（含整段 base64）解析，老用法不变。
- Clash 侧覆盖 ss（含 obfs / v2ray-plugin，`plugin-opts` 转成 sing-box 的 `plugin_opts`）、
  vmess（ws / grpc / h2 / httpupgrade + tls + `client-fingerprint`）、vless（`reality-opts` → `tls.reality`）、
  trojan、hysteria2（含 obfs）、tuic、naive、socks5、http；ssr 这类内核不支持的计「跳过」并给提示，不静默丢弃。
- sing-box JSON 侧只取节点类出站（shadowsocks / vmess / vless / trojan / hysteria2 / tuic / naive / socks / http），
  `direct` / `block` / `dns` / `selector` / `urltest` / `loadbalance` 静默跳过，wireguard 等未支持类型计入跳过。
- 新增依赖 `gopkg.in/yaml.v3`（目前唯一的第三方依赖，只给订阅解析用）。
- 新增回归测试：`internal/sub/clash_test.go`（9 个 Clash 节点逐字段断言、坏 YAML 用例、分享链接不被新分支抢走）、
  `internal/core/clash_render_test.go`（Clash 导入的节点要能同时渲染成 mihomo proxy 与 sing-box 配置）。
- 四个调用点自动受益：面板单订阅导入、多源合并、CLI 的 `opensingbox sub add|merge`。

**OpenWrt 软件包：.ipk 与 .apk**

- 新增 `openwrt/` 包定义（`Makefile` + init 脚本 + uci 配置 + uci-defaults），23.05 / 24.10 的 SDK
  打出来是 `.ipk`，25.12 及以后打出来是 `.apk`（apk-tools 3 的 ADB 格式），架构覆盖 x86_64 与 aarch64。
- 包内只放面板（约 3MB）与服务脚本，sing-box / mihomo 内核（合计约 150MB）不进包：
  装完首次启动时 `/etc/init.d/opensingbox` 发现内核缺失，后台跑 `opensingbox fetch-core` 下载，
  下完自动拉起内核服务，日志 `/var/log/opensingbox-fetch.log`。
- 新增命令 `opensingbox fetch-core`：按当前系统自动选包（OpenWrt 用官方 `-musl` 静态包，
  其它系统用 glibc 包），支持 `--core sing-box|mihomo|both`、`--web`、`--ruleset`、`--all`、`--force`、
  `--mirror`。内核版本常量 `v1.14.11` / `v1.19.36` 集中在这个文件里。
- 新增 `scripts/mkipk.sh`：不装 SDK 也能出 `.ipk`。`OPENSINGBOX_DEPS` 可覆盖依赖（留空不带依赖）。
- 新增 `.github/workflows/openwrt-package.yml`：手动触发或打 tag，出 6 个包
  （23.05.5 / 24.10.5 的 ipk，25.12.7 的 apk，各 x86_64 与 aarch64）。
- 踩坑修正：OpenWrt 的 `.ipk` 是「外层 gzip 的 tar，内含 `debian-binary` + `data.tar.gz` + `control.tar.gz`」，
  不是 Debian 的 ar 归档；用 `ar rc` 打出来的包 opkg 报 `Malformed package file`。
- 依赖为空时 `control` 里会留一个空行，导致字段被截断，打包脚本已过滤。
- 文档：新增 `openwrt/README.md`（包结构、两代包管理器安装命令、签名、自打包、实测记录）；
  主 README 修正「OpenWrt 24.10+ 用 apk」的错误说法（24.10 仍 opkg，25.12 才换 apk）。

**OpenWrt 安装修正：改用 musl 静态包**

- 修掉一个会让 OpenWrt 装机直接失败的问题：脚本原先一律下载官方 `linux-<arch>` 包，而 1.14 的 glibc 包
  是动态链接的（`NEEDED libc.so.6 / libdl.so.2 / libpthread.so.0`，解释器 `ld-linux-*.so.1`），
  OpenWrt 是 musl，装上后 `sing-box` 直接起不来。现在识别到 OpenWrt 时改下官方 `-musl` 静态包。
- musl 静态包把 cronet 静态编进二进制（目录里没有 `libcronet.so`），实测 `naive` 最小配置 `check` 通过，
  所以 OpenWrt 上 sing-box 也能跑 naive，不再提示「缺 cronet」；安装脚本与面板文案同步更正。
- OpenWrt 依赖补 `nftables`（sing-box `auto_route` 要用 nft）以及 `tc`、`kmod-ifb`、`kmod-sched-core`
  （IP 段限速要用），装不上只 warn 不中断。

**进程分流与 IP 段限速**

- 黑白名单从四张表扩到六张：新增 `proxy_procs`（强制代理进程）与 `direct_procs`（强制直连进程）。
  进程条目写名字或完整路径，含 `/` 的按路径精确匹配。进程规则排在所有规则最前面（比域名/IP 更精确）。
  sing-box 侧生成 route rule 的 `process_name` / `process_path`；mihomo 侧生成 `PROCESS-NAME` / `PROCESS-PATH`，
  并在存在进程规则时自动把 `find-process-mode` 从 `off` 改为 `strict`（无进程规则仍为 `off`，不白查 `/proc`）。
- 新增 `limits`：按局域网设备 IP 段限速，`{device, rules:[{cidr,down,up}]}`，单位 kbps，0 表示该方向不限。
  走系统 `tc`，与内核无关，换内核不丢：下行在 LAN 网卡 egress 建 `htb` 按目的地址分类，
  上行把该网段 `mirred` 重定向进 `ifb0` 后在 ifb0 egress 按源地址分类；未列入的设备走兜底类不限速。
  `opensingbox core run` 启动阶段会重新下发，开机自动生效；失败只记日志不影响代理。
- 面板设置页「黑白名单」补两张进程表，「IP 段限速」新增一张卡片（网卡可留空按默认路由探测）；
  `/api/settings` 读写 `lists`（含进程表）与 `limits`，响应给 `rate_dev`、`limits_applied`、`limits_error`。
- 命令行新增 `opensingbox limit [show|dry-run|apply|clear|set <CIDR> <下行> <上行>|rm <CIDR>|dev <网卡>]`，
  `opensingbox lists set` 支持 `proxy-proc` / `direct-proc`。
- 实测：sing-box 1.14.11 下 `curl` 命中 `process_name` 走代理（上游死节点返回 502）、`wget` 命中 direct 返回 200；
  mihomo 1.19.36 日志 `match ProcessName(curl) using DIRECT`。限速在容器内无 `NET_ADMIN`，
  如实报 `Operation not permitted`，`limit dry-run` 可核对生成的 tc 命令。

**黑白名单（强制代理 / 强制直连）**

- `settings.json` 新增 `lists`：`direct_domains`（强制直连域名）、`proxy_domains`（强制代理域名）、
  `direct_cidrs`（强制直连 IP）、`proxy_cidrs`（强制代理 IP）。域名自动去 `*.`、前导点、统一小写并按后缀匹配子域；
  IP 统一成 CIDR（单地址按 /32 或 /128）。
- 规则顺序两个内核保持一致：强制直连域名 → 强制代理域名 → 强制直连 IP → 强制代理 IP → 私网直连 →
  国内直连（规则模式）→ 模式默认落点，因此名单永远压过 `geosite-cn` 这类宽泛规则。
- sing-box 侧写进 `route.rules`（`domain_suffix` / `ip_cidr`），同时把名单域名加进 `dns.rules`：
  直连域名走 `dns-direct`、代理域名走 `dns-proxy`；mihomo 侧写进 `rules`（`DOMAIN-SUFFIX` / `IP-CIDR,...,no-resolve`）
  与 `dns.nameserver-policy`（`+.example.com`）。
- 代理模式为 `direct` 时名单不生效（整体不代理）；`rule` / `global` 下都生效。
- 面板「设置 → 黑白名单」四张表可直接编辑，保存后重渲染配置并重启内核；新增 `opensingbox lists`
  查看，`opensingbox lists set <proxy-dom|direct-dom|proxy-cidr|direct-cidr> 值...` 修改，`/api/settings` 读写 `lists`。

**naive 支持的准确性**

- 更正并细化 naive 支持判定：mihomo 是纯 Go 原生实现（`metacubex/naiveproxy-go`），但 naive 出站是 **1.19.36**
  才加入的；1.19.35 及更早遇到 `type: naive` 是 `fatal: unsupport proxy type: naive`，整个内核起不来。
  因此新增 `MihomoNaiveSupported()`：读 `mihomo -v` 的版本号，低于 1.19.36 就跳过 naive 节点。
  这里不能用 `mihomo -t` 判断——旧版对 naive 配置也会返回 `test is successful`。
- sing-box 侧沿用 `NaiveSupported()`（试跑最小 naive 配置的 `check`）：官方 Linux 包编了 `with_naive_outbound`
  但运行时按 `$ORIGIN` 找 `libcronet.so`，缺这个库 `check` 直接 FATAL，所以只能探。
- `/api/status` 新增 `naive_mihomo`（当前 mihomo 是否 ≥1.19.36），与 `naive_singbox` 并列；
  `/api/nodes` 的 `usable` 改为按当前内核判断（mihomo 看版本、sing-box 看 cronet），`requires` 仍为 `naive`。
- 面板与命令行文案改成按内核分别提示（升级 mihomo / 换带 cronet 的 sing-box），不再笼统说「mihomo 原生支持」。

**代理模式**

- 新增三种代理模式：规则代理 `rule`（默认）、全局代理 `global`、直连 `direct`。
  面板概览页分段按钮、设置页下拉、命令行 `opensingbox mode <rule|global|direct>` 三处都能切。
- 模式由配置表达而不是内核自带开关：sing-box 侧控制 `route.final`、是否加载 `geosite-cn/geoip-cn` 规则集、
  DNS 走 `dns-proxy` 还是 `dns-direct`；mihomo 侧控制 `rules` 是 `GEOSITE,cn` + `GEOIP,CN` + `MATCH,proxy`
  还是私网直连后 `MATCH,proxy` / `MATCH,DIRECT`。因此两个内核行为一致。
- 切模式先渲染再校验（`sing-box check` / `mihomo -t`），通过才重启内核；`--no-restart` 可只改配置。
- `settings.json` 新增 `mode` 字段，老配置缺字段时按 `rule` 处理；`opensingbox status` 会显示当前模式。

**订阅合并与对外订阅**

- `settings.json` 新增 `subs`（订阅源数组）与 `sub_token`；旧的单条 `sub_url` 首次加载时自动迁移成一条订阅源。
- 新增 `opensingbox sub add|list|merge|url`：一条命令管多源，`sub merge` 会拉取全部启用源、合并、去重、
  重新渲染并重启内核；`sub url` 打印对外订阅地址。
- 新增 `internal/sub/export.go`：把解析后的节点反向序列化成分享链接（ss / vmess / vless 含 REALITY /
  trojan / hysteria2 / tuic / naive / socks / http），`ExportText` 输出整体 base64 的通用订阅。
  `Merge` 按「源名前缀 + 内容去重 + 重名加序号」合并，同协议同端口同凭据的重复节点只留一条。
- 新增 `internal/core/provider.go`：`RenderClashProvider` 生成只含 `proxies` + `proxy-groups` 的 Clash 订阅片段。
- 面板订阅页新增「订阅源合并」卡片（加源 / 停用 / 删除 / 全部拉取并合并）和「对外订阅地址」卡片
  （通用 base64、Clash 片段、重置口令、一键复制）。
- 新增公开接口 `GET /sub/<token>`：默认出 base64 通用订阅，`?target=clash` 出 Clash 片段，
  `?target=links` 出明文链接；口令错一律 404，响应带 `Profile-Update-Interval: 24` 与 `Cache-Control: no-store`。
- 新增 `GET/POST /api/subs`：列源、加源、删源、启停、合并、重置口令。
- 修掉导出链接的 userinfo 转义问题：`tuic` / `naive` / `http` 的用户名密码改用 `url.UserPassword`，
  不再把分隔用的冒号编码成 `%3A`；`socks` 按客户端惯例改成 `base64(user:pass)`。
  四种导出结果都能被自己的解析器读回去。

**双内核**

- 新增 mihomo 内核支持（MetaCubeX 官方发行版，v1.19.x）。安装脚本同时下载 `bin/sing-box` 与 `bin/mihomo`，
  `--core mihomo` 可指定默认内核，`--mihomo-file` 支持离线，`OPENSINGBOX_WITH_MIHOMO=0` 可只装 sing-box。
- 服务不再直接 exec 内核，改为 `opensingbox core run`：按 `settings.json` 的 `core` 渲染配置、选二进制、
  看护子进程（日志追加 `logs/core.log`，PID 写 `data/core.pid`，转发 SIGTERM/INT/QUIT/HUP）。切内核不用改 service 文件。
- 新增 `opensingbox core use|switch <sing-box|mihomo>`、`opensingbox core status`；`status` 会显示当前内核、
  节点总数与“只有 mihomo 能用”的节点数。
- mihomo 配置自动生成到 `data/mihomo.yaml`：TUN + fake-ip + `respect-rules`、混合端口 7890、
  外部控制器 `127.0.0.1:9090`、`proxy`（select）+ `auto`（url-test）策略组，
  局域网 / `.lan` / `.local` / `.home.arpa` 直连，`GEOSITE,cn` + `GEOIP,CN` 直连，其余走代理。
- 新增极简 YAML 输出器（纯标准库，保序），不引入第三方依赖。
- 节点转换覆盖 ss（含 obfs / v2ray-plugin）、vmess（ws/grpc/h2/httpupgrade + tls）、vless（含 REALITY / flow）、
  trojan、hysteria2（含 obfs）、tuic、socks5、http、naive。

**naive 协议**

- 订阅解析新增 `naive://` / `naive+https://` / `naive+quic://`，支持 `user:pass@host:port`、`sni`、`insecure`。
- naive 在 mihomo 侧是原生实现，直接能跑；sing-box 从 1.13.0 起也有 naive 出站
  （编译标签 `with_naive_outbound`），但运行时依赖 Chromium 的 cronet 动态库，
  官方 Linux 包虽然自带 `libcronet.so`，但必须与二进制同目录才被加载，否则 `sing-box check` 会
  `cronet: library not found` 后 FATAL。安装脚本已改成把 so 一起装进 `bin/`。
- 新增 `internal/core/cronet.go`：用当前 `bin/sing-box` 试跑一份最小 naive 配置来判定能力，
  结果按二进制大小 + 修改时间缓存。探测通过才把 naive 节点写进 sing-box 配置，否则跳过并提示；
  mihomo 渲染始终保留。换成带 cronet 的 sing-box 后会自动生效，不用改代码。
- `/api/status` 新增 `naive_singbox`（当前 sing-box 能否跑 naive），`/api/nodes` 的 `requires` 改为 `naive`，
  面板文案由「只有 mihomo 能用」改成「mihomo 原生 / sing-box 需 cronet」。
- 面板 `/api/nodes` 每项新增 `usable` 与 `requires:"mihomo"`，节点表显示「需 mihomo」标记。

**面板**

- 概览「运行状态」卡片新增内核下拉 + 「切换内核」按钮，以及「代理模式」三个分段按钮；
  设置页新增「当前内核」与「代理模式」；侧栏常驻信息里多了「代理模式」一行。
- `/api/status` 新增 `core`、`cores[]`（实测二进制是否存在）、`nodes_mihomo`、`mode`/`mode_label`/`modes`、`subs`、`sub_path`；
  `/api/settings` 支持读写的 `core` 与 `mode` 字段，切换前校验目标二进制存在，切换后自动重新生成配置、校验并重启内核。
- `/api/config`、`/api/nodes/select`、`/api/core/*` 全部按当前内核分派（配置路径、内容类型、校验方式）。
- 选节点时如果只有保存成功、内核没重启（比如服务没装），从 500 改成 200 + 提示，不再当成失败。

**测试**

- 新增 `internal/core/mihomo_test.go`：sing-box 跳过 naive、mihomo 保留 naive 与策略组顺序、无节点兜底直连、
  内核分派渲染、YAML 编码器输出。
- `internal/sub/sub_test.go` 补 `naive+https` / `naive+quic` / 账号密码 URL 解码用例。
- 新增 `internal/sub/export_test.go`：导出再解析的 round-trip、naive / tuic 链接前缀、
  合并时的源名前缀与内容去重、重名加序号。
- 新增 `internal/core/mode_test.go`：三种代理模式在 sing-box / mihomo 两侧生成的 final、规则集与 DNS 分支。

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
