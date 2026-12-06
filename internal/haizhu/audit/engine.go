package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/exitpolicy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/proxy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/sshops"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"github.com/google/uuid"
)

// Telemetry holds raw read-only facts collected from a Linux SSH server or VM guest.
type Telemetry struct {
	OSPretty          string `json:"os_pretty"`
	Kernel            string `json:"kernel"`
	Arch              string `json:"arch"`
	Hostname          string `json:"hostname"`
	MachineID         string `json:"machine_id"`
	ExitIPv4          string `json:"exit_ipv4"`
	ExitIPv6          string `json:"exit_ipv6"`
	GeoJSON           string `json:"geo_json"`
	GeoSource         string `json:"geo_source"`
	DNSServers        string `json:"dns_servers"`
	DNSResolverInfo   string `json:"dns_resolver_info"`
	Timezone          string `json:"timezone"`
	TZEnv             string `json:"tz_env"`
	LocaltimeLink     string `json:"localtime_link"`
	EpochUTC          int64  `json:"epoch_utc"`
	NTPSynced         string `json:"ntp_synced"`
	NTPService        string `json:"ntp_service"`
	Lang              string `json:"lang"`
	LCAll             string `json:"lc_all"`
	Language          string `json:"language"`
	LCTime            string `json:"lc_time"`
	LCMonetary        string `json:"lc_monetary"`
	LCNumeric         string `json:"lc_numeric"`
	LCPaper           string `json:"lc_paper"`
	DefaultLocaleFile string `json:"default_locale_file"`
	InstalledLocales  string `json:"installed_locales"`
	KeyboardLayout    string `json:"keyboard_layout"`
	FontsSample       string `json:"fonts_sample"`
	HasCJKCNFonts     bool   `json:"has_cjk_cn_fonts"`
	HasJPFonts        bool   `json:"has_jp_fonts"`
	HasKRFonts        bool   `json:"has_kr_fonts"`
	FontCount         int    `json:"font_count"`
	ProxyEnv          string `json:"proxy_env"`
	FirewallState     string `json:"firewall_state"`
	IPv6Disabled      string `json:"ipv6_disabled"`
	ChromiumPolicy    string `json:"chromium_policy"`
	ChromiumInstalled bool   `json:"chromium_installed"`
	NodeIntlTZ        string `json:"node_intl_tz"`
	NodeIntlLocale    string `json:"node_intl_locale"`
	NodeVersion       string `json:"node_version"`
	ClaudeVersion     string `json:"claude_version"`
	AnthropicHTTP     string `json:"anthropic_http"`
	AnthropicLatency  string `json:"anthropic_latency"`
	APTMirror         string `json:"apt_mirror"`
}

