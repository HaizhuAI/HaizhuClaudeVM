package sshops

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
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
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"golang.org/x/crypto/ssh"
	xproxy "golang.org/x/net/proxy"
)

// ExecResult stores captured stdout, stderr, exit code, and elapsed duration.
type ExecResult struct {
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	ExitCode   int    `json:"exit_code"`
	DurationMs int64  `json:"duration_ms"`
}

// Connection wraps an active SSH client and any underlying jump/proxy-command resources.
type Connection struct {
	Client  *ssh.Client
	closers []func()
	Host    store.SSHHost
}

// Close cleanly tears down the SSH connection and any ProxyCommand subprocess or jump client.
func (c *Connection) Close() {
	if c == nil {
		return
	}
	if c.Client != nil {
		_ = c.Client.Close()
	}
	for i := len(c.closers) - 1; i >= 0; i-- {
		c.closers[i]()
	}
}

// Dial opens an authenticated SSH connection supporting direct TCP, ProxyCommand (e.g. cloudflared),
// JumpHost bastion chaining, and SOCKS5/HTTP proxy tunneling.
func Dial(ctx context.Context, host store.SSHHost, jumpHost *store.SSHHost, proxyNode *store.ProxyNode, timeout time.Duration) (*Connection, error) {
	if timeout <= 0 {
		timeout = 18 * time.Second
	}
	cfg, err := buildClientConfig(host, timeout)
	if err != nil {
		return nil, err
	}
	port := host.Port
	if port <= 0 {
		port = 22
	}
	targetAddr := net.JoinHostPort(host.Host, strconv.Itoa(port))

	// 1. ProxyCommand transport (supports Cloudflare Tunnel: cloudflared access ssh --hostname %h)
	if strings.TrimSpace(host.ProxyCommand) != "" {
		rawConn, cleanup, err := dialProxyCommand(host.ProxyCommand, host.Host, port, host.Username)
		if err != nil {
			return nil, fmt.Errorf("proxy command: %w", err)
		}
		sshConn, chans, reqs, err := newClientConnWithTimeout(ctx, rawConn, targetAddr, cfg, timeout)
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("ssh handshake over ProxyCommand: %w", err)
		}
		return &Connection{
			Client:  ssh.NewClient(sshConn, chans, reqs),
			closers: []func(){cleanup},
			Host:    host,
		}, nil
	}

	// 2. Bastion JumpHost
	if jumpHost != nil && jumpHost.Host != "" {
		jumpConn, err := Dial(ctx, *jumpHost, nil, proxyNode, timeout)
		if err != nil {
			return nil, fmt.Errorf("dial jump host %s: %w", jumpHost.Name, err)
		}
		rawConn, err := jumpConn.Client.Dial("tcp", targetAddr)
		if err != nil {
			jumpConn.Close()
			return nil, fmt.Errorf("jump dial %s: %w", targetAddr, err)
		}
		sshConn, chans, reqs, err := newClientConnWithTimeout(ctx, rawConn, targetAddr, cfg, timeout)
		if err != nil {
			_ = rawConn.Close()
			jumpConn.Close()
			return nil, fmt.Errorf("ssh handshake via jump host: %w", err)
		}
		return &Connection{
			Client:  ssh.NewClient(sshConn, chans, reqs),
			closers: []func(){jumpConn.Close},
			Host:    host,
		}, nil
	}

	// 3. Dial via SOCKS5 / HTTP CONNECT proxy node
	if host.ConnectViaProxy && proxyNode != nil && (proxyNode.Protocol == "socks5" || proxyNode.Protocol == "http") {
		rawConn, err := dialViaProxy(ctx, *proxyNode, targetAddr, timeout)
		if err != nil {
			return nil, fmt.Errorf("dial via proxy %s: %w", proxyNode.Name, err)
		}
		sshConn, chans, reqs, err := newClientConnWithTimeout(ctx, rawConn, targetAddr, cfg, timeout)
		if err != nil {
			_ = rawConn.Close()
			return nil, fmt.Errorf("ssh handshake via proxy: %w", err)
		}
		return &Connection{
			Client: ssh.NewClient(sshConn, chans, reqs),
			Host:   host,
		}, nil
	}

	// 4. Direct TCP
	dialer := &net.Dialer{Timeout: timeout}
	rawConn, err := dialer.DialContext(ctx, "tcp", targetAddr)
	if err != nil {
		return nil, fmt.Errorf("tcp dial %s: %w", targetAddr, err)
	}
	sshConn, chans, reqs, err := newClientConnWithTimeout(ctx, rawConn, targetAddr, cfg, timeout)
	if err != nil {
		_ = rawConn.Close()
		return nil, fmt.Errorf("ssh handshake %s: %w", targetAddr, err)
	}
	return &Connection{
		Client: ssh.NewClient(sshConn, chans, reqs),
		Host:   host,
	}, nil
}

