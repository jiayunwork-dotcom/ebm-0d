package ebm

import "errors"

// Sentinel errors returned by validation and by the balance solver.
// The CLI maps them straight onto stderr text plus a non-zero exit
// code, so a user running the tool sees the reason for the failure.
var (
	// ErrSolarConstantNonPositive is returned when the solar constant
	// is zero or negative. A planet without an energy source has no
	// meaningful equilibrium.
	ErrSolarConstantNonPositive = errors.New("solar constant must be positive")

	// ErrAlbedoOutOfRange is returned when the albedo lies outside the
	// half-open interval [0, 1). An albedo of exactly 1 would leave no
	// absorbed sunlight at all; values above 1 are unphysical.
	ErrAlbedoOutOfRange = errors.New("albedo must be in the half-open interval [0, 1)")

	// ErrEmissivityOutOfRange is returned when the emissivity lies
	// outside the half-open interval (0, 1]. Zero emissivity means a
	// perfect mirror that never radiates and therefore never reaches
	// equilibrium.
	ErrEmissivityOutOfRange = errors.New("emissivity must be in the half-open interval (0, 1]")

	// ErrHeatCapacityNonPositive is returned when the heat capacity is
	// zero or negative. The transient integrator divides by the capacity
	// at every step, so it must be strictly positive.
	ErrHeatCapacityNonPositive = errors.New("heat capacity must be positive")

	// ErrNoConvergence is returned when an iterative solver fails to
	// converge within the allowed number of iterations. For the balance
	// problem this can only happen on pathological inputs, but the
	// failure must remain visible instead of silently returning a
	// garbage temperature.
	ErrNoConvergence = errors.New("quartic root iteration did not converge")

	// ErrNonFinite is returned when a parameter is NaN or infinite.
	ErrNonFinite = errors.New("parameter must be a finite number")

	// ErrNonPositiveTemperature is returned when a helper is asked to
	// reason about a temperature at or below absolute zero.
	ErrNonPositiveTemperature = errors.New("temperature must be positive")
)

// ValidationError aggregates every failing rule so a caller can report
// all problems in one pass instead of discovering them one by one.
type ValidationError struct {
	// Problems lists each individual violation, ordered as the checks
	// run. The slice is never empty for a non-nil ValidationError.
	Problems []string
}

// Error implements the error interface.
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
