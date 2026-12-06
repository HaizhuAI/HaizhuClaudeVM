package audit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/profile"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/sshops"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

// FixAction describes one atomic remediation step previewed in Dry-Run.
type FixAction struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Files       []string `json:"files"`
	Commands    string   `json:"commands"`
	Risk        string   `json:"risk"` // low | medium | high
	Warning     string   `json:"warning,omitempty"`
}

// FixPlan represents a complete Dry-Run plan with backup script & rollback instructions.
type FixPlan struct {
	SnapshotID string      `json:"snapshot_id"`
	BackupDir  string      `json:"backup_dir"`
	RegionCode string      `json:"region_code"`
	Timezone   string      `json:"timezone"`
	Locale     string      `json:"locale"`
	Actions    []FixAction `json:"actions"`
	FullScript string      `json:"full_script"`
}

// FixResult returns execution output plus before/after audit scores.
type FixResult struct {
	SnapshotID  string                  `json:"snapshot_id"`
	BackupDir   string                  `json:"backup_dir"`
	Success     bool                    `json:"success"`
	Log         string                  `json:"log"`
	BeforeScore int                     `json:"before_score"`
	AfterScore  int                     `json:"after_score"`
	Record      store.RemediationRecord `json:"record"`
	AfterAudit  *store.AuditReport      `json:"after_audit,omitempty"`
}

