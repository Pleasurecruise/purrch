// Package settings is the settings window: one short page, only what can't
// live in the context menu (docs/DESIGN.md, Settings Window).
package settings

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

// StyleChoice is a style the user can pick.
type StyleChoice struct {
	ID, Name string
	Thumb    ui.ImageSource
}

// PluginRow is an installed plugin.
type PluginRow struct {
	ID, Name string
	Enabled  bool
	Settings protocol.PluginView
	Err      string
}

// AvailableRow is a plugin the catalog (or, in development builds, the
// local folder) offers.
type AvailableRow struct {
	ID, Name, Description, Version string
	Installed, Update              bool
}

// Permission is a missing permission.
type Permission struct {
	Problem string
	Steps   []string
	Command string
}

// Controller is what the settings window changes. The app implements it;
// every method runs on the main thread.
type Controller interface {
	Styles() []StyleChoice
	RejectedStyles() []string
	StylesDir() string
	Style() string
	SetStyle(id string)

	OpenAtLogin() bool
	SetOpenAtLogin(on bool)
	Sound() (on bool, volume float64)
	SetSound(on bool, volume float64)

	AgentOn(agent string) bool
	SetAgent(agent string, on bool)
	RemoveAllHooks()
	HookProblem() string

	Permission() Permission
	FixPermission()
	CopyCommand(cmd string)

	Plugins() []PluginRow
	SetPluginEnabled(id string, on bool)
	PluginInput(id string, msg protocol.HostMessage)
	PluginProblem() string
	Discover()
	Available() []AvailableRow
	InstallPlugin(id string)
	UninstallPlugin(id string)
}

// View is the settings window's content.
type View struct {
	C      Controller
	copied bool
}

// Build draws the page.
func (v *View) Build(c *ui.Context) {
	ui.Column(c).Fill().Padding(20).Gap(20).Children(func() {
		v.permissionSection(c)
		v.styleSection(c)
		v.generalSection(c)
		v.agentsSection(c)
		ui.Text(c, locales.StylesFolder(v.C.StylesDir())).FontSize(11).
			TextColor(c.Theme().TextMuted).Selectable()
	})
}

// Width is the window's content width.
const Width = 420

// Height is the window's content height.
func (v *View) Height() int {
	switch p := v.C.Permission(); {
	case p.Command != "":
		return height + permissionCommandHeight
	case p.Problem != "":
		return height + permissionHeight
	}
	return height
}

const height, permissionHeight, permissionCommandHeight = 640, 198, 224

func card(c *ui.Context, title string, action func(), rows ...func()) {
	ui.Column(c.Key("card-" + title)).Gap(6).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(12).Bold().TextColor(c.Theme().TextMuted).Grow(1)
			if action != nil {
				action()
			}
		})
		ui.Column(c).Background(c.Theme().Surface).Border(1, c.Theme().Border).Radius(10).Children(func() {
			for i, row := range rows {
				if i > 0 {
					ui.Divider(c.Key(i))
				}
				row()
			}
		})
	})
}

func row(c *ui.Context, key, label string, control func()) {
	ui.Row(c.Key(key)).Padding(10, 14).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Grow(1)
		control()
	})
}

func (v *View) styleSection(c *ui.Context) {
	choices := v.C.Styles()
	var current StyleChoice
	for _, s := range choices {
		if s.ID == v.C.Style() {
			current = s
		}
	}
	ui.Column(c.Key("style")).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).AlignSelf(ui.Stretch).Padding(16).Radius(10).Background(c.Theme().Surface).
			Border(1, c.Theme().Border).AlignItems(ui.Center).Gap(6).Children(func() {
			if current.Thumb != nil {
				ui.Image(c, current.Thumb).Size(110, 100)
			}
			ui.Text(c, current.Name).FontSize(15).Bold()
		})
		ui.Row(c.Key("thumbs")).Gap(8).Wrap().Children(func() {
			for _, s := range choices {
				if s.Thumb == nil {
					continue
				}
				edge := ui.Transparent
				if s.ID == current.ID {
					edge = c.Theme().Accent
				}
				tile := ui.Box(c.Key("thumb-"+s.ID)).Size(40, 40).Radius(10).Border(2, edge).
					Center().Label(s.Name)
				tile.Children(func() { ui.Image(c, s.Thumb).Size(32, 29) })
				if tile.Clicked() && s.ID != current.ID {
					v.C.SetStyle(s.ID)
				}
			}
		})
		for _, problem := range v.C.RejectedStyles() {
			ui.Text(c, problem).FontSize(12).TextColor(c.Theme().Danger)
		}
	})
}

func (v *View) generalSection(c *ui.Context) {
	on, volume := v.C.Sound()
	card(c, locales.General(), nil,
		func() {
			row(c, "login", locales.OpenAtLogin(), func() {
				login := v.C.OpenAtLogin()
				if ui.Switch(c, &login).Label(locales.OpenAtLogin()).Changed() {
					v.C.SetOpenAtLogin(login)
				}
			})
		},
		func() {
			row(c, "sound", locales.SoundOn(), func() {
				if ui.Switch(c, &on).Label(locales.SoundOn()).Changed() {
					v.C.SetSound(on, volume)
				}
			})
		},
		func() {
			row(c, "volume", locales.Volume(), func() {
				if ui.Slider(c, &volume, 0, 1).Label(locales.Volume()).Disabled(!on).Width(160).Changed() {
					v.C.SetSound(on, volume)
				}
			})
		},
	)
}

func (v *View) permissionSection(c *ui.Context) {
	p := v.C.Permission()
	if p.Problem == "" {
		return
	}
	card(c, locales.Permissions(), nil, func() {
		ui.Column(c.Key("permission")).Padding(12, 14).Gap(10).Children(func() {
			ui.Text(c, p.Problem).Bold().Selectable()
			for i, step := range p.Steps {
				ui.Row(c.Key(fmt.Sprint("step-", i))).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprint(i+1, ".")).TextColor(c.Theme().TextMuted)
					ui.Text(c, step).Grow(1).Selectable()
				})
				if i == 0 && p.Command != "" {
					ui.Text(c.Key("command"), p.Command).Font("monospace").Selectable().
						Padding(8, 10).Radius(6).Background(c.Theme().Background)
				}
			}
			if p.Command != "" {
				label := locales.CopyCommand()
				if v.copied {
					label = locales.CommandCopied()
				}
				if ui.PrimaryButton(c.Key("copy"), label).Clicked() {
					v.C.CopyCommand(p.Command)
					v.copied = true
				}
				return
			}
			if ui.PrimaryButton(c, locales.Grant()).Clicked() {
				v.C.FixPermission()
			}
		})
	})
}

var agents = []struct{ id, name string }{{"claude", "Claude Code"}, {"codex", "Codex"}}

func (v *View) agentsSection(c *ui.Context) {
	rows := make([]func(), 0, len(agents)+1)
	for _, a := range agents {
		rows = append(rows, func() {
			row(c, a.id, a.name, func() {
				on := v.C.AgentOn(a.id)
				if ui.Switch(c, &on).Label(a.name).Changed() {
					v.C.SetAgent(a.id, on)
				}
			})
		})
	}
	rows = append(rows, func() {
		ui.Column(c.Key("hooks")).Padding(10, 14).Gap(6).Children(func() {
			if ui.Button(c, locales.RemoveAllHooks()).Clicked() {
				v.C.RemoveAllHooks()
			}
			if p := v.C.HookProblem(); p != "" {
				ui.Text(c, p).FontSize(12).TextColor(c.Theme().TextMuted)
			}
		})
	})
	card(c, locales.AiAgents(), nil, rows...)
}