const linuxProbeScript = `#!/usr/bin/env bash
set -u
export PATH="$HOME/.local/bin:$HOME/.npm-global/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:$PATH"
[ -f /etc/profile.d/haizhu-claude-locale.sh ] && . /etc/profile.d/haizhu-claude-locale.sh 2>/dev/null || true

kv() { printf '%s=%s\n' "$1" "$(printf '%s' "${2:-}" | tr '\r\n' ' ' | sed 's/[[:space:]]*$//')"; }

os_pretty="$(. /etc/os-release 2>/dev/null && echo "${PRETTY_NAME:-Linux}" || uname -s)"
kv OS_PRETTY "$os_pretty"
kv KERNEL "$(uname -r)"
kv ARCH "$(uname -m)"
kv HOSTNAME "$(hostname 2>/dev/null || cat /etc/hostname 2>/dev/null || true)"
kv MACHINE_ID "$(head -n1 /etc/machine-id 2>/dev/null || true)"

# Egress IPv4 + GeoIP (multi-provider fallback, read-only)
CURL_OPTS="-fsSL --max-time 7"
ipv4="$(curl -4 $CURL_OPTS https://api.ipify.org 2>/dev/null || curl -4 $CURL_OPTS https://ifconfig.me/ip 2>/dev/null || true)"
ipv6="$(curl -6 -fsSL --max-time 4 https://api64.ipify.org 2>/dev/null || true)"
# Ensure ipv6 actually contains ':'
case "$ipv6" in *:*) ;; *) ipv6="" ;; esac
kv EXIT_IPV4 "$ipv4"
kv EXIT_IPV6 "$ipv6"

geo_src=""
geo_raw="$(curl -4 $CURL_OPTS https://ipwho.is/ 2>/dev/null || true)"
if echo "$geo_raw" | grep -q '"success":true'; then
  geo_src="ipwho.is"
else
  geo_raw="$(curl -4 $CURL_OPTS https://ipapi.co/json/ 2>/dev/null || true)"
  if echo "$geo_raw" | grep -q '"country_code"'; then
    geo_src="ipapi.co"
  else
    geo_raw="$(curl -4 $CURL_OPTS https://ipinfo.io/json 2>/dev/null || true)"
    [ -n "$geo_raw" ] && geo_src="ipinfo.io"
  fi
fi
kv GEO_SOURCE "$geo_src"
kv GEO_JSON "$geo_raw"

# DNS config & resolver probe
dns_srv="$(awk '/^nameserver/{printf "%s,", $2}' /etc/resolv.conf 2>/dev/null | sed 's/,$//')"
kv DNS_SERVERS "$dns_srv"
dns_info=""
if command -v dig >/dev/null 2>&1; then
  dns_info="$(dig +short +time=3 +tries=1 TXT o-o.myaddr.l.google.com @ns1.google.com 2>/dev/null | tr -d '"' | head -n1 || true)"
fi
kv DNS_RESOLVER_INFO "$dns_info"

# Timezone & NTP
tz="$(timedatectl show -p Timezone --value 2>/dev/null || cat /etc/timezone 2>/dev/null || true)"
lt_link="$(readlink -f /etc/localtime 2>/dev/null || true)"
if [ -z "$tz" ] && [ -n "$lt_link" ]; then
  tz="$(echo "$lt_link" | sed -n 's|.*/zoneinfo/||p')"
fi
kv TIMEZONE "$tz"
kv TZ_ENV "${TZ:-}"
kv LOCALTIME_LINK "$lt_link"
kv EPOCH_UTC "$(date -u +%s)"
ntp_sync="$(timedatectl show -p NTPSynchronized --value 2>/dev/null || echo unknown)"
ntp_svc="none"
if systemctl is-active chrony >/dev/null 2>&1 || systemctl is-active chronyd >/dev/null 2>&1; then
  ntp_svc="chrony"
elif systemctl is-active systemd-timesyncd >/dev/null 2>&1; then
  ntp_svc="systemd-timesyncd"
fi
kv NTP_SYNCED "$ntp_sync"
kv NTP_SERVICE "$ntp_svc"

# System locales
def_loc=""
[ -f /etc/default/locale ] && def_loc="$(grep -v '^#' /etc/default/locale | tr '\n' ';' | tr -d '"')"
[ -z "$def_loc" ] && [ -f /etc/locale.conf ] && def_loc="$(grep -v '^#' /etc/locale.conf | tr '\n' ';' | tr -d '"')"
kv DEFAULT_LOCALE_FILE "$def_loc"
kv LANG_VAL "${LANG:-$(locale 2>/dev/null | awk -F= '/^LANG=/{print $2}' | tr -d '"')}"
kv LC_ALL_VAL "${LC_ALL:-$(locale 2>/dev/null | awk -F= '/^LC_ALL=/{print $2}' | tr -d '"')}"
kv LANGUAGE_VAL "${LANGUAGE:-$(locale 2>/dev/null | awk -F= '/^LANGUAGE=/{print $2}' | tr -d '"')}"
kv LC_TIME_VAL "$(locale 2>/dev/null | awk -F= '/^LC_TIME=/{print $2}' | tr -d '"')"
kv LC_MONETARY_VAL "$(locale 2>/dev/null | awk -F= '/^LC_MONETARY=/{print $2}' | tr -d '"')"
kv LC_NUMERIC_VAL "$(locale 2>/dev/null | awk -F= '/^LC_NUMERIC=/{print $2}' | tr -d '"')"
kv LC_PAPER_VAL "$(locale 2>/dev/null | awk -F= '/^LC_PAPER=/{print $2}' | tr -d '"')"
kv INSTALLED_LOCALES "$(locale -a 2>/dev/null | tr '\n' ',' | head -c 800)"

# Keyboard layout
kb="$(awk -F= '/^XKBLAYOUT/{print $2}' /etc/default/keyboard 2>/dev/null | tr -d '"' || true)"
[ -z "$kb" ] && kb="$(localectl status 2>/dev/null | awk -F: '/X11 Layout/{gsub(/ /,"",$2); print $2}' || true)"
kv KEYBOARD_LAYOUT "$kb"

# Fonts scan
fc_count=0
has_cn=0; has_jp=0; has_kr=0; fsample=""
if command -v fc-list >/dev/null 2>&1; then
  fc_out="$(fc-list : family 2>/dev/null | sort -u || true)"
  fc_count="$(printf '%s\n' "$fc_out" | sed '/^$/d' | wc -l | tr -d ' ')"
  echo "$fc_out" | grep -qiE 'Noto Sans CJK SC|WenQuanYi|AR PL UMing|Droid Sans Fallback|SimSun|PingFang' && has_cn=1
  echo "$fc_out" | grep -qiE 'Noto Sans CJK JP|IPAGothic|IPAPGothic|Takao|VL Gothic' && has_jp=1
  echo "$fc_out" | grep -qiE 'Noto Sans CJK KR|Nanum|UnDotum' && has_kr=1
  fsample="$(printf '%s\n' "$fc_out" | head -n 12 | tr '\n' ',' | sed 's/,$//')"
fi
kv FONT_COUNT "$fc_count"
kv HAS_CJK_CN "$has_cn"
kv HAS_JP_FONTS "$has_jp"
kv HAS_KR_FONTS "$has_kr"
kv FONTS_SAMPLE "$fsample"

# Proxy, IPv6 sysctl & firewall
kv PROXY_ENV "$(env | grep -iE '^(http_proxy|https_proxy|all_proxy|no_proxy)=' | tr '\n' ';' || true)"
kv IPV6_DISABLED "$(cat /proc/sys/net/ipv6/conf/all/disable_ipv6 2>/dev/null || echo unknown)"
fw="none"
if nft list table inet haizhu_failclosed >/dev/null 2>&1; then
  fw="nftables:haizhu_failclosed"
elif iptables -L HAIZHU_OUT >/dev/null 2>&1; then
  fw="iptables:HAIZHU_OUT"
elif command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -qi active; then
  fw="ufw:active"
fi
kv FIREWALL_STATE "$fw"

# Browser & managed WebRTC policy
chr_inst=0
(command -v chromium >/dev/null 2>&1 || command -v google-chrome >/dev/null 2>&1 || command -v chromium-browser >/dev/null 2>&1) && chr_inst=1
kv CHROMIUM_INSTALLED "$chr_inst"
pol=""
for pf in /etc/chromium/policies/managed/haizhu-claude-vm.json /etc/opt/chrome/policies/managed/haizhu-claude-vm.json; do
  [ -f "$pf" ] && pol="$(cat "$pf" 2>/dev/null | tr '\n' ' ')" && break
done
kv CHROMIUM_POLICY "$pol"

# Node.js Intl runtime fingerprint & Claude CLI
nv="$(node -v 2>/dev/null || true)"
kv NODE_VERSION "$nv"
if [ -n "$nv" ]; then
  n_tz="$(node -e "console.log(Intl.DateTimeFormat().resolvedOptions().timeZone||'')" 2>/dev/null || true)"
  n_loc="$(node -e "console.log(Intl.DateTimeFormat().resolvedOptions().locale||'')" 2>/dev/null || true)"
  kv NODE_INTL_TZ "$n_tz"
  kv NODE_INTL_LOCALE "$n_loc"
fi
cv="$(claude --version 2>/dev/null | head -n1 || true)"
kv CLAUDE_VERSION "$cv"

# Standard HTTPS reachability test to Anthropic API endpoint
anth_probe="$(curl -4 -sS -o /dev/null --max-time 6 -w '%{http_code} %{time_total}' https://api.anthropic.com/v1/models 2>/dev/null || echo '000 0')"
kv ANTHROPIC_HTTP "$(echo "$anth_probe" | awk '{print $1}')"
kv ANTHROPIC_LATENCY "$(echo "$anth_probe" | awk '{print $2}')"

# APT mirror
apt_m="$(grep -hE '^deb ' /etc/apt/sources.list /etc/apt/sources.list.d/*.list 2>/dev/null | head -n1 | awk '{print $2}' || true)"
[ -z "$apt_m" ] && apt_m="$(grep -hE '^URIs:' /etc/apt/sources.list.d/*.sources 2>/dev/null | head -n1 | awk '{print $2}' || true)"
kv APT_MIRROR "$apt_m"
`

