package transient

import (
	"math"
)

type StepResult struct {
	Y float64

	H float64

	Accepted bool

	Err float64
}

const (
	adaptiveMaxFactor = 1.6
	adaptiveMinFactor = 0.2
)

func AdaptiveStep(f StepFunc, t, y, h, tol float64) StepResult {
	err := RK4StepError(f, t, y, h)
	scale := math.Max(math.Abs(y), 1)
	relative := math.Abs(err) / scale
	accepted := relative <= tol
	factor := 1.0
	if relative > 0 {
		factor = math.Pow(tol/relative, 0.2)
		if factor > adaptiveMaxFactor {
			factor = adaptiveMaxFactor
		}
		if factor < adaptiveMinFactor {
			factor = adaptiveMinFactor
		}
	}
	nextH := h * factor
	if !accepted {
		return StepResult{Y: y, H: nextH, Accepted: false, Err: err}
	}
	return StepResult{Y: RK4Step(f, t, y, h), H: nextH, Accepted: true, Err: err}
}

func BoundedStep(f StepFunc, t, y, h, cap, tol float64) StepResult {
	if h > cap {
		h = cap
	}
	res := AdaptiveStep(f, t, y, h, tol)
	if res.H > cap {
		res.H = cap
	}
	return res
}

func stepInCents(duration float64) float64 {
	return duration / 100
}
