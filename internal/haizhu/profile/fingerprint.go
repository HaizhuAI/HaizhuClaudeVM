package profile

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

var (
	hostnameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9-]{0,18}[a-zA-Z0-9]$`)
	usernameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,22}$`)
)

var reservedUsers = map[string]bool{
	"root": true, "daemon": true, "bin": true, "sys": true, "sync": true,
	"games": true, "man": true, "lp": true, "mail": true, "news": true,
	"uucp": true, "proxy": true, "www-data": true, "backup": true, "nobody": true,
	"systemd-network": true, "systemd-resolve": true, "messagebus": true, "sshd": true,
	"admin": true, "ubuntu": true, "debian": true,
}

type gpuPreset struct {
	Vendor   string
	Renderer string
}

type audioPreset struct {
	Model string
	Desc  string
}

type displayPreset struct {
	W   int
	H   int
	DPR float64
	BW  int
	BH  int
}

var linuxGPUs = []gpuPreset{
	{"Intel Inc.", "Mesa Intel(R) Iris(R) Xe Graphics (ADL GT2)"},
	{"Intel Inc.", "Mesa Intel(R) UHD Graphics 770 (ADL-S GT1)"},
	{"Intel Inc.", "Mesa Intel(R) Arc(TM) Graphics (MTL)"},
	{"AMD", "AMD Radeon Graphics (radeonsi, renoir, LLVM 18.1.3)"},
	{"AMD", "AMD Radeon 780M (radeonsi, gfx1103_r1, LLVM 19.1.0)"},
	{"AMD", "AMD Radeon RX 6600 (radeonsi, navi23, LLVM 18.1.3)"},
	{"Google Inc. (Intel)", "ANGLE (Intel, Mesa Intel(R) Iris(R) Xe Graphics (TGL GT2), OpenGL 4.6)"},
}

var audioPresets = []audioPreset{
	{"alc256-analog", "Realtek ALC256 Analog Stereo"},
	{"alc295-analog", "Realtek ALC295 Internal Audio"},
	{"alc897-analog", "Realtek ALC897 HD Audio"},
	{"cx8070-analog", "Conexant CX8070 Audio Stereo"},
	{"cs8409-analog", "Cirrus Logic CS8409 HD Audio"},
	{"sof-hda-dsp", "Intel Raptor Lake SOF HDA Audio"},
}

var displayPresets = []displayPreset{
	{1920, 1080, 1.0, 1440, 900},
	{1920, 1200, 1.0, 1520, 960},
	{2560, 1440, 1.25, 1680, 1020},
	{2560, 1600, 1.5, 1600, 1000},
	{1680, 1050, 1.0, 1360, 860},
	{1440, 900, 1.0, 1280, 800},
	{3840, 2160, 2.0, 1720, 1040},
}

var cpuCounts = []int{4, 6, 8, 12, 16}
var memoryGBs = []int{8, 16, 32}

// NewSeed produces a random 16-hex-character fingerprint seed.
func NewSeed() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type detRNG struct {
	seed []byte
	step uint64
}

func newDetRNG(seed string) *detRNG {
	sum := sha256.Sum256([]byte("haizhu-claude-vm:fp:v1:" + seed))
	return &detRNG{seed: sum[:]}
}

func (r *detRNG) nextUint64() uint64 {
	r.step++
	h := sha256.New()
	h.Write(r.seed)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], r.step)
	h.Write(buf[:])
	out := h.Sum(nil)
	return binary.BigEndian.Uint64(out[:8])
}

func (r *detRNG) pickInt(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.nextUint64() % uint64(n))
}

func (r *detRNG) hexBytes(n int) string {
	out := make([]byte, n)
	for i := 0; i < n; i += 8 {
		v := r.nextUint64()
		for j := 0; j < 8 && i+j < n; j++ {
			out[i+j] = byte(v >> (8 * j))
		}
	}
	return hex.EncodeToString(out)
}

