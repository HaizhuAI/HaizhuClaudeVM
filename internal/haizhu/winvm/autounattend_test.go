package winvm

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

func TestBuildSeedISOJapaneseExitAlignment(t *testing.T) {
	jp, ok := region.Get("JP")
	if !ok {
		t.Fatal("JP preset missing")
	}
	box := store.Box{
		ID:               "box-jp01",
		Name:             "Win11-Tokyo",
		GuestOS:          "windows",
		WindowsLangSKU:   "ja-JP",
		PreinstallClaude: true,
		Locale:           jp.LocaleConfig,
		Fingerprint: store.GuestFingerprint{
			Hostname: "WIN-TOKYO01",
			Username: "claudeuser",
		},
	}
	isoPath := filepath.Join(t.TempDir(), "seed.iso")
	xmlText, ps1Text, err := BuildSeedISO(isoPath, box, "ssh-ed25519 AAAATEST", "ClaudeVM!2026")
	if err != nil {
		t.Fatalf("BuildSeedISO failed: %v", err)
	}
	if !strings.Contains(xmlText, "Tokyo Standard Time") || !strings.Contains(xmlText, "<UILanguage>ja-JP</UILanguage>") {
		t.Fatalf("Autounattend.xml did not align to Japan timezone/language:\n%s", xmlText)
	}
	if !strings.Contains(ps1Text, "10.0.2.2:1080") && !strings.Contains(ps1Text, "1080") {
		t.Fatalf("provision-windows.ps1 missing Fail-Closed proxy configuration")
	}
}
