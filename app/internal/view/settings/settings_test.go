package settings

import (
	"image/png"
	"io/fs"
	"os"
	"testing"

	"github.com/Pleasurecruise/purrch/app/assets"
	"github.com/Pleasurecruise/purrch/app/internal/style"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

type fake struct {
	style   string
	sound   bool
	volume  float64
	agents  map[string]bool
	removed bool
	missing Permission
	fixed   bool
	copied  string
	plugins []PluginRow
	sent    []protocol.HostMessage

	discovered bool
	available  []AvailableRow
	installed  []string
}

func (f *fake) Styles() []StyleChoice {
	var out []StyleChoice
	for _, id := range []string{"black", "monthly-salary-cat", "clawd", "capoo"} {
		out = append(out, StyleChoice{ID: id, Name: id, Thumb: thumb(id)})
	}
	out[0].Name, out[1].Name, out[2].Name, out[3].Name = "Black", "Monthly Salary Cat", "Clawd", "Capoo"
	return out
}
func (f *fake) RejectedStyles() []string                      { return nil }
func (f *fake) StylesDir() string                             { return "/styles" }
func (f *fake) Style() string                                 { return f.style }
func (f *fake) SetStyle(id string)                            { f.style = id }
func (f *fake) OpenAtLogin() bool                             { return false }
func (f *fake) SetOpenAtLogin(bool)                           {}
func (f *fake) Sound() (bool, float64)                        { return f.sound, f.volume }
func (f *fake) SetSound(on bool, v float64)                   { f.sound, f.volume = on, v }
func (f *fake) AgentOn(a string) bool                         { return f.agents[a] }
func (f *fake) SetAgent(a string, on bool)                    { f.agents[a] = on }
func (f *fake) RemoveAllHooks()                               { f.removed = true }
func (f *fake) HookProblem() string                           { return "" }
func (f *fake) Permission() Permission                        { return f.missing }
func (f *fake) FixPermission()                                { f.fixed = true }
func (f *fake) CopyCommand(cmd string)                        { f.copied = cmd }
func (f *fake) Plugins() []PluginRow                          { return f.plugins }
func (f *fake) SetPluginEnabled(string, bool)                 {}
func (f *fake) PluginInput(id string, m protocol.HostMessage) { f.sent = append(f.sent, m) }
func (f *fake) PluginProblem() string                         { return "" }
func (f *fake) Discover()                                     { f.discovered = true }
func (f *fake) Available() []AvailableRow                     { return f.available }
func (f *fake) InstallPlugin(id string)                       { f.installed = append(f.installed, id) }
func (f *fake) UninstallPlugin(id string)                     {}

func newFake() *fake {
	return &fake{
		style: "black",
		sound: true, volume: 0.6, agents: map[string]bool{},
	}
}

// The page holds the short list of docs/DESIGN.md and nothing more.
func TestSettingsList(t *testing.T) {
	f := newFake()
	v := &View{C: f}
	tt := ui.NewTester(v.Build, 560, 900)
	for _, want := range []string{"General", "Open at Login", "Sound", "AI Agents", "Claude Code", "Codex"} {
		if !tt.HasText(want) {
			t.Errorf("no %q; texts %q", want, tt.Texts())
		}
	}
	for _, absent := range []string{"Plugins"} {
		if tt.HasText(absent) {
			t.Errorf("%q shown", absent)
		}
	}
	if tt.HasText("Permissions") {
		t.Error("permissions shown while nothing is missing")
	}
	f.missing = macPermission
	tt.Frame()
	if !tt.HasText("Permissions") {
		t.Error("missing permission not shown")
	}
}

var (
	macPermission = Permission{
		Problem: locales.InputMonitoringMissing(),
		Steps:   []string{locales.InputMonitoringStep1(), locales.InputMonitoringStep2()},
	}
	linuxPermission = Permission{
		Problem: locales.InputGroupMissing(),
		Steps:   []string{locales.InputGroupStep1(), locales.InputGroupStep2()},
		Command: "sudo usermod -aG input $USER",
	}
)

func TestPermissionGuide(t *testing.T) {
	f := newFake()
	f.missing = macPermission
	tt := ui.NewTester((&View{C: f}).Build, Width, (&View{C: f}).Height())
	tt.Frame()
	for _, want := range append([]string{"1.", "2.", "Open System Settings"}, macPermission.Steps...) {
		if !tt.HasText(want) {
			t.Errorf("macOS guide lacks %q", want)
		}
	}
	if tt.HasText("Copy Command") {
		t.Error("macOS guide offers a command")
	}
	if err := tt.Click("Open System Settings"); err != nil {
		t.Fatal(err)
	}
	if !f.fixed {
		t.Error("Open System Settings did nothing")
	}

	f = newFake()
	f.missing = linuxPermission
	v := &View{C: f}
	tt = ui.NewTester(v.Build, Width, v.Height())
	tt.Frame()
	if !tt.HasText(linuxPermission.Command) {
		t.Error("the command isn't shown on its own")
	}
	if tt.HasText("Open System Settings") {
		t.Error("Linux guide offers System Settings, which it can't open")
	}
	if err := tt.Click("Copy Command"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.copied != linuxPermission.Command || !tt.HasText("Copied") {
		t.Errorf("copied %q", f.copied)
	}
}

func TestPermissionFirst(t *testing.T) {
	f := newFake()
	f.missing = macPermission
	tt := ui.NewTester((&View{C: f}).Build, Width, (&View{C: f}).Height())
	tt.Frame()
	var perm, style float32 = -1, -1
	for _, a := range tt.AccessAll() {
		switch a.Name {
		case "Open System Settings":
			perm = a.Bounds.Y
		case "Monthly Salary Cat":
			style = a.Bounds.Y
		}
	}
	if perm < 0 || style < 0 || perm > style {
		t.Errorf("permission at %v, styles at %v; a missing permission should come first", perm, style)
	}
}

func TestAgentSwitches(t *testing.T) {
	f := newFake()
	v := &View{C: f}
	tt := ui.NewTester(v.Build, Width, v.Height())
	tt.Frame()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSwitch && a.Name == "Codex" {
			tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
		}
	}
	tt.Frame()
	if !f.agents["codex"] || f.agents["claude"] {
		t.Errorf("agents %v after switching Codex on", f.agents)
	}
	if err := tt.Click("Remove All Hooks"); err != nil {
		t.Fatal(err)
	}
	if !f.removed {
		t.Error("Remove All Hooks did nothing")
	}
}

func TestControlNames(t *testing.T) {
	f := newFake()
	f.plugins = []PluginRow{{ID: "com.purrch.counter", Name: "Counter", Enabled: true, Settings: protocol.PluginView{
		Nodes: []protocol.Node{protocol.ToggleNode{Key: "loud", Label: "Loud"}, protocol.ButtonNode{ID: "reset", Label: "Reset"}},
	}}}
	tt := ui.NewTester((&View{C: f}).Build, 560, 1200)
	for _, a := range tt.AccessAll() {
		switch a.Role {
		case ui.RoleButton, ui.RoleCheckBox, ui.RoleSwitch, ui.RoleSlider, ui.RoleComboBox:
			if a.Name == "" {
				t.Errorf("%v at %v has no name", a.Role, a.Bounds)
			}
		}
	}
}

var thumbs = map[string]ui.ImageSource{}

func thumb(id string) ui.ImageSource {
	if svg, ok := thumbs[id]; ok {
		return svg
	}
	sub, _ := fs.Sub(assets.Styles, "styles")
	s, err := style.Load(sub, id)
	if err != nil {
		panic(err)
	}
	svg, err := s.Thumbnail()
	if err != nil {
		panic(err)
	}
	thumbs[id] = svg
	return svg
}

func TestStyleThumbs(t *testing.T) {
	f := newFake()
	tt := ui.NewTester((&View{C: f}).Build, Width, (&View{C: f}).Height())
	tt.Frame()
	if err := tt.Click("Monthly Salary Cat"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if f.style != "monthly-salary-cat" {
		t.Errorf("style %q after clicking the Monthly Salary Cat thumbnail", f.style)
	}
	if out := os.Getenv("SETTINGS_PNG"); out != "" {
		w, _ := os.Create(out)
		_ = png.Encode(w, tt.Image())
		w.Close()
	}
}

func TestSettingsSize(t *testing.T) {
	for _, missing := range []Permission{{}, macPermission, linuxPermission} {
		f := newFake()
		f.missing = missing
		v := &View{C: f}
		tt := ui.NewTester(v.Build, Width, v.Height())
		tt.Frame()
		bottom := 0
		for _, a := range tt.AccessAll() {
			bottom = max(bottom, int(a.Bounds.Y+a.Bounds.H))
		}
		if bottom > v.Height()-20 || bottom < v.Height()-56 {
			t.Errorf("permission %q: content ends at %d px in a %d px window", missing.Problem, bottom, v.Height())
		}
	}
}
