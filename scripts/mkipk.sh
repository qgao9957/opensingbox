#!/bin/sh
# 不装 OpenWrt SDK 也能打 .ipk（opkg 格式）：适合 23.05 / 24.10 及更早的固件。
#
# 用法：
#   scripts/mkipk.sh <面板二进制> [架构] [版本]
#   scripts/mkipk.sh dist/opensingbox-linux-amd64 x86_64 0.1.0
#
# 架构要写目标设备 `opkg print-architecture` 里的值，常见：
#   x86_64 / aarch64_generic / aarch64_cortex-a53 / arm_cortex-a7_neon-vfpv4
# 不确定就留空，脚本按二进制本身推断（amd64→x86_64，arm64→aarch64_generic）。
#
# 25.12 及以后的固件用 apk，不支持这种手打包，请走 OpenWrt SDK（见 openwrt/README.md）。

set -eu

BIN="${1:-}"
ARCH="${2:-}"
VER="${3:-0.1.0}"
# 依赖可用环境变量覆盖（留空则不带依赖，适合离线/精简系统）
DEPS="${OPENSINGBOX_DEPS-ca-bundle, kmod-tun, ip-full, nftables, tc, kmod-ifb, kmod-sched-core}"

[ -n "$BIN" ] && [ -f "$BIN" ] || {
	echo "用法：$0 <面板二进制> [架构] [版本]" >&2
	exit 1
}

SRC_DIR=$(cd "$(dirname "$0")/.." && pwd)
OUT_DIR="$SRC_DIR/dist"
mkdir -p "$OUT_DIR"

if [ -z "$ARCH" ]; then
	file "$BIN" | grep -qi 'x86-64' && ARCH=x86_64
	file "$BIN" | grep -qi 'aarch64' && ARCH=aarch64_generic
	ARCH="${ARCH:-x86_64}"
fi

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT INT TERM

# ---- 数据部分：装到目标系统的文件树 ----
D="$WORK/data"
mkdir -p "$D/opt/opensingbox/bin" "$D/usr/bin" "$D/etc/init.d" \
	"$D/etc/config" "$D/etc/uci-defaults" "$D/usr/share/opensingbox"

install -m 755 "$BIN" "$D/opt/opensingbox/bin/opensingbox"
ln -sf /opt/opensingbox/bin/opensingbox "$D/usr/bin/opensingbox"
install -m 755 "$SRC_DIR/openwrt/files/opensingbox.init" "$D/etc/init.d/opensingbox"
install -m 755 "$SRC_DIR/openwrt/files/opensingbox-panel.init" "$D/etc/init.d/opensingbox-panel"
install -m 644 "$SRC_DIR/openwrt/files/opensingbox.config" "$D/etc/config/opensingbox"
install -m 755 "$SRC_DIR/openwrt/files/opensingbox.uci-defaults" "$D/etc/uci-defaults/90-opensingbox"
install -m 755 "$SRC_DIR/openwrt/files/fetch-core.sh" "$D/usr/share/opensingbox/fetch-core.sh"

# ---- 控制部分：control + 生命周期脚本 ----
C="$WORK/control"
mkdir -p "$C"

if [ -n "$DEPS" ]; then DEPENDS_LINE="Depends: $DEPS"; else DEPENDS_LINE=""; fi

cat >"$C/control" <<EOF
Package: opensingbox
Version: $VER-1
$DEPENDS_LINE
Architecture: $ARCH
Maintainer: qgao9957
Section: net
Priority: optional
Homepage: https://github.com/qgao9957/opensingbox
Description: OpenSingBox 路由器端一体化代理面板（sing-box / mihomo 双内核）
 面板默认 3323 端口，支持双内核切换、订阅合并与对外订阅、
 规则/全局/直连三种代理模式、域名与 IP 黑白名单、按进程分流、
 按 IP 段限速。代理内核（sing-box / mihomo）不随包分发，
 安装后由 opensingbox fetch-core 下载。
EOF

# 依赖被清空时上面会留一个空行，control 段遇空行会提前结束，删掉
sed -i '/^$/d' "$C/control"

cat >"$C/postinst" <<'EOF'
#!/bin/sh
[ -n "$IPKG_INSTROOT" ] || { /etc/uci-defaults/90-opensingbox || true; }
exit 0
EOF

cat >"$C/prerm" <<'EOF'
#!/bin/sh
[ -n "$IPKG_INSTROOT" ] || {
	/etc/init.d/opensingbox stop 2>/dev/null
	/etc/init.d/opensingbox-panel stop 2>/dev/null
	/etc/init.d/opensingbox disable 2>/dev/null
	/etc/init.d/opensingbox-panel disable 2>/dev/null
}
exit 0
EOF

cat >"$C/postrm" <<'EOF'
#!/bin/sh
[ -n "$IPKG_INSTROOT" ] || {
	rm -f /etc/rc.d/S*opensingbox /etc/rc.d/K*opensingbox 2>/dev/null
}
exit 0
EOF

echo "/etc/config/opensingbox" >"$C/conffiles"
chmod 755 "$C/postinst" "$C/prerm" "$C/postrm"
chmod 644 "$C/control" "$C/conffiles"

# ---- 组装 ----
# 注意：OpenWrt 的 .ipk 是「外层 gzip 的 tar」，里面放 debian-binary +
# control.tar.gz + data.tar.gz。不是 Debian 那种 ar 归档——用 ar 打出来的包
# 装上会直接报 "Malformed package file"。
echo "2.0" >"$WORK/debian-binary"
chmod 644 "$WORK/debian-binary"

( cd "$C" && tar -czf "$WORK/control.tar.gz" ./control ./postinst ./prerm ./postrm ./conffiles )
( cd "$D" && tar -czf "$WORK/data.tar.gz" ./* )

NAME="opensingbox_${VER}-1_${ARCH}.ipk"
( cd "$WORK" && tar -czf "$OUT_DIR/$NAME" ./debian-binary ./data.tar.gz ./control.tar.gz )

echo "生成：$OUT_DIR/$NAME"
echo "大小：$(du -h "$OUT_DIR/$NAME" | cut -f1)"
echo ""
echo "设备上安装：opkg install $(basename "$NAME")"
echo "装完访问：http://<路由器IP>:3323 （首次进内核下载约 1-2 分钟，看 /var/log/opensingbox-fetch.log）"
