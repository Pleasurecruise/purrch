package behavior

import (
	"testing"
	"time"
)

func TestExtensions(t *testing.T) {
	m, c := newMachine()
	m.Extend(Spinosaurus, NoSide)
	s := m.Snapshot()
	if s.Extension != Spinosaurus || s.ExtensionSeq != 1 {
		t.Fatalf("no spinosaurus: %+v", s)
	}
	m.Pointer(0.40, 0.33, true)
	if m.Snapshot().Purring {
		t.Error("purred during the extension")
	}
	c.advance(2600 * ms)
	if m.Snapshot().Extension != NoExtension {
		t.Error("spinosaurus longer than 2600 ms")
	}
	m.Extend(LaoWuMeow, NoSide)
	c.advance(1600 * ms)
	if m.Snapshot().Extension != NoExtension {
		t.Error("Lao Wu meow longer than 1600 ms")
	}
	key(m)
	m.Extend(Spinosaurus, NoSide)
	if m.Snapshot().Extension != NoExtension {
		t.Error("extension interrupted typing")
	}
	m2, _ := newMachine()
	m2.SetReduceMotion(true)
	m2.Extend(LaoWuMeow, NoSide)
	if s := m2.Snapshot(); s.Extension != NoExtension || s.ExtensionSeq != 1 {
		t.Errorf("reduce motion: %+v", s)
	}
}

func TestEarFlick(t *testing.T) {
	m, c := newMachine()
	m.GlobalClick(Left)
	if s := m.Snapshot(); s.Extension != EarFlick || s.ExtensionSide != Left {
		t.Fatalf("click on the left: %v %v", s.Extension, s.ExtensionSide)
	}
	c.advance(400 * ms)
	m.GlobalClick(Right)
	if m.Snapshot().Extension != NoExtension {
		t.Error("ear flicked again before its rest")
	}
}

func TestStartle(t *testing.T) {
	m, _ := newMachine()
	m.Near(0.3, 0)
	m.CursorStep(30, 0)
	if s := m.Snapshot(); s.Extension != Startle || s.ExtensionSide != Left {
		t.Fatalf("fast cursor past the right of the head: %v %v", s.Extension, s.ExtensionSide)
	}
	m2, _ := newMachine()
	m2.Near(2, 0)
	m2.CursorStep(30, 0)
	if m2.Snapshot().Extension == Startle {
		t.Error("startled by a cursor two cat sizes away")
	}
}

func TestStalk(t *testing.T) {
	m, c := newMachine()
	for range 30 {
		m.Near(1.2, 0.2)
		m.CursorStep(1, 0)
		c.advance(25 * ms)
	}
	if s := m.Snapshot(); s.Extension != Stalk || s.ExtensionSide != Right {
		t.Fatalf("slow cursor in front: %v %v", s.Extension, s.ExtensionSide)
	}
	m2, c2 := newMachine()
	for range 30 {
		m2.Near(1.2, -1)
		m2.CursorStep(1, 0)
		c2.advance(25 * ms)
	}
	if m2.Snapshot().Extension == Stalk {
		t.Error("stalked a cursor above the head")
	}
}

func TestGreet(t *testing.T) {
	m, c := newMachine()
	c.advance(6 * time.Second)
	m.Snapshot()
	c.advance(time.Second)
	m.Snapshot()
	c.advance(3 * time.Minute)
	if m.Snapshot().Sleep != Asleep {
		t.Fatal("not asleep")
	}
	key(m)
	c.advance(700 * ms)
	if s := m.Snapshot(); s.Extension != Greet {
		t.Errorf("woken after three minutes: %v", s.Extension)
	}
	m2, c2 := newMachine()
	c2.advance(10 * time.Second)
	key(m2)
	c2.advance(700 * ms)
	if m2.Snapshot().Extension == Greet {
		t.Error("greeted after a short nap")
	}
}

