// Package store reads and writes Purrch's settings and saved state, as JSON
// in the user data directory. Writes are atomic. A file that can't be read
// is reported, never silently replaced.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Store holds both files of one directory.
type Store struct {
	dir string
	mu  sync.Mutex
}

// Open uses dir, creating it.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir is the store's directory.
func (s *Store) Dir() string { return s.dir }

// ErrCorrupt wraps a file that exists but can't be parsed.
var ErrCorrupt = errors.New("store: file can't be read")

// LoadSettings reads the settings; a missing file gives the defaults.
func (s *Store) LoadSettings() (Settings, error) {
	out := Defaults()
	err := s.read("settings.json", &out)
	if out.Agents == nil {
		out.Agents = map[string]bool{}
	}
	if out.Plugins == nil {
		out.Plugins = map[string]PluginState{}
	}
	return out, err
}

// SaveSettings writes the settings.
func (s *Store) SaveSettings(v Settings) error { return s.write("settings.json", v) }

// LoadState reads the saved state.
func (s *Store) LoadState() (State, error) {
	var out State
	return out, s.read("state.json", &out)
}

// SaveState writes the saved state.
func (s *Store) SaveState(v State) error { return s.write("state.json", v) }

func (s *Store) read(name string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrCorrupt, name, err)
	}
	return nil
}

func (s *Store) write(name string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return WriteAtomic(filepath.Join(s.dir, name), append(data, '\n'), 0o600)
}

// WriteAtomic writes a file through a temporary file and a rename, so a
// crash never leaves half a file.
func WriteAtomic(path string, data []byte, perm fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
