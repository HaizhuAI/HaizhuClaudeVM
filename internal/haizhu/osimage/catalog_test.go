package osimage

import (
	"strings"
	"testing"
)

func TestCatalogContainsPureLinuxAndMultiCountryWindows(t *testing.T) {
	items := Catalog()
	if len(items) < 10 {
		t.Fatalf("expected >=10 catalog entries, got %d", len(items))
	}
	deb, ok := Find("debian-13-amd64")
	if !ok || deb.Family != "linux" || deb.Digest == "" {
		t.Fatalf("debian-13-amd64 missing or unpinned: %+v", deb)
	}
	win, ok := Find("windows-11-pure-amd64")
	if !ok || win.Family != "windows" || len(win.LanguageSKUs) < 8 {
		t.Fatalf("windows-11-pure-amd64 missing multi-language SKUs: %+v", win)
	}
	urls := ResolveDownloadURLs(deb, "", "cn-nju", "JP", "")
	if len(urls) == 0 || !strings.Contains(urls[0], "nju.edu.cn") {
		t.Fatalf("mirror priority failed: %v", urls)
	}
}
