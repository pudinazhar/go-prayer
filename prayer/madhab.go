package prayer

type Madhab string

const (
	Shafi  Madhab = "shafi"
	Hanafi Madhab = "hanafi"
)

func (m Madhab) ShadowFactor() float64 {
	switch m {
	case Hanafi:
		return 2
	default:
		return 1
	}
}
