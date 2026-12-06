package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/audit"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/netguard"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/osimage"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/profile"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/proxy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/sshops"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/vault"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/vmbox"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/winvm"
	"github.com/Lee-xeo/Claude-Cage/internal/version"
)

// RouteRegistrar matches both *http.ServeMux and workbench.discoverableMux.
type RouteRegistrar interface {
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

// Service coordinates HaizhuClaudeVM's Multi-Country Pure OS Image Hub,
// Real QEMU Linux/Windows Sandbox VMs, Multi-Protocol Proxy Nodes, and
// Remote SSH 14-Point Consistency Audit & One-Click Remediation.
type Service struct {
	store     *store.Store
	images    *osimage.ImageManager
	cores     *proxy.CoreManager
	runner    *vmbox.Runner
	startedAt time.Time
}

// Open initializes a Haizhu Service rooted under dataDir (e.g. <cage-profile>/haizhu).
func Open(dataDir string) (*Service, error) {
	st, err := store.Open(dataDir)
	if err != nil {
		return nil, err
	}
	images := osimage.NewImageManager(filepath.Join(st.DataDir(), "images"))
	cores := proxy.NewCoreManager()
	runner := vmbox.NewRunner(filepath.Join(st.DataDir(), "vms"), images, cores)
	return &Service{
		store:     st,
		images:    images,
		cores:     cores,
		runner:    runner,
		startedAt: time.Now().UTC(),
	}, nil
}

func (s *Service) Store() *store.Store            { return s.store }
func (s *Service) Images() *osimage.ImageManager  { return s.images }
func (s *Service) Runner() *vmbox.Runner          { return s.runner }
func (s *Service) Cores() *proxy.CoreManager      { return s.cores }

// Close gracefully terminates running QEMU sandbox VMs and sidecar proxy cores.
func (s *Service) Close() {
	if s == nil {
		return
	}
	s.runner.StopAll()
	s.cores.StopAll()
}

// StandaloneHandler returns a standalone HTTP handler rooted at prefix (default "/api/haizhu") for CLI studio mode.
func (s *Service) StandaloneHandler(apiToken string) http.Handler {
	mux := http.NewServeMux()
	s.RegisterRoutes(mux, "/api/haizhu")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		if apiToken != "" && r.URL.Path != "/api/haizhu/health" {
			tok := r.Header.Get("X-API-Token")
			if tok == "" {
				tok = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			}
			if tok == "" {
				tok = r.URL.Query().Get("token")
			}
			if tok != apiToken {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

// RegisterRoutes mounts all HaizhuClaudeVM endpoints under prefix (e.g. "/api/haizhu").
func (s *Service) RegisterRoutes(mux RouteRegistrar, prefix string) {
	p := strings.TrimRight(prefix, "/")

	// Overview, Capabilities & Pure OS Image Catalog
	mux.HandleFunc("GET "+p+"/health", s.handleHealth)
	mux.HandleFunc("GET "+p+"/dashboard", s.handleDashboard)
	mux.HandleFunc("GET "+p+"/catalog", s.handleCatalog)
	mux.HandleFunc("GET "+p+"/images/jobs", s.handleImageJobs)
	mux.HandleFunc("POST "+p+"/images/pull", s.handlePullImage)

	// 36 Country/Region Native OS Localization Presets
	mux.HandleFunc("GET "+p+"/regions", s.handleListRegions)
	mux.HandleFunc("GET "+p+"/regions/{code}", s.handleGetRegion)
	mux.HandleFunc("GET "+p+"/regions/{code}/script", s.handleRegionScript)

	// Proxy Nodes & Subscriptions
	mux.HandleFunc("GET "+p+"/nodes", s.handleListNodes)
	mux.HandleFunc("POST "+p+"/nodes", s.handleCreateNode)
	mux.HandleFunc("PUT "+p+"/nodes/{id}", s.handleUpdateNode)
	mux.HandleFunc("DELETE "+p+"/nodes/{id}", s.handleDeleteNode)
	mux.HandleFunc("POST "+p+"/nodes/import", s.handleImportNodes)
	mux.HandleFunc("POST "+p+"/nodes/probe-all", s.handleProbeAllNodes)
	mux.HandleFunc("POST "+p+"/nodes/{id}/probe", s.handleProbeNode)
	mux.HandleFunc("GET "+p+"/nodes/{id}/config", s.handleNodeConfig)
	mux.HandleFunc("GET "+p+"/subscriptions", s.handleListSubs)
	mux.HandleFunc("POST "+p+"/subscriptions/{id}/refresh", s.handleRefreshSub)
	mux.HandleFunc("DELETE "+p+"/subscriptions/{id}", s.handleDeleteSub)

	// Real Multi-Country Linux & Windows QEMU VM Boxes
	mux.HandleFunc("GET "+p+"/boxes", s.handleListBoxes)
	mux.HandleFunc("POST "+p+"/boxes", s.handleCreateBox)
	mux.HandleFunc("POST "+p+"/boxes/preview-fingerprint", s.handlePreviewFingerprint)
	mux.HandleFunc("GET "+p+"/boxes/{id}", s.handleGetBox)
	mux.HandleFunc("PUT "+p+"/boxes/{id}", s.handleUpdateBox)
	mux.HandleFunc("DELETE "+p+"/boxes/{id}", s.handleDeleteBox)
	mux.HandleFunc("POST "+p+"/boxes/{id}/start", s.handleStartBox)
	mux.HandleFunc("POST "+p+"/boxes/{id}/stop", s.handleStopBox)
	mux.HandleFunc("POST "+p+"/boxes/{id}/inspect", s.handleInspectBox)
	mux.HandleFunc("POST "+p+"/boxes/{id}/exec", s.handleExecBox)
	mux.HandleFunc("GET "+p+"/boxes/{id}/serial", s.handleBoxSerial)
	mux.HandleFunc("POST "+p+"/boxes/{id}/clone", s.handleCloneBox)
	mux.HandleFunc("POST "+p+"/boxes/{id}/reset-fingerprint", s.handleResetBoxFingerprint)
	mux.HandleFunc("POST "+p+"/boxes/{id}/sync-node-region", s.handleSyncBoxNodeRegion)

	// SSH Remote Servers, Claude Code Ops & 14-Point Fingerprint Audit / Remediation
	mux.HandleFunc("GET "+p+"/ssh", s.handleListSSH)
	mux.HandleFunc("POST "+p+"/ssh", s.handleCreateSSH)
	mux.HandleFunc("POST "+p+"/ssh/import-config", s.handleImportSSHConfig)
	mux.HandleFunc("GET "+p+"/ssh/{id}", s.handleGetSSH)
	mux.HandleFunc("PUT "+p+"/ssh/{id}", s.handleUpdateSSH)
	mux.HandleFunc("DELETE "+p+"/ssh/{id}", s.handleDeleteSSH)
	mux.HandleFunc("POST "+p+"/ssh/{id}/test", s.handleTestSSH)
	mux.HandleFunc("POST "+p+"/ssh/{id}/exec", s.handleExecSSH)
	mux.HandleFunc("GET "+p+"/ssh/{id}/claude", s.handleInspectSSHClaude)
	mux.HandleFunc("POST "+p+"/ssh/{id}/claude/install", s.handleInstallSSHClaude)
	mux.HandleFunc("POST "+p+"/ssh/{id}/claude/config", s.handleConfigSSHClaude)
	mux.HandleFunc("POST "+p+"/ssh/{id}/deploy-proxy", s.handleDeploySSHProxy)
	mux.HandleFunc("POST "+p+"/ssh/{id}/audit", s.handleAuditSSH)
	mux.HandleFunc("GET "+p+"/ssh/{id}/audit/markdown", s.handleAuditSSHMarkdown)
	mux.HandleFunc("POST "+p+"/ssh/{id}/fix/plan", s.handleFixPlanSSH)
	mux.HandleFunc("POST "+p+"/ssh/{id}/fix/apply", s.handleFixApplySSH)
	mux.HandleFunc("POST "+p+"/ssh/{id}/fix/rollback", s.handleFixRollbackSSH)
	mux.HandleFunc("GET "+p+"/ssh/{id}/ws", s.handleSSHWebSocket)

	// Local Audit, Exit Policy & Settings
	mux.HandleFunc("POST "+p+"/audit/local", s.handleLocalAudit)
	mux.HandleFunc("GET "+p+"/policy", s.handleGetPolicy)
	mux.HandleFunc("PUT "+p+"/policy", s.handleSavePolicy)
	mux.HandleFunc("GET "+p+"/settings", s.handleGetSettings)
	mux.HandleFunc("PUT "+p+"/settings", s.handleSaveSettings)
}

func (s *Service) hostCapabilities() map[string]any {
	settings := s.store.GetSettings()
	qemuBin, qemuImg, uefiCode, _, accel, qErr := vmbox.DetectQEMU(settings.QEMUPath)
	mihomoPath, mihomoVer, mErr := proxy.ResolveBinary("mihomo", settings)
	sbPath, sbVer, sbErr := proxy.ResolveBinary("sing-box", settings)
	return map[string]any{
		"host_os":        runtime.GOOS,
		"host_arch":      runtime.GOARCH,
		"qemu_available": qErr == nil,
		"qemu_bin":       qemuBin,
		"qemu_img":       qemuImg,
		"uefi_firmware":  uefiCode,
		"accel":          accel,
		"qemu_error":     errStr(qErr),
		"mihomo":         map[string]any{"available": mErr == nil, "path": mihomoPath, "version": mihomoVer},
		"sing_box":       map[string]any{"available": sbErr == nil, "path": sbPath, "version": sbVer},
	}
}

func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"version":        version.Version,
		"uptime_seconds": int(time.Since(s.startedAt).Seconds()),
		"data_dir":       s.store.DataDir(),
		"capabilities":   s.hostCapabilities(),
	})
}

func (s *Service) syncBoxLiveState(b store.Box) store.Box {
	if live, ok := s.runner.GetLive(b.ID); ok {
		b.Status = "running"
		b.VMPID = live.PID
		b.Accel = live.Accel
		b.SSHPort = live.SSHPort
		b.VNCPort = live.VNCPort
		b.LocalProxyPort = live.ProxyPort
	} else if b.Status == "running" {
		b.Status = "stopped"
		b.VMPID = 0
	}
	return b
}

func (s *Service) handleDashboard(w http.ResponseWriter, r *http.Request) {
	nodes := s.store.ListNodes(true)
	rawBoxes := s.store.ListBoxes(true)
	boxes := make([]store.Box, 0, len(rawBoxes))
	runningBoxes := 0
	for _, b := range rawBoxes {
		sb := s.syncBoxLiveState(b)
		if sb.Status == "running" {
			runningBoxes++
		}
		boxes = append(boxes, sb)
	}
	hosts := s.store.ListSSHHosts(true)
	onlineNodes, blockedNodes := 0, 0
	for _, n := range nodes {
		if n.Status == "online" {
			onlineNodes++
		} else if n.Status == "blocked" {
			blockedNodes++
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
		"version": version.Version,
		"stats": map[string]any{
			"total_boxes":      len(boxes),
			"running_boxes":    runningBoxes,
			"catalog_images":   len(osimage.Catalog()),
			"cached_images":    len(s.images.Jobs()),
			"total_nodes":      len(nodes),
			"online_nodes":     onlineNodes,
			"blocked_nodes":    blockedNodes,
			"total_ssh_hosts":  len(hosts),
			"online_ssh_hosts": onlineHosts,
			"audited_hosts":    auditedCount,
			"avg_audit_score":  avgScore,
			"region_presets":   len(region.List()),
		},
		"capabilities": s.hostCapabilities(),
		"policy":       s.store.GetExitPolicy(),
		"image_jobs":   s.images.Jobs(),
		"activities":   s.store.ListActivities(30),
	})
}

// ---------- Handlers: Pure OS Image Catalog & Downloader ----------

func (s *Service) handleCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"items":        osimage.Catalog(),
		"virtio_win":   osimage.VirtIOWinISO,
		"jobs":         s.images.Jobs(),
		"capabilities": s.hostCapabilities(),
	})
}

