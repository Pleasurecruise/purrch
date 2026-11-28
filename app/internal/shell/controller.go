package shell

import (
	"log"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/platform"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/view/settings"
	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

type controller struct{ a *app }

func (c controller) Styles() []settings.StyleChoice {
	out := make([]settings.StyleChoice, len(c.a.styles))
	for i, s := range c.a.styles {
		out[i] = settings.StyleChoice{ID: s.ID, Name: s.Name, Thumb: thumbnail(s)}
	}
	return out
}

func (c controller) RejectedStyles() []string { return c.a.rejected }

func (c controller) StylesDir() string { return filepath.Join(c.a.store.Dir(), "styles") }

func (c controller) Style() string { return c.a.currentStyle().ID }

func (c controller) SetStyle(id string) {
	c.a.set.Style = id
	c.a.saveSettings()
	c.a.applyStyle()
}

func (c controller) OpenAtLogin() bool           { return mygo.App.OpenAtLogin() }
func (c controller) SetOpenAtLogin(on bool)      { _ = mygo.App.SetOpenAtLogin(on) }
func (c controller) Sound() (bool, float64)      { return c.a.set.SoundOn, c.a.set.Volume }
func (c controller) SetSound(on bool, v float64) { c.a.setSound(on, v) }
func (c controller) AgentOn(id string) bool      { return c.a.set.Agents[id] }
func (c controller) SetAgent(id string, on bool) { c.a.setAgent(id, on) }
func (c controller) HookProblem() string         { return c.a.hookProblem }
func (c controller) PluginProblem() string       { return c.a.pluginProblem }

func (c controller) RemoveAllHooks() {
	errs := removeAllHooks(&c.a.set, &c.a.state)
	c.a.saveSettings()
	c.a.saveState()
	c.a.noteHookErrors(errs)
	if len(errs) == 0 {
		c.a.hookProblem = locales.HooksRemoved()
	}
	c.a.startAgents()
}

func (c controller) Permission() settings.Permission {
	switch c.a.inputFix {
	case platform.InputMonitoring:
		return settings.Permission{
			Problem: locales.InputMonitoringMissing(),
			Steps:   []string{locales.InputMonitoringStep1(), locales.InputMonitoringStep2()},
		}
	case platform.InputGroup:
		return settings.Permission{
			Problem: locales.InputGroupMissing(),
			Steps:   []string{locales.InputGroupStep1(), locales.InputGroupStep2()},
			Command: "sudo usermod -aG input $USER",
		}
	}
	return settings.Permission{}
}

func (c controller) CopyCommand(cmd string) {
	_ = mygo.Clipboard.Write(transfer.TextData(cmd))
}

func (c controller) FixPermission() {
	go func() {
		if err := platform.FixInput(c.a.ctx); err != nil {
			log.Printf("input permission: %v", err)
		}
	}()
}

func (c controller) Plugins() []settings.PluginRow {
	if c.a.host == nil {
		return nil
	}
	var rows []settings.PluginRow
	for _, in := range c.a.host.List() {
		name, _ := in.Manifest.LocalizedCopy(mygo.App.Locale())
		row := settings.PluginRow{
			ID: in.Manifest.ID, Name: name, Enabled: in.Enabled,
			Settings: c.a.pluginOutputs[in.Manifest.ID].Settings, Err: c.a.pluginErrs[in.Manifest.ID],
		}
		if in.Err != nil && row.Err == "" {
			row.Err = in.Err.Error()
		}
		rows = append(rows, row)
	}
	return rows
}

func (c controller) SetPluginEnabled(id string, on bool) {
	go func() {
		if err := c.a.host.SetEnabled(c.a.ctx, id, on); err != nil {
			mygo.RunOnMain(func() { c.a.pluginProblem = err.Error(); c.a.settingsWin.Invalidate() })
		}
	}()
}

func (c controller) PluginInput(id string, msg protocol.HostMessage) {
	go func() { _ = c.a.host.Send(id, msg) }()
}

func (c controller) Discover() { go c.a.discoverPlugins() }

func (c controller) Available() []settings.AvailableRow {
	rows := make([]settings.AvailableRow, 0, len(c.a.available))
	for _, av := range c.a.available {
		rows = append(rows, av.row)
	}
	slices.SortFunc(rows, func(x, y settings.AvailableRow) int { return strings.Compare(x.Name, y.Name) })
	return rows
}

func (c controller) InstallPlugin(id string) {
	av, ok := c.a.available[id]
	if !ok {
		return
	}
	go func() {
		err := c.a.installAvailable(av)
		mygo.RunOnMain(func() {
			c.a.pluginProblem = ""
			if err != nil {
				c.a.pluginProblem = locales.PluginFailed(av.row.Name, err.Error())
			}
			delete(c.a.available, id)
			if c.a.settingsWin != nil {
				c.a.settingsWin.Invalidate()
			}
		})
		c.a.discoverPlugins()
	}()
}

func (c controller) UninstallPlugin(id string) {
	go func() {
		err := c.a.host.Uninstall(id)
		mygo.RunOnMain(func() {
			delete(c.a.set.Plugins, id)
			c.a.saveSettings()
			if err != nil {
				c.a.pluginProblem = err.Error()
			}
			if c.a.settingsWin != nil {
				c.a.settingsWin.Invalidate()
			}
		})
	}()
}

var thumbs = map[*style.Style]ui.ImageSource{}

func thumbnail(s *style.Style) ui.ImageSource {
	if t, ok := thumbs[s]; ok {
		return t
	}
	t, err := s.Thumbnail()
	if err != nil {
		t = nil
	}
	thumbs[s] = t
	return t
}
