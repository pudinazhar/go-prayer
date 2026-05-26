package tests

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

type Golden struct {
	Fajr    string `json:"fajr"`
	Sunrise string `json:"sunrise"`
	Dhuhr   string `json:"dhuhr"`
	Asr     string `json:"asr"`
	Maghrib string `json:"maghrib"`
	Isha    string `json:"isha"`
}

func loadGolden(city string) Golden {
	data, err := os.ReadFile("testdata/" + city + ".json")
	if err != nil {
		panic(err)
	}

	var g Golden
	_ = json.Unmarshal(data, &g)
	return g
}

func TestGolden_Jakarta(t *testing.T) {

	g := loadGolden("jakarta")

	p, _ := prayer.New(prayer.Config{
		Location: prayer.Locations["jakarta"],
		Method:   prayer.Kemenag,
		Madhab:   prayer.Shafi,
	})

	s, _ := p.GetSchedule(time.Now())

	if s.Fajr.Format("15:04") != g.Fajr {
		t.Errorf("Fajr mismatch: got %s want %s", s.Fajr, g.Fajr)
	}

	if s.Maghrib.Format("15:04") != g.Maghrib {
		t.Errorf("Maghrib mismatch: got %s want %s", s.Maghrib, g.Maghrib)
	}
}
