package tests

import (
	"testing"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

func TestPrayerSchedule(t *testing.T) {

	p, err := prayer.New(prayer.Config{
		Location: prayer.Location{
			Name:      "Jakarta",
			Latitude:  -6.2088,
			Longitude: 106.8456,
			Timezone:  "Asia/Jakarta",
			Elevation: 0,
		},
		Method: prayer.Kemenag,
		Madhab: prayer.Shafi,
	})

	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()

	s, err := p.GetSchedule(now)
	if err != nil {
		t.Fatal(err)
	}

	// -----------------------------
	// BASIC VALIDATION
	// -----------------------------

	if s.Fajr.IsZero() {
		t.Fatal("fajr invalid (zero time)")
	}

	if s.Sunrise.IsZero() {
		t.Fatal("sunrise invalid (zero time)")
	}

	if s.Maghrib.IsZero() {
		t.Fatal("maghrib invalid (zero time)")
	}

	// -----------------------------
	// LOGICAL ORDER CHECK
	// -----------------------------

	if !(s.Fajr.Before(s.Sunrise)) {
		t.Fatal("invalid order: fajr should be before sunrise")
	}

	if !(s.Sunrise.Before(s.Dhuhr)) {
		t.Fatal("invalid order: sunrise should be before dhuhr")
	}

	if !(s.Dhuhr.Before(s.Asr)) {
		t.Fatal("invalid order: dhuhr should be before asr")
	}

	if !(s.Asr.Before(s.Maghrib)) {
		t.Fatal("invalid order: asr should be before maghrib")
	}

	if !(s.Maghrib.Before(s.Isha)) {
		t.Fatal("invalid order: maghrib should be before isha")
	}

	// -----------------------------
	// RANGE SANITY CHECK (OPTIONAL BUT GOOD)
	// -----------------------------

	if s.Fajr.After(s.Sunrise) {
		t.Fatal("fajr cannot be after sunrise")
	}
}
