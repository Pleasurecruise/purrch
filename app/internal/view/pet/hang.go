package pet

import (
	"math"

	"github.com/Pleasurecruise/purrch/app/internal/style"
)

const hangSteps = 20

func hangTable(set *style.Set) []float64 {
	pose, idle := poseFor(set, style.PoseStretchEnd), poseFor(set, style.PoseIdle)
	if pose == nil || idle == nil {
		return nil
	}
	out := make([]float64, hangSteps+1)
	for i := range out {
		f := frame{layers: map[string]xform{}, held: true, lift: float64(i) / hangSteps, chain: &chain{}}
		out[i] = lowest(pose.Root, f, 1, 0) - idle.Ground
	}
	return out
}

func lowest(l *style.Layer, f frame, a, b float64) float64 {
	x := layerXform(l, f)
	if x.hidden {
		return math.Inf(-1)
	}
	sy := x.scaleY()
	a, b = a*sy, a*(l.PivotY*(1-sy)+x.move.y)+b
	low := math.Inf(-1)
	for _, piece := range l.Pieces {
		switch {
		case piece.Layer != nil:
			low = max(low, lowest(piece.Layer, f, a, b))
		case piece.Outline != nil:
			low = max(low, a*(piece.OutlineBox.Y+piece.OutlineBox.H)+b)
		case piece.Art != nil:
			low = max(low, a*(piece.Box.Y+piece.Box.H)+b)
		}
	}
	return low
}

func (p *Pet) liftRoom() (float64, bool) {
	if len(p.hang) == 0 {
		return 1, true
	}
	floor, ok := p.world.FloorBelow(p.world.X, p.world.Y)
	if !ok {
		return 1, true
	}
	room := (floor.Y - p.world.Y) / p.k()
	if room < p.hang[0] {
		return 0, false
	}
	for i := 1; i < len(p.hang); i++ {
		if p.hang[i] > room {
			frac := (room - p.hang[i-1]) / (p.hang[i] - p.hang[i-1])
			return (float64(i-1) + frac) / hangSteps, true
		}
	}
	return 1, true
}