func newClientConnWithTimeout(ctx context.Context, conn net.Conn, addr string, cfg *ssh.ClientConfig, timeout time.Duration) (ssh.Conn, <-chan ssh.NewChannel, <-chan *ssh.Request, error) {
	deadline := time.Now().Add(timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	c, ch, req, err := ssh.NewClientConn(conn, addr, cfg)
	_ = conn.SetDeadline(time.Time{})
	return c, ch, req, err
}

func buildClientConfig(host store.SSHHost, timeout time.Duration) (*ssh.ClientConfig, error) {
	var methods []ssh.AuthMethod
	if strings.TrimSpace(host.PrivateKey) != "" {
		var signer ssh.Signer
		var err error
		if host.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(host.PrivateKey), []byte(host.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(host.PrivateKey))
		}
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		methods = append(methods, ssh.PublicKeys(signer))
	}
	if host.Password != "" {
		pwd := host.Password
		methods = append(methods,
			ssh.Password(pwd),
			ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				ans := make([]string, len(questions))
				for i := range questions {
					ans[i] = pwd
				}
				return ans, nil
			}),
		)
	}
	if len(methods) == 0 {
		return nil, errors.New("SSH host missing password or private key")
	}

	expectedFP := strings.TrimSpace(host.HostKeyFingerprint)
	hostKeyCB := ssh.InsecureIgnoreHostKey()
	if expectedFP != "" {
		hostKeyCB = func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			sum := sha256.Sum256(key.Marshal())
			actual := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
			if !strings.EqualFold(strings.TrimSpace(actual), strings.TrimRight(expectedFP, "=")) {
				return fmt.Errorf("SSH host key mismatch: got %s, expected %s", actual, expectedFP)
			}
			return nil
		}
	}

	user := host.Username
	if user == "" {
		user = "root"
	}
	return &ssh.ClientConfig{
		User:            user,
		Auth:            methods,
		HostKeyCallback: hostKeyCB,
		Timeout:         timeout,
	}, nil
}

// Run executes a remote shell command with context cancellation.
func (c *Connection) Run(ctx context.Context, command string) (ExecResult, error) {
	start := time.Now()
	sess, err := c.Client.NewSession()
	if err != nil {
		return ExecResult{}, fmt.Errorf("new ssh session: %w", err)
	}
	defer sess.Close()

	var stdout, stderr bytes.Buffer
	sess.Stdout = &stdout
	sess.Stderr = &stderr

	done := make(chan error, 1)
	go func() {
		done <- sess.Run(command)
	}()

	select {
	case <-ctx.Done():
		_ = sess.Signal(ssh.SIGKILL)
		_ = sess.Close()
		return ExecResult{
			Stdout:     stdout.String(),
			Stderr:     stderr.String(),
			ExitCode:   -1,
			DurationMs: time.Since(start).Milliseconds(),
		}, ctx.Err()
	case err := <-done:
		code := 0
		if err != nil {
			var exitErr *ssh.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitStatus()
			} else {
				code = -1
			}
		}
		return ExecResult{
			Stdout:     stdout.String(),
			Stderr:     stderr.String(),
			ExitCode:   code,
			DurationMs: time.Since(start).Milliseconds(),
		}, err
	}
}

