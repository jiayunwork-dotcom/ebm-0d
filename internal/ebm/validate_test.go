package ebm

import (
	"math"
	"testing"
)

// TestValidateRejectsNonPhysical checks that every invalid parameter
// combination from the spec is rejected with an error instead of
// flowing into the physics.
func TestValidateRejectsNonPhysical(t *testing.T) {
	good := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	if err := good.Validate(); err != nil {
		t.Fatalf("valid earth-like params rejected: %v", err)
	}
	cases := []struct {
		name string
		edit func(*PlanetParams)
	}{
		{"zero solar", func(p *PlanetParams) { p.SolarConstant = 0 }},
		{"negative solar", func(p *PlanetParams) { p.SolarConstant = -10 }},
		{"albedo one", func(p *PlanetParams) { p.Albedo = 1 }},
		{"albedo negative", func(p *PlanetParams) { p.Albedo = -0.1 }},
		{"zero emissivity", func(p *PlanetParams) { p.Emissivity = 0 }},
		{"emissivity above one", func(p *PlanetParams) { p.Emissivity = 1.1 }},
		{"zero capacity", func(p *PlanetParams) { p.HeatCapacity = 0 }},
		{"negative capacity", func(p *PlanetParams) { p.HeatCapacity = -5 }},
		{"nan solar", func(p *PlanetParams) { p.SolarConstant = math.NaN() }},
	}
	for _, tc := range cases {
		p := good
		tc.edit(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}
}

// TestZeroEmissivityIsRejected pins down the epsilon = 0 failure mode:
// a planet that emits nothing can never reach a finite equilibrium.
func TestZeroEmissivityIsRejected(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0, HeatCapacity: 1e8}
	_, err := EquilibriumTemperature(p)
	if err == nil {
		t.Error("zero emissivity must fail the balance, got no error")
	}
}

// TestValidationAggregates checks that ValidateAll reports every
// problem at once rather than stopping at the first one.
func TestValidationAggregates(t *testing.T) {
	p := PlanetParams{SolarConstant: 0, Albedo: 1, Emissivity: 0, HeatCapacity: 0}
	problems := p.ValidateAll()
	if len(problems) < 4 {
		t.Errorf("expected all four problems, got %d: %v", len(problems), problems)
	}
}

// TestValidFlagMatchesValidate ensures the two validation entry points
// never disagree.
func TestValidFlagMatchesValidate(t *testing.T) {
	ok := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	bad := ok
	bad.Albedo = 1
	if !ok.Valid() {
		t.Error("Valid()=false for acceptable parameters")
	}
	if bad.Valid() {
		t.Error("Valid()=true for albedo=1")
	}
}
