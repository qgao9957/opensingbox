#!/bin/sh
# 后台下载 sing-box / mihomo 内核，下载完自动把内核服务拉起来。
# 由 /etc/init.d/opensingbox 在「内核缺失」时调用，也可手动执行：
#   /usr/share/opensingbox/fetch-core.sh /opt/opensingbox sing-box
#
# 日志：/var/log/opensingbox-fetch.log

ROOT="${1:-/opt/opensingbox}"
CORE="${2:-sing-box}"
LOG=/var/log/opensingbox-fetch.log

# 脱离 procd 的进程组，免得服务重启时把下载进程一起杀掉
if [ -z "$OPENSINGBOX_FETCH_DETACHED" ] && command -v setsid >/dev/null 2>&1; then
	OPENSINGBOX_FETCH_DETACHED=1 setsid "$0" "$@" </dev/null >/dev/null 2>&1 &
	exit 0
fi

export OPENSINGBOX_ROOT="$ROOT"
export OPENSINGBOX_INIT=openwrt

# 已经有别的下载在跑就不重复起
LOCK=/var/lock/opensingbox-fetch.lock
if ! mkdir "$LOCK" 2>/dev/null; then
	echo "--- $(date) 已有下载任务在跑，跳过" >>"$LOG"
	exit 0
fi
trap 'rmdir "$LOCK" 2>/dev/null' EXIT INT TERM

BIN="$ROOT/bin/opensingbox"
[ -x "$BIN" ] || {
	echo "--- $(date) 面板程序不存在：$BIN" >>"$LOG"
	exit 1
}

{
	echo ""
	echo "=== $(date) 开始下载内核：$CORE"
	"$BIN" fetch-core --core "$CORE"
} >>"$LOG" 2>&1

if [ $? -eq 0 ]; then
	echo "=== $(date) 下载完成，重启内核服务" >>"$LOG"
	sleep 2
	/etc/init.d/opensingbox restart >>"$LOG" 2>&1
else
	echo "=== $(date) 下载失败，可重试：opensingbox fetch-core --force" >>"$LOG"
fi
