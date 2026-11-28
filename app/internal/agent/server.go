package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Agents are the agents Purrch knows.
var Agents = []string{"claude", "codex"}

// HookPath is the URL path of the hook endpoint. It is also the marker by
// which Purrch finds its own entries in agent config files.
const HookPath = "/purrch/v1/hook"

// Ports: the fixed port, then the fallback range.
const (
	BasePort  = 47821
	PortRange = 10
	MaxBody   = 64 << 10
)

// MapHook maps a hook event to a state (docs/BEHAVIORS.md).
// ok is false for events that change nothing, such as a notification that
// the agent waits for input.
func MapHook(event, notificationType string) (State, bool) {
	switch event {
	case "SessionStart", "SessionEnd":
		return StateIdle, true
	case "UserPromptSubmit":
		return StateThinking, true
	case "PreToolUse", "PostToolUse":
		return StateWorking, true
	case "Notification":
		if notificationType == "idle_prompt" {
			return "", false
		}
		return StateNotification, true
	case "PermissionRequest", "Elicitation":
		return StateNotification, true
	case "PostToolUseFailure", "StopFailure":
		return StateError, true
	case "Stop":
		return StateComplete, true
	}
	return "", false
}

// Server receives hook calls on 127.0.0.1.
type Server struct {
	srv  *http.Server
	ln   net.Listener
	emit func(Event)
	mu   sync.Mutex
}

// Listen binds the first free port of the range on 127.0.0.1.
func Listen(emit func(Event)) (*Server, error) {
	var lastErr error
	for p := BasePort; p < BasePort+PortRange; p++ {
		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err != nil {
			lastErr = err
			continue
		}
		s := &Server{ln: ln, emit: emit}
		s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second}
		return s, nil
	}
	return nil, fmt.Errorf("agent: no free port in %d-%d: %w", BasePort, BasePort+PortRange-1, lastErr)
}

// Port is the port the server listens on.
func (s *Server) Port() int { return s.ln.Addr().(*net.TCPAddr).Port }

// Serve answers hooks until ctx is done.
func (s *Server) Serve(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = s.srv.Shutdown(shut)
	}()
	err := s.srv.Serve(s.ln)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// ServeHTTP handles POST /purrch/v1/hook?agent=claude.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !loopback(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.URL.Path != HookPath || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	agent := r.URL.Query().Get("agent")
	if !known(agent) {
		http.Error(w, "unknown agent", http.StatusBadRequest)
		return
	}
	var p hookPayload
	body := http.MaxBytesReader(w, r.Body, MaxBody)
	if err := json.NewDecoder(body).Decode(&p); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "bad payload", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	state, ok := MapHook(p.HookEventName, p.NotificationType)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.emit(Event{Agent: agent, Session: p.SessionID, Name: p.HookEventName, State: state})
}

func known(agent string) bool {
	for _, a := range Agents {
		if a == agent {
			return true
		}
	}
	return false
}

func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// Dedupe drops an event that repeats the same agent, session and state
// within a window: hooks and session logs both report most changes.
type Dedupe struct {
	Window time.Duration
	last   map[[3]string]time.Time
}

// Keep reports whether e is new at now.
func (d *Dedupe) Keep(e Event, now time.Time) bool {
	if d.last == nil {
		d.last = map[[3]string]time.Time{}
	}
	k := [3]string{e.Agent, e.Session, string(e.State)}
	if t, ok := d.last[k]; ok && now.Sub(t) < d.Window {
		return false
	}
	d.last[k] = now
	for key, t := range d.last {
		if now.Sub(t) > time.Minute {
			delete(d.last, key)
		}
	}
	return true
}
