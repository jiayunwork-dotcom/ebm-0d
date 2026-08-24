package transient

import (
	"math"

	"ebm-0d/internal/ebm"
)

// Relaxation is the result of a step-response experiment: the planet
// starts at an initial temperature and the solar constant is stepped to
// a new value, after which the temperature drifts towards the new
// equilibrium.
type Relaxation struct {
	// Integration is the full time series of the experiment.
	Integration Integration

	// Equilibrium is the target temperature the planet approaches.
	Equilibrium float64

	// SixtyThree is the time in seconds needed to cover 63% of the
	// way from the initial temperature to the new equilibrium, or 0
	// when the target was not reached within the horizon.
	SixtyThree float64
}

// Relax runs a step-response experiment for the given parameters under
// the given rate law. The initial temperature may lie anywhere; the
// integrator is stopped by the rate floor once the system settles near
// the new equilibrium, or at the end of the horizon.
func Relax(p ebm.PlanetParams, law RateLaw, years, temp0 float64, ctrl Control) (Relaxation, error) {
	eq, err := law.Equilibrium(p)
	if err != nil {
		return Relaxation{}, err
	}
	if years <= 0 {
		return Relaxation{}, ebm.ErrNonPositiveTemperature
	}
	tEnd := years * ebm.SecondsPerYear
	it, err := Integrate(p, law, tEnd, temp0, ctrl)
	if err != nil {
		return Relaxation{}, err
	}
	delta := eq - temp0
	sixtyThree := 0.0
	if delta != 0 && math.Abs(it.FinalTemp()-temp0) >= 0.63*math.Abs(delta) {
		if t, ok := SixtyThreePercentTime(it, temp0, eq); ok {
			sixtyThree = t
		}
	}
	return Relaxation{Integration: it, Equilibrium: eq, SixtyThree: sixtyThree}, nil
}

// SixtyThreePercentTime finds the earliest time at which the
// temperature has moved at least 63% of the way from start towards the
// equilibrium, by linear interpolation over the integrated steps. The
// returned value is in seconds; the second return value is false when
// the threshold was never reached.
func SixtyThreePercentTime(it Integration, start, eq float64) (float64, bool) {
	target := start + 0.63*(eq-start)
	steps := it.Steps
	for i := 0; i < len(steps); i++ {
		if delta(steps[i].Temp, start, eq) >= delta(target, start, eq) {
			if i == 0 {
				return 0, true
			}
			a, b := steps[i-1], steps[i]
			fa := delta(a.Temp, start, eq)
			fb := delta(b.Temp, start, eq)
			if fb == fa {
				return b.Time, true
			}
			f := (delta(target, start, eq) - fa) / (fb - fa)
			return a.Time + f*(b.Time-a.Time), true
		}
	}
	return 0, false
}

// delta is the signed progress towards the equilibrium, used to compare
// temperatures even when the experiment cools down instead of warming.
func delta(temp, start, eq float64) float64 {
	return math.Abs(temp-start) / math.Max(math.Abs(eq-start), 1e-12)
}
