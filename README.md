# HaizhuClaudeVM (`v1.0.10bate`)

<p align="center">
  <strong>基于 <a href="https://github.com/Lee-xeo/Claude-Cage">Claude-Cage</a> 深度定制的多国纯净版虚拟机沙盒 · 指纹隔离魔盒 · SSH 服务器 Claude 一致性审计与一键修复平台</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Version-1.0.10bate-d97757?style=flat-square" alt="version" />
  <img src="https://img.shields.io/badge/Host%20%26%20Guest-Linux%20%7C%20Windows%20%7C%20macOS-0ea5e9?style=flat-square" alt="platforms" />
  <img src="https://img.shields.io/badge/Network-Zero--Leak%20Fail--Closed-10b981?style=flat-square" alt="network" />
  <img src="https://img.shields.io/badge/License-MIT-64748b?style=flat-square" alt="license" />
</p>

---

## 零、全平台客户端下载（Windows / macOS / Linux）

前往 **[GitHub Releases (`v1.0.10bate`)](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/tag/v1.0.10bate)** 直接下载对应系统的开箱即用安装包：

| 平台 | 架构 / 类型 | 安装包下载 | 包含组件与使用方式 |
| :--- | :--- | :--- | :--- |
| **Windows 10 / 11** | **x64 安装向导（推荐）** | [`HaizhuClaudeVM-1.0.10bate-windows-x64-setup.exe`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-windows-x64-setup.exe) | 内置原生 WebView2 桌面端、QEMU x86_64 运行时 + UEFI 固件、Mihomo 核心、OpenSSH 与 ConPTY，双击向导安装 |
| **Windows 10 / 11** | x64 免安装便携版 | [`HaizhuClaudeVM-1.0.10bate-windows-x64-portable.zip`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-windows-x64-portable.zip) | 解压后直接双击 `HaizhuClaudeVM.exe`（或 `Cage.exe`）启动完整桌面端 |
| **Windows 11 ARM** | ARM64 原生桌面便携版 | [`HaizhuClaudeVM-1.0.10bate-windows-arm64.zip`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-windows-arm64.zip) | 适配 Windows on ARM（骁龙 X 系列）原生 GUI 与后台服务 |
| **macOS 14+** | **Apple Silicon (M1~M4) DMG** | [`HaizhuClaudeVM-1.0.10bate-macos-arm64.dmg`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-macos-arm64.dmg) | 原生 Swift Cocoa/WebKit 桌面端 + Apple `Virtualization.framework` + Mihomo，拖入 `Applications` 即可（附 [`.app.zip`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-macos-arm64-app.zip)） |
| **macOS 14+** | **Intel Mac (x86_64) DMG** | [`HaizhuClaudeVM-1.0.10bate-macos-x64.dmg`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-macos-x64.dmg) | Intel 芯片 Mac 原生桌面端 DMG 镜像安装包（附 [`.app.zip`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-macos-x64-app.zip)） |
| **Linux (Ubuntu/Debian)** | **x86_64 桌面安装包 (`.deb`)** | [`HaizhuClaudeVM-1.0.10bate-linux-amd64.deb`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-linux-amd64.deb) | `sudo apt install ./HaizhuClaudeVM-1.0.10bate-linux-amd64.deb`，含 GTK3/WebKit2GTK 原生桌面端 `cage-desktop` 与 `haizhu-vm` CLI |
| **Linux 通用** | x86_64 / ARM64 便携包 | [`linux-amd64.tar.gz`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-linux-amd64.tar.gz) · [`linux-arm64.tar.gz`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/HaizhuClaudeVM-1.0.10bate-linux-arm64.tar.gz) | 解压后运行 `./start-desktop.sh` 启动桌面端，或 `./haizhu-vm workbench` 启动 Web 控制台 |

