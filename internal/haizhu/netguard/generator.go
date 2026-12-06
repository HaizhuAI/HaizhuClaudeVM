package netguard

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	yaml "go.yaml.in/yaml/v3"
)

// Options controls Fail-Closed Mihomo / sing-box / firewall generation.
type Options struct {
	MixedPort        int
	SOCKSPort        int
	HTTPPort         int
	ControllerPort   int
	EnableTUN        bool
	TUNStack         string // system | gvisor | mixed
	BlockIPv6        bool
	BlockQUIC        bool
	BlockLAN         bool
	FailClosed       bool
	EnforceRemoteDNS bool
	DNSUpstream      []string
	SSHPort          int
	ProtectSSH       bool
}

// DefaultOptions builds safe defaults from Box + ExitPolicyConfig.
func DefaultOptions(box store.Box, policy store.ExitPolicyConfig, enableTUN bool) Options {
	port := box.LocalProxyPort
	if port <= 0 {
		port = 17890
	}
	dns := box.Locale.DNSUpstream
	if len(dns) == 0 {
		dns = []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"}
	}
	return Options{
		MixedPort:        port,
		SOCKSPort:        port,
		ControllerPort:   port + 1000,
		EnableTUN:        enableTUN,
		TUNStack:         "gvisor",
		BlockIPv6:        box.Fingerprint.BlockIPv6 || policy.BlockIPv6,
		BlockQUIC:        box.Fingerprint.BlockQUIC || policy.BlockQUIC,
		BlockLAN:         box.Fingerprint.BlockLAN || policy.BlockLAN,
		FailClosed:       box.Fingerprint.FailClosed || policy.FailClosed,
		EnforceRemoteDNS: policy.EnforceRemoteDNS,
		DNSUpstream:      dns,
		SSHPort:          22,
		ProtectSSH:       policy.ProtectSSHPort,
	}
}

// GenerateMihomoYAML renders a complete Fail-Closed Mihomo (Clash Meta) config
// forcing 100% of guest traffic and DNS through the selected node (with optional relay hop).
func GenerateMihomoYAML(exitNode store.ProxyNode, relayNode *store.ProxyNode, opts Options) (string, error) {
	proxies := []map[string]any{}
	relayName := ""
	if relayNode != nil && relayNode.Server != "" {
		relayName = "HOP-RELAY"
		proxies = append(proxies, nodeToMihomoMap(*relayNode, relayName, ""))
	}
	exitName := "EXIT-NODE"
	proxies = append(proxies, nodeToMihomoMap(exitNode, exitName, relayName))

	nameservers := opts.DNSUpstream
	if len(nameservers) == 0 {
		nameservers = []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"}
	}
	proxiedDNS := make([]string, 0, len(nameservers))
	for _, ns := range nameservers {
		if strings.Contains(ns, "#") {
			proxiedDNS = append(proxiedDNS, ns)
		} else {
			proxiedDNS = append(proxiedDNS, ns+"#CLAUDE-EXIT")
		}
	}

	rules := []string{}
	if opts.BlockQUIC {
		rules = append(rules, "AND,((NETWORK,UDP),(DST-PORT,443)),REJECT")
	}
	if opts.BlockLAN {
		rules = append(rules,
			"IP-CIDR,10.0.0.0/8,REJECT,no-resolve",
			"IP-CIDR,172.16.0.0/12,REJECT,no-resolve",
			"IP-CIDR,192.168.0.0/16,REJECT,no-resolve",
			"IP-CIDR,169.254.0.0/16,REJECT,no-resolve",
			"IP-CIDR,100.64.0.0/10,REJECT,no-resolve",
		)
	} else {
		rules = append(rules, "IP-CIDR,127.0.0.0/8,DIRECT,no-resolve")
	}
	if opts.BlockIPv6 {
		rules = append(rules, "IP-CIDR6,::/0,REJECT,no-resolve")
	}
	// Route everything through CLAUDE-EXIT (never DIRECT fallback when FailClosed is enabled).
	rules = append(rules, "MATCH,CLAUDE-EXIT")

	groupProxies := []string{exitName}
	if opts.FailClosed {
		groupProxies = append(groupProxies, "REJECT")
	}

	cfg := map[string]any{
		"mixed-port":          opts.MixedPort,
		"allow-lan":           false,
		"bind-address":        "127.0.0.1",
		"mode":                "rule",
		"log-level":           "info",
		"ipv6":                !opts.BlockIPv6,
		"unified-delay":       true,
		"tcp-concurrent":      false,
		"external-controller": fmt.Sprintf("127.0.0.1:%d", opts.ControllerPort),
		"dns": map[string]any{
			"enable":                true,
			"ipv6":                  !opts.BlockIPv6,
			"listen":                "127.0.0.1:1053",
			"enhanced-mode":         "fake-ip",
			"fake-ip-range":         "198.18.0.1/16",
			"respect-rules":         true,
			"default-nameserver":    []string{"1.1.1.1", "8.8.8.8"},
			"proxy-server-nameserver": []string{"https://1.1.1.1/dns-query", "https://8.8.8.8/dns-query"},
			"nameserver":            proxiedDNS,
		},
		"proxies": proxies,
		"proxy-groups": []map[string]any{
			{
				"name":    "CLAUDE-EXIT",
				"type":    "select",
				"proxies": groupProxies,
			},
		},
		"rules": rules,
	}

	if opts.EnableTUN {
		stack := opts.TUNStack
		if stack == "" {
			stack = "gvisor"
		}
		cfg["tun"] = map[string]any{
			"enable":                true,
			"stack":                 stack,
			"device":                "hzvm0",
			"auto-route":            true,
			"auto-detect-interface": true,
			"strict-route":          true,
			"dns-hijack":            []string{"any:53", "tcp://any:53"},
		}
	}

	raw, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	header := fmt.Sprintf("# HaizhuClaudeVM Fail-Closed Mihomo Config\n# Exit Node: %s (%s %s:%d)\n",
		exitNode.Name, strings.ToUpper(exitNode.Protocol), exitNode.Server, exitNode.Port)
	if relayNode != nil {
		header += fmt.Sprintf("# Chain Relay Hop: %s (%s:%d)\n", relayNode.Name, relayNode.Server, relayNode.Port)
	}
	header += "# Policy: Zero DIRECT fallback, remote DNS over tunnel, IPv6/QUIC leak protection.\n\n"
	return header + string(raw), nil
}

