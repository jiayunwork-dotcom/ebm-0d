package report

import (
	"ebm-0d/internal/ebm"
	"ebm-0d/internal/transient"
)

// EqSummary holds every number the "eq" subcommand reports: the
// equilibrium temperature after the step, the linearised time constant
// and the sampled relaxation curve.
type EqSummary struct {
	// Scenario is the loaded and defaulted input.
	Scenario *Scenario

	// Base and Step are the parameter sets before and after the step.
	Base ebm.PlanetParams
	Step ebm.PlanetParams

	// InitialTemp is the temperature at the start of the experiment.
	InitialTemp float64

	// EquilibriumTemp is the new balance temperature after the step.
	EquilibriumTemp float64

	// TauSeconds is the linearised time constant at the new
	// equilibrium, in seconds.
	TauSeconds float64

	// Relaxation is the step-response time series.
	Relaxation transient.Relaxation

	// Law is the emission model used for the run.
	Law transient.RateLaw
}

// TauYears returns the time constant in years.
func (s *EqSummary) TauYears() float64 {
	return s.TauSeconds / ebm.SecondsPerYear
}

// SixtyThreeYears returns the 63% response time in years, or zero when
// it was never reached within the horizon.
func (s *EqSummary) SixtyThreeYears() float64 {
	if s.Relaxation.SixtyThree == 0 {
		return 0
	}
	return s.Relaxation.SixtyThree / ebm.SecondsPerYear
}

// Warming returns the total temperature change of the experiment in
// kelvin, from the initial state to the new equilibrium.
func (s *EqSummary) Warming() float64 {
	return s.EquilibriumTemp - s.InitialTemp
}

// ComputeEq runs the full analysis pipeline for a scenario file:
// load, default, validate, solve the balance, compute the time constant
// and integrate the step response under the default fourth-power law.
func ComputeEq(path string) (*EqSummary, error) {
	return ComputeEqLaw(path, transient.StefanRate{})
}

// ComputeEqLaw is ComputeEq with an explicit emission model, used by
// the CLI to compare the physical law against the linear approximation.
func ComputeEqLaw(path string, law transient.RateLaw) (*EqSummary, error) {
	sc, err := LoadScenario(path)
	if err != nil {
		return nil, err
	}
	return Analyze(sc, law)
}

// Analyze runs the pipeline over an already-loaded scenario under the
// given rate law. It is split from ComputeEq so tests can drive the
// analysis with synthetic scenarios in memory.
func Analyze(sc *Scenario, law transient.RateLaw) (*EqSummary, error) {
	base, step, err := sc.ApplyDefaults()
	if err != nil {
		return nil, err
	}
	initial, err := InitialTemperature(sc, base)
	if err != nil {
		return nil, err
	}
	eq, err := law.Equilibrium(step)
	if err != nil {
		return nil, err
	}
	tau, err := ebm.TimeConstant(step, eq)
	if err != nil {
		return nil, err
	}
	years := sc.HorizonYears()
	relax, err := transient.Relax(step, law, years, initial, transient.DefaultControl())
	if err != nil {
		return nil, err
	}
	return &EqSummary{
		Scenario:        sc,
		Base:            base,
		Step:            step,
		InitialTemp:     initial,
		EquilibriumTemp: eq,
		TauSeconds:      tau,
		Relaxation:      relax,
		Law:             transient.FlattenLaw(law),
	}, nil
}
