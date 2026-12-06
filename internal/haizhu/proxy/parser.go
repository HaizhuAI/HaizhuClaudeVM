package proxy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	yaml "go.yaml.in/yaml/v3"
)

// ParseResult contains parsed nodes plus non-fatal per-line warnings.
type ParseResult struct {
	Format   string            `json:"format"` // uri | clash_yaml | singbox_json | surge | base64_sub
	Nodes    []store.ProxyNode `json:"nodes"`
	Warnings []string          `json:"warnings,omitempty"`
}

// Parse auto-detects Clash/Mihomo YAML, sing-box JSON, Surge [Proxy], base64 subscription bundles,
// or newline-separated multi-protocol share URIs (vless, vmess, trojan, ss, hy2, tuic, socks5, http, wg).
func Parse(raw string, defaultGroup string) (ParseResult, error) {
	text := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
	if text == "" {
		return ParseResult{}, errors.New("empty proxy input")
	}

	// 1. sing-box JSON (contains "outbounds" or single outbound object)
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		if res, ok := tryParseSingBoxJSON(text, defaultGroup); ok {
			return res, nil
		}
	}

	// 2. Clash / Mihomo YAML (contains "proxies:")
	if looksLikeClashYAML(text) {
		res, err := parseClashYAML(text, defaultGroup)
		if err == nil && len(res.Nodes) > 0 {
			return res, nil
		}
	}

	// 3. Surge config
	if strings.Contains(text, "[Proxy]") {
		if res := parseSurge(text, defaultGroup); len(res.Nodes) > 0 {
			return res, nil
		}
	}

	// 4. Raw Base64 subscription (single or wrapped block without "://")
	format := "uri"
	if !strings.Contains(text, "://") {
		if decoded, err := decodeBase64Flexible(strings.ReplaceAll(strings.ReplaceAll(text, "\r", ""), "\n", "")); err == nil {
			decStr := strings.TrimSpace(string(decoded))
			if strings.Contains(decStr, "://") || looksLikeClashYAML(decStr) {
				if looksLikeClashYAML(decStr) {
					if res, err := parseClashYAML(decStr, defaultGroup); err == nil && len(res.Nodes) > 0 {
						res.Format = "base64_clash"
						return res, nil
					}
				}
				text = decStr
				format = "base64_sub"
			}
		}
	}

	// 5. Share URIs line by line (also supports host:port or host:port:user:pass shorthand)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	res := ParseResult{Format: format}
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		node, err := ParseURI(line)
		if err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("line %d: %v", i+1, err))
			continue
		}
		if node.Group == "" {
			node.Group = defaultGroup
		}
		enrichHintRegion(&node)
		res.Nodes = append(res.Nodes, node)
	}
	if len(res.Nodes) == 0 {
		if len(res.Warnings) > 0 {
			return res, fmt.Errorf("no valid nodes parsed (%s)", res.Warnings[0])
		}
		return res, errors.New("no valid proxy nodes found in input")
	}
	return res, nil
}

