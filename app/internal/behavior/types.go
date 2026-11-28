package behavior

import (
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

type coverRequest struct {
	action   Action
	runs     int
	openEyes bool
	bubble   Bubble
}

type coverState struct {
	request   coverRequest
	actionAt  time.Time
	endAt     time.Time
	doneAt    time.Time
	nextAt    time.Time
	peekAfter Side
}

type agentState struct {
	ignoreUntil  time.Time
	workingSince time.Time
	lastWork     time.Time
}

type burst struct{ times []time.Time }

type triggerState struct {
	deletes, spaces, tabs, clicks burst
	controlSince                  time.Time
	over                          bool
	nuzzled                       bool
	chaseAngle, chaseTurn         float64
	chaseAt, chaseFrom            time.Time
	day, lunchDay                 time.Time
	morningAt, bedtimeNext        time.Time
	chimed                        time.Time
	idleShown                     bool
	juggleNext                    time.Time
	celebrateAt                   time.Time
	shakenAt, flungAt, droppedAt  time.Time
}

// Command is an action from the context menu, the tray or a timer.
type Command uint8

// ReminderKind is what a reminder makes the cat do.
type ReminderKind uint8

// The commands.
const (
	CmdJump Command = iota + 1
	CmdStretch
	CmdDrink
	CmdPeekLeft
	CmdPeekRight
	CmdExitPeek
	CmdFocusStarted
)

// The reminder kinds.
const (
	RemindDrink ReminderKind = iota + 1
	RemindStretch
	RemindJump
)

// SleepPhase is where the cat is between awake and asleep.
type SleepPhase uint8

// The sleep phases.
const (
	Awake SleepPhase = iota
	FallingAsleep
	Asleep
	Waking
)

// Action is a one-off motion with a timeline.
type Action uint8

// The actions.
const (
	NoAction Action = iota
	Jump
	Stretch
	Drink
)

// Extension is one of Purrch's own interactions (docs/BEHAVIORS.md,
// Extensions).
type Extension uint8

// The extensions.
const (
	NoExtension Extension = iota
	Spinosaurus
	LaoWuMeow
	EarFlick
	Startle
	Stalk
	Greet
	Content
	Dream
	ShakeOff
	Paw
	Groom
	Yawn
	SlowBlink
	HeadTilt
	Confirm
	Fluster
	Bounce
	LookAround
	Perk
	Huff
	Chase
	Nuzzle
	Morning
	Lunch
	Bedtime
	Chime
	Slump
	Juggle
	Celebrate
	Play
	Daydream
	Dizzy
	Tumble
	Wobble
)

// ExtensionTiming is how long an extension plays and rests after.
type ExtensionTiming struct {
	Duration time.Duration
	Rest     time.Duration
}

// ExtensionArt names the art an extension needs, for those that need some.
var ExtensionArt = map[Extension]string{Spinosaurus: "spinosaurus"}

// Side is a screen edge.
type Side int8

// The sides.
const (
	NoSide Side = 0
	Left   Side = -1
	Right  Side = 1
)

// CoverPhase is the stage of a covering motion.
type CoverPhase uint8

// The covering phases.
const (
	NotCovering CoverPhase = iota
	Covering
	Uncovering
)

// BubbleKind tells what a bubble says.
type BubbleKind uint8

// The bubble kinds.
const (
	NoBubble BubbleKind = iota
	BubbleFixed
	BubbleDone
	BubbleNeedsYou
	BubbleReminder
	BubbleFocusOver
	BubbleBreakOver
)

// Bubble is the one speech bubble shown.
type Bubble struct {
	Kind  BubbleKind
	Text  string
	Until time.Time
}

// Body is how the cat's body moves through the world, as the view reports it.
type Body struct {
	Walking   bool
	Facing    Side
	Airborne  bool
	Rising    bool
	Crouching bool
}

// Snapshot is what the cat is doing, read-only, for the view.
type Snapshot struct {
	Now  time.Time
	Act  act.Act
	Body Body

	Pressing    bool
	PressSide   Side
	Scrolling   bool
	ScrollSince time.Time
	Heat        float64

	Sleep      SleepPhase
	SleepSince time.Time
	SleepFrom  float64

	Purring   bool
	LeanX     float64
	LeanY     float64
	PurrSince time.Time

	Pouncing    bool
	PounceSince time.Time
	PounceEnded time.Time

	Dragging    bool
	MenuBlocked bool

	Action      Action
	ActionSince time.Time
	ActionRuns  int
	OpenEyes    bool
	Cover       CoverPhase
	CoverSince  time.Time

	Peek          Side
	PeekExitSince time.Time
	PeekExiting   bool

	Thinking bool
	Bubble   Bubble

	Extension      Extension
	ExtensionSince time.Time
	ExtensionSide  Side
	ExtensionKind  uint8
	ExtensionSeq   uint64
	LastExtension  Extension

	MeowSeq  uint64
	AlertSeq uint64

	Wander uint64

	ReduceMotion bool
}
