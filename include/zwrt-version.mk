# Copyright (C) 2026 bihcou
#
# ZWRT local-only version stamp. This file only exists in this fork and is
# never pushed upstream. Its single hook is one "-include" line in
# include/version.mk, placed just before VERSION_SED_SCRIPT so the stamped
# value is what the sed script expands.
#
# What it does: when the caller did not set CONFIG_VERSION_CODE explicitly,
# the firmware description (LuCI status page, /etc/openwrt_release,
# /etc/os-release, console banner) carries the date the image was built - in
# local time - instead of the automatic git revision.
# Example: "ZWRT 25.12-SNAPSHOT 2027-01-02".
#
# Why the CONFIG_VERSION_CODE test instead of a plain "is VERSION_CODE empty"
# test: include/version.mk already does
#     VERSION_CODE:=$(if $(VERSION_CODE),$(VERSION_CODE),$(REVISION))
# so by the time this file is included VERSION_CODE is never empty and the
# previous implementation silently kept the revision (the flashed image showed
# the git revision, not the date). Testing CONFIG_VERSION_CODE keeps the
# explicit override working while letting the date win in the default case.
#
# The git revision remains available as DISTRIB_REVISION (%R) and in
# /etc/openwrt_version, and image file names are unaffected.
#
# Override / disable:
#   make CONFIG_VERSION_CODE=my-build ...   # explicit code wins, no date
#   or delete the -include line in include/version.mk to restore stock
#   behaviour (description falls back to the git revision).

BUILD_DATE:=$(shell TZ=Asia/Shanghai date +%Y-%m-%d)

VERSION_CODE:=$(if $(call qstrip,$(CONFIG_VERSION_CODE)),$(VERSION_CODE),$(BUILD_DATE))