// FetchSubscription downloads a remote subscription URL and parses it.
func FetchSubscription(ctx context.Context, subURL, groupName string) (ParseResult, error) {
	u, err := url.Parse(strings.TrimSpace(subURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ParseResult{}, errors.New("subscription URL must be http or https")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ParseResult{}, err
	}
	req.Header.Set("User-Agent", "clash-verge/v2.0.0 mihomo/1.19 HaizhuClaudeVM/1.0.10bate")
	resp, err := client.Do(req)
	if err != nil {
		return ParseResult{}, fmt.Errorf("fetch subscription: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ParseResult{}, fmt.Errorf("subscription returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return ParseResult{}, fmt.Errorf("read subscription body: %w", err)
	}
	res, err := Parse(string(body), groupName)
	if err != nil {
		return res, err
	}
	for i := range res.Nodes {
		res.Nodes[i].SubscriptionURL = u.String()
	}
	return res, nil
}

// ParseURI parses a single proxy share URI.
func ParseURI(raw string) (store.ProxyNode, error) {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "vless://"):
		return parseVLESS(raw)
	case strings.HasPrefix(lower, "vmess://"):
		return parseVMess(raw)
	case strings.HasPrefix(lower, "trojan://"):
		return parseTrojan(raw)
	case strings.HasPrefix(lower, "ss://"):
		return parseShadowsocks(raw)
	case strings.HasPrefix(lower, "hy2://"), strings.HasPrefix(lower, "hysteria2://"):
		return parseHysteria2(raw)
	case strings.HasPrefix(lower, "tuic://"):
		return parseTUIC(raw)
	case strings.HasPrefix(lower, "socks5://"), strings.HasPrefix(lower, "socks://"), strings.HasPrefix(lower, "socks5h://"):
		return parseSOCKSOrHTTP(raw, "socks5")
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		return parseSOCKSOrHTTP(raw, "http")
	case strings.HasPrefix(lower, "wg://"), strings.HasPrefix(lower, "wireguard://"):
		return parseWireGuard(raw)
	default:
		// Support shorthand IP:PORT:USER:PASS or IP:PORT (common for residential ISP proxies)
		if n, ok := parseResidentialShorthand(raw); ok {
			return n, nil
		}
		return store.ProxyNode{}, fmt.Errorf("unsupported proxy scheme in %q", truncate(raw, 40))
	}
}

func parseVLESS(raw string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	port, err := parsePort(u.Port(), 443)
	if err != nil {
		return store.ProxyNode{}, err
	}
	q := u.Query()
	sec := strings.ToLower(q.Get("security"))
	name := unescapeFragment(u.Fragment, fmt.Sprintf("VLESS-%s:%d", u.Hostname(), port))
	n := store.ProxyNode{
		Name:            name,
		Protocol:        "vless",
		Server:          u.Hostname(),
		Port:            port,
		UUID:            u.User.Username(),
		Flow:            q.Get("flow"),
		Network:         firstStr(q.Get("type"), "tcp"),
		TLS:             sec == "tls" || sec == "reality" || sec == "xtls",
		SNI:             firstStr(q.Get("sni"), q.Get("peer")),
		ALPN:            splitNonEmpty(q.Get("alpn"), ","),
		Fingerprint:     firstStr(q.Get("fp"), "chrome"),
		SkipCertVerify:  isTruthy(q.Get("allowInsecure")) || isTruthy(q.Get("insecure")),
		RealityPubKey:   q.Get("pbk"),
		RealityShortID:  q.Get("sid"),
		RealitySpiderX:  q.Get("spx"),
		WSPath:          q.Get("path"),
		WSHost:          q.Get("host"),
		GRPCServiceName: firstStr(q.Get("serviceName"), q.Get("servicename")),
		RawURI:          raw,
		Status:          "untested",
	}
	if n.Server == "" || n.UUID == "" {
		return store.ProxyNode{}, errors.New("vless missing server or uuid")
	}
	return n, nil
}

