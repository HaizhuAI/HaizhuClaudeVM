package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	haizhuclaudevm "github.com/HaizhuAI/HaizhuClaudeVM"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/audit"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/netguard"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/profile"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/proxy"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/region"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/sshops"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/vault"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/version"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/vm"
)

// Server wires the REST API, WebSocket SSH terminal, and embedded SPA.
type Server struct {
	store     *store.Store
	cores     *proxy.CoreManager
	startedAt time.Time
	apiToken  string
	mux       *http.ServeMux
}

// New constructs a configured HTTP Server handler.
func New(st *store.Store, apiToken string) *Server {
	s := &Server{
		store:     st,
		cores:     proxy.NewCoreManager(),
		startedAt: time.Now().UTC(),
		apiToken:  strings.TrimSpace(apiToken),
		mux:       http.NewServeMux(),
	}
	s.routes()
	return s
}

// Close terminates any managed local proxy sidecars.
func (s *Server) Close() {
	s.cores.StopAll()
}

// Handler returns the root http.Handler with CORS, optional auth token, and panic recovery.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"error": fmt.Sprintf("internal error: %v", rec),
				})
			}
		}()

		origin := r.Header.Get("Origin")
		if origin != "" && (strings.HasPrefix(origin, "http://127.0.0.1") || strings.HasPrefix(origin, "http://localhost")) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if s.apiToken != "" && (strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/")) && r.URL.Path != "/api/v1/health" {
			tok := r.Header.Get("X-API-Token")
			if tok == "" {
				tok = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}
			if tok == "" {
				tok = r.URL.Query().Get("token")
			}
			if tok != s.apiToken {
				writeError(w, http.StatusUnauthorized, "unauthorized: invalid API token")
				return
			}
		}

		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	// System & Dashboard
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/dashboard", s.handleDashboard)
	s.mux.HandleFunc("GET /api/v1/capabilities", s.handleCapabilities)
	s.mux.HandleFunc("GET /api/v1/activities", s.handleActivities)
	s.mux.HandleFunc("GET /api/v1/diagnostics/export", s.handleDiagnosticExport)

	// Regions
	s.mux.HandleFunc("GET /api/v1/regions", s.handleListRegions)
	s.mux.HandleFunc("GET /api/v1/regions/{code}", s.handleGetRegion)
	s.mux.HandleFunc("GET /api/v1/regions/{code}/script", s.handleRegionScript)

	// Proxy Nodes & Subscriptions
	s.mux.HandleFunc("GET /api/v1/nodes", s.handleListNodes)
	s.mux.HandleFunc("POST /api/v1/nodes", s.handleCreateNode)
	s.mux.HandleFunc("PUT /api/v1/nodes/{id}", s.handleUpdateNode)
	s.mux.HandleFunc("DELETE /api/v1/nodes/{id}", s.handleDeleteNode)
	s.mux.HandleFunc("POST /api/v1/nodes/import", s.handleImportNodes)
	s.mux.HandleFunc("POST /api/v1/nodes/probe-all", s.handleProbeAllNodes)
	s.mux.HandleFunc("POST /api/v1/nodes/{id}/probe", s.handleProbeNode)
	s.mux.HandleFunc("GET /api/v1/nodes/{id}/config", s.handleNodeConfig)
	s.mux.HandleFunc("GET /api/v1/subscriptions", s.handleListSubs)
	s.mux.HandleFunc("POST /api/v1/subscriptions/{id}/refresh", s.handleRefreshSub)
	s.mux.HandleFunc("DELETE /api/v1/subscriptions/{id}", s.handleDeleteSub)
	s.mux.HandleFunc("GET /api/v1/cores", s.handleListCores)
	s.mux.HandleFunc("POST /api/v1/cores/{key}/stop", s.handleStopCore)

	// Boxes (Claude VMs / Isolated Profiles)
	s.mux.HandleFunc("GET /api/v1/boxes", s.handleListBoxes)
	s.mux.HandleFunc("POST /api/v1/boxes", s.handleCreateBox)
	s.mux.HandleFunc("POST /api/v1/boxes/preview-fingerprint", s.handlePreviewFingerprint)
	s.mux.HandleFunc("GET /api/v1/boxes/{id}", s.handleGetBox)
	s.mux.HandleFunc("PUT /api/v1/boxes/{id}", s.handleUpdateBox)
	s.mux.HandleFunc("DELETE /api/v1/boxes/{id}", s.handleDeleteBox)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/provision", s.handleProvisionBox)
	s.mux.HandleFunc("GET /api/v1/boxes/{id}/bundle", s.handleGetBoxBundle)
	s.mux.HandleFunc("GET /api/v1/boxes/{id}/bundle.zip", s.handleDownloadBoxZip)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/start", s.handleStartBox)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/stop", s.handleStopBox)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/browser", s.handleLaunchBoxBrowser)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/clone", s.handleCloneBox)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/reset-fingerprint", s.handleResetBoxFingerprint)
	s.mux.HandleFunc("POST /api/v1/boxes/{id}/sync-node-region", s.handleSyncBoxNodeRegion)

	// SSH Remote Hosts & Audit / One-Click Fix
	s.mux.HandleFunc("GET /api/v1/ssh", s.handleListSSH)
	s.mux.HandleFunc("POST /api/v1/ssh", s.handleCreateSSH)
	s.mux.HandleFunc("POST /api/v1/ssh/import-config", s.handleImportSSHConfig)
	s.mux.HandleFunc("GET /api/v1/ssh/{id}", s.handleGetSSH)
	s.mux.HandleFunc("PUT /api/v1/ssh/{id}", s.handleUpdateSSH)
	s.mux.HandleFunc("DELETE /api/v1/ssh/{id}", s.handleDeleteSSH)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/test", s.handleTestSSH)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/exec", s.handleExecSSH)
	s.mux.HandleFunc("GET /api/v1/ssh/{id}/claude", s.handleInspectSSHClaude)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/claude/install", s.handleInstallSSHClaude)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/claude/config", s.handleConfigSSHClaude)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/deploy-proxy", s.handleDeploySSHProxy)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/audit", s.handleAuditSSH)
	s.mux.HandleFunc("GET /api/v1/ssh/{id}/audit/markdown", s.handleAuditSSHMarkdown)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/fix/plan", s.handleFixPlanSSH)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/fix/apply", s.handleFixApplySSH)
	s.mux.HandleFunc("POST /api/v1/ssh/{id}/fix/rollback", s.handleFixRollbackSSH)
	s.mux.HandleFunc("GET /ws/ssh/{id}", s.handleSSHWebSocket)

	// Local audit, Policy & Settings
	s.mux.HandleFunc("POST /api/v1/audit/local", s.handleLocalAudit)
	s.mux.HandleFunc("GET /api/v1/policy", s.handleGetPolicy)
	s.mux.HandleFunc("PUT /api/v1/policy", s.handleSavePolicy)
	s.mux.HandleFunc("GET /api/v1/settings", s.handleGetSettings)
	s.mux.HandleFunc("PUT /api/v1/settings", s.handleSaveSettings)

	// Embedded WebUI static SPA handler
	s.mux.Handle("/", s.spaHandler())
}

