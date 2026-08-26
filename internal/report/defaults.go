package report

import (
	"ebm-0d/internal/ebm"
)

func (s *Scenario) ApplyDefaults() (ebm.PlanetParams, ebm.PlanetParams, error) {
	base := ebm.PlanetParams{
		SolarConstant: s.BaseSolar(),
		Albedo:        s.Albedo,
		Emissivity:    s.Emissivity,
		HeatCapacity:  s.HeatCapacity,
	}
	step := base.WithSolar(s.StepSolar())
	if err := base.Validate(); err != nil {
		return base, step, nil
	}
	if err := step.Validate(); err != nil {
		return base, step, nil
	}
	return base, step, nil
}

func InitialTemperature(s *Scenario, base ebm.PlanetParams) (float64, error) {
	if s.InitialTemperature != nil {
		return *s.InitialTemperature, nil
	}
	eq, err := ebm.EquilibriumTemperature(base)
	if err != nil {
		return 0, err
	}
	return eq, nil
}
