package protocol

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/go-json-experiment/json"
)

// Platform keys of plugin packages.
const (
	PlatformMacOSARM64   = "macos-aarch64"
	PlatformMacOSAMD64   = "macos-x86_64"
	PlatformWindowsAMD64 = "windows-x86_64"
	PlatformWindowsARM64 = "windows-aarch64"
	PlatformLinuxAMD64   = "linux-x86_64"
	PlatformLinuxARM64   = "linux-aarch64"
)

// Platforms lists every package platform Purrch knows.
var Platforms = []string{
	PlatformMacOSARM64, PlatformMacOSAMD64, PlatformWindowsAMD64,
	PlatformWindowsARM64, PlatformLinuxAMD64, PlatformLinuxARM64,
}

// PlatformKey returns the package platform for a GOOS and GOARCH, or "".
func PlatformKey(goos, goarch string) string {
	arch := map[string]string{"arm64": "aarch64", "amd64": "x86_64"}[goarch]
	os := map[string]string{"darwin": "macos", "windows": "windows", "linux": "linux"}[goos]
	if arch == "" || os == "" {
		return ""
	}
	return os + "-" + arch
}

// HostPlatform is the package platform of the running program.
func HostPlatform() string { return PlatformKey(runtime.GOOS, runtime.GOARCH) }

// EntryName is the executable's name inside a package for a platform.
func EntryName(entry, platform string) string {
	if platform == PlatformWindowsAMD64 || platform == PlatformWindowsARM64 {
		return entry + ".exe"
	}
	return entry
}

// CatalogEntry is one plugin of the catalog.
type CatalogEntry struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	Description     string                `json:"description"`
	Localizations   map[string]PluginCopy `json:"localizations"`
	Version         string                `json:"version"`
	AppVersions     string                `json:"app_versions"`
	ProtocolVersion uint32                `json:"protocol_version"`
	Icon            PluginIcon            `json:"icon"`
	IconURL         string                `json:"icon_url"`
	Downloads       map[string]string     `json:"downloads"`
	SHA256          *string               `json:"sha256"`
	Homepage        *string               `json:"homepage"`
}

// Catalog is the list of plugins a host may install.
type Catalog struct {
	Plugins []CatalogEntry `json:"plugins"`
}

// SignedCatalog is the catalog with its Minisign signature, base64 of the
// signature box, over the catalog's canonical JSON.
type SignedCatalog struct {
	Catalog   Catalog `json:"catalog"`
	Signature string  `json:"signature"`
}

// CanonicalCatalog is the catalog's JSON the signature covers.
func CanonicalCatalog(c Catalog) ([]byte, error) {
	return encode(c)
}

// ParseSignedCatalog reads the signed catalog file. It does not verify the
// signature; see app/internal/plugin.
func ParseSignedCatalog(data []byte) (SignedCatalog, error) {
	var s SignedCatalog
	if err := json.Unmarshal(data, &s, strictOptions); err != nil {
		return SignedCatalog{}, fmt.Errorf("catalog: %w", err)
	}
	for _, e := range s.Catalog.Plugins {
		if !ValidID(e.ID) {
			return SignedCatalog{}, fmt.Errorf("catalog: invalid plugin id %q", e.ID)
		}
		if e.SHA256 == nil {
			return SignedCatalog{}, fmt.Errorf("catalog: %s has no package hash", e.ID)
		}
	}
	if s.Signature == "" {
		return SignedCatalog{}, errors.New("catalog: no signature")
	}
	return s, nil
}
