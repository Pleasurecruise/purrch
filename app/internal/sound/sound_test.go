package sound

import (
	"math"
	"testing"
)

func TestSoundEnvelope(t *testing.T) {
	for name, s := range map[string][]float32{"purr": Purr(), "meow": Meow(), "chime": Chime(), "roar": Roar(), "laowu": LaoWuMeow()} {
		if len(s) == 0 || s[0] != 0 || s[len(s)-1] != 0 {
			t.Errorf("%s does not start and end at 0", name)
		}
		peak := 0.0
		for _, v := range s {
			peak = math.Max(peak, math.Abs(float64(v)))
		}
		if peak > 1 || peak < 0.05 {
			t.Errorf("%s peak %v", name, peak)
		}
	}
}
