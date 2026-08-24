package transient

import (
	"math"
)

// StepResult describes the outcome of one adaptive step attempt.
type StepResult struct {
	// Y is the accepted value after the step.
	Y float64

	// H is the step size actually used.
	H float64

	// Accepted reports whether the step met the tolerance. A rejected
	// step still returns a suggested smaller H.
	Accepted bool

	// Err is the estimated local error, for diagnostics.
	Err float64
}

// adaptiveMaxFactor and adaptiveMinFactor bound how aggressively the
// step size is scaled between attempts, keeping the controller stable.
const (
	adaptiveMaxFactor = 1.6
	adaptiveMinFactor = 0.2
)

// AdaptiveStep attempts one step of size h with the classic embedded
// error estimate. When the relative error exceeds tol the step is
// rejected and a reduced step size is returned; otherwise the step is
// accepted and the size is grown for the next attempt.
func AdaptiveStep(f StepFunc, t, y, h, tol float64) StepResult {
	err := RK4StepError(f, t, y, h)
	scale := math.Max(math.Abs(y), 1)
	relative := math.Abs(err) / scale
	accepted := relative <= tol
	factor := 1.0
	if relative > 0 {
		// Classic P-controller: ideal factor is (tol/err)^(1/5)
		// for a 4th-order method.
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

// BoundedStep wraps AdaptiveStep and refuses to let the step size
// exceed the supplied cap. It is the entry point the integrator uses so
// that no single step can jump over a decade of the integration window.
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

// stepInCents converts a duration in seconds into a step-size floor
// expressed in seconds, used by the integrator to detect a stalled
// adaptive loop.
func stepInCents(duration float64) float64 {
	return duration / 100
}
