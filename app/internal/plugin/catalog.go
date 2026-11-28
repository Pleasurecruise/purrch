// Package plugin hosts Purrch plugins: separate processes speaking
// sdk/protocol, installed from a Minisign-signed catalog (docs/PLUGINS.md).
package plugin

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"aead.dev/minisign"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// Package limits.
const (
	MaxPackageBytes = 16 << 20
	MaxExtractBytes = 64 << 20
	MaxEntries      = 3
	MaxManifest     = 64 << 10
)

// ParsePublicKey reads a key: base64 of the Minisign public key box.
func ParsePublicKey(encoded string) (minisign.PublicKey, error) {
	box, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return minisign.PublicKey{}, fmt.Errorf("plugin public key is not valid base64: %w", err)
	}
	var key minisign.PublicKey
	if err := key.UnmarshalText(box); err != nil {
		return minisign.PublicKey{}, err
	}
	return key, nil
}

// ErrSignature means the catalog's signature does not verify.
var ErrSignature = errors.New("plugin catalog signature does not verify")

// VerifyCatalog reads a signed catalog and checks its signature over the
// catalog's canonical JSON.
func VerifyCatalog(data []byte, key minisign.PublicKey) (protocol.Catalog, error) {
	signed, err := protocol.ParseSignedCatalog(data)
	if err != nil {
		return protocol.Catalog{}, err
	}
	sig, err := base64.StdEncoding.DecodeString(signed.Signature)
	if err != nil {
		return protocol.Catalog{}, fmt.Errorf("plugin catalog signature is not valid base64: %w", err)
	}
	canonical, err := protocol.CanonicalCatalog(signed.Catalog)
	if err != nil {
		return protocol.Catalog{}, err
	}
	if !minisign.Verify(key, canonical, sig) {
		return protocol.Catalog{}, ErrSignature
	}
	return signed.Catalog, nil
}

// Select picks, per plugin id, the entry for this platform that the app's
// version can run, preferring the highest plugin version.
func Select(c protocol.Catalog, platform, appVersion string) map[string]protocol.CatalogEntry {
	app, appErr := protocol.ParseVersion(appVersion)
	out := map[string]protocol.CatalogEntry{}
	for _, e := range c.Plugins {
		if _, ok := e.Downloads[platform]; !ok || e.ProtocolVersion != protocol.Version {
			continue
		}
		if r, err := protocol.ParseRange(e.AppVersions); err != nil || appErr != nil || !r.Contains(app) {
			continue
		}
		v, err := protocol.ParseVersion(e.Version)
		if err != nil {
			continue
		}
		if prev, ok := out[e.ID]; ok {
			pv, _ := protocol.ParseVersion(prev.Version)
			if v.Compare(pv) <= 0 {
				continue
			}
		}
		out[e.ID] = e
	}
	return out
}

// CheckHash compares a package with the catalog's SHA-256.
func CheckHash(pkg []byte, want *string) error {
	if want == nil {
		return errors.New("catalog entry has no package hash")
	}
	sum := sha256.Sum256(pkg)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), *want) {
		return errors.New("plugin package does not match the catalog's hash")
	}
	return nil
}

// Package is a checked plugin package.
type Package struct {
	Manifest protocol.Manifest
	zip      *zip.Reader
	entry    string
	icon     string
}

// OpenPackage checks a package: its size, exactly the
// manifest, its icon and the executable, no unsafe names, nothing too
// large, an executable that is executable on Unix.
func OpenPackage(data []byte, platform string) (*Package, error) {
	if len(data) > MaxPackageBytes {
		return nil, errors.New("plugin package exceeds 16 MiB")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("plugin package: %w", err)
	}
	if len(zr.File) > MaxEntries {
		return nil, errors.New("plugin package has too many entries")
	}
	mf, err := zr.Open(protocol.ManifestFile)
	if err != nil {
		return nil, errors.New("plugin package has no plugin.json")
	}
	raw, err := io.ReadAll(io.LimitReader(mf, MaxManifest+1))
	mf.Close()
	if err != nil || len(raw) > MaxManifest {
		return nil, errors.New("plugin manifest is too large")
	}
	m, err := protocol.ParseManifestFile(raw)
	if err != nil {
		return nil, err
	}
	p := &Package{Manifest: m, zip: zr, entry: protocol.EntryName(m.Entry, platform)}
	expected := map[string]bool{protocol.ManifestFile: true, p.entry: true}
	if m.Icon.Kind == protocol.IconLocalImage {
		p.icon = m.Icon.Value
		expected[p.icon] = true
	}
	var total uint64
	seen := map[string]bool{}
	for _, f := range zr.File {
		name := f.Name
		if strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") || strings.Contains(name, "..") {
			return nil, fmt.Errorf("unsafe zip entry %q", name)
		}
		if seen[name] {
			return nil, errors.New("plugin package contains duplicate names")
		}
		seen[name] = true
		if !expected[name] {
			return nil, fmt.Errorf("unexpected zip entry %s", name)
		}
		if f.FileInfo().IsDir() || f.Mode()&os.ModeSymlink != 0 || f.UncompressedSize64 > MaxExtractBytes {
			return nil, errors.New("invalid zip entry type")
		}
		total += f.UncompressedSize64
		if total > MaxExtractBytes {
			return nil, errors.New("plugin package expands too large")
		}
		if name == p.entry {
			if f.UncompressedSize64 == 0 {
				return nil, errors.New("plugin executable is empty")
			}
			unix := !strings.HasPrefix(platform, "windows")
			if unix && f.Mode()&0o111 == 0 {
				return nil, errors.New("plugin executable is not executable")
			}
		}
	}
	if len(seen) != len(expected) {
		return nil, errors.New("plugin archive is missing declared entries")
	}
	return p, nil
}

// Extract writes the package into dir, replacing what was there.
func (p *Package) Extract(dir string) error {
	tmp := dir + ".installing"
	_ = os.RemoveAll(tmp)
	for _, f := range p.zip.File {
		target := filepath.Join(tmp, filepath.FromSlash(path.Clean(f.Name)))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if f.Name == p.entry {
			mode = 0o755
		}
		if err := extractFile(f, target, mode); err != nil {
			_ = os.RemoveAll(tmp)
			return err
		}
	}
	_ = os.RemoveAll(dir)
	return os.Rename(tmp, dir)
}

func extractFile(f *zip.File, target string, mode os.FileMode) error {
	src, err := f.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, io.LimitReader(src, MaxExtractBytes)); err != nil {
		dst.Close()
		return err
	}
	return dst.Close()
}