func (s *Server) spaHandler() http.Handler {
	sub, err := haizhuclaudevm.DistSubFS()
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "UI assets missing", http.StatusNotFound)
		})
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/") {
			writeError(w, http.StatusNotFound, "endpoint not found")
			return
		}
		clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(r.URL.Path)), "/")
		if clean == "" || clean == "." {
			clean = "index.html"
		}
		if f, err := sub.Open(clean); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}
		// Fallback to index.html for SPA client routing
		raw, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><body style="font-family:sans-serif;background:#0b0d11;color:#e5e7eb;padding:40px"><h2>HaizhuClaudeVM v` + version.Version + `</h2><p>API server is running. Build frontend via <code>cd web &amp;&amp; npm run build</code> to serve the embedded Web Console.</p></body></html>`))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	})
}

// ---------- Handlers: System ----------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"version":        version.Get(),
		"uptime_seconds": int(time.Since(s.startedAt).Seconds()),
		"data_dir":       s.store.DataDir(),
		"vault_enabled":  true,
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	nodes := s.store.ListNodes(true)
	boxes := s.store.ListBoxes(true)
	hosts := s.store.ListSSHHosts(true)
	settings := s.store.GetSettings()

	onlineNodes, blockedNodes := 0, 0
	for _, n := range nodes {
		if n.Status == "online" {
			onlineNodes++
		} else if n.Status == "blocked" {
			blockedNodes++
		}
	}
	runningBoxes, provisionedBoxes := 0, 0
	for _, b := range boxes {
		if b.Status == "running" {
			runningBoxes++
		}
		if b.BundleDir != "" {
			provisionedBoxes++
		}
	}
	onlineHosts, auditedCount, scoreSum := 0, 0, 0
	for _, h := range hosts {
		if h.Status == "online" {
			onlineHosts++
		}
		if h.LastAudit != nil {
			auditedCount++
			scoreSum += h.LastAudit.Score
		}
	}
	avgScore := 0
	if auditedCount > 0 {
		avgScore = scoreSum / auditedCount
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"version": version.Get(),
		"stats": map[string]any{
			"total_boxes":       len(boxes),
			"running_boxes":     runningBoxes,
			"provisioned_boxes": provisionedBoxes,
			"total_nodes":       len(nodes),
			"online_nodes":      onlineNodes,
			"blocked_nodes":     blockedNodes,
			"total_ssh_hosts":   len(hosts),
			"online_ssh_hosts":  onlineHosts,
			"audited_hosts":     auditedCount,
			"avg_audit_score":   avgScore,
			"region_presets":    len(region.List()),
			"active_cores":      len(s.cores.List()),
		},
		"capabilities": vm.DetectCapabilities(settings),
		"policy":       s.store.GetExitPolicy(),
		"cores":        s.cores.List(),
		"activities":   s.store.ListActivities(25),
	})
}

func (s *Server) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, vm.DetectCapabilities(s.store.GetSettings()))
}

func (s *Server) handleActivities(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListActivities(80)})
}

func (s *Server) handleDiagnosticExport(w http.ResponseWriter, r *http.Request) {
	snap := s.store.ExportSanitizedDiagnostic()
	snap["version"] = version.Get()
	snap["capabilities"] = vm.DetectCapabilities(s.store.GetSettings())
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"haizhu-claude-vm-diag-%s.json\"", time.Now().Format("20060102-150405")))
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(snap)
}

// ---------- Handlers: Regions ----------

func (s *Server) handleListRegions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": region.List()})
}

func (s *Server) handleGetRegion(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	p, ok := region.Get(code)
	if !ok {
		writeError(w, http.StatusNotFound, "region preset not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleRegionScript(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	p, ok := region.Get(code)
	if !ok {
		writeError(w, http.StatusNotFound, "region preset not found")
		return
	}
	script := region.GenerateLocaleScript(p)
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"localize-%s.sh\"", strings.ToLower(p.RegionCode)))
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(script))
}

// ---------- Handlers: Proxy Nodes ----------

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListNodes(true)})
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var n store.ProxyNode
	if err := readJSON(r, &n); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if n.Server == "" || n.Port <= 0 || n.Protocol == "" {
		writeError(w, http.StatusBadRequest, "protocol, server, and port are required")
		return
	}
	if n.Name == "" {
		n.Name = fmt.Sprintf("%s-%s:%d", strings.ToUpper(n.Protocol), n.Server, n.Port)
	}
	if n.HintRegion == "" {
		if p, ok := region.GuessFromNodeName(n.Name); ok {
			n.HintRegion = p.RegionCode
		}
	}
	saved, err := s.store.UpsertNode(n)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.store.AddActivity("success", "node", "添加代理节点", fmt.Sprintf("%s (%s %s:%d)", saved.Name, saved.Protocol, saved.Server, saved.Port), saved.ID)
	writeJSON(w, http.StatusCreated, store.SanitizeNode(saved))
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var n store.ProxyNode
	if err := readJSON(r, &n); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	n.ID = id
	saved, err := s.store.UpsertNode(n)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, store.SanitizeNode(saved))
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteNode(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	s.store.AddActivity("info", "node", "删除代理节点", id, id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) handleImportNodes(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content         string `json:"content"`
		SubscriptionURL string `json:"subscription_url"`
		Group           string `json:"group"`
		SubName         string `json:"sub_name"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Group == "" {
		req.Group = "Default"
	}

	var parsed proxy.ParseResult
	var err error
	if strings.TrimSpace(req.SubscriptionURL) != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		parsed, err = proxy.FetchSubscription(ctx, req.SubscriptionURL, req.Group)
		now := time.Now().UTC()
		sub := store.Subscription{
			Name:          nonEmptyStr(req.SubName, req.Group),
			URL:           strings.TrimSpace(req.SubscriptionURL),
			NodeCount:     len(parsed.Nodes),
			LastUpdatedAt: &now,
		}
		if err != nil {
			sub.LastError = err.Error()
			_, _ = s.store.UpsertSubscription(sub)
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		_, _ = s.store.UpsertSubscription(sub)
	} else {
		parsed, err = proxy.Parse(req.Content, req.Group)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	saved := make([]store.ProxyNode, 0, len(parsed.Nodes))
	for _, n := range parsed.Nodes {
		sNode, sErr := s.store.UpsertNode(n)
		if sErr == nil {
			saved = append(saved, store.SanitizeNode(sNode))
		}
	}
	s.store.AddActivity("success", "node", fmt.Sprintf("批量导入 %d 个节点", len(saved)), fmt.Sprintf("格式: %s, 分组: %s", parsed.Format, req.Group), "")
	writeJSON(w, http.StatusCreated, map[string]any{
		"format":   parsed.Format,
		"imported": len(saved),
		"warnings": parsed.Warnings,
		"items":    saved,
	})
}

