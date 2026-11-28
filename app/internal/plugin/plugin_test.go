package plugin

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"aead.dev/minisign"

	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func TestSignedCatalog(t *testing.T) {
	pub, priv, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	box, _ := pub.MarshalText()
	key, err := ParsePublicKey(base64.StdEncoding.EncodeToString(box))
	if err != nil {
		t.Fatal(err)
	}
	var cat protocol.Catalog
	for _, id := range []string{"com.example.pomodoro", "com.example.sounds", "com.example.input"} {
		h := "00"
		cat.Plugins = append(cat.Plugins, protocol.CatalogEntry{
			ID: id, Name: "Pomodoro", Description: "x", Version: "1.0.0", AppVersions: ">=2.3.1", ProtocolVersion: 1,
			Icon:      protocol.PluginIcon{Kind: protocol.IconEmoji, Value: "🍅"},
			Downloads: map[string]string{protocol.PlatformMacOSARM64: id + ".zip"}, SHA256: &h,
		})
	}
	canonical, _ := protocol.CanonicalCatalog(cat)
	sig := base64.StdEncoding.EncodeToString(minisign.Sign(priv, canonical))
	data := []byte(`{"catalog":` + string(canonical) + `,"signature":"` + sig + `"}`)
	cat, err = VerifyCatalog(data, key)
	if err != nil {
		t.Fatalf("catalog does not verify: %v", err)
	}
	picked := Select(cat, protocol.PlatformMacOSARM64, "2.4.0")
	if len(picked) != 3 || picked["com.example.pomodoro"].Downloads[protocol.PlatformMacOSARM64] == "" {
		t.Errorf("selected %v", picked)
	}
	if got := Select(cat, protocol.PlatformMacOSARM64, "0.1.0"); len(got) != 0 {
		t.Error("app_versions not checked")
	}
	tampered := bytes.Replace(data, []byte("Pomodoro"), []byte("Pomodori"), 1)
	if _, err := VerifyCatalog(tampered, key); !errors.Is(err, ErrSignature) {
		t.Errorf("tampered catalog: %v", err)
	}
}

func TestPackageHash(t *testing.T) {
	pub, priv, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pkg := []byte("package bytes")
	sum := sha256.Sum256(pkg)
	h := hex.EncodeToString(sum[:])
	cat := protocol.Catalog{Plugins: []protocol.CatalogEntry{{
		ID: "com.purrch.counter", Name: "Counter", Description: "x",
		Version: "1.0.0", AppVersions: ">=0.1.0", ProtocolVersion: 1, Icon: protocol.PluginIcon{Kind: protocol.IconEmoji, Value: "🔢"},
		Downloads: map[string]string{protocol.PlatformLinuxAMD64: "counter.zip"}, SHA256: &h,
	}}}
	canonical, _ := protocol.CanonicalCatalog(cat)
	sig := base64.StdEncoding.EncodeToString(minisign.Sign(priv, canonical))
	signed := []byte(`{"catalog":` + string(canonical) + `,"signature":"` + sig + `"}`)
	if _, err := VerifyCatalog(signed, pub); err != nil {
		t.Fatal(err)
	}
	if err := CheckHash(pkg, &h); err != nil {
		t.Error(err)
	}
	if err := CheckHash([]byte("tampered"), &h); err == nil {
		t.Error("tampered package accepted")
	}
	other, _, _ := minisign.GenerateKey(rand.Reader)
	if _, err := VerifyCatalog(signed, other); !errors.Is(err, ErrSignature) {
		t.Error("catalog verified with another key")
	}
}

func build(t *testing.T, pkg, name string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds plugins")
	}
	out := filepath.Join(t.TempDir(), name)
	if runtime.GOOS == "windows" {
		out += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", out, pkg)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build %s: %v", pkg, err)
	}
	return out
}

