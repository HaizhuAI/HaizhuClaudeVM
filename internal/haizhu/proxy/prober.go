package proxy

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/exitpolicy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	xproxy "golang.org/x/net/proxy"
)

// ProbeResult captures TCP latency and optional real GeoIP egress attribution.
type ProbeResult struct {
	NodeID       string         `json:"node_id"`
	LatencyMs    int            `json:"latency_ms"`
	Status       string         `json:"status"` // online | degraded | offline | blocked
	Geo          *store.GeoInfo `json:"geo,omitempty"`
	ExitVerified bool           `json:"exit_verified"`
	Message      string         `json:"message"`
	Error        string         `json:"error,omitempty"`
}

// ProbeNode checks TCP reachability and, for direct HTTP/SOCKS5 proxies (or when external core port is given),
// performs real GeoIP egress verification evaluated against ExitPolicyConfig.
func ProbeNode(ctx context.Context, node store.ProxyNode, policy store.ExitPolicyConfig, timeout time.Duration) ProbeResult {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	addr := net.JoinHostPort(node.Server, strconv.Itoa(node.Port))

	start := time.Now()
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return ProbeResult{
			NodeID:    node.ID,
			LatencyMs: -1,
			Status:    "offline",
			Message:   fmt.Sprintf("TCP 连接 %s 失败", addr),
			Error:     err.Error(),
		}
	}
	_ = conn.Close()
	latency := int(time.Since(start).Milliseconds())
	if latency == 0 {
		latency = 1
	}

	res := ProbeResult{
		NodeID:    node.ID,
		LatencyMs: latency,
		Status:    "online",
		Message:   fmt.Sprintf("TCP 握手成功 (%dms)", latency),
	}

	// For native SOCKS5/HTTP proxies we can directly query real exit IP without external core.
	if node.Protocol == "socks5" || node.Protocol == "http" {
		client, err := HTTPClientViaNode(node, timeout)
		if err == nil {
			geo, geoErr := FetchGeoIP(ctx, client)
			if geoErr == nil && geo != nil {
				verdict := exitpolicy.Evaluate(geo, policy)
				geo.IPType = verdict.IPType
				geo.PolicyState = verdict.State
				geo.PolicyReason = verdict.Reason
				geo.CheckedAt = time.Now().UTC().Format(time.RFC3339)
				res.Geo = geo
				res.ExitVerified = true
				switch verdict.State {
				case exitpolicy.StateBlock:
					res.Status = "blocked"
				case exitpolicy.StateWarn, exitpolicy.StateUnknown:
					res.Status = "degraded"
				default:
					res.Status = "online"
				}
				res.Message = fmt.Sprintf("实测出口 %s (%s · %s, %dms)", geo.IP, geo.CountryCode, geo.Timezone, latency)
			} else if geoErr != nil {
				res.Status = "degraded"
				res.Message = fmt.Sprintf("TCP 可达 (%dms)，但代理出口探测失败: %v", latency, geoErr)
				res.Error = geoErr.Error()
			}
		}
	} else {
		// For VLESS/VMess/Trojan/SS/Hysteria2, TCP handshake is verified directly.
		// Full egress lookup requires external Mihomo/sing-box core (or probing through a running Box port).
		res.Message = fmt.Sprintf("TCP 入口可达 (%dms)；配置 Mihomo/sing-box 核心后可做端到端出口 IP 校验", latency)
	}
	return res
}

// ProbeLocalProxyPort probes a running local mixed/socks5 proxy port (e.g., managed Mihomo/sing-box).
func ProbeLocalProxyPort(ctx context.Context, port int, policy store.ExitPolicyConfig, timeout time.Duration) (*store.GeoInfo, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	client, err := HTTPClientViaNode(store.ProxyNode{
		Protocol: "socks5",
		Server:   "127.0.0.1",
		Port:     port,
	}, timeout)
	if err != nil {
		return nil, err
	}
	geo, err := FetchGeoIP(ctx, client)
	if err != nil {
		return nil, err
	}
	verdict := exitpolicy.Evaluate(geo, policy)
	geo.IPType = verdict.IPType
	geo.PolicyState = verdict.State
	geo.PolicyReason = verdict.Reason
	geo.CheckedAt = time.Now().UTC().Format(time.RFC3339)
	return geo, nil
}

// HTTPClientViaNode creates an *http.Client routed strictly through a SOCKS5 or HTTP/HTTPS proxy node.
func HTTPClientViaNode(node store.ProxyNode, timeout time.Duration) (*http.Client, error) {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: node.SkipCertVerify},
		ForceAttemptHTTP2: false,
	}
	switch node.Protocol {
	case "socks5":
		var auth *xproxy.Auth
		if node.Username != "" || node.Password != "" {
			auth = &xproxy.Auth{User: node.Username, Password: node.Password}
		}
		d, err := xproxy.SOCKS5("tcp", net.JoinHostPort(node.Server, strconv.Itoa(node.Port)), auth, &net.Dialer{Timeout: timeout})
		if err != nil {
			return nil, err
		}
		if cd, ok := d.(xproxy.ContextDialer); ok {
			tr.DialContext = cd.DialContext
		} else {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return d.Dial(network, addr)
			}
		}
	case "http":
		scheme := "http"
		if node.TLS {
			scheme = "https"
		}
		u := &url.URL{
			Scheme: scheme,
			Host:   net.JoinHostPort(node.Server, strconv.Itoa(node.Port)),
		}
		if node.Username != "" || node.Password != "" {
			u.User = url.UserPassword(node.Username, node.Password)
		}
		tr.Proxy = http.ProxyURL(u)
	default:
		return nil, fmt.Errorf("direct HTTP client unsupported for %s; use mihomo/sing-box core", node.Protocol)
	}
	return &http.Client{Transport: tr, Timeout: timeout}, nil
}