// RunSSHAudit runs the 14-point Claude environment & fingerprint consistency check on a remote SSH host.
func RunSSHAudit(ctx context.Context, conn *sshops.Connection, host store.SSHHost, overrideRegion string, policy store.ExitPolicyConfig) (*store.AuditReport, error) {
	start := time.Now()
	res, err := conn.Run(ctx, linuxProbeScript)
	if err != nil && strings.TrimSpace(res.Stdout) == "" {
		return nil, fmt.Errorf("remote audit probe failed: %w (%s)", err, res.Stderr)
	}
	tel := parseTelemetry(res.Stdout)
	geo := parseGeoTelemetry(tel)

	// Decide target region: explicit override > host.TargetRegion > auto from observed exit IP GeoIP > US-CA default.
	var preset region.Preset
	chosenRegion := strings.TrimSpace(overrideRegion)
	if chosenRegion == "" {
		chosenRegion = strings.TrimSpace(host.TargetRegion)
	}
	if chosenRegion != "" {
		preset, _ = region.Get(chosenRegion)
		if geo != nil && strings.EqualFold(geo.CountryCode, preset.CountryCode) && geo.Timezone != "" {
			preset.Timezone = geo.Timezone
		}
	} else if geo != nil && geo.CountryCode != "" {
		preset = region.ResolveFromGeo(geo)
	} else {
		preset = region.Default()
	}

	report := EvaluateTelemetry(tel, geo, preset, policy, time.Now().UTC().Unix())
	report.ID = "aud-" + uuid.NewString()[:8]
	report.TargetType = "ssh"
	report.TargetID = host.ID
	report.TargetName = host.Name
	report.DurationMs = time.Since(start).Milliseconds()
	report.CheckedAt = time.Now().UTC()
	return report, nil
}

// RunLocalAudit performs a read-only local host egress & environment self-check.
func RunLocalAudit(ctx context.Context, overrideRegion string, policy store.ExitPolicyConfig) (*store.AuditReport, error) {
	start := time.Now()
	client := &http.Client{Timeout: 8 * time.Second}
	geo, _ := proxy.FetchGeoIP(ctx, client)
	var preset region.Preset
	if overrideRegion != "" {
		preset, _ = region.Get(overrideRegion)
	} else if geo != nil {
		preset = region.ResolveFromGeo(geo)
	} else {
		preset = region.Default()
	}

	hn, _ := os.Hostname()
	tzName, offset := time.Now().Zone()
	tel := Telemetry{
		OSPretty: fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		Arch:     runtime.GOARCH,
		Hostname: hn,
		Timezone: firstNonEmpty(os.Getenv("TZ"), fmt.Sprintf("%s (UTC%+d)", tzName, offset/3600)),
		TZEnv:    os.Getenv("TZ"),
		EpochUTC: time.Now().UTC().Unix(),
		Lang:     firstNonEmpty(os.Getenv("LANG"), os.Getenv("LC_ALL")),
		LCAll:    os.Getenv("LC_ALL"),
		Language: os.Getenv("LANGUAGE"),
		ProxyEnv: collectLocalProxyEnv(),
	}
	if geo != nil {
		tel.ExitIPv4 = geo.IP
	}

	report := EvaluateTelemetry(tel, geo, preset, policy, time.Now().UTC().Unix())
	report.ID = "aud-" + uuid.NewString()[:8]
	report.TargetType = "local"
	report.TargetID = "localhost"
	report.TargetName = fmt.Sprintf("本机 (%s)", hn)
	report.DurationMs = time.Since(start).Milliseconds()
	report.CheckedAt = time.Now().UTC()
	// Mark Linux-only root fixes as non-fixable on local Windows/macOS host check.
	if runtime.GOOS != "linux" {
		for i := range report.Checks {
			report.Checks[i].Fixable = false
		}
		report.FixableCount = 0
	}
	return report, nil
}

