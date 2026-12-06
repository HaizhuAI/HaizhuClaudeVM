package vm

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/HaizhuAI/HaizhuClaudeVM/internal/netguard"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/profile"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/vault"
)

// BundleFile describes one generated provisioning artifact inside a Box bundle.
type BundleFile struct {
	Path    string `json:"path"`
	Size    int    `json:"size"`
	Content string `json:"content,omitempty"`
}

// ProvisionResult lists files created for a Box bundle.
type ProvisionResult struct {
	BoxID     string       `json:"box_id"`
	BundleDir string       `json:"bundle_dir"`
	Files     []BundleFile `json:"files"`
}

// GenerateBundle writes the complete, region-matched, Fail-Closed VM & browser provisioning
// bundle for a Box (cloud-init, lima.yaml, Dockerfile, docker-compose, Mihomo, sing-box,
// nftables, iptables, provision-guest.sh, Chromium policies & launchers).
func GenerateBundle(bundlesRoot string, box store.Box, exitNode *store.ProxyNode, relayNode *store.ProxyNode, policy store.ExitPolicyConfig) (ProvisionResult, error) {
	dir := filepath.Join(bundlesRoot, box.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ProvisionResult{}, fmt.Errorf("mkdir bundle dir: %w", err)
	}

	effectiveNode := store.ProxyNode{
		Name:     "placeholder-socks5",
		Protocol: "socks5",
		Server:   "127.0.0.1",
		Port:     1080,
	}
	if exitNode != nil && exitNode.Server != "" {
		effectiveNode = *exitNode
	}

	ngOpts := netguard.DefaultOptions(box, policy, true)
	ngOptsHost := netguard.DefaultOptions(box, policy, false)

	mihomoTUN, err := netguard.GenerateMihomoYAML(effectiveNode, relayNode, ngOpts)
	if err != nil {
		return ProvisionResult{}, fmt.Errorf("generate mihomo yaml: %w", err)
	}
	mihomoLocal, _ := netguard.GenerateMihomoYAML(effectiveNode, relayNode, ngOptsHost)

	singboxTUN, err := netguard.GenerateSingBoxJSON(effectiveNode, relayNode, ngOpts)
	if err != nil {
		return ProvisionResult{}, fmt.Errorf("generate sing-box json: %w", err)
	}

	manifestObj := map[string]any{
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"generator":    "HaizhuClaudeVM v1.0.10bate",
		"box_id":       box.ID,
		"box_name":     box.Name,
		"driver":       box.Driver,
		"proxy_core":   box.ProxyCore,
		"exit_node":    effectiveNode.Name,
		"exit_proto":   effectiveNode.Protocol,
		"exit_server":  effectiveNode.Server,
		"exit_port":    effectiveNode.Port,
		"locale":       box.Locale,
		"fingerprint":  box.Fingerprint,
		"resources": map[string]int{
			"cpus":             box.CPUs,
			"memory_mb":        box.MemoryMB,
			"disk_gb":          box.DiskGB,
			"local_proxy_port": box.LocalProxyPort,
		},
	}
	manifestBytes, _ := json.MarshalIndent(manifestObj, "", "  ")

	files := map[string]string{
		"box-manifest.json":             string(manifestBytes) + "\n",
		"mihomo.yaml":                   mihomoTUN,
		"mihomo-loopback.yaml":          mihomoLocal,
		"sing-box.json":                 singboxTUN,
		"nftables-failclosed.conf":      netguard.GenerateNFTables(effectiveNode.Server, effectiveNode.Port, "0", 22, false),
		"iptables-failclosed.sh":        netguard.GenerateIPTablesScript(effectiveNode.Port, 22, false),
		"provision-guest.sh":            renderProvisionGuestSH(box),
		"Dockerfile":                    renderDockerfile(box),
		"docker-compose.yml":            renderDockerCompose(box),
		"lima.yaml":                     renderLimaYAML(box),
		"cloud-init/user-data.yaml":     renderCloudInitUserData(box),
		"cloud-init/meta-data.yaml":     fmt.Sprintf("instance-id: %s\nlocal-hostname: %s\n", box.ID, box.Fingerprint.Hostname),
		"cloud-init/network-config.yaml": renderCloudInitNetConfig(box),
		"chromium/policy.json":          profile.RenderChromiumPolicy(box.Locale, box.Fingerprint, box.LocalProxyPort),
		"chromium/Preferences":          profile.RenderChromiumPreferences(box.Locale, box.Fingerprint),
		"launch-browser.sh":             profile.RenderBrowserLaunchPOSIX(box),
		"launch-browser.ps1":            profile.RenderBrowserLaunchPowerShell(box),
		"start-wsl.ps1":                 renderStartWSLPS1(box),
		"start-qemu.sh":                 renderStartQEMUSH(box),
	}

	res := ProvisionResult{BoxID: box.ID, BundleDir: dir}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			return res, err
		}
		perm := os.FileMode(0o600)
		if strings.HasSuffix(rel, ".sh") {
			perm = 0o700
		}
		if err := os.WriteFile(full, []byte(content), perm); err != nil {
			return res, err
		}
		res.Files = append(res.Files, BundleFile{Path: rel, Size: len(content)})
	}
	return res, nil
}

