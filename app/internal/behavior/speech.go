package behavior

import (
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
)

// SetFixedMessage sets the base bubble; empty removes it. It is cut to the
// limit in runes.
func (m *Machine) SetFixedMessage(text string) {
	m.advance(m.clock.Now())
	r := []rune(text)
	if len(r) > m.t.FixedMessageMax {
		r = r[:m.t.FixedMessageMax]
	}
	if len(r) == 0 {
		m.base = Bubble{}
	} else {
		m.base = Bubble{Kind: BubbleFixed, Text: string(r)}
	}
	m.refreshBubble(m.clock.Now())
}

func (m *Machine) say(now time.Time, b Bubble, d time.Duration) {
	if m.short.Kind == BubbleReminder && now.Before(m.shortUntil) && b.Kind != BubbleReminder {
		return
	}
	b.Until = now.Add(d)
	m.short, m.shortUntil = b, b.Until
	m.refreshBubble(now)
}

func (m *Machine) refreshBubble(now time.Time) {
	if m.short.Kind != NoBubble && now.Before(m.shortUntil) {
		m.s.Bubble = m.short
		return
	}
	m.short = Bubble{}
	m.s.Bubble = m.base
}

// Agent handles an AI agent's state change.
func (m *Machine) Agent(e agent.Event) {
	now := m.clock.Now()
	m.advance(now)
	st := m.agents[e.Agent]
	if st == nil {
		st = &agentState{}
		m.agents[e.Agent] = st
	}
	switch e.State {
	case agent.StateThinking, agent.StateWorking:
		if now.Before(st.ignoreUntil) {
			return
		}
		m.watchAgent(now, st, e)
		m.s.Thinking = true
		m.dotsUntil = now.Add(m.t.DotsTimeout)
	case agent.StateComplete:
		m.s.Thinking = false
		st.ignoreUntil = now.Add(m.t.CompleteIgnore)
		if !m.watchAgent(now, st, e) {
			m.startAction(now, Jump, 1, false)
		}
		m.s.MeowSeq++
		m.say(now, Bubble{Kind: BubbleDone}, m.t.CompleteBubble)
	case agent.StateNotification:
		m.s.AlertSeq++
		m.say(now, Bubble{Kind: BubbleNeedsYou}, m.t.AttentionBubble)
		if m.notifyInPeek && m.s.Peek != NoSide && !m.s.PeekExiting {
			m.peekPopSide = m.s.Peek
			m.peekPopUntil = now.Add(m.t.AttentionBubble)
			m.exitPeek(now)
		}
	case agent.StateError, agent.StateIdle:
		m.s.Thinking = false
		m.watchAgent(now, st, e)
	}
}
