package proxy

import (
	"encoding/base64"
	"testing"
)

func TestParseMultiProtocolURIs(t *testing.T) {
	vmessJSON := `{"v":"2","ps":"🇯🇵 Tokyo-VMess","add":"jp.example.com","port":"443","id":"11111111-2222-3333-4444-555555555555","aid":"0","net":"ws","type":"none","host":"cdn.example.com","path":"/ws","tls":"tls"}`
	vmessURI := "vmess://" + base64.StdEncoding.EncodeToString([]byte(vmessJSON))
	ssAuth := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:my-ss-pass"))

	input := "\n" +
		"vless://11111111-2222-3333-4444-555555555555@us.example.com:443?security=reality&sni=www.microsoft.com&fp=chrome&pbk=PUBKEY123&sid=a1b2&flow=xtls-rprx-vision#🇺🇸 US-SanJose-Reality\n" +
		vmessURI + "\n" +
		"trojan://trojanpass@de.example.com:443?sni=de.example.com&alpn=h2,http/1.1#🇩🇪 DE-Frankfurt\n" +
		"ss://" + ssAuth + "@sg.example.com:8388#🇸🇬 SG-Node\n" +
		"hy2://hy2secret@uk.example.com:443?sni=uk.example.com&obfs=salamander&obfs-password=obfspw#🇬🇧 UK-London\n" +
		"socks5://alice:bob@203.0.113.5:1080#US-Residential\n" +
		"203.0.113.9:1081:resuser:respass\n"

	res, err := Parse(input, "TestGroup")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(res.Nodes) != 7 {
		t.Fatalf("got %d nodes, want 7 (warnings=%v)", len(res.Nodes), res.Warnings)
	}
	if res.Nodes[0].Protocol != "vless" || res.Nodes[0].RealityPubKey != "PUBKEY123" || res.Nodes[0].HintRegion != "US-CA" {
		t.Errorf("unexpected vless parse: %+v", res.Nodes[0])
	}
	if res.Nodes[1].Protocol != "vmess" || res.Nodes[1].HintRegion != "JP" || res.Nodes[1].WSPath != "/ws" {
		t.Errorf("unexpected vmess parse: %+v", res.Nodes[1])
	}
	if res.Nodes[2].Protocol != "trojan" || res.Nodes[2].HintRegion != "DE" {
		t.Errorf("unexpected trojan parse: %+v", res.Nodes[2])
	}
	if res.Nodes[3].Protocol != "ss" || res.Nodes[3].Cipher != "aes-256-gcm" || res.Nodes[3].HintRegion != "SG" {
		t.Errorf("unexpected ss parse: %+v", res.Nodes[3])
	}
	if res.Nodes[4].Protocol != "hysteria2" || res.Nodes[4].Obfs != "salamander" || res.Nodes[4].HintRegion != "GB" {
		t.Errorf("unexpected hy2 parse: %+v", res.Nodes[4])
	}
	if res.Nodes[6].Protocol != "socks5" || res.Nodes[6].Username != "resuser" || res.Nodes[6].Port != 1081 {
		t.Errorf("unexpected residential shorthand parse: %+v", res.Nodes[6])
	}
}

func TestParseClashYAMLAndSingBoxJSON(t *testing.T) {
	clash := `
proxies:
  - name: "🇯🇵 Osaka-Reality"
    type: vless
    server: osaka.example.com
    port: 443
    uuid: 11111111-2222-3333-4444-555555555555
    tls: true
    servername: www.apple.com
    reality-opts:
      public-key: ABCDEF
      short-id: "01"
  - name: "🇺🇸 NY-SOCKS"
    type: socks5
    server: 198.51.100.2
    port: 1080
    username: u
    password: p
`
	res, err := Parse(clash, "Clash")
	if err != nil {
		t.Fatalf("Parse clash yaml: %v", err)
	}
	if res.Format != "clash_yaml" || len(res.Nodes) != 2 {
		t.Fatalf("unexpected clash result: format=%s count=%d", res.Format, len(res.Nodes))
	}
	if res.Nodes[0].RealityPubKey != "ABCDEF" || res.Nodes[0].HintRegion != "JP" {
		t.Errorf("unexpected clash node 0: %+v", res.Nodes[0])
	}

	sb := `{"outbounds":[{"type":"direct","tag":"direct"},{"type":"trojan","tag":"🇫🇷 Paris-TJ","server":"fr.example.com","server_port":443,"password":"secret","tls":{"enabled":true,"server_name":"fr.example.com"}}]}`
	res2, err := Parse(sb, "SB")
	if err != nil {
		t.Fatalf("Parse sing-box: %v", err)
	}
	if res2.Format != "singbox_json" || len(res2.Nodes) != 1 || res2.Nodes[0].HintRegion != "FR" {
		t.Fatalf("unexpected sing-box result: %+v", res2)
	}
}
