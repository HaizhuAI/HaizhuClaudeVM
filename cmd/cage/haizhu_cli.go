package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/audit"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/osimage"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/profile"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/proxy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/region"
	haizhusvc "github.com/Lee-xeo/Claude-Cage/internal/haizhu/service"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/sshops"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"github.com/Lee-xeo/Claude-Cage/internal/version"
)

func runHaizhuCLI(configPath string, args []string) int {
	dataDir := filepath.Join(filepath.Dir(configPath), "haizhu")
	svc, err := haizhusvc.Open(dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening Haizhu store: %v\n", err)
		return 1
	}
	defer svc.Close()

	switch args[0] {
	case "studio":
		return runStudioCmd(svc, args[1:])
	case "image":
		return runImageCmd(svc, args[1:])
	case "node":
		return runNodeCmd(svc, args[1:])
	case "box":
		return runBoxCmd(svc, args[1:])
	case "ssh-audit":
		return runSSHAuditCmd(svc, args[1:])
	}
	return 2
}

func runStudioCmd(svc *haizhusvc.Service, args []string) int {
	fs := flag.NewFlagSet("studio", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:18420", "Listen address for Haizhu Studio API")
	token := fs.String("token", "", "Optional Bearer / X-API-Token")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           svc.StandaloneHandler(*token),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	fmt.Printf("HaizhuClaudeVM Studio v%s listening on http://%s/api/haizhu/health\n", version.Version, *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Studio server error: %v\n", err)
		return 1
	}
	return 0
}

func runImageCmd(svc *haizhusvc.Service, args []string) int {
	if len(args) == 0 || args[0] == "catalog" || args[0] == "list" {
		fmt.Printf("HaizhuClaudeVM Pure Multi-Country OS Image Catalog (v%s)\n\n", version.Version)
		for _, item := range osimage.Catalog() {
			skus := ""
			if len(item.LanguageSKUs) > 0 {
				tags := make([]string, 0, len(item.LanguageSKUs))
				for _, s := range item.LanguageSKUs {
					tags = append(tags, s.LangTag)
				}
				skus = " | SKUs: " + strings.Join(tags, ",")
			}
			fmt.Printf("  %-24s [%-7s %-5s ~%4dMB] %s%s\n", item.ID, item.Family, item.Format, item.SizeHintMB, item.Name, skus)
		}
		fmt.Printf("  %-24s [driver  iso   ~%4dMB] %s\n", osimage.VirtIOWinISO.ID, osimage.VirtIOWinISO.SizeHintMB, osimage.VirtIOWinISO.Name)
		return 0
	}
	if args[0] == "pull" {
		fs := flag.NewFlagSet("image pull", flag.ContinueOnError)
		mirror := fs.String("mirror", "", "Mirror code (official, us, de, jp, cn-nju, cn-ustc, ...)")
		lang := fs.String("lang", "", "Windows Language SKU (en-US, ja-JP, ko-KR, zh-TW, de-DE, ...)")
		country := fs.String("country", "", "Exit country ISO-2 for automatic mirror routing")
		customURL := fs.String("url", "", "Custom HTTPS/HTTP OS image URL")
		localPath := fs.String("local", "", "Local ISO/QCOW2/IMG path")
		digest := fs.String("digest", "", "Expected sha256:... or sha512:... digest")
		// Support positional image-id either before or after flags
		var imageID string
		rest := args[1:]
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			imageID = rest[0]
			rest = rest[1:]
		}
		if err := fs.Parse(rest); err != nil {
			return 2
		}
		if imageID == "" && fs.NArg() > 0 {
			imageID = fs.Arg(0)
		}

		var key, name, format, expDigest string
		var urls []string
		if imageID == osimage.VirtIOWinISO.ID {
			e := osimage.VirtIOWinISO
			key, name, format, expDigest = e.ID, e.Name, e.Format, e.Digest
			urls = osimage.ResolveDownloadURLs(e, "", *mirror, *country, *customURL)
		} else if entry, ok := osimage.Find(imageID); ok {
			key = entry.ID
			if *lang != "" {
				key += "-" + strings.ToLower(*lang)
			}
			name, format, expDigest = entry.Name, entry.Format, entry.Digest
			if *customURL != "" {
				expDigest = *digest
			}
			urls = osimage.ResolveDownloadURLs(entry, *lang, *mirror, *country, *customURL)
		} else if *customURL != "" || *localPath != "" {
			key = imageID
			if key == "" {
				key = fmt.Sprintf("custom-%d", time.Now().Unix())
			}
			name = key
			format = "qcow2"
			if strings.HasSuffix(strings.ToLower(*customURL+*localPath), ".iso") {
				format = "iso"
			}
			expDigest = *digest
			if *customURL != "" {
				urls = []string{*customURL}
			}
		} else {
			fmt.Fprintln(os.Stderr, "Usage: cage image pull <image-id> [--mirror ...] [--lang ...] [--url ...] [--local ...]")
			return 2
		}

		fmt.Printf("Pulling OS image %q (%s) ...\n", name, strings.Join(urls, " -> "))
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		done := make(chan struct{})
		go func() {
			tk := time.NewTicker(1 * time.Second)
			defer tk.Stop()
			for {
				select {
				case <-done:
					return
				case <-tk.C:
					for _, j := range svc.Images().Jobs() {
						if j.Key == key && j.State == "downloading" {
							fmt.Fprintf(os.Stderr, "\r  [%.1f%%] %.1f MiB / %.1f MiB (%.2f MB/s)   ",
								j.Percent, float64(j.ReceivedBytes)/(1024*1024), float64(j.TotalBytes)/(1024*1024), j.SpeedMBps)
						}
					}
				}
			}
		}()
		localFile, err := svc.Images().EnsureImage(ctx, key, name, format, urls, *localPath, expDigest, nil)
		close(done)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Pull failed: %v\n", err)
			return 1
		}
		fmt.Printf("Verified & cached at: %s\n", localFile)
		return 0
	}
	fmt.Fprintln(os.Stderr, "Usage: cage image [catalog|pull]")
	return 2
}

