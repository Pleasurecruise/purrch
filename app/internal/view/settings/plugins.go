package settings

import (
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

//nolint:unused // not shown in the window (docs/DESIGN.md); kept compiling
func (v *View) pluginsSection(c *ui.Context) {
	ui.Fieldset(c, locales.Plugins(), func() {
		rows := v.C.Plugins()
		if len(rows) == 0 {
			ui.Text(c, locales.NoPlugins()).TextColor(c.Theme().TextMuted)
		}
		for _, row := range rows {
			ui.Column(c.Key(row.ID)).Gap(6).Children(func() {
				on := row.Enabled
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					if ui.Switch(c, &on).Label(row.Name).Changed() {
						v.C.SetPluginEnabled(row.ID, on)
					}
					ui.Text(c, row.Name).Bold()
				})
				if row.Err != "" {
					ui.Text(c, locales.PluginFailed(row.Name, row.Err)).FontSize(12).TextColor(c.Theme().Danger)
				}
				if on && len(row.Settings.Nodes) > 0 {
					v.pluginSettings(c, row)
				}
				if ui.Button(c, locales.Uninstall()).Label(locales.Uninstall() + " " + row.Name).Clicked() {
					v.C.UninstallPlugin(row.ID)
				}
			})
		}
		if ui.Button(c.Key("discover"), locales.Discover()).Clicked() {
			v.C.Discover()
		}
		for _, a := range v.C.Available() {
			if a.Installed && !a.Update {
				continue
			}
			ui.Row(c.Key("available-" + a.ID)).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					ui.Text(c, a.Name+" "+a.Version).Bold()
					ui.Text(c, a.Description).FontSize(12).TextColor(c.Theme().TextMuted)
				})
				label := locales.Install()
				if a.Update {
					label = locales.Update()
				}
				if ui.Button(c, label).Label(label + " " + a.Name).Clicked() {
					v.C.InstallPlugin(a.ID)
				}
			})
		}
		if p := v.C.PluginProblem(); p != "" {
			ui.Text(c, p).FontSize(12).TextColor(c.Theme().Danger)
		}
	})
}

//nolint:unused // see pluginsSection
func (v *View) pluginSettings(c *ui.Context, row PluginRow) {
	ui.Column(c).Gap(6).Padding(0, 0, 0, 16).Children(func() {
		for i, n := range row.Settings.Nodes {
			c := c.Key(i)
			switch x := n.(type) {
			case protocol.TextNode:
				ui.Text(c, x.Text).FontSize(12)
			case protocol.IconTextNode:
				ui.Text(c, x.Text).FontSize(12)
			case protocol.ButtonNode:
				if ui.Button(c, x.Label).Disabled(x.Loading).Clicked() {
					v.C.PluginInput(row.ID, protocol.Action{ID: x.ID})
				}
			case protocol.ToggleNode:
				val := x.Value
				if ui.Checkbox(c, &val, x.Label).Changed() {
					v.C.PluginInput(row.ID, protocol.Configure{Config: protocol.Configuration{x.Key: protocol.BoolValue(val)}})
				}
			case protocol.IntegerNode:
				val := float64(x.Value)
				ui.Field(c, x.Label, func() {
					if ui.NumberInput(c, &val, float64(x.Min), float64(x.Max), 1).Changed() {
						v.C.PluginInput(row.ID, protocol.Configure{Config: protocol.Configuration{x.Key: protocol.IntValue(int64(val))}})
					}
				})
			case protocol.SelectNode:
				labels := make([]string, len(x.Options))
				current := ""
				for j, o := range x.Options {
					labels[j] = o.Label
					if o.Value == x.Value {
						current = o.Label
					}
				}
				chosen := current
				ui.Field(c, x.Label, func() {
					ui.Select(c, &chosen, labels)
				})
				if chosen != current {
					for _, o := range x.Options {
						if o.Label == chosen {
							v.C.PluginInput(row.ID, protocol.Configure{Config: protocol.Configuration{x.Key: protocol.TextValue(o.Value)}})
						}
					}
				}
			}
		}
	})
}