func parseVMess(raw string) (store.ProxyNode, error) {
	payload := strings.TrimPrefix(raw, "vmess://")
	payload = strings.TrimPrefix(payload, "VMESS://")
	decoded, err := decodeBase64Flexible(payload)
	if err != nil {
		// Try standard URL-style vmess://uuid@host:port
		u, uErr := url.Parse(raw)
		if uErr != nil {
			return store.ProxyNode{}, fmt.Errorf("invalid vmess base64: %w", err)
		}
		port, _ := parsePort(u.Port(), 443)
		q := u.Query()
		return store.ProxyNode{
			Name:     unescapeFragment(u.Fragment, fmt.Sprintf("VMess-%s:%d", u.Hostname(), port)),
			Protocol: "vmess",
			Server:   u.Hostname(),
			Port:     port,
			UUID:     u.User.Username(),
			Cipher:   firstStr(q.Get("encryption"), "auto"),
			Network:  firstStr(q.Get("type"), "tcp"),
			TLS:      strings.EqualFold(q.Get("security"), "tls"),
			SNI:      q.Get("sni"),
			WSPath:   q.Get("path"),
			WSHost:   q.Get("host"),
			RawURI:   raw,
			Status:   "untested",
		}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(decoded, &m); err != nil {
		return store.ProxyNode{}, fmt.Errorf("invalid vmess json: %w", err)
	}
	server := anyStr(m["add"])
	port := anyInt(m["port"], 443)
	id := anyStr(m["id"])
	if server == "" || id == "" {
		return store.ProxyNode{}, errors.New("vmess missing add or id")
	}
	tlsVal := strings.ToLower(anyStr(m["tls"]))
	n := store.ProxyNode{
		Name:            firstStr(anyStr(m["ps"]), fmt.Sprintf("VMess-%s:%d", server, port)),
		Protocol:        "vmess",
		Server:          server,
		Port:            port,
		UUID:            id,
		AlterID:         anyInt(m["aid"], 0),
		Cipher:          firstStr(anyStr(m["scy"]), "auto"),
		Network:         firstStr(anyStr(m["net"]), "tcp"),
		TLS:             tlsVal == "tls" || tlsVal == "1" || tlsVal == "true",
		SNI:             firstStr(anyStr(m["sni"]), anyStr(m["host"])),
		ALPN:            splitNonEmpty(anyStr(m["alpn"]), ","),
		Fingerprint:     anyStr(m["fp"]),
		SkipCertVerify:  isTruthy(anyStr(m["skip-cert-verify"])),
		WSPath:          anyStr(m["path"]),
		WSHost:          anyStr(m["host"]),
		GRPCServiceName: anyStr(m["path"]),
		RawURI:          raw,
		Status:          "untested",
	}
	return n, nil
}

func parseTrojan(raw string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	port, err := parsePort(u.Port(), 443)
	if err != nil {
		return store.ProxyNode{}, err
	}
	q := u.Query()
	pwd := u.User.Username()
	if p2, ok := u.User.Password(); ok && pwd == "" {
		pwd = p2
	}
	if u.Hostname() == "" || pwd == "" {
		return store.ProxyNode{}, errors.New("trojan missing server or password")
	}
	return store.ProxyNode{
		Name:            unescapeFragment(u.Fragment, fmt.Sprintf("Trojan-%s:%d", u.Hostname(), port)),
		Protocol:        "trojan",
		Server:          u.Hostname(),
		Port:            port,
		Password:        pwd,
		Network:         firstStr(q.Get("type"), "tcp"),
		TLS:             true,
		SNI:             firstStr(q.Get("sni"), q.Get("peer"), u.Hostname()),
		ALPN:            splitNonEmpty(q.Get("alpn"), ","),
		Fingerprint:     firstStr(q.Get("fp"), "chrome"),
		SkipCertVerify:  isTruthy(q.Get("allowInsecure")) || isTruthy(q.Get("insecure")),
		WSPath:          q.Get("path"),
		WSHost:          q.Get("host"),
		GRPCServiceName: q.Get("serviceName"),
		RawURI:          raw,
		Status:          "untested",
	}, nil
}

func parseShadowsocks(raw string) (store.ProxyNode, error) {
	body := raw[5:] // strip ss://
	var remark string
	if idx := strings.IndexByte(body, '#'); idx >= 0 {
		remark = unescapeFragment(body[idx+1:], "")
		body = body[:idx]
	}
	if idx := strings.IndexByte(body, '?'); idx >= 0 {
		body = body[:idx]
	}
	var method, password, server string
	var port int
	if at := strings.LastIndexByte(body, '@'); at >= 0 {
		userInfo := body[:at]
		hostPort := body[at+1:]
		if !strings.Contains(userInfo, ":") {
			if dec, err := decodeBase64Flexible(userInfo); err == nil {
				userInfo = string(dec)
			}
		} else if unesc, err := url.QueryUnescape(userInfo); err == nil {
			userInfo = unesc
		}
		parts := strings.SplitN(userInfo, ":", 2)
		if len(parts) != 2 {
			return store.ProxyNode{}, errors.New("invalid ss userinfo")
		}
		method, password = parts[0], parts[1]
		u, err := url.Parse("http://" + hostPort)
		if err != nil {
			return store.ProxyNode{}, err
		}
		server = u.Hostname()
		port, err = parsePort(u.Port(), 8388)
		if err != nil {
			return store.ProxyNode{}, err
		}
	} else {
		dec, err := decodeBase64Flexible(body)
		if err != nil {
			return store.ProxyNode{}, errors.New("invalid legacy ss base64")
		}
		return parseShadowsocks("ss://" + string(dec) + "#" + url.QueryEscape(remark))
	}
	if server == "" || method == "" {
		return store.ProxyNode{}, errors.New("ss missing server or cipher")
	}
	return store.ProxyNode{
		Name:     firstStr(remark, fmt.Sprintf("SS-%s:%d", server, port)),
		Protocol: "ss",
		Server:   server,
		Port:     port,
		Cipher:   method,
		Password: password,
		RawURI:   raw,
		Status:   "untested",
	}, nil
}

func parseHysteria2(raw string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	port, err := parsePort(u.Port(), 443)
	if err != nil {
		return store.ProxyNode{}, err
	}
	q := u.Query()
	pwd := u.User.Username()
	if p2, ok := u.User.Password(); ok && p2 != "" {
		pwd = pwd + ":" + p2
	}
	if u.Hostname() == "" || pwd == "" {
		return store.ProxyNode{}, errors.New("hysteria2 missing server or auth")
	}
	return store.ProxyNode{
		Name:           unescapeFragment(u.Fragment, fmt.Sprintf("HY2-%s:%d", u.Hostname(), port)),
		Protocol:       "hysteria2",
		Server:         u.Hostname(),
		Port:           port,
		Password:       pwd,
		TLS:            true,
		SNI:            firstStr(q.Get("sni"), u.Hostname()),
		SkipCertVerify: isTruthy(q.Get("insecure")),
		Obfs:           q.Get("obfs"),
		ObfsPassword:   q.Get("obfs-password"),
		UpMbps:         anyInt(q.Get("upmbps"), 100),
		DownMbps:       anyInt(q.Get("downmbps"), 200),
		RawURI:         raw,
		Status:         "untested",
	}, nil
}

func parseTUIC(raw string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	port, err := parsePort(u.Port(), 443)
	if err != nil {
		return store.ProxyNode{}, err
	}
	q := u.Query()
	pwd, _ := u.User.Password()
	return store.ProxyNode{
		Name:           unescapeFragment(u.Fragment, fmt.Sprintf("TUIC-%s:%d", u.Hostname(), port)),
		Protocol:       "tuic",
		Server:         u.Hostname(),
		Port:           port,
		UUID:           u.User.Username(),
		Password:       pwd,
		TLS:            true,
		SNI:            firstStr(q.Get("sni"), u.Hostname()),
		ALPN:           splitNonEmpty(q.Get("alpn"), ","),
		SkipCertVerify: isTruthy(q.Get("allow_insecure")) || isTruthy(q.Get("insecure")),
		CongestionCtrl: firstStr(q.Get("congestion_control"), "bbr"),
		UDPRelayMode:   firstStr(q.Get("udp_relay_mode"), "native"),
		RawURI:         raw,
		Status:         "untested",
	}, nil
}

func parseSOCKSOrHTTP(raw, proto string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	defPort := 1080
	if proto == "http" {
		if strings.EqualFold(u.Scheme, "https") {
			defPort = 443
		} else {
			defPort = 8080
		}
	}
	port, err := parsePort(u.Port(), defPort)
	if err != nil {
		return store.ProxyNode{}, err
	}
	if u.Hostname() == "" {
		return store.ProxyNode{}, errors.New("missing server host")
	}
	var user, pass string
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
		// Some socks5://base64(user:pass)@host:port share links
		if pass == "" && user != "" {
			if dec, err := decodeBase64Flexible(user); err == nil && strings.Contains(string(dec), ":") {
				parts := strings.SplitN(string(dec), ":", 2)
				user, pass = parts[0], parts[1]
			}
		}
	}
	return store.ProxyNode{
		Name:     unescapeFragment(u.Fragment, fmt.Sprintf("%s-%s:%d", strings.ToUpper(proto), u.Hostname(), port)),
		Protocol: proto,
		Server:   u.Hostname(),
		Port:     port,
		Username: user,
		Password: pass,
		TLS:      strings.EqualFold(u.Scheme, "https"),
		RawURI:   raw,
		Status:   "untested",
	}, nil
}

