package shell

import (
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/assets"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
	"github.com/Pleasurecruise/purrch/app/internal/store"
	"github.com/Pleasurecruise/purrch/app/locales"
)

func (a *app) contextMenu(m *ui.Menu) {
	if m.Item(locales.MoveToCenter()).Chosen() {
		d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
		a.pet.MoveTo(float64(d.WorkArea.X+d.WorkArea.Width/2), float64(d.WorkArea.Y+d.WorkArea.Height/2))
	}
	if m.Item(locales.Wander()).Checked(a.set.Wander).Chosen() {
		a.set.Wander = !a.set.Wander
		on := a.set.Wander
		a.brain.Machine(func(m *behavior.Machine) { m.SetWander(on) })
		a.saveSettings()
	}
	m.Submenu(locales.PeekMode(), func(m *ui.Menu) {
		if m.Item(locales.PeekLeft()).Chosen() {
			a.command(behavior.CmdPeekLeft)
		}
		if m.Item(locales.PeekRight()).Chosen() {
			a.command(behavior.CmdPeekRight)
		}
		if m.Item(locales.PeekExit()).Disabled(a.snap.Peek == behavior.NoSide).Chosen() {
			a.command(behavior.CmdExitPeek)
		}
		m.Separator()
		if m.Item(locales.NotifyInPeek()).Checked(a.set.NotifyInPeek).Chosen() {
			a.set.NotifyInPeek = !a.set.NotifyInPeek
			on := a.set.NotifyInPeek
			a.brain.Machine(func(m *behavior.Machine) { m.SetNotifyInPeek(on) })
			a.saveSettings()
		}
	})
	m.Submenu(locales.Size(), func(m *ui.Menu) {
		i := slices.IndexFunc(store.Sizes, func(s int) bool { return s >= a.set.Size })
		if i < 0 {
			i = len(store.Sizes) - 1
		}
		if m.Item(locales.Smaller()).Disabled(i == 0).Chosen() {
			a.setSize(store.Sizes[i-1])
		}
		if m.Item(locales.Larger()).Disabled(i == len(store.Sizes)-1).Chosen() {
			a.setSize(store.Sizes[i+1])
		}
		if m.Item(locales.ResetSize()).Chosen() {
			a.setSize(100)
		}
	})
	m.Separator()
	m.Submenu(locales.BreakStretch(), func(m *ui.Menu) {
		if m.Item(locales.StretchNow()).Chosen() {
			a.command(behavior.CmdStretch)
		}
		m.Submenu(locales.AutoStretch(), func(m *ui.Menu) {
			for _, choice := range []struct {
				label   string
				minutes int
			}{{locales.Off(), 0}, {locales.EveryHour(), 60}, {locales.EveryHourHalf(), 90}, {locales.EveryTwoHours(), 120}} {
				if m.Item(choice.label).Radio(a.set.StretchEvery == choice.minutes).Chosen() {
					a.set.StretchEvery = choice.minutes
					every := time.Duration(choice.minutes) * time.Minute
					a.brain.Do(func(_ *behavior.Machine, s *routine.Scheduler) { s.StretchEvery = every })
					a.saveSettings()
				}
			}
		})
	})
	if m.Item(locales.DrinkWater()).Chosen() {
		a.command(behavior.CmdDrink)
	}
	if m.Item(locales.JumpNow()).Chosen() {
		a.command(behavior.CmdJump)
	}
	m.Separator()
	m.Submenu(locales.Name(), func(m *ui.Menu) {
		if m.Item(locales.YourName()).Chosen() {
			a.prompt(locales.YourName(), a.set.UserName, 0, func(v string) { a.set.UserName = v; a.saveSettings() })
		}
		if m.Item(locales.CatName()).Chosen() {
			a.prompt(locales.CatName(), a.set.CatName, 0, func(v string) { a.set.CatName = v; a.saveSettings(); a.showName() })
		}
		if m.Item(locales.ShowCatName()).Checked(a.set.ShowCatName).Chosen() {
			a.set.ShowCatName = !a.set.ShowCatName
			a.saveSettings()
			a.showName()
		}
	})
	if m.Item(locales.FixedMessage()).Chosen() {
		a.prompt(locales.FixedMessage(), a.set.FixedMessage, a.tuning.FixedMessageMax, a.setFixedMessage)
	}
	m.Submenu(locales.Reminders(), func(m *ui.Menu) {
		if m.Item(locales.OpenReminders()).Chosen() {
			a.openReminders()
		}
		if m.Item(locales.ShowReminderButton()).Checked(a.set.ReminderButton).Chosen() {
			a.set.ReminderButton = !a.set.ReminderButton
			a.saveSettings()
			a.pet.SetReminderButton(a.set.ReminderButton)
		}
	})
	a.pomodoroMenu(m)
	m.Separator()
	m.Submenu(locales.Sound(), func(m *ui.Menu) {
		m.Submenu(locales.Volume(), func(m *ui.Menu) {
			for _, v := range []float64{0.25, 0.5, 0.75, 1} {
				label := i18n.FormatNumber(mygo.App.Locale(), v, i18n.NumberOptions{Percent: true})
				if m.Item(label).Radio(a.set.SoundOn && a.set.Volume == v).Chosen() {
					a.setSound(true, v)
				}
			}
		})
		if m.Item(locales.Mute()).Checked(!a.set.SoundOn).Chosen() {
			a.setSound(!a.set.SoundOn, a.set.Volume)
		}
	})
	if m.Item(locales.OpenAtLogin()).Checked(mygo.App.OpenAtLogin()).Chosen() {
		_ = mygo.App.SetOpenAtLogin(!mygo.App.OpenAtLogin())
	}
	m.Submenu(locales.AgentMonitoring(), func(m *ui.Menu) {
		for _, ag := range agents {
			if m.Item(ag.name).Checked(a.set.Agents[ag.id]).Chosen() {
				a.setAgent(ag.id, !a.set.Agents[ag.id])
			}
		}
	})
	m.Separator()
	if m.Item(locales.Settings()).Chosen() {
		a.openSettings()
	}
	if m.Item(locales.CheckForUpdates()).Chosen() {
		go a.updater.Check(a.ctx, true)
	}
	if m.Item(locales.Quit()).Chosen() {
		mygo.App.Quit()
	}
}

