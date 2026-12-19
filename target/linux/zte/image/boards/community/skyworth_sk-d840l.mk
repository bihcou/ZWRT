# SPDX-License-Identifier: GPL-2.0-only
#
# Skyworth SK-D840L (China Telecom non-Wi-Fi 10G PON ONU, HW 133s, vid=2/TDY09):
# ZX279133, 512 MiB DDR, 256 MiB SPI-NAND (Winbond, JEDEC ef aa 22), 1x 2.5G
# RTL8226/RTL8221B (C45 @ MDIO1 PHY5, stock `uni-phy` ... 0x5 0x1c 0x2) + 3x 1G
# + dual USB. Same TDY09 V1.0 shell as the SK-D849N CU, so the 22 MiB raw FIT
# `kernel` slot (kernel0+kernel1+usercfg merged) and the 224 MiB dynamic UBI
# (rootfs0/1+awifi+framework0/1+apps merged) are reused verbatim; `others`,
# `wlan` and `parameter tags` stay at their stock offsets for region code, MAC,
# sismac and BOSA calibration (zte-pon-calibrate reads them read-only).
# No Wi-Fi radio (`wifi=nowifi`): PCIe0/1 and WOE stay disabled in the DTS.

define Device/skyworth_sk-d840l
  $(Device/zte-xgpon-onu-nand-ubi)
  DEVICE_VENDOR := Skyworth
  DEVICE_MODEL := SK-D840L
  DEVICE_DTS := zx279133-skyworth-sk-d840l
  KERNEL_SIZE := 22528k
  # fw_printenv lets the running system dump/verify the stock U-Boot env at
  # boot+0x180000 (read-only here: `u-boot` stays RO in the DTS).
  DEVICE_PACKAGES += uboot-envtools
  SUPPORTED_DEVICES += skyworth,sk-d840l
endef
TARGET_DEVICES += skyworth_sk-d840l
