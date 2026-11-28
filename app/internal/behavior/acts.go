package behavior

import "github.com/Pleasurecruise/purrch/app/internal/act"

var extensionActs = map[Extension]act.Act{
	Spinosaurus: act.Spinosaurus,
	LaoWuMeow:   act.LaoWu,
	EarFlick:    act.EarFlick,
	Startle:     act.Startle,
	Stalk:       act.Stalk,
	Greet:       act.Greet,
	Content:     act.Content,
	Dream:       act.Dream,
	ShakeOff:    act.ShakeOff,
	Groom:       act.Groom,
	Yawn:        act.Yawn,
	SlowBlink:   act.SlowBlink,
	HeadTilt:    act.HeadTilt,
	Paw:         act.Paw,
	Confirm:     act.Confirm,
	Fluster:     act.Fluster,
	Bounce:      act.Bounce,
	LookAround:  act.LookAround,
	Perk:        act.Perk,
	Huff:        act.Huff,
	Chase:       act.Chase,
	Nuzzle:      act.Nuzzle,
	Morning:     act.Morning,
	Lunch:       act.Lunch,
	Bedtime:     act.Bedtime,
	Chime:       act.Chime,
	Slump:       act.Slump,
	Juggle:      act.Juggle,
	Celebrate:   act.Celebrate,
	Play:        act.Play,
	Daydream:    act.Daydream,
	Dizzy:       act.Dizzy,
	Tumble:      act.Tumble,
	Wobble:      act.Wobble,
}

var bubbleActs = map[BubbleKind]act.Act{
	BubbleDone:      act.Done,
	BubbleNeedsYou:  act.NeedsYou,
	BubbleReminder:  act.Reminder,
	BubbleFocusOver: act.FocusOver,
	BubbleBreakOver: act.BreakOver,
}

// Body reports how the cat's body moves. Moving blocks sleep, pounces and
// actions, and wakes a sleeper.
func (m *Machine) Body(b Body) {
	m.advance(m.clock.Now())
	was := m.moving
	m.s.Body = b
	m.moving = b.Walking || b.Airborne
	if m.moving && !was {
		m.s.Pressing, m.s.Scrolling = false, false
		m.stopPurr()
		m.endPounce(m.s.Now)
		if m.s.Sleep == FallingAsleep || m.s.Sleep == Asleep {
			m.noteInput(m.s.Now)
		}
	}
	m.s.Act = m.currentAct()
}

func (m *Machine) currentAct() act.Act {
	s, b := m.s, m.s.Body
	switch {
	case s.Dragging:
		return act.Held
	case b.Rising:
		return act.Rise
	case s.Action == Jump || b.Crouching:
		return act.Jump
	case b.Airborne && !m.trig.droppedAt.IsZero():
		return act.Dropped
	case b.Airborne:
		return act.Fall
	case s.Action == Stretch:
		return act.Stretch
	case s.Action == Drink:
		return act.Drink
	case extensionActs[s.Extension] != "":
		return extensionActs[s.Extension]
	case (s.Sleep == FallingAsleep || s.Sleep == Asleep) && s.Thinking:
		return act.Doze
	case s.Sleep == FallingAsleep || s.Sleep == Asleep:
		return act.Sleep
	case s.Peek != NoSide && !s.PeekExiting:
		return act.Peek
	case b.Walking && b.Facing == Left:
		return act.WalkLeft
	case b.Walking:
		return act.WalkRight
	case bubbleActs[s.Bubble.Kind] != "":
		return bubbleActs[s.Bubble.Kind]
	case s.Purring && s.Now.Sub(s.PurrSince) >= m.t.KneadAfter:
		return act.Knead
	case s.Purring:
		return act.Purr
	case s.Pouncing:
		return act.Pounce
	case s.Pressing && s.Heat >= m.t.HotHeat:
		return act.TypingHot
	case s.Pressing:
		return act.Typing
	case s.Scrolling:
		return act.Scroll
	case s.Thinking:
		return act.Thinking
	}
	return act.Idle
}
