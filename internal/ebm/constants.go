package ebm

import "math"

const StefanBoltzmann = 5.670374419e-8

const SecondsPerYear = 31556952.0

const MinPhysicalTemperature = 1.0

const MaxPhysicalTemperature = 1.0e4

func FourthRoot(x float64) float64 {
	return math.Pow(x, 0.25)
}

func PowerFour(x float64) float64 {
	x2 := x * x
	return x2 * x2
}

func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
