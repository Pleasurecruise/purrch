// Package pet draws the cat: it picks the pose for a behavior.Snapshot,
// computes each layer's transform every frame, and turns pointer input on
// the cat into events for behavior. It never decides what the cat does.
package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"
)

const frame60 = time.Second / 60

func share(k float64, dt time.Duration) float64 {
	if dt <= 0 {
		return 0
	}
	return 1 - math.Pow(1-k, float64(dt)/float64(frame60))
}

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y} }
func (a vec) sub(b vec) vec       { return vec{a.x - b.x, a.y - b.y} }
func (a vec) scale(k float64) vec { return vec{a.x * k, a.y * k} }
func (a vec) length() float64     { return math.Hypot(a.x, a.y) }

func (a vec) easeStandard(target vec, k float64, dt time.Duration) vec {
	return a.add(target.sub(a).scale(share(k, dt)))
}

func easeScalar(v, target, k float64, dt time.Duration) float64 {
	return v + (target-v)*share(k, dt)
}

func (x xform) scaleX() float64 {
	if x.sx == 0 {
		return 1
	}
	return x.sx
}

func (x xform) scaleY() float64 {
	if x.sy == 0 {
		return 1
	}
	return x.sy
}

var (
	gazePupils = gazeGroup{1.6, 0.42}
	gazeEyes   = gazeGroup{0.8, 0.30}
	gazeFace   = gazeGroup{2.2, 0.20}
	gazeBody   = gazeGroup{0.7, 0.09}
)

const (
	gazeDistanceCap = 400.0
	idleNear        = 300.0
)

func gazeTarget(g gazeGroup, dx, dy float64) vec {
	d := math.Hypot(dx, dy)
	if d == 0 {
		return vec{}
	}
	k := g.max * math.Min(d, gazeDistanceCap) / gazeDistanceCap / d
	return vec{dx * k, dy * k}
}

func gazeTargets(dx, dy float64, look gazeMode) gaze {
	var g gaze
	if look != lookNone {
		g.pupils = gazeTarget(gazePupils, dx, dy)
	}
	if look == lookAll {
		g.eyes = gazeTarget(gazeEyes, dx, dy)
		g.face = gazeTarget(gazeFace, dx, dy)
		g.body = gazeTarget(gazeBody, dx, dy)
	}
	return g
}

func (g gaze) step(dx, dy float64, look gazeMode, dt time.Duration) gaze {
	t := gazeTargets(dx, dy, look)
	return gaze{
		pupils: g.pupils.easeStandard(t.pupils, gazePupils.share, dt),
		eyes:   g.eyes.easeStandard(t.eyes, gazeEyes.share, dt),
		face:   g.face.easeStandard(t.face, gazeFace.share, dt),
		body:   g.body.easeStandard(t.body, gazeBody.share, dt),
	}
}

func (g gaze) settled(target gaze) bool {
	const eps = 0.01
	return g.pupils.sub(target.pupils).length() < eps && g.eyes.sub(target.eyes).length() < eps &&
		g.face.sub(target.face).length() < eps && g.body.sub(target.body).length() < eps
}

const (
	chainSpring   = 0.10
	chainCoupling = 0.28
	chainDamping  = 0.84
	chainImpulse  = 0.002
	chainMaxDX    = 2.5
	chainTaper    = 0.85
	releaseEase   = 0.32
)

func (c *chain) push(dx float64) { c.velocity[0] -= dx * chainImpulse }

func (c *chain) tick() {
	for i := range chainSegments {
		above := 0.0
		if i > 0 {
			above = c.offset[i-1]
		}
		c.velocity[i] += (above-c.offset[i])*chainCoupling - c.offset[i]*chainSpring
		c.velocity[i] *= chainDamping
		c.offset[i] += c.velocity[i]
		limit := chainMaxDX * math.Pow(chainTaper, float64(i))
		c.offset[i] = math.Max(-limit, math.Min(limit, c.offset[i]))
	}
}

func (c *chain) advance(dt time.Duration, dx float64) {
	c.carry += dt
	steps := int(c.carry / frame60)
	c.carry -= time.Duration(steps) * frame60
	for i := range steps {
		if i == 0 {
			c.push(dx)
		}
		c.tick()
	}
}

func (c *chain) sumTo(n int) float64 {
	s := 0.0
	for i := range min(n, chainSegments) {
		s += c.offset[i]
	}
	return s
}

func (c *chain) motion() float64 {
	m := 0.0
	for i := range chainSegments {
		m = math.Max(m, math.Max(math.Abs(c.offset[i]), math.Abs(c.velocity[i])))
	}
	return m
}

type curve func(float64) float64

func linear(x float64) float64 { return x }

var (
	easeInOut    = cubicBezier(0.42, 0, 0.58, 1)
	easeOut      = cubicBezier(0, 0, 0.58, 1)
	easeStandard = cubicBezier(0.25, 0.1, 0.25, 1)
	settle       = cubicBezier(0.2, 0.78, 0.25, 1)
)

func keyAt(keys []key, x float64, c curve) float64 {
	if x <= keys[0].at {
		return keys[0].v
	}
	for i := 1; i < len(keys); i++ {
		a, b := keys[i-1], keys[i]
		if x <= b.at {
			return a.v + (b.v-a.v)*c((x-a.at)/(b.at-a.at))
		}
	}
	return keys[len(keys)-1].v
}

func loop(keys []key, t, period time.Duration, c curve) float64 {
	if period <= 0 {
		return keys[0].v
	}
	return keyAt(keys, float64(t%period)/float64(period), c)
}

func stepped(keys []key, t, period time.Duration, n int) float64 {
	return loop(keys, t, period, func(x float64) float64 { return math.Floor(x*float64(n)) / float64(n) })
}

func steppedNone(n int) curve {
	return func(x float64) float64 {
		return math.Min(1, math.Floor(x*float64(n))/float64(n-1))
	}
}

func once(t, d time.Duration, c curve) float64 {
	if t <= 0 {
		return 0
	}
	if t >= d {
		return 1
	}
	return c(float64(t) / float64(d))
}

func cubicBezier(x1, y1, x2, y2 float64) curve {
	return curve(ease.CubicBezier(x1, y1, x2, y2))
}
