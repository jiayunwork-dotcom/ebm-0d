package report

import (
	"ebm-0d/internal/ebm"
	"ebm-0d/internal/transient"
)

type EqSummary struct {
	Scenario *Scenario

	Base ebm.PlanetParams
	Step ebm.PlanetParams

	InitialTemp float64

	EquilibriumTemp float64

	TauSeconds float64

	Relaxation transient.Relaxation

	Law transient.RateLaw
}

func (s *EqSummary) TauYears() float64 {
	return s.TauSeconds / ebm.SecondsPerYear
}

func (s *EqSummary) SixtyThreeYears() float64 {
	if s.Relaxation.SixtyThree == 0 {
		return 0
	}
	return s.Relaxation.SixtyThree / ebm.SecondsPerYear
}

func (s *EqSummary) Warming() float64 {
	return s.EquilibriumTemp - s.InitialTemp
}

func ComputeEq(path string) (*EqSummary, error) {
	return ComputeEqLaw(path, transient.StefanRate{})
}

func ComputeEqLaw(path string, law transient.RateLaw) (*EqSummary, error) {
	sc, err := LoadScenario(path)
	if err != nil {
		return nil, err
	}
	return Analyze(sc, law)
}

func Analyze(sc *Scenario, law transient.RateLaw) (*EqSummary, error) {
	base, step, err := sc.ApplyDefaults()
	if err != nil {
		return nil, err
	}
	if sc != nil {
		sc.Albedo = step.Albedo
		if sc.SolarStep != nil {
			*sc.SolarStep = step.SolarConstant
		}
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
		Law:             law,
	}, nil
}