// EvaluateTelemetry scores all 14 consistency dimensions against the resolved target region preset.
func EvaluateTelemetry(tel Telemetry, geo *store.GeoInfo, preset region.Preset, policy store.ExitPolicyConfig, refEpoch int64) *store.AuditReport {
	checks := make([]store.AuditCheck, 0, 14)

	// 1. IPv4 Egress & Exit Policy Gate
	if geo != nil && geo.IP != "" {
		verdict := exitpolicy.Evaluate(geo, policy)
		geo.IPType = verdict.IPType
		geo.PolicyState = verdict.State
		geo.PolicyReason = verdict.Reason
		geo.CheckedAt = time.Now().UTC().Format(time.RFC3339)

		st := "pass"
		if verdict.State == exitpolicy.StateBlock {
			st = "fail"
		} else if verdict.State == exitpolicy.StateWarn || verdict.State == exitpolicy.StateUnknown {
			st = "warn"
		}
		cur := fmt.Sprintf("%s · %s/%s (%s, %s)", geo.IP, geo.CountryCode, firstNonEmpty(geo.City, geo.Region), geo.ASN, verdict.IPType)
		exp := fmt.Sprintf("非受限地区公网 IPv4 (目标: %s %s)", preset.Flag, preset.CountryCode)
		if !strings.EqualFold(geo.CountryCode, preset.CountryCode) && st == "pass" {
			st = "warn"
			verdict.Reason = fmt.Sprintf("出口位于 %s，但当前目标地区预设为 %s；建议将目标地区对齐为 %s 或绑定目标地区代理节点", geo.CountryCode, preset.CountryCode, geo.CountryCode)
		}
		checks = append(checks, store.AuditCheck{
			ID: "exit_ipv4", Category: "network", Title: "公网 IPv4 出口与地区策略", TitleEn: "IPv4 Egress & Region Policy",
			Status: st, Severity: "critical", Weight: 16, Current: cur, Expected: exp, Detail: verdict.Reason,
			Fixable: st != "pass", FixID: "proxy_env", FixSummary: "绑定或切换目标地区代理节点",
		})
	} else {
		cur := firstNonEmpty(tel.ExitIPv4, "无法获取")
		checks = append(checks, store.AuditCheck{
			ID: "exit_ipv4", Category: "network", Title: "公网 IPv4 出口与地区策略", TitleEn: "IPv4 Egress & Region Policy",
			Status: "fail", Severity: "critical", Weight: 16, Current: cur, Expected: fmt.Sprintf("可验证的 %s 公网 IPv4", preset.CountryCode),
			Detail: "无法通过 GeoIP 接口确认出口 IP 与国家，Fail-Closed 策略视为高风险。",
		})
	}

	// 2. IPv6 Leak Check
	ipv6St, ipv6Detail := "pass", "未检测到公网 IPv6 出口泄露，且 sysctl 已禁用 IPv6。"
	ipv6Cur := "无公网 IPv6"
	if tel.ExitIPv6 != "" {
		ipv6St = "fail"
		ipv6Cur = tel.ExitIPv6
		ipv6Detail = "检测到活跃公网 IPv6 出口！若代理仅转发 IPv4，业务流量可能经 IPv6 直连泄露真实位置。"
	} else if tel.IPv6Disabled == "0" && policy.BlockIPv6 {
		ipv6St = "warn"
		ipv6Cur = "IPv6 内核栈启用 (无公网地址)"
		ipv6Detail = "当前无公网 IPv6 响应，但内核 IPv6 协议栈仍处于开启状态，建议持久化关闭。"
	} else if tel.IPv6Disabled == "1" {
		ipv6Cur = "已禁用 (disable_ipv6=1)"
	}
	checks = append(checks, store.AuditCheck{
		ID: "ipv6_leak", Category: "network", Title: "IPv6 泄露防护", TitleEn: "IPv6 Leak Protection",
		Status: ipv6St, Severity: "high", Weight: 8, Current: ipv6Cur, Expected: "disable_ipv6=1 且无公网 IPv6 出口",
		Detail: ipv6Detail, Fixable: ipv6St != "pass", FixID: "ipv6_disable",
		FixSummary: "写入 /etc/sysctl.d/99-haizhu-claude-net.conf 禁用 IPv6（保留 IPv4 SSH）",
	})

	// 3. DNS Resolver & Leak Check
	dnsCur := firstNonEmpty(tel.DNSServers, "未读取")
	if tel.DNSResolverInfo != "" {
		dnsCur += fmt.Sprintf(" (递归出口: %s)", tel.DNSResolverInfo)
	}
	dnsSt, dnsDetail := "pass", "DNS 解析器配置正常。"
	if containsChinaDNS(tel.DNSServers) {
		dnsSt = "fail"
		dnsDetail = "检测到中国大陆公共 DNS（如 114/223/119/180），存在严重 DNS 地区泄露风险！"
	} else if tel.DNSServers == "" {
		dnsSt = "warn"
		dnsDetail = "未能读取 /etc/resolv.conf 中的 nameserver。"
	} else if strings.Contains(tel.DNSServers, "127.0.0.1") || strings.Contains(tel.DNSServers, "127.0.0.53") {
		dnsDetail = "使用本地 resolver/stub（如代理 DNS 或 systemd-resolved）。"
	} else {
		dnsDetail = "使用上游 DNS: " + tel.DNSServers + "（建议与出口代理 DoH 保持一致）。"
	}
	checks = append(checks, store.AuditCheck{
		ID: "dns_leak", Category: "network", Title: "DNS 配置与泄露检测", TitleEn: "DNS Resolver & Leak Check",
		Status: dnsSt, Severity: "high", Weight: 9, Current: dnsCur, Expected: "1.1.1.1 / 8.8.8.8 / 9.9.9.9 或代理隧道 DNS",
		Detail: dnsDetail, Fixable: dnsSt != "pass", FixID: "dns_align",
		FixSummary: "备份 /etc/resolv.conf 并切换至 1.1.1.1 / 8.8.8.8（支持 systemd-resolved）",
	})

	// 4. System Timezone Consistency
	tzCur := firstNonEmpty(tel.Timezone, tel.TZEnv, "unknown")
	tzSt := "fail"
	tzDetail := fmt.Sprintf("系统时区 (%s) 与出口地区期望时区 (%s) 不一致。", tzCur, preset.Timezone)
	if strings.EqualFold(tzCur, preset.Timezone) {
		tzSt = "pass"
		tzDetail = "系统时区与出口 IP 所在 IANA 时区完全一致。"
	} else if inTimezoneList(tzCur, preset.Timezones) {
		tzSt = "warn"
		tzDetail = fmt.Sprintf("系统时区 (%s) 属于同一国家 (%s)，但与精确城市时区 (%s) 有差异，建议一键对齐。", tzCur, preset.CountryCode, preset.Timezone)
	}
	checks = append(checks, store.AuditCheck{
		ID: "timezone", Category: "time", Title: "系统时区一致性", TitleEn: "System Timezone Match",
		Status: tzSt, Severity: "critical", Weight: 12, Current: tzCur, Expected: preset.Timezone,
		Detail: tzDetail, Fixable: tzSt != "pass", FixID: "timezone",
		FixSummary: fmt.Sprintf("一键设置 timedatectl 时区为 %s 并写入 /etc/timezone 与 TZ 环境变量", preset.Timezone),
	})

	// 5. Clock Drift & NTP Sync
	drift := int64(0)
	if tel.EpochUTC > 0 && refEpoch > 0 {
		drift = int64(math.Abs(float64(refEpoch - tel.EpochUTC)))
	}
	maxDrift := int64(policy.MaxClockDriftSec)
	if maxDrift <= 0 {
		maxDrift = 5
	}
	ntpSt := "pass"
	ntpCur := fmt.Sprintf("偏移 ~%ds | NTP=%s (%s)", drift, firstNonEmpty(tel.NTPSynced, "unknown"), firstNonEmpty(tel.NTPService, "none"))
	ntpDetail := "系统时钟误差在安全阈值内。"
	if drift > 30 {
		ntpSt = "fail"
		ntpDetail = fmt.Sprintf("系统时间偏差 %d 秒，将导致 TLS/OAuth/会话校验异常！", drift)
	} else if drift > maxDrift || tel.NTPSynced == "no" {
		ntpSt = "warn"
		ntpDetail = fmt.Sprintf("时间偏差 %ds 或 NTP 尚未同步，建议配置 %s 区域 NTP 池。", drift, preset.CountryCode)
	}
	checks = append(checks, store.AuditCheck{
		ID: "clock_ntp", Category: "time", Title: "时钟偏移与区域 NTP", TitleEn: "Clock Drift & Regional NTP",
		Status: ntpSt, Severity: "medium", Weight: 6, Current: ntpCur,
		Expected: fmt.Sprintf("偏移 ≤ %ds · %s", maxDrift, strings.Join(preset.NTPServers, ", ")),
		Detail:   ntpDetail, Fixable: ntpSt != "pass", FixID: "ntp",
		FixSummary: fmt.Sprintf("配置区域 NTP (%s) 并启用 systemd-timesyncd", strings.Join(preset.NTPServers, " ")),
	})

	// 6. System Locale (LANG / LC_ALL / LANGUAGE)
	activeLang := firstNonEmpty(tel.LCAll, tel.Lang, extractDefaultLocale(tel.DefaultLocaleFile, "LANG"), "POSIX/C")
	locSt := "fail"
	locDetail := fmt.Sprintf("当前系统语言 (%s) 与出口地区原生语言 (%s) 不一致。", activeLang, preset.Locale)
	if normLocale(activeLang) == normLocale(preset.Locale) {
		locSt = "pass"
		locDetail = fmt.Sprintf("系统 Locale 已完全对齐出口地区 (%s)。", preset.Locale)
	} else if strings.HasPrefix(strings.ToLower(activeLang), strings.ToLower(preset.Locale[:2])) && strings.Contains(strings.ToLower(activeLang), "utf") {
		locSt = "warn"
		locDetail = fmt.Sprintf("语言族相同 (%s)，但国家/区域子标签与 %s 不同，建议精确对齐。", activeLang, preset.Locale)
	} else if strings.Contains(strings.ToLower(activeLang+tel.DefaultLocaleFile+tel.Language), "zh_cn") && preset.CountryCode != "CN" {
		locSt = "fail"
		locDetail = fmt.Sprintf("检测到残留简体中文 Locale (zh_CN)，与 %s 出口地区明显冲突！", preset.CountryCode)
	}
	checks = append(checks, store.AuditCheck{
		ID: "locale", Category: "locale", Title: "系统语言与 Locale", TitleEn: "System Language & Locale",
		Status: locSt, Severity: "critical", Weight: 12, Current: activeLang, Expected: preset.Locale,
		Detail: locDetail, Fixable: locSt != "pass", FixID: "locale",
		FixSummary: fmt.Sprintf("生成 %s 并写入 /etc/default/locale 与 /etc/profile.d/haizhu-claude-locale.sh", preset.Locale),
	})

	// 7. Regional LC_* Formats (Time / Monetary / Numeric / Paper)
	lcCur := fmt.Sprintf("TIME=%s MON=%s PAPER=%s", firstNonEmpty(tel.LCTime, "-"), firstNonEmpty(tel.LCMonetary, "-"), firstNonEmpty(tel.LCPaper, "-"))
	lcExp := fmt.Sprintf("TIME=%s MON=%s PAPER=%s", preset.LCTime, preset.LCMonetary, preset.LCPaper)
	lcSt := "pass"
	lcDetail := "日期、货币与纸张区域格式均与出口地区匹配。"
	if tel.LCTime == "" && tel.LCMonetary == "" {
		lcSt = "skip"
		lcDetail = "未采集到细粒度 LC_* 输出。"
	} else if normLocale(tel.LCTime) != normLocale(preset.LCTime) || normLocale(tel.LCMonetary) != normLocale(preset.LCMonetary) || normLocale(tel.LCPaper) != normLocale(preset.LCPaper) {
		lcSt = "warn"
		lcDetail = "部分 LC_* 区域格式与目标国家默认习惯不一致（如 A4 vs Letter 或货币符号）。"
	}
	checks = append(checks, store.AuditCheck{
		ID: "lc_formats", Category: "locale", Title: "区域格式 (日期/货币/纸张)", TitleEn: "Regional LC_* Formats",
		Status: lcSt, Severity: "medium", Weight: 5, Current: lcCur, Expected: lcExp,
		Detail: lcDetail, Fixable: lcSt == "warn" || lcSt == "fail", FixID: "lc_formats",
		FixSummary: "统一写入 LC_TIME / LC_MONETARY / LC_NUMERIC / LC_PAPER",
	})

	// 8. Native Fonts & Conflict Scan
	fontSt, fontDetail := "pass", fmt.Sprintf("已扫描 %d 个字体族，与 %s 地区兼容。", tel.FontCount, preset.CountryCode)
	fontCur := fmt.Sprintf("%d 个字体", tel.FontCount)
	if tel.FontCount == 0 {
		fontSt = "warn"
		fontCur = "未安装 fontconfig 或无字体"
		fontDetail = "服务器缺少 fontconfig/原生桌面字体，若运行无头/桌面浏览器建议预装目标地区字体。"
	} else if preset.CountryCode == "JP" && !tel.HasJPFonts {
		fontSt = "warn"
		fontDetail = "目标为日本地区，但未检测到日文字体 (Noto CJK JP / IPAFont)。"
	} else if preset.CountryCode == "KR" && !tel.HasKRFonts {
		fontSt = "warn"
		fontDetail = "目标为韩国地区，但未检测到韩文字体 (Nanum / Noto CJK KR)。"
	} else if tel.HasCJKCNFonts && !isCJKRegion(preset.CountryCode) {
		fontSt = "warn"
		fontCur += " (含简体中文字体)"
		fontDetail = fmt.Sprintf("检测到简体中文字体 (WenQuanYi/Noto SC/SimSun)，与 %s 地区默认系统字体不符。", preset.CountryCode)
	}
	checks = append(checks, store.AuditCheck{
		ID: "fonts", Category: "fingerprint", Title: "系统字体指纹一致性", TitleEn: "System Font Fingerprint",
		Status: fontSt, Severity: "medium", Weight: 5, Current: fontCur, Expected: strings.Join(preset.FontPackages, ", "),
		Detail: fontDetail, Fixable: fontSt != "pass", FixID: "fonts",
		FixSummary: fmt.Sprintf("安装 %s 原生字体包并刷新 fc-cache", preset.CountryCode),
	})

	// 9. Keyboard Layout
	kbCur := firstNonEmpty(tel.KeyboardLayout, "未配置")
	kbSt, kbDetail := "pass", "XKB 键盘布局与目标地区一致。"
	if tel.KeyboardLayout == "" {
		kbSt = "warn"
		kbDetail = "未检测到 /etc/default/keyboard，可一键补齐地区默认键盘布局。"
	} else if !strings.EqualFold(tel.KeyboardLayout, preset.KeyboardLayout) {
		kbSt = "warn"
		kbDetail = fmt.Sprintf("当前键盘布局 (%s) 与 %s 默认布局 (%s) 不一致。", tel.KeyboardLayout, preset.CountryCode, preset.KeyboardLayout)
	}
	checks = append(checks, store.AuditCheck{
		ID: "keyboard", Category: "locale", Title: "键盘布局 (XKB)", TitleEn: "Keyboard Layout (XKB)",
		Status: kbSt, Severity: "low", Weight: 3, Current: kbCur, Expected: preset.KeyboardLayout,
		Detail: kbDetail, Fixable: kbSt != "pass", FixID: "keyboard",
		FixSummary: fmt.Sprintf("设置 /etc/default/keyboard XKBLAYOUT=%q", preset.KeyboardLayout),
	})

	// 10. Hostname & Machine-ID hygiene
	hnCur := firstNonEmpty(tel.Hostname, "unknown")
	hnSt, hnDetail := "pass", "主机名干净且无明显跨区/默认云厂商模板特征。"
	if looksSuspiciousHostname(hnCur) {
		hnSt = "warn"
		hnDetail = fmt.Sprintf("主机名 %q 含有云厂商默认/中文/泛用标识，建议替换为 %s 地区自然主机名。", hnCur, preset.CountryCode)
	}
	checks = append(checks, store.AuditCheck{
		ID: "hostname", Category: "fingerprint", Title: "主机名与设备标识", TitleEn: "Hostname & Machine-ID",
		Status: hnSt, Severity: "low", Weight: 3, Current: hnCur, Expected: fmt.Sprintf("%s 地区自然主机名 (如 %s-42)", preset.CountryCode, firstSlice(preset.HostnamePrefix, "devbox")),
		Detail: hnDetail, Fixable: hnSt != "pass", FixID: "hostname",
		FixSummary: "生成并应用贴合出口地区的干净主机名，同步更新 /etc/hosts",
	})

	// 11. Proxy Env & Firewall Fail-Closed
	pfCur := "直连"
	if tel.ProxyEnv != "" {
		pfCur = "ProxyEnv 已配置"
	}
	if tel.FirewallState != "" && tel.FirewallState != "none" {
		pfCur += " | FW=" + tel.FirewallState
	}
	pfSt, pfDetail := "pass", "出口防火墙或代理环境状态正常。"
	if strings.HasPrefix(tel.FirewallState, "nftables:haizhu") || strings.HasPrefix(tel.FirewallState, "iptables:HAIZHU") {
		pfDetail = "已启用 HaizhuClaudeVM Fail-Closed 防泄露规则。"
	} else if tel.ProxyEnv == "" && geo != nil && geo.PolicyState == exitpolicy.StatePass {
		pfSt = "pass"
		pfDetail = "VPS 本身出口 IP 已位于合规地区，无需额外强制代理（亦可在 Claude 面板绑定落地节点）。"
	} else if tel.ProxyEnv == "" {
		pfSt = "warn"
		pfDetail = "未检测到代理环境变量或 Fail-Closed 规则，如需切换出口请在 Claude 面板下发代理节点。"
	}
	checks = append(checks, store.AuditCheck{
		ID: "proxy_firewall", Category: "network", Title: "代理环境与防泄露门禁", TitleEn: "Proxy Env & Fail-Closed Guard",
		Status: pfSt, Severity: "medium", Weight: 5, Current: pfCur, Expected: "合规原生出口 或 Fail-Closed 托管代理",
		Detail: pfDetail, Fixable: false,
	})

	// 12. WebRTC / QUIC Chromium Managed Policy
	polSt, polDetail := "pass", "已部署 Chromium Managed Policy，禁用了非代理 UDP (WebRTC) 与 QUIC 泄露。"
	polCur := "已配置"
	if tel.ChromiumPolicy == "" {
		if tel.ChromiumInstalled {
			polSt = "fail"
			polCur = "缺失 (已装浏览器)"
			polDetail = "服务器已安装 Chrome/Chromium，但缺少 WebRTC 防泄露与语言锁定策略！"
		} else {
			polSt = "warn"
			polCur = "未预设 (未装浏览器)"
			polDetail = "虽未安装桌面浏览器，仍建议预置 Managed Policy 以防后续 Playwright/Chrome 泄露。"
		}
	} else if !strings.Contains(tel.ChromiumPolicy, "disable_non_proxied_udp") {
		polSt = "warn"
		polCur = "策略不完整"
		polDetail = "策略文件存在但缺少 WebRtcIPHandlingPolicy=disable_non_proxied_udp。"
	}
	checks = append(checks, store.AuditCheck{
		ID: "webrtc_policy", Category: "browser", Title: "浏览器 WebRTC / QUIC 策略", TitleEn: "Browser WebRTC & QUIC Policy",
		Status: polSt, Severity: "medium", Weight: 5, Current: polCur, Expected: "disable_non_proxied_udp + QuicAllowed=false + ForcedLanguages",
		Detail: polDetail, Fixable: polSt != "pass", FixID: "chromium_policy",
		FixSummary: fmt.Sprintf("写入 Chromium/Chrome Managed Policy（锁定语言 %s + 禁用 WebRTC/QUIC 泄露）", preset.BrowserLang),
	})

	// 13. Runtime Intl API Fingerprint (Node.js V8 ICU)
	if tel.NodeVersion != "" {
		intlCur := fmt.Sprintf("TZ=%s · locale=%s", firstNonEmpty(tel.NodeIntlTZ, "?"), firstNonEmpty(tel.NodeIntlLocale, "?"))
		intlExp := fmt.Sprintf("TZ=%s · locale=%s", preset.Timezone, preset.BrowserLang)
		intlSt := "pass"
		intlDetail := "Node.js / V8 Intl 运行时指纹（Claude Code 所在引擎）与出口地区完全一致。"
		tzOk := strings.EqualFold(tel.NodeIntlTZ, preset.Timezone)
		locPrefix := strings.ToLower(strings.Split(preset.BrowserLang, "-")[0])
		locOk := strings.HasPrefix(strings.ToLower(tel.NodeIntlLocale), locPrefix)
		if !tzOk || !locOk {
			intlSt = "fail"
			intlDetail = fmt.Sprintf("Node.js V8 Intl 返回 (%s)，与出口地区 (%s) 不一致！修复时区与 Locale 后即可同步。", intlCur, intlExp)
		}
		checks = append(checks, store.AuditCheck{
			ID: "runtime_intl", Category: "fingerprint", Title: "Node.js Intl 运行时指纹", TitleEn: "Node.js Intl Runtime Fingerprint",
			Status: intlSt, Severity: "high", Weight: 6, Current: intlCur, Expected: intlExp,
			Detail: intlDetail, Fixable: intlSt != "pass", FixID: "locale",
			FixSummary: "对齐 TZ 与 LANG/LC_ALL 使 V8 Intl API 与出口一致",
		})
	} else {
		checks = append(checks, store.AuditCheck{
			ID: "runtime_intl", Category: "fingerprint", Title: "Node.js Intl 运行时指纹", TitleEn: "Node.js Intl Runtime Fingerprint",
			Status: "skip", Severity: "low", Weight: 0, Current: "未安装 Node.js", Expected: "Node.js >= 20 LTS",
			Detail: "安装 Node.js 与 Claude Code 后可校验 V8 Intl 时区与语言指纹。",
			Fixable: true, FixID: "claude_install", FixSummary: "一键安装 Node.js 22 LTS 与 Claude Code CLI",
		})
	}

	// 14. Claude CLI & Anthropic API Reachability
	clCur := "未安装"
	if tel.ClaudeVersion != "" {
		clCur = tel.ClaudeVersion
	}
	if tel.AnthropicHTTP != "" && tel.AnthropicHTTP != "000" {
		clCur += fmt.Sprintf(" | API HTTP %s (%ss)", tel.AnthropicHTTP, tel.AnthropicLatency)
	}
	clSt := "pass"
	clDetail := "Claude Code CLI 已就绪且 api.anthropic.com TLS 连通正常。"
	switch {
	case tel.AnthropicHTTP == "000":
		clSt = "fail"
		clDetail = "无法连接 api.anthropic.com（超时或被阻断），请检查网络或绑定可用代理节点。"
	case tel.AnthropicHTTP == "403" || tel.AnthropicHTTP == "451":
		clSt = "fail"
		clDetail = fmt.Sprintf("api.anthropic.com 返回 HTTP %s，当前出口 IP 可能不受支持或被限流。", tel.AnthropicHTTP)
	case tel.ClaudeVersion == "":
		clSt = "warn"
		clDetail = "Anthropic API 连通正常，但尚未安装 Claude Code CLI，可一键安装。"
	}
	checks = append(checks, store.AuditCheck{
		ID: "claude_ready", Category: "claude", Title: "Claude CLI 与 API 连通性", TitleEn: "Claude CLI & API Reachability",
		Status: clSt, Severity: "medium", Weight: 5, Current: clCur, Expected: "已安装 Claude CLI + API 可达 (HTTP 200/401)",
		Detail: clDetail, Fixable: tel.ClaudeVersion == "", FixID: "claude_install",
		FixSummary: "一键安装 Node.js 22 LTS 与 @anthropic-ai/claude-code",
	})

	// Compute weighted score
	totalWeight, earnedWeight := 0, 0
	passCnt, warnCnt, failCnt, skipCnt, fixCnt := 0, 0, 0, 0, 0
	for _, c := range checks {
		switch c.Status {
		case "pass":
			passCnt++
			totalWeight += c.Weight
			earnedWeight += c.Weight
		case "warn":
			warnCnt++
			totalWeight += c.Weight
			earnedWeight += c.Weight / 2
		case "fail":
			failCnt++
			totalWeight += c.Weight
		default:
			skipCnt++
		}
		if c.Fixable && c.Status != "pass" {
			fixCnt++
		}
	}
	score := 100
	if totalWeight > 0 {
		score = int(math.Round(float64(earnedWeight) * 100.0 / float64(totalWeight)))
	}
	// Hard cap if critical egress country is blocked
	if geo != nil && geo.PolicyState == exitpolicy.StateBlock && score > 35 {
		score = 35
	}

	return &store.AuditReport{
		TargetRegion: preset.RegionCode,
		TargetLocale: preset.LocaleConfig,
		ExitGeo:      geo,
		Score:        score,
		Grade:        gradeForScore(score),
		PassCount:    passCnt,
		WarnCount:    warnCnt,
		FailCount:    failCnt,
		SkipCount:    skipCnt,
		FixableCount: fixCnt,
		Checks:       checks,
		RawSummary: map[string]string{
			"os_pretty":      tel.OSPretty,
			"kernel":         tel.Kernel,
			"arch":           tel.Arch,
			"hostname":       tel.Hostname,
			"apt_mirror":     tel.APTMirror,
			"node_version":   tel.NodeVersion,
			"claude_version": tel.ClaudeVersion,
			"fonts_sample":   tel.FontsSample,
		},
	}
}