func counterManifest(t *testing.T) protocol.Manifest {
	raw, err := os.ReadFile("../../../plugins/counter/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := protocol.ParseManifestFile(raw)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCounterPlugin(t *testing.T) {
	exe := build(t, "../../../plugins/counter", "counter")
	m := counterManifest(t)
	p, err := Start(context.Background(), exe, m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Call(protocol.Start{Config: protocol.Configuration{}}); err != nil {
		t.Fatal(err)
	}
	var out protocol.PluginOutput
	for i := range 3 {
		out, err = p.Call(protocol.InputActivityMessage{ElapsedMS: uint64(i), Activity: protocol.InputActivity{KeyboardDown: uint64(i * 5)}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if text := out.Model.Nodes[0].(protocol.TextNode).Text; text != "10 keys" {
		t.Errorf("counter shows %q", text)
	}
	if _, err := p.Call(protocol.InputEvents{}); err == nil {
		t.Error("input_events sent without the capability")
	}
	for _, msg := range []protocol.HostMessage{protocol.Pause{}, protocol.Resume{}} {
		if _, err := p.Call(msg); err != nil {
			t.Errorf("%T: %v", msg, err)
		}
	}
	p.Stop()
	select {
	case <-p.Done():
	case <-time.After(3 * time.Second):
		t.Error("plugin did not exit on stop")
	}
}

func TestMisbehavingPlugins(t *testing.T) {
	exe := build(t, "./testdata/misbehave", "misbehave")
	m := protocol.Manifest{ID: "com.purrch.misbehave", Capabilities: []protocol.Capability{protocol.CapabilityModelUI}}
	for _, mode := range []string{"crash", "hang", "garbage", "oversized", "push"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("MISBEHAVE", mode)
			p, err := Start(context.Background(), exe, m, nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = p.Call(protocol.Tick{})
			if mode != "push" && err == nil {
				t.Fatal("bad answer accepted")
			}
			select {
			case <-p.Done():
			case <-time.After(CallTimeout + 3*time.Second):
				t.Fatal("misbehaving plugin still running")
			}
			if p.Err() == nil {
				t.Error("no reason recorded")
			}
		})
	}
}

func zipOf(t *testing.T, files map[string][]byte, exec string) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, data := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0o644)
		if name == exec {
			h.SetMode(0o755)
		}
		f, _ := w.CreateHeader(h)
		_, _ = f.Write(data)
	}
	_ = w.Close()
	return b.Bytes()
}

func TestPackageChecks(t *testing.T) {
	manifest, _ := os.ReadFile("../../../plugins/counter/plugin.json")
	ok := zipOf(t, map[string][]byte{"plugin.json": manifest, "counter": []byte("binary")}, "counter")
	if _, err := OpenPackage(ok, protocol.PlatformLinuxAMD64); err != nil {
		t.Fatalf("good package refused: %v", err)
	}
	bad := map[string][]byte{
		"extra entry": zipOf(t, map[string][]byte{"plugin.json": manifest, "counter": []byte("b"), "x": []byte("y")}, "counter"),
		"not exec":    zipOf(t, map[string][]byte{"plugin.json": manifest, "counter": []byte("b")}, ""),
		"no entry":    zipOf(t, map[string][]byte{"plugin.json": manifest}, ""),
		"escape":      zipOf(t, map[string][]byte{"plugin.json": manifest, "../counter": []byte("b")}, "../counter"),
	}
	for name, pkg := range bad {
		if _, err := OpenPackage(pkg, protocol.PlatformLinuxAMD64); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestInputCounters(t *testing.T) {
	h := NewHost(t.TempDir(), minisign.PublicKey{}, "0.1.0", nil, Callbacks{})
	for _, f := range []input.Frame{
		{Kind: inputhook.KeyDown, Key: inputhook.KeySpace},
		{Kind: inputhook.KeyUp, Key: inputhook.KeySpace},
		{Kind: inputhook.KeyDown},
		{Kind: inputhook.KeyDown, Repeat: true},
		{Kind: inputhook.ButtonDown, Button: inputhook.ButtonLeft},
		{Kind: inputhook.ButtonDown, Button: inputhook.ButtonOther},
		{Kind: inputhook.KeyDown, Key: inputhook.KeyEscape},
	} {
		h.Input(f)
	}
	want := protocol.InputActivity{KeyboardDown: 3, KeyboardUp: 1, MouseDown: 1, SpaceDown: 1, SpaceUp: 1}
	if h.counters != want {
		t.Errorf("counters %+v", h.counters)
	}
}