// BuildFixPlan constructs a safe, transparent, snapshot-backed remediation script
// for the requested fix IDs (e.g. timezone, locale, lc_formats, ntp, ipv6_disable,
// dns_align, keyboard, fonts, hostname, machine_id, chromium_policy, apt_mirror, claude_install).
func BuildFixPlan(items []string, preset region.Preset, customHostname string) FixPlan {
	snapID := time.Now().UTC().Format("20060102-150405")
	backupDir := "/var/backups/haizhu-claude-vm/" + snapID

	// Deduplicate while preserving deterministic order
	wanted := map[string]bool{}
	for _, it := range items {
		k := strings.TrimSpace(strings.ToLower(it))
		if k != "" {
			wanted[k] = true
		}
	}
	if len(wanted) == 0 || wanted["all"] {
		for _, k := range []string{"timezone", "locale", "lc_formats", "ntp", "ipv6_disable", "keyboard", "fonts", "chromium_policy"} {
			wanted[k] = true
		}
	}

	var actions []FixAction
	add := func(a FixAction) { actions = append(actions, a) }

	if wanted["timezone"] {
		add(FixAction{
			ID:          "timezone",
			Title:       "对齐系统时区",
			Description: fmt.Sprintf("设置系统时区为 %s，同步 /etc/timezone、/etc/localtime 与 /etc/profile.d", preset.Timezone),
			Files:       []string{"/etc/timezone", "/etc/localtime", "/etc/profile.d/haizhu-claude-locale.sh"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:timezone] -> %s"
backup_file /etc/timezone
backup_file /etc/profile.d/haizhu-claude-locale.sh
readlink -f /etc/localtime > "$BACKUP_DIR/localtime.target" 2>/dev/null || true
if command -v timedatectl >/dev/null 2>&1; then
  timedatectl set-timezone '%s' || true
fi
ln -snf '/usr/share/zoneinfo/%s' /etc/localtime
echo '%s' > /etc/timezone
touch /etc/profile.d/haizhu-claude-locale.sh
grep -v '^export TZ=' /etc/profile.d/haizhu-claude-locale.sh > /tmp/.hz_loc && mv /tmp/.hz_loc /etc/profile.d/haizhu-claude-locale.sh
echo 'export TZ="%s"' >> /etc/profile.d/haizhu-claude-locale.sh
chmod 0644 /etc/profile.d/haizhu-claude-locale.sh`,
				preset.Timezone, preset.Timezone, preset.Timezone, preset.Timezone, preset.Timezone),
		})
	}

	if wanted["locale"] || wanted["lc_formats"] {
		add(FixAction{
			ID:          "locale",
			Title:       "生成并对齐系统语言与区域格式",
			Description: fmt.Sprintf("启用 %s (%s)，同步 LANG / LC_ALL / LANGUAGE / LC_TIME / LC_MONETARY / LC_PAPER", preset.Locale, preset.LanguageEnv),
			Files:       []string{"/etc/locale.gen", "/etc/default/locale", "/etc/locale.conf", "/etc/profile.d/haizhu-claude-locale.sh"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:locale] -> %s (%s)"
backup_file /etc/locale.gen
backup_file /etc/default/locale
backup_file /etc/locale.conf
backup_file /etc/profile.d/haizhu-claude-locale.sh
if command -v apt-get >/dev/null 2>&1 && ! command -v locale-gen >/dev/null 2>&1; then
  apt-get update -qq && apt-get install -y -qq locales >/dev/null
fi
if [ -f /etc/locale.gen ]; then
  sed -i -E 's/^#\s*(%s UTF-8)/\1/' /etc/locale.gen
  grep -qE '^%s UTF-8' /etc/locale.gen || echo '%s UTF-8' >> /etc/locale.gen
  locale-gen '%s' || locale-gen
elif command -v localedef >/dev/null 2>&1; then
  localedef -c -f UTF-8 -i "$(echo '%s' | cut -d. -f1)" '%s' 2>/dev/null || true
fi
cat > /etc/default/locale <<'HZEOF'
LANG=%s
LANGUAGE=%s
LC_ALL=%s
LC_TIME=%s
LC_MONETARY=%s
LC_NUMERIC=%s
LC_PAPER=%s
HZEOF
cp /etc/default/locale /etc/locale.conf
if command -v localectl >/dev/null 2>&1; then
  localectl set-locale "LANG=%s" "LC_TIME=%s" "LC_MONETARY=%s" "LC_NUMERIC=%s" "LC_PAPER=%s" 2>/dev/null || true
fi
cat > /etc/profile.d/haizhu-claude-locale.sh <<'HZEOF'
export TZ="%s"
export LANG="%s"
export LANGUAGE="%s"
export LC_ALL="%s"
export LC_TIME="%s"
export LC_MONETARY="%s"
export LC_NUMERIC="%s"
export LC_PAPER="%s"
HZEOF
chmod 0644 /etc/profile.d/haizhu-claude-locale.sh`,
				preset.Locale, preset.LanguageEnv,
				preset.Locale, preset.Locale, preset.Locale, preset.Locale,
				preset.Locale, preset.Locale,
				preset.Locale, preset.LanguageEnv, preset.Locale, preset.LCTime, preset.LCMonetary, preset.LCNumeric, preset.LCPaper,
				preset.Locale, preset.LCTime, preset.LCMonetary, preset.LCNumeric, preset.LCPaper,
				preset.Timezone, preset.Locale, preset.LanguageEnv, preset.Locale, preset.LCTime, preset.LCMonetary, preset.LCNumeric, preset.LCPaper),
		})
	}

	if wanted["ntp"] {
		ntpList := strings.Join(preset.NTPServers, " ")
		add(FixAction{
			ID:          "ntp",
			Title:       "配置区域 NTP 时间同步",
			Description: fmt.Sprintf("配置 %s 并强制启用系统时间同步", ntpList),
			Files:       []string{"/etc/systemd/timesyncd.conf.d/99-haizhu-region.conf"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:ntp] -> %s"
backup_file /etc/systemd/timesyncd.conf.d/99-haizhu-region.conf
if [ -d /etc/systemd ]; then
  mkdir -p /etc/systemd/timesyncd.conf.d
  cat > /etc/systemd/timesyncd.conf.d/99-haizhu-region.conf <<'HZEOF'
[Time]
NTP=%s
FallbackNTP=pool.ntp.org
HZEOF
  systemctl restart systemd-timesyncd 2>/dev/null || true
  timedatectl set-ntp true 2>/dev/null || true
fi
if command -v chronyc >/dev/null 2>&1; then
  chronyc -a makestep 2>/dev/null || true
fi`, ntpList, ntpList),
		})
	}

	if wanted["ipv6_disable"] {
		add(FixAction{
			ID:          "ipv6_disable",
			Title:       "禁用非回环 IPv6 防止直连泄露",
			Description: "持久化禁用 IPv6 协议栈（不影响 IPv4 SSH 管理连接）",
			Files:       []string{"/etc/sysctl.d/99-haizhu-claude-net.conf"},
			Risk:        "medium",
			Warning:     "请确认你是通过 IPv4 或 Cloudflare Tunnel 连接此 SSH 服务器，切勿在纯 IPv6 VPS 上启用。",
			Commands: `echo "[FIX:ipv6_disable] -> disable_ipv6=1"
backup_file /etc/sysctl.d/99-haizhu-claude-net.conf
cat > /etc/sysctl.d/99-haizhu-claude-net.conf <<'HZEOF'
net.ipv6.conf.all.disable_ipv6 = 1
net.ipv6.conf.default.disable_ipv6 = 1
net.ipv6.conf.lo.disable_ipv6 = 0
HZEOF
sysctl -p /etc/sysctl.d/99-haizhu-claude-net.conf 2>/dev/null || sysctl --system >/dev/null 2>&1 || true`,
		})
	}

	if wanted["dns_align"] {
		add(FixAction{
			ID:          "dns_align",
			Title:       "对齐安全上游 DNS",
			Description: "替换为 1.1.1.1 / 8.8.8.8 / 9.9.9.9，消除大陆/宿主 DNS 泄露",
			Files:       []string{"/etc/resolv.conf", "/etc/systemd/resolved.conf.d/99-haizhu-dns.conf"},
			Risk:        "medium",
			Commands: `echo "[FIX:dns_align] -> 1.1.1.1 / 8.8.8.8"
backup_file /etc/resolv.conf
if systemctl is-active systemd-resolved >/dev/null 2>&1; then
  mkdir -p /etc/systemd/resolved.conf.d
  backup_file /etc/systemd/resolved.conf.d/99-haizhu-dns.conf
  cat > /etc/systemd/resolved.conf.d/99-haizhu-dns.conf <<'HZEOF'
[Resolve]
DNS=1.1.1.1 8.8.8.8
FallbackDNS=9.9.9.9
DNSOverTLS=opportunistic
HZEOF
  systemctl restart systemd-resolved || true
else
  cat > /etc/resolv.conf <<'HZEOF'
nameserver 1.1.1.1
nameserver 8.8.8.8
nameserver 9.9.9.9
HZEOF
fi`,
		})
	}

	if wanted["keyboard"] {
		add(FixAction{
			ID:          "keyboard",
			Title:       "对齐 XKB 键盘布局",
			Description: fmt.Sprintf("设置系统键盘布局为 %s", preset.KeyboardLayout),
			Files:       []string{"/etc/default/keyboard"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:keyboard] -> %s"
backup_file /etc/default/keyboard
mkdir -p /etc/default
cat > /etc/default/keyboard <<'HZEOF'
XKBMODEL="pc105"
XKBLAYOUT="%s"
XKBVARIANT="%s"
XKBOPTIONS=""
BACKSPACE="guess"
HZEOF`, preset.KeyboardLayout, preset.KeyboardLayout, preset.KeyboardVar),
		})
	}

	if wanted["fonts"] {
		pkgs := strings.Join(preset.FontPackages, " ")
		if pkgs == "" {
			pkgs = "fonts-liberation fonts-dejavu-core"
		}
		add(FixAction{
			ID:          "fonts",
			Title:       "安装地区原生系统字体",
			Description: fmt.Sprintf("安装 %s 并刷新 fontconfig 缓存", pkgs),
			Files:       []string{"/usr/share/fonts"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:fonts] -> %s"
if command -v apt-get >/dev/null 2>&1; then
  apt-get update -qq
  apt-get install -y -qq fontconfig %s 2>/dev/null || true
  fc-cache -f || true
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y -q fontconfig liberation-fonts dejavu-sans-fonts 2>/dev/null || true
  fc-cache -f || true
fi`, pkgs, pkgs),
		})
	}

	if wanted["hostname"] {
		newHN := strings.TrimSpace(customHostname)
		if newHN == "" {
			gen := profile.Generate(profile.NewSeed(), preset, "debian13", "x86_64")
			newHN = gen.Hostname
		}
		add(FixAction{
			ID:          "hostname",
			Title:       "更换为地区风格主机名",
			Description: fmt.Sprintf("设置主机名为 %s 并同步 /etc/hosts", newHN),
			Files:       []string{"/etc/hostname", "/etc/hosts"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:hostname] -> %s"
backup_file /etc/hostname
backup_file /etc/hosts
echo '%s' > /etc/hostname
if command -v hostnamectl >/dev/null 2>&1; then
  hostnamectl set-hostname '%s' 2>/dev/null || hostname '%s' || true
else
  hostname '%s' || true
fi
if grep -qE '^127\.0\.1\.1' /etc/hosts; then
  sed -i -E 's/^127\.0\.1\.1.*/127.0.1.1\t%s/' /etc/hosts
else
  printf '127.0.1.1\t%s\n' >> /etc/hosts
fi`, newHN, newHN, newHN, newHN, newHN, newHN, newHN),
		})
	}

	if wanted["machine_id"] {
		add(FixAction{
			ID:          "machine_id",
			Title:       "重置 /etc/machine-id",
			Description: "生成全新随机 32 位十六进制 machine-id（不影响 SSH 密钥）",
			Files:       []string{"/etc/machine-id"},
			Risk:        "high",
			Warning:     "部分依赖 machine-id 的 DHCP/journald/许可服务可能受到影响，已自动备份原值。",
			Commands: `echo "[FIX:machine_id] -> regenerating"
backup_file /etc/machine-id
rm -f /etc/machine-id
if command -v systemd-machine-id-setup >/dev/null 2>&1; then
  systemd-machine-id-setup
else
  od -tx1 -An -N16 /dev/urandom | tr -d ' \n' > /etc/machine-id
  echo "" >> /etc/machine-id
fi
mkdir -p /var/lib/dbus && ln -sf /etc/machine-id /var/lib/dbus/machine-id`,
		})
	}

	if wanted["chromium_policy"] {
		polJSON := profile.RenderChromiumPolicy(preset.LocaleConfig, store.GuestFingerprint{
			WebRTCMode: "disable_non_proxied_udp",
			BlockQUIC:  true,
		}, 0)
		add(FixAction{
			ID:          "chromium_policy",
			Title:       "写入 Chromium WebRTC 与语言策略",
			Description: fmt.Sprintf("禁止非代理 UDP/QUIC 泄露，锁定浏览器语言为 %s", preset.BrowserLang),
			Files:       []string{"/etc/chromium/policies/managed/haizhu-claude-vm.json", "/etc/opt/chrome/policies/managed/haizhu-claude-vm.json"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:chromium_policy] -> lang=%s, webrtc=disable_non_proxied_udp"
for pdir in /etc/chromium/policies/managed /etc/opt/chrome/policies/managed; do
  backup_file "$pdir/haizhu-claude-vm.json"
  mkdir -p "$pdir"
  cat > "$pdir/haizhu-claude-vm.json" <<'HZEOF'
%sHZEOF
  chmod 0644 "$pdir/haizhu-claude-vm.json"
done`, preset.BrowserLang, polJSON),
		})
	}

	if wanted["apt_mirror"] && preset.APTMirror != "" {
		add(FixAction{
			ID:          "apt_mirror",
			Title:       "切换区域 APT 镜像源",
			Description: fmt.Sprintf("将 Debian 官方源对齐至 %s", preset.APTMirror),
			Files:       []string{"/etc/apt/sources.list"},
			Risk:        "low",
			Commands: fmt.Sprintf(`echo "[FIX:apt_mirror] -> %s"
if [ -f /etc/apt/sources.list ]; then
  backup_file /etc/apt/sources.list
  sed -i -E 's|https?://(deb|ftp\.[a-z]{2})\.debian\.org/debian|%s|g' /etc/apt/sources.list || true
fi`, preset.APTMirror, preset.APTMirror),
		})
	}

	if wanted["claude_install"] {
		add(FixAction{
			ID:          "claude_install",
			Title:       "安装 Node.js 22 LTS & Claude Code CLI",
			Description: "安装官方 Node.js 22 LTS 与 @anthropic-ai/claude-code",
			Files:       []string{"/usr/bin/node", "/usr/bin/claude"},
			Risk:        "low",
			Commands: `echo "[FIX:claude_install] -> Node.js 22 + @anthropic-ai/claude-code"
if command -v apt-get >/dev/null 2>&1; then
  apt-get update -qq && apt-get install -y -qq ca-certificates curl git ripgrep >/dev/null
fi
need_node=1
if command -v node >/dev/null 2>&1 && [ "$(node -v | sed 's/^v//' | cut -d. -f1)" -ge 20 ]; then
  need_node=0
fi
if [ "$need_node" -eq 1 ] && command -v apt-get >/dev/null 2>&1; then
  curl -fsSL https://deb.nodesource.com/setup_22.x | bash -
  apt-get install -y -qq nodejs
fi
npm install -g @anthropic-ai/claude-code@latest --no-audit --no-fund`,
		})
	}

	// Assemble atomic script with backup_file() helper and auto-generated restore.sh
	var full strings.Builder
	full.WriteString("#!/usr/bin/env bash\nset -euo pipefail\nexport DEBIAN_FRONTEND=noninteractive\n")
	full.WriteString(fmt.Sprintf("BACKUP_DIR=%q\n", backupDir))
	full.WriteString(`mkdir -p "$BACKUP_DIR/files"
cat > "$BACKUP_DIR/restore.sh" <<'RESTORE_HEAD'
#!/usr/bin/env bash
set -euo pipefail
SELF_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
echo "[HaizhuClaudeVM] Restoring backup from $SELF_DIR ..."
if [ -d "$SELF_DIR/files" ]; then
  cp -a "$SELF_DIR/files/." /
fi
if [ -f "$SELF_DIR/created.list" ]; then
  while IFS= read -r f; do
    [ -n "$f" ] && rm -f "$f"
  done < "$SELF_DIR/created.list"
fi
if [ -f "$SELF_DIR/localtime.target" ]; then
  t="$(cat "$SELF_DIR/localtime.target")"
  [ -e "$t" ] && ln -snf "$t" /etc/localtime
fi
if [ -f /etc/hostname ]; then
  hn="$(cat /etc/hostname)"
  hostnamectl set-hostname "$hn" 2>/dev/null || hostname "$hn" || true
fi
sysctl --system >/dev/null 2>&1 || true
systemctl restart systemd-timesyncd 2>/dev/null || true
echo "[HaizhuClaudeVM] Rollback complete!"
RESTORE_HEAD
chmod 0700 "$BACKUP_DIR/restore.sh"

backup_file() {
  local src="$1"
  if [ -e "$src" ] || [ -L "$src" ]; then
    local dst="$BACKUP_DIR/files$src"
    mkdir -p "$(dirname "$dst")"
    cp -a "$src" "$dst"
  else
    echo "$src" >> "$BACKUP_DIR/created.list"
  fi
}
echo "[HaizhuClaudeVM] Snapshot directory: $BACKUP_DIR"
`)
	for _, a := range actions {
		full.WriteString("\n" + a.Commands + "\n")
	}
	full.WriteString("\necho \"[HaizhuClaudeVM] All selected fixes finished cleanly!\"\n")

	return FixPlan{
		SnapshotID: snapID,
		BackupDir:  backupDir,
		RegionCode: preset.RegionCode,
		Timezone:   preset.Timezone,
		Locale:     preset.Locale,
		Actions:    actions,
		FullScript: full.String(),
	}
}

// ApplySSHFix executes a FixPlan on a remote SSH host via sudo, then immediately runs
// a fresh 14-point audit to measure before/after improvement.
func ApplySSHFix(ctx context.Context, conn *sshops.Connection, host store.SSHHost, plan FixPlan, policy store.ExitPolicyConfig, beforeScore int) (*FixResult, error) {
	execRes, execErr := conn.RunSudoScript(ctx, plan.FullScript)
	logOut := strings.TrimSpace(execRes.Stdout)
	if strings.TrimSpace(execRes.Stderr) != "" {
		logOut += "\n--- stderr ---\n" + strings.TrimSpace(execRes.Stderr)
	}
	success := execErr == nil && execRes.ExitCode == 0

	var afterAudit *store.AuditReport
	afterScore := beforeScore
	if rep, err := RunSSHAudit(ctx, conn, host, plan.RegionCode, policy); err == nil {
		afterAudit = rep
		afterScore = rep.Score
	}

	ids := make([]string, len(plan.Actions))
	for i, a := range plan.Actions {
		ids[i] = a.ID
	}
	rec := store.RemediationRecord{
		SnapshotID:  plan.SnapshotID,
		BackupDir:   plan.BackupDir,
		Items:       ids,
		RegionCode:  plan.RegionCode,
		BeforeScore: beforeScore,
		AfterScore:  afterScore,
		Success:     success,
		Log:         logOut,
		AppliedAt:   time.Now().UTC(),
	}
	return &FixResult{
		SnapshotID:  plan.SnapshotID,
		BackupDir:   plan.BackupDir,
		Success:     success,
		Log:         logOut,
		BeforeScore: beforeScore,
		AfterScore:  afterScore,
		Record:      rec,
		AfterAudit:  afterAudit,
	}, execErr
}

// RollbackSSHSnapshot runs the snapshot's generated restore.sh over SSH.
func RollbackSSHSnapshot(ctx context.Context, conn *sshops.Connection, snapshotID string) (string, error) {
	if snapshotID == "" || strings.ContainsAny(snapshotID, "/\\; &|$`") {
		return "", fmt.Errorf("invalid snapshot id %q", snapshotID)
	}
	script := fmt.Sprintf("bash '/var/backups/haizhu-claude-vm/%s/restore.sh'", snapshotID)
	res, err := conn.RunSudoScript(ctx, script)
	out := strings.TrimSpace(res.Stdout + "\n" + res.Stderr)
	if err != nil {
		return out, fmt.Errorf("rollback %s failed: %w", snapshotID, err)
	}
	return out, nil
}
