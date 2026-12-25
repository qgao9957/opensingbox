#!/bin/sh
# opensingbox 升级脚本：拉取最新的 install.sh 并执行，订阅、密码、设置都会保留。
#
#   curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/update.sh | sh
set -eu

OWNER="qgao9957"
REPO="opensingbox"
BRANCH="${OPENSINGBOX_BRANCH:-main}"
MIRROR="${OPENSINGBOX_MIRROR:-}"

log()  { printf '\033[32m==>\033[0m %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" = "0" ] || die "请用 root 运行"

RAW="https://raw.githubusercontent.com/$OWNER/$REPO/$BRANCH/scripts/install.sh"
TMP="$(mktemp /tmp/opensingbox-install.XXXXXX)"
trap 'rm -f "$TMP"' EXIT INT TERM

if command -v curl >/dev/null 2>&1; then
  FETCH() { curl -fsSL --connect-timeout 15 -m 300 "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
  FETCH() { wget -q -O "$2" "$1"; }
else
  die "没有 curl 也没有 wget"
fi

log "获取最新安装脚本"
if ! FETCH "$RAW" "$TMP"; then
  if [ -n "$MIRROR" ]; then
    log "直连失败，尝试镜像 $MIRROR"
    FETCH "${MIRROR%/}/$RAW" "$TMP" || die "脚本下载失败"
  else
    die "脚本下载失败，可以加环境变量 OPENSINGBOX_MIRROR=https://ghfast.top 重试"
  fi
fi

sh "$TMP" "$@"
log "升级完成（订阅、节点、面板密码均已保留）"