func parseWireGuard(raw string) (store.ProxyNode, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return store.ProxyNode{}, err
	}
	port, err := parsePort(u.Port(), 51820)
	if err != nil {
		return store.ProxyNode{}, err
	}
	q := u.Query()
	return store.ProxyNode{
		Name:     unescapeFragment(u.Fragment, fmt.Sprintf("WG-%s:%d", u.Hostname(), port)),
		Protocol: "wireguard",
		Server:   u.Hostname(),
		Port:     port,
		Password: u.User.Username(), // private key
		Extra: map[string]string{
			"public_key": q.Get("publickey"),
			"address":    firstStr(q.Get("address"), "10.0.0.2/32"),
			"mtu":        firstStr(q.Get("mtu"), "1280"),
			"reserved":   q.Get("reserved"),
		},
		RawURI: raw,
		Status: "untested",
	}, nil
}

func parseResidentialShorthand(line string) (store.ProxyNode, bool) {
	parts := strings.Split(line, ":")
	if len(parts) != 2 && len(parts) != 4 {
		return store.ProxyNode{}, false
	}
	port, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || port <= 0 || port > 65535 {
		return store.ProxyNode{}, false
	}
	host := strings.TrimSpace(parts[0])
	if host == "" || strings.ContainsAny(host, " \t/\\") {
		return store.ProxyNode{}, false
	}
	n := store.ProxyNode{
		Name:     fmt.Sprintf("SOCKS5-%s:%d", host, port),
		Protocol: "socks5",
		Server:   host,
		Port:     port,
		RawURI:   line,
		Status:   "untested",
	}
	if len(parts) == 4 {
		n.Username = parts[2]
		n.Password = parts[3]
	}
	return n, true
}