// ReadBundleFiles loads generated bundle artifacts (redacting inline credentials if redact=true).
func ReadBundleFiles(bundleDir string, redact bool) ([]BundleFile, error) {
	var out []BundleFile
	err := filepath.WalkDir(bundleDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "chromium-profile" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(bundleDir, path)
		if err != nil {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		text := string(data)
		if redact {
			text = vault.Redact(text)
		}
		out = append(out, BundleFile{
			Path:    filepath.ToSlash(rel),
			Size:    len(data),
			Content: text,
		})
		return nil
	})
	return out, err
}

// ZipBundle creates an in-memory zip archive of the Box bundle for one-click download/deployment.
func ZipBundle(bundleDir string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := filepath.WalkDir(bundleDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && d.Name() == "chromium-profile" {
				return filepath.SkipDir
			}
			return err
		}
		rel, err := filepath.Rel(bundleDir, path)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fw, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		_, err = fw.Write(raw)
		return err
	})
	if err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// StartBox starts the Box runtime using its configured VM/container driver.
func StartBox(ctx context.Context, box store.Box, settings store.AppSettings) (string, error) {
	driver := box.Driver
	if driver == "" || driver == "auto" {
		driver = DetectCapabilities(settings).RecommendedDriver
	}
	if box.BundleDir == "" {
		return "", fmt.Errorf("box bundle not generated yet; run provision first")
	}
	switch driver {
	case "docker":
		cmd := exec.CommandContext(ctx, "docker", "compose", "-f", filepath.Join(box.BundleDir, "docker-compose.yml"), "-p", sanitizeProject(box.ID), "up", "-d", "--build")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("docker compose up failed: %w\n%s", err, string(out))
		}
		return "Docker Fail-Closed 双容器魔盒已启动 (proxy-gate + claude-box)\n" + string(out), nil
	case "lima":
		bin := "limactl"
		if settings.LimaPath != "" {
			bin = settings.LimaPath
		}
		cmd := exec.CommandContext(ctx, bin, "start", "--yes", "--name", sanitizeProject(box.ID), filepath.Join(box.BundleDir, "lima.yaml"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("limactl start failed: %w\n%s", err, string(out))
		}
		return "Lima Debian 隔离虚拟机已启动\n" + string(out), nil
	case "wsl2":
		if runtime.GOOS != "windows" {
			return "", fmt.Errorf("wsl2 driver is only available on Windows")
		}
		distro := "HaizhuVM-" + box.ID
		check := exec.CommandContext(ctx, "wsl.exe", "-d", distro, "--", "bash", "-lc", "echo ready")
		if out, err := check.CombinedOutput(); err == nil {
			return fmt.Sprintf("WSL2 发行版 %s 已唤醒: %s", distro, strings.TrimSpace(string(out))), nil
		}
		return "", fmt.Errorf("WSL2 发行版 %s 尚未导入，请先安装 WSL2 并运行 bundle 中的 start-wsl.ps1", distro)
	case "qemu":
		return "", fmt.Errorf("QEMU 镜像模式请下载 Debian Cloud Image 后执行 %s/start-qemu.sh", box.BundleDir)
	case "bundle":
		return fmt.Sprintf("当前宿主机未安装 Docker/Lima/WSL2，已切换为预装包模式。完整防泄露 VM 配置已生成于: %s（可导出 ZIP 部署到任意 Linux/macOS/Windows 主机）", box.BundleDir), nil
	default:
		return "", fmt.Errorf("unsupported driver %q", driver)
	}
}