func nodeToMihomoMap(n store.ProxyNode, name, dialerProxy string) map[string]any {
	m := map[string]any{
		"name":   name,
		"type":   n.Protocol,
		"server": n.Server,
		"port":   n.Port,
		"udp":    true,
	}
	if dialerProxy != "" {
		m["dialer-proxy"] = dialerProxy
	}
	switch n.Protocol {
	case "vless":
		m["uuid"] = n.UUID
		if n.Flow != "" {
			m["flow"] = n.Flow
		}
		m["tls"] = n.TLS
		if n.SNI != "" {
			m["servername"] = n.SNI
		}
		if n.Fingerprint != "" {
			m["client-fingerprint"] = n.Fingerprint
		}
		if n.SkipCertVerify {
			m["skip-cert-verify"] = true
		}
		if n.RealityPubKey != "" {
			m["tls"] = true
			m["reality-opts"] = map[string]any{
				"public-key": n.RealityPubKey,
				"short-id":   n.RealityShortID,
			}
		}
		applyMihomoTransport(m, n)
	case "vmess":
		m["uuid"] = n.UUID
		m["alterId"] = n.AlterID
		m["cipher"] = nonEmpty(n.Cipher, "auto")
		m["tls"] = n.TLS
		if n.SNI != "" {
			m["servername"] = n.SNI
		}
		if n.Fingerprint != "" {
			m["client-fingerprint"] = n.Fingerprint
		}
		if n.SkipCertVerify {
			m["skip-cert-verify"] = true
		}
		applyMihomoTransport(m, n)
	case "trojan":
		m["password"] = n.Password
		if n.SNI != "" {
			m["sni"] = n.SNI
		}
		if n.Fingerprint != "" {
			m["client-fingerprint"] = n.Fingerprint
		}
		if n.SkipCertVerify {
			m["skip-cert-verify"] = true
		}
		applyMihomoTransport(m, n)
	case "ss":
		m["cipher"] = nonEmpty(n.Cipher, "aes-256-gcm")
		m["password"] = n.Password
	case "hysteria2":
		m["password"] = n.Password
		if n.SNI != "" {
			m["sni"] = n.SNI
		}
		if n.SkipCertVerify {
			m["skip-cert-verify"] = true
		}
		if n.Obfs != "" {
			m["obfs"] = n.Obfs
			m["obfs-password"] = n.ObfsPassword
		}
		if n.UpMbps > 0 {
			m["up"] = fmt.Sprintf("%d Mbps", n.UpMbps)
		}
		if n.DownMbps > 0 {
			m["down"] = fmt.Sprintf("%d Mbps", n.DownMbps)
		}
	case "tuic":
		m["uuid"] = n.UUID
		m["password"] = n.Password
		if n.SNI != "" {
			m["sni"] = n.SNI
		}
		if n.CongestionCtrl != "" {
			m["congestion-controller"] = n.CongestionCtrl
		}
		if n.UDPRelayMode != "" {
			m["udp-relay-mode"] = n.UDPRelayMode
		}
		if n.SkipCertVerify {
			m["skip-cert-verify"] = true
		}
	case "socks5", "http":
		if n.Username != "" {
			m["username"] = n.Username
		}
		if n.Password != "" {
			m["password"] = n.Password
		}
		if n.TLS {
			m["tls"] = true
			if n.SkipCertVerify {
				m["skip-cert-verify"] = true
			}
		}
	case "wireguard":
		m["private-key"] = n.Password
		if n.Extra != nil {
			if pk := n.Extra["public_key"]; pk != "" {
				m["public-key"] = pk
			}
			if addr := n.Extra["address"]; addr != "" {
				m["ip"] = strings.Split(addr, "/")[0]
			}
		}
	}
	if len(n.ALPN) > 0 {
		m["alpn"] = n.ALPN
	}
	return m
}

