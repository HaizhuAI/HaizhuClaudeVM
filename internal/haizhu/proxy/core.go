package proxy

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/netguard"
	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

// CoreStatus describes a running local managed proxy sidecar process.
type CoreStatus struct {
	BoxID     string    `json:"box_id"`
	NodeID    string    `json:"node_id"`
	Core      string    `json:"core"` // mihomo | sing-box
	Binary    string    `json:"binary"`
	Port      int       `json:"port"`
	PID       int       `json:"pid"`
	Running   bool      `json:"running"`
	StartedAt time.Time `json:"started_at"`
	LogTail   string    `json:"log_tail,omitempty"`
}

type managedProc struct {
	status CoreStatus
	cmd    *exec.Cmd
	cancel context.CancelFunc
	logs   *ringBuffer
}

type ringBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	max int
}

func (r *ringBuffer) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf.Write(p)
	if r.buf.Len() > r.max {
		excess := r.buf.Len() - r.max
		r.buf.Next(excess)
	}
	return len(p), nil
}

func (r *ringBuffer) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.buf.String()
}

// CoreManager tracks running external Mihomo / sing-box processes (one per Box or ephemeral probe).
type CoreManager struct {
	mu    sync.Mutex
	procs map[string]*managedProc
}

func NewCoreManager() *CoreManager {
	return &CoreManager{procs: map[string]*managedProc{}}
}

// ResolveBinary locates mihomo or sing-box via explicit settings override or system PATH.
func ResolveBinary(core string, settings store.AppSettings) (string, string, error) {
	tryList := func(name string, override string, aliases ...string) (string, bool) {
		if override != "" {
			if _, err := os.Stat(override); err == nil {
				return override, true
			}
		}
		for _, a := range append([]string{name}, aliases...) {
			if p, err := exec.LookPath(a); err == nil {
				return p, true
			}
		}
		return "", false
	}
	switch core {
	case "sing-box":
		if p, ok := tryList("sing-box", settings.SingBoxPath); ok {
			return "sing-box", p, nil
		}
		if p, ok := tryList("mihomo", settings.MihomoPath, "clash-meta"); ok {
			return "mihomo", p, nil
		}
	default:
		if p, ok := tryList("mihomo", settings.MihomoPath, "clash-meta"); ok {
			return "mihomo", p, nil
		}
		if p, ok := tryList("sing-box", settings.SingBoxPath); ok {
			return "sing-box", p, nil
		}
	}
	return "", "", fmt.Errorf("未检测到 mihomo 或 sing-box 可执行文件；请在系统设置中指定路径或将其加入 PATH")
}

// Start launches a managed local proxy listening on 127.0.0.1:<port> for the given key (boxID).
func (m *CoreManager) Start(key string, exitNode store.ProxyNode, relayNode *store.ProxyNode, preferredCore string, port int, workDir string, settings store.AppSettings, policy store.ExitPolicyConfig) (CoreStatus, error) {
	m.Stop(key)

	coreName, binPath, err := ResolveBinary(preferredCore, settings)
	if err != nil {
		return CoreStatus{}, err
	}
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return CoreStatus{}, err
	}
	opts := netguard.Options{
		MixedPort:        port,
		SOCKSPort:        port,
		ControllerPort:   port + 1000,
		EnableTUN:        false, // loopback port mode doesn't need root/admin on host
		BlockIPv6:        policy.BlockIPv6,
		BlockQUIC:        policy.BlockQUIC,
		BlockLAN:         policy.BlockLAN,
		FailClosed:       policy.FailClosed,
		EnforceRemoteDNS: policy.EnforceRemoteDNS,
	}

	ctx, cancel := context.WithCancel(context.Background())
	var cmd *exec.Cmd
	if coreName == "sing-box" {
		cfg, genErr := netguard.GenerateSingBoxJSON(exitNode, relayNode, opts)
		if genErr != nil {
			cancel()
			return CoreStatus{}, genErr
		}
		cfgPath := filepath.Join(workDir, "sing-box.runtime.json")
		if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
			cancel()
			return CoreStatus{}, err
		}
		cmd = exec.CommandContext(ctx, binPath, "run", "-c", cfgPath)
	} else {
		cfg, genErr := netguard.GenerateMihomoYAML(exitNode, relayNode, opts)
		if genErr != nil {
			cancel()
			return CoreStatus{}, genErr
		}
		cfgPath := filepath.Join(workDir, "mihomo.runtime.yaml")
		if err := os.WriteFile(cfgPath, []byte(cfg), 0o600); err != nil {
			cancel()
			return CoreStatus{}, err
		}
		cmd = exec.CommandContext(ctx, binPath, "-d", workDir, "-f", cfgPath)
	}

	logs := &ringBuffer{max: 16 * 1024}
	cmd.Stdout = logs
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		cancel()
		return CoreStatus{}, fmt.Errorf("launch %s: %w", coreName, err)
	}

	mp := &managedProc{
		status: CoreStatus{
			BoxID:     key,
			NodeID:    exitNode.ID,
			Core:      coreName,
			Binary:    binPath,
			Port:      port,
			PID:       cmd.Process.Pid,
			Running:   true,
			StartedAt: time.Now().UTC(),
		},
		cmd:    cmd,
		cancel: cancel,
		logs:   logs,
	}

	m.mu.Lock()
	m.procs[key] = mp
	m.mu.Unlock()

	go func() {
		_ = cmd.Wait()
		m.mu.Lock()
		if cur, ok := m.procs[key]; ok && cur == mp {
			cur.status.Running = false
		}
		m.mu.Unlock()
	}()

	// Wait briefly until loopback port opens
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), 250*time.Millisecond)
		if err == nil {
			_ = c.Close()
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	st := mp.status
	st.LogTail = logs.String()
	return st, nil
}

// Stop terminates a running managed proxy process.
func (m *CoreManager) Stop(key string) {
	m.mu.Lock()
	mp, ok := m.procs[key]
	if ok {
		delete(m.procs, key)
	}
	m.mu.Unlock()
	if ok && mp != nil {
		mp.cancel()
		if mp.cmd != nil && mp.cmd.Process != nil {
			_ = mp.cmd.Process.Kill()
		}
	}
}

// StopAll shuts down every managed proxy subprocess on daemon exit.
func (m *CoreManager) StopAll() {
	m.mu.Lock()
	keys := make([]string, 0, len(m.procs))
	for k := range m.procs {
		keys = append(keys, k)
	}
	m.mu.Unlock()
	for _, k := range keys {
		m.Stop(k)
	}
}

// List returns live status of all managed proxy sidecars.
func (m *CoreManager) List() []CoreStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]CoreStatus, 0, len(m.procs))
	for _, mp := range m.procs {
		st := mp.status
		st.LogTail = mp.logs.String()
		out = append(out, st)
	}
	return out
}

// ProbeWithCore spins up a short-lived proxy core instance on an ephemeral port to verify
// end-to-end exit IP GeoIP for VLESS/VMess/Trojan/SS/Hysteria2 nodes.
func (m *CoreManager) ProbeWithCore(ctx context.Context, exitNode store.ProxyNode, relayNode *store.ProxyNode, settings store.AppSettings, policy store.ExitPolicyConfig, timeout time.Duration) (*store.GeoInfo, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	tmpDir, err := os.MkdirTemp("", "haizhu-probe-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	key := "probe-" + exitNode.ID
	if _, err := m.Start(key, exitNode, relayNode, settings.DefaultCore, port, tmpDir, settings, policy); err != nil {
		return nil, err
	}
	defer m.Stop(key)

	return ProbeLocalProxyPort(ctx, port, policy, timeout)
}
