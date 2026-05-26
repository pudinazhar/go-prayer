package prayer

type CalculationMethod string

const (
	Kemenag   CalculationMethod = "kemenag"
	MWL       CalculationMethod = "mwl"
	ISNA      CalculationMethod = "isna"
	UmmAlQura CalculationMethod = "umm_al_qura"
)

type IshaType string

const (
	IshaAngle    IshaType = "angle"
	IshaFixed    IshaType = "fixed"
	IshaMidnight IshaType = "midnight"
)

type MethodParams struct {
	FajrAngle float64

	IshaType         IshaType
	IshaAngle        float64
	IshaFixedMinutes float64
}

// reference-like preset (approach adhan-js style)
func GetMethodParams(method CalculationMethod) MethodParams {

	switch method {

	case MWL:
		return MethodParams{
			FajrAngle: 18,
			IshaType:  IshaAngle,
			IshaAngle: 17,
		}

	case ISNA:
		return MethodParams{
			FajrAngle: 15,
			IshaType:  IshaAngle,
			IshaAngle: 15,
		}

	case UmmAlQura:
		return MethodParams{
			FajrAngle:        18.5,
			IshaType:         IshaFixed,
			IshaFixedMinutes: 90,
		}

	case Kemenag:
		return MethodParams{
			FajrAngle:        20,
			IshaType:         IshaFixed,
			IshaFixedMinutes: 90,
		}

	default:
		return MethodParams{
			FajrAngle: 18,
			IshaType:  IshaAngle,
			IshaAngle: 17,
		}
	}
}
