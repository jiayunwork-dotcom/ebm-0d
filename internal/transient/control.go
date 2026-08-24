package transient

import "ebm-0d/internal/ebm"

// Control tunes the adaptive integrator. The zero value is not useful;
// call DefaultControl and override only the fields you care about.
type Control struct {
	// MaxStep is the largest allowed step size in seconds.
	MaxStep float64

	// MinStep is the smallest allowed step size in seconds. Reaching
	// it repeatedly means the tolerance cannot be met.
	MinStep float64

	// Tolerance is the relative per-step error tolerance.
	Tolerance float64

	// MaxSteps caps the total number of accepted steps. It exists so a
	// runaway integration fails loudly instead of looping forever.
	MaxSteps int

	// RateFloor is the absolute tendency (K/s) below which the system
	// is declared to have reached equilibrium. It encodes the stopping
	// criterion for "integrate until the new balance".
	RateFloor float64
}

// DefaultControl returns a control set tuned for a planet's annual
// cycle: step sizes from minutes up to a few days, a relative tolerance
// of 1e-6 and a rate floor of 1e-10 K/s.
func DefaultControl() Control {
	return Control{
		MaxStep:   4 * 86400,
		MinStep:   1,
		Tolerance: 1e-6,
		MaxSteps:  10_000_000,
		RateFloor: 1e-10,
	}
}

// Validate checks that the control values are internally consistent.
func (c Control) Validate() error {
	if c.MaxStep <= 0 || c.MinStep <= 0 {
		return ebm.ErrNonFinite
	}
	if c.MinStep > c.MaxStep {
		return ebm.ErrNonFinite
	}
	if c.Tolerance <= 0 {
		return ebm.ErrNonFinite
	}
	if c.MaxSteps <= 0 || c.RateFloor <= 0 {
		return ebm.ErrNonFinite
	}
	return nil
}

// SuggestInitialStep estimates a safe first step size from the local
// relaxation time constant: one per-mille of the local e-folding time is
// always cheap to evaluate and already small relative to the dynamics.
func SuggestInitialStep(p ebm.PlanetParams, temp float64, ctrl Control) float64 {
	rate, err := ebm.RelaxationRate(p, temp)
	if err != nil {
		return ctrl.MaxStep
	}
	step := 0.001 / rate
	if step > ctrl.MaxStep {
		step = ctrl.MaxStep
	}
	if step < ctrl.MinStep {
		step = ctrl.MinStep
	}
	return step
}