func (s *Server) probeOneNode(ctx context.Context, node store.ProxyNode) (store.ProxyNode, proxy.ProbeResult) {
	settings := s.store.GetSettings()
	policy := s.store.GetExitPolicy()
	timeout := time.Duration(settings.GeoIPTimeoutSec) * time.Second

	res := proxy.ProbeNode(ctx, node, policy, timeout)
	// If non-native protocol succeeded TCP check and mihomo/sing-box is installed locally, do full exit probe!
	if res.Status == "online" && !res.ExitVerified && node.Protocol != "socks5" && node.Protocol != "http" {
		if _, _, err := proxy.ResolveBinary(settings.DefaultCore, settings); err == nil {
			var relay *store.ProxyNode
			if node.RelayNodeID != "" {
				if rn, rErr := s.store.GetNode(node.RelayNodeID, false); rErr == nil {
					relay = &rn
				}
			}
			if geo, gErr := s.cores.ProbeWithCore(ctx, node, relay, settings, policy, timeout); gErr == nil && geo != nil {
				res.Geo = geo
				res.ExitVerified = true
				switch geo.PolicyState {
				case "block":
					res.Status = "blocked"
				case "warn", "unknown":
					res.Status = "degraded"
				default:
					res.Status = "online"
				}
				res.Message = fmt.Sprintf("内核实测出口 %s (%s · %s, %dms)", geo.IP, geo.CountryCode, geo.Timezone, res.LatencyMs)
			}
		}
	}
	updated, _ := s.store.UpdateNodeProbe(node.ID, res.LatencyMs, res.Status, res.Geo, res.Error)
	return store.SanitizeNode(updated), res
}

func (s *Server) handleProbeNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	node, err := s.store.GetNode(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	updated, res := s.probeOneNode(ctx, node)
	s.store.AddActivity("info", "node", "节点检测: "+node.Name, res.Message, node.ID)
	writeJSON(w, http.StatusOK, map[string]any{"node": updated, "probe": res})
}

func (s *Server) handleProbeAllNodes(w http.ResponseWriter, r *http.Request) {
	nodes := s.store.ListNodes(false)
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]proxy.ProbeResult, 0, len(nodes))
	for _, n := range nodes {
		wg.Add(1)
		go func(node store.ProxyNode) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			_, pr := s.probeOneNode(ctx, node)
			mu.Lock()
			results = append(results, pr)
			mu.Unlock()
		}(n)
	}
	wg.Wait()
	s.store.AddActivity("info", "node", fmt.Sprintf("批量检测完成 (%d 个节点)", len(results)), "", "")
	writeJSON(w, http.StatusOK, map[string]any{
		"results": results,
		"items":   s.store.ListNodes(true),
	})
}