func runNodeCmd(svc *haizhusvc.Service, args []string) int {
	st := svc.Store()
	if len(args) == 0 || args[0] == "list" {
		for _, n := range st.ListNodes(true) {
			geo := ""
			if n.Geo != nil {
				geo = fmt.Sprintf(" -> %s (%s %s)", n.Geo.IP, n.Geo.CountryCode, n.Geo.Timezone)
			}
			fmt.Printf("%-14s %-8s %-24s status=%-8s latency=%dms%s\n", n.ID, n.Protocol, fmt.Sprintf("%s:%d", n.Server, n.Port), n.Status, n.LatencyMs, geo)
		}
		return 0
	}
	if args[0] == "import" && len(args) >= 2 {
		raw := strings.Join(args[1:], "\n")
		if b, err := os.ReadFile(args[1]); err == nil {
			raw = string(b)
		}
		res, err := proxy.Parse(raw, "CLI")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
			return 1
		}
		for _, n := range res.Nodes {
			saved, err := st.UpsertNode(n)
			if err == nil {
				fmt.Printf("Imported node: %s (%s %s:%d) [%s]\n", saved.ID, saved.Protocol, saved.Server, saved.Port, saved.Name)
			}
		}
		return 0
	}
	if args[0] == "probe" && len(args) >= 2 {
		n, err := st.GetNode(args[1], false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Node not found: %v\n", err)
			return 1
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		pr := proxy.ProbeNode(ctx, n, st.GetExitPolicy(), 12*time.Second)
		_, _ = st.UpdateNodeProbe(n.ID, pr.LatencyMs, pr.Status, pr.Geo, pr.Error)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(pr)
		return 0
	}
	fmt.Fprintln(os.Stderr, "Usage: cage node [list|import <uri-or-file>|probe <id>]")
	return 2
}

