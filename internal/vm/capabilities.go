package vm

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/HaizhuAI/HaizhuClaudeVM/internal/store"
)

// ToolCapability describes detection state of an optional runtime binary.
type ToolCapability struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Category  string `json:"category"` // vm | proxy | browser | remote
	Note      string `json:"note,omitempty"`
}

// HostCapabilities summarizes host platform & installed hypervisors/cores.
type HostCapabilities struct {
	OS                string           `json:"os"`
	Arch              string           `json:"arch"`
	Hostname          string           `json:"hostname"`
	RecommendedDriver string           `json:"recommended_driver"`
	Tools             []ToolCapability `json:"tools"`
}

// DetectCapabilities inspects which VM drivers, proxy cores, browsers, and SSH helpers are installed.
func DetectCapabilities(settings store.AppSettings) HostCapabilities {
	hn, _ := os.Hostname()
	caps := HostCapabilities{
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Hostname: hn,
		Tools: []ToolCapability{
			probeTool("docker", "", "vm", "容器沙箱 + Sidecar Fail-Closed 代理网桥", "--version"),
			probeTool("podman", "", "vm", "无守护进程容器隔离后端", "--version"),
			probeTool("limactl", settings.LimaPath, "vm", "Lima 轻量化 Linux VM (macOS/Linux)", "--version"),
			probeTool("qemu-system-x86_64", settings.QEMUPath, "vm", "QEMU 完整 Debian 虚拟机", "--version"),
			probeWSL(),
			probeTool("mihomo", settings.MihomoPath, "proxy", "Clash Meta / Mihomo 全协议代理核心", "-v"),
			probeTool("sing-box", settings.SingBoxPath, "proxy", "sing-box 全协议代理核心", "version"),
			probeBrowser(settings.ChromiumPath),
			probeTool("ssh", "", "remote", "OpenSSH 客户端", "-V"),
			probeTool("cloudflared", "", "remote", "Cloudflare Tunnel Access SSH 代理", "--version"),
		},
	}

	avail := map[string]bool{}
	for _, t := range caps.Tools {
		avail[t.Name] = t.Available
	}
	switch {
	case avail["docker"]:
		caps.RecommendedDriver = "docker"
	case avail["limactl"]:
		caps.RecommendedDriver = "lima"
	case runtime.GOOS == "windows" && avail["wsl"]:
		caps.RecommendedDriver = "wsl2"
	case avail["qemu-system-x86_64"]:
		caps.RecommendedDriver = "qemu"
	default:
		caps.RecommendedDriver = "bundle"
	}
	return caps
}

func probeTool(name, override, category, note string, verArgs ...string) ToolCapability {
	tc := ToolCapability{Name: name, Category: category, Note: note}
	var bin string
	if override != "" {
		if _, err := os.Stat(override); err == nil {
			bin = override
		}
	}
	if bin == "" {
		if p, err := exec.LookPath(name); err == nil {
			bin = p
		}
	}
	if bin == "" {
		return tc
	}
	tc.Available = true
	tc.Path = bin
	if len(verArgs) > 0 {
		out, err := exec.Command(bin, verArgs...).CombinedOutput()
		if err == nil || len(out) > 0 {
			line := strings.Split(strings.TrimSpace(string(out)), "\n")[0]
			line = strings.ReplaceAll(line, "\r", "")
			if len(line) > 80 {
				line = line[:80]
			}
			tc.Version = strings.TrimSpace(line)
		}
	}
	return tc
}

func probeWSL() ToolCapability {
	tc := ToolCapability{
		Name:     "wsl",
		Category: "vm",
		Note:     "Windows WSL2 独立 Debian 发行版隔离",
	}
	if runtime.GOOS != "windows" {
		tc.Note = "仅 Windows 平台支持"
		return tc
	}
	p, err := exec.LookPath("wsl.exe")
	if err != nil {
		return tc
	}
	tc.Path = p
	// wsl --status exits 0 only when WSL2 kernel/feature is actually installed.
	if err := exec.Command(p, "--status").Run(); err == nil {
		tc.Available = true
		tc.Version = "WSL2 Ready"
	} else {
		tc.Available = false
		tc.Version = "未初始化 (可运行 wsl --install)"
	}
	return tc
}

func probeBrowser(override string) ToolCapability {
	tc := ToolCapability{
		Name:     "chromium",
		Category: "browser",
		Note:     "独立隔离指纹浏览器 (Chrome / Chromium / Edge)",
	}
	candidates := []string{}
	if override != "" {
		candidates = append(candidates, override)
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			os.Getenv("ProgramFiles")+`\Google\Chrome\Application\chrome.exe`,
			os.Getenv("ProgramFiles(x86)")+`\Google\Chrome\Application\chrome.exe`,
			os.Getenv("LocalAppData")+`\Google\Chrome\Application\chrome.exe`,
			os.Getenv("ProgramFiles")+`\Chromium\Application\chrome.exe`,
			os.Getenv("ProgramFiles(x86)")+`\Microsoft\Edge\Application\msedge.exe`,
		)
	} else if runtime.GOOS == "darwin" {
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		)
	} else {
		candidates = append(candidates, "chromium", "chromium-browser", "google-chrome", "brave-browser")
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if strings.ContainsAny(c, `/\`) {
			if _, err := os.Stat(c); err == nil {
				tc.Available = true
				tc.Path = c
				return tc
			}
		} else if p, err := exec.LookPath(c); err == nil {
			tc.Available = true
			tc.Path = p
			return tc
		}
	}
	return tc
}
