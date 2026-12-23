# SPDX-License-Identifier: GPL-2.0-only
#
# ZTE ZXSLC SR7410 (问天 BE7200 Pro+) — INITIAL SKELETON
#
# ZX279133 (dual Cortex-A53), 1 GiB DDR4, 256 MiB SPI-NAND (dual-slot +
# b_header), 2x RTL8221B 2.5G direct PHY + 3x 1G, 2x QCN6224 Wi-Fi 7.
#
# This first-stage profile emits ONLY the initramfs.itb for TFTP/RAM boot
# (see docs/flashing/ttl-flash-sr7420.md for the procedure).  No sysupgrade
# image is produced until sr7410-mkfw.py is adapted to the SR7410 B-slot
# header layout and verified on real hardware.
#
# TODO before finalizing:
#   - Remove kmod-zte-rtl8372n if not needed (pulled in by COMMON_PACKAGES;
#     harmless without a DT switch node, but unnecessary on this board).
#   - Add the correct LED/button and 2.5G PHY once probed on real hardware.

define Device/zte_zxslc-sr7410
  DEVICE_VENDOR := ZTE
  DEVICE_MODEL := ZXSLC SR7410
  DEVICE_DTS := zx279133-zte-sr7410
  SUPPORTED_DEVICES := zte,zx279133-sr7410
  DEVICE_PACKAGES := $(ZTE_SR1010_COMMON_PACKAGES) \
	zte-sr1010-shared-overlay uboot-envtools \
	kmod-ath12k ath12k-firmware-qcn9274 wpad-openssl \
	$(ZTE_WIFI_MESH_PACKAGES)
  IMAGES :=
endef
TARGET_DEVICES += zte_zxslc-sr7410
