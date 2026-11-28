package shell

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/desktop"
	"github.com/Pleasurecruise/purrch/app/internal/platform"
	"github.com/Pleasurecruise/purrch/app/internal/view/pet"
	"github.com/Pleasurecruise/purrch/app/internal/world"
	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

func (a *app) openPet() {
	d := mygo.Screen.PrimaryDisplay()
	x := float64(d.WorkArea.X+d.WorkArea.Width) - float64(a.set.Size)*1.5
	y := float64(d.WorkArea.Y + d.WorkArea.Height)
	if a.state.Placed {
		x, y = a.state.FeetX, a.state.FeetY
	}
	a.pet = pet.New(pet.Options{
		Tuning:           a.tuning,
		Brain:            a.brain,
		Window:           windowProxy{a},
		Menu:             a.contextMenu,
		BubbleText:       a.bubbleText,
		EditFixedMessage: a.setFixedMessage,
		PluginAction: func(id, action string) {
			go func() { _ = a.host.Send(id, protocol.Action{ID: action}) }()
		},
		OpenReminders: a.openReminders,
		Cursor: func() (float64, float64, bool) {
			if !platform.CursorKnown() {
				return 0, 0, false
			}
			p := mygo.Screen.CursorScreenPoint()
			return float64(p.X), float64(p.Y), true
		},
	}, float64(a.set.Size), x, y)
	a.showName()
	a.pet.SetReminderButton(a.set.ReminderButton)
	a.pet.SetDisplays(displays())
	a.pet.SetScene(world.BuildScene(displays(), nil))
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         "Purrch",
		Frameless:     true,
		Transparent:   true,
		AlwaysOnTop:   true,
		Panel:         platform.PetPanel,
		SkipTaskbar:   true,
		DisableShadow: true,
		DisableResize: true,
		Width:         10,
		Height:        10,
		X:             int(x),
		Y:             int(y) - 10,
		Content:       ui.View(a.pet.View),
	})
	platform.SetupPetWindow(a.win)
	mygo.Screen.OnDisplaysChanged(func() {
		a.pet.SetDisplays(displays())
		a.pet.SetScene(world.BuildScene(displays(), nil))
		a.win.Invalidate()
	})
}

type windowProxy struct{ a *app }

func (w windowProxy) SetBounds(r mygo.Rectangle) {
	if w.a.win != nil {
		w.a.win.SetBounds(r)
	}
}

func (w windowProxy) SetInputRegion(rs []mygo.Rectangle) {
	if w.a.win != nil {
		w.a.win.SetInputRegion(rs)
	}
}

func displays() []world.Display {
	var out []world.Display
	for _, d := range mygo.Screen.Displays() {
		out = append(out, world.Display{Bounds: rect(d.Bounds), WorkArea: rect(d.WorkArea)})
	}
	return out
}

func rect(r mygo.Rectangle) desktop.Rect {
	return desktop.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}
}

func (a *app) showName() {
	name := ""
	if a.set.ShowCatName {
		name = a.set.CatName
	}
	a.pet.SetName(name)
}

func (a *app) bubbleText(b behavior.Bubble) string {
	text := a.bubbleBody(b)
	if a.set.CatName != "" && text != "" && b.Kind != behavior.BubbleFixed {
		return a.set.CatName + ": " + text
	}
	return text
}

func (a *app) bubbleBody(b behavior.Bubble) string {
	switch b.Kind {
	case behavior.BubbleFixed, behavior.BubbleReminder:
		return b.Text
	case behavior.BubbleDone:
		if a.set.UserName != "" {
			return locales.BubbleDoneNamed(a.set.UserName)
		}
		return locales.BubbleDone()
	case behavior.BubbleNeedsYou:
		if a.set.UserName != "" {
			return locales.BubbleNeedsYouNamed(a.set.UserName)
		}
		return locales.BubbleNeedsYou()
	case behavior.BubbleFocusOver:
		return locales.BubbleFocusOver()
	case behavior.BubbleBreakOver:
		return locales.BubbleBreakOver()
	}
	return ""
}

func (a *app) setFixedMessage(text string) {
	a.set.FixedMessage = text
	a.saveSettings()
	a.brain.Machine(func(m *behavior.Machine) { m.SetFixedMessage(text) })
}
