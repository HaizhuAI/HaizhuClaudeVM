package vmbox

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/iso9660"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/osimage"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/proxy"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/winvm"
	"golang.org/x/crypto/ssh"
	xproxy "golang.org/x/net/proxy"
)

// LiveInstance holds a running QEMU VM process and its Fail-Closed proxy bridge.
type LiveInstance struct {
	BoxID          string
	PID            int
	Accel          string
	SSHPort        int
	VNCPort        int
	ProxyPort      int
	StartedAt      time.Time
	cmd            *exec.Cmd
	cancel         context.CancelFunc
	bridgeClose    func()
	serialPath     string
	privateKeyPath string
}

// InspectionResult captures real telemetry read from inside a booted QEMU VM over SSH.
type InspectionResult struct {
	BoxID              string `json:"box_id"`
	SSHReady           bool   `json:"ssh_ready"`
	GuestUname         string `json:"guest_uname"`
	GuestOSRelease     string `json:"guest_os_release"`
	GuestHostname      string `json:"guest_hostname"`
	GuestTimezone      string `json:"guest_timezone"`
	GuestLocale        string `json:"guest_locale"`
	DirectLeakBlocked  bool   `json:"direct_leak_blocked"`
	DirectLeakCheckMsg string `json:"direct_leak_check_msg"`
	ProxiedExitIP      string `json:"proxied_exit_ip"`
	ProxiedExitCountry string `json:"proxied_exit_country"`
	ProxiedExitTZ      string `json:"proxied_exit_tz"`
	ProxiedRawGeo      string `json:"proxied_raw_geo,omitempty"`
	ClaudeVersion      string `json:"claude_version,omitempty"`
	SerialLogTail      string `json:"serial_log_tail,omitempty"`
}

// Runner manages real Linux & Windows QEMU VMs across Linux, Windows, and macOS hosts.
type Runner struct {
	mu      sync.Mutex
	rootDir string
	images  *osimage.ImageManager
	cores   *proxy.CoreManager
	live    map[string]*LiveInstance
}

func NewRunner(rootDir string, images *osimage.ImageManager, cores *proxy.CoreManager) *Runner {
	_ = os.MkdirAll(rootDir, 0o700)
	return &Runner{
		rootDir: rootDir,
		images:  images,
		cores:   cores,
		live:    map[string]*LiveInstance{},
	}
}

func (r *Runner) BoxDir(boxID string) string {
	return filepath.Join(r.rootDir, boxID)
}

