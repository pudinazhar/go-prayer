package main

import (
	"fmt"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

func main() {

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
		panic(err)
	}

	s, err := p.GetSchedule(time.Now())
	if err != nil {
		panic(err)
	}

	fmt.Println("Imsak   :", s.Imsak.Format("15:04"))
	fmt.Println("Fajr    :", s.Fajr.Format("15:04"))
	fmt.Println("Sunrise :", s.Sunrise.Format("15:04"))
	fmt.Println("Duha    :", s.Duha.Format("15:04"))
	fmt.Println("Dhuhr   :", s.Dhuhr.Format("15:04"))
	fmt.Println("Asr     :", s.Asr.Format("15:04"))
	fmt.Println("Maghrib :", s.Maghrib.Format("15:04"))
	fmt.Println("Isha    :", s.Isha.Format("15:04"))
}
