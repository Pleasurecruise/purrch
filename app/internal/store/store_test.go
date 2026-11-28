package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadSettings()
	if err != nil || got.Size != 100 || got.Style != "black" {
		t.Fatalf("defaults %+v %v", got, err)
	}
	got.Size = 160
	got.Agents["claude"] = true
	if err := s.SaveSettings(got); err != nil {
		t.Fatal(err)
	}
	again, err := s.LoadSettings()
	if err != nil || again.Size != 160 || !again.Agents["claude"] {
		t.Errorf("reloaded %+v %v", again, err)
	}
}

func TestCorruptFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(dir)
	if _, err := s.LoadSettings(); !errors.Is(err, ErrCorrupt) {
		t.Errorf("corrupt settings: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	if string(data) != "{oops" {
		t.Error("corrupt file was replaced")
	}
}