func applyMihomoTransport(m map[string]any, n store.ProxyNode) {
	netType := strings.ToLower(n.Network)
	if netType == "" || netType == "tcp" {
		return
	}
	m["network"] = netType
	switch netType {
	case "ws", "httpupgrade":
		wsOpts := map[string]any{
			"path": nonEmpty(n.WSPath, "/"),
		}
		if n.WSHost != "" {
			wsOpts["headers"] = map[string]string{"Host": n.WSHost}
		}
		if netType == "httpupgrade" {
			m["network"] = "ws"
			wsOpts["v2ray-http-upgrade"] = true
		}
		m["ws-opts"] = wsOpts
	case "grpc":
		m["grpc-opts"] = map[string]any{
			"grpc-service-name": n.GRPCServiceName,
		}
	}
}

// GenerateSingBoxJSON renders a complete Fail-Closed sing-box 1.10+ JSON config.
func GenerateSingBoxJSON(exitNode store.ProxyNode, relayNode *store.ProxyNode, opts Options) (string, error) {
	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": opts.MixedPort,
			"sniff":       true,
		},
	}
	if opts.EnableTUN {
		inbounds = append(inbounds, map[string]any{
			"type":           "tun",
			"tag":            "tun-in",
			"interface_name": "hzvm0",
			"address":        []string{"172.19.0.1/30"},
			"auto_route":     true,
			"strict_route":   true,
			"stack":          nonEmpty(opts.TUNStack, "gvisor"),
			"sniff":          true,
		})
	}

	outbounds := []map[string]any{}
	detour := ""
	if relayNode != nil && relayNode.Server != "" {
		detour = "relay-hop"
		outbounds = append(outbounds, nodeToSingBoxMap(*relayNode, detour, ""))
	}
	outbounds = append(outbounds, nodeToSingBoxMap(exitNode, "claude-exit", detour))
	outbounds = append(outbounds,
		map[string]any{"type": "block", "tag": "block"},
		map[string]any{"type": "dns", "tag": "dns-out"},
	)

	dnsAddr := "https://1.1.1.1/dns-query"
	if len(opts.DNSUpstream) > 0 {
		dnsAddr = opts.DNSUpstream[0]
	}

	strategy := "prefer_ipv4"
	if opts.BlockIPv6 {
		strategy = "ipv4_only"
	}

	routeRules := []map[string]any{
		{"protocol": "dns", "outbound": "dns-out"},
	}
	if opts.BlockQUIC {
		routeRules = append(routeRules, map[string]any{
			"network":  "udp",
			"port":     443,
			"outbound": "block",
		})
	}
	if opts.BlockLAN {
		routeRules = append(routeRules, map[string]any{
			"ip_is_private": true,
			"outbound":      "block",
		})
	}

	doc := map[string]any{
		"log": map[string]any{
			"level":     "info",
			"timestamp": true,
		},
		"dns": map[string]any{
			"servers": []map[string]any{
				{
					"tag":              "remote-dns",
					"address":          dnsAddr,
					"address_resolver": "bootstrap-dns",
					"strategy":         strategy,
					"detour":           "claude-exit",
				},
				{
					"tag":     "bootstrap-dns",
					"address": "1.1.1.1",
					"detour":  "claude-exit",
				},
			},
			"final":             "remote-dns",
			"strategy":          strategy,
			"independent_cache": true,
		},
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"route": map[string]any{
			"rules":               routeRules,
			"final":               "claude-exit",
			"auto_detect_interface": true,
		},
	}

	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw) + "\n", nil
}

