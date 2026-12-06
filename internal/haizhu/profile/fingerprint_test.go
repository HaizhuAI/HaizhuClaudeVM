package profile

import (
	"strings"
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
)

func TestDeterministicGenerationAndValidation(t *testing.T) {
	de, ok := region.Get("DE")
	if !ok {
		t.Fatal("DE preset missing")
	}
	fp1 := Generate("abcdef0123456789", de, "debian13", "x86_64")
	fp2 := Generate("abcdef0123456789", de, "debian13", "x86_64")
	fp3 := Generate("9999999999999999", de, "debian13", "x86_64")

	if fp1.Hostname != fp2.Hostname || fp1.MACAddress != fp2.MACAddress || fp1.MachineID != fp2.MachineID {
		t.Fatal("same seed should produce identical deterministic fingerprint")
	}
	if fp1.MachineID == fp3.MachineID {
		t.Fatal("different seeds should produce different machine IDs")
	}
	if err := Validate(fp1); err != nil {
		t.Fatalf("generated fingerprint failed validation: %v", err)
	}
	pol := RenderChromiumPolicy(de.LocaleConfig, fp1, 17890)
	for _, want := range []string{"disable_non_proxied_udp", `"QuicAllowed": false`, "socks5://127.0.0.1:17890", `"de"`} {
		if !strings.Contains(pol, want) {
			t.Errorf("chromium policy missing %s:\n%s", want, pol)
		}
	}
}
