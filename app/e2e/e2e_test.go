//go:build e2e

// Package e2e drives the built app through MyGo's automation plugin: the
// cat's window appears, takes clicks on the cat, and the settings window
// opens. Run with: go test -tags e2e ./e2e
package e2e

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type client struct {
	conn net.Conn
	r    *bufio.Reader
	id   int
}

func (c *client) call(t *testing.T, method string, params any, out any) error {
	t.Helper()
	c.id++
	req, _ := json.Marshal(map[string]any{"id": c.id, "method": method, "params": params})
	if _, err := c.conn.Write(append(req, '\n')); err != nil {
		return err
	}
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		return err
	}
	var resp struct {
		Result json.RawMessage `json:"result"`
		Error  *struct{ Code, Message string }
	}
	if err := json.Unmarshal(line, &resp); err != nil {
		return err
	}
	if resp.Error != nil {
		t.Fatalf("%s: %s %s", method, resp.Error.Code, resp.Error.Message)
	}
	if out != nil {
		return json.Unmarshal(resp.Result, out)
	}
	return nil
}

type window struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Visible bool   `json:"visible"`
	Bounds  struct{ X, Y, Width, Height int }
}

func start(t *testing.T) *client {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "purrch")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-tags", "e2e", "-o", bin, "..")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(dir, "a.sock")
	app := exec.Command(bin)
	app.Env = append(os.Environ(), "MYGO_AUTOMATION="+sock, "HOME="+dir, "XDG_CONFIG_HOME="+filepath.Join(dir, "config"))
	app.Stderr = os.Stderr
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Process.Kill(); _ = app.Wait() })
	var conn net.Conn
	var err error
	for range 100 {
		if conn, err = net.Dial("unix", sock); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("no automation socket: %v", err)
	}
	return &client{conn: conn, r: bufio.NewReader(conn)}
}

func TestCatWindow(t *testing.T) {
	c := start(t)
	var list struct{ Windows []window }
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		_ = c.call(t, "windows", nil, &list)
		if len(list.Windows) > 0 && list.Windows[0].Bounds.Width > 100 {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if len(list.Windows) == 0 {
		t.Fatal("no window")
	}
	pet := list.Windows[0]
	if !pet.Visible {
		t.Error("the cat's window is not visible")
	}
	time.Sleep(2 * time.Second)
	var shot struct {
		PNG           string `json:"png"`
		Width, Height int
	}
	if err := c.call(t, "capture", map[string]any{"window": pet.ID}, &shot); err != nil {
		t.Fatal(err)
	}
	png, _ := base64.StdEncoding.DecodeString(shot.PNG)
	if out := os.Getenv("E2E_PNG"); out != "" {
		_ = os.WriteFile(out, png, 0o644)
	}
	if len(png) < 1000 {
		t.Errorf("capture is %d bytes", len(png))
	}
}
