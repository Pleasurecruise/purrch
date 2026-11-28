package shell

import (
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/desktop"
	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
	"github.com/Pleasurecruise/purrch/app/internal/platform"
	"github.com/Pleasurecruise/purrch/app/internal/view/settings"
	"github.com/Pleasurecruise/purrch/app/internal/world"
)

func (a *app) startInput() {
	go a.listen(false)
	known := platform.CursorKnown()
	go input.SampleCursor(a.ctx, func() (float64, float64) {
		p := mygo.Screen.CursorScreenPoint()
		return float64(p.X), float64(p.Y)
	}, func(s input.CursorSample, dx, dy float64) {
		a.brain.CursorStep(dx, dy)
		if dx != 0 || dy != 0 {
			a.win.Update(func() { a.pet.SetCursor(s.X, s.Y, known) })
		}
	})
}

func (a *app) listen(retry bool) {
	edges, err := input.Hook{}.Listen(a.ctx)
	if err != nil {
		fix := platform.InputProblem(err)
		log.Printf("input: %v", err)
		if retry && fix != platform.NoFix {
			mygo.App.Relaunch()
			return
		}
		mygo.RunOnMain(func() {
			a.inputFix = fix
			if fix != platform.NoFix {
				a.openSettings()
			}
		})
		if fix == platform.InputMonitoring {
			a.awaitInput()
		}
		return
	}
	input.Forward(a.ctx, edges, a.brain.Input, func(f input.Frame) {
		if a.host != nil {
			a.host.Input(f)
		}
		if f.Kind == inputhook.ButtonDown {
			p := mygo.Screen.CursorScreenPoint()
			a.win.Update(func() { a.pet.GlobalClick(float64(p.X), float64(p.Y)) })
		}
	})
}

func (a *app) awaitInput() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for !platform.InputGranted() {
		select {
		case <-a.ctx.Done():
			return
		case <-t.C:
		}
	}
	mygo.RunOnMain(func() {
		a.inputFix = platform.NoFix
		if a.settingsWin != nil {
			a.settingsWin.SetContentSize(settings.Width, a.settingsView.Height())
			a.settingsWin.Invalidate()
		}
	})
	a.listen(true)
}

func (a *app) startScene() {
	go func() {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-t.C:
			}
			var need bool
			mygo.RunOnMain(func() { need = a.pet.NeedsScene() })
			if !need {
				continue
			}
			rects, err := desktop.Windows(a.ctx)
			if err != nil && !errors.Is(err, desktop.ErrUnsupported) {
				continue
			}
			a.win.Update(func() { a.pet.SetScene(world.BuildScene(displays(), rects)) })
		}
	}()
}