// RunSudoScript executes a multi-line bash script with elevated privileges when needed.
// Supports root direct, passwordless sudo, or password-piped sudo -S (without putting password on CLI args).
func (c *Connection) RunSudoScript(ctx context.Context, script string) (ExecResult, error) {
	b64 := base64.StdEncoding.EncodeToString([]byte(script))
	mode := c.Host.SudoMode
	if mode == "" {
		mode = "auto"
	}
	if mode == "root" || strings.EqualFold(c.Host.Username, "root") {
		return c.Run(ctx, fmt.Sprintf("echo '%s' | base64 -d | bash -s", b64))
	}
	if mode == "nopass" || c.Host.Password == "" {
		return c.Run(ctx, fmt.Sprintf("echo '%s' | base64 -d | sudo -n bash -s", b64))
	}

	// auto / password mode: try root/nopass first, fall back to sudo -S reading password from stdin
	start := time.Now()
	sess, err := c.Client.NewSession()
	if err != nil {
		return ExecResult{}, err
	}
	defer sess.Close()

	var stdout, stderr bytes.Buffer
	sess.Stdout = &stdout
	sess.Stderr = &stderr
	tmpScript := fmt.Sprintf("/tmp/.haizhu-run-%d.sh", time.Now().UnixNano())
	cmd := fmt.Sprintf("trap 'rm -f %s' EXIT; echo '%s' | base64 -d > %s && chmod 0700 %s && ( [ \"$(id -u)\" -eq 0 ] && bash %s || sudo -S -p '' bash %s )",
		tmpScript, b64, tmpScript, tmpScript, tmpScript, tmpScript)
	sess.Stdin = strings.NewReader(c.Host.Password + "\n")

	done := make(chan error, 1)
	go func() {
		done <- sess.Run(cmd)
	}()
	select {
	case <-ctx.Done():
		_ = sess.Close()
		return ExecResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: -1, DurationMs: time.Since(start).Milliseconds()}, ctx.Err()
	case err := <-done:
		code := 0
		if err != nil {
			var exitErr *ssh.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitStatus()
			} else {
				code = -1
			}
		}
		return ExecResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: code, DurationMs: time.Since(start).Milliseconds()}, err
	}
}

// WriteFile writes content atomically to remotePath using base64 encoding.
func (c *Connection) WriteFile(ctx context.Context, remotePath, content, chmod string, useSudo bool) error {
	if chmod == "" {
		chmod = "0644"
	}
	b64 := base64.StdEncoding.EncodeToString([]byte(content))
	script := fmt.Sprintf("set -euo pipefail\nmkdir -p \"$(dirname %q)\"\necho '%s' | base64 -d > %q.tmp\nchmod %s %q.tmp\nmv %q.tmp %q\n",
		remotePath, b64, remotePath, chmod, remotePath, remotePath, remotePath)
	var err error
	if useSudo {
		_, err = c.RunSudoScript(ctx, script)
	} else {
		_, err = c.Run(ctx, script)
	}
	return err
}

// ---------- ProxyCommand stdio net.Conn adapter ----------

type stdioConn struct {
	r io.ReadCloser
	w io.WriteCloser
}

func (s *stdioConn) Read(p []byte) (int, error)         { return s.r.Read(p) }
func (s *stdioConn) Write(p []byte) (int, error)        { return s.w.Write(p) }
func (s *stdioConn) Close() error                       { _ = s.w.Close(); return s.r.Close() }
func (s *stdioConn) LocalAddr() net.Addr                { return dummyAddr("stdio-local") }
func (s *stdioConn) RemoteAddr() net.Addr               { return dummyAddr("stdio-remote") }
func (s *stdioConn) SetDeadline(t time.Time) error      { return nil }
func (s *stdioConn) SetReadDeadline(t time.Time) error  { return nil }
func (s *stdioConn) SetWriteDeadline(t time.Time) error { return nil }

type dummyAddr string

func (d dummyAddr) Network() string { return "stdio" }
func (d dummyAddr) String() string  { return string(d) }

func dialProxyCommand(template, host string, port int, user string) (net.Conn, func(), error) {
	expanded := strings.ReplaceAll(template, "%h", host)
	expanded = strings.ReplaceAll(expanded, "%n", host)
	expanded = strings.ReplaceAll(expanded, "%p", strconv.Itoa(port))
	expanded = strings.ReplaceAll(expanded, "%r", user)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd.exe", "/C", expanded)
	} else {
		cmd = exec.Command("sh", "-c", expanded)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("start ProxyCommand %q: %w", expanded, err)
	}
	cleanup := func() {
		_ = stdin.Close()
		_ = stdout.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}
	return &stdioConn{r: stdout, w: stdin}, cleanup, nil
}

