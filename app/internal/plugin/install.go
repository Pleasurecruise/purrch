package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// List returns the installed plugins, sorted by id.
func (h *Host) List() []Installed {
	entries, _ := os.ReadDir(h.dir)
	var out []Installed
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(h.dir, e.Name())
		raw, err := os.ReadFile(filepath.Join(dir, protocol.ManifestFile))
		if err != nil {
			continue
		}
		m, err := protocol.ParseManifestFile(raw)
		in := Installed{Manifest: m, Dir: dir, Err: err}
		if err == nil {
			in.Enabled = h.saved[m.ID].Enabled
			if r := h.plugins[m.ID]; r != nil {
				in.Running = r.proc != nil && r.proc.Err() == nil
				in.Err = r.err
			}
		}
		out = append(out, in)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Manifest.ID < out[j].Manifest.ID })
	return out
}

// Uninstall stops a plugin and removes its files; its saved settings go.
func (h *Host) Uninstall(id string) error {
	h.stop(id)
	for _, in := range h.List() {
		if in.Manifest.ID == id {
			if err := os.RemoveAll(in.Dir); err != nil {
				return err
			}
		}
	}
	h.mu.Lock()
	delete(h.saved, id)
	h.mu.Unlock()
	return nil
}

// InstallPackage checks and installs a package, then enables it. If
// enabling fails the package stays installed for a retry, and the error is
// returned. An update keeps the enable choice, config and state.
func (h *Host) InstallPackage(ctx context.Context, data []byte, platform string) (protocol.Manifest, error) {
	pkg, err := OpenPackage(data, platform)
	if err != nil {
		return protocol.Manifest{}, err
	}
	m := pkg.Manifest
	if !protocol.ValidID(m.ID) || filepath.Dir(filepath.Join(h.dir, m.ID)) != filepath.Clean(h.dir) {
		return m, fmt.Errorf("invalid plugin id %q", m.ID)
	}
	h.stop(m.ID)
	if err := os.MkdirAll(h.dir, 0o755); err != nil {
		return m, err
	}
	if err := pkg.Extract(filepath.Join(h.dir, m.ID)); err != nil {
		return m, err
	}
	h.mu.Lock()
	s, existed := h.saved[m.ID]
	if !existed {
		s.Enabled = true
	}
	h.saved[m.ID] = s
	h.mu.Unlock()
	h.save(m.ID)
	if !s.Enabled {
		return m, nil
	}
	return m, h.run(ctx, m, filepath.Join(h.dir, m.ID))
}

// Fetch downloads and verifies the catalog, and picks the entries for this
// platform and app version. It installs nothing.
func (h *Host) Fetch(ctx context.Context, c Catalog) (map[string]protocol.CatalogEntry, error) {
	data, err := get(ctx, c.Client, c.URL, 1<<20)
	if err != nil {
		return nil, err
	}
	cat, err := VerifyCatalog(data, h.key)
	if err != nil {
		return nil, err
	}
	return Select(cat, protocol.HostPlatform(), h.appVersion), nil
}

// InstallEntry downloads a catalog entry's package, checks it against the
// signed hash and installs it.
func (h *Host) InstallEntry(ctx context.Context, c Catalog, e protocol.CatalogEntry) (protocol.Manifest, error) {
	platform := protocol.HostPlatform()
	url := e.Downloads[platform]
	if url == "" {
		return protocol.Manifest{}, fmt.Errorf("plugin %s has no package for %s", e.ID, platform)
	}
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		url = c.Base + "/" + url
	}
	data, err := get(ctx, c.Client, url, MaxPackageBytes)
	if err != nil {
		return protocol.Manifest{}, err
	}
	if err := CheckHash(data, e.SHA256); err != nil {
		return protocol.Manifest{}, err
	}
	return h.InstallPackage(ctx, data, platform)
}

// DiscoverLocal lists plugin ZIPs in a development directory, in place of
// the catalog.
func DiscoverLocal(dir string) ([]string, error) {
	found, err := filepath.Glob(filepath.Join(dir, "*.zip"))
	if err != nil {
		return nil, err
	}
	sort.Strings(found)
	return found, nil
}

func get(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("download too large")
	}
	return data, nil
}
