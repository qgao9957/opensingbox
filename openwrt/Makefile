# opensingbox 的 OpenWrt 软件包定义（opkg/ipk 与 apk 共用一套）
#
# 用法（在 OpenWrt SDK 或 buildroot 里）：
#   cp -r openwrt $(SDK)/package/opensingbox
#   cd $(SDK)
#   make package/opensingbox/compile V=s OPENSINGBOX_BIN=/路径/opensingbox-linux-amd64
#
# 产出的包名与扩展名由 SDK 版本决定：
#   23.05 / 24.10（opkg）→ bin/packages/<arch>/base/opensingbox_<ver>_<arch>.ipk
#   25.12 及以后（apk）→ bin/packages/<arch>/base/opensingbox-<ver>-r1.apk
#
# 包内只放面板二进制（约 10MB）+ init 脚本 + 默认配置；
# sing-box / mihomo 内核（合计数百 MB）和前端不进包，装完由
# /etc/init.d/opensingbox 后台执行 `opensingbox fetch-core` 拉取。

include $(TOPDIR)/rules.mk

PKG_NAME:=opensingbox
PKG_VERSION:=0.1.0
PKG_RELEASE:=1

PKG_LICENSE:=MIT
PKG_MAINTAINER:=qgao9957
PKG_BUILD_PARALLEL:=1

include $(INCLUDE_DIR)/package.mk

# 本包不下载源码，二进制由 OPENSINGBOX_BIN 传入
PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
OPENSINGBOX_BIN?=

define Package/opensingbox
  SECTION:=net
  CATEGORY:=Network
  SUBMENU:=Web Servers/Proxies
  TITLE:=sing-box / mihomo dual-core proxy panel
  URL:=https://github.com/qgao9957/opensingbox
  DEPENDS:=+ca-bundle +kmod-tun +ip-full +nftables +tc +kmod-ifb +kmod-sched-core
endef

define Package/opensingbox/description
 OpenSingBox is a router-side all-in-one proxy panel built on sing-box and
 mihomo. It ships a web panel on port 3323, dual selectable cores, merged
 remote subscriptions with a public subscribe endpoint, rule/global/direct
 proxy modes, domain/IP/process allow-deny lists, and per-IP rate limiting.
 The proxy cores are downloaded after installation by `opensingbox fetch-core`.
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
endef

define Build/Compile
endef

define Package/opensingbox/conffiles
/etc/config/opensingbox
endef

define Package/opensingbox/install
	$(INSTALL_DIR) $(1)/opt/opensingbox/bin
	@if [ -z "$(OPENSINGBOX_BIN)" ]; then \
		echo "ERROR: 必须用 OPENSINGBOX_BIN=/路径/opensingbox-linux-<arch> 指定预编译二进制"; \
		exit 1; \
	fi
	$(INSTALL_BIN) $(OPENSINGBOX_BIN) $(1)/opt/opensingbox/bin/opensingbox
	$(INSTALL_DIR) $(1)/usr/bin
	$(LN) /opt/opensingbox/bin/opensingbox $(1)/usr/bin/opensingbox
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/opensingbox.init $(1)/etc/init.d/opensingbox
	$(INSTALL_BIN) ./files/opensingbox-panel.init $(1)/etc/init.d/opensingbox-panel
	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_DATA) ./files/opensingbox.config $(1)/etc/config/opensingbox
	$(INSTALL_DIR) $(1)/etc/uci-defaults
	$(INSTALL_BIN) ./files/opensingbox.uci-defaults $(1)/etc/uci-defaults/90-opensingbox
	$(INSTALL_DIR) $(1)/usr/share/opensingbox
	$(INSTALL_BIN) ./files/fetch-core.sh $(1)/usr/share/opensingbox/fetch-core.sh
endef

define Package/opensingbox/postinst
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] || {
	[ -x /etc/uci-defaults/90-opensingbox ] && /etc/uci-defaults/90-opensingbox || true
}
exit 0
endef

define Package/opensingbox/prerm
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] || {
	/etc/init.d/opensingbox stop 2>/dev/null
	/etc/init.d/opensingbox-panel stop 2>/dev/null
	/etc/init.d/opensingbox disable 2>/dev/null
	/etc/init.d/opensingbox-panel disable 2>/dev/null
}
exit 0
endef

define Package/opensingbox/postrm
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] || {
	rm -f /etc/rc.d/S*opensingbox /etc/rc.d/K*opensingbox 2>/dev/null
}
exit 0
endef

$(eval $(call BuildPackage,opensingbox))
