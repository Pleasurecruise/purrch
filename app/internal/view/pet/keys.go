package pet

import "time"

// Keyframes and timings of docs/BEHAVIORS.md.

var (
	breathKeys   = []key{{0, 0}, {0.5, 1}, {1, 0}}
	tailKeys     = []key{{0, 0}, {0.35, 5}, {0.75, -3}, {1, 0}}
	whiskerKeys  = []key{{0, 1}, {0.90, 1}, {0.92, 1.06}, {0.94, 1}, {0.96, 1.06}, {1, 1}}
	earLeftKeys  = []key{{0, 0}, {0.88, 0}, {0.90, -10}, {0.92, 0}, {0.94, -10}, {1, 0}}
	earRightKeys = []key{{0, 0}, {0.78, 0}, {0.80, 10}, {0.82, 0}, {0.84, 10}, {1, 0}}
	blinkKeys    = []key{{0, 1}, {0.96, 1}, {0.975, 0.1}, {1, 1}}
)

const (
	breathPeriod   = 3500 * time.Millisecond
	tailPeriod     = 4 * time.Second
	whiskerPeriod  = 8 * time.Second
	earLeftPeriod  = 11 * time.Second
	earRightPeriod = 13 * time.Second
	blinkPeriod    = 4 * time.Second
)

var (
	purrWhiskerKeys = []key{{0, 0}, {0.5, 0.6}, {1, 0}}
	purrFaceKeys    = []key{{0, 0}, {0.5, 0.2}, {1, 0}}
	purrTailKeys    = []key{{0, -5}, {0.5, 12}, {1, -5}}
	kneadKeys       = []key{{0, 0}, {0.5, 1}, {1, 0}}
)

const (
	purrWhiskerPeriod = 700 * time.Millisecond
	purrFacePeriod    = 1800 * time.Millisecond
	purrTailPeriod    = 400 * time.Millisecond
	kneadPeriod       = 600 * time.Millisecond
	purrEyeClose      = 220 * time.Millisecond
	sleepEyeClose     = 240 * time.Millisecond
)

var huntWiggleKeys = []key{{0, 0}, {0.25, -1}, {0.75, 1}, {1, 0}}

const (
	huntWigglePeriod = 680 * time.Millisecond
	huntTailDelay    = 120 * time.Millisecond
	huntPupilScale   = 1.33
	pupilTransition  = 240 * time.Millisecond
)

var (
	tongueKeys      = []key{{0, 0.2}, {0.4, 1.1}, {0.75, 1.7}, {1, 0.2}}
	tongueAlphaKeys = []key{{0, 0}, {0.4, 1}, {0.75, 1}, {1, 0}}
)

const (
	drinkLean      = 700 * time.Millisecond
	tongueDelay    = 500 * time.Millisecond
	tonguePeriod   = 660 * time.Millisecond
	bowlIn         = 320 * time.Millisecond
	drinkPupilDown = 1.6
)

var (
	stretchKeys     = []key{{0, 0}, {0.3, 1}, {0.7, 1}, {1, 0}}
	stretchEyeKeys  = []key{{0, 0}, {0.25, 0}, {0.3, 1}, {0.7, 1}, {0.75, 0}, {1, 0}}
	stretchShiverAt = []float64{0.30, 0.33, 0.36, 0.39, 0.42, 0.45, 0.48, 0.51, 0.54, 0.57, 0.60, 0.63, 0.66, 0.70}
	stretchShiver   = []vec{
		{0, 0},
		{-0.4, 0.2},
		{0.3, -0.3},
		{-0.3, 0.3},
		{0.4, -0.2},
		{-0.2, 0.4},
		{0.3, 0.2},
		{-0.4, -0.1},
		{0.2, 0.3},
		{-0.3, -0.3},
		{0.4, 0.1},
		{-0.2, -0.4},
		{0.3, 0.3},
		{0, 0},
	}
)

var stretchParts = map[string]stretchPart{
	"leg-fl":     {vec{4, 8.7}, 51, 0.69},
	"leg-fr":     {vec{2, 9.7}, 51, 0.69},
	"leg-rl":     {vec{7, -2}, 0, 1},
	"leg-rr":     {vec{7, -2}, 0, 1},
	"body":       {vec{5, 1}, 0, 1},
	"head-group": {vec{5, 4}, 0, 1},
	"tail":       {vec{1, -2}, -10, 1},
}

const (
	paperStart      = 17.0
	paperEnd        = 32.5
	paperFull       = 32.5
	paperUnroll     = 220 * time.Millisecond
	paperFrame      = 50 * time.Millisecond
	pawPeriod       = 280 * time.Millisecond
	pulseEvery      = 820 * time.Millisecond
	earPulse        = 280 * time.Millisecond
	tailPulse       = 360 * time.Millisecond
	speedPulse      = 420 * time.Millisecond
	speedPulseDelay = 240 * time.Millisecond
)

