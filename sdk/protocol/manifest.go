package protocol

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/go-json-experiment/json"
)

// ManifestFile is the name of the manifest inside a plugin package.
const ManifestFile = "plugin.json"

// Manifest is a plugin's metadata, the "metadata" member of plugin.json.
type Manifest struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	Description     string                `json:"description"`
	Version         string                `json:"version"`
	AppVersions     string                `json:"app_versions"`
	ProtocolVersion uint32                `json:"protocol_version"`
	Entry           string                `json:"entry"`
	Icon            PluginIcon            `json:"icon"`
	Capabilities    []Capability          `json:"capabilities"`
	Localizations   map[string]PluginCopy `json:"localizations"`
}

// ParseManifestFile reads plugin.json: {"metadata": {…}}, nothing else.
func ParseManifestFile(data []byte) (Manifest, error) {
	if !utf8.Valid(data) {
		return Manifest{}, errors.New("manifest is not UTF-8")
	}
	var file struct {
		Metadata *Manifest `json:"metadata"`
	}
	if err := json.Unmarshal(data, &file, strictOptions); err != nil {
		return Manifest{}, fmt.Errorf("plugin.json: %w", err)
	}
	if file.Metadata == nil {
		return Manifest{}, errors.New("plugin.json: missing field `metadata`")
	}
	return *file.Metadata, file.Metadata.Validate()
}

// MarshalManifestFile writes plugin.json.
func MarshalManifestFile(m Manifest) ([]byte, error) {
	return encode(struct {
		Metadata Manifest `json:"metadata"`
	}{m})
}

// Validate checks what a host needs before running a plugin: a valid id, the
// protocol version, a plain entry name, a semver version and range, and an
// icon.
func (m Manifest) Validate() error {
	if !ValidID(m.ID) {
		return fmt.Errorf("invalid plugin id %q", m.ID)
	}
	if _, ok := m.Localizations[DefaultLocale]; ok {
		return errors.New("localizations must not restate the manifest's English copy")
	}
	if m.ProtocolVersion != Version {
		return fmt.Errorf("protocol version %d, want %d", m.ProtocolVersion, Version)
	}
	if blank(m.Name) || blank(m.Description) {
		return errors.New("name and description are required")
	}
	if !ValidKey(m.Entry) {
		return fmt.Errorf("invalid entry %q", m.Entry)
	}
	if _, err := ParseVersion(m.Version); err != nil {
		return fmt.Errorf("version: %w", err)
	}
	if _, err := ParseRange(m.AppVersions); err != nil {
		return fmt.Errorf("app_versions: %w", err)
	}
	if m.Icon.Kind == IconLocalImage {
		if m.Icon.Value == "" || strings.HasPrefix(m.Icon.Value, "/") || strings.Contains(m.Icon.Value, "..") ||
			strings.ContainsAny(m.Icon.Value, "\\:\x00") {
			return fmt.Errorf("invalid icon path %q", m.Icon.Value)
		}
	}
	seen := map[Capability]bool{}
	for _, c := range m.Capabilities {
		if seen[c] {
			return fmt.Errorf("duplicate capability %q", c)
		}
		seen[c] = true
	}
	return nil
}

// Has reports whether the manifest declares a capability.
func (m Manifest) Has(c Capability) bool {
	for _, x := range m.Capabilities {
		if x == c {
			return true
		}
	}
	return false
}

// LocalizedCopy returns the name and description to show for locale, falling
// back to English as a pair, never field by field.
func (m Manifest) LocalizedCopy(locale string) (name, description string) {
	if c, ok := localizedEntry(m.Localizations, locale); ok {
		return c.Name, c.Description
	}
	return m.Name, m.Description
}

// ViewLocale is the locale to send to the plugin's views.
func (m Manifest) ViewLocale(locale string) string {
	if _, ok := localizedEntry(m.Localizations, locale); ok {
		return ChineseLocale
	}
	return DefaultLocale
}

func localizedEntry(locs map[string]PluginCopy, locale string) (PluginCopy, bool) {
	if PluginLocale(locale) != ChineseLocale {
		return PluginCopy{}, false
	}
	for tag, c := range locs {
		if PluginLocale(tag) == ChineseLocale && !blank(c.Name) && !blank(c.Description) {
			return c, true
		}
	}
	return PluginCopy{}, false
}