func looksLikeClashYAML(text string) bool {
	return strings.Contains(text, "\nproxies:") || strings.HasPrefix(text, "proxies:")
}

func parseClashYAML(text, defaultGroup string) (ParseResult, error) {
	var doc struct {
		Proxies []map[string]any `yaml:"proxies"`
	}
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return ParseResult{}, err
	}
	res := ParseResult{Format: "clash_yaml"}
	for idx, p := range doc.Proxies {
		typ := strings.ToLower(anyStr(p["type"]))
		server := anyStr(p["server"])
		port := anyInt(p["port"], 0)
		name := firstStr(anyStr(p["name"]), fmt.Sprintf("%s-%d", strings.ToUpper(typ), idx+1))
		if server == "" || port <= 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("proxy %q missing server/port", name))
			continue
		}
		proto := typ
		switch typ {
		case "shadowsocks":
			proto = "ss"
		case "hy2":
			proto = "hysteria2"
		case "socks":
			proto = "socks5"
		}
		n := store.ProxyNode{
			Name:           name,
			Group:          defaultGroup,
			Protocol:       proto,
			Server:         server,
			Port:           port,
			Username:       anyStr(p["username"]),
			Password:       anyStr(p["password"]),
			UUID:           anyStr(p["uuid"]),
			AlterID:        anyInt(p["alterId"], 0),
			Cipher:         anyStr(p["cipher"]),
			Flow:           anyStr(p["flow"]),
			Network:        firstStr(anyStr(p["network"]), "tcp"),
			TLS:            anyBool(p["tls"]) || proto == "trojan" || proto == "hysteria2" || proto == "tuic",
			SNI:            firstStr(anyStr(p["servername"]), anyStr(p["sni"])),
			Fingerprint:    anyStr(p["client-fingerprint"]),
			SkipCertVerify: anyBool(p["skip-cert-verify"]),
			Obfs:           anyStr(p["obfs"]),
			ObfsPassword:   anyStr(p["obfs-password"]),
			CongestionCtrl: anyStr(p["congestion-controller"]),
			UDPRelayMode:   anyStr(p["udp-relay-mode"]),
			Status:         "untested",
		}
		if alpn, ok := p["alpn"].([]any); ok {
			for _, a := range alpn {
				if s := anyStr(a); s != "" {
					n.ALPN = append(n.ALPN, s)
				}
			}
		}
		if ro, ok := p["reality-opts"].(map[string]any); ok {
			n.TLS = true
			n.RealityPubKey = anyStr(ro["public-key"])
			n.RealityShortID = anyStr(ro["short-id"])
		}
		if ws, ok := p["ws-opts"].(map[string]any); ok {
			n.WSPath = anyStr(ws["path"])
			if hdrs, ok := ws["headers"].(map[string]any); ok {
				n.WSHost = firstStr(anyStr(hdrs["Host"]), anyStr(hdrs["host"]))
			}
		}
		if gr, ok := p["grpc-opts"].(map[string]any); ok {
			n.GRPCServiceName = anyStr(gr["grpc-service-name"])
		}
		enrichHintRegion(&n)
		res.Nodes = append(res.Nodes, n)
	}
	return res, nil
}

