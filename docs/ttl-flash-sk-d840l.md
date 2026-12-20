# Skyworth SK-D840L（中国电信）TTL 刷机教程【测试 / 未实机验证】

- **适用机型**：Skyworth SK-D840L（中国电信，`vid=2` / `TDY09 V1.0`，`wifi=nowifi`）— **测试 / 未实机验证**
- **Target Profile**：`skyworth_sk-d840l`
- **硬件规格**：`ZX279133`（`133s`，双核 A53）、512 MiB DDR、256 MiB SPI-NAND（Winbond，`ef aa 22`）、10G XG-PON/10G-EPON（`GN28L97` BOSA @ I2C0）+ 1× 2.5G (`RTL8226`/`RTL8221B` @ MDIO1 PHY5) + 3× 1G + 双 USB，**无 Wi-Fi**
- **引导特点**：与同外壳 `SK-D849N CU` 一致 —— **`nand-ubi` 方案**（`22 MiB kernel @ 0x00200000` + `224 MiB ubi @ 0x02000000`，裸 FIT `config-1`），**首次刷机须先通过内存版完成备份与正式包升级，最后在重启进入 U-Boot 时修改并保存 `mtdparts` 与 `bootcmd`**

---

## 一、所需固件文件

| 用途 | 文件名 |
| :--- | :--- |
| **1. 内存引导包**（放进 TFTP 目录） | `zwrt-zte-zx279133-skyworth_sk-d840l-initramfs.itb` |
| **2. 正式持久化包**（在内存版中刷入） | `zwrt-zte-zx279133-skyworth_sk-d840l-squashfs-sysupgrade.bin` |

> [!CAUTION]
> **特殊“夹层”分区结构警告（严禁套用其他机型偏移）！**
> 本机型保留原厂分区位置：`kernel` 位于 `0x00200000`（`22 MiB`），而 **`others`(`0x01800000`)、`wlan`(`0x01900000`)、`parameter tags`(`0x01d00000`) 三个关键校准/参数分区夹在 `0x01800000..0x02000000` 之间**，`ubi` 从 `0x02000000` 开始。
> 切勿套用 F7005MV3 / G7615AV5 / SK-D840N 的分区命令，否则将直接擦毁夹在中间的 `wlan` 与 `parameter tags` 校准数据（本机的区域码、MAC、SN、SISMAC 与 BOSA 光校准都在这两块里）。

---

## 二、硬件连接与网络准备

1. **TTL 串口接线**：`3.3V` USB-TTL（**严禁接 `VCC`**），参数 **`115200 8N1`**，流控 `None`。
2. **电脑静态 IP 与 TFTP**：网线直连光猫网口（2.5G 口或任一 LAN 口均可），电脑设为静态 IP `192.168.1.10/24`（网关 `192.168.1.1`），启动 TFTP 服务端并放行 UDP 69 端口。
3. **原厂 web 控制台**：`http://192.168.1.1:8080`（本机 SVN 上 `hidden_version_switch.html` 返回 404，工程页开 telnet 的老办法在这版固件上不可用；原厂 telnet 23 默认已开，可先用它做只读备份）。

---

## 三、TTL + TFTP 刷机步骤（先内存升级，后改 U-Boot 环境变量）

### 第 1 步：中断进入 U-Boot 并留档原厂环境（暂不修改 `env`）

通电瞬间连续快速按 **回车 / 空格 / `Ctrl+C`** 进入 U-Boot 命令行，先留档原厂环境与分区表（**此处切勿修改或执行 `saveenv`**）：

```text
printenv
mtd list
```

同时确认本机原厂 `kernel` 槽位头部（本机出厂镜像为 `5c 55 54 25` 签名包装，非裸 FIT）：

```text
nand read 0x88000000 0x200000 0x100
md.b 0x88000000 0x40
```

### 第 2 步：不改环境变量，先 TFTP 加载并启动内存版固件

*(此处临时设置仅对当次引导生效，**切勿执行 `saveenv`**；`setenv initrd_high 0x8f800000` 可避免 ramdisk 与 512M 内存高端的 `secmon`/NPU 保留区碰撞。若内存版网口异常，直接断电重启即可无损回到原厂系统。)*

```text
setenv ipaddr 192.168.1.1
setenv serverip 192.168.1.10
setenv initrd_high 0x8f800000
ping 192.168.1.10
tftpboot 0x88000000 zwrt-zte-zx279133-skyworth_sk-d840l-initramfs.itb
bootm 0x88000000#config-1
```