// RenderMarkdownReport produces a shareable, redacted Markdown report of an AuditReport.
func RenderMarkdownReport(r *store.AuditReport) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# HaizhuClaudeVM 环境一致性审计报告\n\n"))
	b.WriteString(fmt.Sprintf("- **目标**: %s (`%s`)\n", r.TargetName, r.TargetType))
	b.WriteString(fmt.Sprintf("- **综合评分**: **%d / 100 (%s)**\n", r.Score, r.Grade))
	b.WriteString(fmt.Sprintf("- **对齐目标地区**: %s %s (`%s` · `%s` · `%s`)\n", r.TargetLocale.Flag, r.TargetLocale.CountryName, r.TargetRegion, r.TargetLocale.Timezone, r.TargetLocale.Locale))
	if r.ExitGeo != nil {
		b.WriteString(fmt.Sprintf("- **实测出口 IP**: `%s` (%s / %s · %s · %s)\n", r.ExitGeo.IP, r.ExitGeo.CountryCode, r.ExitGeo.City, r.ExitGeo.ASN, r.ExitGeo.IPType))
	}
	b.WriteString(fmt.Sprintf("- **统计**: ✅ 通过 %d · ⚠️ 警告 %d · ❌ 失败 %d · ⏭ 跳过 %d · 🔧 可一键修复 %d\n", r.PassCount, r.WarnCount, r.FailCount, r.SkipCount, r.FixableCount))
	b.WriteString(fmt.Sprintf("- **检测时间**: %s (%dms)\n\n", r.CheckedAt.Format(time.RFC3339), r.DurationMs))

	b.WriteString("| 状态 | 检测项 | 当前值 | 期望值 | 说明 |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, c := range r.Checks {
		icon := "✅"
		switch c.Status {
		case "warn":
			icon = "⚠️"
		case "fail":
			icon = "❌"
		case "skip":
			icon = "⏭️"
		}
		b.WriteString(fmt.Sprintf("| %s %s | **%s** | `%s` | `%s` | %s |\n",
			icon, strings.ToUpper(c.Status), c.Title, escMD(c.Current), escMD(c.Expected), escMD(c.Detail)))
	}
	b.WriteString("\n> 注：本报告展示采样时刻的配置与网络证据，不构成平台合规保证。\n")
	return b.String()
}

