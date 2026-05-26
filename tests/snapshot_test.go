package tests

import (
	"testing"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

func runCityTest(t *testing.T, city string, loc prayer.Location) {

	p, _ := prayer.New(prayer.Config{
		Location: loc,
		Method:   prayer.Kemenag,
		Madhab:   prayer.Shafi,
	})

	s, _ := p.GetSchedule(time.Now())

	if s.Fajr.IsZero() ||
		s.Sunrise.IsZero() ||
		s.Maghrib.IsZero() {
		t.Fatalf("%s snapshot invalid", city)
	}

	t.Log(city,
		s.Fajr.Format("15:04"),
		s.Sunrise.Format("15:04"),
		s.Maghrib.Format("15:04"),
	)
}

func TestSnapshot_AllCities(t *testing.T) {

	runCityTest(t, "jakarta", prayer.Locations["jakarta"])
	runCityTest(t, "bandung", prayer.Locations["bandung"])
	runCityTest(t, "aceh", prayer.Locations["aceh"])
	runCityTest(t, "makassar", prayer.Locations["makassar"])
}
