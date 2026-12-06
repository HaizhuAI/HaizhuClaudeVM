package sshops

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net"
	"testing"
	"time"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
	"golang.org/x/crypto/ssh"
)

func TestParseSSHConfigWithProxyCommand(t *testing.T) {
	cfg := `
# Global wildcard should be ignored
Host *
    ServerAliveInterval 30

Host cf-sandbox
    HostName sandbox.example.com
    User root
    Port 22
    ProxyCommand cloudflared access ssh --hostname %h

Host us-vps
    HostName 203.0.113.42
    User ubuntu
    Port 2222
`
	hosts := ParseSSHConfig(cfg, false)
	if len(hosts) != 2 {
		t.Fatalf("expected 2 hosts, got %d: %+v", len(hosts), hosts)
	}
	if hosts[0].Name != "cf-sandbox" || hosts[0].ProxyCommand != "cloudflared access ssh --hostname %h" {
		t.Errorf("unexpected host 0: %+v", hosts[0])
	}
	if hosts[1].Host != "203.0.113.42" || hosts[1].Port != 2222 || hosts[1].Username != "ubuntu" {
		t.Errorf("unexpected host 1: %+v", hosts[1])
	}
}

func TestDialLoopbackSSHWithHostKeyPinning(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(signer.PublicKey().Marshal())
	fp := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])

	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "tester" && string(pass) == "s3cr3t" {
				return &ssh.Permissions{}, nil
			}
			return nil, ssh.ErrNoAuth
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, chans, reqs, err := ssh.NewServerConn(c, srvCfg)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				for newChan := range chans {
					if newChan.ChannelType() != "session" {
						_ = newChan.Reject(ssh.UnknownChannelType, "unsupported")
						continue
					}
					ch, chReqs, err := newChan.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer ch.Close()
						for req := range chReqs {
							if req.Type == "exec" {
								_ = req.Reply(true, nil)
								_, _ = ch.Write([]byte("pong-from-loopback-ssh\n"))
								_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
								return
							}
						}
					}()
				}
			}(nc)
		}
	}()

	tcpAddr := ln.Addr().(*net.TCPAddr)

	// Valid pinned fingerprint
	conn, err := Dial(context.Background(), store.SSHHost{
		Host:               "127.0.0.1",
		Port:               tcpAddr.Port,
		Username:           "tester",
		Password:           "s3cr3t",
		HostKeyFingerprint: fp,
	}, nil, nil, 5*time.Second)
	if err != nil {
		t.Fatalf("Dial with valid pinned key failed: %v", err)
	}
	defer conn.Close()

	res, err := conn.Run(context.Background(), "echo ping")
	if err != nil || res.ExitCode != 0 || res.Stdout != "pong-from-loopback-ssh\n" {
		t.Fatalf("unexpected Run result: res=%+v err=%v", res, err)
	}

	// Wrong fingerprint must be rejected
	_, err = Dial(context.Background(), store.SSHHost{
		Host:               "127.0.0.1",
		Port:               tcpAddr.Port,
		Username:           "tester",
		Password:           "s3cr3t",
		HostKeyFingerprint: "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}, nil, nil, 5*time.Second)
	if err == nil {
		t.Fatal("expected Dial to reject mismatched SSH host key fingerprint")
	}
}