> **完整性校验**：所有安装包均附带 SHA-256 签名清单 [`SHA256SUMS.txt`](https://github.com/HaizhuAI/HaizhuClaudeVM/releases/download/v1.0.10bate/SHA256SUMS.txt)。macOS 首次启动如提示未公证，执行 `sudo xattr -rd com.apple.quarantine /Applications/HaizhuClaudeVM.app` 即可放行。

---

## 一、项目定位与核心能力

**HaizhuClaudeVM** 是在开源项目 **[Lee-xeo/Claude-Cage](https://github.com/Lee-xeo/Claude-Cage)** 轻量化零泄露虚拟机架构基础上，融合 **AdsPower 多环境指纹浏览器** 的独立环境矩阵思想与 **QEMU / Lima 跨平台虚拟化技术** 深度魔改定制而成的 **Claude 多账号隔离沙盒与远程服务器环境治理系统**（初始版本：`1.0.10bate`）。

相比原版仅锁定单一 `Debian 13` 客机环境，**HaizhuClaudeVM** 全面解锁并新增了以下五大核心能力：

1. **Linux + Windows 双栈宿主机与客机虚拟机沙盒**
   - **宿主机适配**：支持在 Linux（KVM 硬件加速 / 多核 TCG 软件虚拟化自动回退）、Windows（WHPX / WSL2 / QEMU）与 macOS（Apple Virtualization.framework / HVF）上编译与运行。
   - **客机双栈沙盒**：不仅支持多发行版 Linux 云系统通过 `NoCloud` (`cidata.iso`) 秒级初始化，还完整支持 **Windows 11 24H2 / Windows 10 LTSC / Windows Server 2025** 多国语言纯净镜像，自动挂载 Fedora 官方签名 `virtio-win-0.1.271.iso` 驱动光盘并生成 `Autounattend.xml` (`OEMDRV`) 实现绕过 TPM/NRO、注入目标国家时区/输入法/系统代理与自动部署 Claude Code。

2. **全球各国纯净版系统镜像目录 & 自定义镜像源高速拉取器**
   - **内置官方纯净版 Linux 镜像库（均带 SHA256/SHA512 校验与多国镜像源）**：
     - `Debian 13 (Trixie)`、`Debian 12 (Bookworm)`、`Ubuntu 24.04 LTS`、`Ubuntu 22.04 LTS`、`Fedora 42 Cloud`、`Rocky Linux 9.5`、`Arch Linux Cloud`、`Alpine Linux 3.21 (~65MB 极速验证版)`。
     - 内置官方全球 CDN、美国（MIT/Kernel.org/OSUOSL）、德国（RWTH Aachen）、日本（JAIST）及国内高校（NJU/USTC）镜像源自动测速回退。
   - **内置多国语言纯净版 Windows 镜像矩阵**：
     - 覆盖 `en-US`（美式英语）、`en-GB`（英式英语）、`ja-JP`（日语）、`ko-KR`（韩语）、`zh-TW`（繁体中文）、`de-DE`（德语）、`fr-FR`（法语）、`es-ES`（西班牙语）、`pt-BR`（葡语）、`it-IT`（意语）10 大地区原生 SKU。
   - **自定义系统镜像源**：支持用户填入任意第三方 HTTPS/HTTP `.iso` / `.qcow2` / `.raw` 下载直链或宿主机本地镜像路径，内置 **HTTP `Range` 断点续传 + 实时速率进度监控 + SHA256/SHA512 强校验**。

3. **出口代理节点所在国家 100% 原生本地化契合**
   - 支持批量导入 `VLESS (Reality/XTLS/WS/gRPC)`、`VMess`、`Trojan`、`Shadowsocks (2022)`、`Hysteria2`、`TUIC v5`、`SOCKS5`、`HTTP`、`WireGuard`，以及 `Clash/Mihomo YAML`、`sing-box JSON`、机场订阅链接与 **「中转跳板 + 落地住宅 IP」链式代理 (`dialer-proxy`)**。
   - 自动实测节点出口 IP 的真实国家、城市、ASN、ISP/住宅/机房属性，并内置 **36 个国家/时区原生系统预设库**，在虚拟机创建与启动时将客机系统的 **时区（IANA / Windows TimeZone）、系统语言（`LANG` / `LC_*` / Windows `UILanguage`）、键盘布局、地区原生字体（自动区分日文 JP / 韩文 KR / 繁中 TC / 西文）、软件源、浏览器 `Accept-Language` 与硬件指纹（OEM 主机名、独立 MAC、`machine-id`、SMBIOS UUID）** 100% 对齐至出口节点所在地区。

4. **Hypervisor 级物理零网络泄露（Zero-Leak & Fail-Closed）**
   - **QEMU 沙盒层**：采用 `-netdev user,id=net0,restrict=on,guestfwd=tcp:10.0.2.100:1080-tcp:127.0.0.1:<proxyPort>`，从虚拟交换机底层 **100% 物理切断** 客机任何绕过代理的 TCP/UDP/ICMP/DNS 直连流量；无需宿主机 root 权限创建网桥，亦绝不污染宿主机物理网卡路由。
   - **Cage 主环境层**：完整保留 `Claude-Cage` 的 `gvisor-tap-vsock` + `EgressGate` 内存级加密网络门禁 + `nftables` 防火墙，高危地区出口自动触发 **Fail-Closed 断流锁死**。

5. **自有 SSH 远程服务器 Claude 托管 + 14 项一致性体检 + 快照级一键修复**
   - 支持导入用户自己的云服务器（支持密码、Ed25519/RSA 私钥、跳板机、`~/.ssh/config` 批量导入及 Cloudflare Access `ProxyCommand` 隧道）。
   - 支持远端 **一键安装与升级 Node.js 22 + `@anthropic-ai/claude-code`**、安全写入 `~/.claude/settings.json`、下发代理核心，并提供基于 `@xterm/xterm` 的 **WebSocket 交互式 SSH 终端**。
   - **Claude-Cage 同款 14 项环境一致性深度体检**：逐项核查出口 IP 属性、IPv6 泄露、DNS 泄露、系统时区、NTP 时钟漂移、系统 `LANG`、`LC_*` 细分区域、地区字体冲突、键盘布局、主机名与 `machine-id`、防火墙/代理端口、Chromium WebRTC 防漏策略、Node.js `Intl` 运行时指纹与 Anthropic API TLS 连通性。
   - **带自动快照的一键对齐修复与无损回滚**：修复前支持 **Dry-Run 脚本预览**；执行时自动在 `/var/backups/haizhu-claude-vm/<snapshot-id>/` 备份原始配置并生成 `restore.sh`，随时可一键回滚恢复，且全自动豁免当前 `SSH_CONNECTION` 端口防止管理断连。

---

## 二、系统架构图

```mermaid
flowchart TB
    subgraph UI["统一工作台 UI (React 19 + Vite + xterm.js + noVNC)"]
        W1["Cage 隔离工作台 & 多账号桌面"]
        W2["多国纯净 VM 魔盒矩阵 (Linux & Windows)"]
        W3["全球系统镜像源与断点续传中心"]
        W4["多协议代理节点与订阅中心"]
        W5["SSH 服务器 Claude 部署 & 14 项体检修复"]
    end

    subgraph Core["HaizhuClaudeVM 核心控制服务 (Go)"]
        C1["OS Image Manager\n(多国官方源 + 自定义 URL + SHA256/512)"]
        C2["QEMU Dual-Stack Runner\n(Linux Cloud-Init + Windows Autounattend)"]
        C3["Lima & gvisor-tap-vsock\n(Claude-Cage 主隔离环境)"]
        C4["Proxy Hub & Fail-Closed Bridge\n(Mihomo / sing-box / Builtin Tunnel)"]
        C5["SSH Ops & 14-Point Audit Engine\n(Dry-Run + Snapshot Rollback)"]
    end

    subgraph Targets["真实运行目标"]
        T1["Linux 纯净客机 VM\n(Debian/Ubuntu/Fedora/Rocky/Arch/Alpine)\nrestrict=on 零泄露"]
        T2["Windows 多语言客机 VM\n(Win11 24H2 / Win10 LTSC / Server 2025)\nVirtIO + Autounattend.xml"]
        T3["用户自有远程 SSH 服务器\n(Claude Code + 14 项指纹对齐)"]
    end

    UI --> Core
    C1 --> C2
    C4 --> C2
    C4 --> C3
    C2 --> T1
    C2 --> T2
    C5 --> T3
```

---

## 三、快速开始（构建与运行）

### 1. 环境依赖

- **构建依赖**：`Go >= 1.26`、`Node.js >= 22`、`Python 3`
- **虚拟机运行依赖（宿主机或云主机）**：
  - **Ubuntu / Debian**：
    ```bash
    sudo apt-get update
    sudo apt-get install -y qemu-system-x86 qemu-utils ovmf cloud-image-utils swtpm openssh-client curl
    ```
  - **Windows 10 / 11**：
    ```powershell
    winget install SoftwareFreedomConservancy.QEMU
    ```
  - **macOS**：
    ```bash
    brew install qemu
    ```

### 2. 一键跨平台编译（Linux & Windows）

项目提供统一跨平台构建器 `scripts/build-haizhu.mjs`，自动完成前端构建、Lima 客机代理编译、Tailnet 组件嵌入、Linux 与 Windows 双平台二进制编译及嵌入式资产完整性校验：

```bash
git clone https://github.com/HaizhuAI/HaizhuClaudeVM.git
cd HaizhuClaudeVM

# 编译当前平台二进制 + 同时交叉编译 Windows amd64 / Linux amd64 发行版
node scripts/build-haizhu.mjs --cross-windows
```

编译产物位于 `_output/bin/`：
- `_output/bin/haizhu-vm`（及兼容命令 `_output/bin/cage`）— Linux 主程序
- `_output/bin/haizhu-vm-windows-amd64.exe` — Windows 64 位独立可执行程序

---

## 四、命令行与 Web 控制台使用指南

### 1. 启动统一图形工作台 / API 控制台

```bash
# 方式 A：启动完整 Claude-Cage + Haizhu 统一桌面/Web 工作台
./_output/bin/haizhu-vm serve

# 方式 B：启动独立 Haizhu 多国 VM 与 SSH 审计 API 服务（适合无头云主机或自动化调度）
./_output/bin/haizhu-vm studio --addr 127.0.0.1:18420
```

在工作台左侧导航栏点击 **「多国 VM 魔盒 & SSH 体检」**（或在首次初始化向导右上角点击进入），即可可视化操作所有虚拟机、镜像下载、代理节点与 SSH 服务器体检。

### 2. 浏览与自动拉取各国纯净系统镜像

```bash
# 查看内置全球纯净版 Linux / 多国语言 Windows / VirtIO 镜像目录
./_output/bin/haizhu-vm image catalog

# 自动拉取官方纯净版 Debian 13 或 Alpine 3.21 云镜像（支持 --mirror 指定国家镜像源）
./_output/bin/haizhu-vm image pull alpine-3.21-amd64
./_output/bin/haizhu-vm image pull debian-13-amd64 --mirror official

# 拉取自定义国家/版本 ISO 或 QCOW2 镜像并校验 SHA256
./_output/bin/haizhu-vm image pull win11-ja-jp --url "https://example.com/Win11_24H2_Japanese_x64.iso" --digest "sha256:..."
```

### 3. 导入代理节点并创建/启动零泄露虚拟机魔盒

```bash
# 1) 导入出口代理节点并实测出口 IP 归属国与时区
./_output/bin/haizhu-vm node import "socks5://127.0.0.1:1080#Tokyo-Residential"
./_output/bin/haizhu-vm node list
./_output/bin/haizhu-vm node probe <node-id>

# 2) 创建与出口节点国家完全契合的 Linux 或 Windows 虚拟机魔盒
./_output/bin/haizhu-vm box create \
  --name "Claude-JP-Pro" \
  --os linux \
  --image debian-13-amd64 \
  --node <node-id> \
  --region JP \
  --cpus 2 --memory 2048 --disk 20

# 3) 启动真实 QEMU 虚拟机并在客机内部实测「直连物理阻断 + 代理出口穿透 + 原生语言时区」
./_output/bin/haizhu-vm box start <box-id>
./_output/bin/haizhu-vm box inspect <box-id>

# 4) 在运行中的客机虚拟机内直接执行命令
./_output/bin/haizhu-vm box exec <box-id> "locale && cat /etc/timezone && claude --version"

# 5) 停止虚拟机
./_output/bin/haizhu-vm box stop <box-id>
```

### 4. 对自有 SSH 服务器执行 14 项环境体检与快照级一键修复

```bash
# 对本机执行 14 项一致性自检
./_output/bin/haizhu-vm ssh-audit local --region US-NY

# 对远程 SSH 服务器执行 14 项一致性体检，并自动创建快照一键对齐修复不一致项
./_output/bin/haizhu-vm ssh-audit remote \
  --host 203.0.113.10 \
  --user root \
  --key ~/.ssh/id_ed25519 \
  --region JP \
  --fix
```

---

## 五、目录结构说明

| 路径 | 说明 |
| :--- | :--- |
| `cmd/cage/` | 统一 CLI 入口（兼容原版 `cage` 全部子命令 + 新增 `box`、`image`、`node`、`ssh-audit`、`studio`） |
| `internal/cage/`、`internal/vm/`、`internal/workbench/` | 基于 `Claude-Cage` 深度定制的主工作台、多发行版模板解锁、QEMU TCG 自动回退与语言感知桌面组件 |
| `internal/haizhu/osimage/` | 全球纯净版 Linux / 多语言 Windows 镜像源目录、HTTP Range 断点续传与 SHA256/SHA512 校验器 |
| `internal/haizhu/iso9660/` | 纯 Go 实现的 ISO9660 + Rock Ridge 光盘生成器（无外部命令依赖生成 `cidata.iso` 与 `OEMDRV`） |
| `internal/haizhu/winvm/` | Windows 11/10/Server 多国语言 `Autounattend.xml` 无人值守安装器与 `provision-windows.ps1` |
| `internal/haizhu/vmbox/` | 真实跨平台 QEMU 虚拟机运行器（`restrict=on` 物理防漏 + 内置/Mihomo/sing-box 代理网桥 + 客机 SSH 实测探针） |
| `internal/haizhu/proxy/`、`internal/haizhu/netguard/` | 多协议节点解析器、出口 GeoIP 探测器、Mihomo / sing-box / `nftables` 零泄露配置生成 |
| `internal/haizhu/region/`、`internal/haizhu/profile/` | 36 国原生系统语言/时区/键盘/字体预设库与确定性硬件/浏览器指纹生成器 |
| `internal/haizhu/sshops/`、`internal/haizhu/audit/` | 远程 SSH 运维、Claude Code 安装器、14 项一致性检测引擎与带快照回滚的一键修复器 |
| `ui/src/haizhu-studio.jsx` | 工作台前端「多国纯净 VM 魔盒 & SSH 审计中心」全功能交互界面 |
| `scripts/build-haizhu.mjs` | Linux / Windows / macOS 一键跨平台构建与嵌入式资产校验脚本 |

---

## 六、云主机实机构建与多系统引导验证记录

本项目已在云端 Ubuntu 24.04 (`x86_64`, `QEMU 8.2.2 + OVMF UEFI`) 环境完成全链路交叉编译、官方镜像自动拉取与真实客机沙盒引导实测：

- **双平台构建与完整性校验**：
  - 前端工作台：Vite 打包并通过 `verify-build.mjs`（39 项嵌入资产 SHA-256 清单核验）与 ESLint 零警告检查。
  - 双平台主程序：产出 Linux `haizhu-vm` (`linux/amd64`) 与 Windows `haizhu-vm-windows-amd64.exe` (`windows/amd64`)，通过 `verify-vm-assets` 与 `verify-web-assets` 自检。
- **官方纯净系统镜像自动拉取与 SHA-512 校验**：
  - `alpine-3.21-amd64`（`nocloud_alpine-3.21.7-x86_64-uefi-cloudinit-r0.qcow2`）自动拉取并通过 SHA-512 校验。
  - `debian-13-amd64`（`debian-13-genericcloud-amd64-20260712-2537.qcow2`）自动拉取并通过 SHA-512 校验。
- **真实 QEMU 虚拟机引导、零泄露与出口地区契合实测**：
  - **实测客机 1（东京 `JP` 预设）**：引导 `Alpine Linux v3.21` (`Linux 6.12.81-0-virt x86_64`)，Cloud-Init 自动挂载纯 Go 生成的 `cidata` ISO，客机 `hostname=shibuya-48`、`timezone=Asia/Tokyo`、`LANG=ja_JP.UTF-8`；客机内部直连外网请求被 QEMU `restrict=on` **100% 物理阻断**（`direct_leak_blocked: true`），经 `10.0.2.100:1080` 网桥转发至导入的 `SOCKS5` 出口节点成功获取目标出口 IP。
  - **实测客机 2（自动跟随节点出口 GeoIP）**：引导 `Debian GNU/Linux 13 (trixie)` (`Linux 6.12.95+deb13-cloud-amd64 x86_64`)，自动识别绑定节点的出口归属并对齐客机 `hostname=midwest-86`、`timezone=America/Chicago`、`LANG=en_US.UTF-8`，直连防漏与代理穿透全部通过。
  - **Windows 11 多语言无人值守介质校验**：生成 `ja-JP`（`Tokyo Standard Time`）`OEMDRV` 引导光盘，经 `isoinfo -R -l` 核验包含完整 `Autounattend.xml` 与 `provision-windows.ps1`。
  - **SSH 14 项环境一致性审计与修复计划**：实机 SSH 连接目标服务器完成 14 项指纹检测并生成带 `/var/backups/haizhu-claude-vm/<snapshot-id>/restore.sh` 回滚脚本的修复计划。

---

## 七、开源致谢与许可证

本项目基于 **MIT License** 开源（详见 [LICENSE](./LICENSE) 与 [NOTICE](./NOTICE)）：
- 致谢上游项目 **[Lee-xeo/Claude-Cage](https://github.com/Lee-xeo/Claude-Cage)** 与 **agent-vm**（Copyright (c) 2026 Sylvain Zimmer & Claude Cage contributors）。
- 定制扩展部分 Copyright (c) 2026 **HaizhuAI & HaizhuClaudeVM contributors**。
