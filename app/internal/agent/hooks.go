package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Pleasurecruise/purrch/app/internal/store"
)

// MarkerVersion is the version of the hook entries Purrch writes. Entries
// of older versions are rewritten on start.
const MarkerVersion = 1

// ConfigFiles returns where each agent keeps its hooks, under home.
func ConfigFiles(home string) []ConfigFile {
	return []ConfigFile{
		{Agent: "claude", Path: filepath.Join(home, ".claude", "settings.json"), Events: []string{
			"SessionStart", "SessionEnd", "UserPromptSubmit", "PreToolUse", "PostToolUse",
			"PostToolUseFailure", "PermissionRequest", "Notification", "Stop",
		}},
		{Agent: "codex", Path: filepath.Join(home, ".codex", "hooks.json"), Events: []string{
			"SessionStart", "UserPromptSubmit", "PreToolUse", "PostToolUse", "PermissionRequest", "Stop",
		}},
	}
}

// HookCommand is the command an agent runs: one quick, silent curl that
// succeeds whether or not Purrch is running.
func HookCommand(agent string, port int) string {
	return fmt.Sprintf("curl -s --max-time 1 -X POST -H 'Content-Type: application/json' --data-binary @- "+
		"'http://127.0.0.1:%d%s?agent=%s&v=%d' >/dev/null 2>&1 || true", port, HookPath, agent, MarkerVersion)
}

// ErrUnparsable means a config file isn't JSON Purrch can edit; it is left
// alone and the user is told.
var ErrUnparsable = errors.New("agent config file can't be parsed")

type object struct {
	keys   []string
	values map[string]json.RawMessage
}

func parseObject(data []byte) (*object, error) {
	o := &object{values: map[string]json.RawMessage{}}
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("not an object")
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		if _, dup := o.values[key]; !dup {
			o.keys = append(o.keys, key)
		}
		o.values[key] = v
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return o, nil
}

func (o *object) set(key string, v json.RawMessage) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = v
}

func (o *object) del(key string) {
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			return
		}
	}
}

// MarshalJSON writes the keys in order.
func (o *object) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(marshal(k))
		b.WriteByte(':')
		b.Write(o.values[k])
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Not json.Marshal: it would escape & and > in the user's own hook commands.
func marshal(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

func isOurs(group json.RawMessage) bool { return bytes.Contains(group, []byte(HookPath)) }

func ourGroup(agent string, port int) json.RawMessage {
	return marshal(hookGroup{Hooks: []hookEntry{{Command: HookCommand(agent, port), Timeout: 2, Type: "command"}}})
}

func edit(path string, change func(hooks *object) bool) (bool, error) {
	data, err := os.ReadFile(path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return false, err
	}
	if missing || len(bytes.TrimSpace(data)) == 0 {
		data = []byte("{}")
	}
	root, err := parseObject(data)
	if err != nil {
		return false, fmt.Errorf("%w: %s: %w", ErrUnparsable, path, err)
	}
	hooks := &object{values: map[string]json.RawMessage{}}
	if raw, ok := root.values["hooks"]; ok {
		if hooks, err = parseObject(raw); err != nil {
			return false, fmt.Errorf("%w: %s: hooks: %w", ErrUnparsable, path, err)
		}
	}
	if !change(hooks) {
		return false, nil
	}
	if len(hooks.keys) == 0 {
		root.del("hooks")
	} else {
		raw, _ := hooks.MarshalJSON()
		root.set("hooks", raw)
	}
	out, _ := root.MarshalJSON()
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, out, "", "  "); err != nil {
		return false, err
	}
	pretty.WriteByte('\n')
	result := pretty.Bytes()
	backup := path + ".purrch-backup"
	if !missing {
		if _, err := os.Stat(backup); errors.Is(err, fs.ErrNotExist) {
			if err := store.WriteAtomic(backup, data, 0o600); err != nil {
				return false, err
			}
		}
		if orig, err := os.ReadFile(backup); err == nil && sameJSON(orig, result) && !bytes.Contains(result, []byte(HookPath)) {
			result = orig
		}
	}
	if missing && len(hooks.keys) == 0 {
		return true, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, err
	}
	mode := fs.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := store.WriteAtomic(path, result, mode); err != nil {
		return false, err
	}
	if !bytes.Contains(result, []byte(HookPath)) {
		_ = os.Remove(backup)
	}
	return true, nil
}

func sameJSON(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return bytes.Equal(xa, ya)
}

// Install adds one entry per event for the agent, pointing at port, and
// removes stale or duplicate entries of Purrch's.
func Install(cf ConfigFile, port int) (store.HookRecord, error) {
	want := ourGroup(cf.Agent, port)
	_, err := edit(cf.Path, func(hooks *object) bool {
		changed := removeOurs(hooks, func(g json.RawMessage) bool { return !bytes.Equal(g, want) })
		for _, ev := range cf.Events {
			var list []json.RawMessage
			if raw, ok := hooks.values[ev]; ok {
				if json.Unmarshal(raw, &list) != nil {
					continue
				}
			}
			count := 0
			kept := list[:0]
			for _, g := range list {
				if isOurs(g) {
					count++
					if count > 1 {
						changed = true
						continue
					}
				}
				kept = append(kept, g)
			}
			if count == 0 {
				kept = append(kept, want)
				changed = true
			}
			hooks.set(ev, marshal(kept))
		}
		return changed
	})
	if err != nil {
		return store.HookRecord{}, fmt.Errorf("install %s hook: %w", cf.Agent, err)
	}
	return store.HookRecord{Agent: cf.Agent, File: cf.Path, Events: cf.Events, Marker: MarkerVersion}, nil
}

func removeOurs(hooks *object, drop func(json.RawMessage) bool) bool {
	changed := false
	for _, ev := range append([]string{}, hooks.keys...) {
		var list []json.RawMessage
		if json.Unmarshal(hooks.values[ev], &list) != nil {
			continue
		}
		kept := list[:0]
		for _, g := range list {
			if isOurs(g) && drop(g) {
				changed = true
				continue
			}
			kept = append(kept, g)
		}
		if len(kept) == len(list) {
			continue
		}
		if len(kept) == 0 {
			hooks.del(ev)
			continue
		}
		hooks.set(ev, marshal(kept))
	}
	return changed
}

// Remove deletes every entry with Purrch's marker from a config file.
func Remove(path string) error {
	_, err := edit(path, func(hooks *object) bool {
		return removeOurs(hooks, func(json.RawMessage) bool { return true })
	})
	if err != nil {
		return fmt.Errorf("remove hooks from %s: %w", path, err)
	}
	return nil
}

// RemoveAll removes Purrch's entries from every known config file and any
// recorded one, even those the store doesn't know about.
func RemoveAll(home string, recorded []store.HookRecord) []error {
	paths := map[string]bool{}
	for _, cf := range ConfigFiles(home) {
		paths[cf.Path] = true
	}
	for _, r := range recorded {
		paths[r.File] = true
	}
	var errs []error
	for p := range paths {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := Remove(p); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// Reconcile makes the config files match the agents that are on: installs
// for those on (rewriting older or duplicate entries), removes for those
// off. It returns the records of what is installed.
func Reconcile(home string, on map[string]bool, port int) ([]store.HookRecord, []error) {
	var records []store.HookRecord
	var errs []error
	for _, cf := range ConfigFiles(home) {
		if on[cf.Agent] {
			r, err := Install(cf, port)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			records = append(records, r)
			continue
		}
		if _, err := os.Stat(cf.Path); err == nil {
			if err := Remove(cf.Path); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return records, errs
}
