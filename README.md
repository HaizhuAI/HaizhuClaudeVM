<div align="center">

<h1>HaizhuClaudeVM</h1>

**轻量化 Claude 隔离环境魔盒 · 多地区原生语言虚拟机预装 · SSH 服务器指纹体检与一键修复平台**

[![Version](https://img.shields.io/badge/version-1.0.10bate-D97757?style=flat-square)](VERSION)
[![License](https://img.shields.io/badge/license-MIT-10B981?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![React](https://img.shields.io/badge/React-19%20%2B%20Tailwind%20v4-61DAFB?style=flat-square&logo=react&logoColor=black)](web/package.json)
[![CI](https://img.shields.io/github/actions/workflow/status/HaizhuAI/HaizhuClaudeVM/ci.yml?style=flat-square&label=CI)](https://github.com/HaizhuAI/HaizhuClaudeVM/actions)

**单一可执行文件（~11 MB） · 内嵌现代 Web 控制台 · 完整 CLI · AES-256-GCM 本地凭据保险库**

</div>

---

## 项目简介

**HaizhuClaudeVM** 是一款受 [Lee-xeo/Claude-Cage](https://github.com/Lee-xeo/Claude-Cage)（MIT）、[Lima](https://github.com/lima-vm/lima) 与现代指纹隔离浏览器（如 AdsPower）多环境矩阵理念启发，采用 **Go + React 19 / TypeScript / Tailwind CSS v4 / xterm.js** 独立构建的开源 **Claude 隔离环境管理魔盒**。

它把「代理节点管理」「出口地区原生系统本地化」「Fail-Closed 防泄露虚拟机/容器预装」「独立隔离浏览器启动」「自有 SSH 服务器 Claude 一键安装与配置」以及「14 项环境指纹一致性体检 + 快照回滚式一键修复」整合在同一个轻量单二进制工作台中。

---

## 核心特性

### 1. 环境魔盒矩阵（AdsPower 风格多环境/多账号隔离）
- **卡片 / 表格双视图**：按状态、地区、分组、主机名、Claude 账号备注快速检索与批量管理。
- **自动地区语言系统契合**：绑定代理节点后，自动根据实测 **GeoIP 国家/州/城市/时区**（或节点备注提示）匹配 **36 套内置原生地区 OS 预设**（US-CA/NY/IL/WA、JP、SG、GB、TW、KR、DE、FR、CA/CA-QC、AU、NL、CH、SE、IE、ES、IT、BR、IN、NZ、FI、NO、DK、PL、AT、BE、PT、MX、MY、IL、TH、ID、PH）。
- **确定性合成指纹（绝不复制宿主机硬件 ID）**：
  - 基于 SHA-256 Seed 生成自然且贴合当地语言习惯的 `hostname`、Linux 非 root 用户名、32 位 `/etc/machine-id`、合法本地管理单播 `MAC` 地址。
  - 匹配 OS 架构的屏幕分辨率/DPR、浏览器窗口尺寸、GPU/Audio 描述、严格一致的 `User-Agent` / `Sec-CH-UA`、带城市微偏移的经纬度坐标。
  - 支持 **一键克隆（新指纹）**、**一键随机重置指纹**、**按出口节点重新同步地区语言**。
- **独立隔离 Chromium / Chrome 启动器**：自动写入企业级 Managed Policy（`WebRtcIPHandlingPolicy: disable_non_proxied_udp`、`QuicAllowed: false`、`BuiltInDnsClientEnabled: false`、`ForcedLanguages`），独立 `user-data-dir` 与 `--host-resolver-rules="MAP * ~NOTFOUND , EXCLUDE 127.0.0.1"` 防本地 DNS 泄露。

### 2. 全协议代理节点导入 & Fail-Closed 防泄露网络
- **全格式自动识别解析**：
  - 分享链接：`vless://`（含 Reality / XTLS-Vision / WS / gRPC / HTTPUpgrade）、`vmess://`、`trojan://`、`ss://`（SIP002 / Legacy）、`hy2://` / `hysteria2://`、`tuic://`、`socks5://`、`http://` / `https://`、`wg://`（WireGuard）。
  - 住宅代理简写：`IP:PORT`、`IP:PORT:USER:PASS`。
  - 配置文件与订阅：**Clash / Mihomo YAML**、**sing-box JSON**、**Surge `[Proxy]`**、**Base64 订阅块**、**远程 HTTP/HTTPS 订阅 URL**（支持保存与一键刷新）。
- **链式代理（Relay Hop）**：支持前置中转节点 → 落地纯净/住宅出口节点（自动生成 Mihomo `dialer-proxy` 与 sing-box `detour`）。
- **真实测速与多源 GeoIP 校验**：TCP 握手延迟测速；SOCKS5/HTTP 直接探测出口 IP，VLESS/VMess/Trojan/SS/HY2 在本机检测到 `mihomo` / `sing-box` 时自动拉起临时核心做端到端出口校验，自动分类 IP 类型（`residential` / `isp` / `datacenter` / `vpn`）。
- **Fail-Closed 门禁与双核心生成**：
  - 零 `DIRECT` 兜底（代理失效或命中受限国家黑名单时保持隔离）。
  - 远端隧道 DNS（`fake-ip` / DoH-over-Proxy），禁用 IPv6 业务出站，阻断 UDP/443 (QUIC)，隔离 RFC1918 局域网。
  - 同步生成 `mihomo.yaml`、`sing-box.json`、`nftables-failclosed.conf`、`iptables-failclosed.sh`。

### 3. 多后端 VM 预装引擎 & 完整 Bundle 导出
自动检测宿主机环境并支持 **Docker 双容器（`proxy-gate` sidecar + `network_mode: service:proxy-gate`）**、**WSL2**、**Lima**、**QEMU** 以及 **Bundle 独立预装包导出**。每个魔盒自动生成 **19 个完整配置文件**（支持 Web 在线脱敏预览 + 一键下载 `.zip`）：
- `provision-guest.sh`（幂等 Debian 13/12 / Ubuntu 24.04 原生本地化与 Claude Code 预装脚本）
- `Dockerfile` & `docker-compose.yml`（双容器零直连隔离架构）
- `cloud-init/user-data.yaml`、`meta-data.yaml`、`network-config.yaml`
- `lima.yaml`、`start-qemu.sh`、`start-wsl.ps1`
- `mihomo.yaml`、`mihomo-loopback.yaml`、`sing-box.json`
- `nftables-failclosed.conf`、`iptables-failclosed.sh`
- `chromium/policy.json`、`chromium/Preferences`、`launch-browser.sh`、`launch-browser.ps1`
- `box-manifest.json`

### 4. 自有 SSH 服务器管理 · Claude 一键部署 · Web 终端
- 支持 **密码**、**OpenSSH/PEM 私钥 + Passphrase**、**跳板机 JumpHost**、**经由代理节点拨号**、**`ProxyCommand`**（原生兼容 **Cloudflare Tunnel `cloudflared access ssh --hostname %h`**、Tailscale、SSM 等）与 **SSH 主机密钥 `SHA256:...` 指纹固定**。
- 支持直接粘贴或读取本机 `~/.ssh/config` 批量导入。
- **一键安装 / 升级 Claude Code**：自动检测系统与架构，支持 `npm`（自动补装 Node.js 22 LTS + `@anthropic-ai/claude-code`）与官方 `native` 安装器。
- **可视化 `~/.claude/settings.json` 编辑器**：安全合并写入 `model`、`ANTHROPIC_BASE_URL`、`ANTHROPIC_API_KEY`、代理环境变量（`0600` 权限，界面自动脱敏）。
- **安全下发代理节点**：在远端以 **127.0.0.1 回环端口 + systemd 服务 (`haizhu-proxy`) + `/usr/local/bin/claude-proxied`** 运行，**绝不劫持 SSH 端口防止失联**。
- **真实交互式 Web SSH 终端**：基于 WebSocket + PTY + `xterm.js`（支持窗口自适应与常用快捷命令栏）。

### 5. 14 项环境指纹一致性体检 & 快照回滚式一键修复

| # | 类别 | 检测项 | 对比基准 | 支持一键修复 |
|---|---|---|---|---|
| 1 | Network | 公网 IPv4 出口与地区策略 | 非受限地区 + IP 类型 + 目标国家 | 绑定代理节点 |
| 2 | Network | IPv6 泄露防护 | 无公网 IPv6 + `disable_ipv6=1` | ✅ `ipv6_disable` |
| 3 | Network | DNS 配置与泄露检测 | 拦截大陆/宿主泄露 DNS | ✅ `dns_align` |
| 4 | Time | 系统时区一致性 | 精确 IANA 时区 (`timedatectl` / `TZ`) | ✅ `timezone` |
| 5 | Time | 时钟偏移与区域 NTP | 偏移 ≤ 阈值 + `*.pool.ntp.org` | ✅ `ntp` |
| 6 | Locale | 系统语言与 Locale | `LANG` / `LC_ALL` / `LANGUAGE`（查杀残留 `zh_CN`） | ✅ `locale` |
| 7 | Locale | 区域格式 (`LC_*`) | `LC_TIME` / `LC_MONETARY` / `LC_NUMERIC` / `LC_PAPER` | ✅ `lc_formats` |
| 8 | Fingerprint | 系统字体指纹一致性 | 目标地区原生字体（识别 CJK 缺失/冲突） | ✅ `fonts` |
| 9 | Locale | 键盘布局 (XKB) | `/etc/default/keyboard` | ✅ `keyboard` |
| 10 | Fingerprint | 主机名与设备标识 | 地区自然命名（识别云厂商/跨区模板名） | ✅ `hostname` / `machine_id` |
| 11 | Network | 代理环境与防泄露门禁 | `nftables`/`iptables` kill-switch / 合规原生出口 | 配置下发 |
| 12 | Browser | Chromium WebRTC / QUIC 策略 | `disable_non_proxied_udp` + `QuicAllowed=false` | ✅ `chromium_policy` |
| 13 | Fingerprint | Node.js V8 Intl 运行时指纹 | 实测 `Intl.DateTimeFormat().resolvedOptions()` | ✅ `locale` |
| 14 | Claude | Claude CLI & Anthropic 连通性 | `claude --version` + `api.anthropic.com` TLS | ✅ `claude_install` |

- **Dry-Run 透明预览**：修复前展示每一条即将执行的 shell 命令、涉及文件与风险等级。
- **自动备份快照与一键回滚**：每次修复前自动将所有原始文件备份至 `/var/backups/haizhu-claude-vm/<snapshot-id>/` 并生成 `restore.sh`，支持随时一键回滚。
- **修复前后评分对比** + **导出脱敏 Markdown 审计报告**。

---

## 系统架构

```mermaid
flowchart LR
    UI["Web Console (React 19 + Tailwind v4 + xterm.js)"]
    CLI["Cobra CLI (haizhu-claude-vm)"]
    API["Go HTTP / WebSocket Server (127.0.0.1:18420)"]
    VAULT["AES-256-GCM Vault & JSON Store"]

    subgraph Core["Core Engines"]
        PROXY["Proxy Parser / Prober & Core Manager"]
        REGION["36 Native Region OS Presets"]
        FP["Deterministic Fingerprint Generator"]
        NG["NetGuard (Mihomo / sing-box / nftables)"]
        POLICY["Fail-Closed Exit Policy Gate"]
    end

    subgraph Targets["Isolated Targets"]
        VM["Local VM / Container (Docker · WSL2 · Lima · QEMU · Bundle)"]
        CHR["Isolated Chromium Profile (WebRTC/DNS Lock)"]
        SSH["Remote SSH Servers (Direct · JumpHost · ProxyCommand / cloudflared)"]
    end

    UI --> API
    CLI --> Core
    API --> VAULT
    API --> Core
    NG --> VM
    FP --> VM
    FP --> CHR
    REGION --> VM
    PROXY --> NG
    POLICY --> PROXY
    API -->|"SSH + PTY + 14-Point Audit & Fix"| SSH
```

---

## 快速开始

### 方式一：从源码构建单二进制（推荐）

环境要求：**Go 1.24+**（推荐 1.26+）、**Node.js 20+**。

```bash
git clone https://github.com/HaizhuAI/HaizhuClaudeVM.git
cd HaizhuClaudeVM

# 1. 构建内嵌 Web 控制台
cd web && npm ci && npm run build && cd ..

# 2. 编译单一可执行文件（前端已通过 go:embed 打包进二进制）
make build-go
# 或 Windows PowerShell:
# go build -ldflags "-s -w" -o bin\haizhu-claude-vm.exe .\cmd\haizhu-claude-vm

# 3. 启动本地 Web 管理魔盒（默认监听 127.0.0.1:18420）
./bin/haizhu-claude-vm serve --open
```

### 方式二：下载 Release 预编译包

前往 [GitHub Releases](https://github.com/HaizhuAI/HaizhuClaudeVM/releases) 下载对应平台产物：
- `haizhu-claude-vm-1.0.10bate-windows-amd64.exe`
- `haizhu-claude-vm-1.0.10bate-linux-amd64` / `linux-arm64`
- `haizhu-claude-vm-1.0.10bate-darwin-arm64` / `darwin-amd64`

---

## CLI 命令参考

```bash
# 查看版本
haizhu-claude-vm version

# 检测宿主机虚拟化驱动、Mihomo/sing-box、浏览器、SSH 与 cloudflared
haizhu-claude-vm doctor

# 启动 Web 控制台（支持可选 API Token 与自定义数据目录）
haizhu-claude-vm serve --addr 127.0.0.1:18420 --data ~/.haizhu-claude-vm --token my-secret

# 浏览 36 套地区原生系统预设 / 导出独立本地化脚本
haizhu-claude-vm region list
haizhu-claude-vm region script JP > localize-jp.sh

# 导入代理节点（支持 URI、Clash YAML、sing-box JSON、住宅代理简写）
haizhu-claude-vm node import -f clash.yaml -g Residential
haizhu-claude-vm node list

# 创建魔盒并生成全套 19 文件预装包
haizhu-claude-vm box create --name "JP-Tokyo-Max" --region JP --driver docker
haizhu-claude-vm box list

# 本机只读出口自检 / SSH 服务器 14 项环境体检
haizhu-claude-vm audit local
haizhu-claude-vm audit ssh ssh-xxxxxxxx --format markdown

# SSH 一键修复（默认 --dry-run 仅预览脚本，加 --dry-run=false 正式备份并执行）
haizhu-claude-vm fix ssh-xxxxxxxx --items timezone,locale,dns_align,chromium_policy --dry-run
haizhu-claude-vm fix ssh-xxxxxxxx --items all --dry-run=false

# 回滚指定快照
haizhu-claude-vm fix ssh-xxxxxxxx --rollback 20261206-140500
```

### Cloudflare Tunnel SSH 接入示例

若你的服务器通过 Cloudflare Access / Tunnel 保护（无公网 22 端口）：
1. 确保本机已安装 `cloudflared` 并完成对应邮箱的 Cloudflare Access 登录授权。
2. 在 Web 控制台「SSH 服务器 → 添加服务器」中填写：
   - **ProxyCommand**：`cloudflared access ssh --hostname %h`
   - **主机密钥指纹（可选）**：`SHA256:...`（强烈推荐固定指纹防中间人）
3. 也可直接点击「导入 ssh config」自动解析包含 `ProxyCommand` 的 OpenSSH 配置。

---

## 安全与隐私设计

- **默认仅监听回环地址 (`127.0.0.1:18420`)**：拒绝公网暴露；如需远程访问请配置 `--token` / `HAIZHU_API_TOKEN` 并置于 SSH 隧道或零信任内网之后。
- **AES-256-GCM 静态加密 (`internal/vault`)**：SSH 密码、私钥、口令、代理密码/UUID、Anthropic API Key 均在落盘前加密；默认主密钥保存在 `<data-dir>/master.key`（`0600`），亦可通过 `HAIZHU_MASTER_KEY` 环境变量接管。
- **自动日志与 API 脱敏**：所有接口响应、操作日志、配置预览与诊断导出包均自动过滤 `sk-ant-*`、私钥块、密码字段与 `enc:v1:*` 密文。
- **SSH 运维防锁死**：远端代理下发采用 `127.0.0.1` 回环模式 + `claude-proxied`；`nftables` 规则自动保留已建立会话与 SSH 端口；所有系统变更前强制快照并生成 `restore.sh`。

---

## 使用边界与免责声明

- 本项目面向 **网络隔离、防泄露隐私保护、多地区本地化开发测试环境与自有服务器运维管理**。
- 环境与网络检测仅展示采样时刻的配置和可观测证据，**无法保证账户免受第三方平台风控或限制**，亦不能替代专业虚拟化安全审计。
- 请遵守所在地区法律法规及 Anthropic / 代理与云服务商的服务条款。
- 切勿将包含真实密码、私钥、订阅链接或 API Key 的 `.haizhu-data/`、`state.json`、`master.key` 提交到任何代码仓库。

---

## 版本历史

- **`v1.0.10bate`**（2026-12-06）— 初始公开测试版：
  - 完整 Go 后端 + 单二进制内嵌 React 19 / Tailwind v4 / xterm.js 控制台
  - 全协议代理节点导入/测速/GeoIP/链式代理 & Fail-Closed 双核心（Mihomo / sing-box / nftables / iptables）
  - 36 套国家/地区原生系统语言预设 & 确定性合成指纹生成器
  - Docker / WSL2 / Lima / QEMU / Bundle (19 文件 ZIP) 预装引擎 + 独立隔离浏览器启动器
  - 自有 SSH 服务器管理（含 `ProxyCommand` / Host Key Pinning）、Claude Code 一键安装配置、实时 Web SSH 终端
  - 14 项环境指纹一致性体检、Dry-Run 预览、快照自动备份与一键回滚

---

## 致谢与开源许可

本项目以 **[MIT License](LICENSE)** 开源发布。

- 架构灵感特别致谢 **[Lee-xeo/Claude-Cage](https://github.com/Lee-xeo/Claude-Cage)**（MIT）与 **agent-vm**（MIT），详细说明见 [NOTICE](NOTICE)。
- 可选外部核心与生态工具：Mihomo (GPL-3.0)、sing-box (GPL-3.0)、Lima (Apache-2.0)、QEMU (GPL-2.0)、xterm.js (MIT)、Lucide (ISC)。
