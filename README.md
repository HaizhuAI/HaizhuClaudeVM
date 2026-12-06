<p align="center">
  <img src="docs/logo.png" width="88" height="88" alt="HaizhuClaudeVM Logo" />
</p>

<h1 align="center">HaizhuClaudeVM (<code>v1.0.10bate</code>)</h1>

<p align="center">
  <strong>基于 <a href="https://github.com/Lee-xeo/Claude-Cage">Claude-Cage</a> 深度定制的多国纯净版虚拟机沙盒 · 指纹隔离魔盒 · SSH 服务器 Claude 一致性审计与一键修复平台</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Version-1.0.10bate-0d0d0d?style=flat-square" alt="version" />
  <img src="https://img.shields.io/badge/Theme-Pure%20White%20%7C%20Light%20%7C%20Dark-525252?style=flat-square" alt="theme" />
  <img src="https://img.shields.io/badge/Host%20%26%20Guest-Linux%20%7C%20Windows%20%7C%20macOS-262626?style=flat-square" alt="platforms" />
  <img src="https://img.shields.io/badge/Network-Zero--Leak%20Fail--Closed-10a37f?style=flat-square" alt="network" />
  <img src="https://img.shields.io/badge/License-MIT-737373?style=flat-square" alt="license" />
</p>

<p align="center">
  <img src="docs/screenshots/03-vm-matrix-linux-windows.png" alt="HaizhuClaudeVM 多国纯净 VM 魔盒与 SSH 审计工作台总览" width="100%" />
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

## 一、界面预览与项目内功能图文介绍

以下为 **HaizhuClaudeVM (`v1.0.10bate`)** 从首次启动引导首页、统一隔离工作台到项目内四大核心控制模块的实机高清界面说明：

### 1. 首次启动首页 — 纯净系统选择与初始化引导向导

首次打开客户端时进入三步引导向导（**系统与存储 → 网络代理 → 安装与检查**）：
- **解锁多发行版纯净系统**：不再局限于单一固定镜像，可直接下拉选择 `Debian 13 (Trixie)`、`Debian 12`、`Ubuntu 24.04 / 22.04 LTS`、`Fedora 42`、`Rocky Linux 9.5`、`Arch Linux` 或 `Alpine Linux 3.21 (~65MB 极速版)`。
- **自定义数据目录与快速跳转**：支持自由指定镜像缓存与虚拟磁盘存储磁盘路径；若需直接多开独立指纹 Linux / 多国语言 Windows 虚拟机或托管自有远程 SSH 云主机，点击右上角或卡片内 **「打开多国 VM 魔盒 & Windows / SSH 中心」** 即可一键直达。

![首次启动首页 — 纯净环境初始化引导向导](docs/screenshots/01-home-onboarding.png)

---

### 2. 主工作台首页 — 统一隔离控制台与多账号安全底座

进入工作台主页后，左侧导航栏与底部环境状态栏汇聚全部日常操作入口：
- **原版隔离能力完整继承**：内置隔离 `SSH` 终端、防指纹泄露托管 `浏览器`、`Claude Desktop` 远程桌面、`Claude 账号管理`（支持多账号快速切换与配额组织）、扩展插件及 `Tailscale` 私有组网。
- **深度魔改扩展入口**：侧边栏常驻 **「多国 VM 魔盒 & SSH 体检」** 核心模块；底部状态栏实时监控 **网络检查状态、指定代理出口归属、环境自动时区同步与链路延迟**。

![主工作台首页 — 统一隔离控制台全景](docs/screenshots/02-main-workbench.png)

---

### 3. 多国纯净 VM 魔盒中心 — Linux & 多语言 Windows 11 双栈沙盒

参照 AdsPower 指纹浏览器的「一环境一代理一指纹」矩阵理念，将其下沉至 **真实 QEMU 硬件虚拟化层**：
- **五大全局指标看板**：顶部实时汇总运行中的隔离 VM 数量、内置纯净系统镜像与缓存状态、在线出口代理节点数、托管 SSH 服务器平均合规分以及内置的 **36 个国家/时区原生系统预设库**。
- **Linux + Windows 11 无人值守双栈创建**：支持一键切换 Linux（`NoCloud` 秒级注入）与 **Windows 11 24H2 / Windows 10 LTSC / Server 2025 多国语言原生版本**（支持选择 `ja-JP 日本語`、`en-US`、`ko-KR`、`zh-TW`、`de-DE` 等 10 国 SKU，自动挂载签名 `VirtIO` 驱动并生成 `Autounattend.xml` 应答光盘），同时支持填入自定义 ISO / QCOW2 直链。
- **确定性硬件指纹与物理零泄露**：每个魔盒独立生成契合目标地区的自然主机名（如 `shibuya-48`、`DESKTOP-8K2M9Q1`）、独立虚拟网卡 MAC、`machine-id`、系统语言与键盘布局；网络层强制启用 `restrict=on` 断流锁死保护，100% 杜绝绕过代理节点的物理直连泄露，并支持一键克隆、地区同步与串口/无人值守配置查看。

![多国纯净 VM 魔盒矩阵 — Linux 与多国语言 Windows 双栈](docs/screenshots/03-vm-matrix-linux-windows.png)

---

### 4. 全球系统镜像源中心 — 各国官方纯净源切换与断点续传校验

专为跨地区沙盒部署打造的 **官方纯净系统镜像仓库 + 自定义镜像拉取器**：
- **内置全球高速镜像站切换**：涵盖 `Alpine 3.21`、`Debian 13/12`、`Ubuntu 24.04/22.04`、`Fedora 42`、`Rocky 9.5`、`Arch` 及多语言 `Windows` 镜像，可按宿主机所在位置自由切换官方全球 CDN、美国、德国、日本及国内高校镜像源。
- **自定义镜像源导入**：底部支持填入任意第三方 HTTPS/HTTP `.iso` / `.qcow2` / `.raw` 下载直链或服务器本地镜像路径，内置 **HTTP `Range` 断点续传、实时速率进度条与 SHA256 / SHA512 强校验**。

