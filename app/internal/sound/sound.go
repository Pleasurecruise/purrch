// Package sound makes Purrch's own sounds, synthesized at start-up so no
// recording ships: the purr, the meow and the reminder chime.
package sound

import (
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/audio"
)

// Rate is the sample rate of every sound.
const Rate = 44100

// Purr is a seamless loop: noise shaped by a 26 Hz rumble that breathes in
// and out over the loop.
func Purr() []float32 {
	const seconds = 1.6
	n := int(Rate * seconds)
	out := make([]float32, n)
	rng := rand.New(rand.NewPCG(1, 2))
	var lp1, lp2 float64
	for i := range out {
		t := float64(i) / Rate
		noise := rng.Float64()*2 - 1
		lp1 += 0.02 * (noise - lp1)
		lp2 += 0.08 * (lp1 - lp2)
		pulse := math.Pow(0.5+0.5*math.Sin(2*math.Pi*26*t), 3)
		breath := 0.55 + 0.45*math.Sin(2*math.Pi*t/seconds-math.Pi/2)
		out[i] = float32(lp2 * pulse * breath * 9)
	}
	fade(out, 400)
	return out
}

// Meow is a short rising and falling voiced call.
func Meow() []float32 {
	const seconds = 0.62
	n := int(Rate * seconds)
	out := make([]float32, n)
	phase := 0.0
	for i := range out {
		x := float64(i) / float64(n)
		pitch := 520 + 380*math.Sin(math.Pi*math.Pow(x, 0.7))
		phase += 2 * math.Pi * pitch / Rate
		env := math.Sin(math.Pi*x) * math.Exp(-1.2*x)
		voice := math.Sin(phase) + 0.45*math.Sin(2*phase+0.3) + 0.2*math.Sin(3*phase)
		open := math.Min(1, x*4)
		out[i] = float32(0.32 * env * voice * (0.35 + 0.65*open))
	}
	fade(out, 200)
	return out
}

// Roar is the Spinosaurus extension's low growl: a falling rumble with a
// rasp.
func Roar() []float32 {
	const seconds = 1.2
	n := int(Rate * seconds)
	out := make([]float32, n)
	rng := rand.New(rand.NewPCG(3, 4))
	phase := 0.0
	var lp float64
	for i := range out {
		x := float64(i) / float64(n)
		pitch := 140 - 60*x
		phase += 2 * math.Pi * pitch / Rate
		lp += 0.15 * (rng.Float64()*2 - 1 - lp)
		env := math.Pow(math.Sin(math.Pi*math.Min(1, x*1.3)), 0.6) * (1 - 0.6*x)
		v := math.Sin(phase) + 0.6*math.Sin(2*phase) + 0.9*lp*math.Abs(math.Sin(phase/2))
		out[i] = float32(0.3 * env * v)
	}
	fade(out, 300)
	return out
}

// LaoWuMeow is the Lao Wu meow: longer and lower than the meow, with a
// wobble in the middle.
func LaoWuMeow() []float32 {
	const seconds = 1.1
	n := int(Rate * seconds)
	out := make([]float32, n)
	phase := 0.0
	for i := range out {
		x := float64(i) / float64(n)
		pitch := 300 + 140*math.Sin(math.Pi*math.Pow(x, 0.6)) + 18*math.Sin(2*math.Pi*6*x*seconds)
		phase += 2 * math.Pi * pitch / Rate
		env := math.Sin(math.Pi*x) * (1 - 0.3*x)
		v := math.Sin(phase) + 0.55*math.Sin(2*phase+0.4) + 0.3*math.Sin(3*phase)
		out[i] = float32(0.3 * env * v)
	}
	fade(out, 250)
	return out
}

// Chime is the reminder alert: two soft bell tones.
func Chime() []float32 {
	const seconds = 0.9
	n := int(Rate * seconds)
	out := make([]float32, n)
	for i := range out {
		t := float64(i) / Rate
		a := math.Sin(2*math.Pi*880*t) * math.Exp(-5*t)
		var b float64
		if t > 0.16 {
			tb := t - 0.16
			b = math.Sin(2*math.Pi*1318.5*tb) * math.Exp(-5*tb)
		}
		out[i] = float32(0.22 * (a + b))
	}
	fade(out, 100)
	return out
}

func fade(s []float32, n int) {
	for i := 0; i < n && i < len(s)/2; i++ {
		k := float32(i) / float32(n)
		s[i] *= k
		s[len(s)-1-i] *= k
	}
}

// Player plays them, at the user's volume.
type Player struct {
	purr, meow, chime, roar, laoWu *audio.Sound
	purring                        *audio.Player
	volume                         float64
	on                             bool
}

// NewPlayer makes the sounds.
func NewPlayer() *Player {
	return &Player{
		purr:  audio.NewSound(Rate, 1, Purr()),
		meow:  audio.NewSound(Rate, 1, Meow()),
		chime: audio.NewSound(Rate, 1, Chime()),
		roar:  audio.NewSound(Rate, 1, Roar()),
		laoWu: audio.NewSound(Rate, 1, LaoWuMeow()),
	}
}

// Set changes the volume and mute.
func (p *Player) Set(on bool, volume float64) {
	p.on, p.volume = on, volume
	if p.purring != nil {
		p.purring.SetVolume(p.level())
	}
}

func (p *Player) level() float64 {
	if !p.on {
		return 0
	}
	return p.volume
}

// Purring starts or stops the purr loop.
func (p *Player) Purring(on bool) {
	switch {
	case on && p.purring == nil:
		p.purring = p.purr.NewPlayer().SetLoop(true).SetVolume(p.level())
		p.purring.Play()
	case !on && p.purring != nil:
		p.purring.Pause()
		p.purring = nil
	}
}

// Meow plays the meow.
func (p *Player) Meow() {
	if p.on {
		p.meow.NewPlayer().SetVolume(p.level()).Play()
	}
}

// Chime plays the reminder alert.
func (p *Player) Chime() {
	if p.on {
		p.chime.NewPlayer().SetVolume(p.level()).Play()
	}
}

// Roar plays the Spinosaurus roar.
func (p *Player) Roar() {
	if p.on {
		p.roar.NewPlayer().SetVolume(p.level()).Play()
	}
}

// LaoWu plays the Lao Wu meow.
func (p *Player) LaoWu() {
	if p.on {
		p.laoWu.NewPlayer().SetVolume(p.level()).Play()
	}
}
