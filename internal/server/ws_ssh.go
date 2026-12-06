package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		return strings.HasPrefix(origin, "http://127.0.0.1") ||
			strings.HasPrefix(origin, "http://localhost") ||
			strings.HasPrefix(origin, "http://[::1]")
	},
}

type wsControlMsg struct {
	Type string `json:"type"` // input | resize | ping
	Data string `json:"data,omitempty"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

func (s *Server) handleSSHWebSocket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ws, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	var writeMu sync.Mutex
	sendText := func(msg string) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = ws.WriteMessage(websocket.TextMessage, []byte(msg))
	}

	host, err := s.store.GetSSHHost(id, false)
	if err != nil {
		sendText("\r\n\x1b[31m[HaizhuClaudeVM] SSH host not found.\x1b[0m\r\n")
		return
	}

	sendText(fmt.Sprintf("\x1b[38;5;209m[HaizhuClaudeVM]\x1b[0m Connecting to %s@%s:%d ...\r\n", host.Username, host.Host, host.Port))
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	conn, err := s.dialSSH(ctx, host)
	cancel()
	if err != nil {
		sendText(fmt.Sprintf("\r\n\x1b[31m[Connection Failed]\x1b[0m %s\r\n", err.Error()))
		return
	}
	defer conn.Close()

	sess, err := conn.Client.NewSession()
	if err != nil {
		sendText(fmt.Sprintf("\r\n\x1b[31m[Session Error]\x1b[0m %s\r\n", err.Error()))
		return
	}
	defer sess.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sess.RequestPty("xterm-256color", 32, 110, modes); err != nil {
		sendText(fmt.Sprintf("\r\n\x1b[31m[PTY Error]\x1b[0m %s\r\n", err.Error()))
		return
	}

	stdin, err := sess.StdinPipe()
	if err != nil {
		return
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		return
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		return
	}

	if err := sess.Shell(); err != nil {
		sendText(fmt.Sprintf("\r\n\x1b[31m[Shell Error]\x1b[0m %s\r\n", err.Error()))
		return
	}

	s.store.AddActivity("info", "ssh", "打开 Web SSH 终端", fmt.Sprintf("%s (%s@%s)", host.Name, host.Username, host.Host), host.ID)

	done := make(chan struct{})
	pump := func(rd io.Reader) {
		buf := make([]byte, 4096)
		for {
			n, rErr := rd.Read(buf)
			if n > 0 {
				writeMu.Lock()
				_ = ws.WriteMessage(websocket.TextMessage, buf[:n])
				writeMu.Unlock()
			}
			if rErr != nil {
				return
			}
		}
	}
	go func() {
		pump(stdout)
		close(done)
	}()
	go pump(stderr)

	go func() {
		<-done
		sendText("\r\n\x1b[33m[HaizhuClaudeVM] Session closed.\x1b[0m\r\n")
		_ = ws.Close()
	}()

	for {
		mt, payload, rErr := ws.ReadMessage()
		if rErr != nil {
			break
		}
		if mt == websocket.TextMessage && len(payload) > 0 && payload[0] == '{' {
			var ctrl wsControlMsg
			if json.Unmarshal(payload, &ctrl) == nil && ctrl.Type != "" {
				switch ctrl.Type {
				case "resize":
					if ctrl.Cols > 0 && ctrl.Rows > 0 {
						_ = sess.WindowChange(ctrl.Rows, ctrl.Cols)
					}
					continue
				case "input":
					_, _ = stdin.Write([]byte(ctrl.Data))
					continue
				case "ping":
					continue
				}
			}
		}
		if _, wErr := stdin.Write(payload); wErr != nil {
			break
		}
	}
}