func runBoxCmd(svc *haizhusvc.Service, args []string) int {
	st := svc.Store()
	if len(args) == 0 || args[0] == "list" {
		for _, b := range st.ListBoxes(true) {
			live, isLive := svc.Runner().GetLive(b.ID)
			status := b.Status
			pid := b.VMPID
			if isLive {
				status = "running"
				pid = live.PID
			}
			fmt.Printf("%-14s %-22s os=%-7s image=%-22s region=%-6s status=%-11s pid=%d ssh=%d\n",
				b.ID, b.Name, b.GuestOS, b.ImageID, b.Locale.RegionCode, status, pid, b.SSHPort)
		}
		return 0
	}
	switch args[0] {
	case "create":
		fs := flag.NewFlagSet("box create", flag.ContinueOnError)
		name := fs.String("name", "Claude-Box", "VM Box name")
		guestOS := fs.String("os", "linux", "Guest OS family: linux | windows")
		imageID := fs.String("image", "alpine-3.21-amd64", "Catalog image ID or custom")
		mirror := fs.String("mirror", "", "Mirror code")
		winSKU := fs.String("lang", "en-US", "Windows language SKU")
		customURL := fs.String("url", "", "Custom image URL")
		localPath := fs.String("local", "", "Local ISO/QCOW2 path")
		regCode := fs.String("region", "US-NY", "Target exit region preset (e.g. US-NY, JP, SG, GB, DE, KR)")
		nodeID := fs.String("node", "", "Bound exit proxy node ID")
		cpus := fs.Int("cpus", 2, "vCPUs")
		mem := fs.Int("memory", 1024, "RAM in MiB")
		disk := fs.Int("disk", 16, "Disk size in GiB")
		preClaude := fs.Bool("preinstall-claude", false, "Auto-install Node.js & Claude Code on first boot")
		failClosed := fs.Bool("fail-closed", true, "Fail-Closed when no node is bound")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		preset, ok := region.Get(*regCode)
		if !ok {
			preset = region.Default()
		}
		if *nodeID != "" {
			if n, err := st.GetNode(*nodeID, false); err == nil && n.Geo != nil && n.Geo.CountryCode != "" {
				preset = region.ResolveFromGeo(n.Geo)
			}
		}
		fp := profile.Generate("", preset, "debian13", "x86_64")
		fp.FailClosed = *failClosed
		box := store.Box{
			Name:             *name,
			Driver:           "qemu",
			GuestOS:          *guestOS,
			ImageID:          *imageID,
			ImageMirror:      *mirror,
			WindowsLangSKU:   *winSKU,
			CustomImageURL:   *customURL,
			LocalImagePath:   *localPath,
			NodeID:           *nodeID,
			CPUs:             *cpus,
			MemoryMB:         *mem,
			DiskGB:           *disk,
			AutoSyncLocale:   true,
			PreinstallClaude: *preClaude,
			Locale:           preset.LocaleConfig,
			Fingerprint:      fp,
			Status:           "provisioned",
		}
		saved, err := st.UpsertBox(box)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Create box failed: %v\n", err)
			return 1
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(store.SanitizeBox(saved))
		return 0

	case "start":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: cage box start <box-id> [--wait-inspect]")
			return 2
		}
		waitInspect := len(args) >= 3 && args[2] == "--wait-inspect"
		box, err := st.GetBox(args[1], false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Box not found: %v\n", err)
			return 1
		}
		var exitNode, relayNode *store.ProxyNode
		if box.NodeID != "" {
			if n, nErr := st.GetNode(box.NodeID, false); nErr == nil {
				exitNode = &n
				if n.RelayNodeID != "" {
					if rn, rErr := st.GetNode(n.RelayNodeID, false); rErr == nil {
						relayNode = &rn
					}
				}
			}
		}
		policy := st.GetExitPolicy()
		if !box.Fingerprint.FailClosed && box.NodeID == "" {
			policy.FailClosed = false
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		inst, err := svc.Runner().Start(ctx, box, exitNode, relayNode, st.GetSettings(), policy)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Start VM failed: %v\n", err)
			return 1
		}
		box.Status = "running"
		box.VMPID = inst.PID
		box.Accel = inst.Accel
		box.SSHPort = inst.SSHPort
		box.VNCPort = inst.VNCPort
		box.LocalProxyPort = inst.ProxyPort
		_, _ = st.UpsertBox(box)
		fmt.Printf("VM started: id=%s pid=%d accel=%s ssh=127.0.0.1:%d vnc=127.0.0.1:%d proxyBridge=127.0.0.1:%d\n",
			box.ID, inst.PID, inst.Accel, inst.SSHPort, inst.VNCPort, inst.ProxyPort)
		if waitInspect {
			fmt.Println("Waiting for guest OS boot & cloud-init SSH readiness...")
			deadline := time.Now().Add(4 * time.Minute)
			for time.Now().Before(deadline) {
				ictx, icancel := context.WithTimeout(context.Background(), 25*time.Second)
				res, iErr := svc.Runner().InspectVM(ictx, box)
				icancel()
				if iErr == nil && res.SSHReady {
					enc := json.NewEncoder(os.Stdout)
					enc.SetIndent("", "  ")
					_ = enc.Encode(res)
					svc.Runner().Stop(box.ID)
					return 0
				}
				time.Sleep(5 * time.Second)
			}
			fmt.Fprintf(os.Stderr, "Timed out waiting for SSH. Serial tail:\n%s\n", svc.Runner().SerialTail(box.ID, 4096))
			svc.Runner().Stop(box.ID)
			return 1
		}
		return 0

	case "inspect":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: cage box inspect <box-id>")
			return 2
		}
		box, err := st.GetBox(args[1], false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Box not found: %v\n", err)
			return 1
		}
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		res, err := svc.Runner().InspectVM(ctx, box)
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Inspect notice: %v\n", err)
			return 1
		}
		return 0

	case "exec":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: cage box exec <box-id> <command...>")
			return 2
		}
		box, err := st.GetBox(args[1], false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Box not found: %v\n", err)
			return 1
		}
		cmdStr := strings.Join(args[2:], " ")
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		out, err := svc.Runner().ExecInVM(ctx, box, cmdStr)
		fmt.Print(out)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Exec error: %v\n", err)
			return 1
		}
		return 0

	case "stop":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: cage box stop <box-id>")
			return 2
		}
		svc.Runner().Stop(args[1])
		if b, err := st.GetBox(args[1], false); err == nil {
			b.Status = "stopped"
			b.VMPID = 0
			_, _ = st.UpsertBox(b)
		}
		fmt.Printf("Stopped VM %s\n", args[1])
		return 0
	}
	fmt.Fprintln(os.Stderr, "Usage: cage box [list|create|start|inspect|exec|stop]")
	return 2
}

