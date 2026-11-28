package agent

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/store"
)

func TestHookEvents(t *testing.T) {
	cases := map[string]State{
		"SessionStart": StateIdle, "SessionEnd": StateIdle, "UserPromptSubmit": StateThinking,
		"PreToolUse": StateWorking, "PostToolUse": StateWorking, "PermissionRequest": StateNotification,
		"Notification": StateNotification, "Elicitation": StateNotification,
		"PostToolUseFailure": StateError, "StopFailure": StateError, "Stop": StateComplete,
	}
	for ev, want := range cases {
		if got, ok := MapHook(ev, ""); !ok || got != want {
			t.Errorf("%s = %v %v, want %v", ev, got, ok, want)
		}
	}
	if _, ok := MapHook("Notification", "idle_prompt"); ok {
		t.Error("waiting-for-input notification not ignored")
	}
	if _, ok := MapHook("Unknown", ""); ok {
		t.Error("unknown event mapped")
	}
}

func post(t *testing.T, s *Server, agent, fixture, remote string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "hooks", fixture))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, HookPath+"?agent="+agent+"&v=1", bytes.NewReader(body))
	r.RemoteAddr = remote
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestHookServer(t *testing.T) {
	var got []Event
	s := &Server{emit: func(e Event) { got = append(got, e) }}
	for _, c := range []struct {
		agent, fixture string
		want           State
	}{
		{"claude", "claude-user-prompt-submit.json", StateThinking},
		{"claude", "claude-pre-tool-use.json", StateWorking},
		{"claude", "claude-stop.json", StateComplete},
		{"claude", "claude-notification-permission.json", StateNotification},
		{"codex", "codex-stop.json", StateComplete},
	} {
		got = nil
		if w := post(t, s, c.agent, c.fixture, "127.0.0.1:5555"); w.Code != http.StatusNoContent {
			t.Fatalf("%s: status %d", c.fixture, w.Code)
		}
		if len(got) != 1 || got[0].State != c.want || got[0].Agent != c.agent {
			t.Errorf("%s: events %+v", c.fixture, got)
		}
		for _, e := range got {
			if strings.Contains(e.Session+e.Name+e.Agent, "SECRET") {
				t.Errorf("conversation content reached an event: %+v", e)
			}
		}
	}
	got = nil
	post(t, s, "claude", "claude-notification-idle.json", "127.0.0.1:5555")
	if len(got) != 0 {
		t.Error("idle notification emitted")
	}
	if w := post(t, s, "claude", "claude-stop.json", "192.168.1.9:5555"); w.Code != http.StatusForbidden {
		t.Errorf("remote request answered %d", w.Code)
	}
	big := httptest.NewRequest(http.MethodPost, HookPath+"?agent=claude", bytes.NewReader(bytes.Repeat([]byte(" "), MaxBody+1)))
	big.RemoteAddr = "127.0.0.1:1"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, big)
	if w.Code != http.StatusRequestEntityTooLarge && w.Code != http.StatusBadRequest {
		t.Errorf("oversized body answered %d", w.Code)
	}
}

func TestLoopbackOnly(t *testing.T) {
	s, err := Listen(func(Event) {})
	if err != nil {
		t.Skip(err)
	}
	defer s.ln.Close()
	if !strings.HasPrefix(s.ln.Addr().String(), "127.0.0.1:") {
		t.Errorf("listening on %s", s.ln.Addr())
	}
}

func TestLogWatching(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".claude", "projects", "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "s1.jsonl")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var got []Event
	w := &LogWatcher{Home: home, Enabled: func(a string) bool { return a == "claude" }, Emit: func(e Event) { got = append(got, e) }}
	w.Poll()
	lines := []string{
		`{"type":"user","sessionId":"s1","message":{"role":"user","content":"SECRET question"}}`,
		`{"type":"assistant","sessionId":"s1","message":{"stop_reason":"tool_use","content":[{"type":"text","text":"SECRET"},{"type":"tool_use","name":"Bash"}]}}`,
		`{"type":"user","sessionId":"s1","message":{"content":[{"type":"tool_result","content":"SECRET output"}]}}`,
		`{"type":"assistant","sessionId":"s1","message":{"stop_reason":"end_turn","content":[{"type":"text","text":"SECRET answer"}]}}`,
	}
	want := []State{StateThinking, StateWorking, StateWorking, StateComplete}
	f, _ := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0o600)
	defer f.Close()
	for i, l := range lines {
		_, _ = f.WriteString(l + "\n")
		w.Poll()
		if len(got) != i+1 || got[i].State != want[i] {
			t.Fatalf("after line %d: %+v", i, got)
		}
	}
	_, _ = f.WriteString(`{"type":"assistant","sessionId":"s1"`)
	w.Poll()
	if len(got) != 4 {
		t.Error("half a line was read")
	}
	for _, e := range got {
		if strings.Contains(e.Name+e.Session, "SECRET") {
			t.Errorf("message text in an event: %+v", e)
		}
	}
	if _, ok := codexState([]byte(`{"type":"event_msg","payload":{"type":"task_complete","last_agent_message":"SECRET"}}`), "x"); !ok {
		t.Error("codex task_complete not mapped")
	}
}

