package shell

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-json-experiment/json"

	"aead.dev/minisign"
	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/plugin"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
	"github.com/Pleasurecruise/purrch/app/internal/store"
	"github.com/Pleasurecruise/purrch/app/internal/view/pet"
	"github.com/Pleasurecruise/purrch/app/internal/view/settings"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

const pluginKey = "dW50cnVzdGVkIGNvbW1lbnQ6IG1pbmlzaWduIHB1YmxpYyBrZXk6IERGODcxMjY0QjlGMTY0REMKUldUY1pQRzVaQktIM3pnRUlEdDIydGhKeGxHaGE0MGdTbUUwa2FQWXZJbUtIODE3cmpTLzQ3VTk="

var catalog = plugin.Catalog{
	URL:  "https://github.com/Pleasurecruise/purrch/releases/download/plugins-latest/plugins.json",
	Base: "https://github.com/Pleasurecruise/purrch/releases/download/plugins-latest",
}

func (a *app) startPlugins() {
	key, err := plugin.ParsePublicKey(pluginKey)
	if err != nil {
		key = minisign.PublicKey{}
	}
	saved := map[string]plugin.Saved{}
	for id, s := range a.set.Plugins {
		var cfg protocol.Configuration
		if len(s.Config) > 0 {
			_ = json.Unmarshal(s.Config, &cfg)
		}
		saved[id] = plugin.Saved{Enabled: s.Enabled, Config: cfg, State: s.State}
	}
	a.pluginOutputs = map[string]protocol.PluginOutput{}
	a.pluginErrs = map[string]string{}
	a.host = plugin.NewHost(filepath.Join(a.store.Dir(), "plugins"), key, mygo.App.Version(), saved, plugin.Callbacks{
		Output: func(id string, out protocol.PluginOutput, err error) {
			a.win.Update(func() {
				a.pluginOutputs[id] = out
				a.pluginErrs[id] = ""
				if err != nil {
					a.pluginErrs[id] = err.Error()
				}
				a.refreshBadges()
			})
		},
		Save: func(id string, s plugin.Saved) {
			mygo.RunOnMain(func() {
				cfg, _ := json.Marshal(s.Config)
				a.set.Plugins[id] = store.PluginState{Enabled: s.Enabled, Config: cfg, State: s.State}
				a.saveSettings()
			})
		},
	})
	go func() {
		a.host.SetLocale(mygo.App.Locale())
		a.host.StartEnabled(a.ctx)
		a.discoverPlugins()
		var updates []available
		mygo.RunOnMain(func() {
			for _, av := range a.available {
				if av.row.Update {
					updates = append(updates, av)
				}
			}
		})
		for _, av := range updates {
			if err := a.installAvailable(av); err != nil {
				log.Printf("update plugin %s: %v", av.row.ID, err)
			}
		}
	}()
}

type available struct {
	row   settings.AvailableRow
	entry protocol.CatalogEntry
	zip   string
}

func (a *app) discoverPlugins() {
	found := map[string]available{}
	installed := map[string]string{}
	for _, in := range a.host.List() {
		installed[in.Manifest.ID] = in.Manifest.Version
	}
	locale := mygo.App.Locale()
	add := func(id, name, desc, version string, av available) {
		cur, ok := installed[id]
		av.row = settings.AvailableRow{ID: id, Name: name, Description: desc, Version: version, Installed: ok}
		if ok {
			if have, err1 := protocol.ParseVersion(cur); err1 == nil {
				if want, err2 := protocol.ParseVersion(version); err2 == nil && want.Compare(have) > 0 {
					av.row.Update = true
				}
			}
		}
		found[id] = av
	}
	var problem string
	if mygo.IsDev() {
		zips, _ := plugin.DiscoverLocal(filepath.Join(a.store.Dir(), "plugins-dev"))
		for _, z := range zips {
			data, err := os.ReadFile(z)
			if err != nil {
				continue
			}
			pkg, err := plugin.OpenPackage(data, protocol.HostPlatform())
			if err != nil {
				log.Printf("plugin %s: %v", filepath.Base(z), err)
				continue
			}
			m := pkg.Manifest
			name, desc := m.LocalizedCopy(locale)
			add(m.ID, name, desc, m.Version, available{zip: z})
		}
	} else {
		entries, err := a.host.Fetch(a.ctx, catalog)
		if err != nil {
			problem = err.Error()
		}
		for id, e := range entries {
			name, desc := e.Name, e.Description
			if c, ok := e.Localizations[protocol.PluginLocale(locale)]; ok && strings.TrimSpace(c.Name) != "" {
				name, desc = c.Name, c.Description
			}
			add(id, name, desc, e.Version, available{entry: e})
		}
	}
	mygo.RunOnMain(func() {
		a.available = found
		a.pluginProblem = problem
		if a.settingsWin != nil {
			a.settingsWin.Invalidate()
		}
	})
}

func (a *app) installAvailable(av available) error {
	if av.zip != "" {
		data, err := os.ReadFile(av.zip)
		if err != nil {
			return err
		}
		_, err = a.host.InstallPackage(a.ctx, data, protocol.HostPlatform())
		return err
	}
	_, err := a.host.InstallEntry(a.ctx, catalog, av.entry)
	return err
}

func (a *app) refreshBadges() {
	var badges []pet.Badge
	for id, out := range a.pluginOutputs {
		if len(out.Model.Nodes) > 0 {
			badges = append(badges, pet.Badge{Plugin: id, View: out.Model})
		}
	}
	if a.pomodoro.Phase != routine.Idle {
		label := "🍅 " + a.pomodoro.Label(time.Now())
		badges = append(badges, pet.Badge{Plugin: "purrch.pomodoro", View: protocol.PluginView{
			Anchor: protocol.AnchorTopLeft, Nodes: []protocol.Node{protocol.TextNode{Text: label}},
		}})
	}
	a.pet.SetBadges(badges)
}
