package astronomy

import "math"

func DegToRad(d float64) float64 {
	return d * math.Pi / 180
}

func RadToDeg(r float64) float64 {
	return r * 180 / math.Pi
}

func NormalizeAngle(a float64) float64 {
	a = math.Mod(a, 360)

	if a < 0 {
		a += 360
	}

	return a
}
