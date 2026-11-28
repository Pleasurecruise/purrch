package pet

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/world"
)

type vec struct{ x, y float64 }

type xform struct {
	move   vec
	rotate float64
	sx, sy float64
	hidden bool
	alpha  float64
}

type frame struct {
	pose     style.PoseID
	layers   map[string]xform
	whole    xform
	mirror   bool
	heat     float64
	green    float64
	steam    float64
	hearts   bool
	zzz      bool
	dots     bool
	held     bool
	lift     float64
	chain    *chain
	moving   bool
	canvases *canvases
	jumpPx   float64
	peekHop  float64
}

type motionState struct {
	gaze        gaze
	idleWeight  float64
	chain       chain
	lift        float64
	rise        float64
	held        bool
	walkPhase   float64
	walkSpeed   float64
	squash      vec
	crouching   bool
	airborne    bool
	facing      behavior.Side
	bubble      behavior.Bubble
	bubbleSince time.Time
	fx          effects
	act         act.Act
	actSince    time.Time
	fidgeting   bool
	fidget      int
	fidgetEnd   time.Time
	nextFidget  time.Time
	rising      bool
	balloon     float64
	balloonGone float64
	prop        string
	propAlpha   float64
	propHeld    *style.Box
}

type propPlace uint8

const (
	inPaw propPlace = iota
	onHead
	byEar
	overHead
	besideHead
	besideFeet
)

type propUse struct {
	name  string
	place propPlace
}

type gazeGroup struct {
	max   float64
	share float64
}

type gaze struct {
	pupils, eyes, face, body vec
}

type gazeMode uint8

const (
	lookAll gazeMode = iota
	lookPupils
	lookNone
)

const chainSegments = 6

type chain struct {
	offset, velocity [chainSegments]float64
	carry            time.Duration
}

type key struct{ at, v float64 }

type jumpKey struct {
	at         time.Duration
	pose       style.PoseID
	y, bubbleY float64
}

type placement struct {
	originX, originY float64
	k                float64
}

type canvases struct {
	list []*ui.Canvas
	used int
}

// Window is what the view needs of its window.
type Window interface {
	SetBounds(r mygo.Rectangle)
	SetInputRegion(rects []mygo.Rectangle)
}

// Brain receives what the user does to the cat. It is defined here, where
// it is used; the app sends it on to behavior.
type Brain interface {
	Pointer(nx, ny float64, over bool)
	DragStarted()
	DragEnded(peek behavior.Side)
	Clicked()
	Extend(e behavior.Extension, side behavior.Side)
	GlobalClick(side behavior.Side)
	Near(x, y float64)
	Landed(px float64)
	AtEdge(side behavior.Side)
	Body(b behavior.Body)
	Shaken()
	Flung()
	FloorShifted()
	FloorLost()
}

// Options are the view's collaborators.
type Options struct {
	Tuning           behavior.Tuning
	Brain            Brain
	Window           Window
	Menu             func(m *ui.Menu)
	BubbleText       func(b behavior.Bubble) string
	EditFixedMessage func(text string)
	PluginAction     func(plugin, action string)
	OpenReminders    func()
	Cursor           func() (x, y float64, ok bool)
}

// Badge is a plugin's view shown next to the cat.
type Badge struct {
	Plugin string
	View   PluginView
}

// Pet is the cat's view. Its methods run on the main thread.
type Pet struct {
	opts  Options
	set   *style.Set
	props map[string]style.Prop
	hang  []float64
	seen  worldEvents
	heat  *style.Set
	green *style.Set
	snap  behavior.Snapshot
	world *world.World
	m     motionState
	size  float64

	cursorX, cursorY float64
	cursorKnown      bool
	last             time.Time
	displays         []world.Display
	badges           []Badge
	canvases         canvases

	armed, dragging   bool
	downX, downY      float64
	feetX0, feetY0    float64
	lastDragX, dragVX float64
	dragTurns         []time.Time
	shaken            bool
	lastDragAt        time.Time
	hovering          bool
	pressedOnCat      bool
	downAt            time.Time
	longPressed       bool

	winRect      mygo.Rectangle
	region       []mygo.Rectangle
	extraRegions []mygo.Rectangle
	peekPlaced   behavior.Side
	editing      bool
	draft        string

	name           string
	reminderButton bool

	moveFromX, moveFromY float64
	moveToX, moveToY     float64
	moveStart            time.Time
	moving               bool
}

type stretchPart struct {
	move   vec
	rotate float64
	sy     float64
}

type worldEvents struct {
	landings, edges int
	shifts, losses  int
	body            behavior.Body
}
