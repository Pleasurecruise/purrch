// Package behavior is the cat's state machine. It decides what the cat is
// doing from input, pointer and agent events and an injected clock, and
// publishes it as a Snapshot. It never draws; view/pet draws snapshots.
//
// Every threshold and timing lives in Tuning, filled with the values in
// docs/BEHAVIORS.md. Changing one is a divergence and goes in that file.
package behavior

import "time"

// Tuning holds every behaviour value. They are not user settings.
type Tuning struct {
	PressRelease time.Duration // press pose released this long after the key
	PressMinGap  time.Duration // minimum gap between press poses
	FocusTaps    int
	FocusTapGap  time.Duration

	HeatWindow   time.Duration // window for counting keys per second
	HeatStartKPS float64
	HeatFullKPS  float64
	HeatExponent float64
	HeatFollow   float64       // share of the gap closed each HeatStep
	HeatStep     time.Duration // how often shown heat follows the target

	ScrollRelease time.Duration

	ShakeSpeed     float64 // cursor px per 60 Hz step that counts as shaking
	ShakeEnergy    float64 // energy needed to start
	ShakeDecay     float64 // energy kept per step
	PounceDuration time.Duration
	PounceCrouch   time.Duration
	PounceReturn   time.Duration

	SleepAfter   time.Duration
	SleepRetry   time.Duration
	FallAsleep   time.Duration
	WakeDuration time.Duration

	HeadCenterX, HeadCenterY float64 // head ellipse in the cat's box, as fractions
	HeadRadiusX, HeadRadiusY float64
	LeanX, LeanY             float64 // lean at the edge of the ellipse
	LeanMinChange            float64
	LeanEvery                time.Duration
	PurrStopStill            time.Duration // after the cursor stops moving on the head
	PurrPushEvery            time.Duration // stop timer pushed back at most this often
	PurrStopLeft             time.Duration // after the cursor leaves the head

	DragStart       float64 // px the cursor moves with the button held
	MenuBlockAfter  time.Duration
	PeekOverhangMin float64 // px
	PeekOverhang    float64 // share of the cat's size

	JumpDuration    time.Duration
	JumpRepeat      time.Duration // a reminder starts the jump again this often
	StretchDuration time.Duration
	StretchFadeOut  time.Duration // green overlay starts fading out
	DrinkDuration   time.Duration

	CoverLead     time.Duration // the action starts this long after the window moves
	CoverDuration time.Duration // the covering motion ends at this time
	CoverQueueGap time.Duration // a queued one starts this long after the last ends
	CoverSize     float64       // share of the work area's height

	PeekVisible float64 // share of the cat left on screen
	PeekExitHop time.Duration

	DotsTimeout     time.Duration
	CompleteBubble  time.Duration
	CompleteIgnore  time.Duration
	AttentionBubble time.Duration
	ShortBubble     time.Duration
	FixedMessageMax int

	LongPress      time.Duration
	StartleSpeed   float64
	StartleNear    float64
	StalkSlow      float64
	StalkFast      float64
	StalkNear      float64
	StalkFar       float64
	StalkHold      time.Duration
	GreetAfter     time.Duration
	ContentAfter   time.Duration
	DreamAfter     time.Duration
	DreamMinGap    time.Duration
	DreamMaxGap    time.Duration
	ShakeOffFall   float64
	KneadAfter     time.Duration
	HotHeat        float64
	GroomAfterDrop time.Duration
	GroomChance    float64
	YawnAfter      time.Duration
	BlinkRest      time.Duration
	BlinkNear      float64
	TiltRest       time.Duration
	TiltFar        float64

	FlusterPresses    int
	FlusterWithin     time.Duration
	BouncePresses     int
	BounceWithin      time.Duration
	LookAroundPresses int
	LookAroundWithin  time.Duration
	PerkHold          time.Duration
	HuffClicks        int
	HuffWithin        time.Duration
	ChaseNear         float64
	ChaseFar          float64
	ChaseTurns        float64
	ChaseWithin       time.Duration
	ChaseGap          time.Duration
	NuzzleRest        time.Duration
	LunchFrom         int
	LunchUntil        int
	LunchIdle         time.Duration
	BedtimeFrom       int
	BedtimeUntil      int
	BedtimeEvery      time.Duration
	IdleShowAfter     time.Duration
	IdleShowChance    float64
	JuggleWithin      time.Duration
	CelebrateAfter    time.Duration
	LandingWithin     time.Duration
	DragShakeTurns    int
	DragShakeWithin   time.Duration
	DragShakeSpeed    float64
	FlingSpeed        float64

	Extensions map[Extension]ExtensionTiming

	WanderIdle     time.Duration // no interaction with the cat for this long
	WanderMinEvery time.Duration
	WanderMaxEvery time.Duration
}

