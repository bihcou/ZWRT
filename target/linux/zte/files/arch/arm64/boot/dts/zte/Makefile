# SPDX-License-Identifier: GPL-2.0-only
# The SR7410 skeleton has not been hardware-verified and currently inherits only
# zx279133.dtsi, so its direct_ge_ports override cannot resolve in the kernel
# wildcard DTB build. Keep it out until its PHY/LED/button wiring is validated.
unverified-dts := zx279133-zte-sr7410.dts
dtb-y += $(patsubst $(src)/%.dts,%.dtb,$(filter-out $(src)/$(unverified-dts),$(wildcard $(src)/*.dts)))
