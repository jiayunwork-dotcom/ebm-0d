package ebm

import "errors"

var (
	ErrSolarConstantNonPositive = errors.New("solar constant must be positive")

	ErrAlbedoOutOfRange = errors.New("albedo must be in the half-open interval [0, 1)")

	ErrEmissivityOutOfRange = errors.New("emissivity must be in the half-open interval (0, 1]")

	ErrHeatCapacityNonPositive = errors.New("heat capacity must be positive")

	ErrNoConvergence = errors.New("quartic root iteration did not converge")

	ErrNonFinite = errors.New("parameter must be a finite number")

	ErrNonPositiveTemperature = errors.New("temperature must be positive")

	ErrUnknownParameter = errors.New("unknown perturbation parameter")
)

type ValidationError struct {
	Problems []string
}

func (v *ValidationError) Error() string {
	switch len(v.Problems) {
	case 0:
		return "validation passed"
	case 1:
		return v.Problems[0]
	default:
		out := "invalid planet parameters:"
		for _, p := range v.Problems {
			out += "\n  - " + p
		}
		return out
	}
}