const userSettings = `{
    "model": "opus",
    "hooks": {
        "Stop": [
            {
                "matcher": "",
                "hooks": [ { "type": "command", "command": "my-own-hook && echo <done>" } ]
            }
        ]
    },
    "theme": "dark"
}
`

func TestHookRoundTrip(t *testing.T) {
	home := t.TempDir()
	cf := ConfigFiles(home)[0]
	_ = os.MkdirAll(filepath.Dir(cf.Path), 0o700)
	if err := os.WriteFile(cf.Path, []byte(userSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(cf, 47821); err != nil {
		t.Fatal(err)
	}
	installed, _ := os.ReadFile(cf.Path)
	if !bytes.Contains(installed, []byte(HookPath)) || !bytes.Contains(installed, []byte("my-own-hook && echo <done>")) {
		t.Fatalf("install result:\n%s", installed)
	}
	if strings.Index(string(installed), `"model"`) > strings.Index(string(installed), `"theme"`) {
		t.Error("key order changed")
	}
	if _, err := os.Stat(cf.Path + ".purrch-backup"); err != nil {
		t.Error("no backup")
	}
	if err := Remove(cf.Path); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(cf.Path)
	if string(after) != userSettings {
		t.Errorf("remove did not give back the file:\n%s", after)
	}
	if info, _ := os.Stat(cf.Path); runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
		t.Errorf("mode changed to %v", info.Mode().Perm())
	}
}

func TestReconcile(t *testing.T) {
	home := t.TempDir()
	cf := ConfigFiles(home)[0]
	old := `{"hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"curl http://127.0.0.1:47822/purrch/v1/hook?agent=claude"}]},` +
		`{"matcher":"","hooks":[{"type":"command","command":"curl http://127.0.0.1:47822/purrch/v1/hook?agent=claude"}]}]}}`
	_ = os.MkdirAll(filepath.Dir(cf.Path), 0o700)
	_ = os.WriteFile(cf.Path, []byte(old), 0o600)
	records, errs := Reconcile(home, map[string]bool{"claude": true}, 47821)
	if len(errs) > 0 || len(records) != 1 {
		t.Fatalf("records %v errors %v", records, errs)
	}
	data, _ := os.ReadFile(cf.Path)
	if n := strings.Count(string(data), HookPath); n != len(cf.Events) {
		t.Errorf("%d entries after reconcile, want one per event (%d)", n, len(cf.Events))
	}
	if strings.Contains(string(data), "47822") {
		t.Error("older entry kept")
	}
	if _, errs := Reconcile(home, map[string]bool{}, 47821); len(errs) > 0 {
		t.Fatal(errs)
	}
	data, _ = os.ReadFile(cf.Path)
	if strings.Contains(string(data), HookPath) || strings.Contains(string(data), `"hooks"`) {
		t.Errorf("left over:\n%s", data)
	}
}

func TestUnparsableConfig(t *testing.T) {
	home := t.TempDir()
	cf := ConfigFiles(home)[0]
	_ = os.MkdirAll(filepath.Dir(cf.Path), 0o700)
	_ = os.WriteFile(cf.Path, []byte("{ not json"), 0o600)
	if _, err := Install(cf, 47821); !errors.Is(err, ErrUnparsable) {
		t.Errorf("install: %v", err)
	}
	data, _ := os.ReadFile(cf.Path)
	if string(data) != "{ not json" {
		t.Error("file changed")
	}
}

func TestHookRemoval(t *testing.T) {
	home := t.TempDir()
	for _, cf := range ConfigFiles(home) {
		if _, err := Install(cf, 47821); err != nil {
			t.Fatal(err)
		}
	}
	extra := filepath.Join(home, "elsewhere.json")
	cf := ConfigFile{Agent: "claude", Path: extra, Events: []string{"Stop"}}
	if _, err := Install(cf, 47821); err != nil {
		t.Fatal(err)
	}
	if errs := RemoveAll(home, []store.HookRecord{{File: extra}}); len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, p := range []string{ConfigFiles(home)[0].Path, ConfigFiles(home)[1].Path, extra} {
		data, _ := os.ReadFile(p)
		if strings.Contains(string(data), HookPath) {
			t.Errorf("%s still has hooks", p)
		}
	}
}

func TestHookCommandOffline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hook command is POSIX shell")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("no curl")
	}
	cmd := exec.Command("sh", "-c", HookCommand("claude", 1))
	cmd.Stdin = strings.NewReader(`{"hook_event_name":"Stop"}`)
	start := time.Now()
	if err := cmd.Run(); err != nil {
		t.Errorf("hook command failed: %v", err)
	}
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Errorf("hook command took %v", d)
	}
}

func TestDedupe(t *testing.T) {
	d := Dedupe{Window: 2 * time.Second}
	now := time.Now()
	e := Event{Agent: "claude", Session: "s", State: StateComplete}
	if !d.Keep(e, now) || d.Keep(e, now.Add(time.Second)) || !d.Keep(e, now.Add(3*time.Second)) {
		t.Error("dedupe window")
	}
}