// StopBox stops the running Box container/VM.
func StopBox(ctx context.Context, box store.Box, settings store.AppSettings) (string, error) {
	driver := box.Driver
	if driver == "" || driver == "auto" {
		driver = DetectCapabilities(settings).RecommendedDriver
	}
	switch driver {
	case "docker":
		cmd := exec.CommandContext(ctx, "docker", "compose", "-f", filepath.Join(box.BundleDir, "docker-compose.yml"), "-p", sanitizeProject(box.ID), "down")
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("docker compose down failed: %w", err)
		}
		return "Docker 魔盒已停止并释放网络命名空间", nil
	case "lima":
		bin := "limactl"
		if settings.LimaPath != "" {
			bin = settings.LimaPath
		}
		cmd := exec.CommandContext(ctx, bin, "stop", sanitizeProject(box.ID))
		out, err := cmd.CombinedOutput()
		if err != nil {
			return string(out), fmt.Errorf("limactl stop failed: %w", err)
		}
		return "Lima 虚拟机已安全关机", nil
	case "wsl2":
		if runtime.GOOS == "windows" {
			_ = exec.CommandContext(ctx, "wsl.exe", "--terminate", "HaizhuVM-"+box.ID).Run()
		}
		return "WSL2 发行版已停止", nil
	default:
		return "魔盒状态已置为 stopped", nil
	}
}

// LaunchIsolatedBrowser opens a sandboxed Chromium/Chrome instance using the Box's profile & proxy flags.
func LaunchIsolatedBrowser(box store.Box, settings store.AppSettings) (string, error) {
	if box.BundleDir == "" {
		return "", fmt.Errorf("请先为魔盒生成预装包 (Provision)")
	}
	browserCap := probeBrowser(settings.ChromiumPath)
	if !browserCap.Available {
		return "", fmt.Errorf("未找到 Chrome/Chromium/Edge，请在系统设置中配置浏览器路径")
	}
	profileDir := filepath.Join(box.BundleDir, "chromium-profile")
	defaultDir := filepath.Join(profileDir, "Default")
	if err := os.MkdirAll(defaultDir, 0o700); err != nil {
		return "", err
	}
	prefDst := filepath.Join(defaultDir, "Preferences")
	if _, err := os.Stat(prefDst); os.IsNotExist(err) {
		_ = os.WriteFile(prefDst, []byte(profile.RenderChromiumPreferences(box.Locale, box.Fingerprint)), 0o600)
	}
	args := []string{
		"--user-data-dir=" + profileDir,
		fmt.Sprintf("--proxy-server=socks5://127.0.0.1:%d", box.LocalProxyPort),
		"--host-resolver-rules=MAP * ~NOTFOUND , EXCLUDE 127.0.0.1",
		"--lang=" + box.Locale.BrowserLang,
		"--accept-lang=" + box.Locale.AcceptLanguage,
		fmt.Sprintf("--window-size=%d,%d", box.Fingerprint.BrowserWidth, box.Fingerprint.BrowserHeight),
		fmt.Sprintf("--force-device-scale-factor=%.2f", box.Fingerprint.DeviceScaleFactor),
		"--webrtc-ip-handling-policy=" + box.Fingerprint.WebRTCMode,
		"--enforce-webrtc-ip-permission-check",
		"--disable-quic",
		"--no-first-run",
		"--no-default-browser-check",
		"https://claude.ai",
	}
	cmd := exec.Command(browserCap.Path, args...)
	cmd.Env = append(os.Environ(),
		"TZ="+box.Locale.Timezone,
		"LANG="+box.Locale.Locale,
		"LANGUAGE="+box.Locale.LanguageEnv,
		"LC_ALL="+box.Locale.Locale,
	)
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动隔离浏览器失败: %w", err)
	}
	return fmt.Sprintf("已启动隔离浏览器 PID %d (代理 socks5://127.0.0.1:%d, 语言 %s, 时区 %s)",
		cmd.Process.Pid, box.LocalProxyPort, box.Locale.BrowserLang, box.Locale.Timezone), nil
}

