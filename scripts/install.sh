#!/bin/sh
# opensingbox 安装脚本
#
#   curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/install.sh | sh
#   sh install.sh --port 3323
#
# 组装内容：sing-box / mihomo 内核（官方发行版，可在面板里切换）+ zashboard 前端（官方发行版）
#         + opensingbox 面板（本仓库发行版）。
# 支持 OpenWrt（procd）与 Debian / Ubuntu（systemd），x86_64 与 aarch64。
set -eu

OWNER="qgao9957"
REPO="opensingbox"
ROOT="${OPENSINGBOX_ROOT:-/opt/opensingbox}"
MIRROR="${OPENSINGBOX_MIRROR:-}"          # 可选加速前缀，如 https://gh-proxy.com
PORT=""
PANEL_FILE=""                              # 离线安装：本地面板二进制
SINGBOX_FILE=""                            # 离线安装：本地 sing-box 二进制
MIHOMO_FILE=""                             # 离线安装：本地 mihomo 二进制
CORE=""                                    # 默认内核：sing-box / mihomo
SKIP_DEPS=0
NO_SERVICE=0
VERSION=""                                 # 面板版本，默认取最新发行版

usage() {
  cat <<EOF
opensingbox 安装脚本

  --port N          面板端口（默认 3323，已有安装时保留原端口）
  --version vX.Y.Z  指定 opensingbox 版本（默认最新发行版）
  --mirror URL      GitHub 加速前缀，例如 https://gh-proxy.com
  --panel-file F    使用本地面板二进制（离线安装）
  --singbox-file F  使用本地 sing-box 二进制（离线安装）
  --mihomo-file F   使用本地 mihomo 二进制（离线安装）
  --core NAME       默认内核 sing-box（默认）或 mihomo，装好后也能在面板里切换
  --skip-deps       跳过系统依赖安装
  --skip-ruleset    跳过 GeoSite / GeoIP 规则集更新
  --no-service      只铺文件，不安装/启动服务（调试用）
  -h, --help        显示本帮助
EOF
}

log()  { printf '\033[32m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[!]\033[0m %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

# OpenWrt / busybox 里没有 coreutils 的 install，用 cp + chmod 顶上。
# 后面所有 `install -m 755 A B` 因此都能跑，不用逐个改。
if ! command -v install >/dev/null 2>&1; then
  install() {
    _im=755; _idir=0
    while [ $# -gt 0 ]; do
      case "$1" in
        -m)        _im="$2"; shift 2 ;;
        -m*)       _im="${1#-m}"; shift ;;
        -o|-g|-t)  shift 2 ;;
        -d)        _idir=1; shift ;;
        -*)        shift ;;
        *)         break ;;
      esac
    done
    if [ "$_idir" = 1 ]; then
      for _d in "$@"; do mkdir -p "$_d" || return 1; done
      return 0
    fi
    [ $# -ge 2 ] || return 1
    _idst="$2"
    mkdir -p "$(dirname "$_idst")" 2>/dev/null || true
    cp -f "$1" "$_idst" && chmod "$_im" "$_idst"
  }
fi

while [ $# -gt 0 ]; do
  case "$1" in
    --port) PORT="${2:-}"; shift 2 || die "--port 需要一个值" ;;
    --port=*) PORT="${1#*=}"; shift ;;
    --version) VERSION="${2:-}"; shift 2 || die "--version 需要一个值" ;;
    --version=*) VERSION="${1#*=}"; shift ;;
    --mirror) MIRROR="${2:-}"; shift 2 || die "--mirror 需要一个值" ;;
    --mirror=*) MIRROR="${1#*=}"; shift ;;
    --panel-file) PANEL_FILE="${2:-}"; shift 2 || die "--panel-file 需要一个值" ;;
    --singbox-file) SINGBOX_FILE="${2:-}"; shift 2 || die "--singbox-file 需要一个值" ;;
    --mihomo-file) MIHOMO_FILE="${2:-}"; shift 2 || die "--mihomo-file 需要一个值" ;;
    --core) CORE="${2:-}"; shift 2 || die "--core 需要一个值" ;;
    --core=*) CORE="${1#*=}"; shift ;;
    --skip-deps) SKIP_DEPS=1; shift ;;
    --skip-ruleset) SKIP_RULESET=1; shift ;;
    --no-service) NO_SERVICE=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "不认识的参数：$1（用 --help 看用法）" ;;
  esac