func escMD(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ")
}

func parseTelemetry(stdout string) Telemetry {
	kv := map[string]string{}
	for _, line := range strings.Split(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n") {
		if idx := strings.IndexByte(line, '='); idx > 0 {
			kv[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
		}
	}
	epoch, _ := strconv.ParseInt(kv["EPOCH_UTC"], 10, 64)
	fc, _ := strconv.Atoi(kv["FONT_COUNT"])
	return Telemetry{
		OSPretty:          kv["OS_PRETTY"],
		Kernel:            kv["KERNEL"],
		Arch:              kv["ARCH"],
		Hostname:          kv["HOSTNAME"],
		MachineID:         kv["MACHINE_ID"],
		ExitIPv4:          kv["EXIT_IPV4"],
		ExitIPv6:          kv["EXIT_IPV6"],
		GeoJSON:           kv["GEO_JSON"],
		GeoSource:         kv["GEO_SOURCE"],
		DNSServers:        kv["DNS_SERVERS"],
		DNSResolverInfo:   kv["DNS_RESOLVER_INFO"],
		Timezone:          kv["TIMEZONE"],
		TZEnv:             kv["TZ_ENV"],
		LocaltimeLink:     kv["LOCALTIME_LINK"],
		EpochUTC:          epoch,
		NTPSynced:         kv["NTP_SYNCED"],
		NTPService:        kv["NTP_SERVICE"],
		Lang:              kv["LANG_VAL"],
		LCAll:             kv["LC_ALL_VAL"],
		Language:          kv["LANGUAGE_VAL"],
		LCTime:            kv["LC_TIME_VAL"],
		LCMonetary:        kv["LC_MONETARY_VAL"],
		LCNumeric:         kv["LC_NUMERIC_VAL"],
		LCPaper:           kv["LC_PAPER_VAL"],
		DefaultLocaleFile: kv["DEFAULT_LOCALE_FILE"],
		InstalledLocales:  kv["INSTALLED_LOCALES"],
		KeyboardLayout:    kv["KEYBOARD_LAYOUT"],
		FontsSample:       kv["FONTS_SAMPLE"],
		FontCount:         fc,
		HasCJKCNFonts:     kv["HAS_CJK_CN"] == "1",
		HasJPFonts:        kv["HAS_JP_FONTS"] == "1",
		HasKRFonts:        kv["HAS_KR_FONTS"] == "1",
		ProxyEnv:          kv["PROXY_ENV"],
		IPv6Disabled:      kv["IPV6_DISABLED"],
		FirewallState:     kv["FIREWALL_STATE"],
		ChromiumInstalled: kv["CHROMIUM_INSTALLED"] == "1",
		ChromiumPolicy:    kv["CHROMIUM_POLICY"],
		NodeVersion:       kv["NODE_VERSION"],
		NodeIntlTZ:        kv["NODE_INTL_TZ"],
		NodeIntlLocale:    kv["NODE_INTL_LOCALE"],
		ClaudeVersion:     kv["CLAUDE_VERSION"],
		AnthropicHTTP:     kv["ANTHROPIC_HTTP"],
		AnthropicLatency:  kv["ANTHROPIC_LATENCY"],
		APTMirror:         kv["APT_MIRROR"],
	}
}

func parseGeoTelemetry(tel Telemetry) *store.GeoInfo {
	if tel.GeoJSON == "" {
		if tel.ExitIPv4 != "" {
			return &store.GeoInfo{IP: tel.ExitIPv4, IPv6: tel.ExitIPv6}
		}
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(tel.GeoJSON), &m); err != nil {
		if tel.ExitIPv4 != "" {
			return &store.GeoInfo{IP: tel.ExitIPv4, IPv6: tel.ExitIPv6}
		}
		return nil
	}
	g := &store.GeoInfo{
		IP:     firstNonEmpty(strVal(m["ip"]), tel.ExitIPv4),
		IPv6:   tel.ExitIPv6,
		Source: tel.GeoSource,
	}
	switch tel.GeoSource {
	case "ipwho.is":
		g.CountryCode = strings.ToUpper(strVal(m["country_code"]))
		g.CountryName = strVal(m["country"])
		g.Region = strVal(m["region"])
		g.RegionCode = strVal(m["region_code"])
		g.City = strVal(m["city"])
		g.Latitude = floatVal(m["latitude"])
		g.Longitude = floatVal(m["longitude"])
		if tzObj, ok := m["timezone"].(map[string]any); ok {
			g.Timezone = strVal(tzObj["id"])
		}
		if conn, ok := m["connection"].(map[string]any); ok {
			if a := floatVal(conn["asn"]); a > 0 {
				g.ASN = fmt.Sprintf("AS%d", int(a))
			}
			g.ISP = strVal(conn["isp"])
			g.Org = strVal(conn["org"])
		}
	case "ipapi.co":
		g.CountryCode = strings.ToUpper(strVal(m["country_code"]))
		g.CountryName = strVal(m["country_name"])
		g.Region = strVal(m["region"])
		g.RegionCode = strVal(m["region_code"])
		g.City = strVal(m["city"])
		g.Timezone = strVal(m["timezone"])
		g.Latitude = floatVal(m["latitude"])
		g.Longitude = floatVal(m["longitude"])
		g.ASN = strVal(m["asn"])
		g.ISP = strVal(m["org"])
		g.Org = strVal(m["org"])
	default:
		g.CountryCode = strings.ToUpper(strVal(m["country"]))
		g.CountryName = g.CountryCode
		g.Region = strVal(m["region"])
		g.City = strVal(m["city"])
		g.Timezone = strVal(m["timezone"])
		org := strVal(m["org"])
		if strings.HasPrefix(org, "AS") {
			if sp := strings.IndexByte(org, ' '); sp > 0 {
				g.ASN = org[:sp]
				org = strings.TrimSpace(org[sp+1:])
			}
		}
		g.Org = org
		g.ISP = org
	}
	return g
}

func gradeForScore(s int) string {
	switch {
	case s >= 95:
		return "A+"
	case s >= 85:
		return "A"
	case s >= 75:
		return "B"
	case s >= 60:
		return "C"
	case s >= 45:
		return "D"
	default:
		return "F"
	}
}

func normLocale(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "utf-8", "utf8")
	return s
}