// Generate creates a coherent, deterministic, host-independent guest & browser fingerprint
// matching the target region preset. It never reads host hardware identifiers.
func Generate(seed string, preset region.Preset, osFamily, arch string) store.GuestFingerprint {
	if strings.TrimSpace(seed) == "" {
		seed = NewSeed()
	}
	if osFamily == "" {
		osFamily = "debian13"
	}
	if arch == "" {
		arch = "x86_64"
	}
	rng := newDetRNG(seed)

	prefixes := preset.HostnamePrefix
	if len(prefixes) == 0 {
		prefixes = []string{"workstation", "devbox", "studio"}
	}
	users := preset.UsernamePool
	if len(users) == 0 {
		users = []string{"alex", "morgan", "taylor"}
	}

	hostPrefix := prefixes[rng.pickInt(len(prefixes))]
	hostSuffix := 10 + rng.pickInt(89)
	hostname := fmt.Sprintf("%s-%d", hostPrefix, hostSuffix)
	username := users[rng.pickInt(len(users))]
	if reservedUsers[username] {
		username = "dev_" + username
	}

	// Locally administered unicast MAC address (bit 1 set, bit 0 clear).
	macRaw := make([]byte, 6)
	v := rng.nextUint64()
	for i := 0; i < 6; i++ {
		macRaw[i] = byte(v >> (8 * i))
	}
	macRaw[0] = (macRaw[0] | 0x02) & 0xfe
	mac := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", macRaw[0], macRaw[1], macRaw[2], macRaw[3], macRaw[4], macRaw[5])

	disp := displayPresets[rng.pickInt(len(displayPresets))]
	gpu := linuxGPUs[rng.pickInt(len(linuxGPUs))]
	aud := audioPresets[rng.pickInt(len(audioPresets))]
	cores := cpuCounts[rng.pickInt(len(cpuCounts))]
	mem := memoryGBs[rng.pickInt(len(memoryGBs))]

	chromeMajor := 134
	uaArch := "x86_64"
	if arch == "aarch64" || arch == "arm64" {
		uaArch = "aarch64"
	}
	ua := fmt.Sprintf("Mozilla/5.0 (X11; Linux %s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.0.0 Safari/537.36", uaArch, chromeMajor)
	secCHUA := fmt.Sprintf(`"Chromium";v="%d", "Not:A-Brand";v="24", "Google Chrome";v="%d"`, chromeMajor, chromeMajor)

	// Slight deterministic jitter (~1-3 km) around representative city coords so boxes don't share identical pinpoints.
	latJitter := (float64(rng.pickInt(400)) - 200.0) / 10000.0
	lonJitter := (float64(rng.pickInt(400)) - 200.0) / 10000.0

	return store.GuestFingerprint{
		Seed:                seed,
		OSFamily:            osFamily,
		Arch:                arch,
		Hostname:            hostname,
		Username:            username,
		MachineID:           rng.hexBytes(16),
		MACAddress:          mac,
		CPUCores:            cores,
		DeviceMemoryGB:      mem,
		DisplayWidth:        disp.W,
		DisplayHeight:       disp.H,
		DeviceScaleFactor:   disp.DPR,
		BrowserWidth:        disp.BW,
		BrowserHeight:       disp.BH,
		GPUVendor:           gpu.Vendor,
		GPURenderer:         gpu.Renderer,
		AudioModel:          aud.Model,
		AudioDescription:    aud.Desc,
		UserAgent:           ua,
		SecCHUA:             secCHUA,
		SecCHUAPlatform:     `"Linux"`,
		WebRTCMode:          "disable_non_proxied_udp",
		CanvasMode:          "native",
		WebGLMode:           "native",
		AudioMode:           "native",
		ClientRectsMode:     "native",
		DoNotTrack:          false,
		GeolocationMode:     "match_ip",
		Latitude:            round4(preset.Latitude + latJitter),
		Longitude:           round4(preset.Longitude + lonJitter),
		GeoAccuracyM:        120 + rng.pickInt(350),
		BlockQUIC:           true,
		BlockIPv6:           true,
		BlockLAN:            true,
		FailClosed:          true,
		MatchNativeFonts:    true,
		RemoveConflictFonts: false,
	}
}