done

case "${CORE:-sing-box}" in
  sing-box|mihomo) ;;
  *) die "--core 只能是 sing-box 或 mihomo" ;;
esac
CORE="${CORE:-sing-box}"

[ "$(id -u)" = "0" ] || die "请用 root 运行（OpenWrt 直接 root，Debian/Ubuntu 用 sudo）"

# ---------- 环境识别 ----------
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) die "暂不支持的架构：$ARCH（只支持 x86_64 / aarch64）" ;;
esac

INIT=""
if [ -n "${OPENSINGBOX_INIT:-}" ]; then
  INIT="$OPENSINGBOX_INIT"          # 容器 / WSL 等环境可强制指定：openwrt 或 systemd
elif [ -f /etc/openwrt_release ]; then
  INIT=openwrt
elif [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
  INIT=systemd
else
  die "既不是 OpenWrt 也没有 systemd，暂不支持这个系统（容器里调试可用 OPENSINGBOX_INIT=systemd --no-service）"
fi
log "系统：$INIT / $ARCH，安装目录 $ROOT"

# ---------- 下载工具 ----------
if command -v curl >/dev/null 2>&1; then
  dl() { curl -fsSL --connect-timeout 15 -m 900 "$1" -o "$2"; }
  dl_stdout() { curl -fsSL --connect-timeout 15 -m 60 "$1"; }
elif command -v wget >/dev/null 2>&1; then
  dl() { wget -q -O "$2" "$1"; }
  dl_stdout() { wget -q -O - "$1"; }
else
  die "没有 curl 也没有 wget，先装一个再跑"
fi

gh_file() { # gh_file <url-without-mirror> <dest>
  url="$1"; dest="$2"
  if [ -n "$MIRROR" ]; then
    if dl "${MIRROR%/}/$url" "$dest" 2>/dev/null; then return 0; fi
    warn "镜像失败，改用直连"
  fi
  dl "$url" "$dest"
}

latest_tag() { # latest_tag <owner/repo>
  # 国内直连 github.com 常常拿不到重定向，先把镜像和直连都试一遍；
  # 都失败就让调用方报错并提示用 --version 指定版本
  if [ -n "$MIRROR" ]; then
    loc="$(curl -sSI -m 20 "${MIRROR%/}/https://github.com/$1/releases/latest" 2>/dev/null | tr -d '\r' | sed -n 's/^[Ll]ocation: .*\/tag\///p' | head -1)"
    [ -n "$loc" ] && { printf '%s' "$loc"; return 0; }
  fi
  loc="$(curl -sSI -m 20 "https://github.com/$1/releases/latest" 2>/dev/null | tr -d '\r' | sed -n 's/^[Ll]ocation: .*\/tag\///p' | head -1)"
  [ -n "$loc" ] || return 1
  printf '%s' "$loc"
}

# ---------- 系统依赖 ----------
# 用 timeout 包一层：某些路由器 / 内网的软件源会一直挂着，不能把安装卡死在这
run_t() { # run_t <秒> <命令...>
  _secs="$1"; shift
  if command -v timeout >/dev/null 2>&1; then
    timeout "$_secs" "$@"
  else
    "$@"
  fi
}

install_deps() {
  [ "$SKIP_DEPS" = "1" ] && { warn "按参数跳过系统依赖"; return 0; }
  if [ "$INIT" = "openwrt" ]; then
    # nftables：sing-box 的 auto_route 要用 nft；tc / kmod-*：面板里的 IP 段限速要用
    PKGS="ca-bundle kmod-tun ip-full nftables tc kmod-ifb kmod-sched-core"
    if command -v apk >/dev/null 2>&1; then
      run_t 180 apk update >/dev/null 2>&1 || true
      for p in $PKGS; do run_t 240 apk add --no-cache "$p" >/dev/null 2>&1 || warn "apk 装不上 $p（可稍后手动装）"; done
    elif command -v opkg >/dev/null 2>&1; then
      run_t 180 opkg update >/dev/null 2>&1 || true
      for p in $PKGS; do run_t 240 opkg install "$p" >/dev/null 2>&1 || warn "opkg 装不上 $p（可稍后手动装）"; done
    else
      warn "找不到 opkg / apk，跳过依赖安装"
    fi
  else
    if command -v apt-get >/dev/null 2>&1; then
      NEED=""
      command -v curl >/dev/null 2>&1 || NEED="$NEED curl"
      command -v nft >/dev/null 2>&1 || NEED="$NEED nftables"
      command -v ip >/dev/null 2>&1 || NEED="$NEED iproute2"
      [ -s /etc/ssl/certs/ca-certificates.crt ] || NEED="$NEED ca-certificates"
      if [ -n "$NEED" ]; then
        log "安装系统依赖：$NEED"
        run_t 240 apt-get update -qq >/dev/null 2>&1 || warn "apt-get update 超时或失败，继续安装（可稍后手动补依赖）"
        # shellcheck disable=SC2086
        DEBIAN_FRONTEND=noninteractive run_t 600 apt-get install -y -qq $NEED >/dev/null 2>&1 || warn "依赖安装有失败项，可稍后手动补"
      fi
    else
      warn "不是 apt 系统，请自行确保 nftables / iproute2 / ca-certificates 已安装"
    fi
  fi
}

# ---------- 版本 ----------
install_deps

if [ -z "$VERSION" ]; then
  VERSION="$(latest_tag "$OWNER/$REPO" 2>/dev/null || true)"
  [ -n "$VERSION" ] || VERSION="v0.1.0"
fi
log "opensingbox 版本：$VERSION"

SB_VER="$(latest_tag SagerNet/sing-box 2>/dev/null || true)"
[ -n "$SB_VER" ] || SB_VER="v1.14.11"
SB_NUM="${SB_VER#v}"

MH_VER="$(latest_tag MetaCubeX/mihomo 2>/dev/null || true)"
[ -n "$MH_VER" ] || MH_VER="v1.19.36"

# ---------- 目录 ----------
mkdir -p "$ROOT/bin" "$ROOT/data" "$ROOT/logs" "$ROOT/panel/web" "$ROOT/tmp"
umask 022

TMP="$ROOT/tmp/install.$$"
mkdir -p "$TMP"
cleanup() { rm -rf "$TMP"; }
trap cleanup EXIT INT TERM

# ---------- sing-box ----------
if [ -n "$SINGBOX_FILE" ]; then
  [ -f "$SINGBOX_FILE" ] || die "找不到 $SINGBOX_FILE"
  log "使用本地 sing-box：$SINGBOX_FILE"
  cp "$SINGBOX_FILE" "$TMP/sing-box"
else
  # OpenWrt 是 musl，官方 glibc 包要 libc.so.6 / ld-linux，装上去直接起不来。
  # 官方同时提供 -musl 静态包（naive 出站静态编入，不需要 libcronet.so），OpenWrt 一律用它。
  SB_FLAVOR=""
  if [ "$INIT" = "openwrt" ]; then SB_FLAVOR="-musl"; fi
  log "下载 sing-box $SB_NUM（linux-$ARCH$SB_FLAVOR）"
  gh_file "https://github.com/SagerNet/sing-box/releases/download/$SB_VER/sing-box-$SB_NUM-linux-$ARCH$SB_FLAVOR.tar.gz" "$TMP/sb.tar.gz" \
    || die "sing-box 下载失败，可以加 --mirror https://gh-proxy.com 重试"
  tar xzf "$TMP/sb.tar.gz" -C "$TMP"
  src="$(find "$TMP" -maxdepth 2 -type f -name sing-box | head -1)"
  [ -n "$src" ] || die "安装包里没有 sing-box 可执行文件"
  cp "$src" "$TMP/sing-box"
fi
chmod 755 "$TMP/sing-box"
"$TMP/sing-box" version >/dev/null 2>&1 || die "sing-box 跑不起来，架构可能不匹配"
install -m 755 "$TMP/sing-box" "$ROOT/bin/sing-box"

# 官方 Linux 包把 naive 出站要用的 libcronet.so 单独放在包里，sing-box 只从可执行文件所在目录加载它。
# 只拷二进制的话 naive 节点会让内核 FATAL（cronet: library not found），所以有就一起装到 bin/。
CRONET_SO=""
if [ -z "$SINGBOX_FILE" ]; then
  CRONET_SO="$(find "$TMP" -maxdepth 2 -type f -name 'libcronet.so*' | head -1)"
fi
if [ -n "$CRONET_SO" ]; then
  install -m 644 "$CRONET_SO" "$ROOT/bin/libcronet.so" && log "已安装 libcronet.so（sing-box 的 naive 出站需要它）"
elif [ "${SB_FLAVOR:-}" = "-musl" ]; then
  log "musl 静态包：cronet 已静态编进二进制，不需要 libcronet.so"
else
  warn "安装包里没有 libcronet.so：sing-box 下 naive 节点可能跑不了（其它协议不受影响，面板会按实测标出）"
fi

# ---------- mihomo（可选内核） ----------
if [ -n "$MIHOMO_FILE" ]; then
  [ -f "$MIHOMO_FILE" ] || die "找不到 $MIHOMO_FILE"
  log "使用本地 mihomo：$MIHOMO_FILE"
  install -m 755 "$MIHOMO_FILE" "$ROOT/bin/mihomo" || die "复制 mihomo 失败"
elif [ "${CORE:-sing-box}" = "mihomo" ] || [ "${OPENSINGBOX_WITH_MIHOMO:-1}" = "1" ]; then
  log "下载 mihomo $MH_VER（linux-$ARCH）"
  if gh_file "https://github.com/MetaCubeX/mihomo/releases/download/$MH_VER/mihomo-linux-$ARCH-$MH_VER.gz" "$TMP/mihomo.gz"; then
    gunzip -c "$TMP/mihomo.gz" > "$TMP/mihomo" 2>/dev/null || { gunzip -f "$TMP/mihomo.gz" && cp "$TMP/mihomo.gz" "$TMP/mihomo"; }
    chmod 755 "$TMP/mihomo"
    if "$TMP/mihomo" -v >/dev/null 2>&1; then
      install -m 755 "$TMP/mihomo" "$ROOT/bin/mihomo"
      log "mihomo 就绪：$("$ROOT/bin/mihomo" -v 2>/dev/null | tail -1)"
    else
      [ "$CORE" = "mihomo" ] && die "mihomo 跑不起来，架构可能不匹配"
      warn "mihomo 二进制不可用，已跳过（只用 sing-box）"
    fi
  else
    [ "$CORE" = "mihomo" ] && die "mihomo 下载失败，可以加 --mirror https://gh-proxy.com 重试"
    warn "mihomo 下载失败，先只装 sing-box（之后可重新运行脚本补装，或在面板里切换）"
  fi
else
  log "按 OPENSINGBOX_WITH_MIHOMO=0 跳过 mihomo"
fi

# ---------- opensingbox 面板 ----------
if [ -n "$PANEL_FILE" ]; then
  [ -f "$PANEL_FILE" ] || die "找不到 $PANEL_FILE"
  log "使用本地面板二进制：$PANEL_FILE"
  cp "$PANEL_FILE" "$TMP/opensingbox"
else
  log "下载 opensingbox 面板 $VERSION"
  gh_file "https://github.com/$OWNER/$REPO/releases/download/$VERSION/opensingbox-linux-$ARCH" "$TMP/opensingbox" 2>/dev/null || die \
"面板下载失败，可能这个版本还没有发布 linux-$ARCH 二进制。
      先到 https://github.com/$OWNER/$REPO/releases 发布一个 $VERSION 版本
      （Actions 会自动构建并上传），或者用 --panel-file 指定本地编译好的二进制。"
fi
chmod 755 "$TMP/opensingbox"
if ! "$TMP/opensingbox" version >/dev/null 2>&1; then
  die "面板二进制跑不起来：检查架构是否为 linux-$ARCH"
fi
install -m 755 "$TMP/opensingbox" "$ROOT/bin/opensingbox"
ln -sf "$ROOT/bin/opensingbox" /usr/local/bin/opensingbox 2>/dev/null || {
  mkdir -p /usr/local/bin
  ln -sf "$ROOT/bin/opensingbox" /usr/local/bin/opensingbox
}

# ---------- zashboard 前端 ----------
if [ -f "$ROOT/panel/web/index.html" ] && [ "${OPENSINGBOX_SKIP_WEB:-0}" = "1" ]; then
  log "跳过前端更新"
else
  log "下载 zashboard 前端"
  if gh_file "https://github.com/Zephyruso/zashboard/releases/latest/download/dist.zip" "$TMP/dist.zip"; then
    if command -v unzip >/dev/null 2>&1; then
      rm -rf "$TMP/web"; mkdir -p "$TMP/web"
      unzip -q "$TMP/dist.zip" -d "$TMP/web" || warn "解压前端失败，保留原有前端"
      if [ -f "$TMP/web/dist/index.html" ]; then
        rm -rf "$ROOT/panel/web"
        mkdir -p "$ROOT/panel/web"
        cp -a "$TMP/web/dist/." "$ROOT/panel/web/"
      elif [ -f "$TMP/web/index.html" ]; then
        rm -rf "$ROOT/panel/web"; mkdir -p "$ROOT/panel/web"
        cp -a "$TMP/web/." "$ROOT/panel/web/"
      else
        warn "前端包里没找到 index.html，保留原有前端"
      fi
    else
      warn "没有 unzip，跳过前端（面板管理页仍可用，只是 /ui/ 打不开）"
    fi
  else
    warn "前端下载失败，面板管理页仍可用"
  fi
fi

# ---------- 分流规则集 ----------
RULESET_DIR="$ROOT/data/ruleset"
mkdir -p "$RULESET_DIR"
if [ "${SKIP_RULESET:-0}" = "1" ]; then
  warn "按参数跳过规则集更新"
else
  log "更新 GeoSite / GeoIP 规则集"
  get_ruleset() { # get_ruleset <文件名> <url>
    if gh_file "$2" "$RULESET_DIR/$1.tmp" 2>/dev/null && [ -s "$RULESET_DIR/$1.tmp" ]; then
      mv "$RULESET_DIR/$1.tmp" "$RULESET_DIR/$1"
    else
      rm -f "$RULESET_DIR/$1.tmp"
      warn "$1 下载失败，内核启动时会改为按需从远程拉取"
    fi
  }
  get_ruleset geosite-cn.srs "https://raw.githubusercontent.com/SagerNet/sing-geosite/rule-set/geosite-cn.srs"
  get_ruleset geoip-cn.srs "https://raw.githubusercontent.com/SagerNet/sing-geoip/rule-set/geoip-cn.srs"
fi

# ---------- 设置与配置 ----------
if [ ! -f "$ROOT/data/settings.json" ]; then
  [ -n "$PORT" ] || PORT=3323
  printf '{\n  "version": 1,\n  "panel_port": %s,\n  "password_hash": "",\n  "password_salt": "",\n  "core": "%s",\n  "mode": "rule",\n  "sub_url": "",\n  "sub_updated": "",\n  "selected": "",\n  "nodes": [],\n  "subs": [],\n  "sub_token": "",\n  "dns": {"direct": "223.5.5.5", "proxy": "https://1.1.1.1/dns-query"},\n  "tun": {"address": "172.19.0.1/30", "stack": "gvisor", "mtu": 9000}\n}\n' "$PORT" "$CORE" > "$ROOT/data/settings.json"
  chmod 600 "$ROOT/data/settings.json"
  log "写入默认设置，面板端口 $PORT"
else
  log "保留已有设置与订阅（面板端口不变）"
fi

export OPENSINGBOX_ROOT="$ROOT"
"$ROOT/bin/opensingbox" config render >/dev/null || die "生成配置失败"
log "配置生成并校验通过（$CORE）"

# ---------- 服务 ----------
PANEL_PORT="$("$ROOT/bin/opensingbox" port 2>/dev/null || echo 3323)"

install_systemd() {
  cat > /etc/systemd/system/opensingbox.service <<EOF
[Unit]
Description=opensingbox core ($CORE)
Documentation=https://github.com/$OWNER/$REPO
After=network-online.target nss-lookup.target
Wants=network-online.target

[Service]
Type=simple
Environment=OPENSINGBOX_ROOT=$ROOT
# 由 opensingbox 自己按当前设置选内核（sing-box / mihomo）并拉起，切换内核不用改本文件
ExecStart=$ROOT/bin/opensingbox core run
Restart=on-failure
RestartSec=3
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
EOF
  cat > /etc/systemd/system/opensingbox-panel.service <<EOF
[Unit]
Description=opensingbox panel
Documentation=https://github.com/$OWNER/$REPO
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Environment=OPENSINGBOX_ROOT=$ROOT
ExecStart=$ROOT/bin/opensingbox panel
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable opensingbox.service opensingbox-panel.service >/dev/null 2>&1 || true
  systemctl restart opensingbox.service opensingbox-panel.service
}

install_openwrt() {
  cat > /etc/init.d/opensingbox <<EOF
#!/bin/sh /etc/rc.common
# opensingbox core ($CORE)，实际内核由设置决定
USE_PROCD=1
START=99
STOP=10

start_service() {
	procd_open_instance core
	procd_set_param command $ROOT/bin/opensingbox core run
	procd_set_param env OPENSINGBOX_ROOT=$ROOT
	procd_set_param respawn 3600 5 5
	procd_set_param stdout 1
	procd_set_param stderr 1
	procd_set_param limits core="unlimited"
	procd_set_param limits nofile="65535 65535"
	procd_close_instance
}

service_triggers() {
	procd_add_reload_trigger "network"
}
EOF
  cat > /etc/init.d/opensingbox-panel <<EOF
#!/bin/sh /etc/rc.common
# opensingbox panel
USE_PROCD=1
START=99
STOP=10

start_service() {
	procd_open_instance panel
	procd_set_param command $ROOT/bin/opensingbox panel
	procd_set_param env OPENSINGBOX_ROOT=$ROOT
	procd_set_param respawn 3600 5 5
	procd_set_param stdout 1
	procd_set_param stderr 1
	procd_close_instance
}
EOF
  chmod 755 /etc/init.d/opensingbox /etc/init.d/opensingbox-panel
  /etc/init.d/opensingbox enable >/dev/null 2>&1 || true
  /etc/init.d/opensingbox-panel enable >/dev/null 2>&1 || true
  /etc/init.d/opensingbox restart
  /etc/init.d/opensingbox-panel restart
}

if [ "$NO_SERVICE" = "1" ]; then
  warn "按参数跳过服务安装（文件已铺好，可用 $ROOT/bin/opensingbox panel 手动起面板）"
elif [ "$INIT" = "systemd" ]; then
  install_systemd
  log "已安装并启动 systemd 服务：opensingbox / opensingbox-panel"
else
  install_openwrt
  log "已安装并启动 procd 服务：opensingbox / opensingbox-panel"
fi

# ---------- 结束提示 ----------
LANIP="$(ip route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\) .*/\1/p' | head -1)"
[ -n "${LANIP:-}" ] || LANIP="<本机地址>"
HAVE_MH=0
[ -x "$ROOT/bin/mihomo" ] && HAVE_MH=1
cat <<EOF

opensingbox $VERSION 安装完成

  面板地址 : http://$LANIP:$PANEL_PORT
  首次打开 : 设置面板密码（至少 6 位）
  当前内核 : $CORE
  切换内核 : opensingbox core use mihomo（两个内核都支持 naive，按实测能力自动判定）
  命令行   : opensingbox status / port / sub <订阅链接> / core restart
  内核日志 : $ROOT/logs/core.log

提醒：面板是 HTTP 且以 root 运行，不要直接把面板端口暴露到公网；
需要远程访问请走 VPN 或 SSH 隧道。
EOF
if [ "$HAVE_MH" = "0" ]; then
  warn "这次没装成 mihomo，面板里切到 mihomo 会报「没有安装」；重跑一次脚本即可补装"
fi
