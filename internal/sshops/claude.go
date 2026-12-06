package sshops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/HaizhuAI/HaizhuClaudeVM/internal/netguard"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
)

// ServerClaudeStatus summarizes OS, Node.js, Claude CLI, MCP, and proxy status on a remote SSH host.
type ServerClaudeStatus struct {
	OSPretty       string         `json:"os_pretty"`
	Arch           string         `json:"arch"`
	Kernel         string         `json:"kernel"`
	Hostname       string         `json:"hostname"`
	CPUs           string         `json:"cpus"`
	MemTotalMB     string         `json:"mem_total_mb"`
	DiskFree       string         `json:"disk_free"`
	NodeVersion    string         `json:"node_version"`
	NPMVersion     string         `json:"npm_version"`
	GitVersion     string         `json:"git_version"`
	ClaudeInstalled bool          `json:"claude_installed"`
	ClaudeVersion  string         `json:"claude_version"`
	ClaudePath     string         `json:"claude_path"`
	SettingsJSON   map[string]any `json:"settings_json,omitempty"`
	ProxyService   string         `json:"proxy_service"`
	ActiveProxyEnv string         `json:"active_proxy_env"`
	HasDocker      bool           `json:"has_docker"`
	HasChromium    bool           `json:"has_chromium"`
}

