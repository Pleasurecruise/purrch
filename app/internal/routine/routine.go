// Package routine keeps time for the user's reminders, the break stretch
// timer and the pomodoro. It says what is due; behavior decides how the cat
// shows it.
package routine

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/store"
)

// Kind is what fired.
type Kind uint8

// The kinds of firings.
const (
	Reminder Kind = iota + 1
	Stretch
	FocusOver
	BreakOver
)

// Fire is one thing due now.
type Fire struct {
	Kind     Kind
	Reminder store.Reminder
}

// Phase is the pomodoro's period.
type Phase uint8

// The pomodoro phases.
const (
	Idle Phase = iota
	Focus
	Break
)

// Pomodoro is the focus timer.
type Pomodoro struct {
	Phase   Phase
	Paused  bool
	endsAt  time.Time
	left    time.Duration
	Lengths store.PomodoroLengths
}

// Start begins a focus period.
func (p *Pomodoro) Start(now time.Time) {
	p.Phase, p.Paused = Focus, false
	p.endsAt = now.Add(time.Duration(p.Lengths.Focus) * time.Minute)
}

// Pause stops the clock.
func (p *Pomodoro) Pause(now time.Time) {
	if p.Phase == Idle || p.Paused {
		return
	}
	p.Paused = true
	p.left = p.endsAt.Sub(now)
}

// Resume starts the clock again.
func (p *Pomodoro) Resume(now time.Time) {
	if !p.Paused {
		return
	}
	p.Paused = false
	p.endsAt = now.Add(p.left)
}

// Reset goes back to idle.
func (p *Pomodoro) Reset() { *p = Pomodoro{Lengths: p.Lengths} }

// Left is the time left in the period.
func (p *Pomodoro) Left(now time.Time) time.Duration {
	switch {
	case p.Phase == Idle:
		return 0
	case p.Paused:
		return p.left
	}
	return max(0, p.endsAt.Sub(now))
}

// Label is the countdown, as 24:59.
func (p *Pomodoro) Label(now time.Time) string {
	left := p.Left(now).Round(time.Second)
	return fmt.Sprintf("%02d:%02d", int(left.Minutes()), int(left.Seconds())%60)
}

func (p *Pomodoro) step(now time.Time) (Kind, bool) {
	if p.Phase == Idle || p.Paused || now.Before(p.endsAt) {
		return 0, false
	}
	if p.Phase == Focus {
		p.Phase = Break
		p.endsAt = p.endsAt.Add(time.Duration(p.Lengths.Break) * time.Minute)
		return FocusOver, true
	}
	p.Phase = Idle
	return BreakOver, true
}

// Scheduler finds what is due.
type Scheduler struct {
	Reminders    []store.Reminder
	StretchEvery time.Duration
	Pomodoro     Pomodoro

	lastStretch time.Time
	lastFired   map[string]time.Time
}

// Due returns what fired since the last call, at now.
func (s *Scheduler) Due(now time.Time) []Fire {
	if s.lastFired == nil {
		s.lastFired = map[string]time.Time{}
	}
	var out []Fire
	if s.lastStretch.IsZero() {
		s.lastStretch = now
	}
	if s.StretchEvery > 0 && now.Sub(s.lastStretch) >= s.StretchEvery {
		s.lastStretch = now
		out = append(out, Fire{Kind: Stretch})
	}
	for _, r := range s.Reminders {
		if r.On && s.reminderDue(r, now) {
			s.lastFired[r.ID] = now
			out = append(out, Fire{Kind: Reminder, Reminder: r})
		}
	}
	if k, ok := s.Pomodoro.step(now); ok {
		out = append(out, Fire{Kind: k})
	}
	return out
}

func (s *Scheduler) reminderDue(r store.Reminder, now time.Time) bool {
	last, fired := s.lastFired[r.ID]
	if r.At != "" {
		h, m, ok := clock(r.At)
		if !ok {
			return false
		}
		at := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
		return !now.Before(at) && now.Sub(at) < time.Minute && (!fired || last.Before(at))
	}
	if r.Every <= 0 {
		return false
	}
	if !fired {
		s.lastFired[r.ID] = now
		return false
	}
	return now.Sub(last) >= time.Duration(r.Every)*time.Minute
}

func clock(s string) (h, m int, ok bool) {
	hs, ms, found := strings.Cut(s, ":")
	if !found {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(hs)
	m, err2 := strconv.Atoi(ms)
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}