func TestContent(t *testing.T) {
	m, c := newMachine()
	for range 40 {
		m.Pointer(0.40, 0.33, true)
		c.advance(100 * ms)
	}
	c.advance(500 * ms)
	if s := m.Snapshot(); s.Purring || s.Extension != Content {
		t.Errorf("after four seconds of purring: purring %v, %v", s.Purring, s.Extension)
	}
}

func TestDream(t *testing.T) {
	m, c := newMachine()
	c.advance(6 * time.Second)
	m.Snapshot()
	dreamt := false
	for range 120 {
		c.advance(500 * ms)
		if s := m.Snapshot(); s.Extension == Dream {
			dreamt = true
			if s.Sleep != Asleep {
				t.Fatal("dreamt awake")
			}
		}
	}
	if !dreamt {
		t.Error("no dream in a minute of sleep")
	}
	key(m)
	if m.Snapshot().Extension == Dream {
		t.Error("still dreaming after a key")
	}
}

func TestShakeOff(t *testing.T) {
	m, _ := newMachine()
	m.Landed(100)
	if m.Snapshot().Extension != NoExtension {
		t.Error("shook off a short drop")
	}
	m.Landed(250)
	if m.Snapshot().Extension != ShakeOff {
		t.Error("no shake after a long fall")
	}
}

func TestPaw(t *testing.T) {
	m, _ := newMachine()
	m.AtEdge(Right)
	if s := m.Snapshot(); s.Extension != Paw || s.ExtensionSide != Right {
		t.Errorf("at the edge: %v %v", s.Extension, s.ExtensionSide)
	}
}

func TestSideEye(t *testing.T) {
	m, _ := newMachine()
	m.Extend(LaoWuMeow, Left)
	if s := m.Snapshot(); s.Extension != LaoWuMeow || s.ExtensionSide != Left {
		t.Errorf("long press on the left: %v %v", s.Extension, s.ExtensionSide)
	}
}

func TestGroom(t *testing.T) {
	m, c := newMachine()
	m.Do(CmdDrink)
	groomed := false
	for range 100 {
		c.advance(100 * ms)
		if m.Snapshot().Extension == Groom {
			groomed = true
			break
		}
	}
	if !groomed {
		t.Error("no grooming after drinking")
	}
	drops := 0
	for seed := range uint64(20) {
		c := &fakeClock{t: time.Unix(1000, 0)}
		m := New(DefaultTuning(), c, seed)
		m.DragStarted()
		m.DragEnded(NoSide)
		c.advance(300 * ms)
		m.Landed(40)
		if m.Snapshot().Extension == Groom {
			drops++
		}
	}
	if drops == 0 || drops == 20 {
		t.Errorf("groomed after %d of 20 drops, want some", drops)
	}
	m, c = newMachine()
	c.advance(10 * time.Second)
	m.Landed(40)
	if m.Snapshot().Extension == Groom {
		t.Error("groomed after a fall nobody caused")
	}
}

func TestYawn(t *testing.T) {
	m, c := newMachine()
	c.advance(6 * time.Second)
	m.Snapshot()
	c.advance(time.Second)
	m.Snapshot()
	c.advance(time.Minute)
	m.Snapshot()
	key(m)
	c.advance(700 * ms)
	if s := m.Snapshot(); s.Extension != Yawn {
		t.Errorf("woken after a minute: %v", s.Extension)
	}
}

func TestCursorRest(t *testing.T) {
	m, c := newMachine()
	m.Near(0.3, 0.1)
	c.advance(1600 * ms)
	if m.Snapshot().Extension != SlowBlink {
		t.Error("no slow blink with the cursor resting on the head")
	}
	c.advance(2 * time.Second)
	m.Near(1.2, 0.1)
	c.advance(1300 * ms)
	if s := m.Snapshot(); s.Extension != HeadTilt || s.ExtensionSide != Right {
		t.Errorf("cursor resting in front: %v %v", s.Extension, s.ExtensionSide)
	}
	c.advance(2 * time.Second)
	m.Near(0.3, 0.1)
	c.advance(1600 * ms)
	if m.Snapshot().Extension == SlowBlink {
		t.Error("blinked again within 15 s")
	}
}
