# SPDX-License-Identifier: GPL-2.0-only

FCM_PACKAGES := \
	fwxd \
	kmod-fwx \
	libfwx_common \
	luci-theme-fanchmwrt \
	luci-app-fwx-appfilter \
	luci-app-fwx-dashboard \
	luci-app-fwx-feature \
	luci-app-fwx-macfilter \
	luci-app-fwx-network \
	luci-app-fwx-record \
	luci-app-fwx-resources \
	luci-app-fwx-user \
	luci-app-fwx-dashboard-setting \
	luci-app-fwx-session-stat \
	luci-app-fwx-user-record \
	luci-app-fwx-system \
	luci-app-fwx-mac-blacklist \
	luci-app-fwx-record-whitelist \
	luci-app-fwx-wireless \
	luci-app-fwx-traffic-stat \
 	luci-app-fwx-qos \
    luci-app-fwx-topology \
    luci-app-fwx-urlfilter \
	luci-app-ddns \
	luci-app-upnp \
	luci-app-autoreboot \
	luci-app-wol \
	block-mount \
	coremark \
	kmod-tun \
	kmod-nf-nathelper \
	kmod-nf-nathelper-extra \
	kmod-ipt-raw \
	kmod-nf-conntrack-netlink \
	kmod-inet-diag \
	kmod-nft-tproxy \
	kmod-wireguard \
	kmod-fs-ksmbd \
	luci-app-uhttpd \
	kmod-usb-storage \
	kmod-usb-core \
	kmod-fs-vfat \
	kmod-fs-ext4 \
	px5g-standalone \
	kmod-nft-socket \
	kmod-netlink-diag \
	ip-full

DEFAULT_PACKAGES += $(filter-out $(DEFAULT_PACKAGES),$(FCM_PACKAGES))
