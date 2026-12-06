package exitpolicy

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

const (
	StatePass    = "pass"
	StateWarn    = "warn"
	StateBlock   = "block"
	StateUnknown = "unknown"
)

// Result captures the outcome of evaluating an exit IP against ExitPolicyConfig.
type Result struct {
	State      string `json:"state"`
	Reason     string `json:"reason"`
	IPType     string `json:"ip_type"`
	RiskSignal string `json:"risk_signal,omitempty"`
}

var datacenterKeywords = []string{
	"amazon", "aws", "google cloud", "google llc", "microsoft", "azure",
	"digitalocean", "vultr", "linode", "akamai connected cloud", "hetzner",
	"ovh", "oracle cloud", "alibaba", "aliyun", "tencent", "huawei cloud",
	"choopa", "contabo", "scaleway", "upcloud", "kamatera", "racknerd",
	"cloudcone", "bandwagon", "it7", "hostinger", "datacamp", "m247",
	"zenlayer", "dmit", "leaseweb", "psychz", "quadranet", "colocrossing",
	"frantech", "buyvm", "stark industries", "g-core", "gcore", "clouvider",
	"tzulo", "dedipath", "performive", "serverius", "worldstream",
}

var vpnKeywords = []string{
	"nordvpn", "expressvpn", "surfshark", "mullvad", "proton", "pia ",
	"private internet access", "windscribe", "cyberghost", "ipvanish", "cloudflare warp",
}

var residentialKeywords = []string{
	"comcast", "xfinity", "at&t", "verizon", "spectrum", "charter", "cox ",
	"t-mobile", "sprint", "frontier", "centurylink", "lumen", "optimum",
	"ntt", "kddi", "softbank", "sony network", "so-net", "ocn", "biglobe", "nifty",
	"bt ", "british telecommunications", "virgin media", "sky uk", "talktalk", "vodafone",
	"deutsche telekom", "o2 deutschland", "telefonica", "orange", "free sas", "sfr", "bouygues",
	"rogers", "bell canada", "telus", "shaw ", "telstra", "optus", "tpg ",
	"singtel", "starhub", "m1 ", "kt corp", "sk broadband", "lg uplus",
	"chunghwa", "hinet", "taiwan mobile", "far eastone", "kpn", "ziggo", "swisscom", "telia",
}

// ClassifyIP estimates whether an exit IP belongs to a residential ISP, datacenter, or VPN provider.
func ClassifyIP(isp, org string) string {
	haystack := strings.ToLower(strings.TrimSpace(isp + " " + org))
	if haystack == "" {
		return "unknown"
	}
	for _, kw := range vpnKeywords {
		if strings.Contains(haystack, kw) {
			return "vpn"
		}
	}
	for _, kw := range datacenterKeywords {
		if strings.Contains(haystack, kw) {
			return "datacenter"
		}
	}
	for _, kw := range residentialKeywords {
		if strings.Contains(haystack, kw) {
			return "residential"
		}
	}
	return "isp"
}

// Evaluate checks an observed exit IP + GeoInfo against the user's ExitPolicyConfig.
// Under Fail-Closed semantics, private/invalid/unknown countries are denied or flagged.
func Evaluate(geo *store.GeoInfo, policy store.ExitPolicyConfig) Result {
	if geo == nil || strings.TrimSpace(geo.IP) == "" {
		if policy.FailClosed {
			return Result{
				State:  StateUnknown,
				Reason: "未获取到有效出口 IP，Fail-Closed 策略要求保持外网隔离直至校验通过",
				IPType: "unknown",
			}
		}
		return Result{
			State:  StateWarn,
			Reason: "未获取到出口 IP 归属信息",
			IPType: "unknown",
		}
	}

	addr, err := netip.ParseAddr(strings.TrimSpace(geo.IP))
	if err != nil || !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() {
		return Result{
			State:  StateBlock,
			Reason: fmt.Sprintf("出口地址 %s 非有效公网单播 IP，禁止放行", geo.IP),
			IPType: "unknown",
		}
	}

	ipType := geo.IPType
	if ipType == "" || ipType == "unknown" {
		ipType = ClassifyIP(geo.ISP, geo.Org)
	}

	cc := strings.ToUpper(strings.TrimSpace(geo.CountryCode))
	if len(cc) != 2 || cc == "XX" || cc == "ZZ" {
		return Result{
			State:  StateUnknown,
			Reason: fmt.Sprintf("出口 IP %s 无法确认国家/地区代码，建议更换可验证节点", geo.IP),
			IPType: ipType,
		}
	}

	for _, blocked := range policy.BlockedCountries {
		if strings.EqualFold(strings.TrimSpace(blocked), cc) {
			return Result{
				State:      StateBlock,
				Reason:     fmt.Sprintf("出口国家/地区 %s (%s) 命中受限黑名单，Fail-Closed 拒绝放行", cc, geo.CountryName),
				IPType:     ipType,
				RiskSignal: "blocked_country",
			}
		}
	}

	if len(policy.AllowedCountries) > 0 {
		allowed := false
		for _, okCC := range policy.AllowedCountries {
			if strings.EqualFold(strings.TrimSpace(okCC), cc) {
				allowed = true
				break
			}
		}
		if !allowed {
			return Result{
				State:      StateBlock,
				Reason:     fmt.Sprintf("出口国家/地区 %s 不在允许白名单 (%s) 内", cc, strings.Join(policy.AllowedCountries, ", ")),
				IPType:     ipType,
				RiskSignal: "not_in_allowlist",
			}
		}
	}

	if ipType == "vpn" && policy.DenyDatacenterWarn {
		return Result{
			State:      StateWarn,
			Reason:     fmt.Sprintf("出口位于 %s，但 ASN/ISP (%s) 疑似公共商业 VPN，建议使用独享/住宅落地 IP", cc, firstNonEmpty(geo.ISP, geo.Org)),
			IPType:     ipType,
			RiskSignal: "public_vpn",
		}
	}
	if ipType == "datacenter" && policy.DenyDatacenterWarn {
		return Result{
			State:      StateWarn,
			Reason:     fmt.Sprintf("出口位于 %s (%s)，地区合规，但属于数据中心/机房段，建议配合链式住宅落地节点", cc, firstNonEmpty(geo.ISP, geo.Org)),
			IPType:     ipType,
			RiskSignal: "datacenter_ip",
		}
	}

	return Result{
		State:  StatePass,
		Reason: fmt.Sprintf("出口 IP %s 位于 %s (%s)，类型 %s，符合出口策略", geo.IP, cc, firstNonEmpty(geo.City, geo.CountryName), ipType),
		IPType: ipType,
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			return v
		}
	}
	return "unknown"
}