![全球纯净版系统镜像源与自动拉取中心](docs/screenshots/04-global-os-images.png)

---

### 5. 出口代理节点与 GeoIP 策略中心 — 多协议解析与原生地区自动映射

打通「代理节点出口 IP」与「客机操作系统本地化」之间的自动化闭环：
- **全协议批量解析**：支持一键导入机场/自建订阅链接，或批量粘贴 `VLESS (Reality/XTLS/WS/gRPC)`、`VMess`、`Trojan`、`Shadowsocks`、`Hysteria2`、`TUIC`、`SOCKS5`、`HTTP`、`WireGuard`、`Clash YAML` 与 `sing-box JSON`。
- **真实出口 GeoIP 与住宅属性探测**：一键实测每个节点的真实出口公网 IP、所在国家与城市、IANA 时区、ASN 运营商及 **住宅 (`residential`) / 家宽 (`isp`) / 机房 (`datacenter`)** 标签；支持一键预览并生成对应的零泄露 `Mihomo` 与 `nftables` 防火墙规则。

![多协议代理节点导入与出口 GeoIP 策略中心](docs/screenshots/05-proxy-geoip-nodes.png)

---

### 6. 自有 SSH 服务器托管中心 — Claude 一键安装、14 项深度体检与快照一键修复

针对用户已有的远程 Linux 云服务器，提供从 Claude 部署到环境伪装治理的一站式运维面板：
- **远程 Claude Code 托管与 Web 终端**：支持密码、Ed25519/RSA 私钥、`~/.ssh/config` 批量读取及 Cloudflare Access `ProxyCommand` 隧道接入；支持远端 **一键安装/升级 Node.js 22 + Claude Code CLI**，并内置 `@xterm/xterm` 网页交互式 SSH 终端。
- **Claude-Cage 同款 14 项指纹一致性审计**：逐项核验服务器出口 IP 归属、IPv6 旁路泄露、DNS 防污染、系统 IANA 时区（如自动识别出东八区时区与北美出口 IP 的 16 小时时差冲突）、NTP 时钟漂移、`LANG` 与 `LC_*` 区域语言、CJK 字体排他性、键盘布局、去云厂商模板主机名、当前 SSH 会话防断连白名单、WebRTC 防漏策略、Node.js `Intl` 指纹与 Anthropic API TLS 连通性。
- **Dry-Run 预览与快照级无损一键修复**：修复前可预览完整 Shell 脚本；点击 **「一键对齐修复全部不一致项（自动创建回滚快照）」** 后，系统先在 `/var/backups/haizhu-claude-vm/<snapshot-id>/` 自动备份原始系统配置并生成 `restore.sh`，再将时区、Locale、字体、IPv6 防漏等一键对齐至目标出口国家，随时支持一键无损回滚。

![自有 SSH 云服务器 Claude 部署与 14 项环境体检一键修复](docs/screenshots/06-ssh-audit-remediation.png)

---

### 7. 类 ChatGPT 极简三主题一键切换（纯白 / 浅色 / 深色）

全新设计原创 **零圆角正交折线 H 沙盒 Logo**（100% 由 `90°` 横竖直线与锐角 `miter` 转折构成，融合 `Haizhu` 首字母 `H` 与对称隔离舱结构，无任何圆角或弧线；界面内无底框透明悬浮并随浅/深色自动反色，桌面端采用纯白直角方框细线图标，覆盖 macOS `.icns`、Windows 多分辨率 `.ico`、Linux 图标与自适应 SVG Favicon），并内置三套类 ChatGPT 对话前端配色方案，可在 **首次引导页顶栏、魔盒中心右上角及主侧边栏左下角** 一键实时切换并持久化保存：

- **浅色模式（默认 · `chatgpt`）**：纯白主画布（`#FFFFFF`）+ 柔和浅灰侧栏（`#F9F9F9`）+ 炭黑胶囊主按钮（`#0D0D0D`）。
- **纯白极简（`pure-white`）**：主画布与侧边栏全域纯白（`#FFFFFF`），仅以极细分割线（`#EBEBEB`）建立层级。
- **深色模式（`chatgpt dark`）**：经典 ChatGPT 炭黑主画布（`#212121`）+ 深黑侧栏（`#171717`）+ 纯白胶囊主按钮（`#FFFFFF`）。

| 纯白极简背景（`#FFFFFF` 全域纯白） | ChatGPT 深色模式（`#212121` / `#171717`） |
| :---: | :---: |
| ![纯白极简主题](docs/screenshots/08-pure-white-mode.png) | ![ChatGPT 深色主题](docs/screenshots/07-dark-mode-studio.png) |

---

## 二、项目定位与核心能力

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

## 三、系统架构图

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

## 四、快速开始（构建与运行）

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

## 五、命令行与 Web 控制台使用指南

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

## 六、目录结构说明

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

## 七、云主机实机构建与多系统引导验证记录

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

## 八、开源致谢与许可证

本项目基于 **MIT License** 开源（详见 [LICENSE](./LICENSE) 与 [NOTICE](./NOTICE)）：
- 致谢上游项目 **[Lee-xeo/Claude-Cage](https://github.com/Lee-xeo/Claude-Cage)** 与 **agent-vm**（Copyright (c) 2026 Sylvain Zimmer & Claude Cage contributors）。
- 定制扩展部分 Copyright (c) 2026 **HaizhuAI & HaizhuClaudeVM contributors**。