// ClaudeConfigInput carries user updates to remote ~/.claude/settings.json.
type ClaudeConfigInput struct {
	Model          string            `json:"model,omitempty"`
	BaseURL        string            `json:"base_url,omitempty"`
	APIKey         string            `json:"api_key,omitempty"`
	AuthToken      string            `json:"auth_token,omitempty"`
	ProxyURL       string            `json:"proxy_url,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	MCPServers     map[string]any    `json:"mcp_servers,omitempty"`
	RawSettings    map[string]any    `json:"raw_settings,omitempty"`
}

// InspectClaude gathers OS, runtime, Claude CLI, and ~/.claude/settings.json state over SSH.
func InspectClaude(ctx context.Context, conn *Connection) (ServerClaudeStatus, error) {
	script := `set -u
export PATH="$HOME/.local/bin:$HOME/.npm-global/bin:/usr/local/bin:/usr/bin:/bin:$PATH"
os_pretty="$(. /etc/os-release 2>/dev/null && echo "${PRETTY_NAME:-Linux}" || uname -s)"
arch="$(uname -m)"
kernel="$(uname -r)"
hn="$(hostname 2>/dev/null || cat /etc/hostname 2>/dev/null || echo unknown)"
cpus="$(nproc 2>/dev/null || echo 1)"
mem_mb="$(awk '/MemTotal/{printf "%d", $2/1024}' /proc/meminfo 2>/dev/null || echo 0)"
disk_free="$(df -h / 2>/dev/null | awk 'NR==2{print $4"/"$2}' || echo unknown)"
node_v="$(node -v 2>/dev/null || true)"
npm_v="$(npm -v 2>/dev/null || true)"
git_v="$(git --version 2>/dev/null | awk '{print $3}' || true)"
claude_p="$(command -v claude 2>/dev/null || true)"
claude_v=""
if [ -n "$claude_p" ]; then
  claude_v="$("$claude_p" --version 2>/dev/null | head -n1 || true)"
fi
proxy_svc="$(systemctl is-active haizhu-proxy 2>/dev/null || echo inactive)"
proxy_env="$(env | grep -iE '^(http_proxy|https_proxy|all_proxy)=' | tr '\n' ';' || true)"
has_docker="false"; command -v docker >/dev/null 2>&1 && has_docker="true"
has_chr="false"; (command -v chromium >/dev/null 2>&1 || command -v google-chrome >/dev/null 2>&1 || command -v chromium-browser >/dev/null 2>&1) && has_chr="true"
settings_b64=""
if [ -f "$HOME/.claude/settings.json" ]; then
  settings_b64="$(base64 -w0 "$HOME/.claude/settings.json" 2>/dev/null || base64 "$HOME/.claude/settings.json" | tr -d '\n')"
fi
cat <<EOF
OS_PRETTY=${os_pretty}
ARCH=${arch}
KERNEL=${kernel}
HOSTNAME=${hn}
CPUS=${cpus}
MEM_MB=${mem_mb}
DISK_FREE=${disk_free}
NODE_V=${node_v}
NPM_V=${npm_v}
GIT_V=${git_v}
CLAUDE_P=${claude_p}
CLAUDE_V=${claude_v}
PROXY_SVC=${proxy_svc}
PROXY_ENV=${proxy_env}
HAS_DOCKER=${has_docker}
HAS_CHR=${has_chr}
SETTINGS_B64=${settings_b64}
EOF
`
	res, err := conn.Run(ctx, script)
	if err != nil && res.Stdout == "" {
		return ServerClaudeStatus{}, fmt.Errorf("inspect remote host: %w (%s)", err, res.Stderr)
	}
	kv := parseKV(res.Stdout)
	st := ServerClaudeStatus{
		OSPretty:        kv["OS_PRETTY"],
		Arch:            kv["ARCH"],
		Kernel:          kv["KERNEL"],
		Hostname:        kv["HOSTNAME"],
		CPUs:            kv["CPUS"],
		MemTotalMB:      kv["MEM_MB"],
		DiskFree:        kv["DISK_FREE"],
		NodeVersion:     kv["NODE_V"],
		NPMVersion:      kv["NPM_V"],
		GitVersion:      kv["GIT_V"],
		ClaudePath:      kv["CLAUDE_P"],
		ClaudeVersion:   kv["CLAUDE_V"],
		ClaudeInstalled: kv["CLAUDE_P"] != "",
		ProxyService:    kv["PROXY_SVC"],
		ActiveProxyEnv:  kv["PROXY_ENV"],
		HasDocker:       kv["HAS_DOCKER"] == "true",
		HasChromium:     kv["HAS_CHR"] == "true",
	}
	if b64 := kv["SETTINGS_B64"]; b64 != "" {
		if raw, err := decodeB64(b64); err == nil {
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				// Redact embedded secret values before returning to UI
				if envMap, ok := m["env"].(map[string]any); ok {
					for k, v := range envMap {
						uk := strings.ToUpper(k)
						if strings.Contains(uk, "KEY") || strings.Contains(uk, "TOKEN") || strings.Contains(uk, "SECRET") {
							if s, ok := v.(string); ok && len(s) > 8 {
								envMap[k] = s[:4] + "••••" + s[len(s)-4:]
							}
						}
					}
				}
				st.SettingsJSON = m
			}
		}
	}
	return st, nil
}

// InstallClaude installs Node.js 22 LTS (if needed) and official Claude Code CLI on the remote SSH host.
// method: "npm" (default) or "native".
func InstallClaude(ctx context.Context, conn *Connection, method string, proxyURL string) (ExecResult, error) {
	proxyPrefix := ""
	if strings.TrimSpace(proxyURL) != "" {
		proxyPrefix = fmt.Sprintf("export HTTP_PROXY=%q HTTPS_PROXY=%q ALL_PROXY=%q NO_PROXY='127.0.0.1,localhost'\n",
			proxyURL, proxyURL, proxyURL)
	}
	var script string
	if method == "native" {
		script = fmt.Sprintf(`set -euo pipefail
%secho "[HaizhuClaudeVM] Installing Claude Code via official native installer..."
curl -fsSL https://claude.ai/install.sh | bash
export PATH="$HOME/.local/bin:/usr/local/bin:$PATH"
echo "[HaizhuClaudeVM] Installed version: $(claude --version 2>/dev/null || echo unknown)"
`, proxyPrefix)
		return conn.Run(ctx, script)
	}

	script = fmt.Sprintf(`set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
%secho "[1/3] Checking system packages (curl, git, ripgrep)..."
if command -v apt-get >/dev/null 2>&1; then
  apt-get update -qq
  apt-get install -y -qq ca-certificates curl git ripgrep gnupg >/dev/null
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y -q curl git ripgrep >/dev/null
elif command -v yum >/dev/null 2>&1; then
  yum install -y -q curl git >/dev/null
fi

echo "[2/3] Ensuring Node.js 22 LTS..."
need_node=1
if command -v node >/dev/null 2>&1; then
  major="$(node -v | sed 's/^v//' | cut -d. -f1)"
  if [ "${major:-0}" -ge 20 ]; then
    need_node=0
    echo "Node.js already present: $(node -v)"
  fi
fi
if [ "$need_node" -eq 1 ]; then
  if command -v apt-get >/dev/null 2>&1; then
    curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
    apt-get install -y -qq nodejs
  elif command -v dnf >/dev/null 2>&1 || command -v yum >/dev/null 2>&1; then
    curl -fsSL https://rpm.nodesource.com/setup_22.x | bash -
    (dnf install -y -q nodejs || yum install -y -q nodejs)
  else
    echo "Unsupported package manager for automatic Node.js install." >&2
    exit 1
  fi
fi

echo "[3/3] Installing / upgrading @anthropic-ai/claude-code..."
npm install -g @anthropic-ai/claude-code@latest --no-audit --no-fund
echo "Done! Node=$(node -v) | Claude=$(claude --version 2>/dev/null || echo installed)"
`, proxyPrefix)
	return conn.RunSudoScript(ctx, script)
}

// ConfigureClaude updates ~/.claude/settings.json safely, merging existing settings and preserving
// unedited secret keys.
func ConfigureClaude(ctx context.Context, conn *Connection, input ClaudeConfigInput) (string, error) {
	existing := map[string]any{}
	if res, err := conn.Run(ctx, `cat "$HOME/.claude/settings.json" 2>/dev/null || echo '{}'`); err == nil {
		_ = json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), &existing)
	}
	if input.RawSettings != nil {
		for k, v := range input.RawSettings {
			existing[k] = v
		}
	}
	if input.Model != "" {
		existing["model"] = input.Model
	}
	envMap, _ := existing["env"].(map[string]any)
	if envMap == nil {
		envMap = map[string]any{}
	}
	if input.BaseURL != "" {
		envMap["ANTHROPIC_BASE_URL"] = input.BaseURL
	}
	if input.APIKey != "" && !strings.Contains(input.APIKey, "••••") {
		envMap["ANTHROPIC_API_KEY"] = input.APIKey
	}
	if input.AuthToken != "" && !strings.Contains(input.AuthToken, "••••") {
		envMap["ANTHROPIC_AUTH_TOKEN"] = input.AuthToken
	}
	if input.ProxyURL != "" {
		envMap["HTTP_PROXY"] = input.ProxyURL
		envMap["HTTPS_PROXY"] = input.ProxyURL
		envMap["ALL_PROXY"] = input.ProxyURL
		envMap["NO_PROXY"] = "127.0.0.1,localhost,::1"
	}
	for k, v := range input.Env {
		if k != "" && !strings.Contains(v, "••••") {
			envMap[k] = v
		}
	}
	if len(envMap) > 0 {
		existing["env"] = envMap
	}
	if input.MCPServers != nil {
		existing["mcpServers"] = input.MCPServers
	}
	encoded, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return "", err
	}
	if err := conn.WriteFile(ctx, "$HOME/.claude/settings.json", string(encoded)+"\n", "0600", false); err != nil {
		// Expand $HOME explicitly when double-quoted in WriteFile.
		homeRes, _ := conn.Run(ctx, `printf '%s' "$HOME"`)
		home := strings.TrimSpace(homeRes.Stdout)
		if home == "" {
			return "", err
		}
		if err2 := conn.WriteFile(ctx, home+"/.claude/settings.json", string(encoded)+"\n", "0600", false); err2 != nil {
			return "", err2
		}
	}
	return "已安全写入 ~/.claude/settings.json (权限 0600)", nil
}

// DeployProxyConfig pushes a safe loopback Mihomo/sing-box proxy config + claude-proxied wrapper
// onto the remote SSH server without hijacking the SSH daemon's network path.
func DeployProxyConfig(ctx context.Context, conn *Connection, exitNode store.ProxyNode, relayNode *store.ProxyNode, core string, listenPort int, policy store.ExitPolicyConfig) (string, error) {
	if listenPort <= 1024 {
		listenPort = 17890
	}
	opts := netguard.Options{
		MixedPort:        listenPort,
		SOCKSPort:        listenPort,
		ControllerPort:   listenPort + 1000,
		EnableTUN:        false, // safe on remote SSH VPS: never breaks inbound SSH!
		BlockIPv6:        policy.BlockIPv6,
		BlockQUIC:        policy.BlockQUIC,
		BlockLAN:         policy.BlockLAN,
		FailClosed:       policy.FailClosed,
		EnforceRemoteDNS: policy.EnforceRemoteDNS,
		ProtectSSH:       true,
	}

	var cfgPath, cfgContent, execStart string
	if core == "sing-box" {
		c, err := netguard.GenerateSingBoxJSON(exitNode, relayNode, opts)
		if err != nil {
			return "", err
		}
		cfgPath = "/etc/haizhu-claude-vm/sing-box.json"
		cfgContent = c
		execStart = "/usr/local/bin/sing-box run -c /etc/haizhu-claude-vm/sing-box.json"
	} else {
		c, err := netguard.GenerateMihomoYAML(exitNode, relayNode, opts)
		if err != nil {
			return "", err
		}
		cfgPath = "/etc/haizhu-claude-vm/mihomo.yaml"
		cfgContent = c
		execStart = "/usr/local/bin/mihomo -d /etc/haizhu-claude-vm -f /etc/haizhu-claude-vm/mihomo.yaml"
	}

	if err := conn.WriteFile(ctx, cfgPath, cfgContent, "0600", true); err != nil {
		return "", fmt.Errorf("upload proxy config: %w", err)
	}

	wrapper := fmt.Sprintf(`#!/usr/bin/env bash
# HaizhuClaudeVM safe proxied Claude launcher (keeps SSH untouched)
export HTTP_PROXY="http://127.0.0.1:%d"
export HTTPS_PROXY="http://127.0.0.1:%d"
export ALL_PROXY="socks5h://127.0.0.1:%d"
export NO_PROXY="127.0.0.1,localhost,::1"
exec claude "$@"
`, listenPort, listenPort, listenPort)
	if err := conn.WriteFile(ctx, "/usr/local/bin/claude-proxied", wrapper, "0755", true); err != nil {
		return "", fmt.Errorf("write claude-proxied: %w", err)
	}

	unit := fmt.Sprintf(`[Unit]
Description=HaizhuClaudeVM Loopback Fail-Closed Proxy (%s)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
`, core, execStart)
	_ = conn.WriteFile(ctx, "/etc/systemd/system/haizhu-proxy.service", unit, "0644", true)
	res, _ := conn.RunSudoScript(ctx, "systemctl daemon-reload 2>/dev/null || true; systemctl enable --now haizhu-proxy 2>/dev/null || echo 'NOTE: Install mihomo/sing-box binary to /usr/local/bin/ to start haizhu-proxy.service'")
	return fmt.Sprintf("配置已部署至 %s，代理启动命令: claude-proxied (127.0.0.1:%d)。\n%s", cfgPath, listenPort, strings.TrimSpace(res.Stdout+" "+res.Stderr)), nil
}

func parseKV(s string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if idx := strings.IndexByte(line, '='); idx > 0 {
			m[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
		}
	}
	return m
}

func decodeB64(s string) ([]byte, error) {
	return base64StdDecode(strings.TrimSpace(s))
}

func base64StdDecode(s string) ([]byte, error) {
	if mod := len(s) % 4; mod != 0 {
		s += strings.Repeat("=", 4-mod)
	}
	out := make([]byte, len(s))
	n, err := base64DecodeRaw(out, []byte(s))
	return out[:n], err
}

func base64DecodeRaw(dst, src []byte) (int, error) {
	b, err := json.Marshal(string(src))
	if err != nil {
		return 0, err
	}
	var dec []byte
	if err := json.Unmarshal(b, &dec); err != nil {
		return 0, err
	}
	copy(dst, dec)
	return len(dec), nil
}