func (s *Service) handleImageJobs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"items": s.images.Jobs(),
	})
}

func (s *Service) handlePullImage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ImageID        string `json:"image_id"`
		Mirror         string `json:"mirror"`
		CountryCode    string `json:"country_code"`
		WindowsLangSKU string `json:"windows_lang_sku"`
		CustomURL      string `json:"custom_url"`
		CustomName     string `json:"custom_name"`
		Format         string `json:"format"`
		Digest         string `json:"digest"`
		LocalPath      string `json:"local_path"`
		Wait           bool   `json:"wait"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var key, name, format, digest string
	var urls []string

	if req.ImageID == osimage.VirtIOWinISO.ID {
		e := osimage.VirtIOWinISO
		key, name, format, digest = e.ID, e.Name, e.Format, e.Digest
		urls = osimage.ResolveDownloadURLs(e, "", req.Mirror, req.CountryCode, req.CustomURL)
	} else if entry, ok := osimage.Find(req.ImageID); ok {
		key = entry.ID
		if strings.TrimSpace(req.WindowsLangSKU) != "" {
			key += "-" + strings.ToLower(strings.TrimSpace(req.WindowsLangSKU))
		}
		name = entry.Name
		format = entry.Format
		digest = entry.Digest
		if req.CustomURL != "" {
			digest = req.Digest
		}
		urls = osimage.ResolveDownloadURLs(entry, req.WindowsLangSKU, req.Mirror, req.CountryCode, req.CustomURL)
	} else if strings.TrimSpace(req.CustomURL) != "" || strings.TrimSpace(req.LocalPath) != "" {
		key = nonEmptyStr(req.ImageID, fmt.Sprintf("custom-%d", time.Now().Unix()))
		name = nonEmptyStr(req.CustomName, key)
		format = nonEmptyStr(req.Format, guessFormatFromPath(req.CustomURL+" "+req.LocalPath))
		digest = req.Digest
		if strings.TrimSpace(req.CustomURL) != "" {
			urls = []string{strings.TrimSpace(req.CustomURL)}
		}
	} else {
		writeError(w, http.StatusBadRequest, "请选择内置纯净版系统镜像 ID，或填写自定义镜像下载 URL / 本地文件路径")
		return
	}

	if req.Wait {
		path, err := s.images.EnsureImage(r.Context(), key, name, format, urls, req.LocalPath, digest, nil)
		if err != nil {
			writeError(w, http.StatusBadGateway, err.Error())
			return
		}
		s.store.AddActivity("success", "image", "系统镜像拉取并校验完成: "+name, path, key)
		writeJSON(w, http.StatusOK, map[string]any{"key": key, "local_path": path, "jobs": s.images.Jobs()})
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Hour)
		defer cancel()
		path, err := s.images.EnsureImage(ctx, key, name, format, urls, req.LocalPath, digest, nil)
		if err != nil {
			s.store.AddActivity("error", "image", "系统镜像拉取失败: "+name, err.Error(), key)
			return
		}
		s.store.AddActivity("success", "image", "系统镜像拉取完成: "+name, path, key)
	}()

	s.store.AddActivity("info", "image", "开始拉取系统镜像: "+name, strings.Join(urls, " | "), key)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"accepted": true,
		"key":      key,
		"name":     name,
		"urls":     urls,
		"jobs":     s.images.Jobs(),
	})
}

// ---------- Handlers: Regions ----------

func (s *Service) handleListRegions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": region.List()})
}

func (s *Service) handleGetRegion(w http.ResponseWriter, r *http.Request) {
	p, ok := region.Get(r.PathValue("code"))
	if !ok {
		writeError(w, http.StatusNotFound, "region preset not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Service) handleRegionScript(w http.ResponseWriter, r *http.Request) {
	p, ok := region.Get(r.PathValue("code"))
	if !ok {
		writeError(w, http.StatusNotFound, "region preset not found")
		return
	}
	script := region.GenerateLocaleScript(p)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(script))
}

// ---------- Handlers: Proxy Nodes ----------

func (s *Service) handleListNodes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListNodes(true)})
}

func (s *Service) handleCreateNode(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteNode(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	s.store.AddActivity("info", "node", "删除代理节点", id, id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Service) handleImportNodes(w http.ResponseWriter, r *http.Request) {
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
		if sNode, sErr := s.store.UpsertNode(n); sErr == nil {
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

func (s *Service) probeOneNode(ctx context.Context, node store.ProxyNode) (store.ProxyNode, proxy.ProbeResult) {
	settings := s.store.GetSettings()
	policy := s.store.GetExitPolicy()
	timeout := time.Duration(settings.GeoIPTimeoutSec) * time.Second

	res := proxy.ProbeNode(ctx, node, policy, timeout)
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

func (s *Service) handleProbeNode(w http.ResponseWriter, r *http.Request) {
	node, err := s.store.GetNode(r.PathValue("id"), false)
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

func (s *Service) handleProbeAllNodes(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]any{"results": results, "items": s.store.ListNodes(true)})
}

func (s *Service) handleNodeConfig(w http.ResponseWriter, r *http.Request) {
	node, err := s.store.GetNode(r.PathValue("id"), false)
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
		MixedPort: 17890, SOCKSPort: 17890, ControllerPort: 18890,
		EnableTUN: r.URL.Query().Get("tun") == "1", BlockIPv6: policy.BlockIPv6,
		BlockQUIC: policy.BlockQUIC, BlockLAN: policy.BlockLAN,
		FailClosed: policy.FailClosed, EnforceRemoteDNS: policy.EnforceRemoteDNS,
	}
	mihomo, _ := netguard.GenerateMihomoYAML(node, relay, opts)
	singbox, _ := netguard.GenerateSingBoxJSON(node, relay, opts)
	nft := netguard.GenerateNFTables(node.Server, node.Port, "0", 22, true)
	if r.URL.Query().Get("raw") != "1" {
		mihomo = vault.Redact(mihomo)
		singbox = vault.Redact(singbox)
	}
	writeJSON(w, http.StatusOK, map[string]any{"mihomo_yaml": mihomo, "singbox_json": singbox, "nftables": nft})
}

func (s *Service) handleListSubs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListSubscriptions()})
}

func (s *Service) handleRefreshSub(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleDeleteSub(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteSubscription(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

// ---------- Handlers: Real Multi-Country Linux & Windows QEMU VM Boxes ----------

func (s *Service) resolvePresetForBox(nodeID, regionCode string) region.Preset {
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

func (s *Service) handlePreviewFingerprint(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleListBoxes(w http.ResponseWriter, r *http.Request) {
	raw := s.store.ListBoxes(true)
	items := make([]store.Box, 0, len(raw))
	for _, b := range raw {
		items = append(items, s.syncBoxLiveState(b))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Service) handleGetBox(w http.ResponseWriter, r *http.Request) {
	b, err := s.store.GetBox(r.PathValue("id"), true)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	writeJSON(w, http.StatusOK, s.syncBoxLiveState(b))
}

func (s *Service) handleCreateBox(w http.ResponseWriter, r *http.Request) {
	var b store.Box
	if err := readJSON(r, &b); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(b.Name) == "" {
		writeError(w, http.StatusBadRequest, "请输入虚拟机魔盒名称")
		return
	}
	settings := s.store.GetSettings()
	b.Driver = "qemu"
	if b.GuestOS == "" {
		if strings.HasPrefix(b.ImageID, "windows-") {
			b.GuestOS = "windows"
		} else {
			b.GuestOS = "linux"
		}
	}
	if b.ImageID == "" {
		if b.GuestOS == "windows" {
			b.ImageID = "windows-11-pure-amd64"
		} else {
			b.ImageID = "debian-13-amd64"
		}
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
		if b.GuestOS == "windows" {
			b.MemoryMB = 4096
		} else {
			b.MemoryMB = 2048
		}
	}
	if b.DiskGB <= 0 {
		if b.GuestOS == "windows" {
			b.DiskGB = 64
		} else {
			b.DiskGB = 20
		}
	}
	preset := s.resolvePresetForBox(b.NodeID, b.Locale.RegionCode)
	if b.Locale.Locale == "" {
		b.Locale = preset.LocaleConfig
	}
	if b.GuestOS == "windows" && b.WindowsLangSKU == "" {
		b.WindowsLangSKU = defaultWindowsSKUForCountry(b.Locale.CountryCode)
	}
	if b.Fingerprint.Hostname == "" || b.Fingerprint.Seed == "" {
		osFam := "debian13"
		if b.GuestOS == "windows" {
			osFam = "windows11"
		}
		gen := profile.Generate(b.Fingerprint.Seed, preset, osFam, "x86_64")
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
	b.Status = "provisioned"
	saved, err := s.store.UpsertBox(b)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved.BundleDir = s.runner.BoxDir(saved.ID)
	_ = os.MkdirAll(saved.BundleDir, 0o700)
	if saved.GuestOS == "windows" {
		_, _, _ = winvm.BuildSeedISO(filepath.Join(saved.BundleDir, "seed.iso"), saved, "", "ClaudeVM!2026")
	}
	saved, _ = s.store.UpsertBox(saved)
	s.store.AddActivity("success", "box", "创建虚拟机魔盒: "+saved.Name,
		fmt.Sprintf("系统 %s (%s) · 地区 %s · %s · %s", saved.GuestOS, saved.ImageID, saved.Locale.RegionCode, saved.Locale.Timezone, saved.Locale.Locale), saved.ID)
	writeJSON(w, http.StatusCreated, map[string]any{"box": store.SanitizeBox(saved)})
}

func (s *Service) handleUpdateBox(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, s.syncBoxLiveState(store.SanitizeBox(saved)))
}

func (s *Service) handleDeleteBox(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := s.store.GetBox(id, false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	s.runner.Stop(id)
	_ = os.RemoveAll(s.runner.BoxDir(id))
	_ = s.store.DeleteBox(id)
	s.store.AddActivity("info", "box", "删除虚拟机魔盒: "+b.Name, id, id)
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Service) handleStartBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	var exitNode, relayNode *store.ProxyNode
	if box.NodeID != "" {
		if n, nErr := s.store.GetNode(box.NodeID, false); nErr == nil {
			exitNode = &n
			if box.RelayNodeID == "" && n.RelayNodeID != "" {
				box.RelayNodeID = n.RelayNodeID
			}
		}
	}
	if box.RelayNodeID != "" {
		if rn, rErr := s.store.GetNode(box.RelayNodeID, false); rErr == nil {
			relayNode = &rn
		}
	}

	// Auto-sync guest locale/timezone to exit node GeoIP when AutoSyncLocale is enabled
	if box.AutoSyncLocale && exitNode != nil {
		preset := s.resolvePresetForBox(exitNode.ID, "")
		box.Locale = preset.LocaleConfig
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
	defer cancel()
	inst, startErr := s.runner.Start(ctx, box, exitNode, relayNode, s.store.GetSettings(), s.store.GetExitPolicy())
	if startErr != nil {
		box.Status = "error"
		box.LastError = startErr.Error()
		saved, _ := s.store.UpsertBox(box)
		s.store.AddActivity("error", "box", "启动 QEMU 虚拟机失败: "+box.Name, startErr.Error(), box.ID)
		writeJSON(w, http.StatusConflict, map[string]any{
			"box":   store.SanitizeBox(saved),
			"error": startErr.Error(),
		})
		return
	}

	box.Status = "running"
	box.LastError = ""
	box.VMPID = inst.PID
	box.Accel = inst.Accel
	box.SSHPort = inst.SSHPort
	box.VNCPort = inst.VNCPort
	box.LocalProxyPort = inst.ProxyPort
	box.BundleDir = s.runner.BoxDir(box.ID)
	saved, _ := s.store.UpsertBox(box)

	msg := fmt.Sprintf("QEMU VM 已启动 (PID %d, 加速 %s, SSH 127.0.0.1:%d, VNC 127.0.0.1:%d, 零泄露网桥 10.0.2.100:1080 -> 127.0.0.1:%d)",
		inst.PID, inst.Accel, inst.SSHPort, inst.VNCPort, inst.ProxyPort)
	s.store.AddActivity("success", "box", "启动 QEMU 虚拟机: "+box.Name, msg, box.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"box":     store.SanitizeBox(saved),
		"message": msg,
	})
}

func (s *Service) handleStopBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	s.runner.Stop(box.ID)
	box.Status = "stopped"
	box.VMPID = 0
	saved, _ := s.store.UpsertBox(box)
	s.store.AddActivity("info", "box", "停止 QEMU 虚拟机: "+box.Name, "", box.ID)
	writeJSON(w, http.StatusOK, map[string]any{"box": store.SanitizeBox(saved), "message": "QEMU 虚拟机已停止"})
}

func (s *Service) handleInspectBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	res, iErr := s.runner.InspectVM(ctx, box)
	if iErr != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"inspection": res,
			"ready":      false,
			"message":    iErr.Error(),
		})
		return
	}
	s.store.AddActivity("success", "box", "虚拟机内网穿透与零泄露实测: "+box.Name,
		fmt.Sprintf("系统 %s · 直连阻断=%v · 代理出口=%s (%s)", res.GuestOSRelease, res.DirectLeakBlocked, res.ProxiedExitIP, res.ProxiedExitCountry), box.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"inspection": res,
		"ready":      true,
	})
}

func (s *Service) handleExecBox(w http.ResponseWriter, r *http.Request) {
	box, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	var req struct {
		Command string `json:"command"`
	}
	if err := readJSON(r, &req); err != nil || strings.TrimSpace(req.Command) == "" {
		writeError(w, http.StatusBadRequest, "command is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	out, runErr := s.runner.ExecInVM(ctx, box, req.Command)
	payload := map[string]any{"output": vault.Redact(out)}
	if runErr != nil {
		payload["error"] = vault.Redact(runErr.Error())
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Service) handleBoxSerial(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.GetBox(id, true); err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	vmDir := s.runner.BoxDir(id)
	cmdline, _ := os.ReadFile(filepath.Join(vmDir, "qemu-cmdline.txt"))
	autounattend, _ := os.ReadFile(filepath.Join(vmDir, "Autounattend.xml"))
	writeJSON(w, http.StatusOK, map[string]any{
		"serial":           s.runner.SerialTail(id, 16384),
		"qemu_cmdline":     string(cmdline),
		"autounattend_xml": string(autounattend),
	})
}

func (s *Service) handleCloneBox(w http.ResponseWriter, r *http.Request) {
	orig, err := s.store.GetBox(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "box not found")
		return
	}
	clone := orig
	clone.ID = ""
	clone.Name = orig.Name + " (Clone)"
	clone.LocalProxyPort = s.store.AllocateProxyPort()
	clone.SSHPort = 0
	clone.VNCPort = 0
	clone.VMPID = 0
	clone.Status = "provisioned"
	preset, _ := region.Get(orig.Locale.RegionCode)
	clone.Fingerprint = profile.Generate(profile.NewSeed(), preset, orig.Fingerprint.OSFamily, orig.Fingerprint.Arch)
	saved, err := s.store.UpsertBox(clone)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved.BundleDir = s.runner.BoxDir(saved.ID)
	saved, _ = s.store.UpsertBox(saved)
	writeJSON(w, http.StatusCreated, store.SanitizeBox(saved))
}

func (s *Service) handleResetBoxFingerprint(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, s.syncBoxLiveState(store.SanitizeBox(saved)))
}

func (s *Service) handleSyncBoxNodeRegion(w http.ResponseWriter, r *http.Request) {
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
	if box.GuestOS == "windows" {
		box.WindowsLangSKU = defaultWindowsSKUForCountry(box.Locale.CountryCode)
	}
	saved, err := s.store.UpsertBox(box)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.syncBoxLiveState(store.SanitizeBox(saved)))
}

// ---------- Handlers: SSH Hosts & 14-Point Audit ----------

func (s *Service) dialSSH(ctx context.Context, host store.SSHHost) (*sshops.Connection, error) {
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

func (s *Service) handleListSSH(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.store.ListSSHHosts(true)})
}

func (s *Service) handleGetSSH(w http.ResponseWriter, r *http.Request) {
	h, err := s.store.GetSSHHost(r.PathValue("id"), true)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (s *Service) handleCreateSSH(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleUpdateSSH(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleDeleteSSH(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteSSHHost(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *Service) handleImportSSHConfig(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusCreated, map[string]any{"imported": len(saved), "items": saved})
}

func (s *Service) handleTestSSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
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
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "host": store.SanitizeHost(saved), "status": st})
}

func (s *Service) handleExecSSH(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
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

func (s *Service) handleInspectSSHClaude(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleInstallSSHClaude(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), false)
	if err != nil {
		writeError(w, http.StatusNotFound, "ssh host not found")
		return
	}
	var req struct {
		Method   string `json:"method"`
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
	writeJSON(w, http.StatusOK, map[string]any{
		"success": runErr == nil && res.ExitCode == 0,
		"stdout":  vault.Redact(res.Stdout),
		"stderr":  vault.Redact(res.Stderr),
		"status":  st,
	})
}

func (s *Service) handleConfigSSHClaude(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (s *Service) handleDeploySSHProxy(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]any{"message": msg})
}

func (s *Service) handleAuditSSH(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleAuditSSHMarkdown(w http.ResponseWriter, r *http.Request) {
	host, err := s.store.GetSSHHost(r.PathValue("id"), true)
	if err != nil || host.LastAudit == nil {
		writeError(w, http.StatusNotFound, "no audit report available")
		return
	}
	md := audit.RenderMarkdownReport(host.LastAudit)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(md))
}

func (s *Service) resolveHostFixPreset(host store.SSHHost, reqRegion string) region.Preset {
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

func (s *Service) handleFixPlanSSH(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleFixApplySSH(w http.ResponseWriter, r *http.Request) {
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

func (s *Service) handleFixRollbackSSH(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, map[string]any{"message": out, "after_audit": after})
}

// ---------- Handlers: Local Audit, Policy, Settings ----------

func (s *Service) handleLocalAudit(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, rep)
}

func (s *Service) handleGetPolicy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.GetExitPolicy())
}

func (s *Service) handleSavePolicy(w http.ResponseWriter, r *http.Request) {
	var p store.ExitPolicyConfig
	if err := readJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SaveExitPolicy(p); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Service) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.GetSettings())
}

func (s *Service) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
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

func defaultWindowsSKUForCountry(cc string) string {
	switch strings.ToUpper(cc) {
	case "GB", "AU", "NZ", "IE":
		return "en-GB"
	case "JP":
		return "ja-JP"
	case "KR":
		return "ko-KR"
	case "TW":
		return "zh-TW"
	case "DE", "AT", "CH":
		return "de-DE"
	case "FR", "BE":
		return "fr-FR"
	case "ES", "MX", "AR", "CO", "CL":
		return "es-ES"
	case "BR", "PT":
		return "pt-BR"
	case "IT":
		return "it-IT"
	default:
		return "en-US"
	}
}

func guessFormatFromPath(s string) string {
	low := strings.ToLower(s)
	switch {
	case strings.Contains(low, ".iso"):
		return "iso"
	case strings.Contains(low, ".raw"):
		return "raw"
	default:
		return "qcow2"
	}
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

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
