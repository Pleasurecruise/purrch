package behavior

import "time"

// Do runs a command.
func (m *Machine) Do(c Command) {
	now := m.clock.Now()
	m.advance(now)
	m.lastTouch = now
	switch c {
	case CmdJump:
		m.startAction(now, Jump, 1, false)
	case CmdStretch:
		if !m.s.ReduceMotion {
			m.startAction(now, Stretch, 1, false)
		}
	case CmdDrink:
		m.requestCover(now, coverRequest{action: Drink, runs: 1})
	case CmdPeekLeft:
		m.enterPeek(Left)
	case CmdPeekRight:
		m.enterPeek(Right)
	case CmdExitPeek:
		m.exitPeek(now)
	case CmdFocusStarted:
		if !m.s.Dragging && m.s.Action != Stretch {
			m.focusTaps, m.focusTapAt = m.t.FocusTaps, now
		}
	}
}

// Remind fires a reminder: the motion as a covering motion, and the
// reminder bubble.
func (m *Machine) Remind(kind ReminderKind, text string) {
	now := m.clock.Now()
	m.advance(now)
	bubble := Bubble{Kind: BubbleReminder, Text: text}
	switch kind {
	case RemindDrink:
		m.requestCover(now, coverRequest{action: Drink, runs: 1, bubble: bubble})
	case RemindStretch:
		m.requestCover(now, coverRequest{action: Stretch, runs: 1, bubble: bubble})
	case RemindJump:
		m.startAction(now, Jump, 3, true)
		m.say(now, bubble, m.t.AttentionBubble)
	}
	m.s.AlertSeq++
}

// PomodoroEnded shows that a focus or break period is over.
func (m *Machine) PomodoroEnded(focusOver bool) {
	now := m.clock.Now()
	m.advance(now)
	kind := BubbleBreakOver
	if focusOver {
		kind = BubbleFocusOver
	}
	m.say(now, Bubble{Kind: kind}, m.t.AttentionBubble)
	m.s.AlertSeq++
}

func (m *Machine) startAction(now time.Time, a Action, runs int, openEyes bool) {
	if m.s.Cover != NotCovering || m.s.Dragging || m.moving || (m.s.Action == a && now.Before(m.actionUntil)) {
		return
	}
	m.noteInput(now)
	m.s.Action = a
	m.s.ActionSince = now
	m.s.ActionRuns = runs
	m.s.OpenEyes = openEyes
	m.actionUntil = now.Add(m.t.runsDuration(a, runs))
	m.stopPurr()
	m.endPounce(now)
}

func (m *Machine) requestCover(now time.Time, r coverRequest) {
	if m.s.ReduceMotion {
		if r.action == Drink {
			m.startAction(now, Drink, 1, false)
		}
		if r.bubble.Kind != NoBubble {
			m.say(now, r.bubble, m.t.AttentionBubble)
		}
		return
	}
	if m.s.Cover != NotCovering || now.Before(m.cover.nextAt) {
		m.coverQueue = append(m.coverQueue, r)
		return
	}
	m.startCover(now, r)
}

func (m *Machine) startCover(now time.Time, r coverRequest) {
	m.cover = coverState{
		request:   r,
		actionAt:  now.Add(m.t.CoverLead),
		endAt:     now.Add(m.t.CoverDuration),
		peekAfter: m.s.Peek,
	}
	m.s.Peek, m.s.PeekExiting = NoSide, false
	m.s.Cover = Covering
	m.s.CoverSince = now
	m.s.Action = NoAction
	m.stopPurr()
	if r.bubble.Kind != NoBubble {
		m.say(now, r.bubble, m.t.AttentionBubble)
	}
}

func (m *Machine) cancelCover(now time.Time) {
	if m.s.Cover != Covering {
		return
	}
	m.endCover(now)
}

func (m *Machine) endCover(now time.Time) {
	if m.s.Action == Drink {
		m.endDrink(now)
	}
	m.s.Action = NoAction
	m.s.Cover = Uncovering
	m.s.CoverSince = now
	m.cover.doneAt = now.Add(m.t.CoverLead)
	m.cover.nextAt = now.Add(m.t.CoverQueueGap)
}

func (m *Machine) advanceCover(now time.Time) {
	for range 4 {
		before := m.s.Cover
		m.stepCover(now)
		if m.s.Cover == before {
			return
		}
	}
}

func (m *Machine) stepCover(now time.Time) {
	switch m.s.Cover {
	case Covering:
		r := m.cover.request
		if m.s.Action == NoAction && !now.Before(m.cover.actionAt) && now.Before(m.cover.endAt) {
			m.s.Action = r.action
			m.s.ActionSince = m.cover.actionAt
			m.s.ActionRuns = r.runs
			m.s.OpenEyes = r.openEyes
		}
		if !now.Before(m.cover.endAt) {
			m.endCover(m.cover.endAt)
		}
	case Uncovering:
		if !now.Before(m.cover.doneAt) {
			m.s.Cover = NotCovering
			if m.cover.peekAfter != NoSide {
				m.enterPeek(m.cover.peekAfter)
			}
		}
	}
	if m.s.Cover == NotCovering && len(m.coverQueue) > 0 && !now.Before(m.cover.nextAt) {
		next := m.coverQueue[0]
		m.coverQueue = m.coverQueue[1:]
		m.startCover(now, next)
	}
}

// ActionDuration is how long an action runs once.
func (t Tuning) ActionDuration(a Action) time.Duration {
	switch a {
	case Jump:
		return t.JumpDuration
	case Stretch:
		return t.StretchDuration
	case Drink:
		return t.DrinkDuration
	}
	return 0
}

func (t Tuning) runsDuration(a Action, runs int) time.Duration {
	if a == Jump && runs > 1 {
		return time.Duration(runs-1)*t.JumpRepeat + t.JumpDuration
	}
	return t.ActionDuration(a) * time.Duration(max(runs, 1))
}