// FetchGeoIP queries multiple public GeoIP JSON endpoints with automatic fallback.
func FetchGeoIP(ctx context.Context, client *http.Client) (*store.GeoInfo, error) {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	var lastErr error

	// Provider 1: ipwho.is (HTTPS, rich timezone + connection ASN/ISP)
	if geo, err := fetchIPWhoIs(ctx, client); err == nil && geo.IP != "" {
		return geo, nil
	} else {
		lastErr = err
	}

	// Provider 2: ipapi.co
	if geo, err := fetchIPAPICo(ctx, client); err == nil && geo.IP != "" {
		return geo, nil
	} else {
		lastErr = err
	}

	// Provider 3: ipinfo.io
	if geo, err := fetchIPInfo(ctx, client); err == nil && geo.IP != "" {
		return geo, nil
	} else {
		lastErr = err
	}

	return nil, fmt.Errorf("all GeoIP providers failed: %w", lastErr)
}

func doJSONGet(ctx context.Context, client *http.Client, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "curl/8.7.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s returned HTTP %d", endpoint, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func fetchIPWhoIs(ctx context.Context, client *http.Client) (*store.GeoInfo, error) {
	var resp struct {
		Success     bool    `json:"success"`
		IP          string  `json:"ip"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Region      string  `json:"region"`
		RegionCode  string  `json:"region_code"`
		City        string  `json:"city"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Connection  struct {
			ASN int    `json:"asn"`
			Org string `json:"org"`
			ISP string `json:"isp"`
		} `json:"connection"`
		Timezone struct {
			ID string `json:"id"`
		} `json:"timezone"`
	}
	if err := doJSONGet(ctx, client, "https://ipwho.is/", &resp); err != nil {
		return nil, err
	}
	if !resp.Success || resp.IP == "" {
		return nil, fmt.Errorf("ipwho.is returned unsuccessful response")
	}
	asn := ""
	if resp.Connection.ASN > 0 {
		asn = fmt.Sprintf("AS%d", resp.Connection.ASN)
	}
	return &store.GeoInfo{
		IP:          resp.IP,
		CountryCode: strings.ToUpper(resp.CountryCode),
		CountryName: resp.Country,
		Region:      resp.Region,
		RegionCode:  resp.RegionCode,
		City:        resp.City,
		Timezone:    resp.Timezone.ID,
		Latitude:    resp.Latitude,
		Longitude:   resp.Longitude,
		ASN:         asn,
		ISP:         resp.Connection.ISP,
		Org:         resp.Connection.Org,
		Source:      "ipwho.is",
	}, nil
}

func fetchIPAPICo(ctx context.Context, client *http.Client) (*store.GeoInfo, error) {
	var resp struct {
		IP          string  `json:"ip"`
		City        string  `json:"city"`
		Region      string  `json:"region"`
		RegionCode  string  `json:"region_code"`
		CountryCode string  `json:"country_code"`
		CountryName string  `json:"country_name"`
		Timezone    string  `json:"timezone"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		ASN         string  `json:"asn"`
		Org         string  `json:"org"`
		Error       bool    `json:"error"`
	}
	if err := doJSONGet(ctx, client, "https://ipapi.co/json/", &resp); err != nil {
		return nil, err
	}
	if resp.Error || resp.IP == "" {
		return nil, fmt.Errorf("ipapi.co returned error")
	}
	return &store.GeoInfo{
		IP:          resp.IP,
		CountryCode: strings.ToUpper(resp.CountryCode),
		CountryName: resp.CountryName,
		Region:      resp.Region,
		RegionCode:  resp.RegionCode,
		City:        resp.City,
		Timezone:    resp.Timezone,
		Latitude:    resp.Latitude,
		Longitude:   resp.Longitude,
		ASN:         resp.ASN,
		ISP:         resp.Org,
		Org:         resp.Org,
		Source:      "ipapi.co",
	}, nil
}

func fetchIPInfo(ctx context.Context, client *http.Client) (*store.GeoInfo, error) {
	var resp struct {
		IP       string `json:"ip"`
		City     string `json:"city"`
		Region   string `json:"region"`
		Country  string `json:"country"`
		Loc      string `json:"loc"`
		Org      string `json:"org"`
		Timezone string `json:"timezone"`
	}
	if err := doJSONGet(ctx, client, "https://ipinfo.io/json", &resp); err != nil {
		return nil, err
	}
	if resp.IP == "" {
		return nil, fmt.Errorf("ipinfo.io empty ip")
	}
	var lat, lon float64
	if parts := strings.Split(resp.Loc, ","); len(parts) == 2 {
		lat, _ = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		lon, _ = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	}
	asn, org := "", resp.Org
	if strings.HasPrefix(resp.Org, "AS") {
		if sp := strings.IndexByte(resp.Org, ' '); sp > 0 {
			asn = resp.Org[:sp]
			org = strings.TrimSpace(resp.Org[sp+1:])
		}
	}
	return &store.GeoInfo{
		IP:          resp.IP,
		CountryCode: strings.ToUpper(resp.Country),
		CountryName: resp.Country,
		Region:      resp.Region,
		City:        resp.City,
		Timezone:    resp.Timezone,
		Latitude:    lat,
		Longitude:   lon,
		ASN:         asn,
		ISP:         org,
		Org:         org,
		Source:      "ipinfo.io",
	}, nil
}
