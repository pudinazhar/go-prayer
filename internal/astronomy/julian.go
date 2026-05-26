package astronomy

import "time"

func JulianDate(t time.Time) float64 {
	return float64(t.Unix())/86400 + 2440587.5
}