var (
	pawAKeys         = []key{{0, 0}, {0.5, -18}, {1, 0}}
	pawBKeys         = []key{{0, 0}, {0.5, 18}, {1, 0}}
	scrollEarKeys    = []key{{0, 0}, {0.5, 1}, {1, 0}}
	speedAlphaAKeys  = []key{{0, 0}, {0.2, 1}, {0.65, 1}, {1, 0}}
	speedAlphaBKeys  = []key{{0, 0}, {0.2, 1}, {0.7, 1}, {1, 0}}
	speedMoveAKeys   = []key{{0, -2}, {1, 5}}
	speedMoveBKeys   = []key{{0, 1}, {1, 7}}
	scrollEarDegrees = 7.0
	scrollTailDegree = 12.0
)

var (
	jumpFrontKeys = []key{{0, 0}, {0.25, 14}, {0.5, 0}, {0.75, -10}, {1, 0}}
	jumpRearKeys  = []key{{0, 0}, {0.25, -7}, {0.5, 0}, {0.75, 6}, {1, 0}}
)

const (
	jumpFrontPeriod = 320 * time.Millisecond
	jumpRearPeriod  = 420 * time.Millisecond
)

var peekHopKeys = []key{{0, 0.08}, {0.34, -0.18}, {0.62, 0.03}, {0.78, -0.05}, {1, 0}}

var peekPaws = map[string]vec{"leg-fr": {48 * 0.98, 3 * 0.98}, "leg-fl": {52 * 0.98, 26 * 0.98}}

const (
	steamPeriod  = 2 * time.Second
	heartPeriod  = 1400 * time.Millisecond
	zzzPeriod    = 3 * time.Second
	heatQuantum  = 0.05
	heatStep     = 66 * time.Millisecond
	stretchHeat  = 0.12
	stretchGreen = 0.42
)

var (
	floatAlphaKeys = []key{{0, 0}, {0.18, 1}, {0.62, 1}, {1, 0}}
	heartMoveX     = []key{{0, 0}, {0.18, 0}, {0.62, 2.5}, {1, 4.5}}
	heartMoveY     = []key{{0, 0}, {0.18, -3.5}, {0.62, -11}, {1, -17}}
	heartScale     = []key{{0, 0.55}, {0.18, 1}, {0.62, 0.9}, {1, 0.65}}
	zzzAlphaKeys   = []key{{0, 0}, {0.16, 1}, {0.58, 1}, {1, 0}}
	zzzMoveX       = []key{{0, 0}, {0.16, 0}, {0.58, 2.5}, {1, 5}}
	zzzMoveY       = []key{{0, 0}, {0.16, -2.5}, {0.58, -10.5}, {1, -17.5}}
	zzzScale       = []key{{0, 0.62}, {0.16, 1}, {0.58, 0.92}, {1, 0.66}}
	steamMoveKeys  = []key{{0, 0}, {0.4, -0.8}, {0.7, -1.5}, {1, -2.2}}
	steamScaleKeys = []key{{0, 0.4}, {0.4, 1.3}, {0.7, 1}, {1, 0.5}}
	steamAlphaKeys = []key{{0, 1}, {0.4, 1}, {0.7, 0.8}, {1, 0}}
)

var (
	hopKeys     = []key{{0, 0}, {0.5, 1}, {1, 0}}
	thinkAlpha  = []key{{0, 0.25}, {0.25, 0.25}, {0.5, 1}, {0.75, 0.45}, {1, 0.45}}
	thinkLift   = []key{{0, 0}, {0.25, 0}, {0.5, -2}, {0.75, 0}, {1, 0}}
	bubblePopIn = 210 * time.Millisecond
	hopPeriod   = 420 * time.Millisecond
	hopRuns     = 4
	hopPx       = -18.0
	hopScale    = 0.04
	thinkPeriod = 1050 * time.Millisecond
	thinkDelay  = 160 * time.Millisecond
)

const (
	fidgetGapMin      = 7 * time.Second
	fidgetGapSpread   = 8
	fidgetRuns        = 2
	spriteBlend       = 180 * time.Millisecond
	spriteBreath      = 2600 * time.Millisecond
	spriteSleepBreath = 3600 * time.Millisecond
	spriteHang        = 40.0
	balloonPixel      = 1.9
	balloonRise       = 18.0
	balloonDrift      = 24.0
	propSize          = 15.0
	propEase          = 0.2
)
