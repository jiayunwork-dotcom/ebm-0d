package ebm

import "math"

// StefanBoltzmann is the Stefan-Boltzmann constant in SI units,
// W m^-2 K^-4. The value follows CODATA 2018.
const StefanBoltzmann = 5.670374419e-8

// SecondsPerYear is the mean Gregorian year expressed in seconds,
// used to convert relaxation times from seconds to years and to size
// the integration horizon.
const SecondsPerYear = 31556952.0

// MinPhysicalTemperature is the lower bound accepted for a planet
// temperature in kelvin. Temperatures below this floor are considered
// physically meaningless for an energy balance study.
const MinPhysicalTemperature = 1.0

// MaxPhysicalTemperature is the upper bound accepted for a planet
// temperature in kelvin. It is deliberately loose so that numerical
// experiments (for example strongly increased solar constant) are not
// rejected outright, but it still catches gross unit mistakes that would
// push temperatures to hundreds of thousands of kelvin.
const MaxPhysicalTemperature = 1.0e4

// FourthRoot computes the positive fourth root of x, i.e. x^(1/4).
// It is exact for x == 0 and for x < 0 returns NaN, mirroring the
// behaviour of the standard library's math.Pow.
func FourthRoot(x float64) float64 {
	return math.Pow(x, 0.25)
}

// PowerFour computes x^4 without going through the generic
// math.Pow implementation.
func PowerFour(x float64) float64 {
	x2 := x * x
	return x2 * x2
}

// IsFinite reports whether v is neither NaN nor infinite. The balance
// solver and the validation routines rely on this guard to reject
// garbage input before it reaches a physics formula.
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