> `setenv bootargs` 可选：本树内核为 `CONFIG_CMDLINE_FORCE=y`（内置 `console=ttyAMA0,115200n8 rootfstype=squashfs ro rootwait`），U-Boot 传入的 `bootargs`（包括原厂那条 `root=/dev/mtdblock8`）会被忽略；内存版由 FIT 的 `/chosen/linux,initrd-start` 判断为 initrd 启动，不会去挂载/格式化 UBI。

> [!IMPORTANT]
> **若 `bootm` 报 `Bad Magic Number` / 验签失败**：说明本机 `zxboot` 对 `kernel` 槽位仍强制验签（本机出厂 `kernel0` 头部 `5c 55 54 25` 是签名包装；同外壳的 D849N-CU 能启动裸 FIT，两者并不等同）。此时**先不要写任何分区**，改用两条备选路线：① 换入 [huxiangjs/ZX279133-Bootloader](https://github.com/huxiangjs/ZX279133-Bootloader)（配套 BL31 使能 CCI-400 S2 snoop），并把 DTS 改成 `kernel` + `dtb` + `ubi` 独立布局；② 给 FIT 补 `0x99999999` 头（仓库已内置 `Build/zte-onu-kernel-slot`）后再写槽。**两种情况下 `u-boot` 分区都未被改动，TTL 均可救回。**

### 第 3 步：在内存版中备份只读分区并刷入正式固件

先核对分区（编号**以本机 `cat /proc/mtd` 为准**）。内存版是按 FIT 里的 DTS 分区启动的，此时编号为 `mtd0 u-boot` … `mtd5 ubi`（**没有** `whole` 设备）；把 `u-boot`、`others`、`wlan`、`parameter tags` 四个只读分区各备份一份到 U 盘 / `/tmp`：

```bash
cat /proc/mtd
for p in u-boot others wlan "parameter tags"; do
  n=$(awk -v l="$p" '$0 ~ "\""l"\"" {gsub("mtd","",$1); print $1}' /proc/mtd)
  [ -n "$n" ] && nanddump -f /tmp/mtd${n}-$(echo "$p" | tr ' ' '_').bin /dev/mtd$n
done
```

再把 `squashfs-sysupgrade.bin` 传至 `/tmp/`，格式化 `ubi` 对应分区（**只允许操作 `ubi` 那一个 MTD**；内存版下是 **`mtd5`**，第 4 步改完 `mtdparts` 后会变成 `mtd6`）：

```bash
ubidetach -m 5 2>/dev/null || true
ubiformat /dev/mtd5 -y
sysupgrade -n /tmp/zwrt-zte-zx279133-skyworth_sk-d840l-squashfs-sysupgrade.bin
```

### 第 4 步：升级重启时中断进入 U-Boot，修改并保存环境变量

`sysupgrade` 刷写完成后会自动触发重启；**在重启瞬间立即连按回车 / 空格 / `Ctrl+C` 打断进入 U-Boot**，按本机型 DTS 物理偏移设置 `mtdparts` 与 `bootcmd` 并保存（完整避开中间 `0x01800000..0x02000000` 校准夹层）：

```text
setenv mtdparts 'mtdparts=spi-nand0:256m@0x0(whole flash),2m@0x0(u-boot),22m@0x200000(kernel),1m@0x1800000(others),4m@0x1900000(wlan),3m@0x1d00000(parameter tags),224m@0x2000000(ubi)'
setenv bootcmd 'mtd read kernel 0x88000000; bootm 0x88000000#config-1'
mtd list
saveenv
reset
```

*(等价裸片偏移写法：`setenv bootcmd 'mtd read spi-nand0 0x88000000 0x200000 0x1600000; bootm 0x88000000#config-1'`；请以 `mtd list` 实际显示的设备名 `spi-nand0` 为准。)*

执行 `reset` 后由新 `bootcmd` 引导正式系统；后续升级直接在 LuCI 上传 `squashfs-sysupgrade.bin` 即可。

> **首次启动后光口默认不发光**：`/etc/config/pon` 默认 `enabled='0'`，`npu-pon` 以 `disable_tx=1` 加载（激光关断）。测光口先在 LuCI 的 PON 页面启用，或串口执行 `uci set pon.main.enabled='1'; uci commit pon; /etc/init.d/zte-pond restart`（或重启）。

> [!NOTE]
> 本机型尚处于【测试 / 未实机验证】阶段：若实机 U-Boot 存在类似 G7615 的 `bootcmd` 自愈重置逻辑，请在重启后通过 `printenv` 复核 `bootcmd` 是否生效。

---

## 四、DTS 分区布局与防变砖红线

同一块闪存有两套编号，**按你当时所处的状态看**：

| 分区名 | 起始偏移 | 大小 | 内存版（DTS 顺序） | 改完 `mtdparts` 后 | 属性与说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `u-boot` | `0x00000000` | `2 MiB` | `mtd0` | `mtd1` | **RO，严禁擦除** |
| `parameter tags` | `0x01d00000` | `3 MiB` | `mtd1` | `mtd5` | **RO，严禁擦除**（区域码 / MAC / SN / SISMAC / BOSA 光校准） |
| `kernel` | `0x00200000` | `22 MiB` | `mtd2` | `mtd2` | 可写，裸 FIT `config-1`（`kernel0`+`kernel1`+`usercfg` 合并） |
| `others` | `0x01800000` | `1 MiB` | `mtd3` | `mtd3` | **RO，严禁擦除**（夹在 `kernel` 与 `ubi` 之间） |
| `wlan` | `0x01900000` | `4 MiB` | `mtd4` | `mtd4` | **RO，严禁擦除**（本机无射频，仍含出厂数据，保持原样） |
| `ubi` | `0x02000000` | `224 MiB` | `mtd5` | `mtd6` | 可写，动态 `linux,ubi`（`rootfs` + `rootfs_data`，覆盖原厂 `rootfs0/1`+`awifi`+`framework0/1`+`apps`） |
| `whole flash` | `0x00000000` | `256 MiB` | 不存在 | `mtd0` | `mtdparts` 首项，仅用于整体访问 |

> 两套编号的差异只来自“是否声明 `whole` 与声明顺序”：DTS 按 `u-boot → parameter tags → kernel → others → wlan → ubi` 声明（与原厂注册顺序一致，`/dev/mtdN` 由节点顺序决定），`mtdparts` 字符串则按物理地址排列并在最前面加了 `whole`。

---

## 五、本机原厂实测真值（用于复核，勿外泄）

| 项目 | 值 |
| :--- | :--- |
| 原厂固件 | `SVN301187`，`U-Boot V1.0.1 20240529173313`，`Linux 4.19.136+ aarch64` |
| vid / 板号 | `board_info_id = <0x2>`、`board_info_name = "TDY09","V1.0"`、`outerphy_desc_name = "phy_RTL8226"` |
| 内存 | 512 MiB @ `0x80000000`；DTS 保留 `secmon_reserved`（`0x9ff70000`，0.56 MiB）——**只为与本仓库其他 ZX279133 机型保持一致**。本机 cmdline 是 `console=ttyAMA0,115200n8 root=/dev/mtdblock8 rootfstype=squashfs ... UpModeInfo=0x00010010 regioncode=0xd4`，**不含 `patch=9ff70000`**，原厂 DTB 也无该节点；不用即无副作用 |
| 闪存 | 256 MiB SPI-NAND（JEDEC `ef aa 22`，128 KiB 擦除块 / 2 KiB 页）；原厂 `spi-max-frequency = <0x632EA00>` = **104 MHz**（本 DTS 沿用全仓库的 50 MHz，稳妥优先） |
| 原厂分区 | `boot 2M@0`、`kernel0 6M@0x200000`、`kernel1 6M@0x800000`、`usercfg 10M@0xe00000`、`others 1M@0x1800000`、`wlan 4M@0x1900000`、`parameter tags 3M@0x1d00000`、`rootfs0 46M@0x2000000`、`rootfs1 46M@0x4e00000`、`awifi 4M@0x7c00000`、`framework0 16M@0x8000000`、`framework1 16M@0x9000000`、`apps 96M@0xa000000` |
| 2.5G | `RTL8226/RTL8221B` C45 @ **MDIO1 PHY5**（原厂 `uni-phy = <0xa 0xb 0xc 0xd 0x5 0x1c 0x2>`、`mdio_8226_id=<0x1>`），架构 A：`&nppt` 直连 → `lan1` |
| 1G | 内部 GE PHY `0xb..0xd` @ MDIO0 → `lan2..lan4` |
| 光口 | `GN28L97`（原厂 `optical_info_vendor="GN28L97"`）@ `&pon_i2c`（`gpio0.7/0.8`）；**`opsd = gpio2.1` 高有效**（原厂 `opsd-gpio = <0x15 0x1 0x0>`，与 D849N-CU 相反）；原厂 DTB **无 `txp` 属性**（p2-2 只做 `pon_ben`、p2-3 做 `pon_txsd`），DTS 据此不带 `txp-gpios` |
| 按键 | `reset = gpio0.0`、`wps = gpio1.7`、`wlan = gpio1.6`（无射频，DTS 未绑定） |
| 面板灯 | `PWR gpio0.10`(默认亮)、`PON gpio3.15`、`LOS gpio0.9`、`NET gpio1.8`、`LAN1 = RTL8226 LED0`、`LAN2..4 gpio4.3..4.5`、`WLAN gpio4.1`(本外壳无此窗，未绑定)、"USB"窗口 `gpio0.13`、"电话"窗口 `gpio2.3` |
| 原厂服务 | web `192.168.1.1:8080`、telnet 23、22 dropbear、443、21 vsftpd；7547 关 |

---

## 六、已知差异与待实机确认项

1. **`opsd` 极性**：本机原厂 DTB 是 `gpio2.1` **高有效**（`opsd-gpio` flag 0），与 D849N-CU 的低有效相反；若光口不上电 / 常发光，先查这一项。
2. **`txp` 已从 DTS 删除**：原厂 DTB 没有 `txp` 属性，且 `p2-2` 被 `pon_ben` 功能复用（`pinctrl-0 = <&pon_ben_pins>`）；驱动里 `txp` 是 optional，因此先不带它起，只有在实机证明激光器时序需要时才加回。

3. **2.5G PHY 地址固定 5**（MDIO1），不要照抄 G7615AV5 的 `@1`。
4. **无 Wi-Fi**：`&pcie0/1`、`&msi0/1`、`&woe` 全部 `disabled`，也不预留原厂的 32 MiB `woe-ddr`，让 `ZFP` 槽位保持 IDLE。
5. **LED 表**：`gpio4.1`（WLAN 窗）本外壳无射频、不绑；`gpio4.2`、`gpio1.5` 未绑。`gpio0.13` → "USB"窗口、`gpio2.3` → "电话"窗口的映射来自同外壳 D849N-CU 的面板实测（原厂名字表写的是 `usb1=gpio2.3` / `phone1=gpio1.5` / `wps=gpio0.13`），**本机面板尚未肉眼确认**：插 U 盘看灯，不准就 `echo 1 > /sys/class/leds/*/brightness` 逐个试。
6. **闪存频率**：本 DTS 用 50 MHz（原厂 104 MHz）。若实测读写稳定想提速，把 `&spifc` 与 `flash@0` 两处 `spi-max-frequency` 改成 `<104000000>`。

---

## 七、光口校准备份（刷机前必看）

本机 `/usercfg`（原厂 `mtd5`，10 MiB）里存着光模块校准的备份，**会被 `kernel` 槽合并擦掉**：

```
/usercfg/userconfig/GN28L95_datas_backup/UX3361.ini        25,199 B
/usercfg/userconfig/GN28L95_datas_backup/BOB_CHIP_SELECT   "current : 2"
/usercfg/userconfig/GN28L95_datas_backup/userconfig_md5sum.txt
```

`/wlan`（`mtd7`，4 MiB）里是同一份表的主副本（`GN28L95_datas/UX3361.ini` + `wlan_md5sum.txt` + `age.txt`），
两份 `UX3361.ini` 的 MD5 都是 `4c9faf30f3726d53e348b21e915311a4`，与原厂两个自校验文件一致。

刷机影响：

| 分区 | 刷 ZWRT 后 | 校准数据 |
| :--- | :--- | :--- |
| `kernel` 22 MiB（含原 `usercfg`） | **整段被擦** | `GN28L95_datas_backup` 消失（PC 备份里有） |
| `wlan` 4 MiB | 不动（RO） | 主副本保留 |
| `parameter tags` 3 MiB | 不动（RO） | MAC/SN/LOID 保留 |

已单独整理的光校准包：`P:\SK-D840\backup\optical-calib\`（`wlan/`、`usercfg/`、`tagparam/` 解包 + `raw/` 三个分区镜像 + `MD5SUMS.txt` + `README.md`）。恢复命令见该目录 README。

---

## 八、回退到原厂

`u-boot`、`others`、`wlan`、`parameter tags` 在本 DTS 中全部 `read-only`，正常刷机不会触碰，理论上只需把 `kernel` 槽与 `ubi` 写回原厂备份即可。若需彻底回退：TTL 进 U-Boot，按原厂偏移分段写回 `kernel0`/`kernel1`/`usercfg`（`0x200000` / `0x800000` / `0xe00000`），再擦除 `0x2000000..0x10000000` 写回原厂 `rootfs`/`apps` 镜像，最后 `setenv mtdparts` 还原原厂字符串并 `saveenv`。
