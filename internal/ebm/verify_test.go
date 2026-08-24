package ebm

import (
	"math"
	"testing"
)

// TestVerifyEquilibriumSmallResidual checks that the residual at the
// computed equilibrium is essentially zero.
func TestVerifyEquilibriumSmallResidual(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	residual, err := VerifyEquilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(residual) > 1e-12 {
		t.Errorf("equilibrium residual = %v, want ~0", residual)
	}
}

// TestBalanceResidualSigns checks the residual is positive below the
// equilibrium (planet warms) and negative above it (planet cools).
func TestBalanceResidualSigns(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r := BalanceResidual(p, eq-20); r <= 0 {
		t.Errorf("below equilibrium the residual must be positive, got %v", r)
	}
	if r := BalanceResidual(p, eq+20); r >= 0 {
		t.Errorf("above equilibrium the residual must be negative, got %v", r)
	}
}

// TestCheckScalingRulesPass verifies both cross-parameter rules hold
// for an earth-like configuration.
func TestCheckScalingRulesPass(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	check := CheckScalingRules(p, 0.1)
	if !check.AlbedoRuleOK {
		t.Errorf("albedo rule failed, delta = %v K", check.AlbedoDeltaK)
	}
	if !check.SolarRuleOK {
		t.Errorf("solar x16 rule failed, ratio = %v", check.SolarRatio)
	}
}
