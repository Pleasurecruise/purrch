// Package act is the registry of interactions: every one the cat can
// perform, grouped by category. A style performs each one.
package act

import "slices"

// Act is one interaction.
type Act string

// Category groups acts.
type Category string

// Group is a category and its acts.
type Group struct {
	Category Category
	Acts     []Act
}

// The categories.
const (
	Life    Category = "life"
	Input   Category = "input"
	Touch   Category = "touch"
	Move    Category = "move"
	Agent   Category = "agent"
	Routine Category = "routine"
)

// The acts.
const (
	Idle      Act = "idle"
	Sleep     Act = "sleep"
	Dream     Act = "dream"
	Yawn      Act = "yawn"
	Greet     Act = "greet"
	Stretch   Act = "stretch"
	Drink     Act = "drink"
	Groom     Act = "groom"
	Content   Act = "content"
	SlowBlink Act = "slow-blink"
	HeadTilt  Act = "head-tilt"
	EarFlick  Act = "ear-flick"
	Morning   Act = "morning"
	Lunch     Act = "lunch"
	Bedtime   Act = "bedtime"
	Chime     Act = "chime"
	Play      Act = "play"
	Daydream  Act = "daydream"

	Typing     Act = "typing"
	TypingHot  Act = "typing-hot"
	Scroll     Act = "scroll"
	Pounce     Act = "pounce"
	Stalk      Act = "stalk"
	Startle    Act = "startle"
	Confirm    Act = "confirm"
	Fluster    Act = "fluster"
	Bounce     Act = "bounce"
	LookAround Act = "look-around"
	Perk       Act = "perk"

	Purr        Act = "purr"
	Knead       Act = "knead"
	Held        Act = "held"
	LaoWu       Act = "lao-wu"
	Spinosaurus Act = "spinosaurus"
	Huff        Act = "huff"
	Chase       Act = "chase"
	Nuzzle      Act = "nuzzle"

	WalkLeft  Act = "walk-left"
	WalkRight Act = "walk-right"
	Jump      Act = "jump"
	Rise      Act = "rise"
	Fall      Act = "fall"
	ShakeOff  Act = "shake-off"
	Peek      Act = "peek"
	Paw       Act = "paw"
	Dizzy     Act = "dizzy"
	Tumble    Act = "tumble"
	Wobble    Act = "wobble"
	Dropped   Act = "dropped"

	Thinking  Act = "thinking"
	Done      Act = "done"
	NeedsYou  Act = "needs-you"
	Slump     Act = "slump"
	Doze      Act = "doze"
	Juggle    Act = "juggle"
	Celebrate Act = "celebrate"

	Reminder  Act = "reminder"
	FocusOver Act = "focus-over"
	BreakOver Act = "break-over"
)

// Groups is every act, by category.
var Groups = []Group{
	{Life, []Act{
		Idle, Sleep, Dream, Yawn, Greet, Stretch, Drink, Groom, Content, SlowBlink, HeadTilt, EarFlick,
		Morning, Lunch, Bedtime, Chime, Play, Daydream,
	}},
	{Input, []Act{Typing, TypingHot, Scroll, Pounce, Stalk, Startle, Confirm, Fluster, Bounce, LookAround, Perk}},
	{Touch, []Act{Purr, Knead, Held, LaoWu, Spinosaurus, Huff, Chase, Nuzzle}},
	{Move, []Act{WalkLeft, WalkRight, Jump, Rise, Fall, ShakeOff, Peek, Paw, Dizzy, Tumble, Wobble, Dropped}},
	{Agent, []Act{Thinking, Done, NeedsYou, Slump, Doze, Juggle, Celebrate}},
	{Routine, []Act{Reminder, FocusOver, BreakOver}},
}

// All lists every act.
func All() []Act {
	var out []Act
	for _, g := range Groups {
		out = append(out, g.Acts...)
	}
	return out
}

// CategoryOf is the category of an act, or "" for an unknown one.
func CategoryOf(a Act) Category {
	for _, g := range Groups {
		if slices.Contains(g.Acts, a) {
			return g.Category
		}
	}
	return ""
}