func runSSHAuditCmd(svc *haizhusvc.Service, args []string) int {
	st := svc.Store()
	if len(args) == 0 || args[0] == "local" {
		fs := flag.NewFlagSet("ssh-audit local", flag.ContinueOnError)
		reg := fs.String("region", "", "Target region code (e.g. US-NY, JP)")
		rest := args
		if len(rest) > 0 && rest[0] == "local" {
			rest = rest[1:]
		}
		_ = fs.Parse(rest)
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		rep, err := audit.RunLocalAudit(ctx, *reg, st.GetExitPolicy())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Local audit failed: %v\n", err)
			return 1
		}
		fmt.Println(audit.RenderMarkdownReport(rep))
		return 0
	}
	if args[0] == "remote" {
		fs := flag.NewFlagSet("ssh-audit remote", flag.ContinueOnError)
		hostAddr := fs.String("host", "", "SSH server hostname or IP")
		port := fs.Int("port", 22, "SSH port")
		user := fs.String("user", "root", "SSH username")
		password := fs.String("password", "", "SSH password")
		keyPath := fs.String("key", "", "SSH private key path")
		proxyCmd := fs.String("proxy-cmd", "", "Optional ProxyCommand (e.g. cloudflared access ssh --hostname %h)")
		reg := fs.String("region", "", "Target region code")
		fix := fs.Bool("fix", false, "Apply snapshot-backed one-click remediation for mismatched items")
		if err := fs.Parse(args[1:]); err != nil || *hostAddr == "" {
			fmt.Fprintln(os.Stderr, "Usage: cage ssh-audit remote --host <host> [--user root] [--port 22] [--key path] [--password pw] [--proxy-cmd cmd] [--region US-NY] [--fix]")
			return 2
		}
		h := store.SSHHost{
			ID:           "cli-host",
			Name:         *hostAddr,
			Host:         *hostAddr,
			Port:         *port,
			Username:     *user,
			Password:     *password,
			ProxyCommand: *proxyCmd,
			TargetRegion: *reg,
			AuthType:     "password",
		}
		if *keyPath != "" {
			b, err := os.ReadFile(*keyPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Read key error: %v\n", err)
				return 1
			}
			h.PrivateKey = string(b)
			h.AuthType = "key"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		conn, err := sshops.Dial(ctx, h, nil, nil, 25*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "SSH dial failed: %v\n", err)
			return 1
		}
		defer conn.Close()
		rep, err := audit.RunSSHAudit(ctx, conn, h, *reg, st.GetExitPolicy())
		if err != nil {
			fmt.Fprintf(os.Stderr, "SSH audit failed: %v\n", err)
			return 1
		}
		fmt.Println(audit.RenderMarkdownReport(rep))
		if *fix {
			items := make([]string, 0)
			for _, it := range rep.Checks {
				if (it.Status == "fail" || it.Status == "warn") && it.Fixable && it.FixID != "" {
					items = append(items, it.FixID)
				}
			}
			if len(items) == 0 {
				fmt.Println("All fixable items already pass!")
				return 0
			}
			preset, ok := region.Get(rep.TargetRegion)
			if !ok {
				preset = region.Default()
			}
			plan := audit.BuildFixPlan(items, preset, "")
			res, applyErr := audit.ApplySSHFix(ctx, conn, h, plan, st.GetExitPolicy(), rep.Score)
			if applyErr != nil {
				fmt.Fprintf(os.Stderr, "Remediation warning: %v\n", applyErr)
			}
			fmt.Printf("\nRemediation complete! Snapshot=%s Score: %d -> %d\n", res.SnapshotID, res.BeforeScore, res.AfterScore)
		}
		return 0
	}
	fmt.Fprintln(os.Stderr, "Usage: cage ssh-audit [local|remote]")
	return 2
}