func (s *Server) handleNodeConfig(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	node, err := s.store.GetNode(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	var relay *store.ProxyNode
	if node.RelayNodeID != "" {
		if rn, rErr := s.store.GetNode(node.RelayNodeID, false); rErr == nil {
			relay = &rn
		}
	}
	policy := s.store.GetExitPolicy()
	opts := netguard.Options{
		MixedPort:        17890,
		SOCKSPort:        17890,
		ControllerPort:   18890,
		EnableTUN:        r.URL.Query().Get("tun") == "1",
		BlockIPv6:        policy.BlockIPv6,
		BlockQUIC:        policy.BlockQUIC,
		BlockLAN:         policy.BlockLAN,
		FailClosed:       policy.FailClosed,
		EnforceRemoteDNS: policy.EnforceRemoteDNS,
	}
	mihomo, _ := netguard.GenerateMihomoYAML(node, relay, opts)
	singbox, _ := netguard.GenerateSingBoxJSON(node, relay, opts)
	nft := netguard.GenerateNFTables(node.Server, node.Port, "0", 22, true)
	redact := r.URL.Query().Get("raw") != "1"
	if redact {
		mihomo = vault.Redact(mihomo)
		singbox = vault.Redact(singbox)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mihomo_yaml":  mihomo,
		"singbox_json": singbox,
		"nftables":     nft,
	})
}

func (s *Server) handleListSubs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListSubscriptions()})
}

func (s *Server) handleRefreshSub(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var target *store.Subscription
	for _, sub := range s.store.ListSubscriptions() {
		if sub.ID == id {
			cp := sub
			target = &cp
			break
		}
	}
	if target == nil {
		writeError(w, http.StatusNotFound, "subscription not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	parsed, err := proxy.FetchSubscription(ctx, target.URL, target.Name)
	now := time.Now().UTC()
	target.LastUpdatedAt = &now
	if err != nil {
		target.LastError = err.Error()
		_, _ = s.store.UpsertSubscription(*target)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target.LastError = ""
	target.NodeCount = len(parsed.Nodes)
	_, _ = s.store.UpsertSubscription(*target)
	count := 0
	for _, n := range parsed.Nodes {
		if _, e := s.store.UpsertNode(n); e == nil {
			count++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"imported": count, "subscription": target})
}

func (s *Server) handleDeleteSub(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteSubscription(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) handleListCores(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.cores.List()})
}

func (s *Server) handleStopCore(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	s.cores.Stop(key)
	writeJSON(w, http.StatusOK, map[string]any{"stopped": key})
}

// ---------- Handlers: Boxes ----------

func (s *Server) resolvePresetForBox(nodeID, regionCode string) region.Preset {
	if nodeID != "" {
		if n, err := s.store.GetNode(nodeID, false); err == nil {
			if regionCode == "" && n.Geo != nil && n.Geo.CountryCode != "" {
				return region.ResolveFromGeo(n.Geo)
			}
			if regionCode == "" && n.HintRegion != "" {
				if p, ok := region.Get(n.HintRegion); ok {
					return p
				}
			}
		}
	}
	if regionCode != "" {
		if p, ok := region.Get(regionCode); ok {
			return p
		}
	}
	p, _ := region.Get(s.store.GetSettings().DefaultRegion)
	return p
}

func (s *Server) handlePreviewFingerprint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Seed       string `json:"seed"`
		RegionCode string `json:"region_code"`
		NodeID     string `json:"node_id"`
		OSFamily   string `json:"os_family"`
		Arch       string `json:"arch"`
	}
	_ = readJSON(r, &req)
	preset := s.resolvePresetForBox(req.NodeID, req.RegionCode)
	fp := profile.Generate(req.Seed, preset, req.OSFamily, req.Arch)
	writeJSON(w, http.StatusOK, map[string]any{
		"locale":      preset.LocaleConfig,
		"fingerprint": fp,
		"preset":      preset,
	})
}

func (s *Server) handleListBoxes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListBoxes(true)})
}

