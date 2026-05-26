package prayer

import (
	"time"

	"github.com/pudinazhar/go-prayer/internal/astronomy"
)

type Prayer struct {
	config Config
	params MethodParams
	loc    *time.Location
}

func New(cfg Config) (*Prayer, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	loc, err := time.LoadLocation(cfg.Location.Timezone)
	if err != nil {
		return nil, err
	}

	return &Prayer{
		config: cfg,
		params: GetMethodParams(cfg.Method),
		loc:    loc,
	}, nil
}

func (p *Prayer) GetSchedule(date time.Time) (*Schedule, error) {

	jd := astronomy.JulianDate(date)

	decl := astronomy.SolarDeclination(jd)

	eqt := astronomy.EquationOfTime(jd)

	_, offset := date.In(p.loc).Zone()

	timezone := float64(offset) / 3600

	noon := 12 +
		timezone -
		(p.config.Location.Longitude / 15) -
		eqt

	// -----------------------------
	// Sunrise / Sunset
	// -----------------------------

	sunriseHA := astronomy.HourAngle(
		p.config.Location.Latitude,
		decl,
		-0.833-astronomy.RefractionCorrection(p.config.Location.Elevation),
	)

	sunriseDecimal := astronomy.PrayerTime(
		noon,
		sunriseHA,
		true,
	)

	sunsetDecimal := astronomy.PrayerTime(
		noon,
		sunriseHA,
		false,
	)

	// -----------------------------
	// Fajr
	// -----------------------------

	fajrHA := astronomy.HourAngle(
		p.config.Location.Latitude,
		decl,
		-p.params.FajrAngle,
	)

	fajrDecimal := astronomy.PrayerTime(noon, fajrHA, true)

	// -----------------------------
	// Isha
	// -----------------------------

	var ishaDecimal float64
	switch p.params.IshaType {

	case IshaAngle:
		ishaHA := astronomy.HourAngle(
			p.config.Location.Latitude,
			decl,
			-p.params.IshaAngle,
		)

		ishaDecimal = astronomy.PrayerTime(
			noon,
			ishaHA,
			false,
		)

	case IshaFixed:
		ishaDecimal = sunsetDecimal + (p.params.IshaFixedMinutes / 60.0)

	case IshaMidnight:
		night := (24 - sunsetDecimal + fajrDecimal) / 2
		ishaDecimal = sunsetDecimal + night
	}

	// -----------------------------
	// Asr
	// -----------------------------

	shadowFactor := p.config.Madhab.ShadowFactor()

	asrAngle := astronomy.AsrAngle(
		p.config.Location.Latitude,
		decl,
		shadowFactor,
	)

	// Asr pakai altitude positif
	asrHA := astronomy.HourAngle(
		p.config.Location.Latitude,
		decl,
		-asrAngle,
	)

	asrDecimal := astronomy.PrayerTime(
		noon,
		asrHA,
		false,
	)

	// -----------------------------
	// Convert to time.Time
	// -----------------------------

	imsak := decimalHourToTime(
		date,
		fajrDecimal-(10.0/60.0),
		p.loc,
	)

	fajr := decimalHourToTime(
		date,
		fajrDecimal,
		p.loc,
	)

	sunrise := decimalHourToTime(
		date,
		sunriseDecimal,
		p.loc,
	)

	duha := sunrise.Add(20 * time.Minute)

	dhuhr := decimalHourToTime(
		date,
		noon,
		p.loc,
	)

	asr := decimalHourToTime(
		date,
		asrDecimal,
		p.loc,
	)

	maghrib := decimalHourToTime(
		date,
		sunsetDecimal,
		p.loc,
	)

	isha := decimalHourToTime(
		date,
		ishaDecimal,
		p.loc,
	)

	return &Schedule{
		Imsak:   imsak,
		Fajr:    fajr,
		Sunrise: sunrise,
		Duha:    duha,
		Dhuhr:   dhuhr,
		Asr:     asr,
		Maghrib: maghrib,
		Isha:    isha,
	}, nil
}
