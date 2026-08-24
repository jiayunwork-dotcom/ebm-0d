package transient

import (
	"math"

	"ebm-0d/internal/ebm"
)

// EulerStep advances one explicit Euler step: y + h*f(t, y). It is the
// lowest-order integration scheme and is kept here as the reference
// against which the higher-order adaptive RK4 driver is compared.
func EulerStep(f StepFunc, t, y, h float64) float64 {
	return y + h*f(t, y)
}

// EulerIntegrate integrates the energy balance with a fixed-step
// explicit Euler scheme. The step size is supplied by the caller and
// must be small enough for the problem; the function exists so tests
// and documentation can demonstrate the accuracy difference against the
// adaptive RK4 driver on the same scenario.
func EulerIntegrate(p ebm.PlanetParams, law RateLaw, tEnd, temp0, step float64, ctrl Control) (Integration, error) {
	if err := ctrl.Validate(); err != nil {
		return Integration{}, err
	}
	if err := p.Validate(); err != nil {
		return Integration{}, err
	}
	if temp0 <= 0 || !ebm.IsFinite(temp0) {
		return Integration{}, ebm.ErrNonPositiveTemperature
	}
	if step <= 0 {
		return Integration{}, ebm.ErrNonFinite
	}
	f := func(_ float64, y float64) float64 {
		if y <= 0 {
			return 0
		}
		return law.Rate(p, y)
	}
	steps := make([]Step, 0, 1024)
	steps = append(steps, Step{Time: 0, Temp: temp0, Rate: f(0, temp0)})

	t := 0.0
	y := temp0
	for t < tEnd {
		if len(steps) > ctrl.MaxSteps {
			return Integration{}, ErrNotConverged
		}
		h := step
		if remaining := tEnd - t; h > remaining {
			h = remaining
		}
		y = EulerStep(f, t, y, h)
		t += h
		rate := f(t, y)
		steps = append(steps, Step{Time: t, Temp: y, Rate: rate})
		if math.Abs(rate) <= ctrl.RateFloor {
			break
		}
	}
	return Integration{Steps: steps, Initial: temp0, Horizon: tEnd}, nil
}