func (s *Server) handleGetBox(w http.ResponseWriter, r *http.Request) {
	b, err := s.store.GetBox(r.PathValue("id"), true)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleCreateBox(w http.ResponseWriter, r *http.Request) {
	var b store.Box
	if err := readJSON(r, &b); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(b.Name) == "" {
		writeError(w, http.StatusBadRequest, "box name is required")
		return
	}
	settings := s.store.GetSettings()
	if b.Driver == "" {
		b.Driver = settings.DefaultDriver
	}
	if b.ProxyCore == "" {
		b.ProxyCore = settings.DefaultCore
	}
	if b.LocalProxyPort <= 1024 {
		b.LocalProxyPort = s.store.AllocateProxyPort()
	}
	if b.CPUs <= 0 {
		b.CPUs = 2
	}
	if b.MemoryMB <= 0 {
		b.MemoryMB = 2048
	}
	if b.DiskGB <= 0 {
		b.DiskGB = 20
	}
	preset := s.resolvePresetForBox(b.NodeID, b.Locale.RegionCode)
	if b.Locale.Locale == "" {
		b.Locale = preset.LocaleConfig
	}
	if b.Fingerprint.Hostname == "" || b.Fingerprint.Seed == "" {
		gen := profile.Generate(b.Fingerprint.Seed, preset, b.Fingerprint.OSFamily, b.Fingerprint.Arch)
		if b.Fingerprint.Hostname != "" {
			gen.Hostname = b.Fingerprint.Hostname
		}
		if b.Fingerprint.Username != "" {
			gen.Username = b.Fingerprint.Username
		}
		b.Fingerprint = gen
	}
	if err := profile.Validate(b.Fingerprint); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	saved, err := s.store.UpsertBox(b)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// Automatically generate complete pre-configured bundle on creation
	prov, pErr := s.provisionBox(saved)
	if pErr == nil {
		saved.BundleDir = prov.BundleDir
		saved.Status = "provisioned"
		saved, _ = s.store.UpsertBox(saved)
	}
	s.store.AddActivity("success", "box", "创建环境魔盒: "+saved.Name, fmt.Sprintf("地区 %s · %s · %s", saved.Locale.RegionCode, saved.Locale.Timezone, saved.Locale.Locale), saved.ID)
	writeJSON(w, http.StatusCreated, map[string]any{
		"box":       store.SanitizeBox(saved),
		"provision": prov,
	})
}

func (s *Server) handleUpdateBox(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.GetBox(id, false); err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	var b store.Box
	if err := readJSON(r, &b); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	b.ID = id
	if err := profile.Validate(b.Fingerprint); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := s.store.UpsertBox(b)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if prov, pErr := s.provisionBox(saved); pErr == nil {
		saved.BundleDir = prov.BundleDir
		if saved.Status == "draft" {
			saved.Status = "provisioned"
		}
		saved, _ = s.store.UpsertBox(saved)
	}
	s.store.AddActivity("info", "box", "更新环境魔盒: "+saved.Name, fmt.Sprintf("地区 %s · 已刷新预装包", saved.Locale.RegionCode), saved.ID)
	writeJSON(w, http.StatusOK, store.SanitizeBox(saved))
}

func (s *Server) handleDeleteBox(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := s.store.GetBox(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	s.cores.Stop(id)
	if b.BundleDir != "" {
		_ = os.RemoveAll(b.BundleDir)
	}
	_ = s.store.DeleteBox(id)
	s.store.AddActivity("info", "box", "删除环境魔盒: "+b.Name, id, id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) provisionBox(box store.Box) (vm.ProvisionResult, error) {
	var exitNode, relayNode *store.ProxyNode
	if box.NodeID != "" {
		if n, err := s.store.GetNode(box.NodeID, false); err == nil {
			exitNode = &n
			if box.RelayNodeID == "" && n.RelayNodeID != "" {
				box.RelayNodeID = n.RelayNodeID
			}
		}
	}
	if box.RelayNodeID != "" {
		if rn, err := s.store.GetNode(box.RelayNodeID, false); err == nil {
			relayNode = &rn
		}
	}
	return vm.GenerateBundle(s.store.BundlesDir(), box, exitNode, relayNode, s.store.GetExitPolicy())
}

func (s *Server) handleProvisionBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	prov, err := s.provisionBox(box)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	box.BundleDir = prov.BundleDir
	if box.Status == "draft" || box.Status == "error" {
		box.Status = "provisioned"
	}
	box.LastError = ""
	saved, _ := s.store.UpsertBox(box)
	s.store.AddActivity("success", "box", "重新生成预装包: "+box.Name, fmt.Sprintf("%d 个配置文件", len(prov.Files)), box.ID)
	writeJSON(w, http.StatusOK, map[string]any{"box": store.SanitizeBox(saved), "provision": prov})
}

func (s *Server) handleGetBoxBundle(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	if box.BundleDir == "" {
		prov, pErr := s.provisionBox(box)
		if pErr != nil {
			writeError(w, http.StatusInternalServerError, pErr.Error())
			return
		}
		box.BundleDir = prov.BundleDir
		_, _ = s.store.UpsertBox(box)
	}
	redact := r.URL.Query().Get("raw") != "1"
	files, err := vm.ReadBundleFiles(box.BundleDir, redact)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"box_id":     box.ID,
		"bundle_dir": box.BundleDir,
		"files":      files,
	})
}

func (s *Server) handleDownloadBoxZip(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	if box.BundleDir == "" {
		prov, pErr := s.provisionBox(box)
		if pErr != nil {
			writeError(w, http.StatusInternalServerError, pErr.Error())
			return
		}
		box.BundleDir = prov.BundleDir
	}
	data, err := vm.ZipBundle(box.BundleDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s-%s-bundle.zip\"", box.ID, strings.ToLower(box.Locale.RegionCode)))
	_, _ = w.Write(data)
}

func (s *Server) handleStartBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	if box.BundleDir == "" {
		if prov, pErr := s.provisionBox(box); pErr == nil {
			box.BundleDir = prov.BundleDir
		}
	}
	settings := s.store.GetSettings()
	policy := s.store.GetExitPolicy()

	// Try starting managed loopback proxy core if a node is bound and binary is installed.
	coreMsg := ""
	if box.NodeID != "" {
		if n, nErr := s.store.GetNode(box.NodeID, false); nErr == nil {
			var relay *store.ProxyNode
			if box.RelayNodeID != "" {
				if rn, rErr := s.store.GetNode(box.RelayNodeID, false); rErr == nil {
					relay = &rn
				}
			}
			if st, cErr := s.cores.Start(box.ID, n, relay, box.ProxyCore, box.LocalProxyPort, filepath.Join(box.BundleDir, "runtime-core"), settings, policy); cErr == nil {
				coreMsg = fmt.Sprintf("本地代理核心 %s 已监听 127.0.0.1:%d (PID %d)", st.Core, st.Port, st.PID)
			} else {
				coreMsg = "代理核心未自动启动: " + cErr.Error()
			}
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	out, startErr := vm.StartBox(ctx, box, settings)
	if startErr != nil {
		box.Status = "error"
		box.LastError = startErr.Error()
		saved, _ := s.store.UpsertBox(box)
		s.store.AddActivity("warn", "box", "启动魔盒受阻: "+box.Name, startErr.Error(), box.ID)
		writeJSON(w, http.StatusConflict, map[string]any{
			"box":      store.SanitizeBox(saved),
			"error":    startErr.Error(),
			"core_msg": coreMsg,
			"output":   out,
		})
		return
	}
	if vm.DetectCapabilities(settings).RecommendedDriver == "bundle" && (box.Driver == "auto" || box.Driver == "bundle") {
		box.Status = "provisioned"
	} else {
		box.Status = "running"
	}
	box.LastError = ""
	saved, _ := s.store.UpsertBox(box)
	s.store.AddActivity("success", "box", "启动魔盒: "+box.Name, out, box.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"box":      store.SanitizeBox(saved),
		"message":  out,
		"core_msg": coreMsg,
	})
}