func round4(v float64) float64 {
	return float64(int64(v*10000)) / 10000
}

// Validate checks hostname and username syntax safety before provisioning.
func Validate(fp store.GuestFingerprint) error {
	if fp.Hostname != "" && !hostnameRe.MatchString(fp.Hostname) {
		return errors.New("hostname must be 2-20 ASCII letters, digits, or hyphens, starting with a letter")
	}
	if fp.Username != "" {
		if !usernameRe.MatchString(fp.Username) || reservedUsers[fp.Username] {
			return fmt.Errorf("username %q must be 2-23 lowercase chars and not a reserved system account", fp.Username)
		}
	}
	return nil
}

// RenderChromiumPolicy builds an enterprise-standard Chromium/Chrome managed policy JSON
// locking down WebRTC IP leak, QUIC/UDP leak, direct DNS client, and UI language.
func RenderChromiumPolicy(loc store.LocaleConfig, fp store.GuestFingerprint, proxyPort int) string {
	webrtc := fp.WebRTCMode
	if webrtc == "" {
		webrtc = "disable_non_proxied_udp"
	}
	policy := map[string]any{
		"WebRtcIPHandlingPolicy":        webrtc,
		"WebRtcEventLogCollectionAllowed": false,
		"WebRtcTextLogCollectionAllowed":  false,
		"QuicAllowed":                   !fp.BlockQUIC,
		"BuiltInDnsClientEnabled":       false,
		"DnsOverHttpsMode":              "off", // force DNS over SOCKS5/TUN remote resolver
		"ApplicationLocaleValue":        loc.BrowserLang,
		"ForcedLanguages":               []string{loc.BrowserLang},
		"SpellcheckLanguage":            []string{loc.BrowserLang},
		"EnableDoNotTrack":              fp.DoNotTrack,
		"MetricsReportingEnabled":       false,
		"SafeBrowsingExtendedReportingEnabled": false,
		"NetworkPredictionOptions":      2, // disable DNS prefetching outside proxy
		"BackgroundModeEnabled":         false,
		"DefaultGeolocationSetting":     2, // block unprompted geolocation leak unless explicitly allowed
	}
	if proxyPort > 0 {
		policy["ProxyMode"] = "fixed_servers"
		policy["ProxyServer"] = fmt.Sprintf("socks5://127.0.0.1:%d", proxyPort)
		policy["ProxyBypassList"] = "127.0.0.1;localhost"
	}
	raw, _ := json.MarshalIndent(policy, "", "  ")
	return string(raw) + "\n"
}

// RenderChromiumPreferences builds the isolated profile Preferences file aligning Accept-Language & WebRTC.
func RenderChromiumPreferences(loc store.LocaleConfig, fp store.GuestFingerprint) string {
	prefs := map[string]any{
		"intl": map[string]any{
			"accept_languages":  loc.AcceptLanguage,
			"selected_languages": loc.BrowserLang,
		},
		"spellcheck": map[string]any{
			"dictionaries": []string{loc.BrowserLang},
		},
		"webrtc": map[string]any{
			"ip_handling_policy":      fp.WebRTCMode,
			"multiple_routes_enabled": false,
			"nonproxied_udp_enabled":  false,
		},
		"browser": map[string]any{
			"enable_spellchecking": true,
			"window_placement": map[string]any{
				"left":   80,
				"top":    60,
				"right":  80 + fp.BrowserWidth,
				"bottom": 60 + fp.BrowserHeight,
			},
		},
		"net": map[string]any{
			"network_prediction_options": 2,
		},
	}
	raw, _ := json.MarshalIndent(prefs, "", "  ")
	return string(raw) + "\n"
}

// RenderBrowserLaunchPOSIX returns a bash script launching isolated Chromium bound to the Box's proxy & locale.
func RenderBrowserLaunchPOSIX(box store.Box) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# HaizhuClaudeVM Isolated Browser Launcher — Box: %s (%s)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROFILE_DIR="${SCRIPT_DIR}/chromium-profile"
mkdir -p "${PROFILE_DIR}/Default"
cp -n "${SCRIPT_DIR}/chromium/Preferences" "${PROFILE_DIR}/Default/Preferences" 2>/dev/null || true

