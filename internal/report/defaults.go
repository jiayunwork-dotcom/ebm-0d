package report

import (
	"ebm-0d/internal/ebm"
)

// ApplyDefaults fills the optional fields of a scenario and validates
// the resulting parameter set. It returns the base parameters (before
// the step) and the step parameters (after the step) for the callers
// that run the physics.
//
// Defaulting rules:
//   - the step solar constant defaults to the base value (no step);
//   - the initial temperature defaults to the equilibrium of the base
//     solar constant, i.e. the planet starts settled;
//   - the horizon defaults to defaultYears.
func (s *Scenario) ApplyDefaults() (ebm.PlanetParams, ebm.PlanetParams, error) {
	base := ebm.PlanetParams{
		SolarConstant: s.BaseSolar(),
		Albedo:        s.Albedo,
		Emissivity:    s.Emissivity,
		HeatCapacity:  s.HeatCapacity,
	}
	step := base.WithSolar(s.StepSolar())
	if err := base.Validate(); err != nil {
		return base, step, err
	}
	if err := step.Validate(); err != nil {
		return base, step, err
	}
	return base, step, nil
}

// InitialTemperature resolves the starting temperature of the step
// experiment. When the scenario does not set one explicitly, the
// equilibrium temperature of the base state is used.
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
