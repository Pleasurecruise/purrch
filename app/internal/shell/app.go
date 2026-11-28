package shell

import (
	"context"
	"log"
	"log/slog"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/brain"
	"github.com/Pleasurecruise/purrch/app/internal/platform"
	"github.com/Pleasurecruise/purrch/app/internal/plugin"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
	"github.com/Pleasurecruise/purrch/app/internal/sound"
	"github.com/Pleasurecruise/purrch/app/internal/store"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/update"
	"github.com/Pleasurecruise/purrch/app/internal/view/pet"
	"github.com/Pleasurecruise/purrch/app/internal/view/settings"
	"github.com/Pleasurecruise/purrch/app/locales"
	"github.com/Pleasurecruise/purrch/sdk/protocol"
)

type app struct {
	props   map[string]map[string]style.Prop
	updater *update.Checker
	ctx     context.Context
	cancel  context.CancelFunc
	store   *store.Store
	set     store.Settings
	state   store.State

	tuning   behavior.Tuning
	brain    *brain.Brain
	snap     behavior.Snapshot
	pet      *pet.Pet
	win      *mygo.Window
	tray     *mygo.Tray
	sounds   *sound.Player
	pomodoro routine.Pomodoro

	styles   []*style.Style
	rejected []string

	inputFix    platform.InputFix
	hookProblem string
	hookPort    int
	agentStop   context.CancelFunc

	host          *plugin.Host
	pluginOutputs map[string]protocol.PluginOutput
	pluginErrs    map[string]string
	pluginProblem string

	available    map[string]available
	settingsWin  *mygo.Window
	settingsView *settings.View
	saveMu       sync.Mutex
}

func (a *app) start() {
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.tuning = behavior.DefaultTuning()
	if mygo.App.ChosenLocale() != "" {
		mygo.App.SetLocale("")
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err == nil {
		a.store, err = store.Open(dir)
	}
	if err == nil {
		a.set, err = a.store.LoadSettings()
	}
	if err == nil {
		a.state, err = a.store.LoadState()
	}
	if err != nil {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{Type: mygo.MessageError, Message: locales.SettingsLoadFailed(err.Error())})
		mygo.App.Quit()
		return
	}
	a.sounds = sound.NewPlayer()
	a.sounds.Set(a.set.SoundOn, a.set.Volume)
	a.pomodoro.Lengths = a.set.Pomodoro
	a.loadStyles()

	a.brain = brain.New()
	a.openPet()
	a.applyStyle()

	m := behavior.New(a.tuning, brain.Clock{}, uint64(time.Now().UnixNano()))
	m.SetWander(a.set.Wander)
	m.SetNotifyInPeek(a.set.NotifyInPeek)
	m.SetFixedMessage(a.set.FixedMessage)
	m.SetReduceMotion(mygo.Theme.Preferences().ReduceMotion)
	sched := &routine.Scheduler{
		Reminders: a.set.Reminders, StretchEvery: time.Duration(a.set.StretchEvery) * time.Minute,
		Pomodoro: routine.Pomodoro{Lengths: a.set.Pomodoro},
	}
	go a.brain.Run(a.ctx, m, sched, func(s behavior.Snapshot) { a.win.Update(func() { a.show(s) }) })
	mygo.Theme.OnUpdated(func() {
		reduce := mygo.Theme.Preferences().ReduceMotion
		a.brain.Machine(func(m *behavior.Machine) { m.SetReduceMotion(reduce) })
	})

	a.startInput()
	a.startScene()
	a.startAgents()
	a.startPlugins()
	a.makeTray()
	mygo.App.OnLocaleChanged(func(string) {
		a.makeTray()
		if a.host != nil {
			go a.host.SetLocale(mygo.App.Locale())
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quit() })
	a.updater = a.newUpdater()
	go a.updater.Run(a.ctx)
}

func (a *app) quit() {
	x, y := a.pet.Feet()
	a.state.FeetX, a.state.FeetY, a.state.Placed = x, y, true
	a.saveState()
	if a.host != nil {
		a.host.Close()
	}
	a.cancel()
}

func (a *app) show(s behavior.Snapshot) {
	prev := a.snap
	a.snap = s
	a.pet.SetSnapshot(s)
	logChange(prev, s)
	a.sounds.Purring(s.Purring)
	if s.MeowSeq != prev.MeowSeq {
		a.sounds.Meow()
	}
	if s.AlertSeq != prev.AlertSeq {
		a.sounds.Chime()
	}
	if s.ExtensionSeq != prev.ExtensionSeq {
		switch s.LastExtension {
		case behavior.Spinosaurus:
			a.sounds.Roar()
		case behavior.LaoWuMeow:
			a.sounds.LaoWu()
		case behavior.Greet:
			a.sounds.Meow()
		}
	}
}

func (a *app) saveSettings() {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if err := a.store.SaveSettings(a.set); err != nil {
		log.Printf("save settings: %v", err)
	}
}

func (a *app) saveState() {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if err := a.store.SaveState(a.state); err != nil {
		log.Printf("save state: %v", err)
	}
}

func logChange(prev, s behavior.Snapshot) {
	if !slog.Default().Enabled(context.Background(), slog.LevelDebug) {
		return
	}
	if s.Action != prev.Action {
		slog.Debug("action", "from", prev.Action, "to", s.Action)
	}
	if s.Sleep != prev.Sleep {
		slog.Debug("sleep", "from", prev.Sleep, "to", s.Sleep)
	}
	if s.Extension != prev.Extension {
		slog.Debug("extension", "from", prev.Extension, "to", s.Extension)
	}
	if s.Cover != prev.Cover || s.Peek != prev.Peek {
		slog.Debug("place", "cover", s.Cover, "peek", s.Peek)
	}
	if s.Purring != prev.Purring || s.Pouncing != prev.Pouncing || s.Dragging != prev.Dragging {
		slog.Debug("touch", "purring", s.Purring, "pouncing", s.Pouncing, "dragging", s.Dragging)
	}
}