func tryParseSingBoxJSON(text, defaultGroup string) (ParseResult, bool) {
	var root struct {
		Outbounds []map[string]any `json:"outbounds"`
	}
	if err := json.Unmarshal([]byte(text), &root); err != nil || len(root.Outbounds) == 0 {
		var single map[string]any
		if err2 := json.Unmarshal([]byte(text), &single); err2 == nil && anyStr(single["server"]) != "" {
			root.Outbounds = []map[string]any{single}
		} else {
			return ParseResult{}, false
		}
	}
	res := ParseResult{Format: "singbox_json"}
	skipTypes := map[string]bool{"direct": true, "block": true, "dns": true, "selector": true, "urltest": true}
	for _, ob := range root.Outbounds {
		typ := strings.ToLower(anyStr(ob["type"]))
		if skipTypes[typ] {
			continue
		}
		server := anyStr(ob["server"])
		port := anyInt(ob["server_port"], 0)
		if server == "" || port <= 0 {
			continue
		}
		proto := typ
		if typ == "shadowsocks" {
			proto = "ss"
		} else if typ == "socks" {
			proto = "socks5"
		}
		n := store.ProxyNode{
			Name:     firstStr(anyStr(ob["tag"]), fmt.Sprintf("%s-%s:%d", strings.ToUpper(proto), server, port)),
			Group:    defaultGroup,
			Protocol: proto,
			Server:   server,
			Port:     port,
			UUID:     anyStr(ob["uuid"]),
			Username: anyStr(ob["username"]),
			Password: anyStr(ob["password"]),
			Cipher:   firstStr(anyStr(ob["method"]), anyStr(ob["security"])),
			Flow:     anyStr(ob["flow"]),
			Status:   "untested",
		}
		if tlsObj, ok := ob["tls"].(map[string]any); ok {
			n.TLS = anyBool(tlsObj["enabled"])
			n.SNI = anyStr(tlsObj["server_name"])
			n.SkipCertVerify = anyBool(tlsObj["insecure"])
			if utls, ok := tlsObj["utls"].(map[string]any); ok {
				n.Fingerprint = anyStr(utls["fingerprint"])
			}
			if reality, ok := tlsObj["reality"].(map[string]any); ok && anyBool(reality["enabled"]) {
				n.RealityPubKey = anyStr(reality["public_key"])
				n.RealityShortID = anyStr(reality["short_id"])
			}
		}
		if tr, ok := ob["transport"].(map[string]any); ok {
			n.Network = anyStr(tr["type"])
			n.WSPath = anyStr(tr["path"])
			n.GRPCServiceName = anyStr(tr["service_name"])
			if hdrs, ok := tr["headers"].(map[string]any); ok {
				n.WSHost = anyStr(hdrs["Host"])
			}
		}
		enrichHintRegion(&n)
		res.Nodes = append(res.Nodes, n)
	}
	return res, len(res.Nodes) > 0
}