func nodeToSingBoxMap(n store.ProxyNode, tag, detour string) map[string]any {
	typ := n.Protocol
	if typ == "ss" {
		typ = "shadowsocks"
	} else if typ == "socks5" {
		typ = "socks"
	}
	m := map[string]any{
		"type":        typ,
		"tag":         tag,
		"server":      n.Server,
		"server_port": n.Port,
	}
	if detour != "" {
		m["detour"] = detour
	}
	switch n.Protocol {
	case "vless":
		m["uuid"] = n.UUID
		if n.Flow != "" {
			m["flow"] = n.Flow
		}
		applySingBoxTLS(m, n)
		applySingBoxTransport(m, n)
	case "vmess":
		m["uuid"] = n.UUID
		m["security"] = nonEmpty(n.Cipher, "auto")
		m["alter_id"] = n.AlterID
		applySingBoxTLS(m, n)
		applySingBoxTransport(m, n)
	case "trojan":
		m["password"] = n.Password
		n.TLS = true
		applySingBoxTLS(m, n)
		applySingBoxTransport(m, n)
	case "ss":
		m["method"] = nonEmpty(n.Cipher, "aes-256-gcm")
		m["password"] = n.Password
	case "hysteria2":
		m["password"] = n.Password
		n.TLS = true
		applySingBoxTLS(m, n)
		if n.Obfs != "" {
			m["obfs"] = map[string]any{"type": n.Obfs, "password": n.ObfsPassword}
		}
		if n.UpMbps > 0 {
			m["up_mbps"] = n.UpMbps
		}
		if n.DownMbps > 0 {
			m["down_mbps"] = n.DownMbps
		}
	case "tuic":
		m["uuid"] = n.UUID
		m["password"] = n.Password
		m["congestion_control"] = nonEmpty(n.CongestionCtrl, "bbr")
		m["udp_relay_mode"] = nonEmpty(n.UDPRelayMode, "native")
		n.TLS = true
		applySingBoxTLS(m, n)
	case "socks5":
		m["version"] = "5"
		if n.Username != "" {
			m["username"] = n.Username
		}
		if n.Password != "" {
			m["password"] = n.Password
		}
	case "http":
		if n.Username != "" {
			m["username"] = n.Username
		}
		if n.Password != "" {
			m["password"] = n.Password
		}
		if n.TLS {
			applySingBoxTLS(m, n)
		}
	}
	return m
}

func applySingBoxTLS(m map[string]any, n store.ProxyNode) {
	if !n.TLS && n.RealityPubKey == "" {
		return
	}
	tlsObj := map[string]any{
		"enabled":     true,
		"server_name": nonEmpty(n.SNI, n.Server),
		"insecure":    n.SkipCertVerify,
	}
	if len(n.ALPN) > 0 {
		tlsObj["alpn"] = n.ALPN
	}
	if n.Fingerprint != "" {
		tlsObj["utls"] = map[string]any{"enabled": true, "fingerprint": n.Fingerprint}
	}
	if n.RealityPubKey != "" {
		tlsObj["reality"] = map[string]any{
			"enabled":    true,
			"public_key": n.RealityPubKey,
			"short_id":   n.RealityShortID,
		}
	}
	m["tls"] = tlsObj
}

func applySingBoxTransport(m map[string]any, n store.ProxyNode) {
	nt := strings.ToLower(n.Network)
	if nt == "" || nt == "tcp" {
		return
	}
	tr := map[string]any{"type": nt}
	switch nt {
	case "ws", "httpupgrade":
		tr["path"] = nonEmpty(n.WSPath, "/")
		if n.WSHost != "" {
			tr["headers"] = map[string]string{"Host": n.WSHost}
		}
	case "grpc":
		tr["service_name"] = n.GRPCServiceName
	}
	m["transport"] = tr
}

