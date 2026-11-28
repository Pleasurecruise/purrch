package world

import (
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/desktop"
)

// Params are the surface values of docs/BEHAVIORS.md (Surfaces extension).
type Params struct {
	Gravity        float64
	MaxFall        float64
	DriftDecay     float64
	SquashX        float64
	SquashY        float64
	SquashIn       time.Duration
	SquashOut      time.Duration
	MinSquash      float64
	WalkSpeed      float64
	WalkRamp       time.Duration
	StepCycle      time.Duration
	TurnSquash     float64
	TurnTime       time.Duration
	Crouch         time.Duration
	LeapAcross     float64
	LeapUp         float64
	RiseMin        float64
	JumpUp         float64
	JumpChance     float64
	SideJumpChance float64
	DropChance     float64
	CursorStop     float64
	SurfaceLevel   float64
}

// DefaultParams returns the starting values in docs/BEHAVIORS.md.
func DefaultParams() Params {
	return Params{
		Gravity: 2400, MaxFall: 1800, DriftDecay: 0.9,
		SquashX: 1.08, SquashY: 0.9, SquashIn: 80 * time.Millisecond, SquashOut: 160 * time.Millisecond,
		MinSquash: 24,
		WalkSpeed: 60, WalkRamp: 200 * time.Millisecond, StepCycle: 500 * time.Millisecond,
		TurnSquash: 0.85, TurnTime: 160 * time.Millisecond, Crouch: 200 * time.Millisecond,
		LeapAcross: 120, LeapUp: 80, RiseMin: 20, JumpUp: 1.5, JumpChance: 0.35, SideJumpChance: 0.5, DropChance: 0.5,
		CursorStop: 40, SurfaceLevel: 2,
	}
}

// Floor is a horizontal surface the cat can stand on.
type Floor struct {
	Y, X0, X1 float64
	Window    int
}

// Wall is a vertical edge the cat can climb.
type Wall struct {
	X, Y0, Y1 float64
	Faces     float64
	Window    int
}

// Display is a screen's bounds and work area, in DIPs.
type Display struct {
	Bounds, WorkArea desktop.Rect
}

// Scene is every surface at one moment.
type Scene struct {
	Floors  []Floor
	Walls   []Wall
	Work    []desktop.Rect
	Windows []desktop.Rect
}

// Mode is what the feet are doing.
type Mode uint8

// The modes.
const (
	Resting Mode = iota
	Falling
	Walking
	Leaping
	Held
	Fixed
)