func dialViaProxy(ctx context.Context, node store.ProxyNode, targetAddr string, timeout time.Duration) (net.Conn, error) {
	proxyAddr := net.JoinHostPort(node.Server, strconv.Itoa(node.Port))
	switch node.Protocol {
	case "socks5":
		var auth *xproxy.Auth
		if node.Username != "" || node.Password != "" {
			auth = &xproxy.Auth{User: node.Username, Password: node.Password}
		}
		d, err := xproxy.SOCKS5("tcp", proxyAddr, auth, &net.Dialer{Timeout: timeout})
		if err != nil {
			return nil, err
		}
		if cd, ok := d.(xproxy.ContextDialer); ok {
			return cd.DialContext(ctx, "tcp", targetAddr)
		}
		return d.Dial("tcp", targetAddr)
	case "http":
		conn, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, "tcp", proxyAddr)
		if err != nil {
			return nil, err
		}
		req := &http.Request{
			Method: http.MethodConnect,
			URL:    &url.URL{Opaque: targetAddr},
			Host:   targetAddr,
			Header: make(http.Header),
		}
		if node.Username != "" || node.Password != "" {
			cred := base64.StdEncoding.EncodeToString([]byte(node.Username + ":" + node.Password))
			req.Header.Set("Proxy-Authorization", "Basic "+cred)
		}
		if err := req.Write(conn); err != nil {
			_ = conn.Close()
			return nil, err
		}
		resp, err := http.ReadResponse(bufio.NewReader(conn), req)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			_ = conn.Close()
			return nil, fmt.Errorf("HTTP CONNECT rejected: %s", resp.Status)
		}
		return conn, nil
	default:
		return nil, fmt.Errorf("unsupported proxy protocol %q for SSH dial", node.Protocol)
	}
}

// ParseSSHConfig parses standard OpenSSH config text (e.g. ~/.ssh/config) into SSHHost records.
// If readIdentityFiles is true, local IdentityFile paths are expanded and loaded if readable.
func ParseSSHConfig(text string, readIdentityFiles bool) []store.SSHHost {
	var hosts []store.SSHHost
	var cur *store.SSHHost
	home, _ := os.UserHomeDir()

	flush := func() {
		if cur != nil && cur.Host != "" && !strings.ContainsAny(cur.Name, "*?") {
			if cur.Port <= 0 {
				cur.Port = 22
			}
			if cur.Username == "" {
				cur.Username = "root"
			}
			if cur.AuthType == "" {
				if cur.PrivateKey != "" {
					cur.AuthType = "key"
				} else {
					cur.AuthType = "password"
				}
			}
			cur.Status = "untested"
			hosts = append(hosts, *cur)
		}
	}

	for _, rawLine := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.ToLower(fields[0])
		val := strings.TrimSpace(line[len(fields[0]):])
		val = strings.TrimPrefix(val, "=")
		val = strings.TrimSpace(val)

		switch key {
		case "host":
			flush()
			alias := fields[1]
			cur = &store.SSHHost{
				Name:     alias,
				Host:     alias,
				Port:     22,
				Username: "root",
				SudoMode: "auto",
			}
		case "hostname":
			if cur != nil {
				cur.Host = val
			}
		case "user":
			if cur != nil {
				cur.Username = val
			}
		case "port":
			if cur != nil {
				if p, err := strconv.Atoi(val); err == nil && p > 0 {
					cur.Port = p
				}
			}
		case "proxycommand":
			if cur != nil && !strings.EqualFold(val, "none") {
				cur.ProxyCommand = val
			}
		case "identityfile":
			if cur != nil && readIdentityFiles {
				p := strings.Trim(val, `"`)
				if strings.HasPrefix(p, "~/") && home != "" {
					p = filepath.Join(home, p[2:])
				}
				if rawKey, err := os.ReadFile(p); err == nil {
					cur.PrivateKey = string(rawKey)
					cur.AuthType = "key"
				}
			}
		}
	}
	flush()
	return hosts
}
