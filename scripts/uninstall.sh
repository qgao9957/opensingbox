#!/bin/sh
# opensingbox 卸载脚本
#
#   curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/uninstall.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/qgao9957/opensingbox/main/scripts/uninstall.sh | sh -s -- --purge
set -eu

ROOT="${OPENSINGBOX_ROOT:-/opt/opensingbox}"
KEEP_DATA=1

while [ $# -gt 0 ]; do
  case "$1" in
    --purge) KEEP_DATA=0; shift ;;
    --keep-data) KEEP_DATA=1; shift ;;
    -h|--help)
      cat <<EOF
opensingbox 卸载脚本

  （默认）  停止服务、删除程序与前端，保留 $ROOT/data 里的订阅和设置
  --purge   连数据一起删掉
EOF
      exit 0 ;;
    *) printf '不认识的参数：%s\n' "$1" >&2; exit 2 ;;
  esac
done

log()  { printf '\033[32m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[!]\033[0m %s\n' "$*"; }

[ "$(id -u)" = "0" ] || { printf '请用 root 运行\n' >&2; exit 1; }

if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
  for s in opensingbox opensingbox-panel; do
    systemctl stop "$s.service" >/dev/null 2>&1 || true
    systemctl disable "$s.service" >/dev/null 2>&1 || true
  done
  rm -f /etc/systemd/system/opensingbox.service /etc/systemd/system/opensingbox-panel.service
  systemctl daemon-reload >/dev/null 2>&1 || true
  log "已移除 systemd 服务"
fi

for s in opensingbox opensingbox-panel; do
  if [ -x "/etc/init.d/$s" ]; then
    "/etc/init.d/$s" stop >/dev/null 2>&1 || true
    "/etc/init.d/$s" disable >/dev/null 2>&1 || true
    rm -f "/etc/init.d/$s"
  fi
done
log "已移除 init 服务（如果存在）"

rm -f /usr/local/bin/opensingbox

if [ "$KEEP_DATA" = "1" ]; then
  rm -rf "$ROOT/bin" "$ROOT/panel" "$ROOT/tmp" "$ROOT/logs"
  warn "程序已删除，数据保留在 $ROOT/data（订阅、设置、面板密码）"
  warn "要彻底删除：rm -rf $ROOT"
else
  rm -rf "$ROOT"
  log "已删除 $ROOT（含订阅与设置）"
fi

warn "如果之前把 TUN / nftables 规则写进了系统，重启一次网络或设备即可恢复干净状态"
log "卸载完成"
