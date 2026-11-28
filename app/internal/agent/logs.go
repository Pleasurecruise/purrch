package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Session logs are read for their shape only: the line's type, whether a
// tool was called, and the stop reason. Message text is never decoded.

func claudeState(line []byte) (Event, bool) {
	var l claudeLine
	if json.Unmarshal(line, &l) != nil {
		return Event{}, false
	}
	e := Event{Agent: "claude", Session: l.SessionID, Name: "log:" + l.Type}
	switch l.Type {
	case "user":
		for _, c := range l.Message.Content {
			if c.Type == "tool_result" {
				e.State = StateWorking
				return e, true
			}
		}
		e.State = StateThinking
		return e, true
	case "assistant":
		for _, c := range l.Message.Content {
			if c.Type == "tool_use" {
				e.State = StateWorking
				return e, true
			}
		}
		if l.Message.StopReason == "end_turn" {
			e.State = StateComplete
			return e, true
		}
	}
	return Event{}, false
}

func codexState(line []byte, session string) (Event, bool) {
	var l codexLine
	if json.Unmarshal(line, &l) != nil {
		return Event{}, false
	}
	e := Event{Agent: "codex", Session: session, Name: "log:" + l.Payload.Type}
	switch l.Payload.Type {
	case "task_started", "user_message":
		e.State = StateThinking
	case "function_call", "custom_tool_call", "exec_command_begin":
		e.State = StateWorking
	case "task_complete":
		e.State = StateComplete
	default:
		return Event{}, false
	}
	return e, true
}

// LogWatcher follows the session logs of the agents that are on, reading
// lines added since it started.
type LogWatcher struct {
	Home    string
	Enabled func(agent string) bool
	Emit    func(Event)
	Every   time.Duration
	offsets map[string]int64
	started time.Time
}

// Run polls until ctx is done.
func (w *LogWatcher) Run(ctx context.Context) {
	w.offsets = map[string]int64{}
	w.started = time.Now()
	every := w.Every
	if every == 0 {
		every = time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		w.Poll()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Poll reads what was appended to recent logs.
func (w *LogWatcher) Poll() {
	if w.offsets == nil {
		w.offsets = map[string]int64{}
	}
	if w.Enabled("claude") {
		files, _ := filepath.Glob(filepath.Join(w.Home, ".claude", "projects", "*", "*.jsonl"))
		for _, f := range files {
			w.follow(f, claudeState)
		}
	}
	if w.Enabled("codex") {
		day := time.Now()
		var files []string
		for _, d := range []time.Time{day, day.AddDate(0, 0, -1)} {
			dir := filepath.Join(w.Home, ".codex", "sessions", d.Format("2006"), d.Format("01"), d.Format("02"))
			found, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
			files = append(files, found...)
		}
		for _, f := range files {
			session := strings.TrimSuffix(filepath.Base(f), ".jsonl")
			w.follow(f, func(line []byte) (Event, bool) { return codexState(line, session) })
		}
	}
}

func (w *LogWatcher) follow(path string, parse func([]byte) (Event, bool)) {
	info, err := os.Stat(path)
	if err != nil || time.Since(info.ModTime()) > 10*time.Minute {
		return
	}
	off, seen := w.offsets[path]
	if !seen {
		off = info.Size()
		if !w.started.IsZero() && info.ModTime().After(w.started) && info.Size() < 64<<10 {
			off = 0
		}
		w.offsets[path] = off
		if off == info.Size() {
			return
		}
	}
	if info.Size() < off {
		off = 0
	}
	if info.Size() == off {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return
	}
	r := bufio.NewReaderSize(f, 64<<10)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			break
		}
		off += int64(len(line))
		if e, ok := parse(line); ok {
			w.Emit(e)
		}
	}
	w.offsets[path] = off
}