func sanitizeProject(id string) string {
	s := strings.ToLower(id)
	s = strings.ReplaceAll(s, "_", "-")
	return "haizhu-" + s
}

func baseImageForOS(osFamily string) string {
	switch osFamily {
	case "debian12":
		return "debian:bookworm-slim"
	case "ubuntu24":
		return "ubuntu:24.04"
	default:
		return "debian:trixie-slim"
	}
}

func renderProvisionGuestSH(box store.Box) string {
	loc := box.Locale
	fp := box.Fingerprint
	fonts := strings.Join(loc.FontPackages, " ")
	if fonts == "" {
		fonts = "fonts-liberation fonts-dejavu-core"
	}
	claudeStep := "# Claude CLI preinstall skipped per profile setting."
	if box.PreinstallClaude {
		claudeStep = `echo "[5/7] Installing Node.js 22 LTS & @anthropic-ai/claude-code"
if ! command -v node >/dev/null 2>&1 || [ "$(node -v | sed 's/v//' | cut -d. -f1)" -lt 20 ]; then
  curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
  apt-get install -y -qq nodejs
fi
npm install -g @anthropic-ai/claude-code --no-audit --no-fund`
	}
	browserStep := "# Chromium preinstall skipped."
	if box.PreinstallBrowser {
		browserStep = `echo "[6/7] Installing Chromium & Managed WebRTC/Locale Policy"
apt-get install -y -qq chromium || apt-get install -y -qq chromium-browser || true`
	}
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# ==============================================================================
# HaizhuClaudeVM Pre-configured Native Guest Provisioner (v1.0.10bate)
# Box:      %s (%s)
# Region:   %s %s (%s)
# Timezone: %s
# Locale:   %s
# Hostname: %s | User: %s
# ==============================================================================
export DEBIAN_FRONTEND=noninteractive

echo "[1/7] Applying regional APT mirror & base utilities"
if [ -f /etc/apt/sources.list ] && [ -n "%s" ]; then
  sed -i -E 's|https?://deb\.debian\.org/debian|%s|g' /etc/apt/sources.list || true
fi
apt-get update -qq
apt-get install -y -qq ca-certificates curl git jq locales tzdata fontconfig sudo ripgrep procps iproute2 dnsutils nftables

echo "[2/7] Setting synthetic guest identity (hostname & machine-id)"
echo "%s" > /etc/hostname
if command -v hostnamectl >/dev/null 2>&1; then
  hostnamectl set-hostname "%s" 2>/dev/null || true
fi
grep -q "127.0.1.1" /etc/hosts && sed -i "s/^127\.0\.1\.1.*/127.0.1.1\t%s/" /etc/hosts || echo -e "127.0.1.1\t%s" >> /etc/hosts
echo "%s" > /etc/machine-id
mkdir -p /var/lib/dbus && ln -sf /etc/machine-id /var/lib/dbus/machine-id

echo "[3/7] Locking timezone (%s) & native locale (%s)"
ln -snf "/usr/share/zoneinfo/%s" /etc/localtime
echo "%s" > /etc/timezone
sed -i -E 's/^#\s*(%s UTF-8)/\1/' /etc/locale.gen
grep -qE '^%s UTF-8' /etc/locale.gen || echo '%s UTF-8' >> /etc/locale.gen
locale-gen "%s" || locale-gen

cat > /etc/default/locale <<'EOF'
LANG=%s
LANGUAGE=%s
LC_ALL=%s
LC_TIME=%s
LC_MONETARY=%s
LC_NUMERIC=%s
LC_PAPER=%s
EOF

cat > /etc/profile.d/haizhu-claude-locale.sh <<'EOF'
export TZ="%s"
export LANG="%s"
export LANGUAGE="%s"
export LC_ALL="%s"
export LC_TIME="%s"
export LC_MONETARY="%s"
export LC_NUMERIC="%s"
export LC_PAPER="%s"
export HTTP_PROXY="http://127.0.0.1:%d"
export HTTPS_PROXY="http://127.0.0.1:%d"
export ALL_PROXY="socks5h://127.0.0.1:%d"
export NO_PROXY="127.0.0.1,localhost,::1"
EOF
chmod 0644 /etc/profile.d/haizhu-claude-locale.sh

cat > /etc/default/keyboard <<'EOF'
XKBMODEL="pc105"
XKBLAYOUT="%s"
XKBVARIANT="%s"
XKBOPTIONS=""
BACKSPACE="guess"
EOF

echo "[4/7] Installing region-native fonts & disabling IPv6 leak"
apt-get install -y -qq %s 2>/dev/null || true
fc-cache -f || true
cat > /etc/sysctl.d/99-haizhu-claude-net.conf <<'EOF'
net.ipv6.conf.all.disable_ipv6 = 1
net.ipv6.conf.default.disable_ipv6 = 1
net.ipv6.conf.lo.disable_ipv6 = 0
EOF
sysctl --system >/dev/null 2>&1 || true

# Create non-root developer user matching region naming pool
if ! id -u "%s" >/dev/null 2>&1; then
  useradd -m -s /bin/bash -G sudo "%s"
  echo "%s ALL=(ALL) NOPASSWD:ALL" > "/etc/sudoers.d/%s"
  chmod 0440 "/etc/sudoers.d/%s"
fi

%s

%s

echo "[7/7] Writing Chromium managed policy & NTP config"
for pdir in /etc/chromium/policies/managed /etc/opt/chrome/policies/managed; do
  mkdir -p "$pdir"
  if [ -f /opt/haizhu/chromium/policy.json ]; then
    cp /opt/haizhu/chromium/policy.json "$pdir/haizhu-claude-vm.json"
  fi
done

if [ -d /etc/systemd ]; then
  mkdir -p /etc/systemd/timesyncd.conf.d
  cat > /etc/systemd/timesyncd.conf.d/99-haizhu-region.conf <<'EOF'
[Time]
NTP=%s
EOF
fi

echo "HaizhuClaudeVM guest provisioning complete! Region=%s TZ=%s LANG=%s"
`,
		box.Name, box.ID, loc.Flag, loc.CountryName, loc.RegionCode,
		loc.Timezone, loc.Locale, fp.Hostname, fp.Username,
		loc.APTMirror, loc.APTMirror,
		fp.Hostname, fp.Hostname, fp.Hostname, fp.Hostname, fp.MachineID,
		loc.Timezone, loc.Locale, loc.Timezone, loc.Timezone,
		loc.Locale, loc.Locale, loc.Locale, loc.Locale,
		loc.Locale, loc.LanguageEnv, loc.Locale, loc.LCTime, loc.LCMonetary, loc.LCNumeric, loc.LCPaper,
		loc.Timezone, loc.Locale, loc.LanguageEnv, loc.Locale, loc.LCTime, loc.LCMonetary, loc.LCNumeric, loc.LCPaper,
		box.LocalProxyPort, box.LocalProxyPort, box.LocalProxyPort,
		loc.KeyboardLayout, loc.KeyboardVar,
		fonts,
		fp.Username, fp.Username, fp.Username, fp.Username, fp.Username,
		claudeStep, browserStep,
		strings.Join(loc.NTPServers, " "),
		loc.RegionCode, loc.Timezone, loc.Locale,
	)
}

func renderDockerfile(box store.Box) string {
	loc := box.Locale
	fp := box.Fingerprint
	return fmt.Sprintf(`# HaizhuClaudeVM Isolated Claude Sandbox Image
# Box: %s | Region: %s | Locale: %s | TZ: %s
FROM %s

ENV DEBIAN_FRONTEND=noninteractive \
    TZ="%s" \
    LANG="%s" \
    LANGUAGE="%s" \
    LC_ALL="%s" \
    LC_TIME="%s" \
    LC_MONETARY="%s" \
    LC_NUMERIC="%s" \
    LC_PAPER="%s" \
    HTTP_PROXY="http://127.0.0.1:%d" \
    HTTPS_PROXY="http://127.0.0.1:%d" \
    ALL_PROXY="socks5h://127.0.0.1:%d" \
    NO_PROXY="127.0.0.1,localhost,::1"

COPY provision-guest.sh /opt/haizhu/provision-guest.sh
COPY chromium/policy.json /opt/haizhu/chromium/policy.json
COPY chromium/Preferences /opt/haizhu/chromium/Preferences

RUN chmod +x /opt/haizhu/provision-guest.sh && \
    unset HTTP_PROXY HTTPS_PROXY ALL_PROXY && \
    bash /opt/haizhu/provision-guest.sh && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

USER %s
WORKDIR /home/%s/workspace
CMD ["sleep", "infinity"]
`,
		box.Name, loc.RegionCode, loc.Locale, loc.Timezone,
		baseImageForOS(fp.OSFamily),
		loc.Timezone, loc.Locale, loc.LanguageEnv, loc.Locale,
		loc.LCTime, loc.LCMonetary, loc.LCNumeric, loc.LCPaper,
		box.LocalProxyPort, box.LocalProxyPort, box.LocalProxyPort,
		fp.Username, fp.Username,
	)
}

func renderDockerCompose(box store.Box) string {
	coreImage := "metacubex/mihomo:latest"
	coreMount := "./mihomo.yaml:/root/.config/mihomo/config.yaml:ro"
	coreCmd := ""
	if box.ProxyCore == "sing-box" {
		coreImage = "ghcr.io/sagernet/sing-box:latest"
		coreMount = "./sing-box.json:/etc/sing-box/config.json:ro"
		coreCmd = "    command: [\"run\", \"-c\", \"/etc/sing-box/config.json\"]\n"
	}
	var mounts strings.Builder
	mounts.WriteString(fmt.Sprintf("      - ./workspace:/home/%s/workspace\n", box.Fingerprint.Username))
	for i, folder := range box.SharedFolders {
		if strings.TrimSpace(folder) != "" {
			mounts.WriteString(fmt.Sprintf("      - %s:/home/%s/shared-%d\n", folder, box.Fingerprint.Username, i+1))
		}
	}
	return fmt.Sprintf(`# HaizhuClaudeVM Fail-Closed Two-Container Sandbox
# All traffic inside claude-box shares proxy-gate's network namespace.
# Zero direct internet path exists if proxy-gate stops or fails exit validation.
services:
  proxy-gate:
    image: %s
    container_name: haizhu-gate-%s
    hostname: %s
    mac_address: "%s"
    restart: unless-stopped
    cap_add:
      - NET_ADMIN
    devices:
      - /dev/net/tun:/dev/net/tun
    sysctls:
      - net.ipv6.conf.all.disable_ipv6=1
      - net.ipv6.conf.default.disable_ipv6=1
    ports:
      - "127.0.0.1:%d:%d"
    volumes:
      - %s
%s
  claude-box:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: haizhu-box-%s
    network_mode: "service:proxy-gate"
    depends_on:
      - proxy-gate
    restart: unless-stopped
    cpus: %d
    mem_limit: %dm
    environment:
      - TZ=%s
      - LANG=%s
      - LANGUAGE=%s
      - LC_ALL=%s
    volumes:
%s`,
		coreImage, box.ID, box.Fingerprint.Hostname, box.Fingerprint.MACAddress,
		box.LocalProxyPort, box.LocalProxyPort, coreMount, coreCmd,
		box.ID, maxInt(box.CPUs, 2), maxInt(box.MemoryMB, 2048),
		box.Locale.Timezone, box.Locale.Locale, box.Locale.LanguageEnv, box.Locale.Locale,
		mounts.String(),
	)
}

func renderLimaYAML(box store.Box) string {
	return fmt.Sprintf(`# HaizhuClaudeVM Lima Isolated VM Spec (%s)
vmType: "vz"
rosetta:
  enabled: false
images:
  - location: "https://cloud.debian.org/images/cloud/trixie/daily/latest/debian-13-genericcloud-amd64.qcow2"
    arch: "x86_64"
  - location: "https://cloud.debian.org/images/cloud/trixie/daily/latest/debian-13-genericcloud-arm64.qcow2"
    arch: "aarch64"
cpus: %d
memory: "%dMiB"
disk: "%dGiB"
containerd:
  system: false
  user: false
env:
  TZ: "%s"
  LANG: "%s"
  LANGUAGE: "%s"
  LC_ALL: "%s"
provision:
  - mode: system
    script: |
      #!/usr/bin/env bash
      set -eux
      mkdir -p /opt/haizhu
      # Mount & execute generated provision-guest.sh after transferring bundle
      echo "Hostname target: %s | Locale: %s | TZ: %s"
      ln -snf "/usr/share/zoneinfo/%s" /etc/localtime
      echo "%s" > /etc/timezone
`,
		box.Locale.RegionCode, maxInt(box.CPUs, 2), maxInt(box.MemoryMB, 2048), maxInt(box.DiskGB, 20),
		box.Locale.Timezone, box.Locale.Locale, box.Locale.LanguageEnv, box.Locale.Locale,
		box.Fingerprint.Hostname, box.Locale.Locale, box.Locale.Timezone,
		box.Locale.Timezone, box.Locale.Timezone,
	)
}

func renderCloudInitUserData(box store.Box) string {
	return fmt.Sprintf(`#cloud-config
# HaizhuClaudeVM cloud-init — %s (%s)
hostname: %s
fqdn: %s.local
manage_etc_hosts: true
timezone: %s
locale: %s
keyboard:
  layout: %s
  variant: "%s"
ntp:
  enabled: true
  servers:
    - %s
users:
  - name: %s
    gecos: "%s"
    groups: [sudo]
    shell: /bin/bash
    sudo: ["ALL=(ALL) NOPASSWD:ALL"]
package_update: true
packages:
  - ca-certificates
  - curl
  - git
  - jq
  - locales
  - tzdata
  - fontconfig
  - ripgrep
  - nftables
write_files:
  - path: /etc/machine-id
    permissions: '0444'
    content: |
      %s
  - path: /etc/sysctl.d/99-haizhu-claude-net.conf
    permissions: '0644'
    content: |
      net.ipv6.conf.all.disable_ipv6 = 1
      net.ipv6.conf.default.disable_ipv6 = 1
  - path: /etc/profile.d/haizhu-claude-locale.sh
    permissions: '0644'
    content: |
      export TZ="%s"
      export LANG="%s"
      export LANGUAGE="%s"
      export LC_ALL="%s"
      export HTTP_PROXY="http://127.0.0.1:%d"
      export HTTPS_PROXY="http://127.0.0.1:%d"
      export ALL_PROXY="socks5h://127.0.0.1:%d"
      export NO_PROXY="127.0.0.1,localhost,::1"
runcmd:
  - [sysctl, --system]
  - [locale-gen, "%s"]
  - [update-locale, "LANG=%s", "LC_ALL=%s", "LANGUAGE=%s"]
`,
		box.Name, box.Locale.RegionCode,
		box.Fingerprint.Hostname, box.Fingerprint.Hostname,
		box.Locale.Timezone, box.Locale.Locale,
		box.Locale.KeyboardLayout, box.Locale.KeyboardVar,
		strings.Join(box.Locale.NTPServers, "\n    - "),
		box.Fingerprint.Username, box.Fingerprint.Username,
		box.Fingerprint.MachineID,
		box.Locale.Timezone, box.Locale.Locale, box.Locale.LanguageEnv, box.Locale.Locale,
		box.LocalProxyPort, box.LocalProxyPort, box.LocalProxyPort,
		box.Locale.Locale, box.Locale.Locale, box.Locale.Locale, box.Locale.LanguageEnv,
	)
}

func renderCloudInitNetConfig(box store.Box) string {
	return fmt.Sprintf(`version: 2
ethernets:
  id0:
    match:
      name: "en*|eth*"
    macaddress: "%s"
    dhcp4: true
    dhcp6: false
    accept-ra: false
    nameservers:
      addresses: [127.0.0.1]
`, box.Fingerprint.MACAddress)
}

func renderStartWSLPS1(box store.Box) string {
	return fmt.Sprintf(`# HaizhuClaudeVM Windows WSL2 Isolated Distro Importer
param(
    [string]$RootfsTar = ".\debian-rootfs.tar.gz"
)
$DistroName = "HaizhuVM-%s"
$InstallDir = Join-Path $PSScriptRoot "wsl-disk"
if (-not (Test-Path $RootfsTar)) {
    Write-Host "请先准备 Debian 13/12 rootfs.tar.gz，或通过参数 -RootfsTar 指定路径。" -ForegroundColor Yellow
    exit 1
}
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
wsl --import $DistroName $InstallDir $RootfsTar --version 2
$ScriptWSL = wsl -d $DistroName wslpath -u ($PSScriptRoot -replace '\\','/')
wsl -d $DistroName -u root bash "$ScriptWSL/provision-guest.sh"
Write-Host "WSL2 魔盒 $DistroName 初始化完成！运行: wsl -d $DistroName -u %s" -ForegroundColor Green
`, box.ID, box.Fingerprint.Username)
}

func renderStartQEMUSH(box store.Box) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# HaizhuClaudeVM QEMU Boot Script — %s (%s)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE_IMG="${BASE_IMG:-${SCRIPT_DIR}/debian-13-genericcloud-amd64.qcow2}"
DISK_IMG="${SCRIPT_DIR}/disk.qcow2"
SEED_ISO="${SCRIPT_DIR}/seed.iso"

if [ ! -f "$BASE_IMG" ]; then
  echo "Base cloud image missing: $BASE_IMG"
  echo "Download from https://cloud.debian.org/images/cloud/trixie/daily/latest/"
  exit 1
fi

[ -f "$DISK_IMG" ] || qemu-img create -f qcow2 -F qcow2 -b "$BASE_IMG" "$DISK_IMG" %dG

if command -v cloud-localds >/dev/null 2>&1; then
  cloud-localds -N "${SCRIPT_DIR}/cloud-init/network-config.yaml" "$SEED_ISO" \
    "${SCRIPT_DIR}/cloud-init/user-data.yaml" "${SCRIPT_DIR}/cloud-init/meta-data.yaml"
fi

ACCEL="tcg"
[ -e /dev/kvm ] && ACCEL="kvm"

exec qemu-system-x86_64 \
  -name "%s" \
  -machine type=q35,accel="$ACCEL" \
  -cpu max \
  -smp %d \
  -m %d \
  -drive file="$DISK_IMG",if=virtio,format=qcow2 \
  -drive file="$SEED_ISO",if=virtio,media=cdrom,readonly=on \
  -netdev user,id=net0,hostfwd=tcp:127.0.0.1:%d-:22 \
  -device virtio-net-pci,netdev=net0,mac="%s" \
  -nographic
`,
		box.Name, box.Locale.RegionCode, maxInt(box.DiskGB, 20),
		box.ID, maxInt(box.CPUs, 2), maxInt(box.MemoryMB, 2048),
		box.LocalProxyPort+2000, box.Fingerprint.MACAddress,
	)
}

func maxInt(v, minVal int) int {
	if v < minVal {
		return minVal
	}
	return v
}
