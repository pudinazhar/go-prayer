package prayer

import "time"

func validateConfig(cfg Config) error {
	if cfg.Location.Latitude < -90 || cfg.Location.Latitude > 90 {
		return ErrInvalidLatitude
	}

	if cfg.Location.Longitude < -180 || cfg.Location.Longitude > 180 {
		return ErrInvalidLongitude
	}

	_, err := time.LoadLocation(cfg.Location.Timezone)
	if err != nil {
		return ErrInvalidTimezone
	}

	return nil
}
