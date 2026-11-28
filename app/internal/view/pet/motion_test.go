package pet

import (
	"math"
	"testing"
	"time"
)

func TestShareFrameRate(t *testing.T) {
	for _, k := range []float64{0.09, 0.2, 0.3, 0.42} {
		at60 := share(k, frame60)
		if math.Abs(at60-k) > 1e-12 {
			t.Errorf("share(%v) per 60 Hz frame = %v", k, at60)
		}
		half := share(k, frame60/2)
		if two := 1 - (1-half)*(1-half); math.Abs(two-k) > 1e-12 {
			t.Errorf("two half frames close %v, want %v", two, k)
		}
	}
}

func TestGazeFrameRate(t *testing.T) {
	positions := map[int][]vec{}
	for _, hz := range []int{60, 120, 144} {
		var g gaze
		dt := time.Second / time.Duration(hz)
		var marks []vec
		var elapsed time.Duration
		next := 100 * time.Millisecond
		for elapsed < time.Second {
			g = g.step(300, -120, lookAll, dt)
			elapsed += dt
			if elapsed >= next {
				marks = append(marks, g.face)
				next += 100 * time.Millisecond
			}
		}
		positions[hz] = marks
	}
	for i := range positions[60] {
		for _, hz := range []int{120, 144} {
			if d := positions[60][i].sub(positions[hz][i]).length(); d > 0.1 {
				t.Errorf("face at mark %d differs by %v at %d Hz", i, d, hz)
			}
		}
	}
}

func TestGazeTargets(t *testing.T) {
	near := gazeTarget(gazePupils, 200, 0)
	far := gazeTarget(gazePupils, 4000, 0)
	if math.Abs(near.x-0.8) > 1e-9 || math.Abs(far.x-1.6) > 1e-9 {
		t.Errorf("pupils at 200 px %v, at 4000 px %v", near, far)
	}
	var g gaze
	g = g.step(4000, 0, lookAll, frame60)
	want := map[string]float64{"pupils": 1.6 * 0.42, "eyes": 0.8 * 0.30, "face": 2.2 * 0.20, "body": 0.7 * 0.09}
	got := map[string]float64{"pupils": g.pupils.x, "eyes": g.eyes.x, "face": g.face.x, "body": g.body.x}
	for k, w := range want {
		if math.Abs(got[k]-w) > 1e-9 {
			t.Errorf("%s after one frame %v, want %v", k, got[k], w)
		}
	}
	if g.face.x/2.2 <= g.body.x/0.7 {
		t.Error("body keeps up with the face")
	}
	peek := gaze{}.step(4000, 0, lookPupils, frame60)
	if peek.face.x != 0 || peek.pupils.x == 0 {
		t.Error("peek moves more than the pupils")
	}
}

func TestChainStep(t *testing.T) {
	var c chain
	c.push(100)
	c.tick()
	if math.Abs(c.offset[0]+0.168) > 1e-12 {
		t.Errorf("segment 0 offset %v, want -0.168", c.offset[0])
	}
	if want := (-0.168 * 0.28) * 0.84; math.Abs(c.offset[1]-want) > 1e-12 {
		t.Errorf("segment 1 offset %v, want %v", c.offset[1], want)
	}
	c.push(1e6)
	c.tick()
	if math.Abs(c.offset[0]) > 2.5+1e-9 || math.Abs(c.offset[1]) > 2.5*0.85+1e-9 {
		t.Errorf("offsets beyond the caps: %v", c.offset)
	}
}

func TestChainSettle(t *testing.T) {
	var c chain
	c.push(400)
	c.tick()
	ticks := 0
	for c.motion() >= 0.15 {
		c.tick()
		ticks++
		if ticks > 240 {
			t.Fatalf("chain still moving after 4 s: %v", c.motion())
		}
	}
}

func TestKeyframes(t *testing.T) {
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"tail at 35 %", loop(tailKeys, 1400*time.Millisecond, tailPeriod, easeInOut), 5},
		{"blink at 97.5 %", loop(blinkKeys, 3900*time.Millisecond, blinkPeriod, easeStandard), 0.1},
		{"blink at 96 %", loop(blinkKeys, 3840*time.Millisecond, blinkPeriod, easeStandard), 1},
		{"breath at 50 %", loop(breathKeys, 1750*time.Millisecond, breathPeriod, easeInOut), 1},
		{"whiskers at 92 %", loop(whiskerKeys, 7360*time.Millisecond, whiskerPeriod, easeInOut), 1.06},
		{"left ear at 90 %", loop(earLeftKeys, 9900*time.Millisecond, earLeftPeriod, easeStandard), -10},
		{"purr tail, first step", stepped(purrTailKeys, 50*time.Millisecond, purrTailPeriod, 2), -5},
		{"purr tail, second step", stepped(purrTailKeys, 150*time.Millisecond, purrTailPeriod, 2), 3.5},
		{"purr tail, third step", stepped(purrTailKeys, 250*time.Millisecond, purrTailPeriod, 2), 12},
		{"tongue, last level", keyAt(tongueKeys, 0.4, steppedNone(4)), 1.1},
		{"stretch held", keyAt(stretchKeys, 0.5, easeInOut), 1},
	}
	for _, c := range cases {
		if math.Abs(c.got-c.want) > 1e-6 {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}
