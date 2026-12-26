# Copyright (C) 2026 bihcou
#
# ZWRT local-only version stamp.
#
# This file only exists in this fork and is never pushed upstream. Its single
# hook is one "-include" line in include/version.mk, placed at the end of the
# version-variable block (away from VERSION_NUMBER / VERSION_REPO, which
# ImmortalWrt bumps on every point release), so upstream syncs stay
# conflict-free in practice.
#
# What it does: when CONFIG_VERSION_CODE is empty, the firmware description
# (LuCI status page, /etc/openwrt_release, /etc/os-release, console banner)
# carries the date the image was built - in local time - instead of the git
# revision. Example: "ZWRT 25.12-SNAPSHOT 2026-12-26".
#
# The git revision is still available as DISTRIB_REVISION (%R), in
# /etc/openwrt_version and in the build log, and image file names are
# unaffected (they only use VERSION_CODE when CONFIG_VERSION_CODE_FILENAMES=y).
#
# Override / disable:
#   make CONFIG_VERSION_CODE=my-build ...   # explicit code wins, no date
#   or delete the -include line in include/version.mk to restore stock
#   behaviour (description falls back to the git revision).
#
# Note: this must be evaluated before VERSION_SED_SCRIPT (assigned with ":="
# further down in include/version.mk), which is why the hook sits there.

BUILD_DATE:=$(shell TZ=Asia/Shanghai date +%Y-%m-%d)

VERSION_CODE:=$(if $(VERSION_CODE),$(VERSION_CODE),$(BUILD_DATE))
