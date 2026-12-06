package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/HaizhuAI/HaizhuClaudeVM/internal/audit"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/profile"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/proxy"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/region"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/server"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/sshops"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/version"
	"github.com/HaizhuAI/HaizhuClaudeVM/internal/vm"
	"github.com/spf13/cobra"
)

func main() {
	var dataDir string

	root := &cobra.Command{
		Use:     "haizhu-claude-vm",
		Short:   "HaizhuClaudeVM — 轻量化 Claude 隔离环境魔盒与 SSH 指纹一致化管理平台",
		Version: version.Version,
	}
	root.PersistentFlags().StringVar(&dataDir, "data", os.Getenv("HAIZHU_DATA_DIR"), "Data directory path (default ~/.haizhu-claude-vm)")

	openStore := func() *store.Store {
		st, err := store.Open(dataDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error opening store: %v\n", err)
			os.Exit(1)
		}
		return st
	}

	// ---- serve ----
	var addr, token string
	var openBrowser bool
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "启动本地 Web 管理魔盒控制台与 API 服务",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			if token == "" {
				token = os.Getenv("HAIZHU_API_TOKEN")
			}
			srv := server.New(st, token)
			defer srv.Close()

			httpSrv := &http.Server{
				Addr:              addr,
				Handler:           srv.Handler(),
				ReadHeaderTimeout: 15 * time.Second,
			}

			urlStr := "http://" + addr
			fmt.Printf("\n  ✦ %s\n", version.String())
			fmt.Printf("  ➜ Web Console : %s\n", urlStr)
			fmt.Printf("  ➜ Data Dir    : %s (AES-256-GCM Vault enabled)\n", st.DataDir())
			if token != "" {
				fmt.Printf("  ➜ Auth Token  : enabled\n")
			}
			fmt.Printf("  ➜ Press Ctrl+C to stop.\n\n")

			if openBrowser {
				go func() {
					time.Sleep(450 * time.Millisecond)
					launchURL(urlStr)
				}()
			}

			errCh := make(chan error, 1)
			go func() { errCh <- httpSrv.ListenAndServe() }()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			select {
			case <-sigCh:
				fmt.Println("\nShutting down HaizhuClaudeVM cleanly...")
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				return httpSrv.Shutdown(ctx)
			case err := <-errCh:
				if err == http.ErrServerClosed {
					return nil
				}
				return err
			}
		},
	}
	serveCmd.Flags().StringVar(&addr, "addr", "127.0.0.1:18420", "Listen address (bind loopback for safety)")
	serveCmd.Flags().StringVar(&token, "token", "", "Optional API auth token (or HAIZHU_API_TOKEN)")
	serveCmd.Flags().BoolVar(&openBrowser, "open", false, "Open Web Console automatically in default browser")
	root.AddCommand(serveCmd)

	// Default action when run with no arguments: launch serve
	root.RunE = serveCmd.RunE

	// ---- version ----
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "显示版本与构建信息",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version.String())
		},
	})

	// ---- doctor ----
	root.AddCommand(&cobra.Command{
		Use:   "doctor",
		Short: "检测宿主机虚拟化驱动、代理核心、浏览器与 SSH 工具",
		Run: func(cmd *cobra.Command, args []string) {
			st := openStore()
			caps := vm.DetectCapabilities(st.GetSettings())
			fmt.Printf("%s | OS: %s/%s | Recommended driver: %s\n\n", version.String(), caps.OS, caps.Arch, caps.RecommendedDriver)
			tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(tw, "TOOL\tSTATUS\tCATEGORY\tVERSION / NOTE")
			for _, t := range caps.Tools {
				status := "MISSING"
				if t.Available {
					status = "OK"
				}
				info := t.Version
				if info == "" {
					info = t.Note
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", t.Name, status, t.Category, info)
			}
			_ = tw.Flush()
		},
	})

	// ---- region ----
	regionCmd := &cobra.Command{Use: "region", Short: "浏览内置地区原生系统语言/时区预设"}
	regionCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "列出所有支持的地区系统预设",
		Run: func(cmd *cobra.Command, args []string) {
			tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(tw, "CODE\tCOUNTRY\tTIMEZONE\tLOCALE\tKEYBOARD\tACCEPT-LANG")
			for _, p := range region.List() {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", p.RegionCode, p.CountryName, p.Timezone, p.Locale, p.KeyboardLayout, p.AcceptLanguage)
			}
			_ = tw.Flush()
		},
	})
	regionCmd.AddCommand(&cobra.Command{
		Use:   "script <code>",
		Short: "输出指定地区的 Linux 原生本地化配置脚本",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p, ok := region.Get(args[0])
			if !ok {
				return fmt.Errorf("unknown region code %q", args[0])
			}
			fmt.Print(region.GenerateLocaleScript(p))
			return nil
		},
	})
	root.AddCommand(regionCmd)

	// ---- node ----
	nodeCmd := &cobra.Command{Use: "node", Short: "管理代理节点（导入/测速/GeoIP/配置导出）"}
	nodeCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "列出已导入代理节点",
		Run: func(cmd *cobra.Command, args []string) {
			st := openStore()
			tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tNAME\tPROTO\tSERVER\tSTATUS\tLATENCY\tEXIT GEO")
			for _, n := range st.ListNodes(true) {
				geo := "-"
				if n.Geo != nil {
					geo = fmt.Sprintf("%s (%s %s)", n.Geo.IP, n.Geo.CountryCode, n.Geo.Timezone)
				}
				lat := "-"
				if n.LatencyMs > 0 {
					lat = fmt.Sprintf("%dms", n.LatencyMs)
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s:%d\t%s\t%s\t%s\n", n.ID, n.Name, n.Protocol, n.Server, n.Port, n.Status, lat, geo)
			}
			_ = tw.Flush()
		},
	})
	var importFile, importGroup string
	nodeImport := &cobra.Command{
		Use:   "import [uri-or-url]",
		Short: "导入分享链接、Clash YAML、sing-box JSON 或订阅文件",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			var raw string
			if importFile != "" {
				b, err := os.ReadFile(importFile)
				if err != nil {
					return err
				}
				raw = string(b)
			} else if len(args) > 0 {
				raw = strings.Join(args, "\n")
			} else {
				return fmt.Errorf("provide a proxy URI or --file")
			}
			res, err := proxy.Parse(raw, importGroup)
			if err != nil {
				return err
			}
			for _, n := range res.Nodes {
				saved, err := st.UpsertNode(n)
				if err == nil {
					fmt.Printf("Imported %s (%s %s:%d) -> %s\n", saved.ID, saved.Protocol, saved.Server, saved.Port, saved.Name)
				}
			}
			fmt.Printf("Total imported: %d (format: %s)\n", len(res.Nodes), res.Format)
			return nil
		},
	}
	nodeImport.Flags().StringVarP(&importFile, "file", "f", "", "Read nodes from file (Clash YAML / sing-box JSON / URI list)")
	nodeImport.Flags().StringVarP(&importGroup, "group", "g", "CLI", "Group name")
	nodeCmd.AddCommand(nodeImport)
	root.AddCommand(nodeCmd)

	// ---- box ----
	boxCmd := &cobra.Command{Use: "box", Short: "管理 Claude 隔离环境魔盒 (VM/容器/预装包)"}
	boxCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "列出所有魔盒",
		Run: func(cmd *cobra.Command, args []string) {
			st := openStore()
			tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tNAME\tREGION\tLOCALE\tTIMEZONE\tDRIVER\tSTATUS\tPORT")
			for _, b := range st.ListBoxes(true) {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n", b.ID, b.Name, b.Locale.RegionCode, b.Locale.Locale, b.Locale.Timezone, b.Driver, b.Status, b.LocalProxyPort)
			}
			_ = tw.Flush()
		},
	})
	var boxName, boxRegion, boxNode, boxDriver string
	boxCreate := &cobra.Command{
		Use:   "create",
		Short: "创建并自动生成地区契合的 Claude 魔盒预装包",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			if boxName == "" {
				return fmt.Errorf("--name is required")
			}
			preset, _ := region.Get(boxRegion)
			if boxNode != "" && boxRegion == "" {
				if n, err := st.GetNode(boxNode, false); err == nil && n.Geo != nil {
					preset = region.ResolveFromGeo(n.Geo)
				}
			}
			b := store.Box{
				Name:              boxName,
				Driver:            boxDriver,
				ProxyCore:         "mihomo",
				NodeID:            boxNode,
				LocalProxyPort:    st.AllocateProxyPort(),
				CPUs:              2,
				MemoryMB:          2048,
				DiskGB:            20,
				AutoSyncLocale:    true,
				PreinstallClaude:  true,
				PreinstallBrowser: true,
				Locale:            preset.LocaleConfig,
				Fingerprint:       profile.Generate("", preset, "debian13", "x86_64"),
			}
			saved, err := st.UpsertBox(b)
			if err != nil {
				return err
			}
			var exitNode *store.ProxyNode
			if boxNode != "" {
				if n, err := st.GetNode(boxNode, false); err == nil {
					exitNode = &n
				}
			}
			prov, err := vm.GenerateBundle(st.BundlesDir(), saved, exitNode, nil, st.GetExitPolicy())
			if err != nil {
				return err
			}
			saved.BundleDir = prov.BundleDir
			saved.Status = "provisioned"
			_, _ = st.UpsertBox(saved)
			fmt.Printf("Created Box %s (%s)\nRegion: %s | TZ: %s | Locale: %s | Hostname: %s\nBundle: %s (%d files)\n",
				saved.ID, saved.Name, preset.RegionCode, preset.Timezone, preset.Locale, saved.Fingerprint.Hostname, prov.BundleDir, len(prov.Files))
			return nil
		},
	}
	boxCreate.Flags().StringVar(&boxName, "name", "", "Box name")
	boxCreate.Flags().StringVar(&boxRegion, "region", "US-CA", "Target region code (e.g. US-CA, JP, DE, GB, SG)")
	boxCreate.Flags().StringVar(&boxNode, "node", "", "Bound proxy node ID")
	boxCreate.Flags().StringVar(&boxDriver, "driver", "auto", "Driver: auto|docker|wsl2|lima|qemu|bundle")
	boxCmd.AddCommand(boxCreate)
	root.AddCommand(boxCmd)

	// ---- audit ----
	auditCmd := &cobra.Command{Use: "audit", Short: "执行 14 项 Claude 环境与指纹一致性体检"}
	var auditRegion, auditFormat string
	auditLocal := &cobra.Command{
		Use:   "local",
		Short: "对本机执行只读出口与环境自检",
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			rep, err := audit.RunLocalAudit(context.Background(), auditRegion, st.GetExitPolicy())
			if err != nil {
				return err
			}
			printAuditReport(rep, auditFormat)
			return nil
		},
	}
	auditLocal.Flags().StringVar(&auditRegion, "region", "", "Override target region code")
	auditLocal.Flags().StringVar(&auditFormat, "format", "markdown", "Output format: markdown|json")
	auditCmd.AddCommand(auditLocal)

	auditSSH := &cobra.Command{
		Use:   "ssh <host-id>",
		Short: "对已导入的 SSH 服务器执行 14 项环境指纹检测",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			h, err := st.GetSSHHost(args[0], false)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			conn, err := sshops.Dial(ctx, h, nil, nil, 20*time.Second)
			if err != nil {
				return err
			}
			defer conn.Close()
			rep, err := audit.RunSSHAudit(ctx, conn, h, auditRegion, st.GetExitPolicy())
			if err != nil {
				return err
			}
			_ = st.SaveSSHHostAudit(h.ID, rep)
			printAuditReport(rep, auditFormat)
			return nil
		},
	}
	auditSSH.Flags().StringVar(&auditRegion, "region", "", "Override target region code")
	auditSSH.Flags().StringVar(&auditFormat, "format", "markdown", "Output format: markdown|json")
	auditCmd.AddCommand(auditSSH)
	root.AddCommand(auditCmd)

	// ---- fix ----
	var fixItems, fixRegion, rollbackID string
	var dryRun bool
	fixCmd := &cobra.Command{
		Use:   "fix <ssh-host-id>",
		Short: "一键修复 SSH 服务器不一致的时区/语言/字体/DNS/WebRTC/主机名（自动备份快照）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st := openStore()
			h, err := st.GetSSHHost(args[0], false)
			if err != nil {
				return err
			}
			if rollbackID != "" {
				conn, err := sshops.Dial(context.Background(), h, nil, nil, 20*time.Second)
				if err != nil {
					return err
				}
				defer conn.Close()
				out, err := audit.RollbackSSHSnapshot(context.Background(), conn, rollbackID)
				fmt.Println(out)
				return err
			}
			preset, _ := region.Get(fixRegion)
			if fixRegion == "" && h.LastAudit != nil && h.LastAudit.ExitGeo != nil {
				preset = region.ResolveFromGeo(h.LastAudit.ExitGeo)
			}
			items := strings.Split(fixItems, ",")
			plan := audit.BuildFixPlan(items, preset, "")
			if dryRun {
				fmt.Printf("=== DRY RUN (Snapshot: %s | Region: %s | TZ: %s | Locale: %s) ===\n\n%s\n",
					plan.SnapshotID, plan.RegionCode, plan.Timezone, plan.Locale, plan.FullScript)
				return nil
			}
			conn, err := sshops.Dial(context.Background(), h, nil, nil, 20*time.Second)
			if err != nil {
				return err
			}
			defer conn.Close()
			before := 0
			if h.LastAudit != nil {
				before = h.LastAudit.Score
			}
			res, applyErr := audit.ApplySSHFix(context.Background(), conn, h, plan, st.GetExitPolicy(), before)
			_ = st.AppendSSHSnapshot(h.ID, res.Record)
			fmt.Printf("Snapshot: %s\nScore: %d -> %d\nSuccess: %v\n\n%s\n", res.SnapshotID, res.BeforeScore, res.AfterScore, res.Success, res.Log)
			return applyErr
		},
	}
	fixCmd.Flags().StringVar(&fixItems, "items", "all", "Comma-separated fix IDs (or 'all'): timezone,locale,ntp,ipv6_disable,dns_align,keyboard,fonts,hostname,chromium_policy,claude_install")
	fixCmd.Flags().StringVar(&fixRegion, "region", "", "Target region code (defaults to exit IP GeoIP)")
	fixCmd.Flags().BoolVar(&dryRun, "dry-run", true, "Preview generated script without applying (pass --dry-run=false to apply)")
	fixCmd.Flags().StringVar(&rollbackID, "rollback", "", "Rollback a previous snapshot ID")
	root.AddCommand(fixCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func printAuditReport(rep *store.AuditReport, format string) {
	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		return
	}
	fmt.Println(audit.RenderMarkdownReport(rep))
}

func launchURL(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