var agents = []struct{ id, name string }{{"claude", "Claude Code"}, {"codex", "Codex"}}

func (a *app) pomodoroMenu(m *ui.Menu) {
	p := a.pomodoro
	do := func(f func(p *routine.Pomodoro, now time.Time)) {
		a.brain.Do(func(_ *behavior.Machine, s *routine.Scheduler) {
			f(&s.Pomodoro, time.Now())
			copied := s.Pomodoro
			a.win.Update(func() { a.pomodoro = copied; a.refreshBadges() })
		})
	}
	m.Submenu(locales.Pomodoro(), func(m *ui.Menu) {
		if m.Item(locales.Start()).Disabled(p.Phase != routine.Idle).Chosen() {
			do(func(p *routine.Pomodoro, now time.Time) { p.Start(now) })
			a.command(behavior.CmdFocusStarted)
		}
		if m.Item(locales.Pause()).Disabled(p.Phase == routine.Idle || p.Paused).Chosen() {
			do(func(p *routine.Pomodoro, now time.Time) { p.Pause(now) })
		}
		if m.Item(locales.Resume()).Disabled(!p.Paused).Chosen() {
			do(func(p *routine.Pomodoro, now time.Time) { p.Resume(now) })
		}
		if m.Item(locales.Reset()).Disabled(p.Phase == routine.Idle).Chosen() {
			do(func(p *routine.Pomodoro, _ time.Time) { p.Reset() })
		}
		m.Separator()
		lengths := func(label string, choices []int, current int, set func(*store.PomodoroLengths, int)) {
			apply := func(n int) {
				set(&a.set.Pomodoro, n)
				a.saveSettings()
				l := a.set.Pomodoro
				do(func(p *routine.Pomodoro, _ time.Time) { p.Lengths = l })
			}
			m.Submenu(label, func(m *ui.Menu) {
				preset := false
				for _, n := range choices {
					preset = preset || current == n
					if m.Item(locales.Minutes(n)).Radio(current == n).Chosen() {
						apply(n)
					}
				}
				if m.Item(locales.CustomMinutes()).Radio(!preset).Chosen() {
					a.prompt(label, strconv.Itoa(current), 0, func(v string) {
						if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 && n <= 240 {
							apply(n)
						}
					})
				}
			})
		}
		lengths(locales.FocusTime(), []int{15, 25, 45, 60}, a.set.Pomodoro.Focus, func(l *store.PomodoroLengths, n int) { l.Focus = n })
		lengths(locales.BreakTime(), []int{5, 10, 15}, a.set.Pomodoro.Break, func(l *store.PomodoroLengths, n int) { l.Break = n })
	})
}

func (a *app) command(c behavior.Command) {
	a.brain.Machine(func(m *behavior.Machine) { m.Do(c) })
}

func (a *app) setSize(px int) {
	a.set.Size = px
	a.pet.SetSize(float64(px))
	a.saveSettings()
}

func (a *app) setSound(on bool, volume float64) {
	a.set.SoundOn, a.set.Volume = on, volume
	a.sounds.Set(on, volume)
	a.saveSettings()
}

func (a *app) setAgent(id string, on bool) {
	a.set.Agents[id] = on
	a.saveSettings()
	a.startAgents()
}

func (a *app) setShown(on bool) {
	if on {
		a.win.Show()
	} else {
		a.win.Hide()
	}
	if a.host != nil {
		go a.host.SetPaused(!on)
	}
}

func (a *app) makeTray() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: locales.ShowCat(), Click: func(*mygo.MenuItem, *mygo.Window) { a.setShown(true) }},
		{Label: locales.HideCat(), Click: func(*mygo.MenuItem, *mygo.Window) { a.setShown(false) }},
		mygo.Separator(),
		{Label: locales.Settings(), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		mygo.Separator(),
		{Label: locales.Quit(), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	if a.tray != nil {
		a.tray.SetMenu(menu)
		return
	}
	png, err := assets.TrayIcon(36, true)
	if err != nil {
		log.Printf("tray icon: %v", err)
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: png, IconIsTemplate: true, ToolTip: "Purrch", Menu: menu})
	if err != nil {
		return
	}
	a.tray = tray
}
