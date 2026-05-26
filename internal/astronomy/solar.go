package astronomy

import "math"

func SolarDeclination(jd float64) float64 {
	n := jd - 2451545.0

	g := NormalizeAngle(357.529 + 0.98560028*n)

	q := NormalizeAngle(280.459 + 0.98564736*n)

	L := NormalizeAngle(
		q +
			1.915*math.Sin(DegToRad(g)) +
			0.020*math.Sin(2*DegToRad(g)),
	)

	e := 23.439 - 0.00000036*n

	return RadToDeg(
		math.Asin(
			math.Sin(DegToRad(e)) *
				math.Sin(DegToRad(L)),
		),
	)
}

func EquationOfTime(jd float64) float64 {
	n := jd - 2451545.0

	g := NormalizeAngle(357.529 + 0.98560028*n)

	q := NormalizeAngle(280.459 + 0.98564736*n)

	L := NormalizeAngle(
		q +
			1.915*math.Sin(DegToRad(g)) +
			0.020*math.Sin(2*DegToRad(g)),
	)

	e := 23.439 - 0.00000036*n

	ra := RadToDeg(
		math.Atan2(
			math.Cos(DegToRad(e))*math.Sin(DegToRad(L)),
			math.Cos(DegToRad(L)),
		),
	) / 15

	q = q / 15

	eqt := q - ra

	if eqt > 12 {
		eqt -= 24
	}

	if eqt < -12 {
		eqt += 24
	}

	return eqt
}
