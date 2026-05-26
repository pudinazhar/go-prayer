package astronomy

import "math"

func RefractionCorrection(elevation float64) float64 {
	// simple approximation
	return 0.0347 * math.Sqrt(elevation)
}