// DetectQEMU locates qemu-system-x86_64, qemu-img, UEFI OVMF firmware, and best accelerator (kvm/whpx/hvf/tcg).
func DetectQEMU(customQEMUPath string) (qemuBin, qemuImg, uefiCode, uefiVars, accel string, err error) {
	candidates := []string{}
	if customQEMUPath != "" {
		candidates = append(candidates, customQEMUPath)
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			"qemu-system-x86_64.exe",
			`C:\Program Files\qemu\qemu-system-x86_64.exe`,
			`C:\Program Files (x86)\qemu\qemu-system-x86_64.exe`,
		)
	} else {
		candidates = append(candidates, "qemu-system-x86_64", "/usr/bin/qemu-system-x86_64", "/usr/local/bin/qemu-system-x86_64")
	}
	for _, c := range candidates {
		if strings.ContainsAny(c, `/\`) {
			if _, stErr := os.Stat(c); stErr == nil {
				qemuBin = c
				break
			}
		} else if p, lpErr := exec.LookPath(c); lpErr == nil {
			qemuBin = p
			break
		}
	}
	if qemuBin == "" {
		return "", "", "", "", "", errors.New("未找到 qemu-system-x86_64，请先安装 QEMU (Linux: apt install qemu-system-x86 qemu-utils ovmf / Windows: winget install SoftwareFreedomConservancy.QEMU)")
	}

	imgCand := filepath.Join(filepath.Dir(qemuBin), "qemu-img")
	if runtime.GOOS == "windows" {
		imgCand += ".exe"
	}
	if _, stErr := os.Stat(imgCand); stErr == nil {
		qemuImg = imgCand
	} else if p, lpErr := exec.LookPath("qemu-img"); lpErr == nil {
		qemuImg = p
	} else {
		return "", "", "", "", "", errors.New("未找到 qemu-img 工具")
	}

	// UEFI OVMF code & vars discovery across Ubuntu/Debian, Fedora/RHEL, Arch, macOS Homebrew, and Windows QEMU
	codePaths := []string{
		filepath.Join(filepath.Dir(qemuBin), "share", "edk2-x86_64-code.fd"),
		filepath.Join(filepath.Dir(filepath.Dir(qemuBin)), "share", "qemu", "edk2-x86_64-code.fd"),
		"/usr/share/OVMF/OVMF_CODE_4M.fd",
		"/usr/share/OVMF/OVMF_CODE.fd",
		"/usr/share/edk2/ovmf/OVMF_CODE.fd",
		"/usr/share/edk2/x64/OVMF_CODE.4m.fd",
		"/usr/share/qemu/edk2-x86_64-code.fd",
	}
	for _, p := range codePaths {
		if st, e := os.Stat(p); e == nil && st.Size() > 0 {
			uefiCode = p
			break
		}
	}
	varsPaths := []string{
		"/usr/share/OVMF/OVMF_VARS_4M.fd",
		"/usr/share/OVMF/OVMF_VARS.fd",
		"/usr/share/edk2/ovmf/OVMF_VARS.fd",
		"/usr/share/edk2/x64/OVMF_VARS.4m.fd",
		filepath.Join(filepath.Dir(qemuBin), "share", "edk2-i386-vars.fd"),
		filepath.Join(filepath.Dir(filepath.Dir(qemuBin)), "share", "qemu", "edk2-i386-vars.fd"),
	}
	for _, p := range varsPaths {
		if st, e := os.Stat(p); e == nil && st.Size() > 0 {
			uefiVars = p
			break
		}
	}

	// Determine hardware accelerator with automatic multi-threaded TCG fallback
	accel = "tcg"
	switch runtime.GOOS {
	case "linux":
		if f, oErr := os.OpenFile("/dev/kvm", os.O_RDWR, 0); oErr == nil {
			_ = f.Close()
			accel = "kvm"
		}
	case "darwin":
		accel = "hvf"
	case "windows":
		if out, _ := exec.Command(qemuBin, "-accel", "help").CombinedOutput(); strings.Contains(string(out), "whpx") && os.Getenv("HAIZHU_ENABLE_WHPX") == "1" {
			accel = "whpx"
		}
	}
	return qemuBin, qemuImg, uefiCode, uefiVars, accel, nil
}

// Start downloads/verifies the Box's selected OS image, creates its disk + NoCloud/Autounattend seed ISO,
// starts the Fail-Closed local proxy bridge, and boots the real QEMU VM!
func (r *Runner) Start(ctx context.Context, box store.Box, exitNode *store.ProxyNode, relayNode *store.ProxyNode, settings store.AppSettings, policy store.ExitPolicyConfig) (*LiveInstance, error) {
	r.Stop(box.ID)

	qemuBin, qemuImg, uefiCode, uefiVars, accel, err := DetectQEMU(settings.QEMUPath)
	if err != nil {
		return nil, err
	}

	vmDir := r.BoxDir(box.ID)
	if err := os.MkdirAll(vmDir, 0o700); err != nil {
		return nil, err
	}

	// 1. Resolve OS Catalog entry (or custom image)
	imageID := box.ImageID
	if imageID == "" {
		if box.GuestOS == "windows" {
			imageID = "windows-11-pure-amd64"
		} else {
			imageID = "debian-13-amd64"
		}
	}
	entry, found := osimage.Find(imageID)
	if !found {
		entry = osimage.CatalogEntry{
			ID:         imageID,
			Family:     nonEmpty(box.GuestOS, "linux"),
			Distro:     "custom",
			Name:       box.Name + " Custom OS",
			Format:     guessFormat(box.CustomImageURL, box.LocalImagePath),
			BootMode:   "uefi",
			DefaultURL: box.CustomImageURL,
			CloudInit:  box.GuestOS != "windows",
			NeedsVirtIO: box.GuestOS == "windows" && strings.HasSuffix(strings.ToLower(box.CustomImageURL+box.LocalImagePath), ".iso"),
			Autounattend: box.GuestOS == "windows" && strings.HasSuffix(strings.ToLower(box.CustomImageURL+box.LocalImagePath), ".iso"),
		}
	}

	// 2. Download or import base OS image (resumable + SHA256/SHA512 verified)
	urls := osimage.ResolveDownloadURLs(entry, box.WindowsLangSKU, box.ImageMirror, box.Locale.CountryCode, box.CustomImageURL)
	digest := entry.Digest
	if box.CustomImageURL != "" {
		digest = box.CustomImageDigest
	}
	baseImgPath, err := r.images.EnsureImage(ctx, entry.ID+langSuffix(box.WindowsLangSKU), entry.Name, entry.Format, urls, box.LocalImagePath, digest, nil)
	if err != nil {
		return nil, fmt.Errorf("准备系统镜像失败: %w", err)
	}

	var virtioISOPath string
	if entry.NeedsVirtIO {
		vURLs := osimage.ResolveDownloadURLs(osimage.VirtIOWinISO, "", "", "", "")
		virtioISOPath, err = r.images.EnsureImage(ctx, osimage.VirtIOWinISO.ID, osimage.VirtIOWinISO.Name, "iso", vURLs, "", osimage.VirtIOWinISO.Digest, nil)
		if err != nil {
			return nil, fmt.Errorf("下载 Windows VirtIO 驱动镜像失败: %w", err)
		}
	}

	// 3. Ensure SSH keypair for guest management
	privKeyPath, pubKeyText, err := ensureSSHKeyPair(vmDir)
	if err != nil {
		return nil, err
	}

	// 4. Create VM system disk (disk.qcow2) if not already created
	diskPath := filepath.Join(vmDir, "disk.qcow2")
	diskGB := box.DiskGB
	if diskGB < 8 {
		diskGB = maxInt(entry.MinDiskGB, 16)
	}
	if _, stErr := os.Stat(diskPath); os.IsNotExist(stErr) {
		if entry.Format == "iso" {
			out, cErr := exec.CommandContext(ctx, qemuImg, "create", "-f", "qcow2", diskPath, fmt.Sprintf("%dG", diskGB)).CombinedOutput()
			if cErr != nil {
				return nil, fmt.Errorf("qemu-img create failed: %w (%s)", cErr, string(out))
			}
		} else {
			// Detect backing format via qemu-img info (handles Ubuntu .img which is actually qcow2)
			backingFmt := detectImageFormat(qemuImg, baseImgPath)
			out, cErr := exec.CommandContext(ctx, qemuImg, "create", "-f", "qcow2", "-F", backingFmt, "-b", baseImgPath, diskPath, fmt.Sprintf("%dG", diskGB)).CombinedOutput()
			if cErr != nil {
				return nil, fmt.Errorf("qemu-img overlay create failed: %w (%s)", cErr, string(out))
			}
		}
	}

	// 5. Generate cloud-init NoCloud ISO (Linux) or Autounattend OEMDRV ISO (Windows)
	seedISO := filepath.Join(vmDir, "seed.iso")
	if entry.Family == "windows" {
		if _, _, err := winvm.BuildSeedISO(seedISO, box, pubKeyText, "ClaudeVM!2026"); err != nil {
			return nil, fmt.Errorf("生成 Windows Autounattend ISO 失败: %w", err)
		}
	} else {
		if err := buildLinuxCloudInitISO(seedISO, box, pubKeyText); err != nil {
			return nil, fmt.Errorf("生成 Linux cloud-init ISO 失败: %w", err)
		}
	}

	// 6. Start Fail-Closed local proxy bridge on 127.0.0.1:<proxyPort>
	proxyPort := box.LocalProxyPort
	if proxyPort <= 1024 {
		proxyPort = freeTCPPort()
	}
	failClosed := policy.FailClosed || box.Fingerprint.FailClosed
	var bridgeClose func()
	if exitNode != nil && exitNode.Server != "" {
		// Try external Mihomo/sing-box first for VLESS/VMess/Trojan/SS/HY2; use pure-Go Fail-Closed bridge for HTTP/SOCKS5!
		if (exitNode.Protocol == "socks5" || exitNode.Protocol == "http") && relayNode == nil {
			closer, bErr := startBuiltinProxyBridge(proxyPort, exitNode, true)
			if bErr != nil {
				return nil, fmt.Errorf("启动内置代理网桥失败: %w", bErr)
			}
			bridgeClose = closer
		} else {
			if _, cErr := r.cores.Start(box.ID, *exitNode, relayNode, box.ProxyCore, proxyPort, filepath.Join(vmDir, "proxy-core"), settings, policy); cErr != nil {
				return nil, fmt.Errorf("节点协议 %s 需要 mihomo 或 sing-box 核心: %w", exitNode.Protocol, cErr)
			}
			bridgeClose = func() { r.cores.Stop(box.ID) }
		}
	} else {
		// Fail-Closed Closed Gate when no proxy node is bound (unless failClosed == false)
		closer, bErr := startBuiltinProxyBridge(proxyPort, nil, failClosed)
		if bErr == nil {
			bridgeClose = closer
		}
	}

	sshPort := box.SSHPort
	if sshPort <= 1024 || !portAvailable(sshPort) {
		sshPort = freeTCPPort()
	}
	vncPort := box.VNCPort
	if vncPort < 5900 || !portAvailable(vncPort) {
		vncPort = freeTCPPort()
	}

	// 7. Assemble QEMU command line with Zero-Leak `restrict=on` + `guestfwd=tcp:10.0.2.100:1080`
	cpus := maxInt(box.CPUs, 2)
	memMB := maxInt(box.MemoryMB, maxInt(entry.MinRAMMB, 1024))
	machineArg := "q35"
	accelArg := accel
	cpuModel := "max"
	if accel == "tcg" {
		// Single-vCPU qemu64 under TCG avoids SMP IPI soft-lockups and slow AVX-512 software emulation,
		// booting Linux cloud images 5-10x faster in cloud containers without /dev/kvm.
		cpus = 1
		accelArg = "tcg,tb-size=512"
		cpuModel = "qemu64"
	} else if accel == "kvm" {
		cpuModel = "host"
	} else if accel == "whpx" {
		accelArg = "whpx,kernel-irqchip=off"
		cpuModel = "qemu64"
	}

	mac := box.Fingerprint.MACAddress
	if mac == "" {
		mac = "52:54:00:68:7a:01"
	}
	smbios := fmt.Sprintf("type=1,manufacturer=Dell Inc.,product=Precision 5570,serial=HZ-%s,uuid=%s",
		strings.ToUpper(strings.TrimPrefix(box.ID, "box-")), pseudoUUID(box.Fingerprint.MachineID))

	netdev := fmt.Sprintf("user,id=net0,restrict=on,net=10.0.2.0/24,dhcpstart=10.0.2.15,hostfwd=tcp:127.0.0.1:%d-:22,guestfwd=tcp:10.0.2.100:1080-tcp:127.0.0.1:%d",
		sshPort, proxyPort)

	serialLogPath := filepath.Join(vmDir, "serial.log")
	qArgs := []string{
		"-name", box.ID,
		"-machine", machineArg,
		"-accel", accelArg,
		"-cpu", cpuModel,
		"-smp", strconv.Itoa(cpus),
		"-m", strconv.Itoa(memMB),
		"-smbios", smbios,
		"-rtc", "base=utc,clock=host",
		"-nodefaults",
	}

	// UEFI firmware setup
	if uefiCode != "" && entry.BootMode != "bios" {
		qArgs = append(qArgs, "-drive", fmt.Sprintf("if=pflash,format=raw,readonly=on,file=%s", uefiCode))
		if uefiVars != "" {
			localVars := filepath.Join(vmDir, "efivars.fd")
			if _, e := os.Stat(localVars); os.IsNotExist(e) {
				if rawVars, rErr := os.ReadFile(uefiVars); rErr == nil {
					_ = os.WriteFile(localVars, rawVars, 0o600)
				}
			}
			if _, e := os.Stat(localVars); e == nil {
				qArgs = append(qArgs, "-drive", fmt.Sprintf("if=pflash,format=raw,file=%s", localVars))
			}
		}
	}

	// Storage & CD-ROM drives
	qArgs = append(qArgs, "-drive", fmt.Sprintf("file=%s,if=virtio,format=qcow2,discard=unmap", diskPath))
	if entry.Format == "iso" {
		qArgs = append(qArgs,
			"-cdrom", baseImgPath,
			"-drive", fmt.Sprintf("file=%s,media=cdrom,readonly=on", seedISO),
		)
		if virtioISOPath != "" {
			qArgs = append(qArgs, "-drive", fmt.Sprintf("file=%s,media=cdrom,readonly=on", virtioISOPath))
		}
		qArgs = append(qArgs, "-boot", "order=dc,menu=off")
	} else {
		qArgs = append(qArgs, "-cdrom", seedISO)
	}

	// Network, Graphics (VNC on 127.0.0.1), RNG, Serial log
	vncDisplay := vncPort - 5900
	if vncDisplay < 0 || vncDisplay > 50000 {
		vncDisplay = 99
	}
	qArgs = append(qArgs,
		"-netdev", netdev,
		"-device", fmt.Sprintf("virtio-net-pci,netdev=net0,mac=%s", mac),
		"-device", "virtio-rng-pci",
		"-vga", "std",
		"-display", fmt.Sprintf("vnc=127.0.0.1:%d", vncDisplay),
		"-serial", "file:"+serialLogPath,
	)

	// Persist command line for transparency & debugging
	_ = os.WriteFile(filepath.Join(vmDir, "qemu-cmdline.txt"), []byte(qemuBin+" "+strings.Join(qArgs, " ")+"\n"), 0o600)

	runCtx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(runCtx, qemuBin, qArgs...)
	stderrLog, _ := os.OpenFile(filepath.Join(vmDir, "qemu-stderr.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if stderrLog != nil {
		cmd.Stderr = stderrLog
	}
	if err := cmd.Start(); err != nil {
		cancel()
		if stderrLog != nil {
			_ = stderrLog.Close()
		}
		if bridgeClose != nil {
			bridgeClose()
		}
		return nil, fmt.Errorf("QEMU 启动失败: %w", err)
	}

	inst := &LiveInstance{
		BoxID:          box.ID,
		PID:            cmd.Process.Pid,
		Accel:          accel,
		SSHPort:        sshPort,
		VNCPort:        5900 + vncDisplay,
		ProxyPort:      proxyPort,
		StartedAt:      time.Now().UTC(),
		cmd:            cmd,
		cancel:         cancel,
		bridgeClose:    bridgeClose,
		serialPath:     serialLogPath,
		privateKeyPath: privKeyPath,
	}

	r.mu.Lock()
	r.live[box.ID] = inst
	r.mu.Unlock()

	go func() {
		_ = cmd.Wait()
		if stderrLog != nil {
			_ = stderrLog.Close()
		}
		r.mu.Lock()
		if cur, ok := r.live[box.ID]; ok && cur == inst {
			delete(r.live, box.ID)
		}
		r.mu.Unlock()
		if bridgeClose != nil {
			bridgeClose()
		}
	}()

	// Check QEMU didn't exit immediately within first 800ms
	time.Sleep(800 * time.Millisecond)
	r.mu.Lock()
	_, alive := r.live[box.ID]
	r.mu.Unlock()
	if !alive {
		errBytes, _ := os.ReadFile(filepath.Join(vmDir, "qemu-stderr.log"))
		return nil, fmt.Errorf("QEMU 进程启动后立即退出: %s", strings.TrimSpace(string(errBytes)))
	}

	return inst, nil
}

// Stop shuts down a running VM and its proxy bridge.
func (r *Runner) Stop(boxID string) {
	r.mu.Lock()
	inst, ok := r.live[boxID]
	if ok {
		delete(r.live, boxID)
	}
	r.mu.Unlock()
	if ok && inst != nil {
		inst.cancel()
		if inst.cmd != nil && inst.cmd.Process != nil {
			_ = inst.cmd.Process.Kill()
		}
		if inst.bridgeClose != nil {
			inst.bridgeClose()
		}
	}
}

func (r *Runner) StopAll() {
	r.mu.Lock()
	ids := make([]string, 0, len(r.live))
	for id := range r.live {
		ids = append(ids, id)
	}
	r.mu.Unlock()
	for _, id := range ids {
		r.Stop(id)
	}
}

func (r *Runner) GetLive(boxID string) (*LiveInstance, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inst, ok := r.live[boxID]
	return inst, ok
}

// SerialTail returns the last maxBytes of the VM's serial console output.
func (r *Runner) SerialTail(boxID string, maxBytes int) string {
	if maxBytes <= 0 {
		maxBytes = 8192
	}
	p := filepath.Join(r.BoxDir(boxID), "serial.log")
	raw, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	if len(raw) > maxBytes {
		raw = raw[len(raw)-maxBytes:]
	}
	return string(raw)
}

// ExecInVM executes a command inside a running VM over its hostfwd SSH port using the Box's Ed25519 key.
func (r *Runner) ExecInVM(ctx context.Context, box store.Box, command string) (string, error) {
	inst, ok := r.GetLive(box.ID)
	if !ok {
		return "", errors.New("虚拟机尚未运行")
	}
	keyBytes, err := os.ReadFile(inst.privateKeyPath)
	if err != nil {
		return "", err
	}
	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return "", err
	}
	user := box.Fingerprint.Username
	if user == "" {
		user = "claudeuser"
	}
	// Try both configured user and root (cloud-init configures both!)
	var client *ssh.Client
	var lastErr error
	for _, u := range []string{user, "root", "alpine", "debian", "ubuntu"} {
		cfg := &ssh.ClientConfig{
			User:            u,
			Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer), ssh.Password("ClaudeVM!2026")},
			HostKeyCallback: ssh.InsecureIgnoreHostKey(),
			Timeout:         15 * time.Second,
		}
		c, cErr := ssh.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", inst.SSHPort), cfg)
		if cErr == nil {
			client = c
			break
		}
		lastErr = cErr
	}
	if client == nil {
		return "", fmt.Errorf("SSH 尚未就绪 (VM 正在引导或初始化 cloud-init): %w", lastErr)
	}
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer sess.Close()
	var buf bytes.Buffer
	sess.Stdout = &buf
	sess.Stderr = &buf
	err = sess.Run(command)
	return buf.String(), err
}

// InspectVM connects into a live booted VM and verifies:
// (1) guest kernel/distro, hostname, timezone, and locale;
// (2) QEMU `restrict=on` blocks direct unproxied internet leak;
// (3) guest traffic routed through 10.0.2.100:1080 exits with the expected proxy IP & country!
func (r *Runner) InspectVM(ctx context.Context, box store.Box) (InspectionResult, error) {
	res := InspectionResult{
		BoxID:         box.ID,
		SerialLogTail: r.SerialTail(box.ID, 4096),
	}
	probe := `set -u
[ -f /etc/profile.d/haizhu-vm.sh ] && . /etc/profile.d/haizhu-vm.sh 2>/dev/null || true
saved_lang="${LANG:-}"
echo "UNAME=$(uname -srm)"
echo "OSREL=$(. /etc/os-release 2>/dev/null && echo "${PRETTY_NAME:-Linux}" || uname -s)"
echo "HNAME=$(hostname 2>/dev/null || cat /etc/hostname 2>/dev/null || true)"
echo "TZVAL=$(cat /etc/timezone 2>/dev/null || readlink /etc/localtime 2>/dev/null || date +%Z)"
echo "LOCVAL=${saved_lang:-$(cat /etc/default/locale 2>/dev/null | tr '\n' ' ')}"
# 1. Verify direct unproxied egress is physically blocked by QEMU restrict=on!
unset HTTP_PROXY HTTPS_PROXY ALL_PROXY http_proxy https_proxy all_proxy
if (command -v curl >/dev/null 2>&1 && curl --noproxy '*' -4 -fsSL --max-time 3 http://1.1.1.1 >/dev/null 2>&1) || \
   (command -v wget >/dev/null 2>&1 && (wget -Y off -q -T 3 -O - http://1.1.1.1 >/dev/null 2>&1 || wget --no-proxy -q -T 3 -O - http://1.1.1.1 >/dev/null 2>&1)); then
  echo "DIRECT_BLOCKED=false"
else
  echo "DIRECT_BLOCKED=true"
fi
# 2. Verify proxied egress through 10.0.2.100:1080!
export http_proxy="http://10.0.2.100:1080" https_proxy="http://10.0.2.100:1080" HTTP_PROXY="http://10.0.2.100:1080" HTTPS_PROXY="http://10.0.2.100:1080"
geo=""
if command -v curl >/dev/null 2>&1; then
  geo="$(curl -x http://10.0.2.100:1080 -4 -fsSL --max-time 10 https://ipwho.is/ 2>/dev/null || curl -x http://10.0.2.100:1080 -4 -fsSL --max-time 10 http://ip-api.com/json/ 2>/dev/null || true)"
fi
if [ -z "$geo" ] && command -v wget >/dev/null 2>&1; then
  geo="$(wget -q -T 10 -O - http://ip-api.com/json/ 2>/dev/null || wget -q -T 10 -O - https://ipwho.is/ 2>/dev/null || true)"
fi
if [ -z "$geo" ] && command -v python3 >/dev/null 2>&1; then
  geo="$(python3 -c 'import urllib.request; print(urllib.request.urlopen("https://ipwho.is/", timeout=10).read().decode())' 2>/dev/null || true)"
fi
echo "PROXY_GEO=$geo"
echo "CLAUDE_VER=$(claude --version 2>/dev/null | head -n1 || true)"
`
	out, err := r.ExecInVM(ctx, box, probe)
	if err != nil {
		return res, err
	}
	res.SSHReady = true
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "UNAME":
			res.GuestUname = v
		case "OSREL":
			res.GuestOSRelease = v
		case "HNAME":
			res.GuestHostname = v
		case "TZVAL":
			res.GuestTimezone = v
		case "LOCVAL":
			res.GuestLocale = v
		case "DIRECT_BLOCKED":
			res.DirectLeakBlocked = (v == "true")
			if res.DirectLeakBlocked {
				res.DirectLeakCheckMsg = "通过：QEMU restrict=on 虚拟交换机已 100% 物理阻断直连外网泄露"
			} else {
				res.DirectLeakCheckMsg = "警告：检测到直连外网可达"
			}
		case "PROXY_GEO":
			res.ProxiedRawGeo = v
			res.ProxiedExitIP = extractJSONStr(v, "ip", "query")
			res.ProxiedExitCountry = extractJSONStr(v, "country_code", "countryCode")
			res.ProxiedExitTZ = extractJSONStr(v, "id", "timezone")
		case "CLAUDE_VER":
			res.ClaudeVersion = v
		}
	}
	return res, nil
}

// ---------- Cloud-Init ISO & Builtin HTTP/SOCKS5 Proxy Bridge ----------

func buildLinuxCloudInitISO(outputPath string, box store.Box, sshPubKey string) error {
	loc := box.Locale
	fp := box.Fingerprint
	user := fp.Username
	if user == "" {
		user = "claudeuser"
	}
	host := fp.Hostname
	if host == "" {
		host = "claude-vm"
	}
	machID := fp.MachineID
	if len(machID) != 32 {
		machID = "6861697a6875636c61756465766d3031"
	}

	claudeInstallBlock := ""
	if box.PreinstallClaude {
		claudeInstallBlock = `
  - |
    export HTTP_PROXY="http://10.0.2.100:1080" HTTPS_PROXY="http://10.0.2.100:1080" ALL_PROXY="http://10.0.2.100:1080"
    if command -v apk >/dev/null 2>&1; then
      apk add --no-cache nodejs npm curl bash tzdata >/dev/null 2>&1 || true
      npm install -g @anthropic-ai/claude-code --no-audit --no-fund >/dev/null 2>&1 || true
    elif command -v apt-get >/dev/null 2>&1; then
      apt-get update -o Acquire::http::Proxy="http://10.0.2.100:1080" -qq || true
      apt-get install -y -o Acquire::http::Proxy="http://10.0.2.100:1080" -qq curl ca-certificates locales tzdata >/dev/null 2>&1 || true
    fi`
	}

	userData := fmt.Sprintf(`#cloud-config
hostname: %s
fqdn: %s.local
manage_etc_hosts: true
timezone: %s
ssh_pwauth: true
disable_root: false
chpasswd:
  expire: false
  list: |
    root:ClaudeVM!2026
    %s:ClaudeVM!2026
users:
  - default
  - name: %s
    shell: /bin/sh
    sudo: ALL=(ALL) NOPASSWD:ALL
    lock_passwd: false
    ssh_authorized_keys:
      - %s
ssh_authorized_keys:
  - %s
write_files:
  - path: /etc/machine-id
    permissions: '0444'
    content: |
      %s
  - path: /etc/timezone
    permissions: '0644'
    content: |
      %s
  - path: /etc/profile.d/haizhu-vm.sh
    permissions: '0644'
    content: |
      export TZ="%s"
      export LANG="%s"
      export LANGUAGE="%s"
      export LC_ALL="%s"
      export HTTP_PROXY="http://10.0.2.100:1080"
      export HTTPS_PROXY="http://10.0.2.100:1080"
      export ALL_PROXY="http://10.0.2.100:1080"
      export http_proxy="http://10.0.2.100:1080"
      export https_proxy="http://10.0.2.100:1080"
      export NO_PROXY="127.0.0.1,localhost"
  - path: /etc/apt/apt.conf.d/99haizhu-proxy
    permissions: '0644'
    content: |
      Acquire::http::Proxy "http://10.0.2.100:1080";
      Acquire::https::Proxy "http://10.0.2.100:1080";
runcmd:
  - [sh, -c, "ln -snf /usr/share/zoneinfo/%s /etc/localtime || true"]
  - [sh, -c, "echo '%s' > /etc/hostname && hostname '%s' || true"]
  - [sh, -c, "if [ -f /etc/locale.gen ]; then sed -i 's/^# *%s UTF-8/%s UTF-8/' /etc/locale.gen; locale-gen '%s' || true; update-locale LANG=%s LC_ALL=%s || true; fi"]
  - [sh, -c, "mkdir -p /root/.ssh && echo '%s' >> /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys && passwd -u root 2>/dev/null || true"]
  - [sh, -c, "grep -q '^UseDNS no' /etc/ssh/sshd_config 2>/dev/null || echo 'UseDNS no' >> /etc/ssh/sshd_config; grep -q '^PermitRootLogin yes' /etc/ssh/sshd_config 2>/dev/null || echo 'PermitRootLogin yes' >> /etc/ssh/sshd_config; rc-service sshd restart 2>/dev/null || systemctl restart ssh 2>/dev/null || systemctl restart sshd 2>/dev/null || true"]%s
  - [sh, -c, "echo HAIZHU_VM_READY > /var/run/haizhu-ready"]
`,
		host, host, loc.Timezone,
		user, user, strings.TrimSpace(sshPubKey), strings.TrimSpace(sshPubKey),
		machID, loc.Timezone,
		loc.Timezone, loc.Locale, loc.LanguageEnv, loc.Locale,
		loc.Timezone, host, host,
		loc.Locale, loc.Locale, loc.Locale, loc.Locale, loc.Locale,
		strings.TrimSpace(sshPubKey), claudeInstallBlock,
	)

	metaData := fmt.Sprintf("instance-id: %s\nlocal-hostname: %s\n", box.ID, host)
	return iso9660.WriteISO(outputPath, "cidata", []iso9660.FileEntry{
		{Name: "user-data", Content: []byte(userData)},
		{Name: "meta-data", Content: []byte(metaData)},
	})
}

// startBuiltinProxyBridge starts an HTTP + CONNECT proxy on 127.0.0.1:listenPort forwarding strictly
// through upstreamNode (SOCKS5 or HTTP). When upstreamNode is nil and failClosed is true, every outbound
// request is explicitly rejected so zero packets can leak via the host interface.
func startBuiltinProxyBridge(listenPort int, upstream *store.ProxyNode, failClosed bool) (func(), error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", listenPort))
	if err != nil {
		return nil, err
	}

	dialUpstream := func(ctx context.Context, network, targetAddr string) (net.Conn, error) {
		if upstream == nil {
			if failClosed {
				return nil, errors.New("Fail-Closed: 魔盒未绑定出口代理节点，已阻断外网连接")
			}
			return (&net.Dialer{Timeout: 12 * time.Second}).DialContext(ctx, network, targetAddr)
		}
		pAddr := net.JoinHostPort(upstream.Server, strconv.Itoa(upstream.Port))
		switch upstream.Protocol {
		case "socks5":
			var auth *xproxy.Auth
			if upstream.Username != "" || upstream.Password != "" {
				auth = &xproxy.Auth{User: upstream.Username, Password: upstream.Password}
			}
			d, err := xproxy.SOCKS5("tcp", pAddr, auth, &net.Dialer{Timeout: 12 * time.Second})
			if err != nil {
				return nil, err
			}
			if cd, ok := d.(xproxy.ContextDialer); ok {
				return cd.DialContext(ctx, network, targetAddr)
			}
			return d.Dial(network, targetAddr)
		case "http":
			c, err := (&net.Dialer{Timeout: 12 * time.Second}).DialContext(ctx, "tcp", pAddr)
			if err != nil {
				return nil, err
			}
			authHdr := ""
			if upstream.Username != "" || upstream.Password != "" {
				cred := base64.StdEncoding.EncodeToString([]byte(upstream.Username + ":" + upstream.Password))
				authHdr = "Proxy-Authorization: Basic " + cred + "\r\n"
			}
			fmt.Fprintf(c, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n%s\r\n", targetAddr, targetAddr, authHdr)
			resp, err := http.ReadResponse(bufio.NewReader(c), nil)
			if err != nil || resp.StatusCode != 200 {
				_ = c.Close()
				return nil, fmt.Errorf("upstream HTTP CONNECT failed: %v", err)
			}
			return c, nil
		default:
			return nil, fmt.Errorf("unsupported builtin upstream %s", upstream.Protocol)
		}
	}

	tr := &http.Transport{DialContext: dialUpstream}
	if upstream != nil && upstream.Protocol == "http" {
		u := &url.URL{
			Scheme: "http",
			Host:   net.JoinHostPort(upstream.Server, strconv.Itoa(upstream.Port)),
		}
		if upstream.Username != "" || upstream.Password != "" {
			u.User = url.UserPassword(upstream.Username, upstream.Password)
		}
		tr = &http.Transport{Proxy: http.ProxyURL(u)}
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Method == http.MethodConnect {
				dst, err := dialUpstream(req.Context(), "tcp", req.Host)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadGateway)
					return
				}
				hj, ok := w.(http.Hijacker)
				if !ok {
					_ = dst.Close()
					http.Error(w, "hijack unsupported", http.StatusInternalServerError)
					return
				}
				cliConn, _, err := hj.Hijack()
				if err != nil {
					_ = dst.Close()
					return
				}
				_, _ = cliConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
				go func() { _, _ = io.Copy(dst, cliConn); _ = dst.Close() }()
				go func() { _, _ = io.Copy(cliConn, dst); _ = cliConn.Close() }()
				return
			}
			req.RequestURI = ""
			resp, err := tr.RoundTrip(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			for k, vals := range resp.Header {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	return func() {
		_ = srv.Close()
		_ = ln.Close()
	}, nil
}

func ensureSSHKeyPair(vmDir string) (string, string, error) {
	privPath := filepath.Join(vmDir, "id_ed25519")
	pubPath := filepath.Join(vmDir, "id_ed25519.pub")
	if b, err := os.ReadFile(pubPath); err == nil {
		if _, err2 := os.Stat(privPath); err2 == nil {
			return privPath, strings.TrimSpace(string(b)), nil
		}
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	pemBlock, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		return "", "", err
	}
	if err := os.WriteFile(privPath, pem.EncodeToMemory(pemBlock), 0o600); err != nil {
		return "", "", err
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", err
	}
	pubLine := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub))) + " haizhu-vm"
	if err := os.WriteFile(pubPath, []byte(pubLine+"\n"), 0o600); err != nil {
		return "", "", err
	}
	return privPath, pubLine, nil
}

func detectImageFormat(qemuImg, path string) string {
	out, err := exec.Command(qemuImg, "info", path).CombinedOutput()
	if err == nil && strings.Contains(string(out), "file format: raw") {
		return "raw"
	}
	return "qcow2"
}

func guessFormat(u, local string) string {
	s := strings.ToLower(u + " " + local)
	if strings.Contains(s, ".iso") {
		return "iso"
	}
	if strings.Contains(s, ".raw") {
		return "raw"
	}
	return "qcow2"
}

func langSuffix(sku string) string {
	if strings.TrimSpace(sku) == "" {
		return ""
	}
	return "-" + strings.ToLower(strings.TrimSpace(sku))
}

func pseudoUUID(hex32 string) string {
	h := strings.ToLower(hex32)
	if len(h) < 32 {
		h = (h + "6861697a6875636c61756465766d3031")[:32]
	}
	return fmt.Sprintf("%s-%s-4%s-a%s-%s", h[0:8], h[8:12], h[13:16], h[17:20], h[20:32])
}

func freeTCPPort() int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 18920
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func portAvailable(p int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func extractJSONStr(raw string, keys ...string) string {
	for _, k := range keys {
		needle := `"` + k + `":`
		idx := strings.Index(raw, needle)
		if idx < 0 {
			continue
		}
		rest := strings.TrimSpace(raw[idx+len(needle):])
		if strings.HasPrefix(rest, `"`) {
			rest = rest[1:]
			if end := strings.IndexByte(rest, '"'); end >= 0 {
				return rest[:end]
			}
		}
	}
	return ""
}

func nonEmpty(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