func (s *Server) handleStopBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	s.cores.Stop(box.ID)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	msg, _ := vm.StopBox(ctx, box, s.store.GetSettings())
	box.Status = "stopped"
	saved, _ := s.store.UpsertBox(box)
	s.store.AddActivity("info", "box", "停止魔盒: "+box.Name, msg, box.ID)
	writeJSON(w, http.StatusOK, map[string]any{"box": store.SanitizeBox(saved), "message": msg})
}

func (s *Server) handleLaunchBoxBrowser(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	if box.BundleDir == "" {
		if prov, pErr := s.provisionBox(box); pErr == nil {
			box.BundleDir = prov.BundleDir
			_, _ = s.store.UpsertBox(box)
		}
	}
	msg, err := vm.LaunchIsolatedBrowser(box, s.store.GetSettings())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.store.AddActivity("success", "box", "启动隔离浏览器: "+box.Name, msg, box.ID)
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (s *Server) handleCloneBox(w http.ResponseWriter, r *http.Request) {
	orig, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	clone := orig
	clone.ID = ""
	clone.Name = orig.Name + " (Clone)"
	clone.LocalProxyPort = s.store.AllocateProxyPort()
	clone.Status = "draft"
	clone.BundleDir = ""
	preset, _ := region.Get(orig.Locale.RegionCode)
	clone.Fingerprint = profile.Generate(profile.NewSeed(), preset, orig.Fingerprint.OSFamily, orig.Fingerprint.Arch)
	saved, err := s.store.UpsertBox(clone)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if prov, pErr := s.provisionBox(saved); pErr == nil {
		saved.BundleDir = prov.BundleDir
		saved.Status = "provisioned"
		saved, _ = s.store.UpsertBox(saved)
	}
	s.store.AddActivity("success", "box", "克隆环境魔盒: "+saved.Name, "已生成全新独立硬件与浏览器指纹", saved.ID)
	writeJSON(w, http.StatusCreated, store.SanitizeBox(saved))
}

func (s *Server) handleResetBoxFingerprint(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	preset, _ := region.Get(box.Locale.RegionCode)
	box.Fingerprint = profile.Generate(profile.NewSeed(), preset, box.Fingerprint.OSFamily, box.Fingerprint.Arch)
	saved, err := s.store.UpsertBox(box)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if prov, pErr := s.provisionBox(saved); pErr == nil {
		saved.BundleDir = prov.BundleDir
		saved, _ = s.store.UpsertBox(saved)
	}
	s.store.AddActivity("info", "box", "重置魔盒指纹: "+saved.Name, fmt.Sprintf("新主机名 %s · Seed %s", saved.Fingerprint.Hostname, saved.Fingerprint.Seed), saved.ID)
	writeJSON(w, http.StatusOK, store.SanitizeBox(saved))
}

func (s *Server) handleSyncBoxNodeRegion(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	if box.NodeID == "" {
		writeError(w, http.StatusBadRequest, "该魔盒尚未绑定出口节点")
		return
	}
	preset := s.resolvePresetForBox(box.NodeID, "")
	box.Locale = preset.LocaleConfig
	box.Fingerprint.Latitude = preset.Latitude
	box.Fingerprint.Longitude = preset.Longitude
	saved, err := s.store.UpsertBox(box)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if prov, pErr := s.provisionBox(saved); pErr == nil {
		saved.BundleDir = prov.BundleDir
		saved, _ = s.store.UpsertBox(saved)
	}
	s.store.AddActivity("success", "box", "同步出口地区系统: "+saved.Name, fmt.Sprintf("%s · %s · %s", preset.RegionCode, preset.Timezone, preset.Locale), saved.ID)
	writeJSON(w, http.StatusOK, store.SanitizeBox(saved))
}

// ---------- Handlers: SSH Hosts & Audit ----------

func (s *Server) dialSSH(ctx context.Context, host store.SSHHost) (*sshops.Connection, error) {
	var jump *store.SSHHost
	if host.JumpHostID != "" {
		if jh, err := s.store.GetSSHHost(host.JumpHostID, false); err == nil {
			jump = &jh
		}
	}
	var pNode *store.ProxyNode
	if host.ConnectViaProxy && host.ProxyNodeID != "" {
		if pn, err := s.store.GetNode(host.ProxyNodeID, false); err == nil {
			pNode = &pn
		}
	}
	return sshops.Dial(ctx, host, jump, pNode, 20*time.Second)
}

func (s *Server) handleListSSH(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListSSHHosts(true)})
}

func (s *Server) handleGetSSH(w http.ResponseWriter, r *http.Request) {
	h, err := s.store.GetSSHHost(r.PathValue("id"), true)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Server) handleCreateSSH(w http.ResponseWriter, r *http.Request) {
	var h store.SSHHost
	if err := readJSON(r, &h); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(h.Host) == "" {
		writeError(w, http.StatusBadRequest, "host is required")
		return
	}
	if strings.TrimSpace(h.Name) == "" {
		h.Name = h.Host
	}
	saved, err := s.store.UpsertSSHHost(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.store.AddActivity("success", "ssh", "导入 SSH 服务器: "+saved.Name, fmt.Sprintf("%s@%s:%d", saved.Username, saved.Host, saved.Port), saved.ID)
	writeJSON(w, http.StatusCreated, store.SanitizeHost(saved))
}

func (s *Server) handleUpdateSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.GetSSHHost(id, false); err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var h store.SSHHost
	if err := readJSON(r, &h); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.ID = id
	saved, err := s.store.UpsertSSHHost(h)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, store.SanitizeHost(saved))
}

