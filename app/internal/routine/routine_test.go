package routine

import (
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/store"
)

var t0 = time.Date(2026, 11, 27, 9, 0, 0, 0, time.Local)

func TestStretchTimer(t *testing.T) {
	s := Scheduler{StretchEvery: time.Hour}
	if len(s.Due(t0)) != 0 || len(s.Due(t0.Add(59*time.Minute))) != 0 {
		t.Fatal("stretch before an hour")
	}
	if got := s.Due(t0.Add(time.Hour)); len(got) != 1 || got[0].Kind != Stretch {
		t.Errorf("no stretch at an hour: %v", got)
	}
}

func TestReminders(t *testing.T) {
	s := Scheduler{Reminders: []store.Reminder{
		{ID: "water", Message: "Water", Action: "drink", Every: 30, On: true},
		{ID: "lunch", Message: "Lunch", Action: "jump", At: "12:00", On: true},
		{ID: "off", Every: 1, On: false},
	}}
	s.Due(t0)
	if got := s.Due(t0.Add(30 * time.Minute)); len(got) != 1 || got[0].Reminder.ID != "water" {
		t.Errorf("at 30 min: %v", got)
	}
	noon := time.Date(2026, 11, 27, 12, 0, 20, 0, time.Local)
	got := s.Due(noon)
	found := false
	for _, f := range got {
		found = found || f.Reminder.ID == "lunch"
	}
	if !found {
		t.Errorf("lunch did not fire: %v", got)
	}
	for _, f := range s.Due(noon.Add(10 * time.Second)) {
		if f.Reminder.ID == "lunch" {
			t.Error("lunch fired twice")
		}
	}
}

func TestPomodoro(t *testing.T) {
	p := Pomodoro{Lengths: store.PomodoroLengths{Focus: 25, Break: 5}}
	p.Start(t0)
	if p.Label(t0) != "25:00" {
		t.Errorf("label %s", p.Label(t0))
	}
	p.Pause(t0.Add(10 * time.Minute))
	p.Resume(t0.Add(20 * time.Minute))
	if left := p.Left(t0.Add(20 * time.Minute)); left != 15*time.Minute {
		t.Errorf("left after pause %v", left)
	}
	s := Scheduler{Pomodoro: p}
	if got := s.Due(t0.Add(35 * time.Minute)); len(got) != 1 || got[0].Kind != FocusOver {
		t.Fatalf("focus end: %v", got)
	}
	if got := s.Due(t0.Add(40 * time.Minute)); len(got) != 1 || got[0].Kind != BreakOver {
		t.Fatalf("break end: %v", got)
	}
	if s.Pomodoro.Phase != Idle {
		t.Error("not idle after the break")
	}
}