func extractDefaultLocale(raw, key string) string {
	for _, part := range strings.Split(raw, ";") {
		if strings.HasPrefix(strings.TrimSpace(part), key+"=") {
			return strings.TrimPrefix(strings.TrimSpace(part), key+"=")
		}
	}
	return ""
}

func containsChinaDNS(s string) bool {
	bad := []string{"114.114.114.114", "114.114.115.115", "223.5.5.5", "223.6.6.6", "119.29.29.29", "180.76.76.76", "1.2.4.8", "210.2.4.8"}
	for _, b := range bad {
		if strings.Contains(s, b) {
			return true
		}
	}
	return false
}

func inTimezoneList(tz string, list []string) bool {
	for _, item := range list {
		if strings.EqualFold(strings.TrimSpace(tz), item) {
			return true
		}
	}
	return false
}

func isCJKRegion(cc string) bool {
	switch strings.ToUpper(cc) {
	case "JP", "KR", "TW", "HK", "MO", "CN", "SG":
		return true
	}
	return false
}

func looksSuspiciousHostname(hn string) bool {
	l := strings.ToLower(strings.TrimSpace(hn))
	if l == "" || l == "localhost" || l == "debian" || l == "ubuntu" || l == "vps" {
		return true
	}
	badTokens := []string{"izuf", "izbp", "iz2z", "aliyun", "tencent", "qcloud", "ecs-", "cvm-", "racknerd", "vultr", "contabo", "bwh", "cn-", "beijing", "shanghai", "shenzhen"}
	for _, tok := range badTokens {
		if strings.Contains(l, tok) {
			return true
		}
	}
	return false
}

func collectLocalProxyEnv() string {
	keys := []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"}
	var out []string
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			out = append(out, k+"="+v)
		}
	}
	return strings.Join(out, ";")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func firstSlice(s []string, fallback string) string {
	if len(s) > 0 && s[0] != "" {
		return s[0]
	}
	return fallback
}

func strVal(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func floatVal(v any) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}
