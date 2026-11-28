// Plugincatalog makes Purrch's plugin releases: the signing key, one ZIP
// per plugin and platform, and the Minisign-signed catalog.
//
//	go run ./tools/plugincatalog keygen -private key -public key.pub
//	go run ./tools/plugincatalog build -key key -out dist/plugins plugins/counter
//
// The private key may be encrypted with PLUGIN_SIGNING_KEY_PASSWORD. Keep it
// out of the repository; CI reads it from a secret.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"aead.dev/minisign"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: plugincatalog keygen|build …")
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = keygen(os.Args[2:])
	case "build":
		err = build(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func keygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	privPath := fs.String("private", "", "private key file")
	pubPath := fs.String("public", "", "public key file")
	_ = fs.Parse(args)
	if *privPath == "" || *pubPath == "" {
		return errors.New("keygen needs -private and -public")
	}
	for _, p := range []string{*privPath, *pubPath} {
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("refusing to overwrite %s", p)
		}
	}
	pub, priv, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	privBox, err := minisign.EncryptKey(os.Getenv("PLUGIN_SIGNING_KEY_PASSWORD"), priv)
	if err != nil {
		return err
	}
	pubBox, err := pub.MarshalText()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*privPath), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(*privPath, []byte(base64.StdEncoding.EncodeToString(privBox)), 0o600); err != nil {
		return err
	}
	return os.WriteFile(*pubPath, []byte(base64.StdEncoding.EncodeToString(pubBox)), 0o644)
}

func readPrivate(path string) (minisign.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return minisign.PrivateKey{}, err
	}
	box, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		return minisign.PrivateKey{}, fmt.Errorf("plugin signing key is not valid base64: %w", err)
	}
	return minisign.DecryptKey(os.Getenv("PLUGIN_SIGNING_KEY_PASSWORD"), box)
}

var targets = []struct{ key, goos, goarch string }{
	{protocol.PlatformMacOSARM64, "darwin", "arm64"},
	{protocol.PlatformMacOSAMD64, "darwin", "amd64"},
	{protocol.PlatformWindowsAMD64, "windows", "amd64"},
	{protocol.PlatformWindowsARM64, "windows", "arm64"},
	{protocol.PlatformLinuxAMD64, "linux", "amd64"},
	{protocol.PlatformLinuxARM64, "linux", "arm64"},
}

func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	keyPath := fs.String("key", "", "private key file")
	out := fs.String("out", "dist/plugins", "output directory")
	_ = fs.Parse(args)
	key, err := readPrivate(*keyPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	var entries []protocol.CatalogEntry
	for _, dir := range fs.Args() {
		raw, err := os.ReadFile(filepath.Join(dir, protocol.ManifestFile))
		if err != nil {
			return err
		}
		m, err := protocol.ParseManifestFile(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		stem := m.ID[strings.LastIndex(m.ID, ".")+1:]
		for _, t := range targets {
			bin := filepath.Join(*out, ".bin", t.key, protocol.EntryName(m.Entry, t.key))
			cmd := exec.CommandContext(context.Background(), "go", "build", "-trimpath", "-ldflags", "-s -w", "-o", bin, "./"+dir)
			cmd.Env = append(os.Environ(), "GOOS="+t.goos, "GOARCH="+t.goarch, "CGO_ENABLED=0")
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("build %s for %s: %w", m.ID, t.key, err)
			}
			pkg, err := zipPackage(dir, raw, m, bin, t.key)
			if err != nil {
				return err
			}
			name := fmt.Sprintf("%s-%s-%s.zip", stem, m.Version, t.key)
			if err := os.WriteFile(filepath.Join(*out, name), pkg, 0o644); err != nil {
				return err
			}
			sum := sha256.Sum256(pkg)
			h := hex.EncodeToString(sum[:])
			entries = append(entries, protocol.CatalogEntry{
				ID: m.ID, Name: m.Name, Description: m.Description, Localizations: m.Localizations,
				Version: m.Version, AppVersions: m.AppVersions, ProtocolVersion: m.ProtocolVersion,
				Icon: m.Icon, Downloads: map[string]string{t.key: name}, SHA256: &h,
			})
		}
	}
	_ = os.RemoveAll(filepath.Join(*out, ".bin"))
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	cat := protocol.Catalog{Plugins: entries}
	canonical, err := protocol.CanonicalCatalog(cat)
	if err != nil {
		return err
	}
	sig := minisign.SignWithComments(key, canonical, "Purrch plugin catalog", "signature from Purrch plugin release key")
	signed := []byte(`{"catalog":` + string(canonical) + `,"signature":"` + base64.StdEncoding.EncodeToString(sig) + `"}`)
	return os.WriteFile(filepath.Join(*out, "plugins.json"), signed, 0o644)
}

func zipPackage(dir string, manifest []byte, m protocol.Manifest, bin, platform string) ([]byte, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	add := func(name string, data []byte, mode os.FileMode) error {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(mode)
		f, err := w.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}
	if err := add(protocol.ManifestFile, manifest, 0o644); err != nil {
		return nil, err
	}
	if m.Icon.Kind == protocol.IconLocalImage {
		icon, err := os.ReadFile(filepath.Join(dir, m.Icon.Value))
		if err != nil {
			return nil, err
		}
		if err := add(m.Icon.Value, icon, 0o644); err != nil {
			return nil, err
		}
	}
	exe, err := os.ReadFile(bin)
	if err != nil {
		return nil, err
	}
	if err := add(protocol.EntryName(m.Entry, platform), exe, 0o755); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
