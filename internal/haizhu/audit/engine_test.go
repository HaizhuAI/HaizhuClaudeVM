package audit

import (
	"strings"
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

func TestEvaluateTelemetryMismatchAndMatch(t *testing.T) {
	policy := store.DefaultExitPolicy()
	jp, ok := region.Get("JP")
	if !ok {
		t.Fatal("JP preset missing")
	}

	// Mismatched server: US/JP IP but CN locale, UTC timezone, China DNS, active IPv6, missing Chromium policy
	badGeo := &store.GeoInfo{
		IP: "203.0.113.55", CountryCode: "JP", CountryName: "Japan", City: "Tokyo",
		Timezone: "Asia/Tokyo", ASN: "AS2516", ISP: "KDDI Corporation",
	}
	badTel := Telemetry{
		Hostname: "aliyun-cn-test", ExitIPv4: "203.0.113.55", ExitIPv6: "2001:db8::1",
		DNSServers: "223.5.5.5,114.114.114.114", Timezone: "Asia/Shanghai", EpochUTC: 1700000000,
		NTPSynced: "no", Lang: "zh_CN.UTF-8", LCTime: "zh_CN.UTF-8", LCMonetary: "zh_CN.UTF-8",
		LCPaper: "zh_CN.UTF-8", KeyboardLayout: "us", FontCount: 12, HasCJKCNFonts: true, HasJPFonts: false,
		ChromiumInstalled: true, ChromiumPolicy: "", NodeVersion: "v22.12.0",
		NodeIntlTZ: "Asia/Shanghai", NodeIntlLocale: "zh-CN", ClaudeVersion: "", AnthropicHTTP: "401", AnthropicLatency: "0.21",
	}
	repBad := EvaluateTelemetry(badTel, badGeo, jp, policy, 1700000001)
	if len(repBad.Checks) != 14 {
		t.Fatalf("expected 14 checks, got %d", len(repBad.Checks))
	}
	if repBad.Score >= 50 {
		t.Errorf("expected low score for heavily mismatched host, got %d", repBad.Score)
	}
	if repBad.FixableCount < 7 {
		t.Errorf("expected many fixable checks, got %d", repBad.FixableCount)
	}

	// Well-aligned JP server
	goodTel := Telemetry{
		Hostname: "sakura-42", ExitIPv4: "203.0.113.55", IPv6Disabled: "1",
		DNSServers: "1.1.1.1,8.8.8.8", Timezone: "Asia/Tokyo", EpochUTC: 1700000000,
		NTPSynced: "yes", NTPService: "systemd-timesyncd",
		Lang: "ja_JP.UTF-8", LCAll: "ja_JP.UTF-8", Language: "ja_JP:ja",
		LCTime: "ja_JP.UTF-8", LCMonetary: "ja_JP.UTF-8", LCNumeric: "ja_JP.UTF-8", LCPaper: "ja_JP.UTF-8",
		KeyboardLayout: "jp", FontCount: 48, HasJPFonts: true,
		ChromiumInstalled: true, ChromiumPolicy: `{"WebRtcIPHandlingPolicy":"disable_non_proxied_udp"}`,
		NodeVersion: "v22.12.0", NodeIntlTZ: "Asia/Tokyo", NodeIntlLocale: "ja-JP",
		ClaudeVersion: "1.0.40 (Claude Code)", AnthropicHTTP: "401", AnthropicLatency: "0.14",
	}
	repGood := EvaluateTelemetry(goodTel, badGeo, jp, policy, 1700000001)
	if repGood.Score != 100 || repGood.Grade != "A+" {
		t.Errorf("expected 100 A+ for fully aligned JP host, got %d %s (fail=%d warn=%d)", repGood.Score, repGood.Grade, repGood.FailCount, repGood.WarnCount)
	}

	// Verify FixPlan builds safe backup + restore.sh
	plan := BuildFixPlan([]string{"timezone", "locale", "dns_align", "chromium_policy"}, jp, "")
	if len(plan.Actions) != 4 {
		t.Fatalf("expected 4 fix actions, got %d", len(plan.Actions))
	}
	for _, needle := range []string{"restore.sh", "backup_file", "Asia/Tokyo", "ja_JP.UTF-8", "disable_non_proxied_udp"} {
		if !strings.Contains(plan.FullScript, needle) {
			t.Errorf("fix script missing %q", needle)
		}
	}

	// Blocked country caps score
	cnGeo := &store.GeoInfo{IP: "203.0.113.99", CountryCode: "CN", CountryName: "China", Timezone: "Asia/Shanghai"}
	repCN := EvaluateTelemetry(goodTel, cnGeo, jp, policy, 1700000001)
	if repCN.Score > 35 {
		t.Errorf("expected CN blocked exit score capped <= 35, got %d", repCN.Score)
	}
}