export TZ="%s"
export LANG="%s"
export LANGUAGE="%s"
export LC_ALL="%s"

CHROME_BIN="${CHROME_BIN:-$(command -v chromium || command -v google-chrome || command -v chromium-browser || true)}"
if [ -z "$CHROME_BIN" ]; then
  echo "Chromium/Chrome not found. Install chromium or set CHROME_BIN." >&2
  exit 1
fi

exec "$CHROME_BIN" \
  --user-data-dir="${PROFILE_DIR}" \
  --proxy-server="socks5://127.0.0.1:%d" \
  --host-resolver-rules="MAP * ~NOTFOUND , EXCLUDE 127.0.0.1" \
  --lang="%s" \
  --accept-lang="%s" \
  --window-size="%d,%d" \
  --force-device-scale-factor="%.2f" \
  --webrtc-ip-handling-policy="%s" \
  --enforce-webrtc-ip-permission-check \
  --disable-quic \
  --no-first-run \
  --no-default-browser-check \
  "https://claude.ai"
`, box.Name, box.Locale.RegionCode,
		box.Locale.Timezone, box.Locale.Locale, box.Locale.LanguageEnv, box.Locale.Locale,
		box.LocalProxyPort, box.Locale.BrowserLang, box.Locale.AcceptLanguage,
		box.Fingerprint.BrowserWidth, box.Fingerprint.BrowserHeight, box.Fingerprint.DeviceScaleFactor,
		box.Fingerprint.WebRTCMode)
}

// RenderBrowserLaunchPowerShell returns a Windows PowerShell launcher for the isolated browser profile.
func RenderBrowserLaunchPowerShell(box store.Box) string {
	return fmt.Sprintf(`# HaizhuClaudeVM Isolated Browser Launcher (Windows) — Box: %s (%s)
$ErrorActionPreference = "Stop"
$ProfileDir = Join-Path $PSScriptRoot "chromium-profile"
$DefaultDir = Join-Path $ProfileDir "Default"
New-Item -ItemType Directory -Force -Path $DefaultDir | Out-Null
$PrefSrc = Join-Path $PSScriptRoot "chromium\Preferences"
$PrefDst = Join-Path $DefaultDir "Preferences"
if ((Test-Path $PrefSrc) -and -not (Test-Path $PrefDst)) {
    Copy-Item $PrefSrc $PrefDst
}

$env:TZ = "%s"
$Candidates = @(
    "$env:ProgramFiles\Google\Chrome\Application\chrome.exe",
    "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe",
    "$env:LocalAppData\Google\Chrome\Application\chrome.exe",
    "$env:ProgramFiles\Chromium\Application\chrome.exe",
    "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe"
)
$Browser = $Candidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $Browser) {
    Write-Error "Chrome/Chromium/Edge not found."
    exit 1
}

$Args = @(
    "--user-data-dir=$ProfileDir",
    "--proxy-server=socks5://127.0.0.1:%d",
    "--host-resolver-rules=MAP * ~NOTFOUND , EXCLUDE 127.0.0.1",
    "--lang=%s",
    "--accept-lang=%s",
    "--window-size=%d,%d",
    "--force-device-scale-factor=%.2f",
    "--webrtc-ip-handling-policy=%s",
    "--enforce-webrtc-ip-permission-check",
    "--disable-quic",
    "--no-first-run",
    "--no-default-browser-check",
    "https://claude.ai"
)
Start-Process -FilePath $Browser -ArgumentList $Args
`, box.Name, box.Locale.RegionCode, box.Locale.Timezone, box.LocalProxyPort,
		box.Locale.BrowserLang, box.Locale.AcceptLanguage,
		box.Fingerprint.BrowserWidth, box.Fingerprint.BrowserHeight, box.Fingerprint.DeviceScaleFactor,
		box.Fingerprint.WebRTCMode)
}
