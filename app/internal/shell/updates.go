package shell

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/update"
	"github.com/Pleasurecruise/purrch/app/locales"
)

const updateEvery = 6 * time.Hour

type feed struct{}

type release struct{ u *mygo.Update }

type updatePrompt struct{}

func (feed) Check(ctx context.Context) (update.Release, error) {
	u, err := mygo.Updater.Check(ctx)
	switch {
	case errors.Is(err, mygo.ErrUpdatesDisabled):
		return nil, nil
	case err != nil:
		return nil, err
	case u == nil:
		return nil, nil
	}
	return release{u}, nil
}

func (r release) Version() string { return r.u.Version }

func (r release) Install(ctx context.Context) error { return r.u.Install(ctx, nil) }

func (updatePrompt) Ready(version string) bool {
	res, _ := mygo.Dialog.Message(mygo.MessageOptions{
		Message: locales.UpdateReady(version), Buttons: []string{locales.Restart(), locales.Cancel()},
	})
	return res.Button == 0
}

func (updatePrompt) UpToDate() {
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{Message: locales.UpdateNone()})
}

func (updatePrompt) Failed(err error) {
	_, _ = mygo.Dialog.Message(mygo.MessageOptions{Message: err.Error()})
}

func (a *app) newUpdater() *update.Checker {
	return update.New(update.Options{
		Source:  feed{},
		Prompt:  updatePrompt{},
		Every:   updateEvery,
		Restart: func() { mygo.App.Relaunch() },
		Skipped: func() (v string) {
			mygo.RunOnMain(func() { v = a.state.SkippedUpdate })
			return v
		},
		Skip: func(v string) {
			mygo.RunOnMain(func() {
				a.state.SkippedUpdate = v
				a.saveState()
			})
		},
	})
}