// DefaultTuning returns the values of docs/BEHAVIORS.md.
func DefaultTuning() Tuning {
	return Tuning{
		PressRelease: 180 * time.Millisecond,
		PressMinGap:  70 * time.Millisecond,
		FocusTaps:    10,
		FocusTapGap:  110 * time.Millisecond,

		HeatWindow:   1500 * time.Millisecond,
		HeatStartKPS: 4,
		HeatFullKPS:  14,
		HeatExponent: 1.5,
		HeatFollow:   0.10,
		HeatStep:     66 * time.Millisecond,

		ScrollRelease: 360 * time.Millisecond,

		ShakeSpeed:     11.2,
		ShakeEnergy:    2.34,
		ShakeDecay:     0.82,
		PounceDuration: 1100 * time.Millisecond,
		PounceCrouch:   420 * time.Millisecond,
		PounceReturn:   420 * time.Millisecond,

		SleepAfter:   5000 * time.Millisecond,
		SleepRetry:   1000 * time.Millisecond,
		FallAsleep:   820 * time.Millisecond,
		WakeDuration: 620 * time.Millisecond,

		HeadCenterX: 0.40, HeadCenterY: 0.33,
		HeadRadiusX: 0.25, HeadRadiusY: 0.23,
		LeanX: 1.15, LeanY: 0.75,
		LeanMinChange: 0.08,
		LeanEvery:     66 * time.Millisecond,
		PurrStopStill: 420 * time.Millisecond,
		PurrPushEvery: 180 * time.Millisecond,
		PurrStopLeft:  260 * time.Millisecond,

		DragStart:       4,
		MenuBlockAfter:  350 * time.Millisecond,
		PeekOverhangMin: 16,
		PeekOverhang:    0.25,

		JumpDuration:    2220 * time.Millisecond,
		JumpRepeat:      1500 * time.Millisecond,
		StretchDuration: 3000 * time.Millisecond,
		StretchFadeOut:  2100 * time.Millisecond,
		DrinkDuration:   3000 * time.Millisecond,

		CoverLead:     400 * time.Millisecond,
		CoverDuration: 3600 * time.Millisecond,
		CoverQueueGap: 900 * time.Millisecond,
		CoverSize:     0.70,

		PeekVisible: 0.32,
		PeekExitHop: 480 * time.Millisecond,

		DotsTimeout:     180 * time.Second,
		CompleteBubble:  1800 * time.Millisecond,
		CompleteIgnore:  1600 * time.Millisecond,
		AttentionBubble: 5200 * time.Millisecond,
		ShortBubble:     1800 * time.Millisecond,
		FixedMessageMax: 80,

		LongPress:      600 * time.Millisecond,
		StartleSpeed:   28,
		StartleNear:    0.8,
		StalkSlow:      0.4,
		StalkFast:      4,
		StalkNear:      0.7,
		StalkFar:       2.5,
		StalkHold:      600 * time.Millisecond,
		GreetAfter:     2 * time.Minute,
		ContentAfter:   3 * time.Second,
		DreamAfter:     30 * time.Second,
		DreamMinGap:    8 * time.Second,
		DreamMaxGap:    20 * time.Second,
		ShakeOffFall:   120,
		KneadAfter:     5 * time.Second,
		HotHeat:        0.62,
		GroomAfterDrop: 3 * time.Second,
		GroomChance:    0.6,
		YawnAfter:      30 * time.Second,
		BlinkRest:      1500 * time.Millisecond,
		BlinkNear:      0.7,
		TiltRest:       1200 * time.Millisecond,
		TiltFar:        1.8,

		FlusterPresses:    5,
		FlusterWithin:     2 * time.Second,
		BouncePresses:     3,
		BounceWithin:      time.Second,
		LookAroundPresses: 3,
		LookAroundWithin:  1500 * time.Millisecond,
		PerkHold:          1500 * time.Millisecond,
		HuffClicks:        4,
		HuffWithin:        2500 * time.Millisecond,
		ChaseNear:         0.4,
		ChaseFar:          2,
		ChaseTurns:        2,
		ChaseWithin:       4 * time.Second,
		ChaseGap:          300 * time.Millisecond,
		NuzzleRest:        3 * time.Second,
		LunchFrom:         12,
		LunchUntil:        13,
		LunchIdle:         2 * time.Second,
		BedtimeFrom:       23,
		BedtimeUntil:      4,
		BedtimeEvery:      20 * time.Minute,
		IdleShowAfter:     3 * time.Second,
		IdleShowChance:    0.35,
		JuggleWithin:      20 * time.Second,
		CelebrateAfter:    3 * time.Minute,
		LandingWithin:     3 * time.Second,
		DragShakeTurns:    4,
		DragShakeWithin:   1500 * time.Millisecond,
		DragShakeSpeed:    300,
		FlingSpeed:        1500,

		Extensions: map[Extension]ExtensionTiming{
			Spinosaurus: {2600 * time.Millisecond, 0},
			LaoWuMeow:   {1600 * time.Millisecond, 0},
			EarFlick:    {360 * time.Millisecond, 1200 * time.Millisecond},
			Startle:     {700 * time.Millisecond, 4000 * time.Millisecond},
			Stalk:       {2400 * time.Millisecond, 8000 * time.Millisecond},
			Greet:       {1200 * time.Millisecond, 0},
			Content:     {1600 * time.Millisecond, 0},
			Dream:       {600 * time.Millisecond, 0},
			ShakeOff:    {900 * time.Millisecond, 0},
			Paw:         {1400 * time.Millisecond, 0},
			Groom:       {2200 * time.Millisecond, 0},
			Yawn:        {1400 * time.Millisecond, 0},
			SlowBlink:   {1400 * time.Millisecond, 15000 * time.Millisecond},
			HeadTilt:    {1500 * time.Millisecond, 15000 * time.Millisecond},
			Confirm:     {900 * time.Millisecond, 3000 * time.Millisecond},
			Fluster:     {1600 * time.Millisecond, 10000 * time.Millisecond},
			Bounce:      {700 * time.Millisecond, 1500 * time.Millisecond},
			LookAround:  {1600 * time.Millisecond, 8000 * time.Millisecond},
			Perk:        {1200 * time.Millisecond, 5000 * time.Millisecond},
			Huff:        {1800 * time.Millisecond, 10000 * time.Millisecond},
			Chase:       {1800 * time.Millisecond, 10000 * time.Millisecond},
			Nuzzle:      {2000 * time.Millisecond, 20000 * time.Millisecond},
			Morning:     {2400 * time.Millisecond, 0},
			Lunch:       {4000 * time.Millisecond, 0},
			Bedtime:     {2600 * time.Millisecond, 0},
			Chime:       {1600 * time.Millisecond, 0},
			Slump:       {2400 * time.Millisecond, 5000 * time.Millisecond},
			Juggle:      {2400 * time.Millisecond, 60000 * time.Millisecond},
			Celebrate:   {2600 * time.Millisecond, 0},
			Play:        {3600 * time.Millisecond, 30000 * time.Millisecond},
			Daydream:    {3600 * time.Millisecond, 30000 * time.Millisecond},
			Dizzy:       {2000 * time.Millisecond, 0},
			Tumble:      {1200 * time.Millisecond, 0},
			Wobble:      {1400 * time.Millisecond, 3000 * time.Millisecond},
		},

		WanderIdle:     30 * time.Second,
		WanderMinEvery: 20 * time.Second,
		WanderMaxEvery: 60 * time.Second,
	}
}