// GenerateNFTables renders a Fail-Closed nftables kill-switch ruleset.
// When serverSafe=true, active SSH connections and sshPort remain explicitly allowed to prevent lockout.
func GenerateNFTables(proxyServer string, proxyPort int, proxyUID string, sshPort int, serverSafe bool) string {
	if proxyUID == "" {
		proxyUID = "0"
	}
	if sshPort <= 0 {
		sshPort = 22
	}
	sshRules := ""
	if serverSafe {
		sshRules = fmt.Sprintf(`    # Safety: ALWAYS keep remote SSH management alive!
    tcp sport %d ct state established,related accept
`, sshPort)
	}
	return fmt.Sprintf(`#!/usr/sbin/nft -f
# HaizhuClaudeVM Fail-Closed Egress Kill-Switch (nftables)
# Only loopback, TUN interface (hzvm0), and the designated proxy core process
# connecting to %s:%d are permitted to leave the machine.

table inet haizhu_failclosed
delete table inet haizhu_failclosed

table inet haizhu_failclosed {
  chain input {
    type filter hook input priority 0; policy accept;
    iif "lo" accept
    ct state established,related accept
  }

  chain output {
    type filter hook output priority 0; policy drop;

    # Always permit loopback & established sessions
    oif "lo" accept
    ct state established,related accept
%s
    # Permit traffic routed into the managed proxy TUN interface
    oifname "hzvm0" ip protocol tcp accept
    oifname "hzvm0" ip daddr != { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 } udp dport 53 accept
    # Drop UDP/443 (QUIC) and all IPv6 egress to avoid WebRTC/HTTP3 leaks
    oifname "hzvm0" udp dport 443 drop
    meta nfproto ipv6 drop

    # Permit ONLY the proxy core user to establish upstream tunnel
    meta skuid %s tcp dport %d accept
    meta skuid %s udp dport %d accept

    # Log and drop any leak attempt (Fail-Closed)
    limit rate 5/minute log prefix "[haizhu-leak-blocked] " drop
    drop
  }
}
`, proxyServer, proxyPort, sshRules, proxyUID, proxyPort, proxyUID, proxyPort)
}

// GenerateIPTablesScript renders a fallback iptables Fail-Closed kill-switch with rollback support.
func GenerateIPTablesScript(proxyPort int, sshPort int, serverSafe bool) string {
	if sshPort <= 0 {
		sshPort = 22
	}
	sshLine := ""
	if serverSafe {
		sshLine = fmt.Sprintf("iptables -A HAIZHU_OUT -p tcp --sport %d -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT\n", sshPort)
	}
	return fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# HaizhuClaudeVM Fail-Closed iptables Kill-Switch (supports --restore)

if [ "${1:-}" = "--restore" ]; then
  iptables -D OUTPUT -j HAIZHU_OUT 2>/dev/null || true
  iptables -F HAIZHU_OUT 2>/dev/null || true
  iptables -X HAIZHU_OUT 2>/dev/null || true
  ip6tables -D OUTPUT -j HAIZHU_OUT6 2>/dev/null || true
  ip6tables -F HAIZHU_OUT6 2>/dev/null || true
  ip6tables -X HAIZHU_OUT6 2>/dev/null || true
  echo "HaizhuClaudeVM iptables kill-switch removed."
  exit 0
fi

iptables -N HAIZHU_OUT 2>/dev/null || iptables -F HAIZHU_OUT
iptables -A HAIZHU_OUT -o lo -j ACCEPT
iptables -A HAIZHU_OUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
%siptables -A HAIZHU_OUT -o hzvm0 -p udp --dport 443 -j DROP
iptables -A HAIZHU_OUT -o hzvm0 -j ACCEPT
iptables -A HAIZHU_OUT -p tcp --dport %d -j ACCEPT
iptables -A HAIZHU_OUT -p udp --dport %d -j ACCEPT
iptables -A HAIZHU_OUT -j REJECT --reject-with icmp-net-unreachable
iptables -C OUTPUT -j HAIZHU_OUT 2>/dev/null || iptables -I OUTPUT 1 -j HAIZHU_OUT

# Block non-loopback IPv6 egress
ip6tables -N HAIZHU_OUT6 2>/dev/null || ip6tables -F HAIZHU_OUT6
ip6tables -A HAIZHU_OUT6 -o lo -j ACCEPT
ip6tables -A HAIZHU_OUT6 -j DROP
ip6tables -C OUTPUT -j HAIZHU_OUT6 2>/dev/null || ip6tables -I OUTPUT 1 -j HAIZHU_OUT6

echo "HaizhuClaudeVM Fail-Closed kill-switch activated."
`, sshLine, proxyPort, proxyPort)
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}
