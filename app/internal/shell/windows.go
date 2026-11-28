package shell

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
	"github.com/Pleasurecruise/purrch/app/internal/store"
	"github.com/Pleasurecruise/purrch/app/internal/view/settings"
	"github.com/Pleasurecruise/purrch/app/locales"
)

func (a *app) openSettings() {
	if a.settingsWin != nil {
		a.settingsWin.SetContentSize(settings.Width, a.settingsView.Height())
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	a.settingsView = &settings.View{C: controller{a}}
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title: locales.SettingsTitle(), Width: settings.Width, Height: a.settingsView.Height(),
		UseContentSize: true, DisableResize: true, Content: ui.View(a.settingsView.Build),
	})
	a.settingsWin.OnClosed(func() { a.settingsWin = nil })
}

func (a *app) prompt(label, value string, limit int, save func(string)) {
	var w *mygo.Window
	p := &settings.Prompt{Label: label, Value: value, Limit: limit, Save: func(v string) {
		save(v)
		w.Close()
	}, Cancel: func() { w.Close() }}
	if limit > 0 {
		p.Hint = locales.FixedMessageHint()
	}
	w = mygo.NewWindow(mygo.WindowOptions{Title: label, Width: 380, Height: 130, DisableResize: true, Content: ui.View(p.Build)})
}

func (a *app) openReminders() {
	r := &settings.Reminders{List: slices.Clone(a.set.Reminders), Changed: func(list []store.Reminder) {
		a.set.Reminders = list
		a.saveSettings()
		a.brain.Do(func(_ *behavior.Machine, s *routine.Scheduler) { s.Reminders = list })
	}}
	mygo.NewWindow(mygo.WindowOptions{Title: locales.RemindersTitle(), Width: 620, Height: 420, StateKey: "reminders", Content: ui.View(r.Build)})
}
