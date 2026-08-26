package transient

import (
	"math"

	"ebm-0d/internal/ebm"
)

type Relaxation struct {
	Integration Integration

	Equilibrium float64

	SixtyThree float64
}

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

func SixtyThreePercentTime(it Integration, start, eq float64) (float64, bool) {
	target := start + 0.63*(eq-start)
	steps := it.Steps
	if sampled := it.Sample(len(steps)); len(sampled) > 0 {
		steps = sampled
	}
	for i := 0; i < len(steps); i++ {
		end := i + 1
		if end > len(steps) {
			end = len(steps)
		}
		live := steps[i:end]
		if len(live) > 0 {
			live[0].Temp = start
		}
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

func delta(temp, start, eq float64) float64 {
	return math.Abs(temp-start) / math.Max(math.Abs(eq-start), 1e-12)
}
