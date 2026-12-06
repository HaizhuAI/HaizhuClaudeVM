package netguard

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

func TestGenerateMihomoAndSingBoxFailClosed(t *testing.T) {
	relay := &store.ProxyNode{
		Name: "Relay-HK-Trans", Protocol: "trojan", Server: "relay.example.com", Port: 443, Password: "rpass", TLS: true,
	}
	exit := store.ProxyNode{
		Name: "US-Res", Protocol: "socks5", Server: "203.0.113.10", Port: 1080, Username: "u", Password: "p",
	}
	opts := Options{
		MixedPort: 17890, ControllerPort: 18890, EnableTUN: true,
		BlockIPv6: true, BlockQUIC: true, BlockLAN: true, FailClosed: true, EnforceRemoteDNS: true,
	}

	yml, err := GenerateMihomoYAML(exit, relay, opts)
	if err != nil {
		t.Fatalf("GenerateMihomoYAML: %v", err)
	}
	for _, want := range []string{"dialer-proxy: HOP-RELAY", "MATCH,CLAUDE-EXIT", "IP-CIDR6,::/0,REJECT", "DST-PORT,443", "fake-ip", "hzvm0"} {
		if !strings.Contains(yml, want) {
			t.Errorf("mihomo yaml missing %q", want)
		}
	}
	if strings.Contains(yml, "MATCH,DIRECT") {
		t.Fatal("fail-closed config must never contain MATCH,DIRECT")
	}

	sb, err := GenerateSingBoxJSON(exit, relay, opts)
	if err != nil {
		t.Fatalf("GenerateSingBoxJSON: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(sb), &doc); err != nil {
		t.Fatalf("invalid sing-box json: %v", err)
	}
	if !strings.Contains(sb, `"detour": "relay-hop"`) || !strings.Contains(sb, `"ipv4_only"`) {
		t.Errorf("sing-box json missing relay detour or ipv4_only strategy")
	}

	nft := GenerateNFTables("203.0.113.10", 1080, "0", 2222, true)
	if !strings.Contains(nft, "tcp sport 2222") || !strings.Contains(nft, "policy drop;") {
		t.Errorf("nftables missing safe ssh rule or default drop policy")
	}
}
