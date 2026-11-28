// Package update keeps the app current: it checks for a newer release on
// start and every few hours, installs it, and asks once per version
// whether to restart.
package update

import (
	"context"
	"sync"
	"time"
)

// Release is a newer version found by a Source.
type Release interface {
	Version() string
	Install(ctx context.Context) error
}

// Source finds a newer release, or nil when the app is up to date.
type Source interface {
	Check(ctx context.Context) (Release, error)
}

// Prompt is how the user hears about updates.
type Prompt interface {
	Ready(version string) (restart bool)
	UpToDate()
	Failed(err error)
}

// Options are the checker's collaborators.
type Options struct {
	Source  Source
	Prompt  Prompt
	Every   time.Duration
	Restart func()
	Skipped func() string
	Skip    func(version string)
}

// Checker checks one release at a time.
type Checker struct {
	o    Options
	mu   sync.Mutex
	busy bool
}

// New makes a checker.
func New(o Options) *Checker { return &Checker{o: o} }

// Run checks now and then every o.Every until ctx ends.
func (c *Checker) Run(ctx context.Context) {
	c.Check(ctx, false)
	t := time.NewTicker(c.o.Every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.Check(ctx, false)
		}
	}
}

// Check looks for a release. A loud check is the user's: it reports being up
// to date or failing, and offers a version the user skipped before.
func (c *Checker) Check(ctx context.Context, loud bool) {
	c.mu.Lock()
	if c.busy {
		c.mu.Unlock()
		return
	}
	c.busy = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.busy = false
		c.mu.Unlock()
	}()

	r, err := c.o.Source.Check(ctx)
	switch {
	case err != nil:
		if loud {
			c.o.Prompt.Failed(err)
		}
		return
	case r == nil:
		if loud {
			c.o.Prompt.UpToDate()
		}
		return
	case !loud && r.Version() == c.o.Skipped():
		return
	}
	if err := r.Install(ctx); err != nil {
		if loud {
			c.o.Prompt.Failed(err)
		}
		return
	}
	if c.o.Prompt.Ready(r.Version()) {
		c.o.Restart()
		return
	}
	c.o.Skip(r.Version())
}
