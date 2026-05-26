package astronomy

func SolarTime(
	noon float64,
	hourAngle float64,
	isSunrise bool,
) float64 {

	if isSunrise {
		return noon - hourAngle/15
	}

	return noon + hourAngle/15
}
