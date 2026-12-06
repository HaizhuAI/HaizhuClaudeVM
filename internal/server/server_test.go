package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
)

func TestAPIEndToEndWorkflow(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := New(st, "")
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Health & version check
	resp, err := http.Get(ts.URL + "/api/v1/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health failed: err=%v status=%v", err, resp)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	verObj := health["version"].(map[string]any)
	if verObj["version"] != "1.0.10bate" {
		t.Fatalf("expected version 1.0.10bate, got %v", verObj["version"])
	}

	// 2. Import proxy node and confirm secret sanitization
	impBody := `{"content":"vless://11111111-2222-3333-4444-555555555555@jp.example.com:443?security=reality&sni=www.microsoft.com&pbk=TESTKEY&sid=aa#🇯🇵 JP-Tokyo-Test","group":"Smoke"}`
	resp, err = http.Post(ts.URL+"/api/v1/nodes/import", "application/json", strings.NewReader(impBody))
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("import node failed: err=%v status=%d", err, resp.StatusCode)
	}
	var impRes struct {
		Imported int               `json:"imported"`
		Items    []store.ProxyNode `json:"items"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&impRes)
	resp.Body.Close()
	if impRes.Imported != 1 || len(impRes.Items) != 1 {
		t.Fatalf("expected 1 imported node, got %+v", impRes)
	}
	if strings.Contains(impRes.Items[0].UUID, "2222-3333") {
		t.Fatalf("UUID should be masked in API response, got %q", impRes.Items[0].UUID)
	}
	nodeID := impRes.Items[0].ID

	// 3. Create Box linked to JP node -> auto-localized to ja_JP.UTF-8 & Asia/Tokyo + 19 bundle files!
	boxReq, _ := json.Marshal(map[string]any{
		"name":               "JP-Claude-Max",
		"node_id":            nodeID,
		"preinstall_claude":  true,
		"preinstall_browser": true,
	})
	resp, err = http.Post(ts.URL+"/api/v1/boxes", "application/json", bytes.NewReader(boxReq))
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("create box failed: err=%v status=%d", err, resp.StatusCode)
	}
	var boxRes struct {
		Box store.Box `json:"box"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&boxRes)
	resp.Body.Close()
	if boxRes.Box.Locale.RegionCode != "JP" || boxRes.Box.Locale.Locale != "ja_JP.UTF-8" || boxRes.Box.Locale.Timezone != "Asia/Tokyo" {
		t.Fatalf("expected JP auto-localization, got %+v", boxRes.Box.Locale)
	}

	// 4. Inspect generated bundle & download zip
	resp, err = http.Get(ts.URL + "/api/v1/boxes/" + boxRes.Box.ID + "/bundle")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("get bundle failed: %v", err)
	}
	var bunRes struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bunRes)
	resp.Body.Close()
	if len(bunRes.Files) < 15 {
		t.Fatalf("expected >=15 bundle files, got %d", len(bunRes.Files))
	}

	resp, err = http.Get(ts.URL + "/api/v1/boxes/" + boxRes.Box.ID + "/bundle.zip")
	if err != nil || resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("download bundle.zip failed: err=%v status=%d", err, resp.StatusCode)
	}
	resp.Body.Close()

	// 5. Import SSH config with ProxyCommand and verify Dry-Run Fix Plan
	sshCfg := `{"content":"Host demo-tunnel\n  HostName demo.example.com\n  User root\n  Port 22\n  ProxyCommand cloudflared access ssh --hostname %h\n"}`
	resp, err = http.Post(ts.URL+"/api/v1/ssh/import-config", "application/json", strings.NewReader(sshCfg))
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("import ssh config failed: err=%v status=%d", err, resp.StatusCode)
	}
	var sshImp struct {
		Items []store.SSHHost `json:"items"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&sshImp)
	resp.Body.Close()
	if len(sshImp.Items) != 1 || sshImp.Items[0].ProxyCommand != "cloudflared access ssh --hostname %h" {
		t.Fatalf("unexpected ssh import: %+v", sshImp.Items)
	}

	planReq := `{"items":["timezone","locale","chromium_policy"],"target_region":"DE"}`
	resp, err = http.Post(ts.URL+"/api/v1/ssh/"+sshImp.Items[0].ID+"/fix/plan", "application/json", strings.NewReader(planReq))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("fix plan failed: err=%v status=%d", err, resp.StatusCode)
	}
	var plan struct {
		RegionCode string `json:"region_code"`
		Locale     string `json:"locale"`
		Timezone   string `json:"timezone"`
		FullScript string `json:"full_script"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&plan)
	resp.Body.Close()
	if plan.RegionCode != "DE" || plan.Locale != "de_DE.UTF-8" || plan.Timezone != "Europe/Berlin" {
		t.Fatalf("unexpected DE fix plan: %+v", plan)
	}
}
