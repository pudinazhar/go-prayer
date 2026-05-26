package prayer

import "time"

func decimalHourToTime(
	date time.Time,
	h float64,
	loc *time.Location,
) time.Time {

	hour := int(h)

	minFloat := (h - float64(hour)) * 60

	minute := int(minFloat)

	second := int(
		(minFloat - float64(minute)) * 60,
	)

	y, m, d := date.Date()

	return time.Date(
		y,
		m,
		d,
		hour,
		minute,
		second,
		0,
		loc,
	)
}
