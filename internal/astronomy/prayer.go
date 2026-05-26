package astronomy

import "math"

func HourAngle(
	lat float64,
	decl float64,
	angle float64,
) float64 {

	num := math.Sin(DegToRad(angle)) -
		math.Sin(DegToRad(lat))*math.Sin(DegToRad(decl))

	den := math.Cos(DegToRad(lat)) *
		math.Cos(DegToRad(decl))

	value := num / den

	if value > 1 {
		value = 1
	}

	if value < -1 {
		value = -1
	}

	return RadToDeg(
		math.Acos(value),
	)
}

func PrayerTime(
	noon float64,
	hourAngle float64,
	beforeNoon bool,
) float64 {

	if beforeNoon {
		return noon - hourAngle/15
	}

	return noon + hourAngle/15
}

func AsrAngle(
	lat float64,
	decl float64,
	shadowFactor float64,
) float64 {

	latRad := DegToRad(lat)

	declRad := DegToRad(decl)

	angle := -RadToDeg(
		math.Atan(
			1 / (shadowFactor +
				math.Tan(
					math.Abs(latRad-declRad),
				)),
		),
	)

	return angle
}