func (s *Server) handleDeleteSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteSSHHost(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	s.store.AddActivity("info", "ssh", "删除 SSH 服务器", id, id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Server) handleImportSSHConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content           string `json:"content"`
		FromLocalConfig   bool   `json:"from_local_config"`
		ReadIdentityFiles bool   `json:"read_identity_files"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	text := req.Content
	if req.FromLocalConfig && strings.TrimSpace(text) == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			writeError(w, http.StatusBadRequest, "cannot locate home directory")
			return
		}
		raw, err := os.ReadFile(filepath.Join(home, ".ssh", "config"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "cannot read ~/.ssh/config: "+err.Error())
			return
		}
		text = string(raw)
	}
	parsed := sshops.ParseSSHConfig(text, req.ReadIdentityFiles)
	if len(parsed) == 0 {
		writeError(w, http.StatusBadRequest, "未解析到有效的 SSH Host 条目")
		return
	}
	saved := make([]store.SSHHost, 0, len(parsed))
	for _, h := range parsed {
		if sh, err := s.store.UpsertSSHHost(h); err == nil {
			saved = append(saved, store.SanitizeHost(sh))
		}
	}
	s.store.AddActivity("success", "ssh", fmt.Sprintf("从 SSH Config 导入 %d 台服务器", len(saved)), "", "")
	writeJSON(w, http.StatusCreated, map[string]any{"imported": len(saved), "items": saved})
}

func (s *Server) handleTestSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	host, err := s.store.GetSSHHost(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		host.Status = "offline"
		host.LastError = vault.Redact(err.Error())
		_, _ = s.store.UpsertSSHHost(host)
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": host.LastError, "host": store.SanitizeHost(host)})
		return
	}
	defer conn.Close()

	st, _ := sshops.InspectClaude(ctx, conn)
	now := time.Now().UTC()
	host.Status = "online"
	host.LastError = ""
	host.OSInfo = st.OSPretty
	host.Arch = st.Arch
	host.Kernel = st.Kernel
	host.NodeVersion = st.NodeVersion
	host.ClaudeVersion = st.ClaudeVersion
	host.LastConnectedAt = &now
	saved, _ := s.store.UpsertSSHHost(host)
	s.store.AddActivity("success", "ssh", "SSH 连接成功: "+host.Name, st.OSPretty, host.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "host": store.SanitizeHost(saved), "status": st})
}

func (s *Server) handleExecSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	host, err := s.store.GetSSHHost(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		Command string `json:"command"`
		Sudo    bool   `json:"sudo"`
	}
	if err := readJSON(r, &req); err != nil || strings.TrimSpace(req.Command) == "" {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	var res sshops.ExecResult
	if req.Sudo {
		res, err = conn.RunSudoScript(ctx, req.Command)
	} else {
		res, err = conn.Run(ctx, req.Command)
	}
	res.Stdout = vault.Redact(res.Stdout)
	res.Stderr = vault.Redact(res.Stderr)
	payload := map[string]any{"result": res}
	if err != nil {
		payload["error"] = vault.Redact(err.Error())
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleInspectSSHClaude(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	st, err := sshops.InspectClaude(ctx, conn)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleInstallSSHClaude(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		Method   string `json:"method"` // npm | native
		ProxyURL string `json:"proxy_url"`
	}
	_ = readJSON(r, &req)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	res, runErr := sshops.InstallClaude(ctx, conn, req.Method, req.ProxyURL)
	st, _ := sshops.InspectClaude(ctx, conn)
	host.NodeVersion = st.NodeVersion
	host.ClaudeVersion = st.ClaudeVersion
	_, _ = s.store.UpsertSSHHost(host)
	level := "success"
	if runErr != nil {
		level = "error"
	}
	s.store.AddActivity(level, "ssh", "远端安装 Claude Code: "+host.Name, st.ClaudeVersion, host.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"success": runErr == nil && res.ExitCode == 0,
		"stdout":  vault.Redact(res.Stdout),
		"stderr":  vault.Redact(res.Stderr),
		"status":  st,
	})
}

func (s *Server) handleConfigSSHClaude(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var input sshops.ClaudeConfigInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	msg, err := sshops.ConfigureClaude(ctx, conn, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.store.AddActivity("success", "ssh", "更新远端 Claude 配置: "+host.Name, msg, host.ID)
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (s *Server) handleDeploySSHProxy(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		NodeID     string `json:"node_id"`
		Core       string `json:"core"`
		ListenPort int    `json:"listen_port"`
	}
	if err := readJSON(r, &req); err != nil || req.NodeID == "" {
		writeError(w, http.StatusBadRequest, "node_id is required")
		return
	}
	exitNode, err := s.store.GetNode(req.NodeID, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "proxy node not found")
		return
	}
	var relay *store.ProxyNode
	if exitNode.RelayNodeID != "" {
		if rn, rErr := s.store.GetNode(exitNode.RelayNodeID, false); rErr == nil {
			relay = &rn
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	msg, err := sshops.DeployProxyConfig(ctx, conn, exitNode, relay, nonEmptyStr(req.Core, "mihomo"), req.ListenPort, s.store.GetExitPolicy())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	host.ProxyNodeID = exitNode.ID
	_, _ = s.store.UpsertSSHHost(host)
	s.store.AddActivity("success", "ssh", "下发代理节点到服务器: "+host.Name, exitNode.Name, host.ID)
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (s *Server) handleAuditSSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		TargetRegion string `json:"target_region"`
	}
	_ = readJSON(r, &req)
	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		host.Status = "offline"
		host.LastError = vault.Redact(err.Error())
		_, _ = s.store.UpsertSSHHost(host)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()

	report, err := audit.RunSSHAudit(ctx, conn, host, req.TargetRegion, s.store.GetExitPolicy())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = s.store.SaveSSHHostAudit(host.ID, report)
	if report.RawSummary != nil {
		host.OSInfo = report.RawSummary["os_pretty"]
		host.Kernel = report.RawSummary["kernel"]
		host.Arch = report.RawSummary["arch"]
		host.NodeVersion = report.RawSummary["node_version"]
		host.ClaudeVersion = report.RawSummary["claude_version"]
		host.LastAudit = report
		host.Status = "online"
		host.LastError = ""
		_, _ = s.store.UpsertSSHHost(host)
	}
	s.store.AddActivity("info", "audit", fmt.Sprintf("环境体检完成: %s (%d/100 %s)", host.Name, report.Score, report.Grade),
		fmt.Sprintf("目标地区 %s · 通过 %d / 警告 %d / 失败 %d", report.TargetRegion, report.PassCount, report.WarnCount, report.FailCount), host.ID)
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handleAuditSSHMarkdown(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), true)
	if err != nil || host.LastAudit == nil {
		writeError(w, http.StatusNotFound, "no audit report available for this host")
		return
	}
	md := audit.RenderMarkdownReport(host.LastAudit)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"audit-%s-%s.md\"", host.ID, time.Now().Format("20060102")))
	_, _ = w.Write([]byte(md))
}

func (s *Server) resolveHostFixPreset(host store.SSHHost, reqRegion string) region.Preset {
	code := nonEmptyStr(reqRegion, host.TargetRegion)
	if code != "" {
		p, _ := region.Get(code)
		if host.LastAudit != nil && host.LastAudit.ExitGeo != nil && strings.EqualFold(host.LastAudit.ExitGeo.CountryCode, p.CountryCode) && host.LastAudit.ExitGeo.Timezone != "" {
			p.Timezone = host.LastAudit.ExitGeo.Timezone
		}
		return p
	}
	if host.LastAudit != nil && host.LastAudit.ExitGeo != nil {
		return region.ResolveFromGeo(host.LastAudit.ExitGeo)
	}
	return region.Default()
}

func (s *Server) handleFixPlanSSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), true)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		Items          []string `json:"items"`
		TargetRegion   string   `json:"target_region"`
		CustomHostname string   `json:"custom_hostname"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	preset := s.resolveHostFixPreset(host, req.TargetRegion)
	plan := audit.BuildFixPlan(req.Items, preset, req.CustomHostname)
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handleFixApplySSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		Items          []string `json:"items"`
		TargetRegion   string   `json:"target_region"`
		CustomHostname string   `json:"custom_hostname"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	beforeScore := 0
	if host.LastAudit != nil {
		beforeScore = host.LastAudit.Score
	}
	preset := s.resolveHostFixPreset(host, req.TargetRegion)
	plan := audit.BuildFixPlan(req.Items, preset, req.CustomHostname)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()

	res, applyErr := audit.ApplySSHFix(ctx, conn, host, plan, s.store.GetExitPolicy(), beforeScore)
	_ = s.store.AppendSSHSnapshot(host.ID, res.Record)
	if res.AfterAudit != nil {
		_ = s.store.SaveSSHHostAudit(host.ID, res.AfterAudit)
	}
	lvl := "success"
	if !res.Success || applyErr != nil {
		lvl = "warn"
	}
	s.store.AddActivity(lvl, "fix", fmt.Sprintf("一键修复 %s: %d → %d", host.Name, res.BeforeScore, res.AfterScore),
		fmt.Sprintf("快照 %s · 项目: %s", res.SnapshotID, strings.Join(res.Record.Items, ",")), host.ID)
	res.Log = vault.Redact(res.Log)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleFixRollbackSSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		SnapshotID string `json:"snapshot_id"`
	}
	if err := readJSON(r, &req); err != nil || req.SnapshotID == "" {
		writeError(w, http.StatusBadRequest, "snapshot_id is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	conn, err := s.dialSSH(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	defer conn.Close()
	out, rbErr := audit.RollbackSSHSnapshot(ctx, conn, req.SnapshotID)
	if rbErr != nil {
		writeError(w, http.StatusInternalServerError, rbErr.Error()+"\n"+out)
		return
	}
	_ = s.store.MarkSnapshotRolledBack(host.ID, req.SnapshotID)
	after, _ := audit.RunSSHAudit(ctx, conn, host, host.TargetRegion, s.store.GetExitPolicy())
	if after != nil {
		_ = s.store.SaveSSHHostAudit(host.ID, after)
	}
	s.store.AddActivity("warn", "fix", "已回滚服务器快照: "+host.Name, req.SnapshotID, host.ID)
	writeJSON(w, http.StatusOK, map[string]any{"message": out, "after_audit": after})
}

// ---------- Handlers: Local Audit, Policy, Settings ----------

func (s *Server) handleLocalAudit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetRegion string `json:"target_region"`
	}
	_ = readJSON(r, &req)
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	rep, err := audit.RunLocalAudit(ctx, req.TargetRegion, s.store.GetExitPolicy())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.store.AddActivity("info", "audit", fmt.Sprintf("本机环境自检 (%d/100 %s)", rep.Score, rep.Grade), rep.TargetRegion, "localhost")
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleGetPolicy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.GetExitPolicy())
}

func (s *Server) handleSavePolicy(w http.ResponseWriter, r *http.Request) {
	var p store.ExitPolicyConfig
	if err := readJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SaveExitPolicy(p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.store.AddActivity("info", "system", "更新 Fail-Closed 出口策略", fmt.Sprintf("黑名单 %d 国 · IPv6阻断=%v", len(p.BlockedCountries), p.BlockIPv6), "")
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.GetSettings())
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var cfg store.AppSettings
	if err := readJSON(r, &cfg); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SaveSettings(cfg); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// ---------- Helpers ----------

func readJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("empty request body")
	}
	defer r.Body.Close()
	data, err := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil
	}
	return json.Unmarshal(data, dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": vault.Redact(msg)})
}

func nonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
