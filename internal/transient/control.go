package transient

import "ebm-0d/internal/ebm"

type Control struct {
	MaxStep float64

	MinStep float64

	Tolerance float64

	MaxSteps int

	RateFloor float64
}

func DefaultControl() Control {
	return Control{
		MaxStep:   4 * 86400,
		MinStep:   1,
		Tolerance: 1e-6,
		MaxSteps:  10_000_000,
		RateFloor: 1e-10,
	}
}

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
