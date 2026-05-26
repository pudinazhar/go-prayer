package tests

import (
	"testing"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

func diffMinutes(a, b time.Time) float64 {
	diff := a.Sub(b).Minutes()
	if diff < 0 {
		return -diff
	}
	return diff
}

func TestAccuracyTolerance(t *testing.T) {

	p, _ := prayer.New(prayer.Config{
		Location: prayer.Locations["jakarta"],
		Method:   prayer.Kemenag,
		Madhab:   prayer.Shafi,
	})

	s, _ := p.GetSchedule(time.Now())

	// expected baseline (Kemenag reference mock)
	expectedFajr := 4*60 + 33 // 04:33 in minutes

	gotFajr := s.Fajr.Hour()*60 + s.Fajr.Minute()

	diff := gotFajr - expectedFajr
	if diff < 0 {
		diff = -diff
	}

	if diff > 2 {
		t.Fatalf("Fajr too inaccurate: diff %d minutes", diff)
	}
}