func parseSurge(text, defaultGroup string) ParseResult {
	res := ParseResult{Format: "surge"}
	inSection := false
	for _, rawLine := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "[") {
			inSection = strings.EqualFold(line, "[Proxy]")
			continue
		}
		if !inSection || line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		name := strings.TrimSpace(line[:eq])
		fields := strings.Split(line[eq+1:], ",")
		if len(fields) < 3 {
			continue
		}
		typ := strings.ToLower(strings.TrimSpace(fields[0]))
		server := strings.TrimSpace(fields[1])
		port, err := strconv.Atoi(strings.TrimSpace(fields[2]))
		if err != nil || port <= 0 {
			continue
		}
		n := store.ProxyNode{
			Name:     name,
			Group:    defaultGroup,
			Protocol: typ,
			Server:   server,
			Port:     port,
			Status:   "untested",
		}
		if typ == "https" {
			n.Protocol = "http"
			n.TLS = true
		} else if typ == "socks5-tls" {
			n.Protocol = "socks5"
			n.TLS = true
		}
		for _, f := range fields[3:] {
			kv := strings.SplitN(strings.TrimSpace(f), "=", 2)
			if len(kv) != 2 {
				continue
			}
			k := strings.ToLower(strings.TrimSpace(kv[0]))
			v := strings.Trim(strings.TrimSpace(kv[1]), `"`)
			switch k {
			case "username":
				n.Username = v
			case "password":
				n.Password = v
			case "encrypt-method":
				n.Cipher = v
			case "sni":
				n.SNI = v
			case "tls":
				n.TLS = isTruthy(v)
			case "skip-cert-verify":
				n.SkipCertVerify = isTruthy(v)
			case "ws":
				if isTruthy(v) {
					n.Network = "ws"
				}
			case "ws-path":
				n.WSPath = v
			}
		}
		enrichHintRegion(&n)
		res.Nodes = append(res.Nodes, n)
	}
	return res
}

func enrichHintRegion(n *store.ProxyNode) {
	if n.HintRegion != "" {
		return
	}
	if p, ok := region.GuessFromNodeName(n.Name); ok {
		n.HintRegion = p.RegionCode
	}
}

func decodeBase64Flexible(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "-", "+")
	s = strings.ReplaceAll(s, "_", "/")
	if mod := len(s) % 4; mod != 0 {
		s += strings.Repeat("=", 4-mod)
	}
	return base64.StdEncoding.DecodeString(s)
}

func parsePort(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	p, err := strconv.Atoi(s)
	if err != nil || p <= 0 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return p, nil
}

func unescapeFragment(frag, fallback string) string {
	if frag == "" {
		return fallback
	}
	if dec, err := url.QueryUnescape(frag); err == nil && strings.TrimSpace(dec) != "" {
		return strings.TrimSpace(dec)
	}
	return strings.TrimSpace(frag)
}

func splitNonEmpty(s, sep string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, sep) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func isTruthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func firstStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func anyStr(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func anyInt(v any, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil {
			return n
		}
	}
	return def
}

func anyBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return isTruthy(t)
	case int:
		return t != 0
	}
	return false
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
