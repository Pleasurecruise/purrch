package pet

import (
	"io/fs"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/assets"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/desktop"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/world"
)

type fakeWindow struct {
	bounds  mygo.Rectangle
	region  []mygo.Rectangle
	history []mygo.Rectangle
}

func (w *fakeWindow) SetBounds(r mygo.Rectangle) { w.bounds = r; w.history = append(w.history, r) }

func (w *fakeWindow) SetInputRegion(rs []mygo.Rectangle) { w.region = rs }

type brainLog struct {
	falls                                  []float64
	moves                                  []bool
	pointers, clicks, dragStarts, dragEnds int
	shakes, flings                         int
	lastPeek                               behavior.Side
	extensions                             []behavior.Extension
}

func (b *brainLog) Pointer(nx, ny float64, over bool) { b.pointers++ }

func (b *brainLog) DragStarted() { b.dragStarts++ }

func (b *brainLog) DragEnded(side behavior.Side) { b.dragEnds++; b.lastPeek = side }

func (b *brainLog) Clicked() { b.clicks++ }

func (b *brainLog) Shaken() { b.shakes++ }

func (b *brainLog) Flung() { b.flings++ }

func (b *brainLog) FloorShifted() {}

func (b *brainLog) FloorLost() {}

func (b *brainLog) Extend(e behavior.Extension, _ behavior.Side) {
	b.extensions = append(b.extensions, e)
}

func (b *brainLog) GlobalClick(behavior.Side) {}

func (b *brainLog) Near(float64, float64) {}

func (b *brainLog) Landed(px float64) { b.falls = append(b.falls, px) }

func (b *brainLog) AtEdge(behavior.Side) {}

func (b *brainLog) Body(body behavior.Body) {
	b.moves = append(b.moves, body.Walking || body.Airborne)
}

var screen = world.Display{
	Bounds:   desktop.Rect{X: 0, Y: 0, W: 1440, H: 900},
	WorkArea: desktop.Rect{X: 0, Y: 25, W: 1440, H: 805},
}

var builtSets = map[string]*style.Set{}

func blackCat(t *testing.T) *style.Set {
	t.Helper()
	if set := builtSets["black"]; set != nil {
		return set
	}
	sub, _ := fs.Sub(assets.Styles, "styles")
	s, err := style.Load(sub, "black")
	if err != nil {
		t.Fatal(err)
	}
	ext, _ := fs.Sub(assets.Extensions, "extensions")
	extras, err := style.LoadExtras(ext)
	if err != nil {
		t.Fatal(err)
	}
	s = s.With(extras)
	set, err := s.Build(s.Colors())
	if err != nil {
		t.Fatal(err)
	}
	builtSets["black"] = set
	return set
}

func newPet(t *testing.T) (*Pet, *fakeWindow, *brainLog) {
	win, brain := &fakeWindow{}, &brainLog{}
	p := New(Options{Tuning: behavior.DefaultTuning(), Brain: brain, Window: win}, 200, 700, 830)
	set := blackCat(t)
	p.SetStyle(set, nil, nil)
	p.SetDisplays([]world.Display{screen})
	p.SetScene(world.BuildScene([]world.Display{screen}, nil))
	return p, win, brain
}

const testW, testH = 528, 872

func tester(t *testing.T, p *Pet) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(p.View, testW, testH)
	tt.Advance(1500 * time.Millisecond)
	return tt
}

const testK = float32(200.0 / boxW)

func head() (float32, float32) {
	return float32(marginLeft)*testK + 25*testK, float32(marginTop)*testK + 24*testK
}
