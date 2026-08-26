package ebm

import (
	"math"
	"testing"
)

func TestTimeConstantFormula(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	temp := 288.0
	tau, err := TimeConstant(p, temp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := p.HeatCapacity / (4 * p.Emissivity * StefanBoltzmann * temp * temp * temp)
	if math.Abs(tau-want) > 1e-9*want {
		t.Errorf("tau = %v, want %v", tau, want)
	}
}

func TestDoubleCapacityDoublesTau(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1e8}
	tau1, err := TimeConstant(p, 288)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	p.HeatCapacity *= 2
	tau2, err := TimeConstant(p, 288)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ratio := tau2 / tau1
	if math.Abs(ratio-2) > 1e-9 {
		t.Errorf("doubling capacity must double tau: ratio = %v", ratio)
	}
}

func TestTauScaleForEarth(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 1.05e8}
	eq, err := EquilibriumTemperature(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tau, err := TimeConstantAtEquilibrium(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	years := TimeConstantYears(tau)
	if years < 0.5 || years > 3 {
		t.Errorf("earth tau = %v yr at T=%v, expected order one year", years, eq)
	}
}

func TestTimeConstantRejectsNonPhysical(t *testing.T) {
	p := PlanetParams{SolarConstant: 1361, Albedo: 0.3, Emissivity: 0.61, HeatCapacity: 0}
	if _, err := TimeConstant(p, 288); err == nil {
		t.Error("zero capacity must be rejected")
	}
	p.HeatCapacity = 1e8
	if _, err := TimeConstant(p, 0); err == nil {
		t.Error("zero temperature must be rejected")
	}
}
