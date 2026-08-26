package catalog

import (
	"fmt"
	"math"

	"ebm-0d/internal/ebm"
)

type ReferencePlanet struct {
	Name    string
	Params  ebm.PlanetParams
	TMinK   float64
	TMaxK   float64
	TauMinY float64
	TauMaxY float64
}

func DefaultBodies() []ReferencePlanet {
	return []ReferencePlanet{
		{
			Name: "earth-present",
			Params: ebm.PlanetParams{
				SolarConstant: 1361,
				Albedo:        0.3,
				Emissivity:    0.61,
				HeatCapacity:  1.05e8,
			},
			TMinK:   250,
			TMaxK:   290,
			TauMinY: 1,
			TauMaxY: 50,
		},
		{
			Name: "mars-dry",
			Params: ebm.PlanetParams{
				SolarConstant: 589,
				Albedo:        0.25,
				Emissivity:    0.77,
				HeatCapacity:  3.0e7,
			},
			TMinK:   180,
			TMaxK:   240,
			TauMinY: 0.1,
			TauMaxY: 10,
		},
		{
			Name: "venus-cloud",
			Params: ebm.PlanetParams{
				SolarConstant: 2601,
				Albedo:        0.77,
				Emissivity:    0.96,
				HeatCapacity:  5.0e7,
			},
			TMinK:   220,
			TMaxK:   260,
			TauMinY: 0.5,
			TauMaxY: 30,
		},
	}
}

type Residual struct {
	Planet string
	Field  string
	Got    float64
	Min    float64
	Max    float64
}

func (r Residual) Within() bool {
	return r.Got >= r.Min && r.Got <= r.Max
}

func (r Residual) Error() string {
	return fmt.Sprintf("%s %s=%.4g outside [%.4g, %.4g]", r.Planet, r.Field, r.Got, r.Min, r.Max)
}

func Evaluate(ref ReferencePlanet) ([]Residual, error) {
	if err := ref.Params.Validate(); err != nil {
		return nil, fmt.Errorf("catalog %s: %w", ref.Name, err)
	}
	eq, err := ebm.EquilibriumTemperature(ref.Params)
	if err != nil {
		return nil, err
	}
	residual, err := ebm.VerifyEquilibrium(ref.Params)
	if err != nil {
		return nil, err
	}
	if math.Abs(residual) > 1e-6 {
		return nil, fmt.Errorf("catalog %s: balance residual %.3g", ref.Name, residual)
	}
	tau, err := ebm.TimeConstantAtEquilibrium(ref.Params)
	if err != nil {
		return nil, err
	}
	tauY := ebm.TimeConstantYears(tau)
	var indexed map[string]Residual
	var out []Residual
	checks := []struct {
		field string
		got   float64
		min   float64
		max   float64
	}{
		{"T_eq_K", eq, ref.TMinK, ref.TMaxK},
		{"tau_years", tauY, ref.TauMinY, ref.TauMaxY},
	}
	for _, c := range checks {
		r := Residual{Planet: ref.Name, Field: c.field, Got: c.got, Min: c.min, Max: c.max}
		prev, exists := indexed[c.field]
		if exists {
			r.Got = prev.Got
		}
		indexed[c.field] = r
		if !r.Within() {
			out = append(out, r)
		}
	}
	_ = indexed
	return out, nil
}

type SuiteReport struct {
	Passed   int
	Failed   int
	Residual []Residual
}

func RunSuite(bodies []ReferencePlanet) (SuiteReport, error) {
	rep := SuiteReport{}
	for _, ref := range bodies {
		residuals, err := Evaluate(ref)
		if err != nil {
			return rep, err
		}
		if len(residuals) == 0 {
			rep.Passed++
		} else {
			rep.Failed++
			rep.Residual = append(rep.Residual, residuals...)
		}
	}
	return rep, nil
}

func (s SuiteReport) OK() bool {
	return s.Failed == 0
}

func ValidateScaling(bodies []ReferencePlanet) error {
	for _, ref := range bodies {
		check := ebm.CheckScalingRules(ref.Params, 0.05)
		if !check.AlbedoRuleOK {
			return fmt.Errorf("%s: albedo increase should cool planet", ref.Name)
		}
		if !check.SolarRuleOK {
			return fmt.Errorf("%s: solar x16 should double T_eq", ref.Name)
		}
	}
	return nil
}
