// Package ease holds the timing curves motion is eased with.
package ease

// Settle is cubic-bezier(0.2, 0.78, 0.25, 1): a quick start that eases to
// rest, for sleep, landing and covering.
func Settle(x float64) float64 { return settle(x) }

var settle = CubicBezier(0.2, 0.78, 0.25, 1)

// CubicBezier returns the CSS timing function with those control points.
func CubicBezier(x1, y1, x2, y2 float64) func(float64) float64 {
	bez := func(t, a, b float64) float64 {
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	return func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		lo, hi := 0.0, 1.0
		for range 40 {
			mid := (lo + hi) / 2
			if bez(mid, x1, x2) < x {
				lo = mid
			} else {
				hi = mid
			}
		}
		return bez((lo+hi)/2, y1, y2)
	}
}
