package prayer

import "time"

type Schedule struct {
	Imsak   time.Time
	Fajr    time.Time
	Sunrise time.Time
	Duha    time.Time
	Dhuhr   time.Time
	Asr     time.Time
	Maghrib time.Time
	Isha    time.Time
}
