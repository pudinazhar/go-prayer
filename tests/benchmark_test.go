package tests

import (
	"testing"
	"time"

	"github.com/pudinazhar/go-prayer/prayer"
)

func BenchmarkPrayer(b *testing.B) {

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
		b.Fatal(err)
	}

	now := time.Now()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = p.GetSchedule(now)
	}
}
